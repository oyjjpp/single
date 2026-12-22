<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { changePassword, updateProfile } from '@/api/auth'
import { useThemeStore } from '@/stores/theme'
import { useUserStore } from '@/stores/user'

const userStore = useUserStore()
const themeStore = useThemeStore()
const savingProfile = ref(false)
const savingPassword = ref(false)

const profileForm = reactive({
  username: '',
  nickname: '',
  mobile: '',
  email: '',
  avatar: '',
})

const passwordForm = reactive({
  oldPassword: '',
  newPassword: '',
  confirmPassword: '',
})

function fillProfile() {
  profileForm.username = userStore.profile?.username ?? ''
  profileForm.nickname = userStore.profile?.nickname ?? ''
  profileForm.mobile = userStore.profile?.mobile ?? ''
  profileForm.email = userStore.profile?.email ?? ''
  profileForm.avatar = userStore.profile?.avatar ?? ''
}

async function submitProfile() {
  savingProfile.value = true
  try {
    userStore.profile = await updateProfile({
      nickname: profileForm.nickname,
      avatar: profileForm.avatar,
      mobile: profileForm.mobile,
      email: profileForm.email,
    })
    fillProfile()
    ElMessage.success('资料已保存')
  } finally {
    savingProfile.value = false
  }
}

async function submitPassword() {
  if (passwordForm.newPassword !== passwordForm.confirmPassword) {
    ElMessage.error('两次输入的新密码不一致')
    return
  }
  savingPassword.value = true
  try {
    await changePassword({
      oldPassword: passwordForm.oldPassword,
      newPassword: passwordForm.newPassword,
    })
    passwordForm.oldPassword = ''
    passwordForm.newPassword = ''
    passwordForm.confirmPassword = ''
    ElMessage.success('密码已更新')
  } finally {
    savingPassword.value = false
  }
}

function onThemeChange(mode: string | number | boolean | undefined) {
  if (mode === 'light' || mode === 'dark') {
    themeStore.setMode(mode)
  }
}

onMounted(fillProfile)
</script>

<template>
  <div class="profile-page">
    <el-card>
      <template #header>基本资料</template>
      <el-form label-width="88px" style="max-width: 520px">
        <el-form-item label="用户名">
          <el-input v-model="profileForm.username" disabled />
        </el-form-item>
        <el-form-item label="昵称">
          <el-input v-model="profileForm.nickname" />
        </el-form-item>
        <el-form-item label="手机号">
          <el-input v-model="profileForm.mobile" />
        </el-form-item>
        <el-form-item label="邮箱">
          <el-input v-model="profileForm.email" />
        </el-form-item>
        <el-form-item label="头像地址">
          <el-input v-model="profileForm.avatar" placeholder="可选，填写图片 URL" />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" :loading="savingProfile" @click="submitProfile">保存资料</el-button>
        </el-form-item>
      </el-form>
    </el-card>

    <el-card>
      <template #header>修改密码</template>
      <el-form label-width="88px" style="max-width: 520px">
        <el-form-item label="原密码">
          <el-input v-model="passwordForm.oldPassword" type="password" show-password />
        </el-form-item>
        <el-form-item label="新密码">
          <el-input v-model="passwordForm.newPassword" type="password" show-password />
        </el-form-item>
        <el-form-item label="确认密码">
          <el-input v-model="passwordForm.confirmPassword" type="password" show-password />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" :loading="savingPassword" @click="submitPassword">更新密码</el-button>
        </el-form-item>
      </el-form>
    </el-card>

    <el-card>
      <template #header>页面主题</template>
      <el-radio-group :model-value="themeStore.mode" @change="onThemeChange">
        <el-radio-button value="light">浅色模式</el-radio-button>
        <el-radio-button value="dark">深色模式</el-radio-button>
      </el-radio-group>
    </el-card>
  </div>
</template>

<style scoped>
.profile-page {
  display: grid;
  gap: 16px;
}
</style>
