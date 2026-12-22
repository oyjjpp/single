import { defineStore } from 'pinia'
import { ref } from 'vue'
import { fetchPublicSiteConfig, fetchSiteConfig } from '@/api/system'

const STORAGE_KEY = 'admin_site_name'

export const useSiteStore = defineStore('site', () => {
  const siteName = ref(localStorage.getItem(STORAGE_KEY) || '管理后台')

  function apply(name: string) {
    siteName.value = name || '管理后台'
    localStorage.setItem(STORAGE_KEY, siteName.value)
    document.title = siteName.value
  }

  async function loadPublic(tenantCode = 'default') {
    try {
      const result = await fetchPublicSiteConfig(tenantCode)
      apply(result.siteName)
    } catch {
      apply(siteName.value)
    }
  }

  async function loadAuthed() {
    const result = await fetchSiteConfig()
    apply(result.siteName)
  }

  apply(siteName.value)
  return { siteName, loadPublic, loadAuthed }
})
