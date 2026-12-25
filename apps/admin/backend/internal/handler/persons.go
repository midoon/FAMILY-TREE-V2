package handler

import (
	"family-tree-backend/internal/model"
	"family-tree-backend/internal/service"
	"net/http"
	"strconv"
	"strings"

	"gorm.io/gorm"
)

func (h *H) db(r *http.Request) *gorm.DB { return h.s.DB.WithContext(r.Context()) }

func (h *H) health(r *http.Request) (int, any, error) {
	db, err := h.s.DB.DB()
	if err == nil {
		err = db.PingContext(r.Context())
	}
	return 200, map[string]string{"status": "ok"}, err
}

func (h *H) dashboard(r *http.Request) (int, any, error) {
	var out struct {
		TotalPersons         int64 `json:"totalPersons"`
		Bloodline            int64 `json:"bloodline"`
		InLaws               int64 `json:"inLaws"`
		NoRole               int64 `json:"noRole"`
		Deceased             int64 `json:"deceased"`
		Unverified           int64 `json:"unverified"`
		BloodlineWithoutCode int64 `json:"bloodlineWithoutCode"`
	}
	err := h.db(r).Raw(`SELECT count(*) AS total_persons,
		count(*) FILTER (WHERE family_role = 'A') AS bloodline,
		count(*) FILTER (WHERE family_role = 'M') AS in_laws,
		count(*) FILTER (WHERE family_role IS NULL) AS no_role,
		count(*) FILTER (WHERE is_deceased) AS deceased,
		(SELECT count(*) FROM group_children WHERE verification_status <> 'verified')
		 + (SELECT count(*) FROM adoptions WHERE verification_status <> 'verified') AS unverified,
		count(*) FILTER (WHERE family_role = 'A' AND family_code IS NULL
		 AND id NOT IN (SELECT root_person_id FROM family_settings)) AS bloodline_without_code
		FROM persons`).Scan(&out).Error
	return 200, out, err
}

func (h *H) tree(r *http.Request) (int, any, error) {
	db := h.db(r)
	d, err := service.Load(db)
	if err != nil {
		return 0, nil, err
	}
	adoptions := []model.Adoption{}
	if err := db.Order("id").Find(&adoptions).Error; err != nil {
		return 0, nil, err
	}
	err = service.Decorate(db, d.Persons)
	return 200, map[string]any{"rootPersonId": d.RootID, "persons": d.Persons,
		"parentageGroups": d.Groups, "adoptions": adoptions, "marriages": d.Marriages}, err
}

func (h *H) listPersons(r *http.Request) (int, any, error) {
	q := r.URL.Query()
	tx := h.db(r).Model(&model.Person{})
	if s := q.Get("q"); s != "" {
		like := "%" + strings.NewReplacer(`\`, `\\`, "%", `\%`, "_", `\_`).Replace(s) + "%"
		tx = tx.Where("full_name ILIKE ? OR family_code ILIKE ?", like, like)
	}
	switch role := q.Get("role"); role {
	case "":
	case "none":
		tx = tx.Where("family_role IS NULL")
	default:
		tx = tx.Where("family_role = ?", role)
	}
	if v := q.Get("isDeceased"); v != "" {
		tx = tx.Where("is_deceased = ?", v == "true")
	}
	page, _ := strconv.Atoi(q.Get("page"))
	limit, _ := strconv.Atoi(q.Get("limit"))
	page = max(page, 1)
	if limit < 1 || limit > 200 {
		limit = 50
	}
	var total int64
	if err := tx.Count(&total).Error; err != nil {
		return 0, nil, err
	}
	items := []model.Person{}
	if err := tx.Order("family_code NULLS FIRST, id").Offset((page - 1) * limit).Limit(limit).Find(&items).Error; err != nil {
		return 0, nil, err
	}
	err := service.Decorate(h.db(r), items)
	return 200, map[string]any{"items": items, "total": total, "page": page, "limit": limit}, err
}

func one(db *gorm.DB, id int64) (model.Person, error) {
	var p model.Person
	if err := db.First(&p, id).Error; err != nil {
		return p, err
	}
	list := []model.Person{p}
	err := service.Decorate(db, list)
	return list[0], err
}

func (h *H) createPerson(r *http.Request) (int, any, error) {
	var p model.Person
	if err := decode(r, &p.PersonInput); err != nil {
		return 0, nil, err
	}
	err := h.s.Locked(r.Context(), func(tx *gorm.DB) error {
		if err := tx.Create(&p).Error; err != nil {
			return err
		}
		var err error
		p, err = one(tx, p.ID)
		return err
	})
	return 201, p, err
}

func (h *H) getPerson(r *http.Request) (int, any, error) {
	db, id := h.db(r), pathID(r, "personId")
	p, err := one(db, id)
	if err != nil {
		return 0, nil, err
	}
	out := struct {
		model.Person
		Parentage   *model.ParentageGroup  `json:"parentage"`
		ChildGroups []model.ParentageGroup `json:"childGroups"`
		Adoptions   []model.Adoption       `json:"adoptions"`
		Marriages   []model.Marriage       `json:"marriages"`
	}{Person: p}
	var parents []model.ParentageGroup
	if err := db.Preload("Children").Where("id IN (SELECT parentage_group_id FROM group_children WHERE child_id = ?)", id).
		Find(&parents).Error; err != nil {
		return 0, nil, err
	}
	if len(parents) > 0 {
		out.Parentage = &parents[0]
	}
	if err := db.Preload("Children").Where("parent_1_id = ? OR parent_2_id = ?", id, id).Find(&out.ChildGroups).Error; err != nil {
		return 0, nil, err
	}
	if err := db.Where("parent_id = ? OR child_id = ?", id, id).Find(&out.Adoptions).Error; err != nil {
		return 0, nil, err
	}
	err = db.Where("person_1_id = ? OR person_2_id = ?", id, id).Find(&out.Marriages).Error
	return 200, out, err
}

func (h *H) updatePerson(r *http.Request) (int, any, error) {
	b, err := body(r)
	if err != nil {
		return 0, nil, err
	}
	var p model.Person
	err = h.s.Locked(r.Context(), func(tx *gorm.DB) error {
		if err := tx.First(&p, pathID(r, "personId")).Error; err != nil {
			return err
		}
		if err := parse(b, &p.PersonInput); err != nil {
			return err
		}
		if err := tx.Model(&p).Updates(map[string]any{
			"full_name": p.FullName, "city": p.City, "is_deceased": p.IsDeceased,
		}).Error; err != nil {
			return err
		}
		var err error
		p, err = one(tx, p.ID)
		return err
	})
	return 200, p, err
}

func (h *H) deletePerson(r *http.Request) (int, any, error) {
	err := h.s.Locked(r.Context(), func(tx *gorm.DB) error {
		res := tx.Delete(&model.Person{}, pathID(r, "personId"))
		if res.Error == nil && res.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
		return res.Error
	})
	return 204, nil, err
}

func (h *H) codeHistory(r *http.Request) (int, any, error) {
	id := pathID(r, "personId")
	if err := h.db(r).First(&model.Person{}, id).Error; err != nil {
		return 0, nil, err
	}
	out := []model.CodeHistory{}
	err := h.db(r).Where("person_id = ?", id).Order("changed_at DESC, id DESC").Find(&out).Error
	return 200, out, err
}

func (h *H) setFamilyCode(r *http.Request) (int, any, error) {
	var in struct {
		CodeMode   string  `json:"codeMode"`
		FamilyCode *string `json:"familyCode"`
	}
	if err := decode(r, &in); err != nil {
		return 0, nil, err
	}
	res, err := h.s.Mutate(r.Context(), opts(r), func(tx *gorm.DB) (any, error) {
		var p model.Person
		if err := tx.First(&p, pathID(r, "personId")).Error; err != nil {
			return nil, err
		}
		var set model.FamilySettings
		if err := tx.First(&set).Error; err != nil {
			return nil, err
		}
		if p.ID == set.RootPersonID || p.FamilyRole == nil {
			return nil, service.Invalid("Root dan anggota tanpa role tidak memiliki Family Code")
		}
		up := map[string]any{"code_mode": in.CodeMode}
		switch {
		case in.CodeMode == "manual" && in.FamilyCode != nil:
			up["family_code"] = in.FamilyCode
		case in.CodeMode != "auto":
			return nil, service.Invalid("codeMode harus auto, atau manual dengan familyCode")
		}
		return nil, tx.Model(&p).Updates(up).Error
	})
	return 200, res, err
}

func (h *H) setChildOrder(r *http.Request) (int, any, error) {
	var in struct {
		Children []struct {
			ChildID    int64 `json:"childId"`
			ChildOrder *int  `json:"childOrder"`
		} `json:"children"`
	}
	if err := decode(r, &in); err != nil {
		return 0, nil, err
	}
	res, err := h.s.Mutate(r.Context(), opts(r), func(tx *gorm.DB) (any, error) {
		for _, c := range in.Children {
			up := tx.Model(&model.GroupChild{}).
				Where("child_id = ? AND lineage_parent_id = ?", c.ChildID, pathID(r, "personId")).
				Update("child_order", c.ChildOrder)
			if up.Error != nil {
				return nil, up.Error
			}
			if up.RowsAffected == 0 {
				return nil, service.Invalid("ada anak yang bukan bagian dari lineage parent ini")
			}
		}
		return nil, nil
	})
	return 200, res, err
}

func (h *H) setCodeAnchor(r *http.Request) (int, any, error) {
	var in struct {
		MarriageID int64 `json:"marriageId"`
	}
	if err := decode(r, &in); err != nil {
		return 0, nil, err
	}
	res, err := h.s.Mutate(r.Context(), opts(r), func(tx *gorm.DB) (any, error) {
		id := pathID(r, "personId")
		var m model.Marriage
		if err := tx.Where("person_1_id = ? OR person_2_id = ?", id, id).First(&m, in.MarriageID).Error; err != nil {
			return nil, err
		}
		anchor := m.Person1ID
		if anchor == id {
			anchor = m.Person2ID
		}
		var a, s model.Person
		if err := tx.First(&a, anchor).Error; err != nil {
			return nil, err
		}
		if err := tx.First(&s, id).Error; err != nil {
			return nil, err
		}
		if a.FamilyRole == nil || *a.FamilyRole != "A" || s.FamilyRole == nil || *s.FamilyRole != "M" {
			return nil, service.Invalid("anchor hanya untuk menantu (M) dengan pasangan A")
		}
		if err := tx.Model(&model.Marriage{}).
			Where("(person_1_id = ? OR person_2_id = ?) AND code_anchor_person_id <> ?", id, id, id).
			Update("code_anchor_person_id", nil).Error; err != nil {
			return nil, err
		}
		return nil, tx.Model(&m).Update("code_anchor_person_id", anchor).Error
	})
	return 200, res, err
}
