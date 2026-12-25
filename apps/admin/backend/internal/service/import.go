package service

import (
	"context"
	"crypto/rand"
	"encoding/csv"
	"encoding/hex"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"

	"family-tree-backend/internal/model"
)

type Issue struct {
	File    string `json:"file"`
	Row     int    `json:"row"`
	Message string `json:"message"`
}

type impPerson struct {
	ID               int64
	Name, Role, Mode string
	City, Code       *string
	Deceased         bool
}

type impLink struct {
	Parent, Child              int64
	Type, Verification, Status string
	Lineage, Display           bool
	Order                      *int
}

type Dataset struct {
	Single    bool
	Persons   []impPerson
	Links     []impLink
	Marriages []model.Marriage
}

type ImportPreview struct {
	ImportID  string         `json:"importId"`
	Summary   map[string]int `json:"summary"`
	Errors    []Issue        `json:"errors"`
	Warnings  []Issue        `json:"warnings"`
	Changes   []Change       `json:"changes"`
	CanCommit bool           `json:"canCommit"`
}

type pendingImport struct {
	data    *Dataset
	token   string
	created time.Time
}

// ReadCSV memanggil fn per baris; kesalahan dikumpulkan sebagai Issue.
func ReadCSV(name string, r io.Reader, required []string, issues *[]Issue, fn func(get func(string) string, row int) error) {
	cr := csv.NewReader(r)
	head, err := cr.Read()
	if err != nil {
		*issues = append(*issues, Issue{name, 1, "header tidak terbaca"})
		return
	}
	col := map[string]int{}
	for i, h := range head {
		col[strings.TrimSpace(strings.TrimPrefix(h, "\ufeff"))] = i
	}
	for _, h := range required {
		if _, ok := col[h]; !ok {
			*issues = append(*issues, Issue{name, 1, "kolom wajib tidak ada: " + h})
			return
		}
	}
	for row := 2; ; row++ {
		rec, err := cr.Read()
		if err == io.EOF {
			return
		}
		if err == nil {
			err = fn(func(k string) string {
				if i, ok := col[k]; ok {
					return strings.TrimSpace(rec[i])
				}
				return ""
			}, row)
		}
		if err != nil {
			*issues = append(*issues, Issue{name, row, err.Error()})
		}
	}
}

// fields mengumpulkan kesalahan konversi pertama dalam satu baris.
type fields struct {
	get func(string) string
	err error
}

func (f *fields) fail(k string) {
	if f.err == nil {
		f.err = fmt.Errorf("nilai %s tidak valid", k)
	}
}

func (f *fields) id(k string) int64 {
	n, err := strconv.ParseInt(f.get(k), 10, 64)
	if err != nil || n <= 0 {
		f.fail(k)
	}
	return n
}

func (f *fields) optInt(k string) *int {
	if f.get(k) == "" {
		return nil
	}
	n := int(f.id(k))
	return &n
}

func (f *fields) boolean(k string) bool {
	if f.get(k) == "" {
		return false
	}
	b, err := strconv.ParseBool(f.get(k))
	if err != nil {
		f.fail(k)
	}
	return b
}

func (f *fields) date(k string) *model.Date {
	if f.get(k) == "" {
		return nil
	}
	t, err := time.Parse(time.DateOnly, f.get(k))
	if err != nil {
		f.fail(k)
	}
	return &model.Date{Time: t}
}

func opt(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func or(s, def string) string {
	if s == "" {
		return def
	}
	return s
}

// ParseImport menerima file: "file" (single) atau "persons", "parentChild", "marriages".
func ParseImport(mode string, files map[string]io.Reader) (*Dataset, []Issue) {
	d := &Dataset{Single: mode == "single"}
	issues := []Issue{}
	need := []string{"persons", "parentChild", "marriages"}
	if d.Single {
		need = []string{"file"}
	} else if mode != "multiple" {
		return d, []Issue{{"", 0, "mode harus single atau multiple"}}
	}
	for _, n := range need {
		if files[n] == nil {
			issues = append(issues, Issue{n, 0, "file belum diunggah"})
		}
	}
	if len(issues) > 0 {
		return d, issues
	}

	seen := map[int64]bool{}
	person := func(get func(string) string, _ int) error {
		f := &fields{get: get}
		p := impPerson{ID: f.id("id"), Name: get("full_name"), City: opt(get("city")), Code: opt(get("family_code")),
			Role: get("family_role"), Mode: or(get("code_mode"), "auto"), Deceased: f.boolean("is_deceased")}
		switch {
		case f.err != nil:
			return f.err
		case p.Name == "":
			return fmt.Errorf("nama kosong")
		case seen[p.ID]:
			return fmt.Errorf("ID duplikat")
		}
		seen[p.ID] = true
		d.Persons = append(d.Persons, p)
		return nil
	}
	if d.Single {
		ReadCSV("file", files["file"], []string{"id", "family_code", "full_name"}, &issues, person)
		return d, issues
	}
	ReadCSV("persons.csv", files["persons"], []string{"id", "full_name"}, &issues, person)
	ReadCSV("parent_child.csv", files["parentChild"], []string{"parent_id", "child_id", "relationship_type"}, &issues,
		func(get func(string) string, _ int) error {
			f := &fields{get: get}
			l := impLink{Parent: f.id("parent_id"), Child: f.id("child_id"), Type: get("relationship_type"),
				Lineage: f.boolean("is_lineage_parent"), Order: f.optInt("child_order"),
				Verification: or(get("verification_status"), "unverified"),
				Status:       or(get("adoption_status"), "active"), Display: f.boolean("is_display_parent")}
			if l.Type != "biological" && l.Type != "adoptive" {
				f.fail("relationship_type")
			}
			d.Links = append(d.Links, l)
			return f.err
		})
	ReadCSV("marriages.csv", files["marriages"], []string{"person_1_id", "person_2_id", "person_1_order", "person_2_order"}, &issues,
		func(get func(string) string, _ int) error {
			f := &fields{get: get}
			m := model.Marriage{
				MarriageKeys: model.MarriageKeys{Person1ID: f.id("person_1_id"), Person2ID: f.id("person_2_id")},
				MarriageInput: model.MarriageInput{
					Person1Order: int(f.id("person_1_order")), Person2Order: int(f.id("person_2_order")),
					MarriageDate: f.date("marriage_date"), DivorceDate: f.date("divorce_date"),
					Status: or(get("status"), "married")},
			}
			if get("code_anchor_person_id") != "" {
				a := f.id("code_anchor_person_id")
				m.CodeAnchorPersonID = &a
			}
			d.Marriages = append(d.Marriages, m)
			return f.err
		})
	return d, issues
}

var spouseCode = regexp.MustCompile(`^(?:(.+)-)?M([0-9]+)$`)

// proposeRelations mengusulkan relasi dari pola kode (mode single).
func proposeRelations(tx *gorm.DB, rows []impPerson) (links []impLink, marriages []model.Marriage, err error) {
	var all []model.Person
	var set model.FamilySettings
	if err = tx.Find(&all).Error; err != nil {
		return
	}
	if err = tx.First(&set).Error; err != nil {
		return
	}
	byCode := map[string]int64{"": set.RootPersonID}
	for _, p := range all {
		if p.FamilyCode != nil {
			byCode[*p.FamilyCode] = p.ID
		}
	}
	for _, p := range rows {
		if p.Code != nil {
			byCode[*p.Code] = p.ID
		}
	}
	for _, p := range rows {
		if p.Code == nil {
			continue
		}
		code, prefix := *p.Code, ""
		sp := spouseCode.FindStringSubmatch(code)
		var last string
		if sp != nil {
			prefix, last = sp[1], sp[2]
		} else if i := strings.LastIndex(code, "-"); i >= 0 {
			prefix, last = code[:i], code[i+1:]
		} else {
			last = code
		}
		other, ok := byCode[prefix]
		n, convErr := strconv.Atoi(last)
		if !ok || convErr != nil {
			return nil, nil, Invalid("kode tidak dapat dihubungkan: " + code)
		}
		if sp != nil {
			marriages = append(marriages, model.Marriage{
				MarriageKeys:       model.MarriageKeys{Person1ID: other, Person2ID: p.ID},
				MarriageInput:      model.MarriageInput{Person1Order: n, Person2Order: 1, Status: "married"},
				CodeAnchorPersonID: &other})
		} else {
			links = append(links, impLink{Parent: other, Child: p.ID, Type: "biological",
				Lineage: true, Order: &n, Verification: "needs_review"})
		}
	}
	return
}

func applyImport(tx *gorm.DB, d *Dataset, warn *[]Issue) error {
	var existing []model.Person
	if err := tx.Find(&existing).Error; err != nil {
		return err
	}
	names := map[int64]string{}
	for _, p := range existing {
		names[p.ID] = p.FullName
	}
	var fresh []impPerson
	for _, r := range d.Persons {
		if name, ok := names[r.ID]; ok {
			if name != r.Name {
				return Invalid(fmt.Sprintf("ID %d sudah dipakai oleh %s", r.ID, name))
			}
			*warn = append(*warn, Issue{"persons", 0, fmt.Sprintf("ID %d sudah ada, dilewati", r.ID)})
			continue
		}
		p := model.Person{ID: r.ID, PersonInput: model.PersonInput{FullName: r.Name, City: r.City, IsDeceased: r.Deceased}}
		if err := tx.Create(&p).Error; err != nil {
			return err
		}
		fresh = append(fresh, r)
	}
	if err := tx.Exec("SELECT setval(pg_get_serial_sequence('persons','id'), (SELECT max(id) FROM persons))").Error; err != nil {
		return err
	}

	links, marriages := d.Links, d.Marriages
	if d.Single {
		var err error
		if links, marriages, err = proposeRelations(tx, fresh); err != nil {
			return err
		}
		*warn = append(*warn, Issue{"file", 0, "relasi diusulkan dari kode, periksa sebelum commit"})
	}

	bio := map[int64][]impLink{}
	var children []int64
	for _, l := range links {
		if l.Type == "adoptive" {
			a := model.Adoption{
				AdoptionKeys: model.AdoptionKeys{ParentID: l.Parent, ChildID: l.Child},
				AdoptionInput: model.AdoptionInput{Status: l.Status, IsDisplayParent: l.Display,
					DisplayOrder: l.Order, VerificationStatus: l.Verification}}
			if err := tx.Create(&a).Error; err != nil {
				return err
			}
			continue
		}
		if bio[l.Child] == nil {
			children = append(children, l.Child)
		}
		bio[l.Child] = append(bio[l.Child], l)
	}
	for _, child := range children {
		ls := bio[child]
		if len(ls) > 2 || (len(ls) == 2 && ls[0].Parent == ls[1].Parent) {
			return Invalid(fmt.Sprintf("anak %d: orang tua biologis tidak valid", child))
		}
		g := model.ParentageGroup{GroupInput: model.GroupInput{Parent1ID: ls[0].Parent}}
		if len(ls) == 2 {
			a, b := ls[0], ls[1]
			if !sameInt(a.Order, b.Order) || a.Verification != b.Verification || (a.Lineage && b.Lineage) {
				return Invalid(fmt.Sprintf("anak %d: data ayah dan ibu tidak konsisten", child))
			}
			p1, p2 := min(a.Parent, b.Parent), max(a.Parent, b.Parent)
			g.Parent1ID, g.Parent2ID = p1, &p2
		}
		for _, l := range ls {
			if l.Lineage {
				id := l.Parent
				g.LineageParentID = &id
			}
		}
		var found []model.ParentageGroup
		if err := tx.Where("parent_1_id = ? AND parent_2_id IS NOT DISTINCT FROM ?", g.Parent1ID, g.Parent2ID).
			Find(&found).Error; err != nil {
			return err
		}
		if len(found) == 0 {
			if err := tx.Create(&g).Error; err != nil {
				return err
			}
		} else {
			old := found[0].LineageParentID
			if old != nil && g.LineageParentID != nil && *old != *g.LineageParentID {
				return Invalid(fmt.Sprintf("anak %d: lineage parent bentrok", child))
			}
			g.ID = found[0].ID
		}
		c := model.GroupChild{ChildID: child, ParentageGroupID: g.ID,
			ChildInput: model.ChildInput{ChildOrder: ls[0].Order, VerificationStatus: ls[0].Verification}}
		if err := tx.Create(&c).Error; err != nil {
			return err
		}
	}
	for _, m := range marriages {
		// salin agar ID tidak terbawa dari preview ke commit
		if err := tx.Create(&m).Error; err != nil {
			return err
		}
	}

	if err := Recompute(tx); err != nil {
		return err
	}
	for _, r := range fresh {
		if r.Mode == "manual" && r.Code != nil {
			if err := tx.Model(&model.Person{}).Where("id = ?", r.ID).
				Updates(map[string]any{"code_mode": "manual", "family_code": r.Code}).Error; err != nil {
				return err
			}
		}
	}
	if err := Recompute(tx); err != nil {
		return err
	}
	for _, r := range fresh {
		var p model.Person
		if err := tx.First(&p, r.ID).Error; err != nil {
			return err
		}
		if r.Role != "" && (p.FamilyRole == nil || *p.FamilyRole != r.Role) {
			*warn = append(*warn, Issue{"persons", 0, fmt.Sprintf("ID %d: family_role berbeda dari hasil hitung", r.ID)})
		}
		if r.Code != nil && (p.FamilyCode == nil || *p.FamilyCode != *r.Code) {
			*warn = append(*warn, Issue{"persons", 0, fmt.Sprintf("ID %d: family_code berbeda dari hasil hitung", r.ID)})
		}
	}
	return nil
}

func sameInt(a, b *int) bool { return (a == nil && b == nil) || (a != nil && b != nil && *a == *b) }

func (s *Service) PreviewImport(ctx context.Context, d *Dataset, issues []Issue) (*ImportPreview, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return nil, err
	}
	out := &ImportPreview{ImportID: hex.EncodeToString(b), Errors: issues, Warnings: []Issue{}, Changes: []Change{},
		Summary: map[string]int{"persons": len(d.Persons), "parentChild": len(d.Links), "marriages": len(d.Marriages)}}
	if len(issues) > 0 {
		return out, nil
	}
	res, err := s.Mutate(ctx, Opts{DryRun: true}, func(tx *gorm.DB) (any, error) {
		return nil, applyImport(tx, d, &out.Warnings)
	})
	if err != nil {
		e := Translate(err)
		if e.Status == 500 {
			return nil, err
		}
		out.Errors = append(out.Errors, Issue{"", 0, e.Message})
		return out, nil
	}
	out.Changes, out.CanCommit = res.Changes, true
	token := ""
	if res.PreviewToken != nil {
		token = *res.PreviewToken
	}
	s.imports.Range(func(k, v any) bool { // buang preview lama
		if time.Since(v.(*pendingImport).created) > time.Hour {
			s.imports.Delete(k)
		}
		return true
	})
	s.imports.Store(out.ImportID, &pendingImport{d, token, time.Now()})
	return out, nil
}

func (s *Service) CommitImport(ctx context.Context, id string) (*Result, error) {
	v, ok := s.imports.Load(id)
	if !ok {
		return nil, &Error{Status: 404, Code: "NOT_FOUND", Message: "Preview import tidak ditemukan"}
	}
	p := v.(*pendingImport)
	var warn []Issue
	res, err := s.Mutate(ctx, Opts{Token: p.token}, func(tx *gorm.DB) (any, error) {
		return nil, applyImport(tx, p.data, &warn)
	})
	if err == nil {
		s.imports.Delete(id)
	}
	return res, err
}
