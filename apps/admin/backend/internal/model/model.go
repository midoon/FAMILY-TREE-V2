package model

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"time"
)

type Date struct{ time.Time }

func (d Date) MarshalJSON() ([]byte, error) { return json.Marshal(d.Format(time.DateOnly)) }

func (d *Date) UnmarshalJSON(b []byte) error {
	var s string
	if err := json.Unmarshal(b, &s); err != nil {
		return err
	}
	t, err := time.Parse(time.DateOnly, s)
	d.Time = t
	return err
}

func (d *Date) Scan(v any) error {
	t, ok := v.(time.Time)
	if !ok {
		return fmt.Errorf("tanggal tidak valid: %T", v)
	}
	d.Time = t
	return nil
}

func (d Date) Value() (driver.Value, error) { return d.Time, nil }

type PersonInput struct {
	FullName   string  `json:"fullName"`
	City       *string `json:"city"`
	IsDeceased bool    `json:"isDeceased"`
}

type Person struct {
	ID       int64  `json:"id" gorm:"primaryKey"`
	PublicID string `json:"publicId" gorm:"->"`
	PersonInput
	FamilyRole  *string   `json:"familyRole"`
	FamilyCode  *string   `json:"familyCode"`
	CodeMode    string    `json:"codeMode" gorm:"default:auto"`
	Generation  *int      `json:"generation"`
	DisplayName string    `json:"displayName" gorm:"-"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

func (Person) TableName() string { return "persons" }

type FamilySettings struct {
	ID           int16
	RootPersonID int64
}

func (FamilySettings) TableName() string { return "family_settings" }

type GroupInput struct {
	Parent1ID       int64  `json:"parent1Id" gorm:"column:parent_1_id"`
	Parent2ID       *int64 `json:"parent2Id" gorm:"column:parent_2_id"`
	LineageParentID *int64 `json:"lineageParentId"`
}

type ParentageGroup struct {
	ID int64 `json:"id" gorm:"primaryKey"`
	GroupInput
	Children []GroupChild `json:"children" gorm:"foreignKey:ParentageGroupID"`
}

func (ParentageGroup) TableName() string { return "parentage_groups" }

type ChildInput struct {
	ChildOrder         *int   `json:"childOrder"`
	VerificationStatus string `json:"verificationStatus"`
}

type GroupChild struct {
	ChildID          int64  `json:"childId" gorm:"primaryKey;autoIncrement:false"`
	ParentageGroupID int64  `json:"parentageGroupId"`
	LineageParentID  *int64 `json:"-" gorm:"->"` // diisi trigger
	ChildInput
}

func (GroupChild) TableName() string { return "group_children" }

type AdoptionKeys struct {
	ParentID int64 `json:"parentId"`
	ChildID  int64 `json:"childId"`
}

type AdoptionInput struct {
	Status             string `json:"status"`
	IsDisplayParent    bool   `json:"isDisplayParent"`
	DisplayOrder       *int   `json:"displayOrder"`
	VerificationStatus string `json:"verificationStatus"`
}

type Adoption struct {
	ID int64 `json:"id" gorm:"primaryKey"`
	AdoptionKeys
	AdoptionInput
}

func (Adoption) TableName() string { return "adoptions" }

type MarriageKeys struct {
	Person1ID int64 `json:"person1Id" gorm:"column:person_1_id"`
	Person2ID int64 `json:"person2Id" gorm:"column:person_2_id"`
}

type MarriageInput struct {
	Person1Order int    `json:"person1Order" gorm:"column:person_1_order"`
	Person2Order int    `json:"person2Order" gorm:"column:person_2_order"`
	MarriageDate *Date  `json:"marriageDate" gorm:"type:date"`
	DivorceDate  *Date  `json:"divorceDate" gorm:"type:date"`
	Status       string `json:"status"`
}

type Marriage struct {
	ID int64 `json:"id" gorm:"primaryKey"`
	MarriageKeys
	MarriageInput
	CodeAnchorPersonID *int64 `json:"codeAnchorPersonId"`
}

func (Marriage) TableName() string { return "marriages" }

type CodeHistory struct {
	ID        int64     `json:"id"`
	PersonID  int64     `json:"personId"`
	OldCode   *string   `json:"oldCode"`
	NewCode   *string   `json:"newCode"`
	ChangedAt time.Time `json:"changedAt"`
}

func (CodeHistory) TableName() string { return "code_history" }
