package system

import (
	"github.com/eryajf/xirang/migration"
	"gorm.io/gorm"
)

func syncReferenceMenus(db *gorm.DB, enabled bool) error {
	return migration.SyncReferenceMenus(db, enabled)
}
func seedArtReferenceMenus(tx *gorm.DB) error { return migration.SeedReferenceMenus(tx) }
