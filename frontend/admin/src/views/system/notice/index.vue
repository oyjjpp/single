<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  createNotice,
  deleteNotice,
  fetchNotices,
  updateNotice,
  updateNoticeStatus,
  type NoticeItem,
} from '@/api/system'

const loading = ref(false)
const saving = ref(false)
const dialogVisible = ref(false)
const editingId = ref<number | null>(null)
const rows = ref<NoticeItem[]>([])
const total = ref(0)

const query = reactive({
  page: 1,
  pageSize: 10,
  keyword: '',
})

const form = reactive({
  title: '',
  content: '',
  noticeType: 1,
  status: 0,
})

async function loadRows() {
  loading.value = true
  try {
    const result = await fetchNotices({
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

function openCreate() {
  editingId.value = null
  form.title = ''
  form.content = ''
  form.noticeType = 1
  form.status = 0
  dialogVisible.value = true
}

function openEdit(row: NoticeItem) {
  editingId.value = row.id
  form.title = row.title
  form.content = row.content
  form.noticeType = row.noticeType
  form.status = row.status
  dialogVisible.value = true
}

async function submit() {
  saving.value = true
  try {
    if (editingId.value) {
      await updateNotice(editingId.value, { ...form })
      ElMessage.success('公告已更新')
    } else {
      await createNotice({ ...form })
      ElMessage.success('公告已创建')
    }
    dialogVisible.value = false
    await loadRows()
  } finally {
    saving.value = false
  }
}

async function onToggle(row: NoticeItem) {
  const next = row.status === 1 ? 0 : 1
  await updateNoticeStatus(row.id, next)
  ElMessage.success(next === 1 ? '公告已发布' : '公告已撤回')
  await loadRows()
}

async function onDelete(row: NoticeItem) {
  await ElMessageBox.confirm(`确认删除公告 ${row.title}？`, '删除确认', { type: 'warning' })
  await deleteNotice(row.id)
  ElMessage.success('公告已删除')
  await loadRows()
}

onMounted(loadRows)
</script>

<template>
  <el-card>
    <template #header>
      <div class="toolbar">
        <span>通知公告</span>
        <el-button v-permission="'system:notice:create'" type="primary" @click="openCreate">新增公告</el-button>
      </div>
    </template>

    <el-form inline>
      <el-form-item>
        <el-input v-model="query.keyword" placeholder="标题 / 内容" clearable @keyup.enter="loadRows" />
      </el-form-item>
      <el-form-item>
        <el-button type="primary" @click="query.page = 1; loadRows()">查询</el-button>
      </el-form-item>
    </el-form>

    <el-table v-loading="loading" :data="rows" stripe>
      <el-table-column prop="title" label="标题" min-width="180" />
      <el-table-column label="类型" width="100">
        <template #default="{ row }">{{ row.noticeType === 2 ? '公告' : '通知' }}</template>
      </el-table-column>
      <el-table-column label="状态" width="100">
        <template #default="{ row }">{{ row.status === 1 ? '已发布' : '草稿' }}</template>
      </el-table-column>
      <el-table-column prop="publishedAt" label="发布时间" min-width="170" />
      <el-table-column prop="createdAt" label="创建时间" min-width="170" />
      <el-table-column label="操作" width="220" fixed="right">
        <template #default="{ row }">
          <el-button v-permission="'system:notice:update'" link type="primary" @click="openEdit(row)">编辑</el-button>
          <el-button v-permission="'system:notice:update'" link type="primary" @click="onToggle(row)">
            {{ row.status === 1 ? '撤回' : '发布' }}
          </el-button>
          <el-button v-permission="'system:notice:delete'" link type="danger" @click="onDelete(row)">删除</el-button>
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

  <el-dialog v-model="dialogVisible" :title="editingId ? '编辑公告' : '新增公告'" width="640px" destroy-on-close>
    <el-form label-width="96px">
      <el-form-item label="标题">
        <el-input v-model="form.title" />
      </el-form-item>
      <el-form-item label="类型">
        <el-radio-group v-model="form.noticeType">
          <el-radio :value="1">通知</el-radio>
          <el-radio :value="2">公告</el-radio>
        </el-radio-group>
      </el-form-item>
      <el-form-item label="内容">
        <el-input v-model="form.content" type="textarea" :rows="6" />
      </el-form-item>
      <el-form-item label="立即发布">
        <el-switch v-model="form.status" :active-value="1" :inactive-value="0" />
      </el-form-item>
    </el-form>
    <template #footer>
      <el-button @click="dialogVisible = false">取消</el-button>
      <el-button type="primary" :loading="saving" @click="submit">保存</el-button>
    </template>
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
