<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { deleteFile, downloadFile, fetchFiles, uploadFile, type FileItem } from '@/api/system'

const loading = ref(false)
const uploading = ref(false)
const rows = ref<FileItem[]>([])
const total = ref(0)
const fileInput = ref<HTMLInputElement | null>(null)

const query = reactive({
  page: 1,
  pageSize: 10,
  keyword: '',
})

async function loadRows() {
  loading.value = true
  try {
    const result = await fetchFiles({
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

function formatSize(size: number) {
  if (size < 1024) {
    return `${size} B`
  }
  if (size < 1024 * 1024) {
    return `${(size / 1024).toFixed(1)} KB`
  }
  return `${(size / 1024 / 1024).toFixed(1)} MB`
}

async function onFileChange(event: Event) {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  input.value = ''
  if (!file) {
    return
  }
  uploading.value = true
  try {
    await uploadFile(file)
    ElMessage.success('文件已上传')
    query.page = 1
    await loadRows()
  } finally {
    uploading.value = false
  }
}

async function onDownload(row: FileItem) {
  await downloadFile(row.id, row.originalName)
}

async function onDelete(row: FileItem) {
  await ElMessageBox.confirm(`确认删除文件 ${row.originalName}？`, '删除确认', { type: 'warning' })
  await deleteFile(row.id)
  ElMessage.success('文件已删除')
  await loadRows()
}

onMounted(loadRows)
</script>

<template>
  <el-card>
    <template #header>
      <div class="toolbar">
        <span>文件管理</span>
        <el-button v-permission="'system:file:upload'" type="primary" :loading="uploading" @click="fileInput?.click()">
          上传文件
        </el-button>
        <input ref="fileInput" class="hidden-input" type="file" @change="onFileChange" />
      </div>
    </template>

    <el-form inline>
      <el-form-item>
        <el-input v-model="query.keyword" placeholder="文件名" clearable @keyup.enter="loadRows" />
      </el-form-item>
      <el-form-item>
        <el-button type="primary" @click="query.page = 1; loadRows()">查询</el-button>
      </el-form-item>
    </el-form>

    <el-table v-loading="loading" :data="rows" stripe>
      <el-table-column prop="originalName" label="文件名" min-width="200" />
      <el-table-column prop="contentType" label="类型" min-width="160" />
      <el-table-column label="大小" width="120">
        <template #default="{ row }">{{ formatSize(row.sizeBytes) }}</template>
      </el-table-column>
      <el-table-column prop="createdAt" label="上传时间" min-width="170" />
      <el-table-column label="操作" width="160" fixed="right">
        <template #default="{ row }">
          <el-button v-permission="'system:file:download'" link type="primary" @click="onDownload(row)">下载</el-button>
          <el-button v-permission="'system:file:delete'" link type="danger" @click="onDelete(row)">删除</el-button>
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

.hidden-input {
  display: none;
}
</style>
