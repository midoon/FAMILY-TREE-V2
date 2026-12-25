package handler

import (
	"family-tree-backend/internal/model"
	"net/http"
	"strconv"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type resource[T any] struct {
	path     string
	where    string // filter ?personId=
	preload  []string
	blank    func() T
	input    func(*T) any // field yang boleh diisi saat create
	editable func(*T) any // field yang boleh diubah
	clean    func(*T)
}

func register[T any](h *H, handle func(string, string, endpoint), c resource[T]) {
	load := func(db *gorm.DB) *gorm.DB {
		for _, p := range c.preload {
			db = db.Preload(p)
		}
		return db
	}
	item := "/" + c.path + "/{id:[0-9]+}"

	handle("GET", "/"+c.path, func(r *http.Request) (int, any, error) {
		out := []T{}
		tx := load(h.db(r))
		if s := r.URL.Query().Get("personId"); s != "" {
			id, err := strconv.ParseInt(s, 10, 64)
			if err != nil {
				return 0, nil, bad("personId tidak valid")
			}
			tx = tx.Where(c.where, map[string]any{"id": id})
		}
		return 200, &out, tx.Order("id").Find(&out).Error
	})
	handle("GET", item, func(r *http.Request) (int, any, error) {
		var v T
		return 200, &v, load(h.db(r)).First(&v, pathID(r, "id")).Error
	})
	handle("POST", "/"+c.path, func(r *http.Request) (int, any, error) {
		b, err := body(r)
		if err != nil {
			return 0, nil, err
		}
		res, err := h.s.Mutate(r.Context(), opts(r), func(tx *gorm.DB) (any, error) {
			v := c.blank()
			if err := parse(b, c.input(&v)); err != nil {
				return nil, err
			}
			c.clean(&v)
			return &v, tx.Omit(clause.Associations).Create(&v).Error
		})
		return 200, res, err
	})
	handle("PATCH", item, func(r *http.Request) (int, any, error) {
		b, err := body(r)
		if err != nil {
			return 0, nil, err
		}
		res, err := h.s.Mutate(r.Context(), opts(r), func(tx *gorm.DB) (any, error) {
			var v T
			if err := tx.First(&v, pathID(r, "id")).Error; err != nil {
				return nil, err
			}
			if err := parse(b, c.editable(&v)); err != nil {
				return nil, err
			}
			c.clean(&v)
			return &v, tx.Omit(clause.Associations).Save(&v).Error
		})
		return 200, res, err
	})
	handle("DELETE", item, func(r *http.Request) (int, any, error) {
		res, err := h.s.Mutate(r.Context(), opts(r), func(tx *gorm.DB) (any, error) {
			var v T
			if err := tx.First(&v, pathID(r, "id")).Error; err != nil {
				return nil, err
			}
			return nil, tx.Delete(&v).Error
		})
		return 200, res, err
	})
}

// urutkan orang tua sesuai constraint parent_1_id < parent_2_id
func normalizeGroup(g *model.ParentageGroup) {
	if p := g.Parent2ID; p != nil && *p < g.Parent1ID {
		first := g.Parent1ID
		g.Parent1ID, g.Parent2ID = *p, &first
	}
}

func (h *H) relations(handle func(string, string, endpoint)) {
	register(h, handle, resource[model.ParentageGroup]{
		path: "parentage-groups", where: "parent_1_id = @id OR parent_2_id = @id", preload: []string{"Children"},
		blank:    func() model.ParentageGroup { return model.ParentageGroup{} },
		input:    func(g *model.ParentageGroup) any { return &g.GroupInput },
		editable: func(g *model.ParentageGroup) any { return &g.GroupInput },
		clean:    normalizeGroup,
	})
	register(h, handle, resource[model.Adoption]{
		path: "adoptions", where: "parent_id = @id OR child_id = @id",
		blank: func() model.Adoption {
			return model.Adoption{AdoptionInput: model.AdoptionInput{Status: "active", VerificationStatus: "unverified"}}
		},
		input: func(a *model.Adoption) any {
			return &struct {
				*model.AdoptionKeys
				*model.AdoptionInput
			}{&a.AdoptionKeys, &a.AdoptionInput}
		},
		editable: func(a *model.Adoption) any { return &a.AdoptionInput },
		clean:    func(*model.Adoption) {},
	})
	register(h, handle, resource[model.Marriage]{
		path: "marriages", where: "person_1_id = @id OR person_2_id = @id",
		blank: func() model.Marriage {
			return model.Marriage{MarriageInput: model.MarriageInput{Status: "married"}}
		},
		input: func(m *model.Marriage) any {
			return &struct {
				*model.MarriageKeys
				*model.MarriageInput
			}{&m.MarriageKeys, &m.MarriageInput}
		},
		editable: func(m *model.Marriage) any { return &m.MarriageInput },
		clean:    func(*model.Marriage) {},
	})

	base := "/parentage-groups/{groupId:[0-9]+}/children"
	handle("POST", base, func(r *http.Request) (int, any, error) {
		c := model.GroupChild{ChildInput: model.ChildInput{VerificationStatus: "unverified"}}
		var in struct {
			ChildID int64 `json:"childId"`
			*model.ChildInput
		}
		in.ChildInput = &c.ChildInput
		if err := decode(r, &in); err != nil {
			return 0, nil, err
		}
		c.ChildID, c.ParentageGroupID = in.ChildID, pathID(r, "groupId")
		res, err := h.s.Mutate(r.Context(), opts(r), func(tx *gorm.DB) (any, error) {
			return &c, tx.Create(&c).Error
		})
		return 200, res, err
	})

	one := base + "/{childId:[0-9]+}"
	find := func(tx *gorm.DB, r *http.Request) (c model.GroupChild, err error) {
		err = tx.Where("child_id = ? AND parentage_group_id = ?", pathID(r, "childId"), pathID(r, "groupId")).First(&c).Error
		return
	}
	handle("PATCH", one, func(r *http.Request) (int, any, error) {
		b, err := body(r)
		if err != nil {
			return 0, nil, err
		}
		res, err := h.s.Mutate(r.Context(), opts(r), func(tx *gorm.DB) (any, error) {
			c, err := find(tx, r)
			if err != nil {
				return nil, err
			}
			in := struct {
				ParentageGroupID int64 `json:"parentageGroupId"`
				*model.ChildInput
			}{c.ParentageGroupID, &c.ChildInput}
			if err := parse(b, &in); err != nil {
				return nil, err
			}
			c.ParentageGroupID = in.ParentageGroupID
			return &c, tx.Save(&c).Error
		})
		return 200, res, err
	})
	handle("DELETE", one, func(r *http.Request) (int, any, error) {
		res, err := h.s.Mutate(r.Context(), opts(r), func(tx *gorm.DB) (any, error) {
			c, err := find(tx, r)
			if err != nil {
				return nil, err
			}
			return nil, tx.Delete(&c).Error
		})
		return 200, res, err
	})
}
