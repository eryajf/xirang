package system

import (
	"bytes"
	"encoding/json"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestBrandCleanupPreservesBusinessFiles(t *testing.T) {
	t.Setenv("ENABLE_DEMO_DATA", "false")
	app := newTestApp(t)
	defer app.Close()

	var admin User
	if err := app.db.Where("username = ?", "admin").First(&admin).Error; err != nil {
		t.Fatal(err)
	}
	uid := admin.ID
	oldTime := time.Now().UTC().Add(-48 * time.Hour)
	business := SystemAsset{
		Kind:         businessFileKind,
		OriginalName: "report.pdf",
		StoredName:   "business-report.pdf",
		ContentType:  "application/pdf",
		Size:         128,
		URL:          "/api/v1/files/1/download",
		UploadedBy:   &uid,
	}
	staleBrand := SystemAsset{
		Kind:         "LOGO",
		OriginalName: "old-logo.png",
		StoredName:   "old-logo.png",
		ContentType:  "image/png",
		Size:         64,
		URL:          "/uploads/branding/old-logo.png",
		UploadedBy:   &uid,
	}
	if err := app.db.Create(&business).Error; err != nil {
		t.Fatal(err)
	}
	if err := app.db.Create(&staleBrand).Error; err != nil {
		t.Fatal(err)
	}
	if err := app.db.Model(&SystemAsset{}).Where("id IN ?", []uint{business.ID, staleBrand.ID}).Update("created_at", oldTime).Error; err != nil {
		t.Fatal(err)
	}

	if err := cleanupStaleBrandAssets(app.db, app.cfg.UploadDir, time.Now().UTC().Add(-24*time.Hour)); err != nil {
		t.Fatal(err)
	}

	var businessCount, brandCount int64
	app.db.Model(&SystemAsset{}).Where("id = ?", business.ID).Count(&businessCount)
	app.db.Model(&SystemAsset{}).Where("id = ?", staleBrand.ID).Count(&brandCount)
	if businessCount != 1 {
		t.Fatalf("business file metadata was deleted by brand cleanup: count=%d", businessCount)
	}
	if brandCount != 0 {
		t.Fatalf("stale brand asset was not cleaned up: count=%d", brandCount)
	}
}

func TestBusinessFileUploadDeleteAndUserDeletion(t *testing.T) {
	t.Setenv("ENABLE_DEMO_DATA", "false")
	app := newTestApp(t)
	defer app.Close()

	hash, err := hashPassword("Uploader@123456")
	if err != nil {
		t.Fatal(err)
	}
	uploaderRole := Role{Code: "file_uploader", Name: "File Uploader", Status: "ENABLED", DataScope: "SELF", MenuPermissionVersion: 1, APIPermissionVersion: 1}
	if err := app.db.Create(&uploaderRole).Error; err != nil {
		t.Fatal(err)
	}
	uploader := User{Username: "file-uploader", Nickname: "Uploader", PasswordHash: hash, Status: "ENABLED", AuthVersion: 1}
	if err := app.db.Create(&uploader).Error; err != nil {
		t.Fatal(err)
	}
	if err := app.db.Create(&UserRole{UserID: uploader.ID, RoleID: uploaderRole.ID}).Error; err != nil {
		t.Fatal(err)
	}
	for _, code := range []string{"file.list", "file.upload", "file.download", "file.delete"} {
		var resource APIResource
		if err := app.db.Where("code = ?", code).First(&resource).Error; err != nil {
			t.Fatal(err)
		}
		if err := app.db.Create(&RoleAPIResource{RoleID: uploaderRole.ID, APIResourceID: resource.ID}).Error; err != nil {
			t.Fatal(err)
		}
	}
	snapshot, err := app.buildAuthorizationSnapshot(app.db)
	if err != nil {
		t.Fatal(err)
	}
	app.authorizationSnapshot.Store(snapshot)

	uploaderLogin := loginAs(t, app, "file-uploader", "Uploader@123456")
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("file", "notes.txt")
	if err != nil {
		t.Fatal(err)
	}
	_, _ = part.Write([]byte("hello business file"))
	_ = writer.Close()

	uploadReq := httptest.NewRequest(http.MethodPost, "/api/v1/files", &body)
	uploadReq.Header.Set("Content-Type", writer.FormDataContentType())
	uploadReq.Header.Set("Authorization", "Bearer "+uploaderLogin.AccessToken)
	uploadReq.Header.Set("Origin", "http://localhost:3006")
	uploadReq.Header.Set("X-CSRF-Token", uploaderLogin.CSRF)
	for _, cookie := range uploaderLogin.Cookies {
		uploadReq.AddCookie(cookie)
	}
	uploadResp := httptest.NewRecorder()
	app.Handler().ServeHTTP(uploadResp, uploadReq)
	if uploadResp.Code != http.StatusCreated {
		t.Fatalf("upload failed: %d %s", uploadResp.Code, uploadResp.Body.String())
	}
	if strings.Contains(uploadResp.Body.String(), "storedName") {
		t.Fatalf("upload response leaked internal storedName: %s", uploadResp.Body.String())
	}
	var uploaded struct {
		Data struct {
			ID uint `json:"id"`
		} `json:"data"`
	}
	if err := json.Unmarshal(uploadResp.Body.Bytes(), &uploaded); err != nil {
		t.Fatal(err)
	}
	var asset SystemAsset
	if err := app.db.First(&asset, uploaded.Data.ID).Error; err != nil {
		t.Fatal(err)
	}
	storedPath := filepath.Join(app.cfg.BusinessFileDir, asset.StoredName)
	if _, err := os.Stat(storedPath); err != nil {
		t.Fatalf("expected stored file on disk: %v", err)
	}

	// Admin can delete a user who previously uploaded files without FK error.
	adminLogin := loginAs(t, app, "admin", "Admin@123456")
	delUser := authenticatedRequest(app, http.MethodDelete, fmt.Sprintf("/api/v1/users/%d", uploader.ID), nil, adminLogin)
	if delUser.Code != http.StatusOK {
		t.Fatalf("deleting uploader user failed: %d %s", delUser.Code, delUser.Body.String())
	}

	// Super admin can delete the orphaned business file and remove it from disk.
	delFile := authenticatedRequest(app, http.MethodDelete, fmt.Sprintf("/api/v1/files/%d", asset.ID), nil, adminLogin)
	if delFile.Code != http.StatusOK {
		t.Fatalf("delete file failed: %d %s", delFile.Code, delFile.Body.String())
	}
	if _, err := os.Stat(storedPath); !os.IsNotExist(err) {
		t.Fatalf("deleted file still exists on disk: %v", err)
	}
}

func TestOperationLogsDefaultToWriteOnly(t *testing.T) {
	t.Setenv("ENABLE_DEMO_DATA", "false")
	app := newTestApp(t)
	defer app.Close()

	login := loginAs(t, app, "admin", "Admin@123456")
	var before int64
	app.db.Model(&OperationLog{}).Count(&before)

	readResp := authenticatedRequest(app, http.MethodGet, "/api/v1/users", nil, login)
	if readResp.Code != http.StatusOK {
		t.Fatalf("list users failed: %d", readResp.Code)
	}
	var afterRead int64
	app.db.Model(&OperationLog{}).Count(&afterRead)
	if afterRead != before {
		t.Fatalf("GET request wrote operation log when AUDIT_READ_OPERATIONS=false: before=%d after=%d", before, afterRead)
	}

	writeResp := authenticatedRequest(app, http.MethodPost, "/api/v1/departments", map[string]any{
		"name": "Audit Write Dept", "code": "audit-write-dept", "status": "ENABLED",
	}, login)
	if writeResp.Code != http.StatusCreated {
		t.Fatalf("create dept failed: %d %s", writeResp.Code, writeResp.Body.String())
	}
	var afterWrite int64
	app.db.Model(&OperationLog{}).Count(&afterWrite)
	if afterWrite != before+1 {
		t.Fatalf("POST request did not write operation log: before=%d after=%d", before, afterWrite)
	}
}

func TestRolePermissionsReturnEmptyArraysAndDataScopeEnforcedOnMutations(t *testing.T) {
	t.Setenv("ENABLE_DEMO_DATA", "false")
	app := newTestApp(t)
	defer app.Close()

	adminLogin := loginAs(t, app, "admin", "Admin@123456")
	emptyRole := Role{Code: "empty_perm_role", Name: "Empty Perm Role", Status: "ENABLED", DataScope: "DEPARTMENT", MenuPermissionVersion: 1, APIPermissionVersion: 1}
	if err := app.db.Create(&emptyRole).Error; err != nil {
		t.Fatal(err)
	}
	permResp := authenticatedRequest(app, http.MethodGet, fmt.Sprintf("/api/v1/roles/%d/permissions", emptyRole.ID), nil, adminLogin)
	if permResp.Code != http.StatusOK || strings.Contains(permResp.Body.String(), ":null") {
		t.Fatalf("empty role permissions serialized null: %d %s", permResp.Code, permResp.Body.String())
	}

	deptA := Department{Name: "Dept A", Code: "scope-dept-a", Status: "ENABLED"}
	deptB := Department{Name: "Dept B", Code: "scope-dept-b", Status: "ENABLED"}
	if err := app.db.Create(&deptA).Error; err != nil {
		t.Fatal(err)
	}
	if err := app.db.Create(&deptB).Error; err != nil {
		t.Fatal(err)
	}
	hash, _ := hashPassword("DeptAdmin@123456")
	deptAdmin := User{Username: "dept-admin", Nickname: "Dept Admin", PasswordHash: hash, DepartmentID: &deptA.ID, Status: "ENABLED", AuthVersion: 1}
	if err := app.db.Create(&deptAdmin).Error; err != nil {
		t.Fatal(err)
	}
	if err := app.db.Create(&UserRole{UserID: deptAdmin.ID, RoleID: emptyRole.ID}).Error; err != nil {
		t.Fatal(err)
	}
	for _, code := range []string{"user.create", "user.update", "role.create"} {
		var resource APIResource
		if err := app.db.Where("code = ?", code).First(&resource).Error; err != nil {
			t.Fatal(err)
		}
		if err := app.db.Create(&RoleAPIResource{RoleID: emptyRole.ID, APIResourceID: resource.ID}).Error; err != nil {
			t.Fatal(err)
		}
	}
	snapshot, err := app.buildAuthorizationSnapshot(app.db)
	if err != nil {
		t.Fatal(err)
	}
	app.authorizationSnapshot.Store(snapshot)

	deptLogin := loginAs(t, app, "dept-admin", "DeptAdmin@123456")
	crossDeptCreate := authenticatedRequest(app, http.MethodPost, "/api/v1/users", map[string]any{
		"username": "cross-dept-user", "displayName": "Cross", "password": "CrossDept@123456",
		"departmentId": deptB.ID, "status": "ENABLED",
	}, deptLogin)
	if crossDeptCreate.Code != http.StatusForbidden {
		t.Fatalf("cross-department user creation allowed: %d %s", crossDeptCreate.Code, crossDeptCreate.Body.String())
	}

	escalatedRole := authenticatedRequest(app, http.MethodPost, "/api/v1/roles", map[string]any{
		"code": "escalated-scope", "name": "Escalated", "dataScope": "ALL", "status": "ENABLED",
	}, deptLogin)
	if escalatedRole.Code != http.StatusForbidden {
		t.Fatalf("role scope escalation allowed: %d %s", escalatedRole.Code, escalatedRole.Body.String())
	}
}

func TestProfileUpdateAndSessionManagement(t *testing.T) {
	t.Setenv("ENABLE_DEMO_DATA", "false")
	app := newTestApp(t)
	defer app.Close()

	login1 := loginAs(t, app, "admin", "Admin@123456")
	login2 := loginAs(t, app, "admin", "Admin@123456")

	update := authenticatedRequest(app, http.MethodPut, "/api/v1/auth/me", map[string]any{
		"displayName": "Super Admin",
		"email":       "admin@xirang.local",
		"phone":       "13800138000",
	}, login1)
	if update.Code != http.StatusOK || !strings.Contains(update.Body.String(), `"displayName":"Super Admin"`) {
		t.Fatalf("profile update failed: %d %s", update.Code, update.Body.String())
	}

	sessionsResp := authenticatedRequest(app, http.MethodGet, "/api/v1/auth/sessions", nil, login1)
	if sessionsResp.Code != http.StatusOK {
		t.Fatalf("list sessions failed: %d %s", sessionsResp.Code, sessionsResp.Body.String())
	}
	var payload struct {
		Data []struct {
			ID        string `json:"id"`
			IsCurrent bool   `json:"isCurrent"`
		} `json:"data"`
	}
	if err := json.Unmarshal(sessionsResp.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if len(payload.Data) < 2 {
		t.Fatalf("expected at least 2 active sessions, got %d", len(payload.Data))
	}
	var otherID string
	for _, item := range payload.Data {
		if !item.IsCurrent {
			otherID = item.ID
			break
		}
	}
	if otherID == "" {
		t.Fatalf("no non-current session found: %+v", payload.Data)
	}
	revoke := authenticatedRequest(app, http.MethodDelete, "/api/v1/auth/sessions/"+otherID, nil, login1)
	if revoke.Code != http.StatusOK {
		t.Fatalf("revoke session failed: %d %s", revoke.Code, revoke.Body.String())
	}
	revokedCheck := authenticatedRequest(app, http.MethodGet, "/api/v1/auth/me", nil, login2)
	if revokedCheck.Code != http.StatusUnauthorized {
		t.Fatalf("revoked session remained usable: %d %s", revokedCheck.Code, revokedCheck.Body.String())
	}
}

func TestSeedCoreAPIResourcesKeepsNonPermissionedActiveOnExistingDB(t *testing.T) {
	app := newCoreTestApp(t)
	defer app.Close()

	// Remove an authenticated route and mark another non-permissioned route as
	// PENDING_REVIEW to simulate an existing DB upgrading to a newer version.
	if err := app.db.Where("code = ?", "auth.profile.update").Delete(&APIResource{}).Error; err != nil {
		t.Fatal(err)
	}
	if err := app.db.Model(&APIResource{}).Where("code = ?", "auth.me").Update("lifecycle", "PENDING_REVIEW").Error; err != nil {
		t.Fatal(err)
	}
	if err := app.seedCoreAPIResources(); err != nil {
		t.Fatal(err)
	}
	for _, code := range []string{"auth.profile.update", "auth.me"} {
		var res APIResource
		if err := app.db.Where("code = ?", code).First(&res).Error; err != nil {
			t.Fatal(err)
		}
		if res.Lifecycle != "ACTIVE" {
			t.Fatalf("non-permissioned API %s lifecycle = %q, want ACTIVE", code, res.Lifecycle)
		}
	}
}

func TestMigration11UpgradesLegacySystemAssetsAndAllowsUserDelete(t *testing.T) {
	app := newCoreTestApp(t)
	defer app.Close()

	// Recreate legacy NOT NULL + ON DELETE RESTRICT schema for system_assets and reset migration 11.
	if err := app.db.Exec("DROP TABLE system_assets").Error; err != nil {
		t.Fatal(err)
	}
	if err := app.db.Exec(`CREATE TABLE system_assets (
		id integer PRIMARY KEY AUTOINCREMENT,
		created_at datetime,
		updated_at datetime,
		kind varchar(16) NOT NULL,
		original_name varchar(255) NOT NULL,
		stored_name varchar(255) NOT NULL UNIQUE,
		content_type varchar(64) NOT NULL,
		size integer NOT NULL,
		url varchar(512) NOT NULL,
		uploaded_by integer NOT NULL,
		CONSTRAINT fk_system_assets_uploader FOREIGN KEY (uploaded_by) REFERENCES users(id) ON DELETE RESTRICT ON UPDATE CASCADE
	)`).Error; err != nil {
		t.Fatal(err)
	}
	hash, _ := hashPassword("LegacyUploader@123")
	uploader := User{Username: "legacy-uploader", Nickname: "Legacy Uploader", PasswordHash: hash, Status: "ENABLED", AuthVersion: 1}
	if err := app.db.Create(&uploader).Error; err != nil {
		t.Fatal(err)
	}
	if err := app.db.Exec(`INSERT INTO system_assets (kind, original_name, stored_name, content_type, size, url, uploaded_by)
		VALUES ('BUSINESS_FILE', 'legacy.txt', 'legacy-stored.txt', 'text/plain', 10, '/api/v1/files/1/download', ?)`, uploader.ID).Error; err != nil {
		t.Fatal(err)
	}
	if err := app.db.Exec("DELETE FROM schema_migrations WHERE version = 11").Error; err != nil {
		t.Fatal(err)
	}

	if err := migrate(app.db); err != nil {
		t.Fatalf("migration 11 failed: %v", err)
	}
	// Repeat migrate to verify idempotency.
	if err := migrate(app.db); err != nil {
		t.Fatalf("repeat migration 11 failed: %v", err)
	}

	adminLogin := loginAs(t, app, "admin", "Admin@123456")
	resp := authenticatedRequest(app, http.MethodDelete, fmt.Sprintf("/api/v1/users/%d", uploader.ID), nil, adminLogin)
	if resp.Code != http.StatusOK {
		t.Fatalf("delete user after migration 11 failed: %d %s", resp.Code, resp.Body.String())
	}
	var asset SystemAsset
	if err := app.db.Where("stored_name = ?", "legacy-stored.txt").First(&asset).Error; err != nil {
		t.Fatal(err)
	}
	if asset.UploadedBy != nil {
		t.Fatalf("expected migrated asset uploaded_by to be NULL after user deletion, got %v", *asset.UploadedBy)
	}
}
