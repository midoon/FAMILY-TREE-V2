package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"family-tree-backend/internal/model"

	"reflect"
	"sort"
	"sync"

	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"

	"family-tree-backend/internal/family"
)

type Service struct {
	DB      *gorm.DB
	imports sync.Map // importId -> *pendingImport
}

func New(db *gorm.DB) *Service { return &Service{DB: db} }

type Error struct {
	Status  int     `json:"-"`
	Code    string  `json:"code"`
	Message string  `json:"message"`
	Preview *Result `json:"preview,omitempty"`
}

func (e *Error) Error() string { return e.Message }

func Invalid(msg string) error { return &Error{Status: 422, Code: "INVALID", Message: msg} }

// Translate mengubah error database menjadi error API tanpa membocorkan detail internal.
func Translate(err error) *Error {
	var e *Error
	if errors.As(err, &e) {
		return e
	}
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return &Error{Status: 404, Code: "NOT_FOUND", Message: "Data tidak ditemukan"}
	}
	var pg *pgconn.PgError
	if errors.As(err, &pg) {
		switch pg.Code {
		case "23505":
			if pg.ConstraintName == "uq_persons_family_code" {
				return &Error{Status: 409, Code: "CODE_CONFLICT", Message: "Family Code sudah dipakai"}
			}
			return &Error{Status: 409, Code: "DUPLICATE", Message: "Data duplikat: " + pg.ConstraintName}
		case "23503":
			return &Error{Status: 409, Code: "IN_USE", Message: "Data masih dipakai atau referensi tidak ada"}
		case "23514", "23502", "22001", "P0001":
			return &Error{Status: 422, Code: "INVALID", Message: pg.Message}
		}
	}
	return &Error{Status: 500, Code: "INTERNAL", Message: "Kesalahan server"}
}

type Change struct {
	PersonID      int64   `json:"personId"`
	FullName      string  `json:"fullName"`
	OldRole       *string `json:"oldRole"`
	NewRole       *string `json:"newRole"`
	OldCode       *string `json:"oldCode"`
	NewCode       *string `json:"newCode"`
	OldGeneration *int    `json:"oldGeneration"`
	NewGeneration *int    `json:"newGeneration"`
}

type Result struct {
	Applied      bool     `json:"applied"`
	PreviewToken *string  `json:"previewToken"`
	Data         any      `json:"data"`
	Changes      []Change `json:"changes"`
}

type Opts struct {
	DryRun bool
	Token  string
}

const lockKey = 741300

// Locked menjalankan operasi tulis satu per satu dalam transaksi.
func (s *Service) Locked(ctx context.Context, fn func(*gorm.DB) error) error {
	return s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec("SELECT pg_advisory_xact_lock(?)", lockKey).Error; err != nil {
			return err
		}
		return fn(tx)
	})
}

var errRollback = errors.New("rollback")

// Mutate: ubah data, hitung ulang, validasi, lalu preview atau commit.
func (s *Service) Mutate(ctx context.Context, o Opts, fn func(*gorm.DB) (any, error)) (*Result, error) {
	res := &Result{Changes: []Change{}}
	err := s.Locked(ctx, func(tx *gorm.DB) error {
		var before []model.Person
		if err := tx.Find(&before).Error; err != nil {
			return err
		}
		data, err := fn(tx)
		if err != nil {
			return err
		}
		if err := Recompute(tx); err != nil {
			return err
		}
		// paksa semua validasi tertunda berjalan sekarang, juga saat preview
		if err := tx.Exec("SET CONSTRAINTS ALL IMMEDIATE").Error; err != nil {
			return err
		}
		var after []model.Person
		if err := tx.Order("id").Find(&after).Error; err != nil {
			return err
		}
		res.Changes = diff(before, after)

		var token string
		if len(res.Changes) > 0 {
			b, err := json.Marshal(res.Changes)
			if err != nil {
				return err
			}
			sum := sha256.Sum256(b)
			token = hex.EncodeToString(sum[:])
			res.PreviewToken = &token
		}
		if o.DryRun {
			return errRollback
		}
		if token != o.Token && token != "" {
			return &Error{Status: 409, Code: "PREVIEW_REQUIRED", Message: "Tinjau preview lalu kirim previewToken", Preview: res}
		}
		res.Data, res.Applied = data, true
		return nil
	})
	if errors.Is(err, errRollback) {
		return res, nil
	}
	if err != nil {
		return nil, err
	}
	return res, nil
}

func diff(before, after []model.Person) []Change {
	old := map[int64]model.Person{}
	for _, p := range before {
		old[p.ID] = p
	}
	out := []Change{}
	for _, n := range after {
		o := old[n.ID]
		if !reflect.DeepEqual(o.FamilyRole, n.FamilyRole) || !reflect.DeepEqual(o.FamilyCode, n.FamilyCode) ||
			!reflect.DeepEqual(o.Generation, n.Generation) {
			out = append(out, Change{n.ID, n.FullName, o.FamilyRole, n.FamilyRole,
				o.FamilyCode, n.FamilyCode, o.Generation, n.Generation})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].PersonID < out[j].PersonID })
	return out
}

func Load(tx *gorm.DB) (*family.Data, error) {
	var set model.FamilySettings
	d := &family.Data{}
	if err := tx.First(&set).Error; err != nil {
		return nil, Invalid("Root belum dibuat, jalankan seeds/root.sql")
	}
	d.RootID = set.RootPersonID
	if err := tx.Order("id").Find(&d.Persons).Error; err != nil {
		return nil, err
	}
	byOrder := func(db *gorm.DB) *gorm.DB { return db.Order("child_order, child_id") }
	if err := tx.Preload("Children", byOrder).Order("id").Find(&d.Groups).Error; err != nil {
		return nil, err
	}
	return d, tx.Order("id").Find(&d.Marriages).Error
}

// Recompute menyimpan hanya baris yang berubah.
func Recompute(tx *gorm.DB) error {
	d, err := Load(tx)
	if err != nil {
		return err
	}
	persons := map[int64]model.Person{}
	for _, p := range d.Persons {
		persons[p.ID] = p
	}
	lineage := map[int64]*int64{}
	for _, g := range d.Groups {
		lineage[g.ID] = g.LineageParentID
	}
	anchors := map[int64]*int64{}
	for _, m := range d.Marriages {
		anchors[m.ID] = m.CodeAnchorPersonID
	}

	family.Compute(d)

	for _, g := range d.Groups {
		if !reflect.DeepEqual(lineage[g.ID], g.LineageParentID) {
			if err := tx.Model(&model.ParentageGroup{}).Where("id = ?", g.ID).
				Update("lineage_parent_id", g.LineageParentID).Error; err != nil {
				return err
			}
		}
	}
	// kosongkan anchor lama dulu agar indeks unik menantu tidak bentrok
	for _, set := range []bool{false, true} {
		for _, m := range d.Marriages {
			a := m.CodeAnchorPersonID
			if (a != nil) == set && !reflect.DeepEqual(anchors[m.ID], a) {
				if err := tx.Model(&model.Marriage{}).Where("id = ?", m.ID).
					Update("code_anchor_person_id", a).Error; err != nil {
					return err
				}
			}
		}
	}
	for _, p := range d.Persons {
		if reflect.DeepEqual(persons[p.ID], p) {
			continue
		}
		if err := tx.Model(&model.Person{}).Where("id = ?", p.ID).Updates(map[string]any{
			"family_role": p.FamilyRole, "family_code": p.FamilyCode,
			"generation": p.Generation, "code_mode": p.CodeMode,
		}).Error; err != nil {
			return err
		}
	}
	return nil
}

// Decorate mengisi displayName.
func Decorate(db *gorm.DB, people []model.Person) error {
	var set model.FamilySettings
	if err := db.Limit(1).Find(&set).Error; err != nil {
		return err
	}
	for i := range people {
		p := &people[i]
		p.DisplayName = p.FullName
		if p.FamilyRole != nil && p.ID != set.RootPersonID {
			p.DisplayName += " (" + *p.FamilyRole + ")"
		}
		if p.IsDeceased {
			p.DisplayName += " (Alm)"
		}
	}
	return nil
}
