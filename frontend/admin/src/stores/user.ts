import { defineStore } from 'pinia'
import { computed, ref } from 'vue'
import { fetchMenus, fetchPermissions, fetchProfile, login as loginApi, logout as logoutApi } from '@/api/auth'
import { useSiteStore } from '@/stores/site'
import { clearTokens, getAccessToken, setTokens } from '@/api/http'
import type { MenuItem, UserProfile } from '@/types/api'

export const useUserStore = defineStore('user', () => {
  const profile = ref<UserProfile | null>(null)
  const permissions = ref<string[]>([])
  const menus = ref<MenuItem[]>([])
  const routesReady = ref(false)

  const isLoggedIn = computed(() => Boolean(getAccessToken()))

  function hasPermission(code: string | string[], mode: 'any' | 'all' = 'any') {
    if (profile.value?.isSuper) {
      return true
    }
    const codes = Array.isArray(code) ? code : [code]
    if (mode === 'all') {
      return codes.every((item) => permissions.value.includes(item))
    }
    return codes.some((item) => permissions.value.includes(item))
  }

  async function login(
    username: string,
    password: string,
    tenantCode = 'default',
    captchaId = '',
    captchaCode = '',
  ) {
    const tokens = await loginApi({ username, password, tenantCode, captchaId, captchaCode })
    setTokens(tokens.accessToken, tokens.refreshToken)
    await bootstrap()
  }

  async function bootstrap() {
    profile.value = await fetchProfile()
    permissions.value = await fetchPermissions()
    menus.value = await fetchMenus()
    await useSiteStore().loadAuthed()
    routesReady.value = true
  }

  async function logout() {
    try {
      if (getAccessToken()) {
        await logoutApi()
      }
    } finally {
      reset()
    }
  }

  function reset() {
    profile.value = null
    permissions.value = []
    menus.value = []
    routesReady.value = false
    clearTokens()
  }

  return {
    profile,
    permissions,
    menus,
    routesReady,
    isLoggedIn,
    hasPermission,
    login,
    bootstrap,
    logout,
    reset,
  }
})
