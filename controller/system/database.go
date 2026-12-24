package system

import (
	"github.com/eryajf/xirang/migration"
	"github.com/eryajf/xirang/public/common"
	"gorm.io/gorm"
)

func openDatabase(cfg Config) (*gorm.DB, error) { return common.OpenDatabase(cfg) }
func migrate(db *gorm.DB) error                 { return migration.Apply(db) }
func seed(db *gorm.DB, cfg Config) error        { return migration.Seed(db, cfg) }
func seedDemoAPIPermissions(db *gorm.DB) error  { return migration.SeedDemoAPIPermissions(db) }
