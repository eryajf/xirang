package common

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/eryajf/xirang/config"
	"github.com/glebarez/sqlite"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// OpenDatabase creates the configured SQL connection. Schema management is in
// migration; this function never runs AutoMigrate.
func OpenDatabase(cfg config.Config) (*gorm.DB, error) {
	var dialector gorm.Dialector
	switch strings.ToLower(cfg.DatabaseDriver) {
	case "sqlite", "sqlite3":
		if err := os.MkdirAll(filepath.Dir(cfg.DatabaseSource), 0o750); err != nil {
			return nil, fmt.Errorf("create database directory: %w", err)
		}
		dialector = sqlite.Open(cfg.DatabaseSource + "?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)")
	case "mysql":
		dialector = mysql.Open(cfg.DatabaseSource)
	default:
		return nil, fmt.Errorf("unsupported database driver %q", cfg.DatabaseDriver)
	}
	gormConfig := &gorm.Config{}
	if cfg.Mode == "test" {
		gormConfig.Logger = logger.Default.LogMode(logger.Silent)
	}
	return gorm.Open(dialector, gormConfig)
}
