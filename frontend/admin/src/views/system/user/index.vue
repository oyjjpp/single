<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  createUser,
  deleteUser,
  fetchDepartments,
  fetchRoles,
  downloadUserImportTemplate,
  exportUsers,
  fetchUsers,
  importUsers,
  resetUserPassword,
  updateUser,
  updateUserStatus,
  type DeptItem,
  type RoleItem,
  type UserItem,
} from '@/api/system'
import { useStatusDict } from '@/composables/useDict'

const { options: statusOptions } = useStatusDict()
const loading = ref(false)
const saving = ref(false)
const importing = ref(false)
const importInput = ref<HTMLInputElement | null>(null)
const dialogVisible = ref(false)
const resetVisible = ref(false)
const resetUserId = ref<number | null>(null)
const resetUsername = ref('')
const resetPassword = ref('')
const editingId = ref<number | null>(null)
const users = ref<UserItem[]>([])
const roles = ref<RoleItem[]>([])
const departments = ref<DeptItem[]>([])
const total = ref(0)

const query = reactive({
  page: 1,
  pageSize: 10,
  keyword: '',
  status: '' as number | '',
})

const form = reactive({
  username: '',
  password: '',
  nickname: '',
  mobile: '',
  email: '',
  deptId: 0,
  status: 1,
  roleIds: [] as number[],
})

async function loadOptions() {
  const [rolePage, deptList] = await Promise.all([
    fetchRoles({ page: 1, pageSize: 100 }),
    fetchDepartments(),
  ])
  roles.value = rolePage.list
  departments.value = deptList
}

async function loadUsers() {
  loading.value = true
  try {
    const result = await fetchUsers({
      page: query.page,
      pageSize: query.pageSize,
      keyword: query.keyword,
      status: query.status === '' ? undefined : query.status,
    })
    users.value = result.list
    total.value = result.total
  } finally {
    loading.value = false
  }
}

function resetForm() {
  form.username = ''
  form.password = ''
  form.nickname = ''
  form.mobile = ''
  form.email = ''
  form.deptId = departments.value[0]?.id ?? 0
  form.status = 1
  form.roleIds = []
}

function openCreate() {
  editingId.value = null
  resetForm()
  dialogVisible.value = true
}

function openEdit(row: UserItem) {
  editingId.value = row.id
  form.username = row.username
  form.password = ''
  form.nickname = row.nickname
  form.mobile = row.mobile
  form.email = row.email
  form.deptId = row.deptId
  form.status = row.status
  form.roleIds = [...row.roleIds]
  dialogVisible.value = true
}

async function submit() {
  saving.value = true
  try {
    const payload = {
      username: form.username,
      password: form.password,
      nickname: form.nickname,
      mobile: form.mobile,
      email: form.email,
      deptId: form.deptId,
      status: form.status,
      roleIds: form.roleIds,
    }
    if (editingId.value) {
      await updateUser(editingId.value, payload)
      ElMessage.success('用户已更新')
    } else {
      await createUser(payload)
      ElMessage.success('用户已创建')
    }
    dialogVisible.value = false
    await loadUsers()
  } finally {
    saving.value = false
  }
}

async function onDelete(row: UserItem) {
  await ElMessageBox.confirm(`确认删除用户 ${row.username}？`, '删除确认', { type: 'warning' })
  await deleteUser(row.id)
  ElMessage.success('用户已删除')
  await loadUsers()
}

function openReset(row: UserItem) {
  resetUserId.value = row.id
  resetUsername.value = row.username
  resetPassword.value = ''
  resetVisible.value = true
}

async function submitReset() {
  if (!resetUserId.value) {
    return
  }
  if (resetPassword.value.trim().length < 6) {
    ElMessage.warning('密码至少 6 位')
    return
  }
  saving.value = true
  try {
    await resetUserPassword(resetUserId.value, resetPassword.value)
    ElMessage.success('密码已重置，该用户需重新登录')
    resetVisible.value = false
  } finally {
    saving.value = false
  }
}

async function onStatusChange(row: UserItem, status: number) {
  try {
    await updateUserStatus(row.id, status)
    ElMessage.success('状态已更新')
  } catch {
    row.status = status === 1 ? 0 : 1
  }
}

async function onExport() {
  await exportUsers({
    keyword: query.keyword,
    status: query.status === '' ? undefined : query.status,
  })
}

async function onImportChange(event: Event) {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  input.value = ''
  if (!file) {
    return
  }
  importing.value = true
  try {
    const result = await importUsers(file)
    if (result.failed > 0) {
      ElMessage.warning(`导入完成：成功 ${result.success}，失败 ${result.failed}`)
    } else {
      ElMessage.success(`成功导入 ${result.success} 个用户`)
    }
    await loadUsers()
  } finally {
    importing.value = false
  }
}

onMounted(async () => {
  await loadOptions()
  await loadUsers()
})
</script>

<template>
  <el-card>
    <template #header>
      <div class="toolbar">
        <span>用户管理</span>
        <div class="toolbar-actions">
          <el-button v-permission="'system:user:export'" @click="onExport">导出</el-button>
          <el-button v-permission="'system:user:import'" @click="downloadUserImportTemplate">下载模板</el-button>
          <el-button v-permission="'system:user:import'" :loading="importing" @click="importInput?.click()">导入</el-button>
          <el-button v-permission="'system:user:create'" type="primary" @click="openCreate">新增用户</el-button>
        </div>
        <input ref="importInput" class="hidden-input" type="file" accept=".csv,text/csv" @change="onImportChange" />
      </div>
    </template>

    <el-form inline>
      <el-form-item>
        <el-input v-model="query.keyword" placeholder="用户名 / 昵称 / 手机号" clearable @keyup.enter="loadUsers" />
      </el-form-item>
      <el-form-item>
        <el-select v-model="query.status" placeholder="状态" clearable style="width: 120px">
          <el-option v-for="item in statusOptions" :key="item.value" :label="item.label" :value="Number(item.value)" />
        </el-select>
      </el-form-item>
      <el-form-item>
        <el-button type="primary" @click="query.page = 1; loadUsers()">查询</el-button>
      </el-form-item>
    </el-form>

    <el-table v-loading="loading" :data="users" stripe>
      <el-table-column prop="username" label="用户名" min-width="120" />
      <el-table-column prop="nickname" label="昵称" min-width="120" />
      <el-table-column prop="mobile" label="手机号" min-width="120" />
      <el-table-column label="角色" min-width="160">
        <template #default="{ row }">{{ row.roleNames.join('、') || '-' }}</template>
      </el-table-column>
      <el-table-column label="状态" width="100">
        <template #default="{ row }">
          <el-switch
            v-permission="'system:user:update'"
            :model-value="row.status"
            :active-value="1"
            :inactive-value="0"
            @change="(value: number) => onStatusChange(row, value)"
          />
        </template>
      </el-table-column>
      <el-table-column prop="createdAt" label="创建时间" min-width="170" />
      <el-table-column label="操作" width="220" fixed="right">
        <template #default="{ row }">
          <el-button v-permission="'system:user:update'" link type="primary" @click="openEdit(row)">编辑</el-button>
          <el-button v-permission="'system:user:reset-password'" link type="primary" @click="openReset(row)">重置密码</el-button>
          <el-button v-permission="'system:user:delete'" link type="danger" @click="onDelete(row)">删除</el-button>
        </template>
      </el-table-column>
    </el-table>

    <div class="pager">
      <el-pagination
        v-model:current-page="query.page"
        v-model:page-size="query.pageSize"
        layout="total, prev, pager, next"
        :total="total"
        @current-change="loadUsers"
      />
    </div>
  </el-card>

  <el-dialog v-model="dialogVisible" :title="editingId ? '编辑用户' : '新增用户'" width="520px">
    <el-form label-width="88px">
      <el-form-item label="用户名">
        <el-input v-model="form.username" :disabled="Boolean(editingId)" />
      </el-form-item>
      <el-form-item v-if="!editingId" label="密码">
        <el-input v-model="form.password" type="password" show-password />
      </el-form-item>
      <el-form-item label="昵称">
        <el-input v-model="form.nickname" />
      </el-form-item>
      <el-form-item label="手机号">
        <el-input v-model="form.mobile" />
      </el-form-item>
      <el-form-item label="邮箱">
        <el-input v-model="form.email" />
      </el-form-item>
      <el-form-item label="部门">
        <el-select v-model="form.deptId" style="width: 100%">
          <el-option v-for="item in departments" :key="item.id" :label="item.deptName" :value="item.id" />
        </el-select>
      </el-form-item>
      <el-form-item label="角色">
        <el-select v-model="form.roleIds" multiple style="width: 100%">
          <el-option v-for="item in roles" :key="item.id" :label="item.roleName" :value="item.id" />
        </el-select>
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

  <el-dialog v-model="resetVisible" title="重置密码" width="420px" destroy-on-close>
    <el-form label-width="88px">
      <el-form-item label="用户">
        <el-input :model-value="resetUsername" disabled />
      </el-form-item>
      <el-form-item label="新密码">
        <el-input v-model="resetPassword" type="password" show-password placeholder="至少 6 位" />
      </el-form-item>
    </el-form>
    <template #footer>
      <el-button @click="resetVisible = false">取消</el-button>
      <el-button type="primary" :loading="saving" @click="submitReset">确认重置</el-button>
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

.toolbar-actions {
  display: flex;
  gap: 8px;
}

.hidden-input {
  display: none;
}

.pager {
  margin-top: 16px;
  justify-content: flex-end;
}
</style>
