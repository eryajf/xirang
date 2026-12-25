/**
 * HTTP 错误处理模块
 *
 * 提供统一的 HTTP 请求错误处理机制
 *
 * ## 主要功能
 *
 * - 自定义 HttpError 错误类，封装错误信息、状态码、时间戳等
 * - 错误拦截和转换，将 Axios 错误转换为标准的 HttpError
 * - 错误消息国际化处理，根据状态码返回对应的多语言错误提示
 * - 错误日志记录，便于问题追踪和调试
 * - 错误和成功消息的统一展示
 * - 类型守卫函数，用于判断错误类型
 *
 * ## 使用场景
 *
 * - HTTP 请求拦截器中统一处理错误
 * - 业务代码中捕获和处理特定错误
 * - 错误日志收集和上报
 *
 * @module utils/http/error
 * @author Art Design Pro Team
 */
import { AxiosError } from 'axios'
import { ApiStatus } from './status'
import i18n, { $t } from '@/locales'

const API_ERROR_MESSAGES: Record<string, { zh: string; en: string }> = {
  UNAUTHENTICATED: {
    zh: '登录状态已失效，请重新登录',
    en: 'Session expired, please sign in again'
  },
  AUTHORIZATION_CHANGED: {
    zh: '权限已变更，正在重新加载会话',
    en: 'Permissions changed, reloading session'
  },
  INVALID_CREDENTIALS: { zh: '用户名或密码错误', en: 'Invalid username or password' },
  USER_DISABLED: { zh: '该账号已被停用，请联系管理员', en: 'Account is disabled' },
  LOGIN_RATE_LIMITED: {
    zh: '登录尝试过于频繁，请稍后再试',
    en: 'Too many login attempts, please try again later'
  },
  RATE_LIMITED: { zh: '请求过于频繁，请稍后再试', en: 'Too many requests, please try again later' },
  REFRESH_REUSED: {
    zh: '登录会话存在异常，请重新登录',
    en: 'Session anomaly detected, please sign in again'
  },
  CSRF_INVALID: {
    zh: '安全校验失败，请刷新页面后重试',
    en: 'Security check failed, please refresh and retry'
  },
  ORIGIN_NOT_ALLOWED: { zh: '请求来源不被允许', en: 'Request origin is not allowed' },
  FORBIDDEN: { zh: '当前账号无权执行此操作', en: 'Permission denied' },
  SUPER_ADMIN_REQUIRED: { zh: '仅超级管理员可执行此操作', en: 'Super administrator required' },
  SUPER_ROLE_FORBIDDEN: {
    zh: '仅超级管理员可变更超级管理员角色',
    en: 'Only a super administrator can change the super admin role'
  },
  SUPER_USER_FORBIDDEN: {
    zh: '仅超级管理员可修改超级管理员账号',
    en: 'Only a super administrator can modify a super admin account'
  },
  ROLE_ASSIGNMENT_FORBIDDEN: { zh: '无权分配用户角色', en: 'Role assignment permission required' },
  ROLE_ASSIGNMENT_ESCALATION: {
    zh: '不能分配超出自身权限范围的角色',
    en: 'Cannot assign a role broader than your own permissions'
  },
  ROLE_SCOPE_ESCALATION: {
    zh: '不能设置超出自身范围的数据权限',
    en: 'Cannot assign a data scope broader than your own'
  },
  DATA_SCOPE_FORBIDDEN: {
    zh: '目标数据超出当前账号的数据权限范围',
    en: 'Target resource is outside your data scope'
  },
  LAST_SUPER_ADMIN_REQUIRED: {
    zh: '系统至少需要保留一位启用的超级管理员',
    en: 'At least one enabled super administrator must remain'
  },
  SELF_DELETE: { zh: '不能删除当前登录账号', en: 'Cannot delete the currently signed-in user' },
  SYSTEM_ROLE: {
    zh: '系统内置角色不可修改或删除',
    en: 'System role cannot be modified or deleted'
  },
  ROLE_IN_USE: {
    zh: '该角色已分配给用户，请先解除关联',
    en: 'Role is currently assigned to users'
  },
  REGISTRATION_DISABLED: { zh: '系统当前未开放注册', en: 'Registration is disabled' },
  REGISTRATION_ROLE: {
    zh: '请先调整或关闭开放注册后再操作此角色',
    en: 'Update or disable registration before modifying this role'
  },
  USERNAME_EXISTS: { zh: '用户名已存在', en: 'Username already exists' },
  INVALID_USERNAME: { zh: '用户名长度需为 3–64 个字符', en: 'Username must be 3 to 64 characters' },
  INVALID_PASSWORD: {
    zh: '密码不正确或长度不符合 12–128 位要求',
    en: 'Password is incorrect or must be 12 to 128 characters'
  },
  INVALID_DISPLAY_NAME: {
    zh: '姓名不能为空且不能超过 64 个字符',
    en: 'Display name is required (max 64 characters)'
  },
  INVALID_STATUS: { zh: '状态值无效', en: 'Invalid status' },
  INVALID_DATA_SCOPE: { zh: '数据范围值无效', en: 'Invalid data scope' },
  INVALID_PARENT: {
    zh: '上级节点无效或存在循环引用',
    en: 'Invalid parent or hierarchy cycle detected'
  },
  DEPARTMENT_HAS_CHILDREN: {
    zh: '请先移动或删除子部门',
    en: 'Move or delete child departments first'
  },
  DEPARTMENT_IN_USE: { zh: '部门下仍存在用户，无法删除', en: 'Department still contains users' },
  MENU_HAS_CHILDREN: { zh: '请先删除子菜单', en: 'Delete child menus first' },
  MENU_IS_HOME: {
    zh: '该菜单为当前默认首页，请先更换默认首页后再删除',
    en: 'Change default home page before deleting this menu'
  },
  MENU_TYPE_IMMUTABLE: { zh: '菜单类型创建后不可更改', en: 'Menu type cannot be changed' },
  INVALID_BUTTON_PARENT_PERMISSION: {
    zh: '勾选按钮权限前需先勾选其所属页面',
    en: 'Button permission requires its parent page permission'
  },
  INVALID_MENU_PERMISSION_TYPE: {
    zh: '菜单权限参数不能包含按钮节点',
    en: 'Menu permissions cannot include button nodes'
  },
  PERMISSION_VERSION_CONFLICT: {
    zh: '权限已被他人修改，请重新加载后再保存',
    en: 'Permissions changed concurrently, please reload and retry'
  },
  VERSION_CONFLICT: {
    zh: '配置已被他人修改，请刷新后再保存',
    en: 'Settings changed concurrently, please reload and retry'
  },
  SNAPSHOT_CHANGED: {
    zh: '运行时接口快照已变化，请重新预览同步',
    en: 'Runtime API snapshot changed, please preview again'
  },
  IMMUTABLE_ACCESS: {
    zh: '仅权限控制类接口支持修改生命周期',
    en: 'Only permissioned APIs support lifecycle updates'
  },
  DICTIONARY_TYPE_IN_USE: {
    zh: '请先删除该字典下的所有字典项',
    en: 'Delete dictionary items first'
  },
  PURGE_CONFIRMATION_REQUIRED: { zh: '缺少日志清理确认参数', en: 'Purge confirmation is required' },
  INVALID_FILE: { zh: '文件格式或大小不符合要求', en: 'Invalid file format or size' },
  FILE_NOT_FOUND: { zh: '文件不存在或已被移除', en: 'Stored file was not found' },
  CONFLICT: { zh: '数据已存在或发生唯一性冲突', en: 'Resource conflict or duplicate value' },
  NOT_FOUND: { zh: '目标资源不存在', en: 'Resource not found' },
  INVALID_ARGUMENT: { zh: '请求参数格式有误，请检查后重试', en: 'Invalid request parameters' }
}

export function resolveErrorMessage(key?: string, fallback?: string): string {
  if (key && API_ERROR_MESSAGES[key]) {
    const locale = String((i18n.global.locale as { value?: string })?.value || 'zh')
    return locale.startsWith('en') ? API_ERROR_MESSAGES[key].en : API_ERROR_MESSAGES[key].zh
  }
  return fallback || $t('httpMsg.requestFailed')
}

// 错误响应接口
export interface ErrorResponse {
  /** 错误状态码 */
  code: number
  /** 错误消息 */
  msg: string
  /** 错误附加数据 */
  data?: unknown
  error?: {
    key: string
    details?: unknown
  }
}

// 错误日志数据接口
export interface ErrorLogData {
  /** 错误状态码 */
  code: number
  /** 错误消息 */
  message: string
  /** 错误附加数据 */
  data?: unknown
  /** 错误发生时间戳 */
  timestamp: string
  /** 请求 URL */
  url?: string
  /** 请求方法 */
  method?: string
  /** 错误堆栈信息 */
  stack?: string
}

// 自定义 HttpError 类
export class HttpError extends Error {
  public readonly code: number
  public readonly data?: unknown
  public readonly timestamp: string
  public readonly url?: string
  public readonly method?: string
  public readonly key?: string

  constructor(
    message: string,
    code: number,
    options?: {
      data?: unknown
      url?: string
      method?: string
      key?: string
    }
  ) {
    super(message)
    this.name = 'HttpError'
    this.code = code
    this.data = options?.data
    this.timestamp = new Date().toISOString()
    this.url = options?.url
    this.method = options?.method
    this.key = options?.key
  }

  public toLogData(): ErrorLogData {
    return {
      code: this.code,
      message: this.message,
      data: this.data,
      timestamp: this.timestamp,
      url: this.url,
      method: this.method,
      stack: this.stack
    }
  }
}

/**
 * 获取错误消息
 * @param status 错误状态码
 * @returns 错误消息
 */
const getErrorMessage = (status: number): string => {
  const errorMap: Record<number, string> = {
    [ApiStatus.unauthorized]: 'httpMsg.unauthorized',
    [ApiStatus.forbidden]: 'httpMsg.forbidden',
    [ApiStatus.notFound]: 'httpMsg.notFound',
    [ApiStatus.methodNotAllowed]: 'httpMsg.methodNotAllowed',
    [ApiStatus.requestTimeout]: 'httpMsg.requestTimeout',
    [ApiStatus.internalServerError]: 'httpMsg.internalServerError',
    [ApiStatus.badGateway]: 'httpMsg.badGateway',
    [ApiStatus.serviceUnavailable]: 'httpMsg.serviceUnavailable',
    [ApiStatus.gatewayTimeout]: 'httpMsg.gatewayTimeout'
  }

  return $t(errorMap[status] || 'httpMsg.internalServerError')
}

/**
 * 处理错误
 * @param error 错误对象
 * @returns 错误对象
 */
export function handleError(error: AxiosError<ErrorResponse>): never {
  // 处理取消的请求
  if (error.code === 'ERR_CANCELED') {
    console.warn('Request cancelled:', error.message)
    throw new HttpError($t('httpMsg.requestCancelled'), ApiStatus.error)
  }

  const statusCode = error.response?.status
  const errorMessage = error.response?.data?.msg || error.message
  const requestConfig = error.config

  // 处理网络错误
  if (!error.response) {
    throw new HttpError($t('httpMsg.networkError'), ApiStatus.error, {
      url: requestConfig?.url,
      method: requestConfig?.method?.toUpperCase()
    })
  }

  // 处理 HTTP 状态码错误
  const message = statusCode
    ? getErrorMessage(statusCode)
    : errorMessage || $t('httpMsg.requestFailed')
  throw new HttpError(message, statusCode || ApiStatus.error, {
    data: error.response.data,
    url: requestConfig?.url,
    method: requestConfig?.method?.toUpperCase(),
    key: error.response.data?.error?.key
  })
}

/**
 * 显示错误消息
 * @param error 错误对象
 * @param showMessage 是否显示错误消息
 */
export function showError(error: HttpError, showMessage: boolean = true): void {
  if (showMessage) {
    ElMessage.error(error.message)
  }
  // 记录错误日志
  console.error('[HTTP Error]', error.toLogData())
}

/**
 * 显示成功消息
 * @param message 成功消息
 * @param showMessage 是否显示消息
 */
export function showSuccess(message: string, showMessage: boolean = true): void {
  if (showMessage) {
    ElMessage.success(message)
  }
}

/**
 * 判断是否为 HttpError 类型
 * @param error 错误对象
 * @returns 是否为 HttpError 类型
 */
export const isHttpError = (error: unknown): error is HttpError => {
  return error instanceof HttpError
}
