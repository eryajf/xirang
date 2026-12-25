package system

import (
	"strings"
	"time"

	"github.com/eryajf/xirang/global"
	"gorm.io/gorm"
)

type User struct {
	global.BaseModel
	Username     string      `json:"username" gorm:"size:64;uniqueIndex;not null"`
	Nickname     string      `json:"nickname" gorm:"size:64;not null"`
	PasswordHash string      `json:"-" gorm:"size:255;not null"`
	Email        string      `json:"email" gorm:"size:255"`
	Phone        string      `json:"phone" gorm:"size:32"`
	Avatar       string      `json:"avatar" gorm:"size:512"`
	DepartmentID *uint       `json:"departmentId" gorm:"index"`
	Department   *Department `json:"-" gorm:"constraint:OnUpdate:CASCADE,OnDelete:SET NULL;"`
	Status       string      `json:"status" gorm:"size:16;index;not null;check:chk_users_status,status IN ('ENABLED','DISABLED')"`
	AuthVersion  uint64      `json:"-" gorm:"not null;default:1"`
	Roles        []Role      `json:"roles,omitempty" gorm:"many2many:user_roles"`
}
type Role struct {
	global.BaseModel
	Code                   string `json:"code" gorm:"size:64;uniqueIndex;not null"`
	Name                   string `json:"name" gorm:"size:64;not null"`
	Description            string `json:"description" gorm:"size:512"`
	Status                 string `json:"status" gorm:"size:16;index;not null;check:chk_roles_status,status IN ('ENABLED','DISABLED')"`
	DataScope              string `json:"dataScope" gorm:"size:32;not null;default:ALL;check:chk_roles_data_scope,data_scope IN ('ALL','DEPARTMENT_AND_CHILDREN','DEPARTMENT','SELF')"`
	IsSystem               bool   `json:"isSystem" gorm:"not null;default:false"`
	DemoPermissionsPending bool   `json:"-" gorm:"not null;default:false"`
	MenuPermissionVersion  uint64 `json:"menuPermissionVersion" gorm:"not null;default:1"`
	APIPermissionVersion   uint64 `json:"apiPermissionVersion" gorm:"not null;default:1"`
}
type UserRole struct {
	UserID uint `gorm:"primaryKey"`
	RoleID uint `gorm:"primaryKey"`
	User   User `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
	Role   Role `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
}
type Department struct {
	global.BaseModel
	ParentID *uint        `json:"parentId" gorm:"index"`
	Parent   *Department  `json:"-" gorm:"foreignKey:ParentID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;"`
	Name     string       `json:"name" gorm:"size:64;not null"`
	Code     string       `json:"code" gorm:"size:64;uniqueIndex;not null"`
	Leader   string       `json:"leader" gorm:"size:64"`
	Sort     int          `json:"sort" gorm:"not null;default:0"`
	Status   string       `json:"status" gorm:"size:16;index;not null;check:chk_departments_status,status IN ('ENABLED','DISABLED')"`
	Children []Department `json:"children,omitempty" gorm:"-"`
}
type Menu struct {
	global.BaseModel
	ParentID    *uint   `json:"parentId" gorm:"index;uniqueIndex:idx_menu_parent_auth;uniqueIndex:idx_menu_parent_path"`
	Parent      *Menu   `json:"-" gorm:"foreignKey:ParentID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;"`
	Type        string  `json:"type" gorm:"size:16;index;not null;check:chk_menus_type,type IN ('DIRECTORY','PAGE','IFRAME','EXTERNAL','BUTTON')"`
	Name        string  `json:"name" gorm:"size:64;uniqueIndex;not null"`
	Title       string  `json:"title" gorm:"size:64;not null"`
	Path        string  `json:"path" gorm:"size:255"`
	PathKey     *string `json:"-" gorm:"size:255;uniqueIndex:idx_menu_parent_path"`
	Component   string  `json:"component" gorm:"size:255"`
	Icon        string  `json:"icon" gorm:"size:128"`
	AuthMark    string  `json:"authMark" gorm:"size:128;index"`
	AuthKey     *string `json:"-" gorm:"size:128;uniqueIndex:idx_menu_parent_auth"`
	ExternalURL string  `json:"link" gorm:"size:512"`
	Redirect    string  `json:"redirect" gorm:"size:255"`
	Sort        int     `json:"sort" gorm:"not null;default:0"`
	Hidden      bool    `json:"hidden" gorm:"not null;default:false"`
	KeepAlive   bool    `json:"keepAlive" gorm:"not null;default:false"`
	FixedTab    bool    `json:"fixedTab" gorm:"not null;default:false"`
	IsFullPage  bool    `json:"isFullPage" gorm:"not null;default:false"`
	TextBadge   string  `json:"textBadge" gorm:"size:64"`
	Status      string  `json:"status" gorm:"size:16;index;not null;check:chk_menus_status,status IN ('ENABLED','DISABLED')"`
	Children    []Menu  `json:"children,omitempty" gorm:"-"`
}

func (m *Menu) BeforeSave(_ *gorm.DB) error {
	if value := strings.TrimSpace(m.Path); value != "" {
		m.PathKey = &value
	} else {
		m.PathKey = nil
	}
	if m.Type == "BUTTON" {
		if value := strings.TrimSpace(m.AuthMark); value != "" {
			m.AuthKey = &value
		} else {
			m.AuthKey = nil
		}
	} else {
		m.AuthKey = nil
	}
	return nil
}

type RoleMenuPermission struct {
	RoleID uint `gorm:"primaryKey"`
	MenuID uint `gorm:"primaryKey"`
	Role   Role `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
	Menu   Menu `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
}
type APIResource struct {
	global.BaseModel
	Method      string `json:"method" gorm:"size:16;uniqueIndex:idx_api_method_path;not null"`
	Path        string `json:"path" gorm:"size:255;uniqueIndex:idx_api_method_path;not null"`
	Code        string `json:"code" gorm:"size:128;uniqueIndex;not null"`
	Name        string `json:"name" gorm:"size:128;not null"`
	Group       string `json:"group" gorm:"column:api_group;size:64;index"`
	Description string `json:"description" gorm:"size:512"`
	AccessType  string `json:"accessType" gorm:"size:24;index;not null;check:chk_api_access,access_type IN ('PUBLIC','AUTHENTICATED','PERMISSIONED','INTERNAL','UNCLASSIFIED')"`
	Lifecycle   string `json:"lifecycle" gorm:"size:24;index;not null;check:chk_api_lifecycle,lifecycle IN ('PENDING_REVIEW','ACTIVE','DISABLED','OFFLINE')"`
	Handler     string `json:"handler" gorm:"size:255"`
	Fingerprint string `json:"fingerprint" gorm:"size:64"`
}
type RoleAPIResource struct {
	RoleID        uint        `gorm:"primaryKey"`
	APIResourceID uint        `gorm:"primaryKey"`
	Role          Role        `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
	APIResource   APIResource `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
}
type OperationLog struct {
	ID         uint      `json:"id" gorm:"primaryKey"`
	RequestID  string    `json:"requestId" gorm:"size:36;index"`
	UserID     *uint     `json:"userId" gorm:"index"`
	User       *User     `json:"-" gorm:"constraint:OnUpdate:CASCADE,OnDelete:SET NULL;"`
	Username   string    `json:"username" gorm:"size:64;index"`
	Method     string    `json:"method" gorm:"size:16;index"`
	Path       string    `json:"path" gorm:"size:255;index"`
	StatusCode int       `json:"statusCode" gorm:"index"`
	Result     string    `json:"result" gorm:"size:16;index;not null;default:UNKNOWN"`
	ErrorKey   string    `json:"errorKey" gorm:"size:64;index"`
	Detail     string    `json:"detail" gorm:"type:text"`
	DurationMS int64     `json:"durationMs"`
	IPAddress  string    `json:"ipAddress" gorm:"size:64"`
	UserAgent  string    `json:"userAgent" gorm:"size:512"`
	CreatedAt  time.Time `json:"createdAt" gorm:"index"`
}
type SystemSetting struct {
	ID                  uint      `json:"id" gorm:"primaryKey"`
	SiteName            string    `json:"siteName" gorm:"size:128;not null"`
	SiteShortName       string    `json:"siteShortName" gorm:"size:32;not null"`
	SiteDescription     string    `json:"siteDescription" gorm:"size:512"`
	LogoURL             string    `json:"logoUrl" gorm:"size:512"`
	FaviconURL          string    `json:"faviconUrl" gorm:"size:512"`
	Copyright           string    `json:"copyright" gorm:"size:255"`
	DefaultLanguage     string    `json:"defaultLanguage" gorm:"size:16;not null"`
	DefaultTimezone     string    `json:"defaultTimezone" gorm:"size:64;not null"`
	DefaultHomeMenuID   *uint     `json:"defaultHomeMenuId"`
	DefaultHomeMenu     *Menu     `json:"-" gorm:"foreignKey:DefaultHomeMenuID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;"`
	RegistrationEnabled bool      `json:"registrationEnabled" gorm:"not null;default:false"`
	RegistrationRoleID  *uint     `json:"registrationRoleId"`
	RegistrationRole    *Role     `json:"-" gorm:"foreignKey:RegistrationRoleID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;"`
	Version             uint64    `json:"version" gorm:"not null;default:1"`
	UpdatedBy           *uint     `json:"updatedBy"`
	Updater             *User     `json:"-" gorm:"foreignKey:UpdatedBy;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;"`
	CreatedAt           time.Time `json:"createdAt"`
	UpdatedAt           time.Time `json:"updatedAt"`
}
type SystemAsset struct {
	global.BaseModel
	Kind         string `json:"kind" gorm:"size:16;index;not null"`
	OriginalName string `json:"originalName" gorm:"size:255;not null"`
	StoredName   string `json:"-" gorm:"size:255;uniqueIndex;not null"`
	ContentType  string `json:"contentType" gorm:"size:64;not null"`
	Size         int64  `json:"size" gorm:"not null"`
	URL          string `json:"url" gorm:"size:512;not null"`
	UploadedBy   *uint  `json:"uploadedBy" gorm:"index"`
	Uploader     *User  `json:"-" gorm:"foreignKey:UploadedBy;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;"`
}

// DictionaryType and DictionaryItem provide a small, application-neutral
// option registry. Business modules can depend on the read API without adding
// their own lookup tables for every status or category field.
type DictionaryType struct {
	global.BaseModel
	Code        string `json:"code" gorm:"size:64;uniqueIndex;not null"`
	Name        string `json:"name" gorm:"size:64;not null"`
	Description string `json:"description" gorm:"size:512"`
	Status      string `json:"status" gorm:"size:16;index;not null;check:chk_dictionary_types_status,status IN ('ENABLED','DISABLED')"`
}

type DictionaryItem struct {
	global.BaseModel
	TypeID      uint           `json:"typeId" gorm:"uniqueIndex:idx_dictionary_item_value;not null"`
	Type        DictionaryType `json:"-" gorm:"constraint:OnUpdate:CASCADE,OnDelete:RESTRICT;"`
	Label       string         `json:"label" gorm:"size:64;not null"`
	Value       string         `json:"value" gorm:"size:128;uniqueIndex:idx_dictionary_item_value;not null"`
	Description string         `json:"description" gorm:"size:512"`
	Sort        int            `json:"sort" gorm:"not null;default:0"`
	Status      string         `json:"status" gorm:"size:16;index;not null;check:chk_dictionary_items_status,status IN ('ENABLED','DISABLED')"`
}
