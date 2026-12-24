package migration

import (
	"testing"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func TestSeedDemoDepartmentsOnlyForEmptyCatalog(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&Department{}); err != nil {
		t.Fatal(err)
	}
	if err := seedDemoDepartments(db); err != nil {
		t.Fatal(err)
	}
	var departments []Department
	if err := db.Order("sort,id").Find(&departments).Error; err != nil {
		t.Fatal(err)
	}
	if len(departments) != 8 {
		t.Fatalf("department count = %d, want 8", len(departments))
	}
	var headquarters Department
	if err := db.Where("code = ?", "xirang").First(&headquarters).Error; err != nil {
		t.Fatal(err)
	}
	var engineering Department
	if err := db.Where("code = ?", "engineering-a").First(&engineering).Error; err != nil {
		t.Fatal(err)
	}
	if engineering.ParentID == nil || *engineering.ParentID == headquarters.ID {
		t.Fatal("engineering-a must be nested below 技术中心")
	}
	if err := seedDemoDepartments(db); err != nil {
		t.Fatal(err)
	}
	var count int64
	if err := db.Model(&Department{}).Count(&count).Error; err != nil {
		t.Fatal(err)
	}
	if count != 8 {
		t.Fatalf("repeat seed changed department count to %d", count)
	}
}

func TestSeedDemoDepartmentsPreservesExistingCatalog(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&Department{}); err != nil {
		t.Fatal(err)
	}
	existing := Department{Name: "自定义部门", Code: "custom", Status: "ENABLED"}
	if err := db.Create(&existing).Error; err != nil {
		t.Fatal(err)
	}
	if err := seedDemoDepartments(db); err != nil {
		t.Fatal(err)
	}
	var count int64
	if err := db.Model(&Department{}).Count(&count).Error; err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("existing catalog was changed; count = %d", count)
	}
}
