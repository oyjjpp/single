<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  createApiResource,
  deleteApiResource,
  fetchApiResources,
  updateApiResource,
  type ApiResourceItem,
} from '@/api/system'
import { useStatusDict } from '@/composables/useDict'

const { statusLabel } = useStatusDict()
const loading = ref(false)
const saving = ref(false)
const dialogVisible = ref(false)
const editingId = ref<number | null>(null)
const rows = ref<ApiResourceItem[]>([])
const total = ref(0)

const query = reactive({
  page: 1,
  pageSize: 10,
  keyword: '',
})

const form = reactive({
  apiName: '',
  apiPath: '',
  httpMethod: 'GET',
  permission: '',
  status: 1,
  description: '',
})

async function loadRows() {
  loading.value = true
  try {
    const result = await fetchApiResources({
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
  form.apiName = ''
  form.apiPath = ''
  form.httpMethod = 'GET'
  form.permission = ''
  form.status = 1
  form.description = ''
  dialogVisible.value = true
}

function openEdit(row: ApiResourceItem) {
  editingId.value = row.id
  form.apiName = row.apiName
  form.apiPath = row.apiPath
  form.httpMethod = row.httpMethod
  form.permission = row.permission
  form.status = row.status
  form.description = row.description
  dialogVisible.value = true
}

async function submit() {
  saving.value = true
  try {
    if (editingId.value) {
      await updateApiResource(editingId.value, { ...form })
      ElMessage.success('接口已更新')
    } else {
      await createApiResource({ ...form })
      ElMessage.success('接口已创建')
    }
    dialogVisible.value = false
    await loadRows()
  } finally {
    saving.value = false
  }
}

async function onDelete(row: ApiResourceItem) {
  await ElMessageBox.confirm(`确认删除接口 ${row.apiName}？`, '删除确认', { type: 'warning' })
  await deleteApiResource(row.id)
  ElMessage.success('接口已删除')
  await loadRows()
}

onMounted(loadRows)
</script>

<template>
  <el-card>
    <template #header>
      <div class="toolbar">
        <span>接口资源</span>
        <el-button v-permission="'system:api:create'" type="primary" @click="openCreate">新增接口</el-button>
      </div>
    </template>

    <el-form inline>
      <el-form-item>
        <el-input v-model="query.keyword" placeholder="名称 / 路径 / 权限编码" clearable @keyup.enter="loadRows" />
      </el-form-item>
      <el-form-item>
        <el-button type="primary" @click="query.page = 1; loadRows()">查询</el-button>
      </el-form-item>
    </el-form>

    <el-table v-loading="loading" :data="rows" stripe>
      <el-table-column prop="apiName" label="名称" min-width="140" />
      <el-table-column prop="httpMethod" label="方法" width="90" />
      <el-table-column prop="apiPath" label="路径" min-width="240" />
      <el-table-column prop="permission" label="权限编码" min-width="180" />
      <el-table-column label="状态" width="90">
        <template #default="{ row }">{{ statusLabel(row.status) }}</template>
      </el-table-column>
      <el-table-column label="操作" width="160" fixed="right">
        <template #default="{ row }">
          <el-button v-permission="'system:api:update'" link type="primary" @click="openEdit(row)">编辑</el-button>
          <el-button v-permission="'system:api:delete'" link type="danger" @click="onDelete(row)">删除</el-button>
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

  <el-dialog v-model="dialogVisible" :title="editingId ? '编辑接口' : '新增接口'" width="560px">
    <el-form label-width="96px">
      <el-form-item label="名称">
        <el-input v-model="form.apiName" />
      </el-form-item>
      <el-form-item label="方法">
        <el-select v-model="form.httpMethod" style="width: 100%">
          <el-option label="GET" value="GET" />
          <el-option label="POST" value="POST" />
          <el-option label="PUT" value="PUT" />
          <el-option label="PATCH" value="PATCH" />
          <el-option label="DELETE" value="DELETE" />
        </el-select>
      </el-form-item>
      <el-form-item label="路径">
        <el-input v-model="form.apiPath" placeholder="/api/v1/admin/users/:id" />
      </el-form-item>
      <el-form-item label="权限编码">
        <el-input v-model="form.permission" />
      </el-form-item>
      <el-form-item label="描述">
        <el-input v-model="form.description" />
      </el-form-item>
      <el-form-item label="状态">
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
