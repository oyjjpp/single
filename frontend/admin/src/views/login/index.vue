<script setup lang="ts">
import { reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { useUserStore } from '@/stores/user'
import { addMenuRoutes } from '@/router/dynamic'

const router = useRouter()
const route = useRoute()
const userStore = useUserStore()
const loading = ref(false)

const form = reactive({
  tenantCode: 'default',
  username: 'admin',
  password: 'Admin@123456',
})

async function onSubmit() {
  loading.value = true
  try {
    await userStore.login(form.username, form.password, form.tenantCode)
    addMenuRoutes(router, userStore.menus)
    const redirect = typeof route.query.redirect === 'string' ? route.query.redirect : '/dashboard'
    await router.replace(redirect)
  } catch {
    ElMessage.error('登录失败，请检查账号或密码')
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div class="login-page">
    <el-card class="login-card">
      <h1>管理后台登录</h1>
      <el-form label-position="top" @submit.prevent="onSubmit">
        <el-form-item label="租户编码">
          <el-input v-model="form.tenantCode" />
        </el-form-item>
        <el-form-item label="用户名">
          <el-input v-model="form.username" />
        </el-form-item>
        <el-form-item label="密码">
          <el-input v-model="form.password" type="password" show-password />
        </el-form-item>
        <el-button type="primary" native-type="submit" :loading="loading" style="width: 100%">
          登录
        </el-button>
      </el-form>
    </el-card>
  </div>
</template>

<style scoped>
.login-page {
  min-height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  background: linear-gradient(180deg, #eef2ff 0%, #f8fafc 100%);
}

.login-card {
  width: 380px;
}

h1 {
  margin: 0 0 20px;
  font-size: 22px;
}
</style>
