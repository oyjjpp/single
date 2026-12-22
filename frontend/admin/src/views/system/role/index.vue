<script setup lang="ts">
import { nextTick, onMounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox, type ElTree, type TableInstance } from 'element-plus'
import {
  createRole,
  deleteRole,
  fetchApiResources,
  fetchDepartments,
  fetchMenuTree,
  fetchRoleAPIs,
  fetchRoleDataScope,
  fetchRoleResources,
  fetchRoles,
  saveRoleAPIs,
  saveRoleDataScope,
  saveRoleResources,
  updateRole,
  type ApiResourceItem,
  type DeptItem,
  type MenuAdminItem,
  type RoleItem,
} from '@/api/system'
import { useStatusDict } from '@/composables/useDict'

const { statusLabel } = useStatusDict()
const loading = ref(false)
const saving = ref(false)
const dialogVisible = ref(false)
const assignVisible = ref(false)
const scopeVisible = ref(false)
const apiVisible = ref(false)
const editingId = ref<number | null>(null)
const assigningRole = ref<RoleItem | null>(null)
const roles = ref<RoleItem[]>([])
const menus = ref<MenuAdminItem[]>([])
const departments = ref<DeptItem[]>([])
const apiResources = ref<ApiResourceItem[]>([])
const selectedAPIIDs = ref<number[]>([])
const grantedAPIIDs = ref<number[]>([])
const total = ref(0)
const treeRef = ref<InstanceType<typeof ElTree>>()
const apiTableRef = ref<TableInstance>()
const scopeForm = reactive({
  scopeType: 'SELF',
  deptIds: [] as number[],
})

const query = reactive({
  page: 1,
  pageSize: 10,
  keyword: '',
})

const form = reactive({
  roleName: '',
  roleCode: '',
  description: '',
  status: 1,
  sort: 0,
})

async function loadRoles() {
  loading.value = true
  try {
    const result = await fetchRoles({
      page: query.page,
      pageSize: query.pageSize,
      keyword: query.keyword,
    })
    roles.value = result.list
    total.value = result.total
  } finally {
    loading.value = false
  }
}

function openCreate() {
  editingId.value = null
  form.roleName = ''
  form.roleCode = ''
  form.description = ''
  form.status = 1
  form.sort = 0
  dialogVisible.value = true
}

function openEdit(row: RoleItem) {
  editingId.value = row.id
  form.roleName = row.roleName
  form.roleCode = row.roleCode
  form.description = row.description
  form.status = row.status
  form.sort = row.sort
  dialogVisible.value = true
}

async function submit() {
  saving.value = true
  try {
    if (editingId.value) {
      await updateRole(editingId.value, { ...form })
      ElMessage.success('角色已更新')
    } else {
      await createRole({ ...form })
      ElMessage.success('角色已创建')
    }
    dialogVisible.value = false
    await loadRoles()
  } finally {
    saving.value = false
  }
}

async function onDelete(row: RoleItem) {
  await ElMessageBox.confirm(`确认删除角色 ${row.roleName}？`, '删除确认', { type: 'warning' })
  await deleteRole(row.id)
  ElMessage.success('角色已删除')
  await loadRoles()
}

async function openAssign(row: RoleItem) {
  assigningRole.value = row
  menus.value = await fetchMenuTree()
  const checked = await fetchRoleResources(row.id)
  assignVisible.value = true
  await nextTick()
  treeRef.value?.setCheckedKeys(checked)
}

async function submitAssign() {
  if (!assigningRole.value) {
    return
  }
  saving.value = true
  try {
    const checked = (treeRef.value?.getCheckedKeys(false) as number[]) ?? []
    const half = (treeRef.value?.getHalfCheckedKeys() as number[]) ?? []
    await saveRoleResources(assigningRole.value.id, [...checked, ...half])
    ElMessage.success('授权已保存')
    assignVisible.value = false
  } finally {
    saving.value = false
  }
}

async function openScope(row: RoleItem) {
  assigningRole.value = row
  departments.value = await fetchDepartments()
  const result = await fetchRoleDataScope(row.id)
  scopeForm.scopeType = result.scopeType || 'SELF'
  scopeForm.deptIds = result.deptIds ?? []
  scopeVisible.value = true
}

async function submitScope() {
  if (!assigningRole.value) {
    return
  }
  saving.value = true
  try {
    await saveRoleDataScope(assigningRole.value.id, scopeForm.scopeType, scopeForm.deptIds)
    ElMessage.success('数据权限已保存')
    scopeVisible.value = false
  } finally {
    saving.value = false
  }
}

async function loadAllAPIs() {
  const first = await fetchApiResources({ page: 1, pageSize: 100 })
  const list = [...first.list]
  const pages = Math.ceil(first.total / 100)
  for (let page = 2; page <= pages; page += 1) {
    const next = await fetchApiResources({ page, pageSize: 100 })
    list.push(...next.list)
  }
  apiResources.value = list
}

async function openAPIs(row: RoleItem) {
  assigningRole.value = row
  await loadAllAPIs()
  grantedAPIIDs.value = await fetchRoleAPIs(row.id)
  selectedAPIIDs.value = [...grantedAPIIDs.value]
  apiVisible.value = true
}

async function syncAPISelection() {
  await nextTick()
  apiTableRef.value?.clearSelection()
  for (const item of apiResources.value) {
    if (grantedAPIIDs.value.includes(item.id)) {
      apiTableRef.value?.toggleRowSelection(item, true)
    }
  }
}

async function submitAPIs() {
  if (!assigningRole.value) {
    return
  }
  saving.value = true
  try {
    await saveRoleAPIs(assigningRole.value.id, selectedAPIIDs.value)
    ElMessage.success('API 授权已保存')
    apiVisible.value = false
  } finally {
    saving.value = false
  }
}

onMounted(loadRoles)
</script>

<template>
  <el-card>
    <template #header>
      <div class="toolbar">
        <span>角色管理</span>
        <el-button v-permission="'system:role:create'" type="primary" @click="openCreate">新增角色</el-button>
      </div>
    </template>

    <el-form inline>
      <el-form-item>
        <el-input v-model="query.keyword" placeholder="角色名称 / 编码" clearable @keyup.enter="loadRoles" />
      </el-form-item>
      <el-form-item>
        <el-button type="primary" @click="query.page = 1; loadRoles()">查询</el-button>
      </el-form-item>
    </el-form>

    <el-table v-loading="loading" :data="roles" stripe>
      <el-table-column prop="roleName" label="角色名称" min-width="140" />
      <el-table-column prop="roleCode" label="角色编码" min-width="140" />
      <el-table-column prop="description" label="描述" min-width="180" />
      <el-table-column label="状态" width="90">
          <template #default="{ row }">{{ statusLabel(row.status) }}</template>
      </el-table-column>
      <el-table-column prop="createdAt" label="创建时间" min-width="170" />
      <el-table-column label="操作" width="360" fixed="right">
        <template #default="{ row }">
          <el-button v-permission="'system:role:update'" link type="primary" @click="openEdit(row)">编辑</el-button>
          <el-button v-permission="'system:role:assign'" link type="primary" @click="openAssign(row)">授权</el-button>
          <el-button v-permission="'system:role:data-scope'" link type="primary" @click="openScope(row)">数据权限</el-button>
          <el-button v-permission="'system:role:assign-api'" link type="primary" @click="openAPIs(row)">API授权</el-button>
          <el-button v-permission="'system:role:delete'" link type="danger" @click="onDelete(row)">删除</el-button>
        </template>
      </el-table-column>
    </el-table>

    <div class="pager">
      <el-pagination
        v-model:current-page="query.page"
        layout="total, prev, pager, next"
        :total="total"
        @current-change="loadRoles"
      />
    </div>
  </el-card>

  <el-dialog v-model="dialogVisible" :title="editingId ? '编辑角色' : '新增角色'" width="480px" destroy-on-close>
    <el-form label-width="88px">
      <el-form-item label="角色名称">
        <el-input v-model="form.roleName" />
      </el-form-item>
      <el-form-item label="角色编码">
        <el-input v-model="form.roleCode" :disabled="form.roleCode === 'super_admin' && Boolean(editingId)" />
      </el-form-item>
      <el-form-item label="描述">
        <el-input v-model="form.description" type="textarea" />
      </el-form-item>
      <el-form-item label="排序">
        <el-input-number v-model="form.sort" :min="0" />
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

  <el-dialog v-model="assignVisible" title="角色授权" width="480px" destroy-on-close>
    <el-tree
      ref="treeRef"
      :data="menus"
      node-key="id"
      show-checkbox
      default-expand-all
      :props="{ label: 'name', children: 'children' }"
    />
    <template #footer>
      <el-button @click="assignVisible = false">取消</el-button>
      <el-button type="primary" :loading="saving" @click="submitAssign">保存</el-button>
    </template>
  </el-dialog>

  <el-dialog v-model="scopeVisible" title="数据权限" width="480px" destroy-on-close>
    <el-form label-width="96px">
      <el-form-item label="权限范围">
        <el-select v-model="scopeForm.scopeType" style="width: 100%">
          <el-option label="全部数据" value="ALL" />
          <el-option label="本部门" value="DEPT" />
          <el-option label="本部门及下级" value="DEPT_CHILD" />
          <el-option label="仅本人" value="SELF" />
          <el-option label="自定义部门" value="CUSTOM" />
        </el-select>
      </el-form-item>
      <el-form-item v-if="scopeForm.scopeType === 'CUSTOM'" label="部门">
        <el-select v-model="scopeForm.deptIds" multiple style="width: 100%">
          <el-option v-for="item in departments" :key="item.id" :label="item.deptName" :value="item.id" />
        </el-select>
      </el-form-item>
    </el-form>
    <template #footer>
      <el-button @click="scopeVisible = false">取消</el-button>
      <el-button type="primary" :loading="saving" @click="submitScope">保存</el-button>
    </template>
  </el-dialog>

  <el-dialog v-model="apiVisible" title="API 授权" width="720px" destroy-on-close @opened="syncAPISelection">
    <el-table
      ref="apiTableRef"
      :data="apiResources"
      row-key="id"
      max-height="420"
      @selection-change="(rows: ApiResourceItem[]) => { selectedAPIIDs = rows.map((item) => item.id) }"
    >
      <el-table-column type="selection" width="48" :reserve-selection="false" />
      <el-table-column prop="apiName" label="名称" min-width="140" />
      <el-table-column prop="httpMethod" label="方法" width="80" />
      <el-table-column prop="apiPath" label="路径" min-width="240" />
    </el-table>
    <template #footer>
      <el-button @click="apiVisible = false">取消</el-button>
      <el-button type="primary" :loading="saving" @click="submitAPIs">保存</el-button>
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
