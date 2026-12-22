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
  leaderUserId?: number
  sort?: number
  status?: number
  children?: DeptItem[]
}

export interface DeptSavePayload {
  parentId: number
  deptName: string
  leaderUserId: number
  sort: number
  status: number
}

export interface ApiResourceItem {
  id: number
  apiName: string
  apiPath: string
  httpMethod: string
  permission: string
  status: number
  description: string
  createdAt: string
}

export interface ApiResourceSavePayload {
  apiName: string
  apiPath: string
  httpMethod: string
  permission: string
  status: number
  description: string
}

export interface OperationLogItem {
  id: number
  userId: number
  username: string
  module: string
  action: string
  method: string
  path: string
  requestSummary: string
  success: boolean
  durationMs: number
  ip: string
  createdAt: string
}

export interface LoginLogItem {
  id: number
  userId: number
  username: string
  success: boolean
  ip: string
  userAgent: string
  failReason: string
  createdAt: string
}

export interface DictTypeItem {
  id: number
  dictName: string
  dictType: string
  status: number
  remark: string
  createdAt: string
}

export interface DictTypeSavePayload {
  dictName: string
  dictType: string
  status: number
  remark: string
}

export interface DictDataItem {
  id: number
  dictType: string
  dictLabel: string
  dictValue: string
  sort: number
  status: number
  remark: string
}

export interface DictDataSavePayload {
  dictType: string
  dictLabel: string
  dictValue: string
  sort: number
  status: number
  remark: string
}

export interface DictOptionItem {
  label: string
  value: string
}

export interface ConfigItem {
  id: number
  configName: string
  configKey: string
  configValue: string
  remark: string
  createdAt: string
}

export interface ConfigSavePayload {
  configName: string
  configKey: string
  configValue: string
  remark: string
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

export async function fetchDepartmentTree() {
  const { data } = await http.get<ApiBody<DeptItem[]>>('/departments/tree')
  return data.data ?? []
}

export async function createDepartment(payload: DeptSavePayload) {
  const { data } = await http.post<ApiBody<DeptItem>>('/departments', payload)
  return data.data
}

export async function updateDepartment(id: number, payload: DeptSavePayload) {
  const { data } = await http.put<ApiBody<DeptItem>>(`/departments/${id}`, payload)
  return data.data
}

export async function deleteDepartment(id: number) {
  await http.delete(`/departments/${id}`)
}

export async function fetchRoleDataScope(id: number) {
  const { data } = await http.get<ApiBody<{ scopeType: string; deptIds: number[] }>>(`/roles/${id}/data-scope`)
  return data.data
}

export async function saveRoleDataScope(id: number, scopeType: string, deptIds: number[]) {
  await http.put(`/roles/${id}/data-scope`, { scopeType, deptIds })
}

export async function fetchRoleAPIs(id: number) {
  const { data } = await http.get<ApiBody<{ apiIds: number[] }>>(`/roles/${id}/apis`)
  return data.data.apiIds ?? []
}

export async function saveRoleAPIs(id: number, apiIds: number[]) {
  await http.put(`/roles/${id}/apis`, { apiIds })
}

export async function fetchApiResources(params: Record<string, unknown>) {
  const { data } = await http.get<ApiBody<PageResult<ApiResourceItem>>>('/api-resources', { params })
  return data.data
}

export async function createApiResource(payload: ApiResourceSavePayload) {
  const { data } = await http.post<ApiBody<ApiResourceItem>>('/api-resources', payload)
  return data.data
}

export async function updateApiResource(id: number, payload: ApiResourceSavePayload) {
  const { data } = await http.put<ApiBody<ApiResourceItem>>(`/api-resources/${id}`, payload)
  return data.data
}

export async function deleteApiResource(id: number) {
  await http.delete(`/api-resources/${id}`)
}

export async function fetchOperationLogs(params: Record<string, unknown>) {
  const { data } = await http.get<ApiBody<PageResult<OperationLogItem>>>('/operation-logs', { params })
  return data.data
}

export async function fetchLoginLogs(params: Record<string, unknown>) {
  const { data } = await http.get<ApiBody<PageResult<LoginLogItem>>>('/login-logs', { params })
  return data.data
}

export async function fetchDictTypes(params: Record<string, unknown>) {
  const { data } = await http.get<ApiBody<PageResult<DictTypeItem>>>('/dicts', { params })
  return data.data
}

export async function createDictType(payload: DictTypeSavePayload) {
  const { data } = await http.post<ApiBody<DictTypeItem>>('/dicts', payload)
  return data.data
}

export async function updateDictType(id: number, payload: DictTypeSavePayload) {
  const { data } = await http.put<ApiBody<DictTypeItem>>(`/dicts/${id}`, payload)
  return data.data
}

export async function deleteDictType(id: number) {
  await http.delete(`/dicts/${id}`)
}

export async function fetchDictData(typeId: number) {
  const { data } = await http.get<ApiBody<DictDataItem[]>>(`/dicts/${typeId}/data`)
  return data.data ?? []
}

export async function createDictData(payload: DictDataSavePayload) {
  const { data } = await http.post<ApiBody<DictDataItem>>('/dict-data', payload)
  return data.data
}

export async function updateDictData(id: number, payload: DictDataSavePayload) {
  const { data } = await http.put<ApiBody<DictDataItem>>(`/dict-data/${id}`, payload)
  return data.data
}

export async function deleteDictData(id: number) {
  await http.delete(`/dict-data/${id}`)
}

export async function fetchDictOptions(type: string) {
  const { data } = await http.get<ApiBody<DictOptionItem[]>>('/dict-options', { params: { type } })
  return data.data ?? []
}

export async function fetchConfigs(params: Record<string, unknown>) {
  const { data } = await http.get<ApiBody<PageResult<ConfigItem>>>('/configs', { params })
  return data.data
}

export async function createConfig(payload: ConfigSavePayload) {
  const { data } = await http.post<ApiBody<ConfigItem>>('/configs', payload)
  return data.data
}

export async function updateConfig(id: number, payload: ConfigSavePayload) {
  const { data } = await http.put<ApiBody<ConfigItem>>(`/configs/${id}`, payload)
  return data.data
}

export async function deleteConfig(id: number) {
  await http.delete(`/configs/${id}`)
}
