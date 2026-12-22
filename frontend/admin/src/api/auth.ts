import { http } from '@/api/http'
import type { ApiBody, MenuItem, TokenPayload, UserProfile } from '@/types/api'

export interface CaptchaPayload {
  captchaId: string
  image: string
  enabled: boolean
}

export async function fetchCaptcha() {
  const { data } = await http.get<ApiBody<CaptchaPayload>>('/public/captcha')
  return data.data
}

export async function login(payload: {
  tenantCode?: string
  username: string
  password: string
  captchaId?: string
  captchaCode?: string
}) {
  const { data } = await http.post<ApiBody<TokenPayload>>('/auth/login', payload)
  return data.data
}

export async function logout() {
  await http.post('/auth/logout')
}

export async function fetchProfile() {
  const { data } = await http.get<ApiBody<UserProfile>>('/auth/me')
  return data.data
}

export async function updateProfile(payload: { nickname: string; avatar: string; mobile: string; email: string }) {
  const { data } = await http.put<ApiBody<UserProfile>>('/auth/profile', payload)
  return data.data
}

export async function changePassword(payload: { oldPassword: string; newPassword: string }) {
  await http.put('/auth/password', payload)
}

export async function fetchPermissions() {
  const { data } = await http.get<ApiBody<string[]>>('/auth/permissions')
  return data.data ?? []
}

export async function fetchMenus() {
  const { data } = await http.get<ApiBody<MenuItem[]>>('/menus')
  return data.data ?? []
}
