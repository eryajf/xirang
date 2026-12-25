package system

import (
	"net/http"

	"github.com/eryajf/xirang/public/common"
	"github.com/gin-gonic/gin"
)

type Registrar interface {
	Register(common.RouteMeta, gin.HandlerFunc)
}

func Register(r Registrar, handlers map[string]gin.HandlerFunc) {
	register := func(method, path, code, name, group, access string) {
		r.Register(common.RouteMeta{Method: method, Path: path, Code: code, Name: name, Group: group, AccessType: access}, handlers[code])
	}
	register(http.MethodGet, "/api/v1/public/system-settings", "public.settings.read", "读取公开系统设置", "系统设置", common.AccessPublic)
	register(http.MethodGet, "/api/v1/dictionaries/:code", "dictionary.read", "读取启用字典", "字典", common.AccessAuthenticated)
	register(http.MethodGet, "/api/v1/users", "user.list", "用户列表", "用户管理", common.AccessPermissioned)
	register(http.MethodPost, "/api/v1/users", "user.create", "创建用户", "用户管理", common.AccessPermissioned)
	register(http.MethodGet, "/api/v1/users/:id", "user.read", "用户详情", "用户管理", common.AccessPermissioned)
	register(http.MethodPut, "/api/v1/users/:id", "user.update", "更新用户", "用户管理", common.AccessPermissioned)
	register(http.MethodDelete, "/api/v1/users/:id", "user.delete", "删除用户", "用户管理", common.AccessPermissioned)
	register(http.MethodPatch, "/api/v1/users/:id/status", "user.status", "变更用户状态", "用户管理", common.AccessPermissioned)
	register(http.MethodPut, "/api/v1/users/:id/roles", "user.roles", "分配用户角色", "用户管理", common.AccessPermissioned)
	register(http.MethodPost, "/api/v1/users/:id/reset-password", "user.reset_password", "重置用户密码", "用户管理", common.AccessPermissioned)
	register(http.MethodGet, "/api/v1/roles", "role.list", "角色列表", "角色管理", common.AccessPermissioned)
	register(http.MethodPost, "/api/v1/roles", "role.create", "创建角色", "角色管理", common.AccessPermissioned)
	register(http.MethodGet, "/api/v1/roles/:id", "role.read", "角色详情", "角色管理", common.AccessPermissioned)
	register(http.MethodPut, "/api/v1/roles/:id", "role.update", "更新角色", "角色管理", common.AccessPermissioned)
	register(http.MethodDelete, "/api/v1/roles/:id", "role.delete", "删除角色", "角色管理", common.AccessPermissioned)
	register(http.MethodGet, "/api/v1/roles/:id/permissions", "role.permissions.read", "角色权限详情", "角色管理", common.AccessPermissioned)
	register(http.MethodPut, "/api/v1/roles/:id/menu-permissions", "role.permissions.menu", "保存菜单权限", "角色管理", common.AccessPermissioned)
	register(http.MethodPut, "/api/v1/roles/:id/api-permissions", "role.permissions.api", "保存 API 权限", "角色管理", common.AccessPermissioned)
	register(http.MethodGet, "/api/v1/departments", "department.list", "部门列表", "部门管理", common.AccessPermissioned)
	register(http.MethodPost, "/api/v1/departments", "department.create", "创建部门", "部门管理", common.AccessPermissioned)
	register(http.MethodGet, "/api/v1/departments/:id", "department.read", "部门详情", "部门管理", common.AccessPermissioned)
	register(http.MethodPut, "/api/v1/departments/:id", "department.update", "更新部门", "部门管理", common.AccessPermissioned)
	register(http.MethodDelete, "/api/v1/departments/:id", "department.delete", "删除部门", "部门管理", common.AccessPermissioned)
	register(http.MethodGet, "/api/v1/menus", "menu.list", "菜单列表", "菜单管理", common.AccessPermissioned)
	register(http.MethodPost, "/api/v1/menus", "menu.create", "创建菜单", "菜单管理", common.AccessPermissioned)
	register(http.MethodGet, "/api/v1/menus/:id", "menu.read", "菜单详情", "菜单管理", common.AccessPermissioned)
	register(http.MethodPut, "/api/v1/menus/:id", "menu.update", "更新菜单", "菜单管理", common.AccessPermissioned)
	register(http.MethodDelete, "/api/v1/menus/:id", "menu.delete", "删除菜单", "菜单管理", common.AccessPermissioned)
	register(http.MethodGet, "/api/v1/menu-components", "menu.components", "菜单组件清单", "菜单管理", common.AccessPermissioned)
	register(http.MethodGet, "/api/v1/api-resources", "api.list", "API 资源列表", "API 管理", common.AccessPermissioned)
	register(http.MethodGet, "/api/v1/api-resources/:id", "api.read", "API 资源详情", "API 管理", common.AccessPermissioned)
	register(http.MethodPut, "/api/v1/api-resources/:id", "api.update", "更新 API 元数据", "API 管理", common.AccessPermissioned)
	register(http.MethodGet, "/api/v1/api-resources/runtime", "api.runtime", "运行时 API 快照", "API 管理", common.AccessInternal)
	register(http.MethodGet, "/api/v1/api-resources/reconcile/preview", "api.reconcile.preview", "预览 API 同步", "API 管理", common.AccessInternal)
	register(http.MethodPost, "/api/v1/api-resources/reconcile", "api.reconcile", "同步 API", "API 管理", common.AccessInternal)
	register(http.MethodGet, "/api/v1/operation-logs", "audit.list", "操作日志列表", "操作日志", common.AccessPermissioned)
	register(http.MethodGet, "/api/v1/operation-logs/:id", "audit.read", "操作日志详情", "操作日志", common.AccessPermissioned)
	register(http.MethodDelete, "/api/v1/operation-logs/purge", "audit.purge", "清理操作日志", "操作日志", common.AccessInternal)
	register(http.MethodGet, "/api/v1/system/settings", "settings.read", "系统设置详情", "系统设置", common.AccessPermissioned)
	register(http.MethodPut, "/api/v1/system/settings", "settings.update", "更新系统设置", "系统设置", common.AccessPermissioned)
	register(http.MethodPost, "/api/v1/system/settings/assets", "settings.asset.upload", "上传品牌资源", "系统设置", common.AccessPermissioned)
	register(http.MethodGet, "/api/v1/files", "file.list", "文件列表", "文件服务", common.AccessPermissioned)
	register(http.MethodPost, "/api/v1/files", "file.upload", "上传文件", "文件服务", common.AccessPermissioned)
	register(http.MethodGet, "/api/v1/files/:id/download", "file.download", "下载文件", "文件服务", common.AccessPermissioned)
	register(http.MethodDelete, "/api/v1/files/:id", "file.delete", "删除文件", "文件服务", common.AccessPermissioned)
	register(http.MethodGet, "/api/v1/dictionary-types", "dictionary.type.list", "字典类型列表", "字典管理", common.AccessPermissioned)
	register(http.MethodPost, "/api/v1/dictionary-types", "dictionary.type.create", "创建字典类型", "字典管理", common.AccessPermissioned)
	register(http.MethodPut, "/api/v1/dictionary-types/:id", "dictionary.type.update", "更新字典类型", "字典管理", common.AccessPermissioned)
	register(http.MethodDelete, "/api/v1/dictionary-types/:id", "dictionary.type.delete", "删除字典类型", "字典管理", common.AccessPermissioned)
	register(http.MethodGet, "/api/v1/dictionary-types/:id/items", "dictionary.item.list", "字典项列表", "字典管理", common.AccessPermissioned)
	register(http.MethodPost, "/api/v1/dictionary-types/:id/items", "dictionary.item.create", "创建字典项", "字典管理", common.AccessPermissioned)
	register(http.MethodPut, "/api/v1/dictionary-items/:id", "dictionary.item.update", "更新字典项", "字典管理", common.AccessPermissioned)
	register(http.MethodDelete, "/api/v1/dictionary-items/:id", "dictionary.item.delete", "删除字典项", "字典管理", common.AccessPermissioned)
}
