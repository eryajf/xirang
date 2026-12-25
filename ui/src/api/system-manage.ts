import request, { axiosInstance } from '@/utils/http'
import type { PublicSystemSettings } from '@/config/runtime'

export interface Page<T> {
  records: T[]
  current: number
  size: number
  total: number
}

export interface UserItem {
  id: number
  username: string
  displayName: string
  email?: string
  phone?: string
  userGender?: string
  avatar?: string
  departmentId?: number
  departmentName?: string
  status: string
  roleIds: number[]
  roleNames?: string[]
  createdAt: string
}

export interface RoleItem {
  id: number
  name: string
  code: string
  description?: string
  status: string
  dataScope: 'ALL' | 'DEPARTMENT_AND_CHILDREN' | 'DEPARTMENT' | 'SELF'
  isSystem: boolean
  menuPermissionVersion: number
  apiPermissionVersion: number
  createdAt: string
}

export interface DepartmentItem {
  id: number
  parentId?: number
  name: string
  code: string
  leader?: string
  sort: number
  status: string
  children?: DepartmentItem[]
}

export interface DictionaryTypeItem {
  id: number
  code: string
  name: string
  description?: string
  status: string
}

export interface DictionaryItem {
  id: number
  typeId: number
  label: string
  value: string
  description?: string
  sort: number
  status: string
}

export interface DictionaryResult {
  type: DictionaryTypeItem
  items: DictionaryItem[]
}

export interface MenuItem {
  id: number
  parentId?: number
  type: 'DIRECTORY' | 'PAGE' | 'IFRAME' | 'EXTERNAL' | 'BUTTON'
  title: string
  name?: string
  path?: string
  component?: string
  icon?: string
  authMark?: string
  link?: string
  redirect?: string
  sort: number
  status: string
  hidden?: boolean
  keepAlive?: boolean
  fixedTab?: boolean
  isFullPage?: boolean
  textBadge?: string
  children?: MenuItem[]
}

export interface ApiResourceItem {
  id: number
  code: string
  name: string
  group: string
  description?: string
  method: string
  path: string
  accessType: 'PUBLIC' | 'AUTHENTICATED' | 'PERMISSIONED' | 'INTERNAL' | 'UNCLASSIFIED'
  lifecycle: 'PENDING_REVIEW' | 'ACTIVE' | 'DISABLED' | 'OFFLINE'
  handler?: string
  fingerprint?: string
  updatedAt?: string
}

export interface OperationLogItem {
  id: number
  requestId: string
  actorId?: number
  actorName?: string
  action: string
  resource: string
  method: string
  path: string
  statusCode: number
  success: boolean
  result?: string
  error?: string
  durationMs: number
  ip: string
  userAgent?: string
  detail?: unknown
  createdAt: string
}

export interface SystemSettings extends PublicSystemSettings {
  id: number
  defaultHomeMenuId?: number
  registrationRoleId?: number
  version: number
  updatedAt?: string
}

export interface PermissionSnapshot {
  menu: { menuIds: number[]; buttonIds?: number[]; version: number; etag: string }
  api: { apiResourceIds: number[]; version: number; etag: string }
}

export interface ReconcilePreview {
  fingerprint: string
  added: ApiResourceItem[]
  changed: ApiResourceItem[]
  restored: ApiResourceItem[]
  offline: ApiResourceItem[]
  unclassified: ApiResourceItem[]
}

export interface ApiResourceDetail {
  resource: ApiResourceItem
  roleIds: number[]
}

export interface BusinessFileItem {
  id: number
  kind: string
  originalName: string
  contentType: string
  size: number
  url: string
  uploadedBy?: number
  createdAt: string
}

export const fetchGetUserList = (params: Record<string, unknown>) =>
  request.get<Page<UserItem>>({ url: '/api/v1/users', params })
export const createUser = (data: Record<string, unknown>) =>
  request.post<UserItem>({ url: '/api/v1/users', data })
export const updateUser = (id: number, data: Record<string, unknown>) =>
  request.put<UserItem>({ url: `/api/v1/users/${id}`, data })
export const deleteUser = (id: number) => request.del<void>({ url: `/api/v1/users/${id}` })
export const updateUserStatus = (id: number, status: string) =>
  request.patch<void>({ url: `/api/v1/users/${id}/status`, data: { status } })
export const updateUserRoles = (id: number, roleIds: number[]) =>
  request.put<void>({ url: `/api/v1/users/${id}/roles`, data: { roleIds } })
export const resetUserPassword = (id: number, password: string) =>
  request.post<void>({ url: `/api/v1/users/${id}/reset-password`, data: { password } })

export const fetchGetRoleList = (
  params: Record<string, unknown>,
  options?: { showErrorMessage?: boolean }
) => request.get<Page<RoleItem>>({ url: '/api/v1/roles', params, ...options })
export const createRole = (data: Record<string, unknown>) =>
  request.post<RoleItem>({ url: '/api/v1/roles', data })
export const updateRole = (id: number, data: Record<string, unknown>) =>
  request.put<RoleItem>({ url: `/api/v1/roles/${id}`, data })
export const deleteRole = (id: number) => request.del<void>({ url: `/api/v1/roles/${id}` })
export const fetchRolePermissions = (id: number) =>
  request.get<PermissionSnapshot>({ url: `/api/v1/roles/${id}/permissions` })
export const updateRoleMenuPermissions = (
  id: number,
  menuIds: number[],
  buttonIds: number[],
  etag: string
) =>
  request.put<PermissionSnapshot['menu']>({
    url: `/api/v1/roles/${id}/menu-permissions`,
    data: { menuIds, buttonIds },
    headers: { 'If-Match': etag }
  })
export const updateRoleApiPermissions = (id: number, apiResourceIds: number[], etag: string) =>
  request.put<PermissionSnapshot['api']>({
    url: `/api/v1/roles/${id}/api-permissions`,
    data: { apiResourceIds },
    headers: { 'If-Match': etag }
  })

export const fetchDepartments = (tree = true, options?: { showErrorMessage?: boolean }) =>
  request.get<DepartmentItem[]>({ url: '/api/v1/departments', params: { tree }, ...options })
export const createDepartment = (data: Partial<DepartmentItem>) =>
  request.post<DepartmentItem>({ url: '/api/v1/departments', data })
export const updateDepartment = (id: number, data: Partial<DepartmentItem>) =>
  request.put<DepartmentItem>({ url: `/api/v1/departments/${id}`, data })
export const deleteDepartment = (id: number) =>
  request.del<void>({ url: `/api/v1/departments/${id}` })

export const fetchDictionaryTypes = (params: Record<string, unknown>) =>
  request.get<Page<DictionaryTypeItem>>({ url: '/api/v1/dictionary-types', params })
export const createDictionaryType = (data: Partial<DictionaryTypeItem>) =>
  request.post<DictionaryTypeItem>({ url: '/api/v1/dictionary-types', data })
export const updateDictionaryType = (id: number, data: Partial<DictionaryTypeItem>) =>
  request.put<DictionaryTypeItem>({ url: `/api/v1/dictionary-types/${id}`, data })
export const deleteDictionaryType = (id: number) =>
  request.del<void>({ url: `/api/v1/dictionary-types/${id}` })
export const fetchDictionaryItems = (typeId: number) =>
  request.get<DictionaryItem[]>({ url: `/api/v1/dictionary-types/${typeId}/items` })
export const createDictionaryItem = (typeId: number, data: Partial<DictionaryItem>) =>
  request.post<DictionaryItem>({ url: `/api/v1/dictionary-types/${typeId}/items`, data })
export const updateDictionaryItem = (id: number, data: Partial<DictionaryItem>) =>
  request.put<DictionaryItem>({ url: `/api/v1/dictionary-items/${id}`, data })
export const deleteDictionaryItem = (id: number) =>
  request.del<void>({ url: `/api/v1/dictionary-items/${id}` })
export const fetchDictionary = (code: string, options?: { showErrorMessage?: boolean }) =>
  request.get<DictionaryResult>({
    url: `/api/v1/dictionaries/${encodeURIComponent(code)}`,
    ...options
  })

export const fetchGetMenuList = (options?: { showErrorMessage?: boolean }) =>
  request.get<MenuItem[]>({ url: '/api/v1/menus', ...options })
export const createMenu = (data: Partial<MenuItem>) =>
  request.post<MenuItem>({ url: '/api/v1/menus', data })
export const updateMenu = (id: number, data: Partial<MenuItem>) =>
  request.put<MenuItem>({ url: `/api/v1/menus/${id}`, data })
export const deleteMenu = (id: number) => request.del<void>({ url: `/api/v1/menus/${id}` })
export const fetchMenuComponents = () =>
  request.get<Array<{ key: string; source: string }>>({ url: '/api/v1/menu-components' })

export const fetchApiResources = (params: Record<string, unknown> = {}) =>
  request.get<Page<ApiResourceItem>>({ url: '/api/v1/api-resources', params })
export const fetchApiResource = (id: number) =>
  request.get<ApiResourceDetail>({ url: `/api/v1/api-resources/${id}` })
export const updateApiResource = (id: number, data: Partial<ApiResourceItem>) =>
  request.put<ApiResourceDetail>({ url: `/api/v1/api-resources/${id}`, data })
export const fetchRuntimeApis = () =>
  request.get<ApiResourceItem[]>({ url: '/api/v1/api-resources/runtime' })
export const previewApiReconcile = () =>
  request.get<ReconcilePreview>({ url: '/api/v1/api-resources/reconcile/preview' })
export const reconcileApis = (fingerprint: string) =>
  request.post<{ fingerprint: string; applied: number }>({
    url: '/api/v1/api-resources/reconcile',
    data: { fingerprint }
  })

export const fetchOperationLogs = (params: Record<string, unknown>) =>
  request.get<Page<OperationLogItem>>({ url: '/api/v1/operation-logs', params })
export const fetchOperationLog = (id: number) =>
  request.get<OperationLogItem>({ url: `/api/v1/operation-logs/${id}` })
export const purgeOperationLogs = (before: string) =>
  request.del<{ deleted: number }>({
    url: '/api/v1/operation-logs/purge',
    params: { before, confirm: 'PURGE' }
  })

export const fetchSystemSettings = () =>
  request.get<SystemSettings>({ url: '/api/v1/system/settings' })
export const updateSystemSettings = (data: Partial<SystemSettings>, etag: string) =>
  request.put<SystemSettings>({
    url: '/api/v1/system/settings',
    data,
    headers: { 'If-Match': etag }
  })
export const uploadBrandAsset = (kind: 'logo' | 'favicon', file: File) => {
  const data = new FormData()
  data.append('kind', kind)
  data.append('file', file)
  return request.post<{ url: string }>({ url: '/api/v1/system/settings/assets', data })
}

export const fetchBusinessFiles = (params: Record<string, unknown> = {}) =>
  request.get<Page<BusinessFileItem>>({ url: '/api/v1/files', params })

export const uploadBusinessFile = (file: File) => {
  const data = new FormData()
  data.append('file', file)
  return request.post<BusinessFileItem>({ url: '/api/v1/files', data })
}

export const deleteBusinessFile = (id: number) =>
  request.del<{ id: number }>({ url: `/api/v1/files/${id}` })

export const downloadBusinessFile = async (id: number, filename: string) => {
  const response = await axiosInstance.get<Blob>(`/api/v1/files/${id}/download`, {
    responseType: 'blob'
  })
  const objectUrl = URL.createObjectURL(response.data)
  try {
    const link = document.createElement('a')
    link.href = objectUrl
    link.download = filename
    document.body.appendChild(link)
    link.click()
    link.remove()
  } finally {
    URL.revokeObjectURL(objectUrl)
  }
}
