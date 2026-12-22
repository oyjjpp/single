import { http } from '@/api/http'
import type { ApiBody, MenuItem, TokenPayload, UserProfile } from '@/types/api'

export async function login(payload: { tenantCode?: string; username: string; password: string }) {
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

export async function fetchPermissions() {
  const { data } = await http.get<ApiBody<string[]>>('/auth/permissions')
  return data.data ?? []
}

export async function fetchMenus() {
  const { data } = await http.get<ApiBody<MenuItem[]>>('/menus')
  return data.data ?? []
}
