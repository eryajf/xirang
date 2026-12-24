package migration

import (
	"testing"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func TestDictionaryMenuRepairsButtonsWithoutOverwriting(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&Menu{}); err != nil {
		t.Fatal(err)
	}
	root := Menu{Type: "DIRECTORY", Name: "System", Status: "ENABLED"}
	if err := db.Create(&root).Error; err != nil {
		t.Fatal(err)
	}
	if err := ensureDictionaryMenu(db); err != nil {
		t.Fatal(err)
	}
	var page, kept Menu
	if err := db.Where("name = ?", "SystemDictionary").First(&page).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Where("name = ?", "SystemDictionarycreate").First(&kept).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Model(&page).Updates(map[string]any{"title": "自定义", "icon": "", "status": "DISABLED"}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Model(&kept).Updates(map[string]any{"title": "自定义按钮", "status": "DISABLED"}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Where("name IN ?", []string{"SystemDictionaryupdate", "SystemDictionarydelete"}).Delete(&Menu{}).Error; err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		if err := ensureDictionaryMenu(db); err != nil {
			t.Fatal(err)
		}
	}
	var buttons []Menu
	if err := db.Where("parent_id = ?", page.ID).Find(&buttons).Error; err != nil {
		t.Fatal(err)
	}
	if len(buttons) != 3 {
		t.Fatalf("buttons=%d", len(buttons))
	}
	if err := db.First(&page, page.ID).Error; err != nil {
		t.Fatal(err)
	}
	if page.Title != "自定义" || page.Status != "DISABLED" || page.Icon == "" {
		t.Fatalf("page overwritten: %+v", page)
	}
	for _, button := range buttons {
		if button.Name == kept.Name && (button.ID != kept.ID || button.Title != "自定义按钮" || button.Status != "DISABLED") {
			t.Fatalf("button overwritten: %+v", button)
		}
		if button.Type != "BUTTON" || button.ParentID == nil || *button.ParentID != page.ID {
			t.Fatal("invalid repaired button")
		}
	}
}
