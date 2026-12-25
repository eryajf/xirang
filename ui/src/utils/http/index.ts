import axios, { AxiosRequestConfig, AxiosResponse, InternalAxiosRequestConfig } from 'axios'
import { useUserStore } from '@/store/modules/user'
import { BaseResponse } from '@/types'
import { HttpError, resolveErrorMessage, showError, showSuccess } from './error'

const REQUEST_TIMEOUT = 15000
const { VITE_API_URL } = import.meta.env

interface ExtendedAxiosRequestConfig extends AxiosRequestConfig {
  showErrorMessage?: boolean
  showSuccessMessage?: boolean
  skipAuthRefresh?: boolean
  _retried?: boolean
}

const axiosInstance = axios.create({
  timeout: REQUEST_TIMEOUT,
  baseURL: VITE_API_URL || '/',
  withCredentials: true
})

let refreshPromise: Promise<string> | null = null

function readCookie(name: string): string {
  const prefix = `${encodeURIComponent(name)}=`
  const cookie = document.cookie.split('; ').find((item) => item.startsWith(prefix))
  return cookie ? decodeURIComponent(cookie.slice(prefix.length)) : ''
}

function toHttpError(response?: AxiosResponse<BaseResponse>, fallback?: Error): HttpError {
  const status = response?.status || 0
  const key = response?.data?.error?.key
  const message = resolveErrorMessage(key, response?.data?.msg || fallback?.message || '请求失败')
  return new HttpError(message, status, {
    data: response?.data,
    url: response?.config.url,
    method: response?.config.method?.toUpperCase(),
    key
  })
}

axiosInstance.interceptors.request.use((config: InternalAxiosRequestConfig) => {
  const accessToken = useUserStore().accessToken
  if (accessToken) config.headers.set('Authorization', `Bearer ${accessToken}`)

  const method = config.method?.toUpperCase()
  if (method && !['GET', 'HEAD', 'OPTIONS'].includes(method)) {
    const csrfToken = readCookie('xirang_csrf')
    if (csrfToken) config.headers.set('X-CSRF-Token', csrfToken)
  }
  return config
})

async function refreshAccessToken(): Promise<string> {
  if (!refreshPromise) {
    refreshPromise = axiosInstance
      .post<BaseResponse<{ accessToken: string }>>('/api/v1/auth/refresh', undefined, {
        skipAuthRefresh: true
      } as ExtendedAxiosRequestConfig)
      .then((response) => {
        const accessToken = response.data.data.accessToken
        useUserStore().setToken(accessToken)
        useUserStore().setLoginStatus(true)
        return accessToken
      })
      .finally(() => {
        refreshPromise = null
      })
  }
  return refreshPromise
}

async function parseBlobErrorPayload(data: unknown): Promise<BaseResponse | undefined> {
  if (!(data instanceof Blob)) return undefined
  if (!data.type || data.type.includes('json') || data.type.includes('text')) {
    try {
      const text = await data.text()
      return JSON.parse(text) as BaseResponse
    } catch {
      return undefined
    }
  }
  return undefined
}

axiosInstance.interceptors.response.use(
  (response: AxiosResponse<BaseResponse>) => {
    if (response.config.responseType === 'blob' || response.data instanceof Blob) {
      return response
    }
    if (response.data.code < 200 || response.data.code >= 300) throw toHttpError(response)
    return response
  },
  async (error) => {
    const response = error.response as AxiosResponse<BaseResponse> | undefined
    if (response?.data instanceof Blob) {
      const parsed = await parseBlobErrorPayload(response.data)
      if (parsed) response.data = parsed
    }
    const config = error.config as ExtendedAxiosRequestConfig | undefined
    const key = response?.data?.error?.key
    const canRefresh =
      response?.status === 401 &&
      config &&
      !config.skipAuthRefresh &&
      !config._retried &&
      !config.url?.endsWith('/auth/login')

    if (canRefresh) {
      try {
        config._retried = true
        await refreshAccessToken()
        if (key === 'AUTHORIZATION_CHANGED') {
          // 权限版本变化时必须丢弃已注册的菜单和按钮。整页恢复会话可确保
          // `/me` 与 `/me/routes` 在任何当前页面状态下都重新加载。
          window.location.reload()
          return Promise.reject(toHttpError(response, error))
        }
        return axiosInstance.request(config)
      } catch {
        useUserStore().logOut()
      }
    }

    if (
      [
        'SESSION_REVOKED',
        'REFRESH_REUSED',
        'REFRESH_REUSE_DETECTED',
        'USER_DISABLED',
        'TOKEN_INVALID'
      ].includes(key || '')
    ) {
      useUserStore().logOut()
    }
    return Promise.reject(toHttpError(response, error))
  }
)

async function request<T = unknown>(config: ExtendedAxiosRequestConfig): Promise<T> {
  if (
    ['POST', 'PUT', 'PATCH'].includes(config.method?.toUpperCase() || '') &&
    config.params &&
    !config.data
  ) {
    config.data = config.params
    config.params = undefined
  }

  try {
    const response = await axiosInstance.request<BaseResponse<T>>(config)
    if (config.showSuccessMessage && response.data.msg) showSuccess(response.data.msg)
    return response.data.data
  } catch (error) {
    const httpError = error instanceof HttpError ? error : new HttpError('请求失败', 0)
    if (config.showErrorMessage !== false) showError(httpError)
    throw httpError
  }
}

const api = {
  get<T>(config: ExtendedAxiosRequestConfig) {
    return request<T>({ ...config, method: 'GET' })
  },
  post<T>(config: ExtendedAxiosRequestConfig) {
    return request<T>({ ...config, method: 'POST' })
  },
  put<T>(config: ExtendedAxiosRequestConfig) {
    return request<T>({ ...config, method: 'PUT' })
  },
  patch<T>(config: ExtendedAxiosRequestConfig) {
    return request<T>({ ...config, method: 'PATCH' })
  },
  del<T>(config: ExtendedAxiosRequestConfig) {
    return request<T>({ ...config, method: 'DELETE' })
  },
  request
}

export { axiosInstance, readCookie, refreshAccessToken }
export default api
