<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { fetchPublishedNotices, type NoticeItem } from '@/api/system'
import { useUserStore } from '@/stores/user'

const router = useRouter()
const userStore = useUserStore()
const notices = ref<NoticeItem[]>([])

const displayName = computed(() => userStore.profile?.nickname || userStore.profile?.username || '管理员')

const shortcuts = [
  { title: '用户管理', desc: '维护账号、部门和角色', path: '/system/user', permission: 'system:user:list', tone: 'blue' },
  { title: '角色管理', desc: '配置菜单、接口和数据范围', path: '/system/role', permission: 'system:role:list', tone: 'violet' },
  { title: '字典管理', desc: '维护通用选项和状态字典', path: '/system/dict', permission: 'system:dict:list', tone: 'green' },
  { title: '系统参数', desc: '查看和调整站点配置', path: '/system/config', permission: 'system:config:list', tone: 'sand' },
  { title: '操作日志', desc: '追踪后台关键操作', path: '/audit/operation', permission: 'system:operation-log:list', tone: 'blue' },
  { title: '登录日志', desc: '查看登录成功与失败记录', path: '/audit/login', permission: 'system:login-log:list', tone: 'green' },
  { title: '在线会话', desc: '查看当前登录会话并踢下线', path: '/system/session', permission: 'system:session:list', tone: 'violet' },
  { title: '租户管理', desc: '创建租户并维护启停与有效期', path: '/system/tenant', permission: 'system:tenant:list', tone: 'sand' },
  { title: '文件管理', desc: '上传、下载并按租户隔离文件', path: '/system/file', permission: 'system:file:list', tone: 'blue' },
  { title: '通知公告', desc: '发布通知并在工作台展示', path: '/system/notice', permission: 'system:notice:list', tone: 'green' },
  { title: '定时任务', desc: '维护 Cron 任务和执行记录', path: '/system/job', permission: 'system:job:list', tone: 'violet' },
  { title: '运行监控', desc: '查看请求量、延迟和依赖状态', path: '/system/monitor', permission: 'system:monitor:list', tone: 'sand' },
]

const visibleShortcuts = computed(() => shortcuts.filter((item) => userStore.hasPermission(item.permission)))

const highlights = [
  { title: '权限闭环', desc: '菜单、接口与数据范围统一管控', tone: 'blue' },
  { title: '审计留痕', desc: '登录与操作日志可追溯', tone: 'green' },
  { title: '模块清晰', desc: '系统能力与业务模块分层', tone: 'sand' },
]

onMounted(async () => {
  notices.value = await fetchPublishedNotices()
})
</script>

<template>
  <div class="dashboard">
    <section class="hero">
      <p class="eyebrow">工作台</p>
      <h1>欢迎回来，{{ displayName }}</h1>
      <p class="lead">从这里进入系统管理与审计能力，继续维护账号、权限和运行记录。</p>
    </section>

    <section class="highlights">
      <article v-for="item in highlights" :key="item.title" class="highlight" :class="item.tone">
        <span class="highlight-bar" />
        <h2>{{ item.title }}</h2>
        <p>{{ item.desc }}</p>
      </article>
    </section>

    <section v-if="notices.length" class="notices">
      <article v-for="item in notices" :key="item.id" class="notice">
        <strong>{{ item.title }}</strong>
        <p>{{ item.content }}</p>
      </article>
    </section>

    <section v-if="visibleShortcuts.length" class="shortcuts">
      <button
        v-for="item in visibleShortcuts"
        :key="item.path"
        class="shortcut"
        :class="item.tone"
        type="button"
        @click="router.push(item.path)"
      >
        <strong>{{ item.title }}</strong>
        <span>{{ item.desc }}</span>
      </button>
    </section>
  </div>
</template>

<style scoped>
.dashboard {
  display: grid;
  gap: 18px;
}

.hero {
  padding: 28px 28px 26px;
  border: 1px solid var(--app-border);
  border-radius: 22px;
  background:
    radial-gradient(420px 180px at 100% 0%, rgba(124, 108, 255, 0.16), transparent 60%),
    radial-gradient(360px 160px at 0% 100%, rgba(91, 140, 255, 0.14), transparent 55%),
    var(--app-card-bg);
  box-shadow: var(--app-shadow);
}

.eyebrow {
  margin: 0 0 10px;
  color: #5b8cff;
  font-size: 13px;
  font-weight: 600;
  letter-spacing: 0.08em;
}

.hero h1 {
  margin: 0;
  font-size: 30px;
  line-height: 1.25;
}

.lead {
  max-width: 560px;
  margin: 12px 0 0;
  color: var(--app-muted);
  line-height: 1.7;
}

.highlights,
.shortcuts,
.notices {
  display: grid;
  gap: 14px;
}

.notice {
  padding: 16px 18px;
  border: 1px solid var(--app-border);
  border-radius: 18px;
  background: var(--app-card-bg);
  box-shadow: var(--app-shadow);
}

.notice strong {
  display: block;
  margin-bottom: 8px;
}

.notice p {
  margin: 0;
  color: var(--app-muted);
  line-height: 1.7;
}

.highlights {
  grid-template-columns: repeat(3, minmax(0, 1fr));
}

.shortcuts {
  grid-template-columns: repeat(3, minmax(0, 1fr));
}

.highlight,
.shortcut {
  min-height: 124px;
  padding: 18px 16px 16px;
  border: 1px solid var(--app-border);
  border-radius: 18px;
  box-shadow: var(--app-shadow);
  text-align: left;
}

.highlight.blue,
.shortcut.blue {
  background: linear-gradient(180deg, #f4f8ff 0%, #eaf1ff 100%);
}

.highlight.green,
.shortcut.green {
  background: linear-gradient(180deg, #f4fbf6 0%, #e8f6ee 100%);
}

.highlight.sand,
.shortcut.sand {
  background: linear-gradient(180deg, #fff8f2 0%, #f8efe6 100%);
}

.shortcut.violet {
  background: linear-gradient(180deg, #f6f4ff 0%, #eeeaff 100%);
}

.highlight-bar {
  display: block;
  width: 28px;
  height: 4px;
  margin-bottom: 16px;
  border-radius: 999px;
  background: #7aa2ff;
}

.highlight.green .highlight-bar {
  background: #6fbf8b;
}

.highlight.sand .highlight-bar {
  background: #e0a36a;
}

.highlight h2,
.shortcut strong {
  display: block;
  margin: 0 0 8px;
  font-size: 16px;
}

.highlight p,
.shortcut span {
  margin: 0;
  color: var(--app-muted);
  font-size: 13px;
  line-height: 1.6;
}

.shortcut {
  cursor: pointer;
  color: inherit;
}

.shortcut:hover {
  transform: translateY(-1px);
}

html.dark .highlight.blue,
html.dark .shortcut.blue {
  background: linear-gradient(180deg, #172033 0%, #141b2b 100%);
}

html.dark .highlight.green,
html.dark .shortcut.green {
  background: linear-gradient(180deg, #15241c 0%, #121c17 100%);
}

html.dark .highlight.sand,
html.dark .shortcut.sand {
  background: linear-gradient(180deg, #261d16 0%, #1c1713 100%);
}

html.dark .shortcut.violet {
  background: linear-gradient(180deg, #1c1830 0%, #171426 100%);
}

@media (max-width: 1100px) {
  .highlights,
  .shortcuts {
    grid-template-columns: 1fr 1fr;
  }
}

@media (max-width: 720px) {
  .highlights,
  .shortcuts {
    grid-template-columns: 1fr;
  }
}
</style>
