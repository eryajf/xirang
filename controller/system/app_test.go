package system

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func newCoreTestApp(t *testing.T) *App {
	t.Helper()
	t.Setenv("ENABLE_DEMO_DATA", "false")
	return newTestApp(t)
}

func newTestApp(t *testing.T) *App {
	t.Helper()
	t.Setenv("DATABASE_DRIVER", "sqlite3")
	t.Setenv("DATABASE_SOURCE", filepath.Join(t.TempDir(), "xirang.db"))
	t.Setenv("UPLOAD_DIR", filepath.Join(t.TempDir(), "uploads"))
	t.Setenv("JWT_KEY", "unit-test-signing-secret-with-at-least-32-bytes")
	t.Setenv("INITIAL_ADMIN_PASSWORD", "Admin@123456")
	t.Setenv("SYSTEM_MODE", "test")
	web := fstest.MapFS{
		"ui/dist/index.html":    &fstest.MapFile{Data: []byte("<!doctype html><title>XiRang</title>")},
		"ui/dist/assets/app.js": &fstest.MapFile{Data: []byte("console.log('xirang')")},
	}
	components := map[string]string{
		"/dashboard/console":                   "src/views/dashboard/console/index.vue",
		"/dashboard/analysis":                  "src/views/dashboard/analysis/index.vue",
		"/dashboard/ecommerce":                 "src/views/dashboard/ecommerce/index.vue",
		"/template/cards":                      "src/views/template/cards/index.vue",
		"/template/banners":                    "src/views/template/banners/index.vue",
		"/template/charts":                     "src/views/template/charts/index.vue",
		"/template/map":                        "src/views/template/map/index.vue",
		"/template/chat":                       "src/views/template/chat/index.vue",
		"/template/calendar":                   "src/views/template/calendar/index.vue",
		"/template/pricing":                    "src/views/template/pricing/index.vue",
		"/widgets/icon":                        "src/views/widgets/icon/index.vue",
		"/widgets/image-crop":                  "src/views/widgets/image-crop/index.vue",
		"/widgets/excel":                       "src/views/widgets/excel/index.vue",
		"/widgets/video":                       "src/views/widgets/video/index.vue",
		"/widgets/count-to":                    "src/views/widgets/count-to/index.vue",
		"/widgets/wang-editor":                 "src/views/widgets/wang-editor/index.vue",
		"/widgets/watermark":                   "src/views/widgets/watermark/index.vue",
		"/widgets/context-menu":                "src/views/widgets/context-menu/index.vue",
		"/widgets/qrcode":                      "src/views/widgets/qrcode/index.vue",
		"/widgets/drag":                        "src/views/widgets/drag/index.vue",
		"/widgets/text-scroll":                 "src/views/widgets/text-scroll/index.vue",
		"/widgets/fireworks":                   "src/views/widgets/fireworks/index.vue",
		"/examples/permission/switch-role":     "src/views/examples/permission/switch-role/index.vue",
		"/examples/permission/button-auth":     "src/views/examples/permission/button-auth/index.vue",
		"/examples/permission/page-visibility": "src/views/examples/permission/page-visibility/index.vue",
		"/examples/tabs":                       "src/views/examples/tabs/index.vue",
		"/examples/tables/basic":               "src/views/examples/tables/basic.vue",
		"/examples/tables":                     "src/views/examples/tables/index.vue",
		"/examples/forms":                      "src/views/examples/forms/index.vue",
		"/examples/forms/search-bar":           "src/views/examples/forms/search-bar.vue",
		"/examples/tables/tree":                "src/views/examples/tables/tree.vue",
		"/examples/socket-chat":                "src/views/examples/socket-chat/index.vue",
		"/system/user":                         "src/views/system/user/index.vue",
		"/system/role":                         "src/views/system/role/index.vue",
		"/system/menu":                         "src/views/system/menu/index.vue",
		"/system/department":                   "src/views/system/department/index.vue",
		"/system/dictionary":                   "src/views/system/dictionary/index.vue",
		"/system/file":                         "src/views/system/file/index.vue",
		"/system/api-resource":                 "src/views/system/api-resource/index.vue",
		"/system/operation-log":                "src/views/system/operation-log/index.vue",
		"/system/settings":                     "src/views/system/settings/index.vue",
		"/system/user-center":                  "src/views/system/user-center/index.vue",
	}
	payload, _ := json.Marshal(components)
	sum := sha256.Sum256(payload)
	manifest, _ := json.Marshal(componentManifest{Version: 1, Hash: hex.EncodeToString(sum[:]), Components: components})
	web["ui/dist/component-manifest.json"] = &fstest.MapFile{Data: manifest}
	app, err := New(fs.FS(web))
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	return app
}

func performJSON(app *App, method, target string, body any, headers map[string]string) *httptest.ResponseRecorder {
	var payload bytes.Buffer
	if body != nil {
		_ = json.NewEncoder(&payload).Encode(body)
	}
	req := httptest.NewRequest(method, target, &payload)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for key, value := range headers {
		req.Header.Set(key, value)
	}
	response := httptest.NewRecorder()
	app.Handler().ServeHTTP(response, req)
	return response
}

func TestAuthenticationAndRoutesSmoke(t *testing.T) {
	app := newTestApp(t)
	login := performJSON(app, http.MethodPost, "/api/v1/auth/login", map[string]string{"username": "admin", "password": "Admin@123456"}, nil)
	if login.Code != http.StatusOK {
		t.Fatalf("login status = %d, body = %s", login.Code, login.Body.String())
	}
	var response struct {
		Data struct {
			AccessToken string `json:"accessToken"`
		} `json:"data"`
	}
	if err := json.Unmarshal(login.Body.Bytes(), &response); err != nil || response.Data.AccessToken == "" {
		t.Fatalf("login response has no access token: %v, %s", err, login.Body.String())
	}
	headers := map[string]string{"Authorization": "Bearer " + response.Data.AccessToken}
	me := performJSON(app, http.MethodGet, "/api/v1/auth/me", nil, headers)
	if me.Code != http.StatusOK ||
		!bytes.Contains(me.Body.Bytes(), []byte(`"userName":"admin"`)) ||
		!bytes.Contains(me.Body.Bytes(), []byte(`"displayName":"Administrator"`)) ||
		!bytes.Contains(me.Body.Bytes(), []byte(`"status":"ENABLED"`)) {
		t.Fatalf("me response = %d %s", me.Code, me.Body.String())
	}
	routes := performJSON(app, http.MethodGet, "/api/v1/auth/me/routes", nil, headers)
	if routes.Code != http.StatusOK || !bytes.Contains(routes.Body.Bytes(), []byte(`"component":"/system/user"`)) {
		t.Fatalf("routes response = %d %s", routes.Code, routes.Body.String())
	}
	var activeAPIs int64
	if err := app.db.Model(&APIResource{}).Where("lifecycle = ?", "ACTIVE").Count(&activeAPIs).Error; err != nil || activeAPIs == 0 {
		t.Fatalf("seeded ACTIVE API count = %d, err = %v", activeAPIs, err)
	}
	var demoUsers, demoRoles, demoDictionaries int64
	if err := app.db.Model(&User{}).Where("username LIKE ?", "demo_%").Count(&demoUsers).Error; err != nil {
		t.Fatal(err)
	}
	if err := app.db.Model(&Role{}).Where("code IN ?", []string{"demo_viewer", "demo_operator"}).Count(&demoRoles).Error; err != nil {
		t.Fatal(err)
	}
	if err := app.db.Model(&DictionaryType{}).Where("code IN ?", []string{"user_status", "user_gender", "user_type"}).Count(&demoDictionaries).Error; err != nil {
		t.Fatal(err)
	}
	if demoUsers != 18 || demoRoles != 2 || demoDictionaries != 3 {
		t.Fatalf("demo seed counts users=%d roles=%d dictionaries=%d", demoUsers, demoRoles, demoDictionaries)
	}
}

func TestDemoDataCanBeDisabled(t *testing.T) {
	t.Setenv("ENABLE_DEMO_DATA", "false")
	app := newTestApp(t)
	defer app.Close()
	var count int64
	if err := app.db.Model(&User{}).Where("username LIKE ?", "demo_%").Count(&count).Error; err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("demo users seeded while disabled: %d", count)
	}
}

func TestReferenceMenusCanBeDisabledAndRestored(t *testing.T) {
	t.Setenv("ENABLE_REFERENCE_MENUS", "false")
	app := newCoreTestApp(t)
	var disabled int64
	if err := app.db.Model(&Menu{}).Where("name IN ? AND status = ?", []string{"Dashboard", "Template", "Widgets", "Examples"}, "DISABLED").Count(&disabled).Error; err != nil {
		t.Fatal(err)
	}
	if disabled != 4 {
		t.Fatalf("disabled reference roots = %d, want 4", disabled)
	}
	login := performJSON(app, http.MethodPost, "/api/v1/auth/login", map[string]string{"username": "admin", "password": "Admin@123456"}, nil)
	var response struct {
		Data struct {
			AccessToken string `json:"accessToken"`
		} `json:"data"`
	}
	if err := json.Unmarshal(login.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	routes := performJSON(app, http.MethodGet, "/api/v1/auth/me/routes", nil, map[string]string{"Authorization": "Bearer " + response.Data.AccessToken})
	if routes.Code != http.StatusOK || bytes.Contains(routes.Body.Bytes(), []byte(`"name":"Dashboard"`)) {
		t.Fatalf("reference menus remain visible: %d %s", routes.Code, routes.Body.String())
	}
	if err := app.Close(); err != nil {
		t.Fatal(err)
	}

	t.Setenv("ENABLE_REFERENCE_MENUS", "true")
	restored, err := New(app.webFS)
	if err != nil {
		t.Fatal(err)
	}
	defer restored.Close()
	var enabled int64
	if err := restored.db.Model(&Menu{}).Where("name IN ? AND status = ?", []string{"Dashboard", "Template", "Widgets", "Examples"}, "ENABLED").Count(&enabled).Error; err != nil {
		t.Fatal(err)
	}
	if enabled != 4 {
		t.Fatalf("enabled reference roots = %d, want 4", enabled)
	}
}

func TestHealthAndReadiness(t *testing.T) {
	app := newCoreTestApp(t)
	defer app.Close()
	for _, target := range []string{"/healthz", "/readyz"} {
		response := performJSON(app, http.MethodGet, target, nil, nil)
		if response.Code != http.StatusOK {
			t.Fatalf("%s status = %d, body = %s", target, response.Code, response.Body.String())
		}
	}
}

func TestNewCanStartTwiceAgainstTheSameSQLiteDatabase(t *testing.T) {
	first := newCoreTestApp(t)
	var menuCountBefore int64
	if err := first.db.Model(&Menu{}).Count(&menuCountBefore).Error; err != nil {
		t.Fatal(err)
	}
	var existingHome Menu
	if err := first.db.Where("name = ?", "SystemUser").First(&existingHome).Error; err != nil {
		t.Fatal(err)
	}
	if err := first.db.Model(&SystemSetting{}).Where("id = ?", 1).Update("default_home_menu_id", existingHome.ID).Error; err != nil {
		t.Fatal(err)
	}
	second, err := New(first.webFS)
	if err != nil {
		t.Fatalf("second New() against the same database failed: %v", err)
	}
	var migrationCount, adminCount, menuCountAfter int64
	if err := second.db.Model(&SchemaMigration{}).Count(&migrationCount).Error; err != nil {
		t.Fatal(err)
	}
	if migrationCount != 11 {
		t.Fatalf("schema migration count = %d, want 11", migrationCount)
	}
	if err := second.db.Model(&User{}).Where("username = ?", "admin").Count(&adminCount).Error; err != nil {
		t.Fatal(err)
	}
	if adminCount != 1 {
		t.Fatalf("admin seed count = %d, want 1", adminCount)
	}
	if err := second.db.Model(&Menu{}).Count(&menuCountAfter).Error; err != nil {
		t.Fatal(err)
	}
	if menuCountAfter != menuCountBefore {
		t.Fatalf("menu seeds are not idempotent: before=%d after=%d", menuCountBefore, menuCountAfter)
	}
	var existingSetting SystemSetting
	if err := second.db.First(&existingSetting, 1).Error; err != nil {
		t.Fatal(err)
	}
	if existingSetting.DefaultHomeMenuID == nil || *existingSetting.DefaultHomeMenuID != existingHome.ID {
		t.Fatalf("existing default home was overwritten: got=%v want=%d", existingSetting.DefaultHomeMenuID, existingHome.ID)
	}
}

func TestMigration7RestoresUserCenterRouteIdempotently(t *testing.T) {
	app := newCoreTestApp(t)
	if err := app.db.Where("name = ?", "UserCenter").Delete(&Menu{}).Error; err != nil {
		t.Fatal(err)
	}
	if err := app.db.Delete(&SchemaMigration{}, "version = ?", 7).Error; err != nil {
		t.Fatal(err)
	}
	if err := migrate(app.db); err != nil {
		t.Fatal(err)
	}
	if err := migrate(app.db); err != nil {
		t.Fatalf("repeat migration 7: %v", err)
	}
	var route Menu
	if err := app.db.Where("name = ?", "UserCenter").First(&route).Error; err != nil {
		t.Fatal(err)
	}
	if route.Component != "/system/user-center" || route.Path != "/system/user-center" || !route.Hidden {
		t.Fatalf("unexpected user center route: %+v", route)
	}
	var count int64
	if err := app.db.Model(&SchemaMigration{}).Where("version = ?", 7).Count(&count).Error; err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("migration 7 count = %d, want 1", count)
	}
}

func TestReferenceMenusAndArtRouteMetadata(t *testing.T) {
	app := newCoreTestApp(t)
	var roots []Menu
	if err := app.db.Where("parent_id IS NULL").Order("sort,id").Find(&roots).Error; err != nil {
		t.Fatal(err)
	}
	expectedRoots := map[string]struct {
		title    string
		sort     int
		redirect string
	}{
		"Dashboard": {"仪表盘", 10, "/dashboard/console"},
		"Template":  {"模板中心", 20, "/template/cards"},
		"Widgets":   {"组件中心", 30, "/widgets/icon"},
		"Examples":  {"功能示例", 40, "/examples/permission/switch-role"},
	}
	for name, expected := range expectedRoots {
		found := false
		for _, root := range roots {
			if root.Name == name {
				found = true
				if root.Title != expected.title || root.Sort != expected.sort || root.Path != "/"+strings.ToLower(name) || root.Redirect != expected.redirect {
					t.Fatalf("root %s metadata = title:%q sort:%d path:%q redirect:%q", name, root.Title, root.Sort, root.Path, root.Redirect)
				}
			}
		}
		if !found {
			t.Fatalf("reference root %s was not seeded", name)
		}
	}
	var systemRoot Menu
	if err := app.db.Where("name = ?", "System").First(&systemRoot).Error; err != nil || systemRoot.Sort != 100 {
		t.Fatalf("System root sort=%d err=%v", systemRoot.Sort, err)
	}
	assertMenuChildCount(t, app, "Dashboard", 3)
	assertMenuChildCount(t, app, "Template", 7)
	assertMenuChildCount(t, app, "Widgets", 13)
	assertMenuChildCount(t, app, "Examples", 8)
	assertMenuChildCount(t, app, "Permission", 3)
	assertMenuChildCount(t, app, "PermissionButtonAuth", 8)

	var menus []Menu
	if err := app.db.Where("status = ?", "ENABLED").Order("sort,id").Find(&menus).Error; err != nil {
		t.Fatal(err)
	}
	routes := buildArtRoutes(menus)
	dashboard := requireArtRoute(t, routes, "Dashboard")
	if dashboard["component"] != "/index/index" || dashboard["redirect"] != "/dashboard/console" {
		t.Fatalf("root Dashboard directory does not use Layout: %#v", dashboard)
	}
	for name, redirect := range map[string]string{
		"Template": "/template/cards",
		"Widgets":  "/widgets/icon",
		"Examples": "/examples/permission/switch-role",
	} {
		if route := requireArtRoute(t, routes, name); route["redirect"] != redirect {
			t.Fatalf("route %s redirect = %#v, want %s", name, route["redirect"], redirect)
		}
	}
	console := requireArtRoute(t, routes, "Console")
	consoleMeta := console["meta"].(gin.H)
	if console["path"] != "console" || console["component"] != "/dashboard/console" || consoleMeta["fixedTab"] != true {
		t.Fatalf("Console route metadata = %#v", console)
	}
	pricing := requireArtRoute(t, routes, "Pricing")
	if pricing["meta"].(gin.H)["isFullPage"] != true {
		t.Fatalf("Pricing isFullPage metadata = %#v", pricing["meta"])
	}
	fireworks := requireArtRoute(t, routes, "Fireworks")
	if fireworks["meta"].(gin.H)["showTextBadge"] != "Hot" {
		t.Fatalf("Fireworks badge metadata = %#v", fireworks["meta"])
	}
	permission := requireArtRoute(t, routes, "Permission")
	if permission["path"] != "permission" || permission["component"] == "/index/index" || permission["redirect"] != "/examples/permission/switch-role" {
		t.Fatalf("nested Permission directory incorrectly uses Layout: %#v", permission)
	}
	buttonPage := requireArtRoute(t, routes, "PermissionButtonAuth")
	if buttonPage["path"] != "button-auth" {
		t.Fatalf("third-level PermissionButtonAuth path = %#v", buttonPage["path"])
	}
	authList, ok := buttonPage["meta"].(gin.H)["authList"].([]gin.H)
	if !ok || len(authList) != 8 {
		t.Fatalf("PermissionButtonAuth authList = %#v", buttonPage["meta"])
	}
	expectedMarks := []string{"add", "edit", "delete", "export", "view", "publish", "config", "manage"}
	for index, mark := range expectedMarks {
		if authList[index]["authMark"] != mark {
			t.Fatalf("authList[%d] = %#v, want %s", index, authList[index], mark)
		}
	}
	element := requireArtRoute(t, routes, "ElementUI")
	if meta := element["meta"].(gin.H); element["path"] != "/outside/iframe/elementui" || meta["isIframe"] != true || meta["link"] != "https://element-plus.org/zh-CN/component/overview.html" {
		t.Fatalf("ElementUI iframe metadata = %#v", meta)
	}
	for name, expectedPath := range map[string]string{"Console": "/dashboard/console", "Permission": "/examples/permission", "PermissionButtonAuth": "/examples/permission/button-auth"} {
		if fullPath, ok := normalizedArtRoutePath(routes, name, ""); !ok || fullPath != expectedPath {
			t.Fatalf("normalized route path for %s = %q, want %q", name, fullPath, expectedPath)
		}
	}
	var setting SystemSetting
	if err := app.db.First(&setting, 1).Error; err != nil || setting.DefaultHomeMenuID == nil || *setting.DefaultHomeMenuID != consoleMenuID(t, app) {
		t.Fatalf("default home is not Console: id=%v err=%v", setting.DefaultHomeMenuID, err)
	}
}

func TestDirectoryRedirectFallsBackToFirstAccessiblePage(t *testing.T) {
	examplesID := uint(1)
	tabsID := uint(2)
	routes := buildArtRoutes([]Menu{
		{BaseModel: BaseModel{ID: examplesID}, Type: "DIRECTORY", Name: "Examples", Title: "功能示例", Path: "/examples", Redirect: "/examples/permission/switch-role", Status: "ENABLED"},
		{BaseModel: BaseModel{ID: tabsID}, ParentID: &examplesID, Type: "PAGE", Name: "Tabs", Title: "标签页", Path: "/examples/tabs", Component: "/examples/tabs", Status: "ENABLED"},
	})
	examples := requireArtRoute(t, routes, "Examples")
	if examples["redirect"] != "/examples/tabs" {
		t.Fatalf("inaccessible explicit redirect was not replaced: %#v", examples)
	}
}

func TestReferencePageComponentsExistInManifest(t *testing.T) {
	app := newCoreTestApp(t)
	var pages []Menu
	if err := app.db.Where("type = ? AND path NOT LIKE ?", "PAGE", "/system/%").Find(&pages).Error; err != nil {
		t.Fatal(err)
	}
	for _, page := range pages {
		if _, exists := app.components[page.Component]; !exists {
			t.Errorf("reference page %s component %q is missing from manifest", page.Name, page.Component)
		}
	}
}

func TestReferenceMenuSeedRejectsNameConflict(t *testing.T) {
	app := newCoreTestApp(t)
	if err := app.db.Model(&Menu{}).Where("name = ?", "Dashboard").Update("title", "冲突标题").Error; err != nil {
		t.Fatal(err)
	}
	err := app.db.Transaction(seedArtReferenceMenus)
	if err == nil || !strings.Contains(err.Error(), "conflicts with existing menu metadata") {
		t.Fatalf("reference menu name conflict was not rejected: %v", err)
	}
}

func TestMigration5UpgradesExistingSQLiteIdempotently(t *testing.T) {
	db := newVersion4MenuDatabase(t)
	if err := migrate(db); err != nil {
		t.Fatalf("migrate existing version 4 database: %v", err)
	}
	for _, column := range []string{"fixed_tab", "is_full_page", "text_badge"} {
		if !db.Migrator().HasColumn(&Menu{}, column) {
			t.Fatalf("migration 5 did not add menus.%s", column)
		}
	}
	if err := migrate(db); err != nil {
		t.Fatalf("repeat migration after version 5: %v", err)
	}
	var migrationCount, menuCount int64
	if err := db.Model(&SchemaMigration{}).Where("version = ?", 5).Count(&migrationCount).Error; err != nil {
		t.Fatal(err)
	}
	if migrationCount != 1 {
		t.Fatalf("migration 5 count = %d, want 1", migrationCount)
	}
	if err := db.Model(&Menu{}).Count(&menuCount).Error; err != nil {
		t.Fatal(err)
	}
	if menuCount != 46 {
		t.Fatalf("reference menu count after repeated migration = %d, want 46", menuCount)
	}
}

func TestMigration6BackfillsReferenceRedirectsIdempotently(t *testing.T) {
	db := newVersion4MenuDatabase(t)
	if err := migrate(db); err != nil {
		t.Fatal(err)
	}
	if err := db.Model(&Menu{}).Where("name IN ?", []string{"Dashboard", "Template", "Widgets", "Examples"}).Update("redirect", "").Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Delete(&SchemaMigration{}, "version = ?", 6).Error; err != nil {
		t.Fatal(err)
	}
	if err := migrate(db); err != nil {
		t.Fatalf("migration 6 backfill: %v", err)
	}
	if err := migrate(db); err != nil {
		t.Fatalf("repeat migration 6: %v", err)
	}
	for name, redirect := range map[string]string{
		"Dashboard": "/dashboard/console",
		"Template":  "/template/cards",
		"Widgets":   "/widgets/icon",
		"Examples":  "/examples/permission/switch-role",
	} {
		var menu Menu
		if err := db.Where("name = ?", name).First(&menu).Error; err != nil {
			t.Fatal(err)
		}
		if menu.Redirect != redirect {
			t.Errorf("%s redirect = %q, want %q", name, menu.Redirect, redirect)
		}
	}
	var count int64
	if err := db.Model(&SchemaMigration{}).Where("version = ?", 6).Count(&count).Error; err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("migration 6 count = %d, want 1", count)
	}
}

func TestMigration6DoesNotBackfillRepurposedReferenceDirectory(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*testing.T, *gorm.DB)
	}{
		{
			name: "custom path",
			mutate: func(t *testing.T, db *gorm.DB) {
				if err := db.Model(&Menu{}).Where("name = ?", "Dashboard").Update("path", "/custom/dashboard").Error; err != nil {
					t.Fatal(err)
				}
			},
		},
		{
			name: "custom component",
			mutate: func(t *testing.T, db *gorm.DB) {
				if err := db.Model(&Menu{}).Where("name = ?", "Dashboard").Update("component", "/custom/layout").Error; err != nil {
					t.Fatal(err)
				}
			},
		},
		{
			name: "moved below another directory",
			mutate: func(t *testing.T, db *gorm.DB) {
				var parent Menu
				if err := db.Where("name = ?", "Template").First(&parent).Error; err != nil {
					t.Fatal(err)
				}
				if err := db.Model(&Menu{}).Where("name = ?", "Dashboard").Update("parent_id", parent.ID).Error; err != nil {
					t.Fatal(err)
				}
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			db := newVersion4MenuDatabase(t)
			if err := migrate(db); err != nil {
				t.Fatal(err)
			}
			if err := db.Model(&Menu{}).Where("name = ?", "Dashboard").Update("redirect", "").Error; err != nil {
				t.Fatal(err)
			}
			test.mutate(t, db)
			if err := db.Delete(&SchemaMigration{}, "version = ?", 6).Error; err != nil {
				t.Fatal(err)
			}
			if err := migrate(db); err != nil {
				t.Fatalf("rerun migration 6: %v", err)
			}
			var dashboard Menu
			if err := db.Where("name = ?", "Dashboard").First(&dashboard).Error; err != nil {
				t.Fatal(err)
			}
			if dashboard.Redirect != "" {
				t.Fatalf("repurposed Dashboard redirect was overwritten with %q", dashboard.Redirect)
			}
		})
	}
}

func TestMigration6PreservesAdministratorRedirect(t *testing.T) {
	db := newVersion4MenuDatabase(t)
	if err := migrate(db); err != nil {
		t.Fatal(err)
	}
	const customRedirect = "/dashboard/analysis"
	if err := db.Model(&Menu{}).Where("name = ?", "Dashboard").Update("redirect", customRedirect).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Delete(&SchemaMigration{}, "version = ?", 6).Error; err != nil {
		t.Fatal(err)
	}
	if err := migrate(db); err != nil {
		t.Fatalf("rerun migration 6: %v", err)
	}
	var dashboard Menu
	if err := db.Where("name = ?", "Dashboard").First(&dashboard).Error; err != nil {
		t.Fatal(err)
	}
	if dashboard.Redirect != customRedirect {
		t.Fatalf("administrator redirect = %q, want %q", dashboard.Redirect, customRedirect)
	}
}

func TestMigration5NameConflictRollsBackTransaction(t *testing.T) {
	db := newVersion4MenuDatabase(t)
	conflict := legacyVersion4Menu{Type: "PAGE", Name: "Fireworks", Title: "已有菜单", Path: "/custom/fireworks", Component: "/custom/fireworks", Status: "ENABLED"}
	if err := db.Create(&conflict).Error; err != nil {
		t.Fatal(err)
	}
	if err := migrate(db); err == nil || !strings.Contains(err.Error(), "conflicts with existing menu metadata") {
		t.Fatalf("migration 5 conflict error = %v", err)
	}
	var migrationCount, dashboardCount, conflictCount int64
	if err := db.Model(&SchemaMigration{}).Where("version = ?", 5).Count(&migrationCount).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Model(&Menu{}).Where("name = ?", "Dashboard").Count(&dashboardCount).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Model(&Menu{}).Where("id = ? AND title = ?", conflict.ID, conflict.Title).Count(&conflictCount).Error; err != nil {
		t.Fatal(err)
	}
	if migrationCount != 0 || dashboardCount != 0 || conflictCount != 1 {
		t.Fatalf("conflicting migration was not atomic: migration=%d dashboard=%d conflict=%d", migrationCount, dashboardCount, conflictCount)
	}
}

func newVersion4MenuDatabase(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := openDatabase(Config{DatabaseDriver: "sqlite3", DatabaseSource: filepath.Join(t.TempDir(), "version4.db")})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&SchemaMigration{}, &legacyVersion4Menu{}); err != nil {
		t.Fatal(err)
	}
	for _, column := range []string{"fixed_tab", "is_full_page", "text_badge"} {
		if db.Migrator().HasColumn(&legacyVersion4Menu{}, column) {
			t.Fatalf("version 4 fixture unexpectedly contains menus.%s", column)
		}
	}
	for version := uint(1); version <= 4; version++ {
		if err := db.Create(&SchemaMigration{Version: version, AppliedAt: time.Now().UTC()}).Error; err != nil {
			t.Fatal(err)
		}
	}
	return db
}

type legacyVersion4Menu struct {
	BaseModel
	ParentID    *uint   `gorm:"index;uniqueIndex:idx_menu_parent_auth;uniqueIndex:idx_menu_parent_path"`
	Type        string  `gorm:"size:16;index;not null;check:chk_menus_type,type IN ('DIRECTORY','PAGE','IFRAME','EXTERNAL','BUTTON')"`
	Name        string  `gorm:"size:64;uniqueIndex;not null"`
	Title       string  `gorm:"size:64;not null"`
	Path        string  `gorm:"size:255"`
	PathKey     *string `gorm:"size:255;uniqueIndex:idx_menu_parent_path"`
	Component   string  `gorm:"size:255"`
	Icon        string  `gorm:"size:128"`
	AuthMark    string  `gorm:"size:128;index"`
	AuthKey     *string `gorm:"size:128;uniqueIndex:idx_menu_parent_auth"`
	ExternalURL string  `gorm:"size:512"`
	Redirect    string  `gorm:"size:255"`
	Sort        int     `gorm:"not null;default:0"`
	Hidden      bool    `gorm:"not null;default:false"`
	KeepAlive   bool    `gorm:"not null;default:false"`
	Status      string  `gorm:"size:16;index;not null;check:chk_menus_status,status IN ('ENABLED','DISABLED')"`
}

func (legacyVersion4Menu) TableName() string { return "menus" }

func requireArtRoute(t *testing.T, routes []gin.H, name string) gin.H {
	t.Helper()
	for _, route := range routes {
		if route["name"] == name {
			return route
		}
		if children, ok := route["children"].([]gin.H); ok {
			if found := findArtRoute(children, name); found != nil {
				return found
			}
		}
	}
	t.Fatalf("Art route %s not found", name)
	return nil
}

func findArtRoute(routes []gin.H, name string) gin.H {
	for _, route := range routes {
		if route["name"] == name {
			return route
		}
		if children, ok := route["children"].([]gin.H); ok {
			if found := findArtRoute(children, name); found != nil {
				return found
			}
		}
	}
	return nil
}

func normalizedArtRoutePath(routes []gin.H, name, parentPath string) (string, bool) {
	for _, route := range routes {
		path, _ := route["path"].(string)
		fullPath := path
		if path != "" && !strings.HasPrefix(path, "/") {
			fullPath = strings.TrimSuffix(parentPath, "/") + "/" + strings.TrimPrefix(path, "/")
		}
		if route["name"] == name {
			return fullPath, true
		}
		if children, ok := route["children"].([]gin.H); ok {
			if found, exists := normalizedArtRoutePath(children, name, fullPath); exists {
				return found, true
			}
		}
	}
	return "", false
}

func consoleMenuID(t *testing.T, app *App) uint {
	t.Helper()
	var console Menu
	if err := app.db.Where("name = ?", "Console").First(&console).Error; err != nil {
		t.Fatal(err)
	}
	return console.ID
}

func assertMenuChildCount(t *testing.T, app *App, parentName string, want int64) {
	t.Helper()
	var parent Menu
	if err := app.db.Where("name = ?", parentName).First(&parent).Error; err != nil {
		t.Fatal(err)
	}
	var count int64
	if err := app.db.Model(&Menu{}).Where("parent_id = ?", parent.ID).Count(&count).Error; err != nil {
		t.Fatal(err)
	}
	if count != want {
		t.Fatalf("%s child count=%d, want %d", parentName, count, want)
	}
}

func TestFallbackSemantics(t *testing.T) {
	app := newCoreTestApp(t)
	apiMissing := performJSON(app, http.MethodGet, "/api", nil, nil)
	if apiMissing.Code != http.StatusNotFound || !bytes.Contains(apiMissing.Body.Bytes(), []byte(`"key":"API_NOT_FOUND"`)) {
		t.Fatalf("API fallback = %d %s", apiMissing.Code, apiMissing.Body.String())
	}
	deepLink := performJSON(app, http.MethodGet, "/system/user", nil, map[string]string{"Accept": "text/html"})
	if deepLink.Code != http.StatusOK || !bytes.Contains(deepLink.Body.Bytes(), []byte("XiRang")) {
		t.Fatalf("SPA fallback = %d %s", deepLink.Code, deepLink.Body.String())
	}
	nonHTML := performJSON(app, http.MethodGet, "/system/user", nil, map[string]string{"Accept": "application/json"})
	if nonHTML.Code != http.StatusNotFound {
		t.Fatalf("non-HTML fallback status = %d", nonHTML.Code)
	}
}

func TestUnclassifiedAPIFailsClosedAndIsDiscovered(t *testing.T) {
	app := newCoreTestApp(t)
	app.engine.GET("/api/v1/raw-route", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"unsafe": true}) })
	response := performJSON(app, http.MethodGet, "/api/v1/raw-route", nil, nil)
	if response.Code != http.StatusForbidden || !bytes.Contains(response.Body.Bytes(), []byte(`"key":"UNCLASSIFIED_API"`)) {
		t.Fatalf("unclassified route = %d %s", response.Code, response.Body.String())
	}
	items, _ := app.routeSnapshot()
	found := false
	for _, item := range items {
		if item.Path == "/api/v1/raw-route" && item.AccessType == "UNCLASSIFIED" {
			found = true
		}
	}
	if !found {
		t.Fatal("unclassified runtime route was not discovered")
	}
	login := loginAs(t, app, "admin", "Admin@123456")
	preview := authenticatedRequest(app, http.MethodGet, "/api/v1/api-resources/reconcile/preview", nil, login)
	if preview.Code != http.StatusOK {
		t.Fatalf("reconcile preview failed: %d %s", preview.Code, preview.Body.String())
	}
	var payload struct {
		Data struct {
			Added        []APIResource `json:"added"`
			Unclassified []APIResource `json:"unclassified"`
		} `json:"data"`
	}
	if err := json.Unmarshal(preview.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if len(payload.Data.Unclassified) != 1 || payload.Data.Unclassified[0].Path != "/api/v1/raw-route" {
		t.Fatalf("unclassified preview grouping = %#v", payload.Data)
	}
	for _, item := range payload.Data.Added {
		if item.Path == "/api/v1/raw-route" {
			t.Fatalf("unclassified route was also reported as added: %#v", item)
		}
	}
}
