package migration

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	appconfig "github.com/eryajf/xirang/config"
	authmodel "github.com/eryajf/xirang/model/auth"
	systemmodel "github.com/eryajf/xirang/model/system"
	"github.com/eryajf/xirang/public/security"
	"gorm.io/gorm"
)

type Config = appconfig.Config
type Department = systemmodel.Department
type Role = systemmodel.Role
type User = systemmodel.User
type UserRole = systemmodel.UserRole
type Menu = systemmodel.Menu
type RoleMenuPermission = systemmodel.RoleMenuPermission
type APIResource = systemmodel.APIResource
type RoleAPIResource = systemmodel.RoleAPIResource
type RefreshSession = authmodel.RefreshSession
type OperationLog = systemmodel.OperationLog
type SystemSetting = systemmodel.SystemSetting
type SystemAsset = systemmodel.SystemAsset
type DictionaryType = systemmodel.DictionaryType
type DictionaryItem = systemmodel.DictionaryItem

var hashPassword = security.HashPassword

var referenceMenuRoots = map[string]struct{}{
	"Dashboard": {},
	"Template":  {},
	"Widgets":   {},
	"Examples":  {},
}

// SyncReferenceMenus toggles the complete reference-menu tree without deleting
// source records or their permission history.
func SyncReferenceMenus(db *gorm.DB, enabled bool) error {
	var menus []Menu
	if err := db.Select("id", "parent_id", "name", "status").Find(&menus).Error; err != nil {
		return err
	}
	children := make(map[uint][]uint)
	roots := make([]uint, 0, len(referenceMenuRoots))
	for _, menu := range menus {
		if menu.ParentID != nil {
			children[*menu.ParentID] = append(children[*menu.ParentID], menu.ID)
		} else if _, ok := referenceMenuRoots[menu.Name]; ok {
			roots = append(roots, menu.ID)
		}
	}
	ids := make([]uint, 0)
	seen := make(map[uint]struct{})
	for len(roots) > 0 {
		id := roots[0]
		roots = roots[1:]
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		ids = append(ids, id)
		roots = append(roots, children[id]...)
	}
	if len(ids) == 0 {
		return nil
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	status := "DISABLED"
	if enabled {
		status = "ENABLED"
	}
	return db.Model(&Menu{}).Where("id IN ? AND status <> ?", ids, status).Update("status", status).Error
}

func Apply(db *gorm.DB) error {
	if !db.Migrator().HasTable(&SchemaMigration{}) {
		if err := db.Migrator().CreateTable(&SchemaMigration{}); err != nil {
			return fmt.Errorf("create schema migrations table: %w", err)
		}
	}
	applied, err := migrationApplied(db, 1)
	if err != nil {
		return err
	}
	if !applied {
		if err := db.Transaction(func(tx *gorm.DB) error {
			if err := tx.Migrator().CreateTable(
				&Department{}, &Role{}, &User{}, &UserRole{}, &Menu{}, &RoleMenuPermission{},
				&APIResource{}, &RoleAPIResource{}, &RefreshSession{}, &OperationLog{},
				&SystemSetting{}, &SystemAsset{},
			); err != nil {
				return fmt.Errorf("migration 1: %w", err)
			}
			return tx.Create(&SchemaMigration{Version: 1, AppliedAt: time.Now().UTC()}).Error
		}); err != nil {
			return err
		}
	}
	applied, err = migrationApplied(db, 2)
	if err != nil {
		return err
	}
	if !applied {
		if err := db.Transaction(func(tx *gorm.DB) error {
			// Historical marker retained for databases created during early development.
			// XiRang v1 starts from a fresh schema and does not support pre-v1 upgrades.
			return tx.Create(&SchemaMigration{Version: 2, AppliedAt: time.Now().UTC()}).Error
		}); err != nil {
			return err
		}
	}
	applied, err = migrationApplied(db, 3)
	if err != nil {
		return err
	}
	if !applied {
		if err := db.Transaction(func(tx *gorm.DB) error {
			return tx.Create(&SchemaMigration{Version: 3, AppliedAt: time.Now().UTC()}).Error
		}); err != nil {
			return err
		}
	}
	applied, err = migrationApplied(db, 4)
	if err != nil {
		return err
	}
	if !applied {
		if err := db.Transaction(func(tx *gorm.DB) error {
			return tx.Create(&SchemaMigration{Version: 4, AppliedAt: time.Now().UTC()}).Error
		}); err != nil {
			return err
		}
	}
	applied, err = migrationApplied(db, 5)
	if err != nil {
		return err
	}
	if !applied {
		if err := db.Transaction(func(tx *gorm.DB) error {
			for _, field := range []string{"FixedTab", "IsFullPage", "TextBadge"} {
				if !tx.Migrator().HasColumn(&Menu{}, field) {
					if err := tx.Migrator().AddColumn(&Menu{}, field); err != nil {
						return fmt.Errorf("migration 5 add menus.%s: %w", field, err)
					}
				}
			}
			if err := seedArtReferenceMenus(tx); err != nil {
				return fmt.Errorf("migration 5 reference menus: %w", err)
			}
			return tx.Create(&SchemaMigration{Version: 5, AppliedAt: time.Now().UTC()}).Error
		}); err != nil {
			return err
		}
	}
	applied, err = migrationApplied(db, 6)
	if err != nil {
		return err
	}
	if !applied {
		if err := db.Transaction(func(tx *gorm.DB) error {
			if err := upgradeReferenceMenuRedirects(tx); err != nil {
				return fmt.Errorf("migration 6 reference menu redirects: %w", err)
			}
			return tx.Create(&SchemaMigration{Version: 6, AppliedAt: time.Now().UTC()}).Error
		}); err != nil {
			return err
		}
	}
	applied, err = migrationApplied(db, 7)
	if err != nil {
		return err
	}
	if !applied {
		if err := db.Transaction(func(tx *gorm.DB) error {
			if err := ensureUserCenterMenu(tx); err != nil {
				return fmt.Errorf("migration 7 user center route: %w", err)
			}
			return tx.Create(&SchemaMigration{Version: 7, AppliedAt: time.Now().UTC()}).Error
		}); err != nil {
			return err
		}
	}
	applied, err = migrationApplied(db, 8)
	if err != nil {
		return err
	}
	if !applied {
		if err := db.Transaction(func(tx *gorm.DB) error {
			if !tx.Migrator().HasTable(&Role{}) {
				return tx.Create(&SchemaMigration{Version: 8, AppliedAt: time.Now().UTC()}).Error
			}
			if !tx.Migrator().HasColumn(&Role{}, "DataScope") {
				if err := tx.Migrator().AddColumn(&Role{}, "DataScope"); err != nil {
					return fmt.Errorf("migration 8 add roles.data_scope: %w", err)
				}
			}
			if err := tx.Model(&Role{}).Where("data_scope = '' OR data_scope IS NULL").Update("data_scope", "ALL").Error; err != nil {
				return fmt.Errorf("migration 8 default role data scope: %w", err)
			}
			return tx.Create(&SchemaMigration{Version: 8, AppliedAt: time.Now().UTC()}).Error
		}); err != nil {
			return err
		}
	}
	applied, err = migrationApplied(db, 9)
	if err != nil {
		return err
	}
	if !applied {
		if err := db.Transaction(func(tx *gorm.DB) error {
			if err := tx.Migrator().CreateTable(&DictionaryType{}, &DictionaryItem{}); err != nil {
				return fmt.Errorf("migration 9 dictionary tables: %w", err)
			}
			return tx.Create(&SchemaMigration{Version: 9, AppliedAt: time.Now().UTC()}).Error
		}); err != nil {
			return err
		}
	}
	applied, err = migrationApplied(db, 10)
	if err != nil {
		return err
	}
	if !applied {
		if db.Migrator().HasTable(&Role{}) && !db.Migrator().HasColumn(&Role{}, "DemoPermissionsPending") {
			if err := db.Migrator().AddColumn(&Role{}, "DemoPermissionsPending"); err != nil {
				return err
			}
		}
		if err := db.Create(&SchemaMigration{Version: 10, AppliedAt: time.Now().UTC()}).Error; err != nil {
			return err
		}
	}
	applied, err = migrationApplied(db, 11)
	if err != nil {
		return err
	}
	if !applied {
		if err := db.Transaction(func(tx *gorm.DB) error {
			if err := upgradeSystemAssetsNullableUploader(tx); err != nil {
				return fmt.Errorf("migration 11 system_assets.uploaded_by: %w", err)
			}
			return tx.Create(&SchemaMigration{Version: 11, AppliedAt: time.Now().UTC()}).Error
		}); err != nil {
			return err
		}
	}

	return nil
}

// upgradeSystemAssetsNullableUploader migrates legacy databases where
// system_assets.uploaded_by was NOT NULL with ON DELETE RESTRICT to nullable
// with ON DELETE SET NULL so users who uploaded files can still be deleted.
func upgradeSystemAssetsNullableUploader(tx *gorm.DB) error {
	if !tx.Migrator().HasTable(&SystemAsset{}) {
		return nil
	}
	switch tx.Dialector.Name() {
	case "sqlite":
		type columnInfo struct {
			Name    string
			NotNull int
		}
		var cols []columnInfo
		if err := tx.Raw("PRAGMA table_info('system_assets')").Scan(&cols).Error; err != nil {
			return err
		}
		needsRebuild := false
		for _, col := range cols {
			if col.Name == "uploaded_by" && col.NotNull != 0 {
				needsRebuild = true
				break
			}
		}
		if !needsRebuild {
			type fkInfo struct {
				From     string
				OnDelete string `gorm:"column:on_delete"`
			}
			var fks []fkInfo
			if err := tx.Raw("PRAGMA foreign_key_list('system_assets')").Scan(&fks).Error; err != nil {
				return err
			}
			for _, fk := range fks {
				if fk.From == "uploaded_by" && !strings.EqualFold(fk.OnDelete, "SET NULL") {
					needsRebuild = true
					break
				}
			}
		}
		if !needsRebuild {
			return nil
		}
		if err := tx.Exec("ALTER TABLE system_assets RENAME TO system_assets_legacy").Error; err != nil {
			return err
		}
		for _, indexName := range []string{"idx_system_assets_kind", "idx_system_assets_stored_name", "idx_system_assets_uploaded_by"} {
			if err := tx.Exec("DROP INDEX IF EXISTS " + indexName).Error; err != nil {
				return err
			}
		}
		if err := tx.Migrator().CreateTable(&SystemAsset{}); err != nil {
			return err
		}
		if err := tx.Exec(`INSERT INTO system_assets (id, created_at, updated_at, kind, original_name, stored_name, content_type, size, url, uploaded_by)
			SELECT id, created_at, updated_at, kind, original_name, stored_name, content_type, size, url,
			CASE WHEN uploaded_by = 0 THEN NULL ELSE uploaded_by END
			FROM system_assets_legacy`).Error; err != nil {
			return err
		}
		return tx.Exec("DROP TABLE system_assets_legacy").Error
	case "mysql":
		var constraintNames []string
		if err := tx.Raw(`SELECT CONSTRAINT_NAME FROM INFORMATION_SCHEMA.KEY_COLUMN_USAGE
			WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'system_assets'
			AND COLUMN_NAME = 'uploaded_by' AND REFERENCED_TABLE_NAME IS NOT NULL`).Scan(&constraintNames).Error; err != nil {
			return err
		}
		for _, name := range constraintNames {
			if err := tx.Exec("ALTER TABLE system_assets DROP FOREIGN KEY `" + name + "`").Error; err != nil {
				return err
			}
		}
		if err := tx.Exec("ALTER TABLE system_assets MODIFY COLUMN uploaded_by BIGINT UNSIGNED NULL").Error; err != nil {
			return err
		}
		if err := tx.Exec("UPDATE system_assets SET uploaded_by = NULL WHERE uploaded_by = 0").Error; err != nil {
			return err
		}
		return tx.Migrator().CreateConstraint(&SystemAsset{}, "Uploader")
	default:
		return nil
	}
}

func ensureUserCenterMenu(db *gorm.DB) error {
	var existing Menu
	if err := db.Where("name = ?", "UserCenter").First(&existing).Error; err == nil {
		return nil
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}
	var system Menu
	if err := db.Where("name = ?", "System").First(&system).Error; errors.Is(err, gorm.ErrRecordNotFound) {
		// Fresh databases are seeded after migrations; the regular seed path creates it.
		return nil
	} else if err != nil {
		return err
	}
	return db.Create(&Menu{
		ParentID:  &system.ID,
		Type:      "PAGE",
		Name:      "UserCenter",
		Title:     "个人中心",
		Path:      "/system/user-center",
		Component: "/system/user-center",
		Sort:      80,
		Hidden:    true,
		KeepAlive: true,
		Status:    "ENABLED",
	}).Error
}

func migrationApplied(db *gorm.DB, version uint) (bool, error) {
	var count int64
	if err := db.Model(&SchemaMigration{}).Where("version = ?", version).Count(&count).Error; err != nil {
		return false, err
	}
	return count == 1, nil
}

func Seed(db *gorm.DB, cfg Config) error {
	return db.Transaction(func(tx *gorm.DB) error {
		var role Role
		if err := tx.Where("code = ?", "super_admin").First(&role).Error; errors.Is(err, gorm.ErrRecordNotFound) {
			role = Role{Code: "super_admin", Name: "超级管理员", Description: "平台内置超级管理员", Status: "ENABLED", DataScope: "ALL", IsSystem: true, MenuPermissionVersion: 1, APIPermissionVersion: 1}
			if err := tx.Create(&role).Error; err != nil {
				return err
			}
		} else if err != nil {
			return err
		}
		var user User
		if err := tx.Where("username = ?", "admin").First(&user).Error; errors.Is(err, gorm.ErrRecordNotFound) {
			hash, hashErr := hashPassword(cfg.AdminPassword)
			if hashErr != nil {
				return hashErr
			}
			user = User{Username: "admin", Nickname: "Administrator", PasswordHash: hash, Status: "ENABLED", AuthVersion: 1}
			if err := tx.Create(&user).Error; err != nil {
				return err
			}
			if err := tx.Create(&UserRole{UserID: user.ID, RoleID: role.ID}).Error; err != nil {
				return err
			}
		} else if err != nil {
			return err
		}
		if err := tx.Where("user_id = ? AND role_id = ?", user.ID, role.ID).FirstOrCreate(&UserRole{UserID: user.ID, RoleID: role.ID}).Error; err != nil {
			return err
		}
		var setting SystemSetting
		var systemMenu Menu
		if err := tx.Where("name = ?", "System").First(&systemMenu).Error; errors.Is(err, gorm.ErrRecordNotFound) {
			systemMenu = Menu{Type: "DIRECTORY", Name: "System", Title: "系统管理", Path: "/system", Component: "/index/index", Icon: "ri:settings-3-line", Sort: 100, Status: "ENABLED"}
			if err := tx.Create(&systemMenu).Error; err != nil {
				return err
			}
			pages := []Menu{
				{ParentID: &systemMenu.ID, Type: "PAGE", Name: "SystemUser", Title: "用户管理", Path: "/system/user", Component: "/system/user", Icon: "ri:user-3-line", Sort: 10, Status: "ENABLED"},
				{ParentID: &systemMenu.ID, Type: "PAGE", Name: "SystemRole", Title: "角色管理", Path: "/system/role", Component: "/system/role", Icon: "ri:shield-user-line", Sort: 20, Status: "ENABLED"},
				{ParentID: &systemMenu.ID, Type: "PAGE", Name: "SystemDepartment", Title: "部门管理", Path: "/system/department", Component: "/system/department", Icon: "ri:organization-chart", Sort: 30, Status: "ENABLED"},
				{ParentID: &systemMenu.ID, Type: "PAGE", Name: "SystemMenu", Title: "菜单管理", Path: "/system/menu", Component: "/system/menu", Icon: "ri:menu-line", Sort: 40, Status: "ENABLED"},
				{ParentID: &systemMenu.ID, Type: "PAGE", Name: "SystemAPI", Title: "API 管理", Path: "/system/api", Component: "/system/api-resource", Icon: "ri:code-box-line", Sort: 50, Status: "ENABLED"},
				{ParentID: &systemMenu.ID, Type: "PAGE", Name: "SystemLog", Title: "操作日志", Path: "/system/log", Component: "/system/operation-log", Icon: "ri:file-list-3-line", Sort: 60, Status: "ENABLED"},
				{ParentID: &systemMenu.ID, Type: "PAGE", Name: "SystemSettings", Title: "系统设置", Path: "/system/settings", Component: "/system/settings", Icon: "ri:settings-4-line", Sort: 70, Status: "ENABLED"},
				{ParentID: &systemMenu.ID, Type: "PAGE", Name: "UserCenter", Title: "个人中心", Path: "/system/user-center", Component: "/system/user-center", Icon: "ri:user-line", Sort: 80, Hidden: true, KeepAlive: true, Status: "ENABLED"},
			}
			for i := range pages {
				if err := tx.Create(&pages[i]).Error; err != nil {
					return err
				}
			}
			actions := map[string][]string{
				"SystemUser":       {"create", "update", "delete", "reset-password", "status", "roles"},
				"SystemRole":       {"create", "update", "delete", "menu-permissions", "api-permissions"},
				"SystemDepartment": {"create", "update", "delete"}, "SystemMenu": {"create", "update", "delete"},
				"SystemAPI": {"update", "reconcile"}, "SystemLog": {"purge"}, "SystemSettings": {"update", "upload"},
			}
			for _, page := range pages {
				for index, action := range actions[page.Name] {
					mark := strings.TrimPrefix(page.Path, "/system/") + ":" + action
					button := Menu{ParentID: &page.ID, Type: "BUTTON", Name: page.Name + kebabToPascal(action), Title: action, AuthMark: mark, Sort: (index + 1) * 10, Status: "ENABLED"}
					if err := tx.Create(&button).Error; err != nil {
						return err
					}
				}
			}
		}
		if err := ensureSystemMenuIcons(tx); err != nil {
			return err
		}
		if err := ensureDictionaryMenu(tx); err != nil {
			return err
		}
		if err := ensureSystemMenuCatalog(tx, systemMenu.ID); err != nil {
			return err
		}
		if cfg.DemoData {
			if err := seedDemoDepartments(tx); err != nil {
				return err
			}
			if err := seedDemoTenant(tx); err != nil {
				return err
			}
		}
		if err := tx.First(&setting, 1).Error; errors.Is(err, gorm.ErrRecordNotFound) {
			var home Menu
			if err := tx.Where("name = ?", "Console").First(&home).Error; err != nil {
				return fmt.Errorf("default home menu: %w", err)
			}
			setting = SystemSetting{ID: 1, SiteName: "XiRang Admin", SiteShortName: "XiRang", SiteDescription: "Reusable administration platform", Copyright: "© XiRang", DefaultLanguage: "zh-CN", DefaultTimezone: "Asia/Shanghai", DefaultHomeMenuID: &home.ID, Version: 1}
			if err := tx.Create(&setting).Error; err != nil {
				return err
			}
		} else if err != nil {
			return err
		}
		return nil
	})
}

// SeedDemoAPIPermissions grants the two non-system demo roles a small,
// read-oriented API surface after runtime route resources have been registered.
// Existing grants are preserved and new routes remain pending review.
func SeedDemoAPIPermissions(db *gorm.DB) error {
	return db.Transaction(func(tx *gorm.DB) error {
		var roles []Role
		if err := tx.Where("demo_permissions_pending = ? AND code IN ?", true, []string{"demo_viewer", "demo_operator"}).Find(&roles).Error; err != nil {
			return err
		}
		for _, role := range roles {
			query := tx.Where("access_type = ? AND lifecycle = ?", "PERMISSIONED", "ACTIVE")
			if role.Code == "demo_viewer" {
				query = query.Where("code IN ?", []string{"user.list", "user.read", "department.list", "menu.list", "dictionary.type.list", "dictionary.item.list", "dictionary.read"})
			} else {
				query = query.Where("code IN ?", []string{"user.list", "user.read", "department.list", "department.read", "menu.list", "menu.read", "dictionary.type.list", "dictionary.item.list", "dictionary.read"})
			}
			var resources []APIResource
			if err := query.Find(&resources).Error; err != nil {
				return err
			}
			for _, resource := range resources {
				if err := tx.Where("role_id = ? AND api_resource_id = ?", role.ID, resource.ID).FirstOrCreate(&RoleAPIResource{RoleID: role.ID, APIResourceID: resource.ID}).Error; err != nil {
					return err
				}
			}
			if err := tx.Model(&role).Update("demo_permissions_pending", false).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func seedDemoTenant(tx *gorm.DB) error {
	if err := ensureDemoDepartments(tx); err != nil {
		return err
	}
	roles := []Role{
		{Code: "demo_viewer", Name: "演示查看者", Description: "仅用于开发环境的数据浏览演示", Status: "ENABLED", DataScope: "ALL"},
		{Code: "demo_operator", Name: "演示操作员", Description: "仅用于开发环境的基础操作演示", Status: "ENABLED", DataScope: "ALL"},
	}
	newRoles := map[uint]bool{}
	for i := range roles {
		result := tx.Where("code = ?", roles[i].Code).Attrs(map[string]any{"demo_permissions_pending": true}).FirstOrCreate(&roles[i])
		newRoles[roles[i].ID] = result.RowsAffected > 0
		if err := result.Error; err != nil {
			return err
		}
	}
	var viewer, operator Role
	if err := tx.Where("code = ?", "demo_viewer").First(&viewer).Error; err != nil {
		return err
	}
	if err := tx.Where("code = ?", "demo_operator").First(&operator).Error; err != nil {
		return err
	}

	var departments []Department
	if err := tx.Where("code IN ?", []string{"technology", "product", "operations", "finance"}).Find(&departments).Error; err != nil {
		return err
	}
	departmentIDs := make(map[string]uint, len(departments))
	for _, department := range departments {
		departmentIDs[department.Code] = department.ID
	}
	if len(departmentIDs) < 4 {
		return fmt.Errorf("demo departments are incomplete")
	}

	menuNames := []string{"SystemUser", "SystemRole", "SystemDepartment", "SystemMenu", "SystemAPI", "SystemDictionary"}
	var menus []Menu
	if err := tx.Where("name IN ? AND status = ?", menuNames, "ENABLED").Find(&menus).Error; err != nil {
		return err
	}
	for _, role := range []Role{viewer, operator} {
		if !newRoles[role.ID] {
			continue
		}
		for _, menu := range menus {
			if err := tx.Where("role_id = ? AND menu_id = ?", role.ID, menu.ID).FirstOrCreate(&RoleMenuPermission{RoleID: role.ID, MenuID: menu.ID}).Error; err != nil {
				return err
			}
		}
	}

	users := []struct{ username, nickname, department string }{
		{"demo_chenxi", "陈曦", "technology"}, {"demo_linwan", "林婉", "product"}, {"demo_zhouyu", "周宇", "operations"},
		{"demo_suxin", "苏欣", "finance"}, {"demo_guyan", "顾言", "technology"}, {"demo_luyao", "陆瑶", "product"},
		{"demo_jiangnan", "江南", "operations"}, {"demo_tangning", "唐宁", "finance"}, {"demo_hechuan", "何川", "technology"},
		{"demo_shenqing", "沈清", "product"}, {"demo_xuyuan", "许愿", "operations"}, {"demo_songyi", "宋怡", "finance"},
		{"demo_hanlu", "韩路", "technology"}, {"demo_baizhi", "白芷", "product"}, {"demo_qiaomu", "乔木", "operations"},
		{"demo_wenjing", "文静", "finance"}, {"demo_yuefeng", "岳峰", "technology"}, {"demo_ningxia", "宁夏", "product"},
	}
	for index, item := range users {
		created := false
		var user User
		if err := tx.Where("username = ?", item.username).First(&user).Error; errors.Is(err, gorm.ErrRecordNotFound) {
			hash, hashErr := hashDisabledDemoPassword()
			if hashErr != nil {
				return hashErr
			}
			created = true
			departmentID := departmentIDs[item.department]
			user = User{Username: item.username, Nickname: item.nickname, Email: item.username + "@demo.local", DepartmentID: &departmentID, PasswordHash: hash, Status: "DISABLED", AuthVersion: 1}
			if err := tx.Create(&user).Error; err != nil {
				return err
			}
		} else if err != nil {
			return err
		}
		roleID := viewer.ID
		// Repair credentials created by the earlier predictable demo seed,
		// including accounts that have since been enabled. Custom passwords
		// are preserved. Invalidate access tokens and revoke refresh sessions
		// together so an old refresh token cannot obtain a new access token.
		if security.VerifyPassword(user.PasswordHash, "disabled-demo-account-"+item.username) {
			hash, err := hashDisabledDemoPassword()
			if err != nil {
				return err
			}
			if err := tx.Model(&user).Updates(map[string]any{"password_hash": hash, "auth_version": gorm.Expr("auth_version + 1")}).Error; err != nil {
				return err
			}
			if err := tx.Model(&RefreshSession{}).Where("user_id = ? AND revoked_at IS NULL", user.ID).Update("revoked_at", time.Now().UTC()).Error; err != nil {
				return err
			}
		}
		if index%2 == 1 {
			roleID = operator.ID
		}
		if !created {
			continue
		}
		if err := tx.Where("user_id = ? AND role_id = ?", user.ID, roleID).FirstOrCreate(&UserRole{UserID: user.ID, RoleID: roleID}).Error; err != nil {
			return err
		}
	}

	dictionaries := []struct {
		code, name string
		items      []struct {
			label, value string
			sort         int
		}
	}{
		{"user_status", "用户状态", []struct {
			label, value string
			sort         int
		}{{"启用", "ENABLED", 10}, {"禁用", "DISABLED", 20}}},
		{"user_gender", "用户性别", []struct {
			label, value string
			sort         int
		}{{"男", "MALE", 10}, {"女", "FEMALE", 20}}},
		{"user_type", "用户类型", []struct {
			label, value string
			sort         int
		}{{"演示用户", "DEMO", 10}, {"管理员", "ADMIN", 20}}},
	}
	for _, definition := range dictionaries {
		var typ DictionaryType
		if err := tx.Where("code = ?", definition.code).Attrs(DictionaryType{Code: definition.code, Name: definition.name, Status: "ENABLED"}).FirstOrCreate(&typ).Error; err != nil {
			return err
		}
		for _, item := range definition.items {
			if err := tx.Where("type_id = ? AND value = ?", typ.ID, item.value).FirstOrCreate(&DictionaryItem{TypeID: typ.ID, Label: item.label, Value: item.value, Sort: item.sort, Status: "ENABLED"}).Error; err != nil {
				return err
			}
		}
	}
	return nil
}

func hashDisabledDemoPassword() (string, error) {
	value := make([]byte, 32)
	if _, err := rand.Read(value); err != nil {
		return "", err
	}
	return hashPassword(base64.RawURLEncoding.EncodeToString(value))
}

// ensureDemoDepartments complements, rather than replaces, an administrator's
// department catalog. It is used by the full demo seed so a partially created
// database can be repaired without touching custom departments.
func ensureDemoDepartments(tx *gorm.DB) error {
	definitions := []struct {
		code, name, leader string
		parent             string
		sort               int
	}{
		{"xirang", "星河集团", "张明", "", 10},
		{"technology", "技术中心", "李然", "xirang", 10},
		{"product", "产品中心", "王璐", "xirang", 20},
		{"operations", "运营中心", "陈晨", "xirang", 30},
		{"finance", "财务部", "周宁", "xirang", 40},
		{"engineering-a", "研发一部", "刘洋", "technology", 10},
		{"engineering-b", "研发二部", "赵倩", "technology", 20},
		{"ux", "用户体验组", "孙悦", "product", 10},
	}
	ids := map[string]uint{}
	for _, definition := range definitions {
		var parentID *uint
		if definition.parent != "" {
			id, ok := ids[definition.parent]
			if !ok {
				var parent Department
				if err := tx.Where("code = ?", definition.parent).First(&parent).Error; err != nil {
					return err
				}
				id = parent.ID
			}
			parentID = &id
		}
		var department Department
		if err := tx.Where("code = ?", definition.code).First(&department).Error; errors.Is(err, gorm.ErrRecordNotFound) {
			department = Department{Name: definition.name, Code: definition.code, Leader: definition.leader, ParentID: parentID, Sort: definition.sort, Status: "ENABLED"}
			if err := tx.Create(&department).Error; err != nil {
				return err
			}
		} else if err != nil {
			return err
		}
		ids[definition.code] = department.ID
	}
	return nil
}

func ensureSystemMenuCatalog(tx *gorm.DB, systemID uint) error {
	pages := []struct {
		name, title, path, component, icon string
		sort                               int
	}{
		{"SystemUser", "用户管理", "/system/user", "/system/user", "ri:user-3-line", 10},
		{"SystemRole", "角色管理", "/system/role", "/system/role", "ri:shield-user-line", 20},
		{"SystemDepartment", "部门管理", "/system/department", "/system/department", "ri:organization-chart", 30},
		{"SystemMenu", "菜单管理", "/system/menu", "/system/menu", "ri:menu-line", 40},
		{"SystemAPI", "API 管理", "/system/api", "/system/api-resource", "ri:code-box-line", 50},
		{"SystemLog", "操作日志", "/system/log", "/system/operation-log", "ri:file-list-3-line", 60},
		{"SystemSettings", "系统设置", "/system/settings", "/system/settings", "ri:settings-4-line", 70},
		{"SystemFile", "文件管理", "/system/file", "/system/file", "ri:folder-3-line", 78},
		{"UserCenter", "个人中心", "/system/user-center", "/system/user-center", "ri:user-line", 80},
	}
	actions := map[string][]string{
		"SystemUser":       {"create", "update", "delete", "reset-password", "status", "roles"},
		"SystemRole":       {"create", "update", "delete", "menu-permissions", "api-permissions"},
		"SystemDepartment": {"create", "update", "delete"}, "SystemMenu": {"create", "update", "delete"},
		"SystemAPI": {"update", "reconcile"}, "SystemLog": {"purge"}, "SystemSettings": {"update", "upload"},
		"SystemFile": {"upload", "download", "delete"},
	}
	for _, expected := range pages {
		var page Menu
		err := tx.Where("name = ?", expected.name).First(&page).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			page = Menu{ParentID: &systemID, Type: "PAGE", Name: expected.name, Title: expected.title, Path: expected.path, Component: expected.component, Icon: expected.icon, Sort: expected.sort, Status: "ENABLED"}
			if expected.name == "UserCenter" {
				page.Hidden = true
				page.KeepAlive = true
			}
			if err := tx.Create(&page).Error; err != nil {
				return err
			}
		} else if err != nil {
			return err
		}
		for index, action := range actions[expected.name] {
			name := page.Name + kebabToPascal(action)
			var button Menu
			err := tx.Where("name = ?", name).First(&button).Error
			if errors.Is(err, gorm.ErrRecordNotFound) {
				mark := strings.TrimPrefix(page.Path, "/system/") + ":" + action
				button = Menu{ParentID: &page.ID, Type: "BUTTON", Name: name, Title: buttonActionTitle(action), AuthMark: mark, Sort: (index + 1) * 10, Status: "ENABLED"}
				if err := tx.Create(&button).Error; err != nil {
					return err
				}
			} else if err != nil {
				return err
			}
		}
	}
	return nil
}

// seedDemoDepartments gives a fresh installation a realistic department tree
// for testing. Existing installations retain full control of their data: as
// soon as any department exists, this function performs no inserts or updates.
func seedDemoDepartments(tx *gorm.DB) error {
	var count int64
	if err := tx.Model(&Department{}).Count(&count).Error; err != nil {
		return err
	}
	if count != 0 {
		return nil
	}
	headquarters := Department{Name: "星河集团", Code: "xirang", Leader: "张明", Sort: 10, Status: "ENABLED"}
	if err := tx.Create(&headquarters).Error; err != nil {
		return err
	}
	departments := []Department{
		{ParentID: &headquarters.ID, Name: "技术中心", Code: "technology", Leader: "李然", Sort: 10, Status: "ENABLED"},
		{ParentID: &headquarters.ID, Name: "产品中心", Code: "product", Leader: "王璐", Sort: 20, Status: "ENABLED"},
		{ParentID: &headquarters.ID, Name: "运营中心", Code: "operations", Leader: "陈晨", Sort: 30, Status: "ENABLED"},
		{ParentID: &headquarters.ID, Name: "财务部", Code: "finance", Leader: "周宁", Sort: 40, Status: "ENABLED"},
	}
	for index := range departments {
		if err := tx.Create(&departments[index]).Error; err != nil {
			return err
		}
	}
	technologyID := departments[0].ID
	productID := departments[1].ID
	teams := []Department{
		{ParentID: &technologyID, Name: "研发一部", Code: "engineering-a", Leader: "刘洋", Sort: 10, Status: "ENABLED"},
		{ParentID: &technologyID, Name: "研发二部", Code: "engineering-b", Leader: "赵倩", Sort: 20, Status: "ENABLED"},
		{ParentID: &productID, Name: "用户体验组", Code: "ux", Leader: "孙悦", Sort: 10, Status: "DISABLED"},
	}
	for index := range teams {
		if err := tx.Create(&teams[index]).Error; err != nil {
			return err
		}
	}
	return nil
}

// seedArtReferenceMenus installs the source template's useful reference pages.
// Name is the stable identity: an exact existing row is reused, while a row
// with the same name and different metadata aborts the whole migration.
func seedArtReferenceMenus(tx *gorm.DB) error {
	dashboard, err := ensureReferenceMenu(tx, Menu{Type: "DIRECTORY", Name: "Dashboard", Title: "仪表盘", Path: "/dashboard", Component: "/index/index", Icon: "ri:pie-chart-line", Redirect: "/dashboard/console", Sort: 10, Status: "ENABLED"})
	if err != nil {
		return err
	}
	if err := ensureReferenceChildren(tx, dashboard.ID, []Menu{
		{Type: "PAGE", Name: "Console", Title: "工作台", Path: "/dashboard/console", Component: "/dashboard/console", Icon: "ri:home-smile-2-line", Sort: 10, FixedTab: true, Status: "ENABLED"},
		{Type: "PAGE", Name: "Analysis", Title: "分析页", Path: "/dashboard/analysis", Component: "/dashboard/analysis", Icon: "ri:align-item-bottom-line", Sort: 20, Status: "ENABLED"},
		{Type: "PAGE", Name: "Ecommerce", Title: "电子商务", Path: "/dashboard/ecommerce", Component: "/dashboard/ecommerce", Icon: "ri:bar-chart-box-line", Sort: 30, Status: "ENABLED"},
	}); err != nil {
		return err
	}

	template, err := ensureReferenceMenu(tx, Menu{Type: "DIRECTORY", Name: "Template", Title: "模板中心", Path: "/template", Component: "/index/index", Icon: "ri:apps-2-line", Redirect: "/template/cards", Sort: 20, Status: "ENABLED"})
	if err != nil {
		return err
	}
	if err := ensureReferenceChildren(tx, template.ID, []Menu{
		{Type: "PAGE", Name: "Cards", Title: "卡片", Path: "/template/cards", Component: "/template/cards", Icon: "ri:wallet-line", Sort: 10, Status: "ENABLED"},
		{Type: "PAGE", Name: "Banners", Title: "横幅", Path: "/template/banners", Component: "/template/banners", Icon: "ri:rectangle-line", Sort: 20, Status: "ENABLED"},
		{Type: "PAGE", Name: "Charts", Title: "图表", Path: "/template/charts", Component: "/template/charts", Icon: "ri:bar-chart-box-line", Sort: 30, Status: "ENABLED"},
		{Type: "PAGE", Name: "Map", Title: "地图", Path: "/template/map", Component: "/template/map", Icon: "ri:map-pin-line", Sort: 40, KeepAlive: true, Status: "ENABLED"},
		{Type: "PAGE", Name: "Chat", Title: "聊天", Path: "/template/chat", Component: "/template/chat", Icon: "ri:message-3-line", Sort: 50, KeepAlive: true, Status: "ENABLED"},
		{Type: "PAGE", Name: "Calendar", Title: "日历", Path: "/template/calendar", Component: "/template/calendar", Icon: "ri:calendar-2-line", Sort: 60, KeepAlive: true, Status: "ENABLED"},
		{Type: "PAGE", Name: "Pricing", Title: "定价", Path: "/template/pricing", Component: "/template/pricing", Icon: "ri:money-cny-box-line", Sort: 70, KeepAlive: true, IsFullPage: true, Status: "ENABLED"},
	}); err != nil {
		return err
	}

	widgets, err := ensureReferenceMenu(tx, Menu{Type: "DIRECTORY", Name: "Widgets", Title: "组件中心", Path: "/widgets", Component: "/index/index", Icon: "ri:apps-2-add-line", Redirect: "/widgets/icon", Sort: 30, Status: "ENABLED"})
	if err != nil {
		return err
	}
	if err := ensureReferenceChildren(tx, widgets.ID, []Menu{
		{Type: "PAGE", Name: "Icon", Title: "图标", Path: "/widgets/icon", Component: "/widgets/icon", Icon: "ri:palette-line", Sort: 10, KeepAlive: true, Status: "ENABLED"},
		{Type: "PAGE", Name: "ImageCrop", Title: "图像裁剪", Path: "/widgets/image-crop", Component: "/widgets/image-crop", Icon: "ri:screenshot-line", Sort: 20, KeepAlive: true, Status: "ENABLED"},
		{Type: "PAGE", Name: "Excel", Title: "Excel 导入导出", Path: "/widgets/excel", Component: "/widgets/excel", Icon: "ri:download-2-line", Sort: 30, KeepAlive: true, Status: "ENABLED"},
		{Type: "PAGE", Name: "Video", Title: "视频播放器", Path: "/widgets/video", Component: "/widgets/video", Icon: "ri:vidicon-line", Sort: 40, KeepAlive: true, Status: "ENABLED"},
		{Type: "PAGE", Name: "CountTo", Title: "数字滚动", Path: "/widgets/count-to", Component: "/widgets/count-to", Icon: "ri:anthropic-line", Sort: 50, Status: "ENABLED"},
		{Type: "PAGE", Name: "WangEditor", Title: "富文本编辑器", Path: "/widgets/wang-editor", Component: "/widgets/wang-editor", Icon: "ri:t-box-line", Sort: 60, KeepAlive: true, Status: "ENABLED"},
		{Type: "PAGE", Name: "Watermark", Title: "水印", Path: "/widgets/watermark", Component: "/widgets/watermark", Icon: "ri:water-flash-line", Sort: 70, KeepAlive: true, Status: "ENABLED"},
		{Type: "PAGE", Name: "ContextMenu", Title: "右键菜单", Path: "/widgets/context-menu", Component: "/widgets/context-menu", Icon: "ri:menu-2-line", Sort: 80, KeepAlive: true, Status: "ENABLED"},
		{Type: "PAGE", Name: "Qrcode", Title: "二维码", Path: "/widgets/qrcode", Component: "/widgets/qrcode", Icon: "ri:qr-code-line", Sort: 90, KeepAlive: true, Status: "ENABLED"},
		{Type: "PAGE", Name: "Drag", Title: "拖拽", Path: "/widgets/drag", Component: "/widgets/drag", Icon: "ri:drag-move-fill", Sort: 100, KeepAlive: true, Status: "ENABLED"},
		{Type: "PAGE", Name: "TextScroll", Title: "文字滚动", Path: "/widgets/text-scroll", Component: "/widgets/text-scroll", Icon: "ri:input-method-line", Sort: 110, KeepAlive: true, Status: "ENABLED"},
		{Type: "PAGE", Name: "Fireworks", Title: "礼花", Path: "/widgets/fireworks", Component: "/widgets/fireworks", Icon: "ri:magic-line", Sort: 120, KeepAlive: true, TextBadge: "Hot", Status: "ENABLED"},
		{Type: "IFRAME", Name: "ElementUI", Title: "组件总览", Path: "/outside/iframe/elementui", Icon: "ri:apps-2-line", ExternalURL: "https://element-plus.org/zh-CN/component/overview.html", Sort: 130, Status: "ENABLED"},
	}); err != nil {
		return err
	}

	examples, err := ensureReferenceMenu(tx, Menu{Type: "DIRECTORY", Name: "Examples", Title: "功能示例", Path: "/examples", Component: "/index/index", Icon: "ri:sparkling-line", Redirect: "/examples/permission/switch-role", Sort: 40, Status: "ENABLED"})
	if err != nil {
		return err
	}
	permission, err := ensureReferenceMenu(tx, Menu{ParentID: &examples.ID, Type: "DIRECTORY", Name: "Permission", Title: "前端权限", Path: "/examples/permission", Icon: "ri:fingerprint-line", Sort: 10, Status: "ENABLED"})
	if err != nil {
		return err
	}
	permissionPages := []Menu{
		{Type: "PAGE", Name: "PermissionSwitchRole", Title: "切换权限", Path: "/examples/permission/switch-role", Component: "/examples/permission/switch-role", Icon: "ri:contacts-line", Sort: 10, KeepAlive: true, Status: "ENABLED"},
		{Type: "PAGE", Name: "PermissionButtonAuth", Title: "按钮权限演示", Path: "/examples/permission/button-auth", Component: "/examples/permission/button-auth", Icon: "ri:mouse-line", Sort: 20, KeepAlive: true, Status: "ENABLED"},
		{Type: "PAGE", Name: "PermissionPageVisibility", Title: "超级管理员可见", Path: "/examples/permission/page-visibility", Component: "/examples/permission/page-visibility", Icon: "ri:user-3-line", Sort: 30, KeepAlive: true, Status: "ENABLED"},
	}
	if err := ensureReferenceChildren(tx, permission.ID, permissionPages); err != nil {
		return err
	}
	var buttonPage Menu
	if err := tx.Where("name = ?", "PermissionButtonAuth").First(&buttonPage).Error; err != nil {
		return err
	}
	buttonTitles := []struct{ name, title string }{{"add", "新增"}, {"edit", "编辑"}, {"delete", "删除"}, {"export", "导出"}, {"view", "查看"}, {"publish", "发布"}, {"config", "配置"}, {"manage", "管理"}}
	for index, button := range buttonTitles {
		if _, err := ensureReferenceMenu(tx, Menu{ParentID: &buttonPage.ID, Type: "BUTTON", Name: "PermissionButtonAuth" + titleIdentifier(button.name), Title: button.title, AuthMark: button.name, Sort: (index + 1) * 10, Status: "ENABLED"}); err != nil {
			return err
		}
	}
	return ensureReferenceChildren(tx, examples.ID, []Menu{
		{Type: "PAGE", Name: "Tabs", Title: "标签页", Path: "/examples/tabs", Component: "/examples/tabs", Icon: "ri:price-tag-line", Sort: 20, Status: "ENABLED"},
		{Type: "PAGE", Name: "TablesBasic", Title: "基础表格", Path: "/examples/tables/basic", Component: "/examples/tables/basic", Icon: "ri:layout-grid-line", Sort: 30, KeepAlive: true, Status: "ENABLED"},
		{Type: "PAGE", Name: "Tables", Title: "高级表格", Path: "/examples/tables", Component: "/examples/tables", Icon: "ri:table-3", Sort: 40, KeepAlive: true, Status: "ENABLED"},
		{Type: "PAGE", Name: "Forms", Title: "表单", Path: "/examples/forms", Component: "/examples/forms", Icon: "ri:table-view", Sort: 50, KeepAlive: true, Status: "ENABLED"},
		{Type: "PAGE", Name: "SearchBar", Title: "搜索表单", Path: "/examples/form/search-bar", Component: "/examples/forms/search-bar", Icon: "ri:table-line", Sort: 60, KeepAlive: true, Status: "ENABLED"},
		{Type: "PAGE", Name: "TablesTree", Title: "左右布局表格", Path: "/examples/tables/tree", Component: "/examples/tables/tree", Icon: "ri:layout-2-line", Sort: 70, KeepAlive: true, Status: "ENABLED"},
		{Type: "PAGE", Name: "SocketChat", Title: "Socket 连接", Path: "/examples/socket-chat", Component: "/examples/socket-chat", Icon: "ri:shake-hands-line", Sort: 80, KeepAlive: true, Status: "ENABLED"},
	})
}

func SeedReferenceMenus(tx *gorm.DB) error { return seedArtReferenceMenus(tx) }

func ensureReferenceChildren(tx *gorm.DB, parentID uint, children []Menu) error {
	for index := range children {
		children[index].ParentID = &parentID
		if _, err := ensureReferenceMenu(tx, children[index]); err != nil {
			return err
		}
	}
	return nil
}

// upgradeReferenceMenuRedirects gives databases created before migration 6 an
// explicit directory landing page. Missing or repurposed reference rows and an
// administrator-defined non-empty redirect are all preserved.
func upgradeReferenceMenuRedirects(tx *gorm.DB) error {
	redirects := []struct {
		name      string
		path      string
		component string
		redirect  string
	}{
		{name: "Dashboard", path: "/dashboard", component: "/index/index", redirect: "/dashboard/console"},
		{name: "Template", path: "/template", component: "/index/index", redirect: "/template/cards"},
		{name: "Widgets", path: "/widgets", component: "/index/index", redirect: "/widgets/icon"},
		{name: "Examples", path: "/examples", component: "/index/index", redirect: "/examples/permission/switch-role"},
	}
	for _, expected := range redirects {
		var menu Menu
		identityQuery := "name = ? AND type = ? AND path = ? AND component = ? AND parent_id IS NULL AND redirect = ?"
		identityArgs := []any{expected.name, "DIRECTORY", expected.path, expected.component, ""}
		if err := tx.Where(identityQuery, identityArgs...).First(&menu).Error; errors.Is(err, gorm.ErrRecordNotFound) {
			continue
		} else if err != nil {
			return err
		}
		updateArgs := append([]any{menu.ID}, identityArgs...)
		if err := tx.Model(&Menu{}).Where("id = ? AND "+identityQuery, updateArgs...).Update("redirect", expected.redirect).Error; err != nil {
			return err
		}
	}
	return nil
}

func ensureReferenceMenu(tx *gorm.DB, expected Menu) (Menu, error) {
	var existing Menu
	err := tx.Where("name = ?", expected.Name).First(&existing).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		if err := tx.Create(&expected).Error; err != nil {
			return Menu{}, err
		}
		return expected, nil
	}
	if err != nil {
		return Menu{}, err
	}
	if !sameReferenceMenu(existing, expected) {
		return Menu{}, fmt.Errorf("reference menu %q conflicts with existing menu metadata", expected.Name)
	}
	return existing, nil
}

func sameReferenceMenu(actual, expected Menu) bool {
	return sameMenuParent(actual.ParentID, expected.ParentID) && actual.Type == expected.Type && actual.Name == expected.Name && actual.Title == expected.Title && actual.Path == expected.Path && actual.Component == expected.Component && actual.Icon == expected.Icon && actual.AuthMark == expected.AuthMark && actual.ExternalURL == expected.ExternalURL && actual.Redirect == expected.Redirect && actual.Sort == expected.Sort && actual.Hidden == expected.Hidden && actual.KeepAlive == expected.KeepAlive && actual.FixedTab == expected.FixedTab && actual.IsFullPage == expected.IsFullPage && actual.TextBadge == expected.TextBadge && actual.Status == expected.Status
}

func sameMenuParent(left, right *uint) bool {
	if left == nil || right == nil {
		return left == nil && right == nil
	}
	return *left == *right
}

func titleIdentifier(value string) string {
	if value == "" {
		return ""
	}
	if value[0] >= 'a' && value[0] <= 'z' {
		return string(value[0]-'a'+'A') + value[1:]
	}
	return value
}

func kebabToPascal(value string) string {
	parts := strings.Split(value, "-")
	for i, part := range parts {
		parts[i] = titleIdentifier(part)
	}
	return strings.Join(parts, "")
}

func buttonActionTitle(action string) string {
	titles := map[string]string{
		"create":           "新增",
		"update":           "编辑",
		"delete":           "删除",
		"reset-password":   "重置密码",
		"status":           "变更状态",
		"roles":            "分配角色",
		"menu-permissions": "菜单授权",
		"api-permissions":  "API 授权",
		"reconcile":        "发现同步",
		"purge":            "清理日志",
		"upload":           "上传",
		"download":         "下载",
	}
	if label, ok := titles[action]; ok {
		return label
	}
	return action
}
