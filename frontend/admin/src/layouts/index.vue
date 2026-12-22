<script setup lang="ts">
import { computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useUserStore } from '@/stores/user'
import type { MenuItem } from '@/types/api'

const route = useRoute()
const router = useRouter()
const userStore = useUserStore()

const activeMenu = computed(() => route.path)

function visibleMenus(items: MenuItem[] = []): MenuItem[] {
  return items.filter((item) => item.type !== 3)
}

async function onLogout() {
  await userStore.logout()
  await router.replace('/login')
}
</script>

<template>
  <el-container class="layout">
    <el-aside width="220px" class="aside">
      <div class="brand">管理后台</div>
      <el-menu :default-active="activeMenu" router background-color="#111827" text-color="#d1d5db" active-text-color="#ffffff">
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
          <span>{{ userStore.profile?.nickname || userStore.profile?.username }}</span>
          <el-button text @click="onLogout">退出</el-button>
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
}

.aside {
  background: #111827;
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
  background: #fff;
  border-bottom: 1px solid #e5e7eb;
}

.header-right {
  display: flex;
  align-items: center;
  gap: 8px;
}
</style>
