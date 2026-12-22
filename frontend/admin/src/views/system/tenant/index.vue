<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { ElMessage } from 'element-plus'
import {
  createTenant,
  fetchTenants,
  updateTenant,
  updateTenantStatus,
  type TenantItem,
} from '@/api/system'
import { useStatusDict } from '@/composables/useDict'

const { options: statusOptions } = useStatusDict()
const loading = ref(false)
const saving = ref(false)
const dialogVisible = ref(false)
const editingId = ref<number | null>(null)
const rows = ref<TenantItem[]>([])
const total = ref(0)

const query = reactive({
  page: 1,
  pageSize: 10,
  keyword: '',
  status: '' as number | '',
})

const form = reactive({
  tenantCode: '',
  tenantName: '',
  expireAt: '',
  status: 1,
  adminUsername: '',
  adminPassword: '',
  adminNickname: '',
})

async function loadRows() {
  loading.value = true
  try {
    const result = await fetchTenants({
      page: query.page,
      pageSize: query.pageSize,
      keyword: query.keyword,
      status: query.status === '' ? undefined : query.status,
    })
    rows.value = result.list
    total.value = result.total
  } finally {
    loading.value = false
  }
}

function openCreate() {
  editingId.value = null
  form.tenantCode = ''
  form.tenantName = ''
  form.expireAt = ''
  form.status = 1
  form.adminUsername = 'admin'
  form.adminPassword = ''
  form.adminNickname = ''
  dialogVisible.value = true
}

function openEdit(row: TenantItem) {
  editingId.value = row.id
  form.tenantCode = row.tenantCode
  form.tenantName = row.tenantName
  form.expireAt = row.expireAt
  form.status = row.status
  form.adminUsername = ''
  form.adminPassword = ''
  form.adminNickname = ''
  dialogVisible.value = true
}

async function submit() {
  saving.value = true
  try {
    if (editingId.value) {
      await updateTenant(editingId.value, {
        tenantName: form.tenantName,
        expireAt: form.expireAt,
        status: form.status,
      })
      ElMessage.success('租户已更新')
    } else {
      await createTenant({
        tenantCode: form.tenantCode,
        tenantName: form.tenantName,
        expireAt: form.expireAt,
        adminUsername: form.adminUsername,
        adminPassword: form.adminPassword,
        adminNickname: form.adminNickname,
      })
      ElMessage.success('租户已创建')
    }
    dialogVisible.value = false
    await loadRows()
  } finally {
    saving.value = false
  }
}

async function onStatusChange(row: TenantItem, status: number) {
  try {
    await updateTenantStatus(row.id, status)
    ElMessage.success('状态已更新')
  } catch {
    row.status = status === 1 ? 0 : 1
  }
}

onMounted(loadRows)
</script>

<template>
  <el-card>
    <template #header>
      <div class="toolbar">
        <span>租户管理</span>
        <el-button v-permission="'system:tenant:create'" type="primary" @click="openCreate">新增租户</el-button>
      </div>
    </template>

    <el-form inline>
      <el-form-item>
        <el-input v-model="query.keyword" placeholder="租户编码 / 名称" clearable @keyup.enter="loadRows" />
      </el-form-item>
      <el-form-item>
        <el-select v-model="query.status" placeholder="状态" clearable style="width: 120px">
          <el-option v-for="item in statusOptions" :key="item.value" :label="item.label" :value="Number(item.value)" />
        </el-select>
      </el-form-item>
      <el-form-item>
        <el-button type="primary" @click="query.page = 1; loadRows()">查询</el-button>
      </el-form-item>
    </el-form>

    <el-table v-loading="loading" :data="rows" stripe>
      <el-table-column prop="tenantCode" label="租户编码" min-width="140" />
      <el-table-column prop="tenantName" label="租户名称" min-width="160" />
      <el-table-column prop="expireAt" label="有效期" min-width="170">
        <template #default="{ row }">{{ row.expireAt || '长期有效' }}</template>
      </el-table-column>
      <el-table-column label="状态" width="100">
        <template #default="{ row }">
          <el-switch
            v-permission="'system:tenant:update'"
            :model-value="row.status"
            :active-value="1"
            :inactive-value="0"
            :disabled="row.id === 1"
            @change="(value: number) => onStatusChange(row, value)"
          />
        </template>
      </el-table-column>
      <el-table-column prop="createdAt" label="创建时间" min-width="170" />
      <el-table-column label="操作" width="100" fixed="right">
        <template #default="{ row }">
          <el-button v-permission="'system:tenant:update'" link type="primary" @click="openEdit(row)">编辑</el-button>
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

  <el-dialog v-model="dialogVisible" :title="editingId ? '编辑租户' : '新增租户'" width="520px" destroy-on-close>
    <el-form label-width="108px">
      <el-form-item label="租户编码">
        <el-input v-model="form.tenantCode" :disabled="Boolean(editingId)" placeholder="如 acme" />
      </el-form-item>
      <el-form-item label="租户名称">
        <el-input v-model="form.tenantName" />
      </el-form-item>
      <el-form-item label="有效期">
        <el-date-picker
          v-model="form.expireAt"
          type="datetime"
          value-format="YYYY-MM-DD HH:mm:ss"
          placeholder="不填则长期有效"
          style="width: 100%"
        />
      </el-form-item>
      <el-form-item v-if="editingId" label="状态">
        <el-switch v-model="form.status" :active-value="1" :inactive-value="0" :disabled="editingId === 1" />
      </el-form-item>
      <template v-if="!editingId">
        <el-form-item label="管理员账号">
          <el-input v-model="form.adminUsername" />
        </el-form-item>
        <el-form-item label="管理员密码">
          <el-input v-model="form.adminPassword" type="password" show-password />
        </el-form-item>
        <el-form-item label="管理员昵称">
          <el-input v-model="form.adminNickname" />
        </el-form-item>
      </template>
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
