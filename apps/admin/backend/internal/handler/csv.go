package handler

import (
	"archive/zip"
	"bytes"
	"encoding/csv"
	"family-tree-backend/internal/model"
	"family-tree-backend/internal/service"
	"io"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

func (h *H) importPreview(r *http.Request) (int, any, error) {
	if err := r.ParseMultipartForm(10 << 20); err != nil {
		return 0, nil, bad("form multipart tidak valid")
	}
	files := map[string]io.Reader{}
	for _, name := range []string{"file", "persons", "parentChild", "marriages"} {
		if f, _, err := r.FormFile(name); err == nil {
			defer f.Close()
			files[name] = f
		}
	}
	data, issues := service.ParseImport(r.FormValue("mode"), files)
	out, err := h.s.PreviewImport(r.Context(), data, issues)
	return 200, out, err
}

func (h *H) importCommit(r *http.Request) (int, any, error) {
	res, err := h.s.CommitImport(r.Context(), mux.Vars(r)["importToken"])
	return 200, res, err
}

func str(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func num[T int | int64](n *T) string {
	if n == nil {
		return ""
	}
	return strconv.FormatInt(int64(*n), 10)
}

func date(d *model.Date) string {
	if d == nil {
		return ""
	}
	return d.Format("2006-01-02")
}

func toCSV(rows [][]string) ([]byte, error) {
	var b bytes.Buffer
	err := csv.NewWriter(&b).WriteAll(rows)
	return b.Bytes(), err
}

func (h *H) export(w http.ResponseWriter, r *http.Request) {
	data, name, kind, err := h.buildExport(r)
	if err != nil {
		fail(w, err)
		return
	}
	w.Header().Set("Content-Type", kind)
	w.Header().Set("Content-Disposition", `attachment; filename="`+name+`"`)
	_, _ = w.Write(data)
}

func (h *H) buildExport(r *http.Request) ([]byte, string, string, error) {
	db := h.db(r)
	d, err := service.Load(db)
	if err != nil {
		return nil, "", "", err
	}
	id := func(n int64) string { return strconv.FormatInt(n, 10) }

	if r.URL.Query().Get("mode") == "single" {
		rows := [][]string{{"id", "family_code", "full_name", "city"}}
		for _, p := range d.Persons {
			rows = append(rows, []string{id(p.ID), str(p.FamilyCode), p.FullName, str(p.City)})
		}
		b, err := toCSV(rows)
		return b, "silsilah.csv", "text/csv; charset=utf-8", err
	}

	persons := [][]string{{"id", "family_code", "full_name", "city", "family_role", "is_deceased", "code_mode"}}
	for _, p := range d.Persons {
		persons = append(persons, []string{id(p.ID), str(p.FamilyCode), p.FullName, str(p.City),
			str(p.FamilyRole), strconv.FormatBool(p.IsDeceased), p.CodeMode})
	}
	links := [][]string{{"parent_id", "child_id", "relationship_type", "is_lineage_parent", "child_order",
		"verification_status", "adoption_status", "is_display_parent"}}
	for _, g := range d.Groups {
		parents := []int64{g.Parent1ID}
		if g.Parent2ID != nil {
			parents = append(parents, *g.Parent2ID)
		}
		for _, c := range g.Children {
			for _, p := range parents {
				lineage := g.LineageParentID != nil && *g.LineageParentID == p
				links = append(links, []string{id(p), id(c.ChildID), "biological", strconv.FormatBool(lineage),
					num(c.ChildOrder), c.VerificationStatus, "", ""})
			}
		}
	}
	var adoptions []model.Adoption
	if err := db.Order("id").Find(&adoptions).Error; err != nil {
		return nil, "", "", err
	}
	for _, a := range adoptions {
		links = append(links, []string{id(a.ParentID), id(a.ChildID), "adoptive", "false", num(a.DisplayOrder),
			a.VerificationStatus, a.Status, strconv.FormatBool(a.IsDisplayParent)})
	}
	marriages := [][]string{{"person_1_id", "person_2_id", "person_1_order", "person_2_order", "marriage_date",
		"divorce_date", "status", "code_anchor_person_id"}}
	for _, m := range d.Marriages {
		marriages = append(marriages, []string{id(m.Person1ID), id(m.Person2ID), strconv.Itoa(m.Person1Order),
			strconv.Itoa(m.Person2Order), date(m.MarriageDate), date(m.DivorceDate), m.Status, num(m.CodeAnchorPersonID)})
	}

	var out bytes.Buffer
	z := zip.NewWriter(&out)
	for _, f := range []struct {
		name string
		rows [][]string
	}{{"persons.csv", persons}, {"parent_child.csv", links}, {"marriages.csv", marriages}} {
		w, err := z.Create(f.name)
		if err != nil {
			return nil, "", "", err
		}
		b, err := toCSV(f.rows)
		if err != nil {
			return nil, "", "", err
		}
		if _, err := w.Write(b); err != nil {
			return nil, "", "", err
		}
	}
	err = z.Close()
	return out.Bytes(), "silsilah-backup.zip", "application/zip", err
}
