package family

import (
	"family-tree-backend/internal/model"
	"testing"
)

func group(p1 int64, p2, lineage *int64, child int64, order int) model.ParentageGroup {
	return model.ParentageGroup{
		GroupInput: model.GroupInput{Parent1ID: p1, Parent2ID: p2, LineageParentID: lineage},
		Children:   []model.GroupChild{{ChildID: child, ChildInput: model.ChildInput{ChildOrder: &order}}},
	}
}

func marriage(a, b int64) model.Marriage {
	return model.Marriage{
		MarriageKeys:  model.MarriageKeys{Person1ID: a, Person2ID: b},
		MarriageInput: model.MarriageInput{Person1Order: 1, Person2Order: 1},
	}
}

func TestCompute(t *testing.T) {
	// 1 root, 2 & 3 anak root, 4 pasangan root, 5 menantu, 6 anak angkat, 7 cucu
	d := &Data{RootID: 1}
	for id := int64(1); id <= 7; id++ {
		d.Persons = append(d.Persons, model.Person{ID: id, CodeMode: "auto"})
	}
	d.Groups = []model.ParentageGroup{
		group(1, nil, nil, 2, 1),
		group(1, ptr(int64(4)), nil, 3, 2),
		group(2, ptr(int64(3)), ptr(int64(2)), 7, 1), // sesama keturunan
	}
	d.Marriages = []model.Marriage{marriage(1, 4), marriage(2, 3), marriage(2, 5)}
	Compute(d)

	want := map[int64][2]string{
		1: {"A", ""}, 2: {"A", "01"}, 3: {"A", "02"}, 4: {"M", "M1"},
		5: {"M", "01-M1"}, 6: {"", ""}, 7: {"A", "01-01"},
	}
	str := func(s *string) string {
		if s == nil {
			return ""
		}
		return *s
	}
	for _, p := range d.Persons {
		if got := [2]string{str(p.FamilyRole), str(p.FamilyCode)}; got != want[p.ID] {
			t.Errorf("orang %d: %v, ingin %v", p.ID, got, want[p.ID])
		}
	}
}
