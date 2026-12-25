// Package family menghitung lineage, anchor, role, kode, dan generation (ERD 4.2).
package family

import (
	"family-tree-backend/internal/model"
	"fmt"
	"sort"
)

type Data struct {
	RootID    int64
	Persons   []model.Person
	Groups    []model.ParentageGroup // Children harus terisi
	Marriages []model.Marriage
}

func ptr[T any](v T) *T { return &v }

// Compute mengubah d secara langsung.
func Compute(d *Data) {
	people := map[int64]*model.Person{}
	for i := range d.Persons {
		people[d.Persons[i].ID] = &d.Persons[i]
	}

	// Keturunan biologis: telusuri lewat salah satu orang tua.
	kids := map[int64][]int64{}
	for _, g := range d.Groups {
		for _, c := range g.Children {
			kids[g.Parent1ID] = append(kids[g.Parent1ID], c.ChildID)
			if g.Parent2ID != nil {
				kids[*g.Parent2ID] = append(kids[*g.Parent2ID], c.ChildID)
			}
		}
	}
	blood := map[int64]bool{d.RootID: true}
	for queue := []int64{d.RootID}; len(queue) > 0; queue = queue[1:] {
		for _, k := range kids[queue[0]] {
			if !blood[k] {
				blood[k] = true
				queue = append(queue, k)
			}
		}
	}

	// Lineage parent: hanya diisi/diganti jika kosong atau tidak valid.
	// Jika kedua orang tua A dan belum dipilih, dibiarkan kosong (ditolak database).
	for i := range d.Groups {
		g := &d.Groups[i]
		if l := g.LineageParentID; l != nil && blood[*l] {
			continue
		}
		g.LineageParentID = nil
		a1 := blood[g.Parent1ID]
		a2 := g.Parent2ID != nil && blood[*g.Parent2ID]
		if a1 && !a2 {
			g.LineageParentID = ptr(g.Parent1ID)
		} else if a2 && !a1 {
			g.LineageParentID = ptr(*g.Parent2ID)
		}
	}

	// Role
	inLaw := map[int64]bool{}
	for _, m := range d.Marriages {
		if blood[m.Person1ID] && !blood[m.Person2ID] {
			inLaw[m.Person2ID] = true
		}
		if blood[m.Person2ID] && !blood[m.Person1ID] {
			inLaw[m.Person1ID] = true
		}
	}
	for _, p := range people {
		switch {
		case blood[p.ID]:
			p.FamilyRole = ptr("A")
		case inLaw[p.ID]:
			p.FamilyRole = ptr("M")
		default:
			p.FamilyRole, p.FamilyCode, p.Generation, p.CodeMode = nil, nil, nil, "auto"
		}
	}

	// Anchor: pertahankan yang valid, lalu pilih pernikahan paling awal.
	anchored := map[int64]bool{}
	other := func(m model.Marriage, id int64) int64 {
		if m.Person1ID == id {
			return m.Person2ID
		}
		return m.Person1ID
	}
	for i := range d.Marriages {
		m := &d.Marriages[i]
		if a := m.CodeAnchorPersonID; a != nil {
			s := other(*m, *a)
			if blood[*a] && inLaw[s] && !anchored[s] {
				anchored[s] = true
			} else {
				m.CodeAnchorPersonID = nil
			}
		}
	}
	order := make([]int, len(d.Marriages))
	for i := range order {
		order[i] = i
	}
	sort.SliceStable(order, func(i, j int) bool {
		a, b := d.Marriages[order[i]], d.Marriages[order[j]]
		if a.MarriageDate != nil && b.MarriageDate != nil && !a.MarriageDate.Equal(b.MarriageDate.Time) {
			return a.MarriageDate.Before(b.MarriageDate.Time)
		}
		// tanpa tanggal: urutan pernikahan menantu, lalu ID
		ord := func(m model.Marriage) int {
			if inLaw[m.Person1ID] {
				return m.Person1Order
			}
			return m.Person2Order
		}
		if ord(a) != ord(b) {
			return ord(a) < ord(b)
		}
		return a.ID < b.ID
	})
	for _, i := range order {
		m := &d.Marriages[i]
		for _, a := range []int64{m.Person1ID, m.Person2ID} {
			if s := other(*m, a); blood[a] && inLaw[s] && !anchored[s] {
				m.CodeAnchorPersonID = ptr(a)
				anchored[s] = true
			}
		}
	}

	// Kode keturunan, mengikuti lineage parent.
	if root := people[d.RootID]; root != nil {
		root.FamilyCode, root.Generation, root.CodeMode = nil, ptr(0), "auto"
	}
	lineage := map[int64][]model.GroupChild{}
	for _, g := range d.Groups {
		if g.LineageParentID != nil {
			lineage[*g.LineageParentID] = append(lineage[*g.LineageParentID], g.Children...)
		}
	}
	for queue := []int64{d.RootID}; len(queue) > 0; queue = queue[1:] {
		parent := people[queue[0]]
		if parent == nil || parent.Generation == nil {
			continue
		}
		for _, c := range lineage[parent.ID] {
			p := people[c.ChildID]
			if p == nil {
				continue
			}
			p.Generation = ptr(*parent.Generation + 1)
			if p.CodeMode != "manual" {
				p.FamilyCode = nil
				if c.ChildOrder != nil {
					suffix := fmt.Sprintf("%02d", *c.ChildOrder)
					if parent.ID == d.RootID {
						p.FamilyCode = ptr(suffix)
					} else if parent.FamilyCode != nil {
						p.FamilyCode = ptr(*parent.FamilyCode + "-" + suffix)
					}
				}
			}
			queue = append(queue, p.ID)
		}
	}

	// Kode menantu.
	done := map[int64]bool{}
	for _, m := range d.Marriages {
		if m.CodeAnchorPersonID == nil {
			continue
		}
		a := people[*m.CodeAnchorPersonID]
		s := people[other(m, a.ID)]
		n := m.Person1Order
		if m.Person2ID == a.ID {
			n = m.Person2Order
		}
		done[s.ID] = true
		s.Generation = a.Generation
		if s.CodeMode == "manual" {
			continue
		}
		s.FamilyCode = nil
		if a.ID == d.RootID {
			s.FamilyCode = ptr(fmt.Sprintf("M%d", n))
		} else if a.FamilyCode != nil {
			s.FamilyCode = ptr(fmt.Sprintf("%s-M%d", *a.FamilyCode, n))
		}
	}
	for id := range inLaw {
		if p := people[id]; p != nil && !done[id] {
			p.FamilyCode, p.Generation = nil, nil
		}
	}
}
