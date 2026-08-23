package system

import (
	"os"
	"testing"
)

// TestMySQLMigrationsAndSeed runs only when XIRANG_TEST_MYSQL_DSN points to a
// disposable MySQL schema. CI should provide a dedicated, empty database.
func TestMySQLMigrationsAndSeed(t *testing.T) {
	dsn := os.Getenv("XIRANG_TEST_MYSQL_DSN")
	if dsn == "" {
		t.Skip("XIRANG_TEST_MYSQL_DSN is not configured")
	}
	cfg := Config{
		DatabaseDriver: "mysql",
		DatabaseSource: dsn,
		AdminPassword:  "Admin@123456",
	}
	db, err := openDatabase(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err := migrate(db); err != nil {
		t.Fatal(err)
	}
	if err := migrate(db); err != nil {
		t.Fatalf("repeat migration failed: %v", err)
	}
	if err := seed(db, cfg); err != nil {
		t.Fatal(err)
	}
	for _, model := range []any{&User{}, &Role{}, &Department{}, &Menu{}, &APIResource{}, &SystemSetting{}} {
		if !db.Migrator().HasTable(model) {
			t.Fatalf("missing MySQL table for %T", model)
		}
	}
}
