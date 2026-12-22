import { http } from '@/api/http'
import type { ApiBody } from '@/types/api'

export interface PageResult<T> {
  list: T[]
  total: number
  page: number
  pageSize: number
}

export interface UserItem {
  id: number
  username: string
  nickname: string
  mobile: string
  email: string
  deptId: number
  status: number
  isSuper: boolean
  roleIds: number[]
  roleNames: string[]
  createdAt: string
}

export interface UserSavePayload {
  username?: string
  password?: string
  nickname: string
  mobile: string
  email: string
  deptId: number
  status: number
  roleIds: number[]
}

export interface RoleItem {
  id: number
  roleName: string
  roleCode: string
  description: string
  status: number
  sort: number
  createdAt: string
}

export interface RoleSavePayload {
  roleName: string
  roleCode: string
  description: string
  status: number
  sort: number
}

export interface MenuAdminItem {
  id: number
  parentId: number
  name: string
  type: 1 | 2 | 3
  path: string
  routeName: string
  component: string
  permission: string
  icon: string
  sort: number
  visible: boolean
  status: number
  keepAlive: boolean
  external: boolean
  children?: MenuAdminItem[]
}

export interface MenuSavePayload {
  parentId: number
  menuName: string
  menuType: 1 | 2 | 3
  routeName: string
  routePath: string
  component: string
  permission: string
  icon: string
  sort: number
  visible: boolean
  status: number
  keepAlive: boolean
  external: boolean
}

export interface DeptItem {
  id: number
  parentId: number
  deptName: string
}

export async function fetchUsers(params: Record<string, unknown>) {
  const { data } = await http.get<ApiBody<PageResult<UserItem>>>('/users', { params })
  return data.data
}

export async function createUser(payload: UserSavePayload) {
  const { data } = await http.post<ApiBody<UserItem>>('/users', payload)
  return data.data
}

export async function updateUser(id: number, payload: UserSavePayload) {
  const { data } = await http.put<ApiBody<UserItem>>(`/users/${id}`, payload)
  return data.data
}

export async function deleteUser(id: number) {
  await http.delete(`/users/${id}`)
}

export async function updateUserStatus(id: number, status: number) {
  await http.put(`/users/${id}/status`, { status })
}

export async function fetchRoles(params: Record<string, unknown>) {
  const { data } = await http.get<ApiBody<PageResult<RoleItem>>>('/roles', { params })
  return data.data
}

export async function createRole(payload: RoleSavePayload) {
  const { data } = await http.post<ApiBody<RoleItem>>('/roles', payload)
  return data.data
}

export async function updateRole(id: number, payload: RoleSavePayload) {
  const { data } = await http.put<ApiBody<RoleItem>>(`/roles/${id}`, payload)
  return data.data
}

export async function deleteRole(id: number) {
  await http.delete(`/roles/${id}`)
}

export async function fetchRoleResources(id: number) {
  const { data } = await http.get<ApiBody<{ menuIds: number[] }>>(`/roles/${id}/resources`)
  return data.data.menuIds ?? []
}

export async function saveRoleResources(id: number, menuIds: number[]) {
  await http.put(`/roles/${id}/resources`, { menuIds })
}

export async function fetchMenuTree() {
  const { data } = await http.get<ApiBody<MenuAdminItem[]>>('/menus/all')
  return data.data ?? []
}

export async function createMenu(payload: MenuSavePayload) {
  const { data } = await http.post<ApiBody<MenuAdminItem>>('/menus', payload)
  return data.data
}

export async function updateMenu(id: number, payload: MenuSavePayload) {
  const { data } = await http.put<ApiBody<MenuAdminItem>>(`/menus/${id}`, payload)
  return data.data
}

export async function deleteMenu(id: number) {
  await http.delete(`/menus/${id}`)
}

export async function fetchDepartments() {
  const { data } = await http.get<ApiBody<DeptItem[]>>('/departments')
  return data.data ?? []
}
