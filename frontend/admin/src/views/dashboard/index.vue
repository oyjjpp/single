<script setup lang="ts">
import { useUserStore } from '@/stores/user'

const userStore = useUserStore()
</script>

<template>
  <el-card>
    <h2>工作台</h2>
    <p>欢迎，{{ userStore.profile?.nickname || userStore.profile?.username }}。</p>
    <p>当前阶段已完成项目基础、登录认证和动态菜单骨架。用户、角色、菜单等管理页将在后续阶段补齐。</p>
    <el-button v-permission="'system:user:create'" type="primary">示例按钮权限</el-button>
  </el-card>
</template>
