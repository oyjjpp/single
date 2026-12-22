import axios, { type AxiosError, type InternalAxiosRequestConfig } from 'axios'
import { ElMessage } from 'element-plus'
import type { ApiBody, TokenPayload } from '@/types/api'

const ACCESS_TOKEN_KEY = 'admin_access_token'
const REFRESH_TOKEN_KEY = 'admin_refresh_token'

type RetryConfig = InternalAxiosRequestConfig & { _retry?: boolean }

export function getAccessToken() {
  return localStorage.getItem(ACCESS_TOKEN_KEY) ?? ''
}

export function getRefreshToken() {
  return localStorage.getItem(REFRESH_TOKEN_KEY) ?? ''
}

export function setTokens(accessToken: string, refreshToken: string) {
  localStorage.setItem(ACCESS_TOKEN_KEY, accessToken)
  localStorage.setItem(REFRESH_TOKEN_KEY, refreshToken)
}

export function clearTokens() {
  localStorage.removeItem(ACCESS_TOKEN_KEY)
  localStorage.removeItem(REFRESH_TOKEN_KEY)
}

export const http = axios.create({
  baseURL: '/api/v1/admin',
  timeout: 15000,
})

const refreshClient = axios.create({
  baseURL: '/api/v1/admin',
  timeout: 15000,
})

let refreshing: Promise<string> | null = null

function isAuthEndpoint(url?: string) {
  if (!url) {
    return false
  }
  return url.includes('/auth/login') || url.includes('/auth/refresh')
}

function redirectToLogin() {
  clearTokens()
  if (window.location.pathname !== '/login') {
    window.location.href = '/login'
  }
}

async function refreshAccessToken() {
  const refreshToken = getRefreshToken()
  if (!refreshToken) {
    throw new Error('missing refresh token')
  }
  const { data } = await refreshClient.post<ApiBody<TokenPayload>>('/auth/refresh', { refreshToken })
  if (!data || data.code !== 0 || !data.data?.accessToken || !data.data.refreshToken) {
    throw new Error(data?.message || 'refresh failed')
  }
  setTokens(data.data.accessToken, data.data.refreshToken)
  return data.data.accessToken
}

http.interceptors.request.use((config) => {
  const token = getAccessToken()
  if (token && !config.url?.includes('/public/')) {
    config.headers.Authorization = `Bearer ${token}`
  }
  return config
})

http.interceptors.response.use(
  (response) => {
    if (response.config.responseType === 'blob') {
      return response
    }
    const body = response.data as ApiBody<unknown>
    if (body && typeof body.code === 'number' && body.code !== 0) {
      ElMessage.error(body.message || '请求失败')
      return Promise.reject(body)
    }
    return response
  },
  async (error: AxiosError<ApiBody<unknown>>) => {
    const status = error.response?.status
    const message = error.response?.data?.message || error.message || '网络错误'
    const original = error.config as RetryConfig | undefined

    if (status === 401 && original && !original._retry && !isAuthEndpoint(original.url) && getRefreshToken()) {
      original._retry = true
      try {
        if (!refreshing) {
          refreshing = refreshAccessToken().finally(() => {
            refreshing = null
          })
        }
        const accessToken = await refreshing
        original.headers.Authorization = `Bearer ${accessToken}`
        return http(original)
      } catch {
        redirectToLogin()
        return Promise.reject(error)
      }
    }

    if (status === 401) {
      redirectToLogin()
    } else {
      ElMessage.error(message)
    }
    return Promise.reject(error)
  },
)
