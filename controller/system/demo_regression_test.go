package system

import (
	"net/http"
	"path/filepath"
	"testing"
)

func TestDemoDataDisabledLeavesCatalogsEmpty(t *testing.T) {
	t.Setenv("ENABLE_DEMO_DATA", "false")
	app := newTestApp(t)
	defer app.Close()
	assertEmptyDemoCatalogs(t, app)

	// Exercise actual release configuration and startup against a fresh DB.
	t.Setenv("ENABLE_DEMO_DATA", "")
	t.Setenv("SYSTEM_MODE", "release")
	t.Setenv("COOKIE_SECURE", "true")
	t.Setenv("INITIAL_ADMIN_PASSWORD", "release-test-password-123456")
	t.Setenv("DATABASE_SOURCE", filepath.Join(t.TempDir(), "release.db"))
	release, err := New(app.webFS)
	if err != nil {
		t.Fatal(err)
	}
	defer release.Close()
	assertEmptyDemoCatalogs(t, release)
}

func assertEmptyDemoCatalogs(t *testing.T, app *App) {
	t.Helper()
	for _, model := range []any{&Department{}, &DictionaryType{}, &DictionaryItem{}} {
		var count int64
		if err := app.db.Model(model).Count(&count).Error; err != nil || count != 0 {
			t.Fatalf("%T count=%d err=%v", model, count, err)
		}
	}
	for _, model := range []any{&User{}, &Role{}} {
		var count int64
		if err := app.db.Model(model).Count(&count).Error; err != nil || count != 1 {
			t.Fatalf("only system bootstrap expected: %T count=%d err=%v", model, count, err)
		}
	}
}

func TestEnabledDemoUserRejectsPredictablePassword(t *testing.T) {
	t.Setenv("ENABLE_DEMO_DATA", "true")
	app := newTestApp(t)
	defer app.Close()
	var users []User
	if err := app.db.Where("username LIKE ?", "demo_%").Find(&users).Error; err != nil {
		t.Fatal(err)
	}
	if len(users) != 18 {
		t.Fatalf("demo users=%d", len(users))
	}
	for _, user := range users {
		if user.Status != "DISABLED" || verifyPassword(user.PasswordHash, "disabled-demo-account-"+user.Username) {
			t.Fatalf("unsafe demo credentials for %s", user.Username)
		}
	}
	user := users[0]
	if err := app.db.Model(&user).Update("status", "ENABLED").Error; err != nil {
		t.Fatal(err)
	}
	response := performJSON(app, http.MethodPost, "/api/v1/auth/login", map[string]string{
		"username": user.Username, "password": "disabled-demo-account-" + user.Username,
	}, nil)
	if response.Code != http.StatusUnauthorized {
		t.Fatalf("predictable password accepted: %d %s", response.Code, response.Body.String())
	}
}

func TestDemoSeedRepairsLegacyPasswordAndPreservesCustomPassword(t *testing.T) {
	t.Setenv("ENABLE_DEMO_DATA", "true")
	app := newTestApp(t)
	defer app.Close()
	var legacy, custom User
	if err := app.db.Where("username = ?", "demo_chenxi").First(&legacy).Error; err != nil {
		t.Fatal(err)
	}
	if err := app.db.Where("username = ?", "demo_linwan").First(&custom).Error; err != nil {
		t.Fatal(err)
	}
	legacyHash, err := hashPassword("disabled-demo-account-" + legacy.Username)
	if err != nil {
		t.Fatal(err)
	}
	customHash, err := hashPassword("custom-password-123456")
	if err != nil {
		t.Fatal(err)
	}
	if err := app.db.Model(&legacy).Updates(map[string]any{"password_hash": legacyHash, "status": "ENABLED"}).Error; err != nil {
		t.Fatal(err)
	}
	if err := app.db.Model(&custom).Updates(map[string]any{"password_hash": customHash, "status": "ENABLED"}).Error; err != nil {
		t.Fatal(err)
	}
	legacyLogins := []loginResult{
		loginAs(t, app, legacy.Username, "disabled-demo-account-"+legacy.Username),
		loginAs(t, app, legacy.Username, "disabled-demo-account-"+legacy.Username),
	}
	customLogin := loginAs(t, app, custom.Username, "custom-password-123456")
	version := legacy.AuthVersion
	if err := seed(app.db, app.cfg); err != nil {
		t.Fatal(err)
	}
	if err := app.db.First(&legacy, legacy.ID).Error; err != nil {
		t.Fatal(err)
	}
	if legacy.AuthVersion != version+1 || legacy.Status != "ENABLED" || verifyPassword(legacy.PasswordHash, "disabled-demo-account-"+legacy.Username) {
		t.Fatal("legacy credential was not safely replaced")
	}
	if err := app.db.First(&custom, custom.ID).Error; err != nil {
		t.Fatal(err)
	}
	if custom.PasswordHash != customHash {
		t.Fatal("custom password overwritten")
	}
	if err := seed(app.db, app.cfg); err != nil {
		t.Fatal(err)
	}
	var repeated User
	if err := app.db.First(&repeated, legacy.ID).Error; err != nil {
		t.Fatal(err)
	}
	if repeated.PasswordHash != legacy.PasswordHash || repeated.AuthVersion != legacy.AuthVersion {
		t.Fatal("credential repair is not idempotent")
	}
	for _, login := range legacyLogins {
		response := authenticatedRequest(app, http.MethodGet, "/api/v1/auth/me", nil, login)
		if response.Code != http.StatusUnauthorized {
			t.Fatalf("legacy access token accepted: %d %s", response.Code, response.Body.String())
		}
		// Refresh uses cookies and CSRF, not the invalidated access token.
		login.AccessToken = ""
		response = authenticatedRequest(app, http.MethodPost, "/api/v1/auth/refresh", nil, login)
		if response.Code != http.StatusUnauthorized {
			t.Fatalf("legacy refresh token accepted: %d %s", response.Code, response.Body.String())
		}
	}
	response := authenticatedRequest(app, http.MethodGet, "/api/v1/auth/me", nil, customLogin)
	if response.Code != http.StatusOK {
		t.Fatalf("custom access token invalidated: %d %s", response.Code, response.Body.String())
	}
	customLogin.AccessToken = ""
	response = authenticatedRequest(app, http.MethodPost, "/api/v1/auth/refresh", nil, customLogin)
	if response.Code != http.StatusOK {
		t.Fatalf("custom refresh token invalidated: %d %s", response.Code, response.Body.String())
	}
}

func TestDemoDictionaryCustomizationSurvivesRestart(t *testing.T) {
	t.Setenv("ENABLE_DEMO_DATA", "true")
	app := newTestApp(t)
	defer func() { app.Close() }()
	var typ DictionaryType
	if err := app.db.Where("code = ?", "user_status").First(&typ).Error; err != nil {
		t.Fatal(err)
	}
	if err := app.db.Model(&typ).Updates(map[string]any{"name": "自定义用户状态", "status": "DISABLED"}).Error; err != nil {
		t.Fatal(err)
	}
	// Missing items are still repaired even when the parent was customized.
	if err := app.db.Where("type_id = ? AND value = ?", typ.ID, "DISABLED").Delete(&DictionaryItem{}).Error; err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		webFS := app.webFS
		app.Close()
		restarted, err := New(webFS)
		if err != nil {
			t.Fatalf("restart %d: %v", i, err)
		}
		app = restarted
		var got DictionaryType
		if err := app.db.Where("code = ?", typ.Code).First(&got).Error; err != nil {
			t.Fatal(err)
		}
		if got.ID != typ.ID || got.Name != "自定义用户状态" || got.Status != "DISABLED" {
			t.Fatalf("custom dictionary overwritten: %+v", got)
		}
		var types, items int64
		if err := app.db.Model(&DictionaryType{}).Count(&types).Error; err != nil {
			t.Fatal(err)
		}
		if err := app.db.Model(&DictionaryItem{}).Where("type_id = ?", typ.ID).Count(&items).Error; err != nil {
			t.Fatal(err)
		}
		if types != 3 || items != 2 {
			t.Fatalf("unexpected dictionary counts: types=%d items=%d", types, items)
		}
	}
}

func TestDemoRevocationsSurviveRestart(t *testing.T) {
	t.Setenv("ENABLE_DEMO_DATA", "true")
	app := newTestApp(t)
	defer func() { app.Close() }()
	var role Role
	if err := app.db.Where("code = ?", "demo_viewer").First(&role).Error; err != nil {
		t.Fatal(err)
	}
	// Verify all three relationships were initialized before revoking them.
	for _, model := range []any{&RoleMenuPermission{}, &RoleAPIResource{}, &UserRole{}} {
		var count int64
		if err := app.db.Model(model).Where("role_id = ?", role.ID).Count(&count).Error; err != nil || count == 0 {
			t.Fatalf("missing initial %T: %d %v", model, count, err)
		}
		if err := app.db.Where("role_id = ?", role.ID).Delete(model).Error; err != nil {
			t.Fatal(err)
		}
	}
	for i := 0; i < 2; i++ {
		webFS := app.webFS
		app.Close()
		next, err := New(webFS)
		if err != nil {
			t.Fatal(err)
		}
		app = next
		for _, model := range []any{&RoleMenuPermission{}, &RoleAPIResource{}, &UserRole{}} {
			var count int64
			if err := app.db.Model(model).Where("role_id = ?", role.ID).Count(&count).Error; err != nil || count != 0 {
				t.Fatalf("revoked %T restored: %d %v", model, count, err)
			}
		}
	}
}

func TestAPIRouteMoveRequiresReviewAndPreservesGrants(t *testing.T) {
	for _, method := range []string{http.MethodGet, http.MethodPost} {
		t.Run(method, func(t *testing.T) {
			app := newTestApp(t)
			defer func() { app.Close() }()
			var original APIResource
			if err := app.db.Where("code = ?", "user.read").First(&original).Error; err != nil {
				t.Fatal(err)
			}
			expectedPath, expectedMethod := original.Path, original.Method
			hash, err := hashPassword("route-move-test-password")
			if err != nil {
				t.Fatal(err)
			}
			if err := app.db.Model(&User{}).Where("username = ?", "demo_chenxi").Updates(map[string]any{"status": "ENABLED", "password_hash": hash}).Error; err != nil {
				t.Fatal(err)
			}
			login := loginAs(t, app, "demo_chenxi", "route-move-test-password")
			before := authenticatedRequest(app, http.MethodGet, "/api/v1/users/1", nil, login)
			if before.Code != http.StatusOK {
				t.Fatalf("initial grant not usable: %d", before.Code)
			}
			var grantCount int64
			if err := app.db.Model(&RoleAPIResource{}).Where("api_resource_id = ?", original.ID).Count(&grantCount).Error; err != nil {
				t.Fatal(err)
			}
			if grantCount == 0 {
				t.Fatal("expected initial demo grants")
			}
			// Simulate an older installation whose stable code used a different route.
			if err := app.db.Model(&original).Updates(map[string]any{"method": method, "path": "/api/v0/users/:id", "name": "自定义用户详情", "lifecycle": "OFFLINE"}).Error; err != nil {
				t.Fatal(err)
			}
			for i := 0; i < 2; i++ {
				webFS := app.webFS
				app.Close()
				next, err := New(webFS)
				if err != nil {
					t.Fatalf("restart after route move: %v", err)
				}
				app = next
				var got APIResource
				if err := app.db.Where("code = ?", original.Code).First(&got).Error; err != nil {
					t.Fatal(err)
				}
				if got.ID != original.ID || got.Path != expectedPath || got.Method != expectedMethod || got.Name != "自定义用户详情" || got.Lifecycle != "PENDING_REVIEW" {
					t.Fatalf("unexpected migrated resource: %+v", got)
				}
				response := authenticatedRequest(app, http.MethodGet, "/api/v1/users/1", nil, login)
				if response.Code != http.StatusForbidden {
					t.Fatalf("pending API accessible: %d %s", response.Code, response.Body.String())
				}
				var count int64
				if err := app.db.Model(&RoleAPIResource{}).Where("api_resource_id = ?", original.ID).Count(&count).Error; err != nil || count != grantCount {
					t.Fatalf("historical grants changed: %d %v", count, err)
				}
			}
		})
	}
}

func TestDemoPermissionMigrationPreservesExistingRevocations(t *testing.T) {
	app := newTestApp(t)
	defer app.Close()
	var role Role
	if err := app.db.Where("code = ?", "demo_viewer").First(&role).Error; err != nil {
		t.Fatal(err)
	}
	if err := app.db.Where("role_id = ?", role.ID).Delete(&RoleAPIResource{}).Error; err != nil {
		t.Fatal(err)
	}
	// Recreate the pre-marker schema: existing roles must default to completed.
	if err := app.db.Migrator().DropColumn(&Role{}, "DemoPermissionsPending"); err != nil {
		t.Fatal(err)
	}
	if err := app.db.Exec("DELETE FROM schema_migrations WHERE version = ?", 10).Error; err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		if err := migrate(app.db); err != nil {
			t.Fatal(err)
		}
		if err := seed(app.db, app.cfg); err != nil {
			t.Fatal(err)
		}
		if err := seedDemoAPIPermissions(app.db); err != nil {
			t.Fatal(err)
		}
		var count int64
		if err := app.db.Model(&RoleAPIResource{}).Where("role_id = ?", role.ID).Count(&count).Error; err != nil || count != 0 {
			t.Fatalf("upgrade restored grants: %d %v", count, err)
		}
	}
}

func TestDemoPermissionInitializationResumesAfterInterruption(t *testing.T) {
	app := newTestApp(t)
	defer app.Close()
	var role Role
	if err := app.db.Where("code = ?", "demo_viewer").First(&role).Error; err != nil {
		t.Fatal(err)
	}
	// Model a committed role creation followed by interruption before API grants.
	if err := app.db.Where("role_id = ?", role.ID).Delete(&RoleAPIResource{}).Error; err != nil {
		t.Fatal(err)
	}
	if err := app.db.Model(&role).Update("demo_permissions_pending", true).Error; err != nil {
		t.Fatal(err)
	}
	if err := seedDemoAPIPermissions(app.db); err != nil {
		t.Fatal(err)
	}
	if err := app.db.First(&role, role.ID).Error; err != nil {
		t.Fatal(err)
	}
	if role.DemoPermissionsPending {
		t.Fatal("initialization not marked complete")
	}
	var count int64
	if err := app.db.Model(&RoleAPIResource{}).Where("role_id = ?", role.ID).Count(&count).Error; err != nil || count == 0 {
		t.Fatalf("initialization did not resume: %d %v", count, err)
	}
}
