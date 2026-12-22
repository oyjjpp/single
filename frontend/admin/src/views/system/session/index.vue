<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { useRouter } from 'vue-router'
import { fetchSessions, kickSession, type SessionItem } from '@/api/system'
import { useUserStore } from '@/stores/user'

const router = useRouter()
const userStore = useUserStore()
const loading = ref(false)
const rows = ref<SessionItem[]>([])
const total = ref(0)

const query = reactive({
  page: 1,
  pageSize: 10,
  keyword: '',
})

async function loadRows() {
  loading.value = true
  try {
    const result = await fetchSessions({
      page: query.page,
      pageSize: query.pageSize,
      keyword: query.keyword,
    })
    rows.value = result.list
    total.value = result.total
  } finally {
    loading.value = false
  }
}

function formatExpires(seconds: number) {
  if (seconds <= 0) {
    return '-'
  }
  const hours = Math.floor(seconds / 3600)
  const minutes = Math.floor((seconds % 3600) / 60)
  if (hours > 0) {
    return `${hours} 小时 ${minutes} 分`
  }
  return `${minutes} 分`
}

async function onKick(row: SessionItem) {
  await ElMessageBox.confirm(`确认将 ${row.username || row.userId} 的该会话踢下线？`, '踢下线确认', { type: 'warning' })
  await kickSession(row.userId, row.sessionId)
  ElMessage.success('会话已下线')
  if (row.current) {
    await userStore.logout()
    await router.replace('/login')
    return
  }
  await loadRows()
}

onMounted(loadRows)
</script>

<template>
  <el-card>
    <template #header>
      <span>在线会话</span>
    </template>

    <el-form inline>
      <el-form-item>
        <el-input v-model="query.keyword" placeholder="用户 / IP / User-Agent" clearable @keyup.enter="loadRows" />
      </el-form-item>
      <el-form-item>
        <el-button type="primary" @click="query.page = 1; loadRows()">查询</el-button>
      </el-form-item>
    </el-form>

    <el-table v-loading="loading" :data="rows" stripe>
      <el-table-column prop="username" label="用户" min-width="120" />
      <el-table-column prop="ip" label="IP" width="140" />
      <el-table-column prop="userAgent" label="User-Agent" min-width="220" show-overflow-tooltip />
      <el-table-column prop="loginAt" label="登录时间" min-width="170" />
      <el-table-column label="剩余有效期" width="140">
        <template #default="{ row }">{{ formatExpires(row.expiresIn) }}</template>
      </el-table-column>
      <el-table-column label="当前会话" width="100">
        <template #default="{ row }">{{ row.current ? '是' : '否' }}</template>
      </el-table-column>
      <el-table-column label="操作" width="100" fixed="right">
        <template #default="{ row }">
          <el-button v-permission="'system:session:kick'" link type="danger" @click="onKick(row)">踢下线</el-button>
        </template>
      </el-table-column>
    </el-table>

    <div class="pager">
      <el-pagination
        v-model:current-page="query.page"
        layout="total, prev, pager, next"
        :total="total"
        @current-change="loadRows"
      />
    </div>
  </el-card>
</template>

<style scoped>
.pager {
  display: flex;
  margin-top: 16px;
  justify-content: flex-end;
}
</style>
