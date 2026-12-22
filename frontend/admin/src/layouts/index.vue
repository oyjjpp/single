<script setup lang="ts">
import { computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useThemeStore } from '@/stores/theme'
import { useUserStore } from '@/stores/user'
import type { MenuItem } from '@/types/api'

const route = useRoute()
const router = useRouter()
const userStore = useUserStore()
const themeStore = useThemeStore()

const activeMenu = computed(() => route.path)
const menuBackground = computed(() => (themeStore.isDark ? '#141414' : '#111827'))
const menuText = computed(() => (themeStore.isDark ? '#cfd3dc' : '#d1d5db'))

function visibleMenus(items: MenuItem[] = []): MenuItem[] {
  return items.filter((item) => item.type !== 3)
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
    <el-aside width="220px" class="aside">
      <div class="brand">管理后台</div>
      <el-menu
        :default-active="activeMenu"
        router
        :background-color="menuBackground"
        :text-color="menuText"
        active-text-color="#ffffff"
      >
        <el-menu-item index="/dashboard">工作台</el-menu-item>
        <template v-for="item in visibleMenus(userStore.menus)" :key="item.id">
          <el-sub-menu v-if="item.type === 1" :index="item.path || String(item.id)">
            <template #title>{{ item.name }}</template>
            <el-menu-item
              v-for="child in visibleMenus(item.children)"
              :key="child.id"
              :index="child.path"
            >
              {{ child.name }}
            </el-menu-item>
          </el-sub-menu>
          <el-menu-item v-else :index="item.path">{{ item.name }}</el-menu-item>
        </template>
      </el-menu>
    </el-aside>
    <el-container>
      <el-header class="header">
        <div>{{ route.meta.title || '管理后台' }}</div>
        <div class="header-right">
          <el-switch
            :model-value="themeStore.isDark"
            inline-prompt
            active-text="深"
            inactive-text="浅"
            @change="themeStore.toggle()"
          />
          <el-dropdown @command="onUserCommand">
            <span class="user-entry">{{ userStore.profile?.nickname || userStore.profile?.username }}</span>
            <template #dropdown>
              <el-dropdown-menu>
                <el-dropdown-item command="profile">个人设置</el-dropdown-item>
                <el-dropdown-item command="logout" divided>退出</el-dropdown-item>
              </el-dropdown-menu>
            </template>
          </el-dropdown>
        </div>
      </el-header>
      <el-main>
        <router-view />
      </el-main>
    </el-container>
  </el-container>
</template>

<style scoped>
.layout {
  min-height: 100vh;
  background: var(--app-bg);
  color: var(--app-text);
}

.aside {
  background: var(--app-aside-bg);
  color: #fff;
}

.brand {
  height: 60px;
  display: flex;
  align-items: center;
  padding: 0 20px;
  font-weight: 700;
}

.header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  background: var(--app-header-bg);
  border-bottom: 1px solid var(--app-border);
}

.header-right {
  display: flex;
  align-items: center;
  gap: 12px;
}

.user-entry {
  cursor: pointer;
  color: var(--app-text);
}
</style>
