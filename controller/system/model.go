package system

import (
	"github.com/eryajf/xirang/global"
	"github.com/eryajf/xirang/migration"
	authmodel "github.com/eryajf/xirang/model/auth"
	systemmodel "github.com/eryajf/xirang/model/system"
)

// These aliases are temporary package-boundary compatibility while handlers
// are split into controller/logic/service. They ensure GORM sees precisely the
// target root-layer models, rather than a second set of table definitions.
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
