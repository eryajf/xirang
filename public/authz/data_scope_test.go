package authz

import (
	"testing"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

type scopeDepartment struct {
	ID       uint `gorm:"primaryKey"`
	ParentID *uint
}

func (scopeDepartment) TableName() string { return "departments" }

type scopeRecord struct {
	ID           uint `gorm:"primaryKey"`
	DepartmentID *uint
	OwnerID      uint
}

func TestApplyDepartmentAndChildrenScope(t *testing.T) {
	db := newScopeTestDB(t)
	root := scopeDepartment{}
	if err := db.Create(&root).Error; err != nil {
		t.Fatal(err)
	}
	child := scopeDepartment{ParentID: &root.ID}
	other := scopeDepartment{}
	if err := db.Create(&child).Error; err != nil || db.Create(&other).Error != nil {
		t.Fatal(err)
	}
	if err := db.Create(&[]scopeRecord{
		{DepartmentID: &root.ID, OwnerID: 1},
		{DepartmentID: &child.ID, OwnerID: 2},
		{DepartmentID: &other.ID, OwnerID: 3},
	}).Error; err != nil {
		t.Fatal(err)
	}

	query, err := Apply(db.Model(&scopeRecord{}), Subject{
		UserID:       9,
		DepartmentID: &root.ID,
		RoleScopes:   []string{ScopeDepartmentAndChildren},
	}, "department_id", "owner_id")
	if err != nil {
		t.Fatal(err)
	}
	var records []scopeRecord
	if err := query.Order("id").Find(&records).Error; err != nil {
		t.Fatal(err)
	}
	if len(records) != 2 || records[0].OwnerID != 1 || records[1].OwnerID != 2 {
		t.Fatalf("unexpected scoped records: %#v", records)
	}
}

func TestApplySelfScopeAndEffectiveScope(t *testing.T) {
	db := newScopeTestDB(t)
	if err := db.Create(&[]scopeRecord{{OwnerID: 7}, {OwnerID: 8}}).Error; err != nil {
		t.Fatal(err)
	}
	query, err := Apply(db.Model(&scopeRecord{}), Subject{UserID: 7, RoleScopes: []string{ScopeSelf}}, "department_id", "owner_id")
	if err != nil {
		t.Fatal(err)
	}
	var count int64
	if err := query.Count(&count).Error; err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("expected self scope to return one record, got %d", count)
	}
	if got := EffectiveScope(Subject{RoleScopes: []string{ScopeSelf, ScopeDepartment}}); got != ScopeDepartment {
		t.Fatalf("expected widest assigned scope, got %q", got)
	}
	if got := EffectiveScope(Subject{IsSuper: true, RoleScopes: []string{ScopeSelf}}); got != ScopeAll {
		t.Fatalf("expected super user scope, got %q", got)
	}
}

func newScopeTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&scopeDepartment{}, &scopeRecord{}); err != nil {
		t.Fatal(err)
	}
	return db
}
