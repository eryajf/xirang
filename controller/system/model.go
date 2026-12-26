package system

import (
	"github.com/eryajf/xirang/global"
	"github.com/eryajf/xirang/migration"
	authmodel "github.com/eryajf/xirang/model/auth"
	systemmodel "github.com/eryajf/xirang/model/system"
)

// Type aliases keep handlers and migrations on the same GORM model definitions.
type BaseModel = global.BaseModel
type User = systemmodel.User
type Role = systemmodel.Role
type UserRole = systemmodel.UserRole
type Department = systemmodel.Department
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
type SchemaMigration = migration.SchemaMigration
