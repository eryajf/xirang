import request from '@/utils/http'
import type { AppRouteRecord } from '@/types/router'

export interface LoginParams {
  username: string
  password: string
}

export interface LoginResponse {
  accessToken: string
  expiresIn: number
  user?: Api.Auth.UserInfo
}

export function fetchLogin(data: LoginParams) {
  return request.post<LoginResponse>({ url: '/api/v1/auth/login', data, skipAuthRefresh: true })
}

export function fetchRefresh() {
  return request.post<{ accessToken: string; expiresIn: number }>({
    url: '/api/v1/auth/refresh',
    skipAuthRefresh: true,
    showErrorMessage: false
  })
}

export function fetchLogout() {
  return request.post<void>({ url: '/api/v1/auth/logout', showErrorMessage: false })
}

export function fetchLogoutAll() {
  return request.post<void>({ url: '/api/v1/auth/logout-all' })
}

export function fetchRegister(data: LoginParams) {
  return request.post<void>({ url: '/api/v1/auth/register', data, skipAuthRefresh: true })
}

export interface ActiveSessionItem {
  id: string
  ipAddress: string
  userAgent: string
  createdAt: string
  expiresAt: string
  isCurrent: boolean
}

export interface UpdateProfileParams {
  displayName: string
  email?: string
  phone?: string
  avatar?: string
}

export function fetchGetUserInfo() {
  return request.get<Api.Auth.UserInfo>({ url: '/api/v1/auth/me' })
}

export function fetchUpdateProfile(data: UpdateProfileParams) {
  return request.put<Api.Auth.UserInfo>({ url: '/api/v1/auth/me', data })
}

export function fetchGetUserRoutes() {
  return request.get<AppRouteRecord[]>({ url: '/api/v1/auth/me/routes' })
}

export function fetchChangePassword(data: { currentPassword: string; newPassword: string }) {
  return request.put<void>({ url: '/api/v1/auth/me/password', data })
}

export function fetchActiveSessions() {
  return request.get<ActiveSessionItem[]>({ url: '/api/v1/auth/sessions' })
}

export function fetchRevokeSession(id: string) {
  return request.del<{ id: string }>({ url: `/api/v1/auth/sessions/${encodeURIComponent(id)}` })
}
