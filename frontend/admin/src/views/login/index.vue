<script setup lang="ts">
import { onMounted, reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { Lock, OfficeBuilding, User } from '@element-plus/icons-vue'
import { fetchCaptcha } from '@/api/auth'
import { useSiteStore } from '@/stores/site'
import { useThemeStore } from '@/stores/theme'
import { useUserStore } from '@/stores/user'
import { addMenuRoutes } from '@/router/dynamic'

const router = useRouter()
const route = useRoute()
const userStore = useUserStore()
const themeStore = useThemeStore()
const siteStore = useSiteStore()
const loading = ref(false)
const captchaEnabled = ref(false)
const captchaImage = ref('')

const form = reactive({
  tenantCode: 'default',
  username: 'admin',
  password: 'Admin@123456',
  captchaId: '',
  captchaCode: '',
})

const highlights = [
  {
    title: '权限闭环',
    desc: '菜单、接口与数据范围统一管控',
    tone: 'blue',
  },
  {
    title: '审计留痕',
    desc: '登录与操作日志可追溯',
    tone: 'green',
  },
  {
    title: '模块清晰',
    desc: '系统能力与业务模块分层',
    tone: 'sand',
  },
]

async function loadCaptcha() {
  try {
    const result = await fetchCaptcha()
    captchaEnabled.value = Boolean(result?.enabled)
    captchaImage.value = result?.image || ''
    form.captchaId = result?.captchaId || ''
    form.captchaCode = ''
  } catch {
    captchaEnabled.value = false
  }
}

async function onSubmit() {
  loading.value = true
  try {
    await userStore.login(form.username, form.password, form.tenantCode, form.captchaId, form.captchaCode)
    addMenuRoutes(router, userStore.menus)
    const redirect = typeof route.query.redirect === 'string' ? route.query.redirect : '/dashboard'
    await router.replace(redirect)
  } catch {
    ElMessage.error('登录失败，请检查账号、密码或验证码')
    if (captchaEnabled.value) {
      await loadCaptcha()
    }
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  void siteStore.loadPublic(form.tenantCode)
  void loadCaptcha()
})

watch(
  () => form.tenantCode,
  (value) => {
    void siteStore.loadPublic(value)
  },
)
</script>

<template>
  <div class="login-page">
    <div class="login-bg" aria-hidden="true">
      <span class="blob blob-a" />
      <span class="blob blob-b" />
      <span class="blob blob-c" />
      <span class="grid" />
    </div>

    <header class="login-header">
      <div class="brand">
        <span class="brand-mark" aria-hidden="true">
          <svg viewBox="0 0 32 32" fill="none">
            <rect width="32" height="32" rx="10" fill="url(#brandGradient)" />
            <path d="M9 20.5 16 8.5l7 12H9Z" fill="#fff" fill-opacity="0.92" />
            <defs>
              <linearGradient id="brandGradient" x1="4" y1="2" x2="28" y2="30">
                <stop stop-color="#5b8cff" />
                <stop offset="1" stop-color="#7c6cff" />
              </linearGradient>
            </defs>
          </svg>
        </span>
        <span>{{ siteStore.siteName }}</span>
      </div>
      <el-switch
        :model-value="themeStore.isDark"
        inline-prompt
        active-text="深"
        inactive-text="浅"
        @change="themeStore.toggle()"
      />
    </header>

    <main class="login-main">
      <section class="intro">
        <p class="eyebrow">模块化单体管理平台</p>
        <h1>欢迎使用 <em>{{ siteStore.siteName }}</em></h1>
        <p class="lead">
          面向内部运营与系统管理场景，提供登录鉴权、权限管控、审计留痕和可扩展的业务模块入口。
        </p>
        <div class="highlights">
          <article v-for="item in highlights" :key="item.title" class="highlight" :class="item.tone">
            <span class="highlight-bar" />
            <h2>{{ item.title }}</h2>
            <p>{{ item.desc }}</p>
          </article>
        </div>
      </section>

      <section class="panel">
        <div class="panel-head">
          <h2>欢迎登录</h2>
          <p>请输入租户与管理员账号</p>
        </div>
        <el-form class="login-form" label-position="top" @submit.prevent="onSubmit">
          <el-form-item label="租户编码">
            <el-input v-model="form.tenantCode" size="large" placeholder="请输入租户编码">
              <template #prefix>
                <el-icon><OfficeBuilding /></el-icon>
              </template>
            </el-input>
          </el-form-item>
          <el-form-item label="用户名">
            <el-input v-model="form.username" size="large" placeholder="请输入用户名" autocomplete="username">
              <template #prefix>
                <el-icon><User /></el-icon>
              </template>
            </el-input>
          </el-form-item>
          <el-form-item label="密码">
            <el-input
              v-model="form.password"
              size="large"
              type="password"
              show-password
              placeholder="请输入密码"
              autocomplete="current-password"
            >
              <template #prefix>
                <el-icon><Lock /></el-icon>
              </template>
            </el-input>
          </el-form-item>
          <el-form-item v-if="captchaEnabled" label="验证码">
            <div class="captcha-row">
              <el-input v-model="form.captchaCode" size="large" placeholder="请输入验证码" maxlength="8" />
              <button class="captcha-image" type="button" @click="loadCaptcha">
                <img v-if="captchaImage" :src="captchaImage" alt="验证码" />
              </button>
            </div>
          </el-form-item>
          <el-button class="submit" type="primary" native-type="submit" size="large" :loading="loading">
            登录
          </el-button>
        </el-form>
      </section>
    </main>

    <footer class="login-footer">{{ siteStore.siteName }} · 本地开发环境</footer>
  </div>
</template>

<style scoped>
.login-page {
  position: relative;
  min-height: 100vh;
  overflow: hidden;
  color: #1f2a37;
  background:
    radial-gradient(1200px 600px at 10% -10%, #eef4ff 0%, transparent 55%),
    radial-gradient(900px 500px at 90% 10%, #f4eeff 0%, transparent 50%),
    linear-gradient(180deg, #f7f9ff 0%, #f4f7fb 48%, #eef3ff 100%);
}

.login-bg,
.blob,
.grid {
  position: absolute;
  inset: 0;
  pointer-events: none;
}

.blob {
  border-radius: 50%;
  filter: blur(70px);
  opacity: 0.7;
}

.blob-a {
  inset: auto auto 8% -8%;
  width: 420px;
  height: 420px;
  background: #d9e6ff;
}

.blob-b {
  inset: auto -6% 4% auto;
  width: 380px;
  height: 380px;
  background: #eadfff;
}

.blob-c {
  inset: 18% 28% auto auto;
  width: 260px;
  height: 260px;
  background: #ffe9d8;
  opacity: 0.45;
}

.grid {
  background-image:
    linear-gradient(rgba(91, 140, 255, 0.05) 1px, transparent 1px),
    linear-gradient(90deg, rgba(91, 140, 255, 0.05) 1px, transparent 1px);
  background-size: 28px 28px;
  mask-image: radial-gradient(circle at 50% 40%, #000 20%, transparent 78%);
}

.login-header,
.login-main,
.login-footer {
  position: relative;
  z-index: 1;
}

.login-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 28px 40px 0;
}

.brand {
  display: flex;
  align-items: center;
  gap: 10px;
  font-size: 16px;
  font-weight: 700;
  letter-spacing: 0.02em;
}

.brand-mark,
.brand-mark svg {
  width: 32px;
  height: 32px;
  display: block;
}

.login-main {
  display: grid;
  grid-template-columns: minmax(0, 1.15fr) 420px;
  gap: 56px;
  align-items: center;
  width: min(1120px, calc(100% - 80px));
  margin: 0 auto;
  min-height: calc(100vh - 140px);
  padding: 32px 0 24px;
}

.eyebrow {
  margin: 0 0 12px;
  color: #5b8cff;
  font-size: 13px;
  font-weight: 600;
  letter-spacing: 0.08em;
}

.intro h1 {
  margin: 0;
  font-size: 40px;
  line-height: 1.2;
  font-weight: 700;
}

.intro h1 em {
  font-style: normal;
  background: linear-gradient(90deg, #3b82f6, #7c6cff);
  -webkit-background-clip: text;
  background-clip: text;
  color: transparent;
}

.lead {
  max-width: 520px;
  margin: 16px 0 0;
  color: #5b6775;
  font-size: 15px;
  line-height: 1.8;
}

.highlights {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 14px;
  margin-top: 36px;
}

.highlight {
  min-height: 132px;
  padding: 18px 16px 16px;
  border: 1px solid rgba(255, 255, 255, 0.7);
  border-radius: 18px;
  box-shadow: 0 10px 30px rgba(80, 104, 160, 0.08);
}

.highlight.blue {
  background: linear-gradient(180deg, #f4f8ff 0%, #eaf1ff 100%);
}

.highlight.green {
  background: linear-gradient(180deg, #f4fbf6 0%, #e8f6ee 100%);
}

.highlight.sand {
  background: linear-gradient(180deg, #fff8f2 0%, #f8efe6 100%);
}

.highlight-bar {
  display: block;
  width: 28px;
  height: 4px;
  margin-bottom: 18px;
  border-radius: 999px;
  background: #7aa2ff;
}

.highlight.green .highlight-bar {
  background: #6fbf8b;
}

.highlight.sand .highlight-bar {
  background: #e0a36a;
}

.highlight h2 {
  margin: 0 0 8px;
  font-size: 16px;
}

.highlight p {
  margin: 0;
  color: #667085;
  font-size: 13px;
  line-height: 1.6;
}

.panel {
  padding: 32px 28px 28px;
  border: 1px solid rgba(255, 255, 255, 0.8);
  border-radius: 24px;
  background: rgba(255, 255, 255, 0.86);
  box-shadow:
    0 24px 60px rgba(70, 92, 150, 0.12),
    0 2px 8px rgba(70, 92, 150, 0.04);
  backdrop-filter: blur(18px);
}

.panel-head h2 {
  margin: 0;
  font-size: 26px;
}

.panel-head p {
  margin: 8px 0 0;
  color: #7b8794;
  font-size: 13px;
}

.login-form {
  margin-top: 24px;
}

.login-form :deep(.el-form-item) {
  margin-bottom: 18px;
}

.login-form :deep(.el-form-item__label) {
  color: #4b5563;
  font-weight: 600;
}

.login-form :deep(.el-input__wrapper) {
  padding: 4px 14px;
  border-radius: 12px;
  background: #f4f7fc;
  box-shadow: none;
}

.login-form :deep(.el-input__wrapper.is-focus) {
  background: #fff;
  box-shadow: 0 0 0 1px #8aafff inset;
}

.captcha-row {
  display: grid;
  grid-template-columns: minmax(0, 1fr) 120px;
  gap: 10px;
  width: 100%;
}

.captcha-image {
  height: 40px;
  padding: 0;
  overflow: hidden;
  border: 0;
  border-radius: 12px;
  background: #eef3ff;
  cursor: pointer;
}

.captcha-image img {
  display: block;
  width: 120px;
  height: 40px;
}

.submit {
  width: 100%;
  height: 44px;
  margin-top: 8px;
  border: 0;
  border-radius: 12px;
  background: linear-gradient(90deg, #4f7dff, #6d6cff);
  font-size: 15px;
  font-weight: 600;
}

.login-footer {
  padding: 0 24px 24px;
  color: #98a2b3;
  font-size: 12px;
  text-align: center;
}

html.dark .login-page {
  color: #e5e7eb;
  background:
    radial-gradient(1000px 520px at 12% -8%, #1b2744 0%, transparent 55%),
    radial-gradient(800px 480px at 92% 8%, #241b3d 0%, transparent 50%),
    linear-gradient(180deg, #0d1117 0%, #0a0d14 100%);
}

html.dark .blob-a {
  background: #1d3b73;
  opacity: 0.45;
}

html.dark .blob-b {
  background: #3b2a6d;
  opacity: 0.4;
}

html.dark .blob-c {
  background: #5a3a28;
  opacity: 0.28;
}

html.dark .grid {
  background-image:
    linear-gradient(rgba(148, 163, 184, 0.08) 1px, transparent 1px),
    linear-gradient(90deg, rgba(148, 163, 184, 0.08) 1px, transparent 1px);
}

html.dark .lead,
html.dark .highlight p,
html.dark .panel-head p,
html.dark .login-footer {
  color: #9ca3af;
}

html.dark .highlight {
  border-color: rgba(255, 255, 255, 0.06);
  box-shadow: none;
}

html.dark .highlight.blue {
  background: linear-gradient(180deg, #172033 0%, #141b2b 100%);
}

html.dark .highlight.green {
  background: linear-gradient(180deg, #15241c 0%, #121c17 100%);
}

html.dark .highlight.sand {
  background: linear-gradient(180deg, #261d16 0%, #1c1713 100%);
}

html.dark .panel {
  border-color: rgba(255, 255, 255, 0.08);
  background: rgba(20, 24, 33, 0.86);
  box-shadow: 0 24px 60px rgba(0, 0, 0, 0.35);
}

html.dark .login-form :deep(.el-form-item__label) {
  color: #d1d5db;
}

html.dark .login-form :deep(.el-input__wrapper) {
  background: #1b2130;
}

html.dark .login-form :deep(.el-input__wrapper.is-focus) {
  background: #151a26;
}

@media (max-width: 960px) {
  .login-header {
    padding: 20px 20px 0;
  }

  .login-main {
    grid-template-columns: 1fr;
    width: min(440px, calc(100% - 32px));
    gap: 28px;
    min-height: auto;
    padding-top: 28px;
  }

  .intro h1 {
    font-size: 30px;
  }

  .highlights {
    grid-template-columns: 1fr;
  }
}
</style>
