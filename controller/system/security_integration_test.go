package system

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

type loginResult struct {
	AccessToken string
	CSRF        string
	Cookies     []*http.Cookie
}

func loginAs(t *testing.T, app *App, username, password string) loginResult {
	t.Helper()
	response := performJSON(app, http.MethodPost, "/api/v1/auth/login", map[string]string{"username": username, "password": password}, nil)
	if response.Code != http.StatusOK {
		t.Fatalf("login %s failed: %d %s", username, response.Code, response.Body.String())
	}
	var payload struct {
		Data struct {
			AccessToken string `json:"accessToken"`
			CSRF        string `json:"csrfToken"`
		} `json:"data"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	return loginResult{AccessToken: payload.Data.AccessToken, CSRF: payload.Data.CSRF, Cookies: response.Result().Cookies()}
}

func authenticatedRequest(app *App, method, path string, body any, login loginResult) *httptest.ResponseRecorder {
	requestBody := performBody(body)
	request := httptest.NewRequest(method, path, requestBody)
	if body != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	request.Header.Set("Authorization", "Bearer "+login.AccessToken)
	if isMutation(method) {
		request.Header.Set("Origin", "http://localhost:3006")
		request.Header.Set("X-CSRF-Token", login.CSRF)
	}
	for _, cookie := range login.Cookies {
		request.AddCookie(cookie)
	}
	response := httptest.NewRecorder()
	app.Handler().ServeHTTP(response, request)
	return response
}

func performBody(body any) *bytes.Reader { data, _ := json.Marshal(body); return bytes.NewReader(data) }

func TestPasswordChangeRevokesExistingSessions(t *testing.T) {
	app := newCoreTestApp(t)
	login := loginAs(t, app, "admin", "Admin@123456")
	response := authenticatedRequest(app, http.MethodPut, "/api/v1/auth/me/password", map[string]string{
		"currentPassword": "Admin@123456",
		"newPassword":     "UpdatedAdmin@123456",
	}, login)
	if response.Code != http.StatusOK {
		t.Fatalf("password change failed: %d %s", response.Code, response.Body.String())
	}
	me := authenticatedRequest(app, http.MethodGet, "/api/v1/auth/me", nil, login)
	if me.Code != http.StatusUnauthorized {
		t.Fatalf("old access token remained valid: %d %s", me.Code, me.Body.String())
	}
	oldLogin := performJSON(app, http.MethodPost, "/api/v1/auth/login", map[string]string{"username": "admin", "password": "Admin@123456"}, nil)
	if oldLogin.Code != http.StatusUnauthorized {
		t.Fatalf("old password remained valid: %d %s", oldLogin.Code, oldLogin.Body.String())
	}
	loginAs(t, app, "admin", "UpdatedAdmin@123456")
}

func TestLoginRateLimitBlocksRepeatedCredentialAttempts(t *testing.T) {
	app := newCoreTestApp(t)
	key := "192.0.2.1|admin"
	app.loginAttempts[key] = make([]time.Time, 10)
	for i := range app.loginAttempts[key] {
		app.loginAttempts[key][i] = time.Now()
	}
	request := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", performBody(map[string]string{"username": "admin", "password": "wrong-password"}))
	request.Header.Set("Content-Type", "application/json")
	request.RemoteAddr = "192.0.2.1:1234"
	response := httptest.NewRecorder()
	app.Handler().ServeHTTP(response, request)
	if response.Code != http.StatusTooManyRequests {
		t.Fatalf("login rate limit returned %d %s", response.Code, response.Body.String())
	}
}

func TestUserCenterRouteIsAvailableWithoutSystemMenuPermission(t *testing.T) {
	app := newCoreTestApp(t)
	role := Role{Code: "plain_user", Name: "Plain User", Status: "ENABLED", MenuPermissionVersion: 1, APIPermissionVersion: 1}
	if err := app.db.Create(&role).Error; err != nil {
		t.Fatal(err)
	}
	hash, err := hashPassword("PlainUser@123456")
	if err != nil {
		t.Fatal(err)
	}
	user := User{Username: "plain-user", Nickname: "Plain User", PasswordHash: hash, Status: "ENABLED", AuthVersion: 1}
	if err := app.db.Create(&user).Error; err != nil {
		t.Fatal(err)
	}
	if err := app.db.Create(&UserRole{UserID: user.ID, RoleID: role.ID}).Error; err != nil {
		t.Fatal(err)
	}
	login := loginAs(t, app, "plain-user", "PlainUser@123456")
	routes := authenticatedRequest(app, http.MethodGet, "/api/v1/auth/me/routes", nil, login)
	if routes.Code != http.StatusOK || !bytes.Contains(routes.Body.Bytes(), []byte(`"component":"/system/user-center"`)) {
		t.Fatalf("user center route unavailable: %d %s", routes.Code, routes.Body.String())
	}
	if bytes.Contains(routes.Body.Bytes(), []byte(`"name":"System"`)) {
		t.Fatalf("empty system management directory leaked into ordinary menu: %s", routes.Body.String())
	}
}

func TestAuditFailureRollsBackSuccessfulBusinessWrite(t *testing.T) {
	app := newCoreTestApp(t)
	login := loginAs(t, app, "admin", "Admin@123456")
	if err := app.db.Exec("CREATE TRIGGER reject_audit BEFORE INSERT ON operation_logs BEGIN SELECT RAISE(FAIL, 'audit unavailable'); END").Error; err != nil {
		t.Fatal(err)
	}
	response := authenticatedRequest(app, http.MethodPost, "/api/v1/departments", map[string]any{"name": "Audit Finance", "code": "audit-finance", "status": "ENABLED"}, login)
	if response.Code != 500 {
		t.Fatalf("status=%d body=%s", response.Code, response.Body.String())
	}
	var count int64
	app.db.Model(&Department{}).Where("code = ?", "audit-finance").Count(&count)
	if count != 0 {
		t.Fatalf("business write committed without audit: count=%d", count)
	}
}

func TestAuthenticatedMutationRequiresCSRFAndTrustedOrigin(t *testing.T) {
	app := newCoreTestApp(t)
	login := loginAs(t, app, "admin", "Admin@123456")
	request := httptest.NewRequest(http.MethodPatch, "/api/v1/users/1/status", performBody(map[string]string{"status": "ENABLED"}))
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Authorization", "Bearer "+login.AccessToken)
	response := httptest.NewRecorder()
	app.Handler().ServeHTTP(response, request)
	if response.Code != http.StatusForbidden {
		t.Fatalf("mutation without CSRF was accepted: %d %s", response.Code, response.Body.String())
	}
}

func TestNonSuperCannotAssignOrRemoveSuperRole(t *testing.T) {
	app := newCoreTestApp(t)
	hash, _ := hashPassword("Manager@123456")
	managerRole := Role{Code: "manager", Name: "Manager", Status: "ENABLED", MenuPermissionVersion: 1, APIPermissionVersion: 1}
	if err := app.db.Create(&managerRole).Error; err != nil {
		t.Fatal(err)
	}
	manager := User{Username: "manager", Nickname: "Manager", PasswordHash: hash, Status: "ENABLED", AuthVersion: 1}
	if err := app.db.Create(&manager).Error; err != nil {
		t.Fatal(err)
	}
	app.db.Create(&UserRole{UserID: manager.ID, RoleID: managerRole.ID})
	for _, code := range []string{"user.roles", "user.update", "user.status", "user.delete", "user.reset_password"} {
		var endpoint APIResource
		if err := app.db.Where("code = ?", code).First(&endpoint).Error; err != nil {
			t.Fatal(err)
		}
		if err := app.db.Create(&RoleAPIResource{RoleID: managerRole.ID, APIResourceID: endpoint.ID}).Error; err != nil {
			t.Fatal(err)
		}
	}
	var super Role
	app.db.Where("code = ?", "super_admin").First(&super)
	var admin User
	app.db.Where("username = ?", "admin").First(&admin)
	login := loginAs(t, app, "manager", "Manager@123456")
	response := authenticatedRequest(app, http.MethodPut, fmt.Sprintf("/api/v1/users/%d/roles", manager.ID), map[string]any{"roleIds": []uint{managerRole.ID, super.ID}}, login)
	if response.Code != http.StatusForbidden {
		t.Fatalf("ordinary admin assigned super role: %d %s", response.Code, response.Body.String())
	}
	protectedRequests := []struct {
		method string
		path   string
		body   any
	}{
		{http.MethodPut, fmt.Sprintf("/api/v1/users/%d", admin.ID), map[string]any{"displayName": "Hijacked", "status": "ENABLED"}},
		{http.MethodPatch, fmt.Sprintf("/api/v1/users/%d/status", admin.ID), map[string]any{"status": "DISABLED"}},
		{http.MethodDelete, fmt.Sprintf("/api/v1/users/%d", admin.ID), nil},
		{http.MethodPost, fmt.Sprintf("/api/v1/users/%d/reset-password", admin.ID), map[string]any{"password": "Hijacked@123456"}},
		{http.MethodPut, fmt.Sprintf("/api/v1/users/%d/roles", admin.ID), map[string]any{"roleIds": []uint{managerRole.ID}}},
	}
	for _, request := range protectedRequests {
		response = authenticatedRequest(app, request.method, request.path, request.body, login)
		if response.Code != http.StatusForbidden {
			t.Fatalf("ordinary admin modified super user via %s %s: %d %s", request.method, request.path, response.Code, response.Body.String())
		}
	}
	adminLogin := loginAs(t, app, "admin", "Admin@123456")
	response = authenticatedRequest(app, http.MethodPut, fmt.Sprintf("/api/v1/users/%d/roles", admin.ID), map[string]any{"roleIds": []uint{}}, adminLogin)
	if response.Code != http.StatusConflict {
		t.Fatalf("last super invariant not enforced: %d %s", response.Code, response.Body.String())
	}
}

func TestCreateUserCannotAssignRolesInlineWithoutPermission(t *testing.T) {
	app := newCoreTestApp(t)
	hash, _ := hashPassword("Creator@123456")
	creatorRole := Role{Code: "creator", Name: "Creator", Status: "ENABLED", MenuPermissionVersion: 1, APIPermissionVersion: 1}
	privilegedRole := Role{Code: "privileged", Name: "Privileged", Status: "ENABLED", MenuPermissionVersion: 1, APIPermissionVersion: 1}
	if err := app.db.Create(&creatorRole).Error; err != nil {
		t.Fatal(err)
	}
	if err := app.db.Create(&privilegedRole).Error; err != nil {
		t.Fatal(err)
	}
	creator := User{Username: "creator", Nickname: "Creator", PasswordHash: hash, Status: "ENABLED", AuthVersion: 1}
	if err := app.db.Create(&creator).Error; err != nil {
		t.Fatal(err)
	}
	if err := app.db.Create(&UserRole{UserID: creator.ID, RoleID: creatorRole.ID}).Error; err != nil {
		t.Fatal(err)
	}
	var createEndpoint APIResource
	if err := app.db.Where("code = ?", "user.create").First(&createEndpoint).Error; err != nil {
		t.Fatal(err)
	}
	if err := app.db.Create(&RoleAPIResource{RoleID: creatorRole.ID, APIResourceID: createEndpoint.ID}).Error; err != nil {
		t.Fatal(err)
	}

	login := loginAs(t, app, "creator", "Creator@123456")
	response := authenticatedRequest(app, http.MethodPost, "/api/v1/users", map[string]any{
		"username": "escalated", "displayName": "Escalated", "password": "Escalated@123456", "status": "ENABLED", "roleIds": []uint{privilegedRole.ID},
	}, login)
	if response.Code != http.StatusForbidden {
		t.Fatalf("inline role assignment was accepted: %d %s", response.Code, response.Body.String())
	}
	var count int64
	if err := app.db.Model(&User{}).Where("username = ?", "escalated").Count(&count).Error; err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("user was created despite forbidden inline role assignment: count=%d", count)
	}
}

func TestUserResourceOperationsRespectDataScope(t *testing.T) {
	app := newCoreTestApp(t)
	hash, _ := hashPassword("ScopedManager@123")
	role := Role{Code: "scoped_manager", Name: "Scoped Manager", Status: "ENABLED", DataScope: "SELF", MenuPermissionVersion: 1, APIPermissionVersion: 1}
	if err := app.db.Create(&role).Error; err != nil {
		t.Fatal(err)
	}
	manager := User{Username: "scoped-manager", Nickname: "Scoped Manager", PasswordHash: hash, Status: "ENABLED", AuthVersion: 1}
	target := User{Username: "scoped-target", Nickname: "Scoped Target", PasswordHash: hash, Status: "ENABLED", AuthVersion: 1}
	if err := app.db.Create(&manager).Error; err != nil {
		t.Fatal(err)
	}
	if err := app.db.Create(&target).Error; err != nil {
		t.Fatal(err)
	}
	if err := app.db.Create(&UserRole{UserID: manager.ID, RoleID: role.ID}).Error; err != nil {
		t.Fatal(err)
	}
	for _, code := range []string{"user.read", "user.update"} {
		var resource APIResource
		if err := app.db.Where("code = ?", code).First(&resource).Error; err != nil {
			t.Fatal(err)
		}
		if err := app.db.Create(&RoleAPIResource{RoleID: role.ID, APIResourceID: resource.ID}).Error; err != nil {
			t.Fatal(err)
		}
	}
	snapshot, err := app.buildAuthorizationSnapshot(app.db)
	if err != nil {
		t.Fatal(err)
	}
	app.authorizationSnapshot.Store(snapshot)
	login := loginAs(t, app, "scoped-manager", "ScopedManager@123")
	response := authenticatedRequest(app, http.MethodGet, fmt.Sprintf("/api/v1/users/%d", target.ID), nil, login)
	if response.Code != http.StatusNotFound {
		t.Fatalf("out-of-scope user detail returned %d %s", response.Code, response.Body.String())
	}
	response = authenticatedRequest(app, http.MethodPut, fmt.Sprintf("/api/v1/users/%d", target.ID), map[string]any{"displayName": "changed", "status": "ENABLED"}, login)
	if response.Code != http.StatusNotFound {
		t.Fatalf("out-of-scope user update returned %d %s", response.Code, response.Body.String())
	}
}

func TestNonSuperCannotChangeRolePermissions(t *testing.T) {
	app := newCoreTestApp(t)
	hash, _ := hashPassword("PermissionManager@123")
	role := Role{Code: "permission_manager", Name: "Permission Manager", Status: "ENABLED", DataScope: "ALL", MenuPermissionVersion: 1, APIPermissionVersion: 1}
	if err := app.db.Create(&role).Error; err != nil {
		t.Fatal(err)
	}
	user := User{Username: "permission-manager", Nickname: "Permission Manager", PasswordHash: hash, Status: "ENABLED", AuthVersion: 1}
	if err := app.db.Create(&user).Error; err != nil {
		t.Fatal(err)
	}
	if err := app.db.Create(&UserRole{UserID: user.ID, RoleID: role.ID}).Error; err != nil {
		t.Fatal(err)
	}
	var resource APIResource
	if err := app.db.Where("code = ?", "role.permissions.api").First(&resource).Error; err != nil {
		t.Fatal(err)
	}
	if err := app.db.Create(&RoleAPIResource{RoleID: role.ID, APIResourceID: resource.ID}).Error; err != nil {
		t.Fatal(err)
	}
	snapshot, err := app.buildAuthorizationSnapshot(app.db)
	if err != nil {
		t.Fatal(err)
	}
	app.authorizationSnapshot.Store(snapshot)
	login := loginAs(t, app, "permission-manager", "PermissionManager@123")
	response := authenticatedRequest(app, http.MethodPut, fmt.Sprintf("/api/v1/roles/%d/api-permissions", role.ID), map[string]any{"apiResourceIds": []uint{}}, login)
	if response.Code != http.StatusForbidden {
		t.Fatalf("non-super role permission change returned %d %s", response.Code, response.Body.String())
	}
}

func TestNonSuperCannotAssignBroaderRoleToSelf(t *testing.T) {
	app := newCoreTestApp(t)
	hash, _ := hashPassword("RoleAssigner@123")
	assignerRole := Role{Code: "role_assigner", Name: "Role Assigner", Status: "ENABLED", DataScope: "SELF", MenuPermissionVersion: 1, APIPermissionVersion: 1}
	elevatedRole := Role{Code: "elevated_role", Name: "Elevated Role", Status: "ENABLED", DataScope: "ALL", MenuPermissionVersion: 1, APIPermissionVersion: 1}
	if err := app.db.Create(&assignerRole).Error; err != nil {
		t.Fatal(err)
	}
	if err := app.db.Create(&elevatedRole).Error; err != nil {
		t.Fatal(err)
	}
	user := User{Username: "role-assigner", Nickname: "Role Assigner", PasswordHash: hash, Status: "ENABLED", AuthVersion: 1}
	if err := app.db.Create(&user).Error; err != nil {
		t.Fatal(err)
	}
	if err := app.db.Create(&UserRole{UserID: user.ID, RoleID: assignerRole.ID}).Error; err != nil {
		t.Fatal(err)
	}
	var resource APIResource
	if err := app.db.Where("code = ?", "user.roles").First(&resource).Error; err != nil {
		t.Fatal(err)
	}
	if err := app.db.Create(&RoleAPIResource{RoleID: assignerRole.ID, APIResourceID: resource.ID}).Error; err != nil {
		t.Fatal(err)
	}
	resource = APIResource{}
	if err := app.db.Where("code = ?", "user.delete").First(&resource).Error; err != nil {
		t.Fatal(err)
	}
	if err := app.db.Create(&RoleAPIResource{RoleID: elevatedRole.ID, APIResourceID: resource.ID}).Error; err != nil {
		t.Fatal(err)
	}
	snapshot, err := app.buildAuthorizationSnapshot(app.db)
	if err != nil {
		t.Fatal(err)
	}
	app.authorizationSnapshot.Store(snapshot)
	login := loginAs(t, app, "role-assigner", "RoleAssigner@123")
	response := authenticatedRequest(app, http.MethodPut, fmt.Sprintf("/api/v1/users/%d/roles", user.ID), map[string]any{"roleIds": []uint{assignerRole.ID, elevatedRole.ID}}, login)
	if response.Code != http.StatusForbidden {
		t.Fatalf("broader role assignment returned %d %s", response.Code, response.Body.String())
	}
}

func TestAdminCreatesUserAndRolesAtomically(t *testing.T) {
	app := newCoreTestApp(t)
	login := loginAs(t, app, "admin", "Admin@123456")
	role := Role{Code: "atomic_user_role", Name: "Atomic User Role", Status: "ENABLED", MenuPermissionVersion: 1, APIPermissionVersion: 1}
	if err := app.db.Create(&role).Error; err != nil {
		t.Fatal(err)
	}
	response := authenticatedRequest(app, http.MethodPost, "/api/v1/users", map[string]any{
		"username": "atomic-user", "displayName": "Atomic User", "password": "AtomicUser@123456", "status": "ENABLED", "roleIds": []uint{role.ID},
	}, login)
	if response.Code != http.StatusCreated {
		t.Fatalf("atomic user creation failed: %d %s", response.Code, response.Body.String())
	}
	var user User
	if err := app.db.Where("username = ?", "atomic-user").First(&user).Error; err != nil {
		t.Fatal(err)
	}
	var count int64
	if err := app.db.Model(&UserRole{}).Where("user_id = ? AND role_id = ?", user.ID, role.ID).Count(&count).Error; err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("role was not committed with user, count=%d", count)
	}

	response = authenticatedRequest(app, http.MethodPost, "/api/v1/users", map[string]any{
		"username": "atomic-invalid", "displayName": "Atomic Invalid", "password": "AtomicInvalid@123", "status": "ENABLED", "roleIds": []uint{999999},
	}, login)
	if response.Code != http.StatusBadRequest {
		t.Fatalf("invalid atomic role assignment status=%d body=%s", response.Code, response.Body.String())
	}
	if err := app.db.Model(&User{}).Where("username = ?", "atomic-invalid").Count(&count).Error; err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("user committed despite invalid role assignment, count=%d", count)
	}
}

func TestAuthorizationSnapshotSwapsAfterRoleGrant(t *testing.T) {
	app := newCoreTestApp(t)
	adminLogin := loginAs(t, app, "admin", "Admin@123456")
	role := Role{Code: "snapshot_reader", Name: "Snapshot Reader", Status: "ENABLED", MenuPermissionVersion: 1, APIPermissionVersion: 1}
	if err := app.db.Create(&role).Error; err != nil {
		t.Fatal(err)
	}
	hash, _ := hashPassword("SnapshotUser@123")
	user := User{Username: "snapshot-user", Nickname: "Snapshot User", PasswordHash: hash, Status: "ENABLED", AuthVersion: 1}
	if err := app.db.Create(&user).Error; err != nil {
		t.Fatal(err)
	}
	if err := app.db.Create(&UserRole{UserID: user.ID, RoleID: role.ID}).Error; err != nil {
		t.Fatal(err)
	}
	var resource APIResource
	if err := app.db.Where("code = ?", "user.list").First(&resource).Error; err != nil {
		t.Fatal(err)
	}

	request := httptest.NewRequest(http.MethodPut, fmt.Sprintf("/api/v1/roles/%d/api-permissions", role.ID), performBody(map[string]any{
		"apiResourceIds": []uint{resource.ID},
	}))
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Authorization", "Bearer "+adminLogin.AccessToken)
	request.Header.Set("Origin", "http://localhost:3006")
	request.Header.Set("X-CSRF-Token", adminLogin.CSRF)
	request.Header.Set("If-Match", "1")
	for _, cookie := range adminLogin.Cookies {
		request.AddCookie(cookie)
	}
	response := httptest.NewRecorder()
	app.Handler().ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("grant failed: %d %s", response.Code, response.Body.String())
	}

	userLogin := loginAs(t, app, "snapshot-user", "SnapshotUser@123")
	allowed := authenticatedRequest(app, http.MethodGet, "/api/v1/users", nil, userLogin)
	if allowed.Code != http.StatusOK {
		t.Fatalf("new authorization snapshot was not active: %d %s", allowed.Code, allowed.Body.String())
	}
}

func TestPurgeLogsRequiresExplicitConfirmation(t *testing.T) {
	app := newCoreTestApp(t)
	login := loginAs(t, app, "admin", "Admin@123456")
	response := authenticatedRequest(app, http.MethodDelete, "/api/v1/operation-logs/purge?before=2026-01-01T00:00:00Z", nil, login)
	if response.Code != http.StatusBadRequest || !strings.Contains(response.Body.String(), "PURGE_CONFIRMATION_REQUIRED") {
		t.Fatalf("log purge accepted without explicit confirmation: %d %s", response.Code, response.Body.String())
	}
}

func TestSystemRolePermissionsCannotBeModified(t *testing.T) {
	app := newCoreTestApp(t)
	login := loginAs(t, app, "admin", "Admin@123456")
	var role Role
	if err := app.db.Where("code = ?", "super_admin").First(&role).Error; err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		path string
		body any
	}{
		{fmt.Sprintf("/api/v1/roles/%d/menu-permissions", role.ID), map[string]any{"menuIds": []uint{}, "buttonIds": []uint{}}},
		{fmt.Sprintf("/api/v1/roles/%d/api-permissions", role.ID), map[string]any{"apiResourceIds": []uint{}}},
	}
	for _, testCase := range cases {
		request := httptest.NewRequest(http.MethodPut, testCase.path, performBody(testCase.body))
		request.Header.Set("Content-Type", "application/json")
		request.Header.Set("Authorization", "Bearer "+login.AccessToken)
		request.Header.Set("Origin", "http://localhost:3006")
		request.Header.Set("X-CSRF-Token", login.CSRF)
		request.Header.Set("If-Match", "1")
		for _, cookie := range login.Cookies {
			request.AddCookie(cookie)
		}
		response := httptest.NewRecorder()
		app.Handler().ServeHTTP(response, request)
		if response.Code != http.StatusConflict {
			t.Fatalf("system role permission update was accepted at %s: %d %s", testCase.path, response.Code, response.Body.String())
		}
	}
	update := authenticatedRequest(app, http.MethodPut, fmt.Sprintf("/api/v1/roles/%d", role.ID), map[string]any{
		"name": "Changed system role", "description": "must not change", "status": "ENABLED",
	}, login)
	if update.Code != http.StatusConflict {
		t.Fatalf("system role metadata update was accepted: %d %s", update.Code, update.Body.String())
	}
	var reloaded Role
	if err := app.db.First(&reloaded, role.ID).Error; err != nil {
		t.Fatal(err)
	}
	if reloaded.MenuPermissionVersion != role.MenuPermissionVersion || reloaded.APIPermissionVersion != role.APIPermissionVersion {
		t.Fatalf("system role permission versions changed: menu=%d api=%d", reloaded.MenuPermissionVersion, reloaded.APIPermissionVersion)
	}
	if reloaded.Name != role.Name || reloaded.Description != role.Description {
		t.Fatalf("system role metadata changed: name=%q description=%q", reloaded.Name, reloaded.Description)
	}
}

func TestButtonPermissionRequiresParentPageAndMenuTypeIsImmutable(t *testing.T) {
	app := newCoreTestApp(t)
	login := loginAs(t, app, "admin", "Admin@123456")
	role := Role{Code: "button_parent_test", Name: "Button Parent Test", Status: "ENABLED", MenuPermissionVersion: 1, APIPermissionVersion: 1}
	if err := app.db.Create(&role).Error; err != nil {
		t.Fatal(err)
	}
	var button Menu
	if err := app.db.Where("type = ?", "BUTTON").First(&button).Error; err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodPut, fmt.Sprintf("/api/v1/roles/%d/menu-permissions", role.ID), performBody(map[string]any{
		"menuIds": []uint{}, "buttonIds": []uint{button.ID},
	}))
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Authorization", "Bearer "+login.AccessToken)
	request.Header.Set("Origin", "http://localhost:3006")
	request.Header.Set("X-CSRF-Token", login.CSRF)
	request.Header.Set("If-Match", "1")
	for _, cookie := range login.Cookies {
		request.AddCookie(cookie)
	}
	response := httptest.NewRecorder()
	app.Handler().ServeHTTP(response, request)
	if response.Code != http.StatusBadRequest || !strings.Contains(response.Body.String(), "INVALID_BUTTON_PARENT_PERMISSION") {
		t.Fatalf("orphan button permission was accepted: %d %s", response.Code, response.Body.String())
	}

	request = httptest.NewRequest(http.MethodPut, fmt.Sprintf("/api/v1/roles/%d/menu-permissions", role.ID), performBody(map[string]any{
		"menuIds": []uint{button.ID}, "buttonIds": []uint{},
	}))
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Authorization", "Bearer "+login.AccessToken)
	request.Header.Set("Origin", "http://localhost:3006")
	request.Header.Set("X-CSRF-Token", login.CSRF)
	request.Header.Set("If-Match", "1")
	for _, cookie := range login.Cookies {
		request.AddCookie(cookie)
	}
	response = httptest.NewRecorder()
	app.Handler().ServeHTTP(response, request)
	if response.Code != http.StatusBadRequest || !strings.Contains(response.Body.String(), "INVALID_MENU_PERMISSION_TYPE") {
		t.Fatalf("button permission smuggled through menuIds was accepted: %d %s", response.Code, response.Body.String())
	}

	var page Menu
	if err := app.db.Where("type = ?", "PAGE").First(&page).Error; err != nil {
		t.Fatal(err)
	}
	update := authenticatedRequest(app, http.MethodPut, fmt.Sprintf("/api/v1/menus/%d", page.ID), map[string]any{
		"type": "DIRECTORY", "name": page.Name, "title": page.Title, "path": page.Path, "status": "ENABLED",
	}, login)
	if update.Code != http.StatusConflict || !strings.Contains(update.Body.String(), "MENU_TYPE_IMMUTABLE") {
		t.Fatalf("menu type mutation was accepted: %d %s", update.Code, update.Body.String())
	}
}

func TestDisabledMenuAncestorHidesDescendantsAndInvalidatesTheirUsers(t *testing.T) {
	app := newCoreTestApp(t)
	var directory, page Menu
	if err := app.db.Where("name = ?", "System").First(&directory).Error; err != nil {
		t.Fatal(err)
	}
	if err := app.db.Where("name = ?", "SystemUser").First(&page).Error; err != nil {
		t.Fatal(err)
	}
	role := Role{Code: "descendant_invalidation", Name: "Descendant Invalidation", Status: "ENABLED", MenuPermissionVersion: 1, APIPermissionVersion: 1}
	user := User{Username: "descendant_user", Nickname: "Descendant User", PasswordHash: "unused", Status: "ENABLED", AuthVersion: 7}
	if err := app.db.Create(&role).Error; err != nil {
		t.Fatal(err)
	}
	if err := app.db.Create(&user).Error; err != nil {
		t.Fatal(err)
	}
	if err := app.db.Create(&UserRole{UserID: user.ID, RoleID: role.ID}).Error; err != nil {
		t.Fatal(err)
	}
	if err := app.db.Create(&RoleMenuPermission{RoleID: role.ID, MenuID: page.ID}).Error; err != nil {
		t.Fatal(err)
	}
	if err := app.db.Model(&directory).Update("status", "DISABLED").Error; err != nil {
		t.Fatal(err)
	}
	if routes := app.addMenuAncestors([]Menu{page}); len(routes) != 0 {
		t.Fatalf("page with disabled ancestor remained visible: %+v", routes)
	}
	if err := app.bumpUsersForMenu(app.db, directory.ID); err != nil {
		t.Fatal(err)
	}
	if err := app.db.First(&user, user.ID).Error; err != nil {
		t.Fatal(err)
	}
	if user.AuthVersion != 8 {
		t.Fatalf("descendant-authorized user auth version = %d, want 8", user.AuthVersion)
	}
}

func TestConcurrentPermissionETagHasSingleWinnerAndReturnsLatestVersion(t *testing.T) {
	app := newCoreTestApp(t)
	login := loginAs(t, app, "admin", "Admin@123456")
	role := Role{Code: "etag_concurrency", Name: "ETag Concurrency", Status: "ENABLED", MenuPermissionVersion: 1, APIPermissionVersion: 1}
	if err := app.db.Create(&role).Error; err != nil {
		t.Fatal(err)
	}
	responses := make([]*httptest.ResponseRecorder, 2)
	var wait sync.WaitGroup
	for index := range responses {
		wait.Add(1)
		go func(i int) {
			defer wait.Done()
			request := httptest.NewRequest(http.MethodPut, fmt.Sprintf("/api/v1/roles/%d/menu-permissions", role.ID), performBody(map[string]any{"menuIds": []uint{}, "buttonIds": []uint{}}))
			request.Header.Set("Content-Type", "application/json")
			request.Header.Set("Authorization", "Bearer "+login.AccessToken)
			request.Header.Set("Origin", "http://localhost:3006")
			request.Header.Set("X-CSRF-Token", login.CSRF)
			request.Header.Set("If-Match", "1")
			for _, cookie := range login.Cookies {
				request.AddCookie(cookie)
			}
			responses[i] = httptest.NewRecorder()
			app.Handler().ServeHTTP(responses[i], request)
		}(index)
	}
	wait.Wait()
	winners, conflicts := 0, 0
	for _, response := range responses {
		switch response.Code {
		case http.StatusOK:
			winners++
		case http.StatusConflict:
			conflicts++
			if response.Header().Get("ETag") != `"2"` || !strings.Contains(response.Body.String(), "PERMISSION_VERSION_CONFLICT") || !strings.Contains(response.Body.String(), `"version":2`) {
				t.Fatalf("conflict did not expose latest version: headers=%v body=%s", response.Header(), response.Body.String())
			}
		default:
			t.Fatalf("unexpected permission update response: %d %s", response.Code, response.Body.String())
		}
	}
	if winners != 1 || conflicts != 1 {
		t.Fatalf("permission update results winners=%d conflicts=%d", winners, conflicts)
	}
}

func TestRoleAPIPermissionSavePreservesNonAssignableHistory(t *testing.T) {
	app := newCoreTestApp(t)
	login := loginAs(t, app, "admin", "Admin@123456")
	role := Role{Code: "api_history_test", Name: "API History Test", Status: "ENABLED", MenuPermissionVersion: 1, APIPermissionVersion: 1}
	if err := app.db.Create(&role).Error; err != nil {
		t.Fatal(err)
	}
	var resource APIResource
	if err := app.db.Where("access_type = ?", AccessPermissioned).First(&resource).Error; err != nil {
		t.Fatal(err)
	}
	if err := app.db.Create(&RoleAPIResource{RoleID: role.ID, APIResourceID: resource.ID}).Error; err != nil {
		t.Fatal(err)
	}
	if err := app.db.Model(&resource).Update("lifecycle", "OFFLINE").Error; err != nil {
		t.Fatal(err)
	}

	request := httptest.NewRequest(http.MethodPut, fmt.Sprintf("/api/v1/roles/%d/api-permissions", role.ID), performBody(map[string]any{
		"apiResourceIds": []uint{},
	}))
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Authorization", "Bearer "+login.AccessToken)
	request.Header.Set("Origin", "http://localhost:3006")
	request.Header.Set("X-CSRF-Token", login.CSRF)
	request.Header.Set("If-Match", "1")
	for _, cookie := range login.Cookies {
		request.AddCookie(cookie)
	}
	response := httptest.NewRecorder()
	app.Handler().ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("save API permissions failed: %d %s", response.Code, response.Body.String())
	}
	var count int64
	if err := app.db.Model(&RoleAPIResource{}).Where("role_id = ? AND api_resource_id = ?", role.ID, resource.ID).Count(&count).Error; err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("historical API authorization was deleted, count=%d", count)
	}
}

func TestConcurrentRefreshHasSingleWinnerAndReuseRevokesFamily(t *testing.T) {
	app := newCoreTestApp(t)
	login := loginAs(t, app, "admin", "Admin@123456")
	responses := make([]*httptest.ResponseRecorder, 2)
	var wait sync.WaitGroup
	for index := range responses {
		wait.Add(1)
		go func(i int) {
			defer wait.Done()
			request := httptest.NewRequest(http.MethodPost, "/api/v1/auth/refresh", nil)
			request.Header.Set("Origin", "http://localhost:3006")
			request.Header.Set("X-CSRF-Token", login.CSRF)
			for _, cookie := range login.Cookies {
				request.AddCookie(cookie)
			}
			responses[i] = httptest.NewRecorder()
			app.Handler().ServeHTTP(responses[i], request)
		}(index)
	}
	wait.Wait()
	winners, losers := 0, 0
	for _, response := range responses {
		if response.Code == 200 {
			winners++
		} else if response.Code == 401 {
			losers++
		}
	}
	if winners != 1 || losers != 1 {
		t.Fatalf("refresh winners=%d losers=%d: %d/%d", winners, losers, responses[0].Code, responses[1].Code)
	}
	var active int64
	app.db.Model(&RefreshSession{}).Where("revoked_at IS NULL").Count(&active)
	if active != 0 {
		t.Fatalf("reuse did not revoke the session family: active=%d", active)
	}
}

func TestDatabaseConstraintsAreEnforced(t *testing.T) {
	app := newCoreTestApp(t)
	if err := app.db.Create(&UserRole{UserID: 999999, RoleID: 999999}).Error; err == nil {
		t.Fatal("missing user_roles foreign keys")
	}
	invalid := User{Username: "invalid", Nickname: "Invalid", PasswordHash: "x", Status: "BROKEN", AuthVersion: 1}
	if err := app.db.Create(&invalid).Error; err == nil {
		t.Fatal("missing users status check constraint")
	}
	var page Menu
	app.db.Where("name = ?", "SystemUser").First(&page)
	duplicate := Menu{ParentID: &page.ID, Type: "BUTTON", Name: "DuplicateButton", Title: "Duplicate", AuthMark: "user:create", Status: "ENABLED"}
	if err := app.db.Create(&duplicate).Error; err == nil {
		t.Fatal("missing per-page button authMark uniqueness")
	}
	var foreignKeys int64
	if err := app.db.Raw("SELECT COUNT(*) FROM pragma_foreign_key_list('user_roles')").Scan(&foreignKeys).Error; err != nil {
		t.Fatal(err)
	}
	if foreignKeys < 2 {
		t.Fatalf("user_roles foreign keys=%d", foreignKeys)
	}
}

func TestMenuUpdatePreservesArtMetadata(t *testing.T) {
	app := newCoreTestApp(t)
	login := loginAs(t, app, "admin", "Admin@123456")
	var console Menu
	if err := app.db.Where("name = ?", "Console").First(&console).Error; err != nil {
		t.Fatal(err)
	}
	console.IsFullPage = true
	console.TextBadge = "Pinned"
	if err := app.db.Model(&console).Updates(map[string]any{"is_full_page": console.IsFullPage, "text_badge": console.TextBadge}).Error; err != nil {
		t.Fatal(err)
	}
	response := authenticatedRequest(app, http.MethodPut, fmt.Sprintf("/api/v1/menus/%d", console.ID), map[string]any{
		"parentId": console.ParentID, "type": console.Type, "name": console.Name,
		"title": "工作台（更新）", "path": console.Path, "component": console.Component,
		"icon": console.Icon, "sort": console.Sort, "status": console.Status,
		"hidden": console.Hidden, "keepAlive": console.KeepAlive,
		"fixedTab": console.FixedTab, "isFullPage": console.IsFullPage, "textBadge": console.TextBadge,
	}, login)
	if response.Code != http.StatusOK {
		t.Fatalf("menu update failed: %d %s", response.Code, response.Body.String())
	}
	var payload struct {
		Data struct {
			Title      string `json:"title"`
			FixedTab   bool   `json:"fixedTab"`
			IsFullPage bool   `json:"isFullPage"`
			TextBadge  string `json:"textBadge"`
		} `json:"data"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if payload.Data.Title != "工作台（更新）" || payload.Data.FixedTab != console.FixedTab || payload.Data.IsFullPage != console.IsFullPage || payload.Data.TextBadge != console.TextBadge {
		t.Fatalf("menu response lost Art metadata: %#v", payload.Data)
	}
	var reloaded Menu
	if err := app.db.First(&reloaded, console.ID).Error; err != nil {
		t.Fatal(err)
	}
	if reloaded.FixedTab != console.FixedTab || reloaded.IsFullPage != console.IsFullPage || reloaded.TextBadge != console.TextBadge {
		t.Fatalf("stored menu lost Art metadata: %#v", reloaded)
	}
}

func TestPanickingMutationRollsBackAuditsAndReleasesDatabase(t *testing.T) {
	app := newCoreTestApp(t)
	writeSucceeded := false
	rollbackActionRan := false
	app.register(RouteMeta{Method: http.MethodPost, Path: "/api/v1/test/panic", Code: "test.panic", Name: "panic transaction test", Group: "test", AccessType: AccessPublic}, func(c *gin.Context) {
		department := Department{Name: "Rolled Back", Code: "rolled-back", Status: "ENABLED"}
		writeSucceeded = app.dbFor(c).Create(&department).Error == nil
		registerRollback(c, func() { rollbackActionRan = true })
		panic("intentional test panic")
	})

	response := performJSON(app, http.MethodPost, "/api/v1/test/panic", map[string]any{}, nil)
	if response.Code != http.StatusInternalServerError || !bytes.Contains(response.Body.Bytes(), []byte(`"key":"INTERNAL_PANIC"`)) {
		t.Fatalf("panic response = %d %s", response.Code, response.Body.String())
	}
	if !writeSucceeded {
		t.Fatal("test handler did not write before panicking")
	}
	if !rollbackActionRan {
		t.Fatal("registered rollback action did not run")
	}
	var businessCount int64
	if err := app.db.Model(&Department{}).Where("code = ?", "rolled-back").Count(&businessCount).Error; err != nil {
		t.Fatal(err)
	}
	if businessCount != 0 {
		t.Fatalf("panicking business write committed: count=%d", businessCount)
	}
	var auditCount int64
	if err := app.db.Model(&OperationLog{}).Where("path = ? AND status_code = ?", "/api/v1/test/panic", 500).Count(&auditCount).Error; err != nil {
		t.Fatal(err)
	}
	if auditCount != 1 {
		t.Fatalf("panic failure audit count=%d, want 1", auditCount)
	}
	if err := app.db.Create(&Department{Name: "After Panic", Code: "after-panic", Status: "ENABLED"}).Error; err != nil {
		t.Fatalf("database remained locked after panic: %v", err)
	}
}
