<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  createJob,
  deleteJob,
  fetchJobHandlers,
  fetchJobLogs,
  fetchJobs,
  runJob,
  updateJob,
  updateJobStatus,
  type JobItem,
  type JobLogItem,
} from '@/api/system'

const loading = ref(false)
const saving = ref(false)
const dialogVisible = ref(false)
const logVisible = ref(false)
const editingId = ref<number | null>(null)
const rows = ref<JobItem[]>([])
const logs = ref<JobLogItem[]>([])
const handlers = ref<string[]>([])
const total = ref(0)
const logTotal = ref(0)

const query = reactive({
  page: 1,
  pageSize: 10,
  keyword: '',
})

const logQuery = reactive({
  page: 1,
  pageSize: 10,
  jobId: 0,
})

const form = reactive({
  jobName: '',
  jobCode: '',
  cronExpr: '0 * * * *',
  handler: 'heartbeat',
  status: 0,
  remark: '',
})

async function loadRows() {
  loading.value = true
  try {
    const result = await fetchJobs({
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

async function loadLogs() {
  const result = await fetchJobLogs({
    page: logQuery.page,
    pageSize: logQuery.pageSize,
    jobId: logQuery.jobId || undefined,
  })
  logs.value = result.list
  logTotal.value = result.total
}

function openCreate() {
  editingId.value = null
  form.jobName = ''
  form.jobCode = ''
  form.cronExpr = '0 * * * *'
  form.handler = handlers.value[0] || 'heartbeat'
  form.status = 0
  form.remark = ''
  dialogVisible.value = true
}

function openEdit(row: JobItem) {
  editingId.value = row.id
  form.jobName = row.jobName
  form.jobCode = row.jobCode
  form.cronExpr = row.cronExpr
  form.handler = row.handler
  form.status = row.status
  form.remark = row.remark
  dialogVisible.value = true
}

async function submit() {
  saving.value = true
  try {
    if (editingId.value) {
      await updateJob(editingId.value, { ...form })
      ElMessage.success('任务已更新')
    } else {
      await createJob({ ...form })
      ElMessage.success('任务已创建')
    }
    dialogVisible.value = false
    await loadRows()
  } finally {
    saving.value = false
  }
}

async function onToggle(row: JobItem) {
  const next = row.status === 1 ? 0 : 1
  await updateJobStatus(row.id, next)
  ElMessage.success(next === 1 ? '任务已启用' : '任务已停用')
  await loadRows()
}

async function onRun(row: JobItem) {
  await runJob(row.id)
  ElMessage.success('任务已执行')
  await loadRows()
}

async function onDelete(row: JobItem) {
  await ElMessageBox.confirm(`确认删除任务 ${row.jobName}？`, '删除确认', { type: 'warning' })
  await deleteJob(row.id)
  ElMessage.success('任务已删除')
  await loadRows()
}

async function openLogs(row?: JobItem) {
  logQuery.page = 1
  logQuery.jobId = row?.id || 0
  await loadLogs()
  logVisible.value = true
}

onMounted(async () => {
  handlers.value = await fetchJobHandlers()
  await loadRows()
})
</script>

<template>
  <el-card>
    <template #header>
      <div class="toolbar">
        <span>定时任务</span>
        <div>
          <el-button @click="openLogs()">执行记录</el-button>
          <el-button v-permission="'system:job:create'" type="primary" @click="openCreate">新增任务</el-button>
        </div>
      </div>
    </template>

    <el-form inline>
      <el-form-item>
        <el-input v-model="query.keyword" placeholder="名称 / 编码" clearable @keyup.enter="loadRows" />
      </el-form-item>
      <el-form-item>
        <el-button type="primary" @click="query.page = 1; loadRows()">查询</el-button>
      </el-form-item>
    </el-form>

    <el-table v-loading="loading" :data="rows" stripe>
      <el-table-column prop="jobName" label="名称" min-width="140" />
      <el-table-column prop="jobCode" label="编码" min-width="120" />
      <el-table-column prop="cronExpr" label="Cron" min-width="120" />
      <el-table-column prop="handler" label="处理器" min-width="140" />
      <el-table-column label="状态" width="90">
        <template #default="{ row }">{{ row.status === 1 ? '启用' : '停用' }}</template>
      </el-table-column>
      <el-table-column prop="lastRunAt" label="最近执行" min-width="170" />
      <el-table-column label="操作" width="260" fixed="right">
        <template #default="{ row }">
          <el-button v-permission="'system:job:update'" link type="primary" @click="openEdit(row)">编辑</el-button>
          <el-button v-permission="'system:job:update'" link type="primary" @click="onToggle(row)">
            {{ row.status === 1 ? '停用' : '启用' }}
          </el-button>
          <el-button v-permission="'system:job:run'" link type="primary" @click="onRun(row)">执行</el-button>
          <el-button link type="primary" @click="openLogs(row)">记录</el-button>
          <el-button v-permission="'system:job:delete'" link type="danger" @click="onDelete(row)">删除</el-button>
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

  <el-dialog v-model="dialogVisible" :title="editingId ? '编辑任务' : '新增任务'" width="560px" destroy-on-close>
    <el-form label-width="96px">
      <el-form-item label="名称">
        <el-input v-model="form.jobName" />
      </el-form-item>
      <el-form-item label="编码">
        <el-input v-model="form.jobCode" />
      </el-form-item>
      <el-form-item label="Cron">
        <el-input v-model="form.cronExpr" placeholder="例如 0 * * * *" />
      </el-form-item>
      <el-form-item label="处理器">
        <el-select v-model="form.handler" style="width: 100%">
          <el-option v-for="item in handlers" :key="item" :label="item" :value="item" />
        </el-select>
      </el-form-item>
      <el-form-item label="启用">
        <el-switch v-model="form.status" :active-value="1" :inactive-value="0" />
      </el-form-item>
      <el-form-item label="备注">
        <el-input v-model="form.remark" />
      </el-form-item>
    </el-form>
    <template #footer>
      <el-button @click="dialogVisible = false">取消</el-button>
      <el-button type="primary" :loading="saving" @click="submit">保存</el-button>
    </template>
  </el-dialog>

  <el-dialog v-model="logVisible" title="执行记录" width="860px">
    <el-table :data="logs" stripe>
      <el-table-column prop="jobName" label="任务" min-width="140" />
      <el-table-column label="结果" width="90">
        <template #default="{ row }">{{ row.status === 1 ? '成功' : '失败' }}</template>
      </el-table-column>
      <el-table-column prop="message" label="说明" min-width="220" show-overflow-tooltip />
      <el-table-column prop="durationMs" label="耗时(ms)" width="110" />
      <el-table-column prop="startedAt" label="开始时间" min-width="170" />
    </el-table>
    <div class="pager">
      <el-pagination
        v-model:current-page="logQuery.page"
        layout="total, prev, pager, next"
        :total="logTotal"
        @current-change="loadLogs"
      />
    </div>
  </el-dialog>
</template>

<style scoped>
.toolbar,
.pager {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.pager {
  margin-top: 16px;
  justify-content: flex-end;
}
</style>
