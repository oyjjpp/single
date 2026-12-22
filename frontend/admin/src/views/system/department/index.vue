<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  createDepartment,
  deleteDepartment,
  fetchDepartmentTree,
  updateDepartment,
  type DeptItem,
} from '@/api/system'
import { useStatusDict } from '@/composables/useDict'

const { statusLabel } = useStatusDict()
const loading = ref(false)
const saving = ref(false)
const dialogVisible = ref(false)
const editingId = ref<number | null>(null)
const departments = ref<DeptItem[]>([])

const form = reactive({
  parentId: 0,
  deptName: '',
  leaderUserId: 0,
  sort: 0,
  status: 1,
})

const parentOptions = computed(() => {
  const options: Array<{ id: number; name: string }> = [{ id: 0, name: '根部门' }]
  const walk = (items: DeptItem[], prefix = '') => {
    for (const item of items) {
      if (item.id !== editingId.value) {
        options.push({ id: item.id, name: `${prefix}${item.deptName}` })
      }
      if (item.children?.length) {
        walk(item.children, `${prefix}${item.deptName} / `)
      }
    }
  }
  walk(departments.value)
  return options
})

async function loadDepartments() {
  loading.value = true
  try {
    departments.value = await fetchDepartmentTree()
  } finally {
    loading.value = false
  }
}

function resetForm(parentId = 0) {
  form.parentId = parentId
  form.deptName = ''
  form.leaderUserId = 0
  form.sort = 0
  form.status = 1
}

function openCreate(parentId = 0) {
  editingId.value = null
  resetForm(parentId)
  dialogVisible.value = true
}

function openEdit(row: DeptItem) {
  editingId.value = row.id
  form.parentId = row.parentId
  form.deptName = row.deptName
  form.leaderUserId = row.leaderUserId ?? 0
  form.sort = row.sort ?? 0
  form.status = row.status ?? 1
  dialogVisible.value = true
}

async function submit() {
  saving.value = true
  try {
    const payload = { ...form }
    if (editingId.value) {
      await updateDepartment(editingId.value, payload)
      ElMessage.success('部门已更新')
    } else {
      await createDepartment(payload)
      ElMessage.success('部门已创建')
    }
    dialogVisible.value = false
    await loadDepartments()
  } finally {
    saving.value = false
  }
}

async function onDelete(row: DeptItem) {
  await ElMessageBox.confirm(`确认删除部门 ${row.deptName}？`, '删除确认', { type: 'warning' })
  await deleteDepartment(row.id)
  ElMessage.success('部门已删除')
  await loadDepartments()
}

onMounted(loadDepartments)
</script>

<template>
  <el-card>
    <template #header>
      <div class="toolbar">
        <span>部门管理</span>
        <el-button v-permission="'system:dept:create'" type="primary" @click="openCreate()">新增部门</el-button>
      </div>
    </template>

    <el-table v-loading="loading" :data="departments" row-key="id" default-expand-all stripe>
      <el-table-column prop="deptName" label="部门名称" min-width="200" />
      <el-table-column prop="sort" label="排序" width="80" />
      <el-table-column label="状态" width="90">
        <template #default="{ row }">{{ statusLabel(row.status) }}</template>
      </el-table-column>
      <el-table-column label="操作" width="220" fixed="right">
        <template #default="{ row }">
          <el-button v-permission="'system:dept:create'" link type="primary" @click="openCreate(row.id)">新增</el-button>
          <el-button v-permission="'system:dept:update'" link type="primary" @click="openEdit(row)">编辑</el-button>
          <el-button v-permission="'system:dept:delete'" link type="danger" @click="onDelete(row)">删除</el-button>
        </template>
      </el-table-column>
    </el-table>
  </el-card>

  <el-dialog v-model="dialogVisible" :title="editingId ? '编辑部门' : '新增部门'" width="480px" destroy-on-close>
    <el-form label-width="88px">
      <el-form-item label="上级部门">
        <el-select v-model="form.parentId" style="width: 100%">
          <el-option v-for="item in parentOptions" :key="item.id" :label="item.name" :value="item.id" />
        </el-select>
      </el-form-item>
      <el-form-item label="部门名称">
        <el-input v-model="form.deptName" />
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
</template>

<style scoped>
.toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
}
</style>
