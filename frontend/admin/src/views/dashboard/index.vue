<script setup lang="ts">
import { useUserStore } from '@/stores/user'

const userStore = useUserStore()
</script>

<template>
  <el-card>
    <h2>工作台</h2>
    <p>欢迎，{{ userStore.profile?.nickname || userStore.profile?.username }}。</p>
    <p>可从左侧进入系统管理，维护用户、角色和菜单。</p>
  </el-card>
</template>
