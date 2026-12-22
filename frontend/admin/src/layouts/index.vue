<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import * as ElementPlusIconsVue from '@element-plus/icons-vue'
import { fetchFileBlob } from '@/api/system'
import { useSiteStore } from '@/stores/site'
import { useThemeStore } from '@/stores/theme'
import { useUserStore } from '@/stores/user'
import type { MenuItem } from '@/types/api'

const route = useRoute()
const router = useRouter()
const userStore = useUserStore()
const themeStore = useThemeStore()
const siteStore = useSiteStore()
const avatarURL = ref('')

const activeMenu = computed(() => route.path)
const displayName = computed(() => userStore.profile?.nickname || userStore.profile?.username || '用户')
const avatarText = computed(() => displayName.value.slice(0, 1))
const pageTitle = computed(() => String(route.meta.title || siteStore.siteName))

async function refreshAvatar() {
  if (avatarURL.value) {
    URL.revokeObjectURL(avatarURL.value)
    avatarURL.value = ''
  }
  const avatar = userStore.profile?.avatar || ''
  const matched = avatar.match(/\/files\/(\d+)\/content/)
  if (!matched) {
    return
  }
  try {
    const blob = await fetchFileBlob(Number(matched[1]))
    avatarURL.value = URL.createObjectURL(blob)
  } catch {
    avatarURL.value = ''
  }
}

onMounted(() => {
  void refreshAvatar()
})

watch(
  () => userStore.profile?.avatar,
  () => {
    void refreshAvatar()
  },
)

function visibleMenus(items: MenuItem[] = []): MenuItem[] {
  return items.filter((item) => item.type !== 3)
}

function menuIcon(name?: string) {
  if (!name) {
    return ElementPlusIconsVue.Menu
  }
  return (ElementPlusIconsVue as Record<string, unknown>)[name] ?? ElementPlusIconsVue.Menu
}

async function onLogout() {
  await userStore.logout()
  await router.replace('/login')
}

function onUserCommand(command: string) {
  if (command === 'profile') {
    void router.push('/profile')
    return
  }
  if (command === 'logout') {
    void onLogout()
  }
}
</script>

<template>
  <el-container class="layout">
    <el-aside width="232px" class="aside">
      <div class="brand">
        <span class="brand-mark" aria-hidden="true">
          <svg viewBox="0 0 32 32" fill="none">
            <rect width="32" height="32" rx="10" fill="url(#layoutBrandGradient)" />
            <path d="M9 20.5 16 8.5l7 12H9Z" fill="#fff" fill-opacity="0.92" />
            <defs>
              <linearGradient id="layoutBrandGradient" x1="4" y1="2" x2="28" y2="30">
                <stop stop-color="#5b8cff" />
                <stop offset="1" stop-color="#7c6cff" />
              </linearGradient>
            </defs>
          </svg>
        </span>
        <span>{{ siteStore.siteName }}</span>
      </div>
      <el-menu
        :default-active="activeMenu"
        router
        background-color="transparent"
        text-color="#c5cede"
        active-text-color="#ffffff"
      >
        <el-menu-item index="/dashboard">
          <el-icon><component :is="menuIcon('Monitor')" /></el-icon>
          <span>工作台</span>
        </el-menu-item>
        <template v-for="item in visibleMenus(userStore.menus)" :key="item.id">
          <el-sub-menu v-if="item.type === 1" :index="item.path || String(item.id)">
            <template #title>
              <el-icon><component :is="menuIcon(item.icon)" /></el-icon>
              <span>{{ item.name }}</span>
            </template>
            <el-menu-item
              v-for="child in visibleMenus(item.children)"
              :key="child.id"
              :index="child.path"
            >
              <el-icon><component :is="menuIcon(child.icon)" /></el-icon>
              <span>{{ child.name }}</span>
            </el-menu-item>
          </el-sub-menu>
          <el-menu-item v-else :index="item.path">
            <el-icon><component :is="menuIcon(item.icon)" /></el-icon>
            <span>{{ item.name }}</span>
          </el-menu-item>
        </template>
      </el-menu>
    </el-aside>
    <el-container class="main-shell">
      <el-header class="header">
        <div class="header-title">
          <strong>{{ pageTitle }}</strong>
          <span>模块化单体管理平台</span>
        </div>
        <div class="header-right">
          <el-switch
            :model-value="themeStore.isDark"
            inline-prompt
            active-text="深"
            inactive-text="浅"
            @change="themeStore.toggle()"
          />
          <el-dropdown @command="onUserCommand">
            <span class="user-entry">
              <span class="avatar">
                <img v-if="avatarURL" :src="avatarURL" alt="" />
                <template v-else>{{ avatarText }}</template>
              </span>
              {{ displayName }}
            </span>
            <template #dropdown>
              <el-dropdown-menu>
                <el-dropdown-item command="profile">个人设置</el-dropdown-item>
                <el-dropdown-item command="logout" divided>退出</el-dropdown-item>
              </el-dropdown-menu>
            </template>
          </el-dropdown>
        </div>
      </el-header>
      <el-main class="main">
        <router-view />
      </el-main>
    </el-container>
  </el-container>
</template>

<style scoped>
.layout {
  min-height: 100vh;
  background:
    radial-gradient(900px 420px at 100% 0%, rgba(124, 108, 255, 0.08), transparent 55%),
    radial-gradient(700px 360px at 20% 100%, rgba(91, 140, 255, 0.08), transparent 50%),
    var(--app-bg);
  color: var(--app-text);
}

.aside {
  background:
    linear-gradient(180deg, rgba(91, 140, 255, 0.12), transparent 28%),
    var(--app-aside-bg);
  color: #fff;
  border-right: 1px solid rgba(255, 255, 255, 0.04);
}

.brand {
  height: 68px;
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 0 20px;
  font-weight: 700;
  letter-spacing: 0.02em;
}

.brand-mark,
.brand-mark svg {
  width: 32px;
  height: 32px;
  display: block;
}

.aside :deep(.el-menu) {
  border-right: 0;
  padding: 8px 0 16px;
}

.aside :deep(.el-menu-item),
.aside :deep(.el-sub-menu__title) {
  height: 44px;
  margin: 4px 12px;
  border-radius: 12px;
}

.aside :deep(.el-menu-item.is-active) {
  background: linear-gradient(90deg, #4f7dff, #6d6cff) !important;
}

.aside :deep(.el-sub-menu .el-menu-item) {
  min-width: auto;
}

.main-shell {
  min-width: 0;
}

.header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  height: 68px;
  background: var(--app-header-bg);
  border-bottom: 1px solid var(--app-border);
  backdrop-filter: blur(16px);
}

.header-title {
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.header-title strong {
  font-size: 16px;
}

.header-title span {
  color: var(--app-muted);
  font-size: 12px;
}

.header-right {
  display: flex;
  align-items: center;
  gap: 14px;
}

.user-entry {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  padding: 4px 10px 4px 4px;
  border: 1px solid var(--app-border);
  border-radius: 999px;
  background: var(--app-card-bg);
  cursor: pointer;
  color: var(--app-text);
}

.avatar {
  width: 28px;
  height: 28px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  overflow: hidden;
  border-radius: 50%;
  background: linear-gradient(135deg, #5b8cff, #7c6cff);
  color: #fff;
  font-size: 13px;
  font-weight: 700;
}

.avatar img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.main {
  padding: 20px 22px 28px;
}
</style>
