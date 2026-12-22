export interface ApiBody<T> {
  code: number
  message: string
  data: T
}

export interface TokenPayload {
  accessToken: string
  refreshToken: string
  expiresIn: number
}

export interface UserProfile {
  id: number
  tenantId: number
  username: string
  nickname: string
  avatar: string
  mobile: string
  email: string
  isSuper: boolean
}

export interface MenuItem {
  id: number
  name: string
  type: 1 | 2 | 3
  path: string
  routeName?: string
  component?: string
  permission?: string
  icon?: string
  visible?: boolean
  keepAlive?: boolean
  external?: boolean
  children?: MenuItem[]
}
