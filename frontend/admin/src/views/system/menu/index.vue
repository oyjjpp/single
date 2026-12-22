<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { createMenu, deleteMenu, fetchMenuTree, updateMenu, type MenuAdminItem } from '@/api/system'
import { useStatusDict } from '@/composables/useDict'

const { statusLabel } = useStatusDict()
const loading = ref(false)
const saving = ref(false)
const dialogVisible = ref(false)
const editingId = ref<number | null>(null)
const menus = ref<MenuAdminItem[]>([])

const form = reactive({
  parentId: 0,
  menuName: '',
  menuType: 2 as 1 | 2 | 3,
  routeName: '',
  routePath: '',
  component: '',
  permission: '',
  icon: '',
  sort: 0,
  visible: true,
  status: 1,
  keepAlive: false,
  external: false,
})

const parentOptions = computed(() => {
  const options: Array<{ id: number; name: string }> = [{ id: 0, name: '根目录' }]
  const walk = (items: MenuAdminItem[], prefix = '') => {
    for (const item of items) {
      if (item.type !== 3) {
        options.push({ id: item.id, name: `${prefix}${item.name}` })
        if (item.children?.length) {
          walk(item.children, `${prefix}${item.name} / `)
        }
      }
    }
  }
  walk(menus.value)
  return options.filter((item) => item.id !== editingId.value)
})

async function loadMenus() {
  loading.value = true
  try {
    menus.value = await fetchMenuTree()
  } finally {
    loading.value = false
  }
}

function resetForm(parentId = 0) {
  form.parentId = parentId
  form.menuName = ''
  form.menuType = 2
  form.routeName = ''
  form.routePath = ''
  form.component = ''
  form.permission = ''
  form.icon = ''
  form.sort = 0
  form.visible = true
  form.status = 1
  form.keepAlive = false
  form.external = false
}

function openCreate(parentId = 0) {
  editingId.value = null
  resetForm(parentId)
  dialogVisible.value = true
}

function openEdit(row: MenuAdminItem) {
  editingId.value = row.id
  form.parentId = row.parentId
  form.menuName = row.name
  form.menuType = row.type
  form.routeName = row.routeName
  form.routePath = row.path
  form.component = row.component
  form.permission = row.permission
  form.icon = row.icon
  form.sort = row.sort
  form.visible = row.visible
  form.status = row.status
  form.keepAlive = row.keepAlive
  form.external = row.external
  dialogVisible.value = true
}

async function submit() {
  saving.value = true
  try {
    const payload = { ...form }
    if (editingId.value) {
      await updateMenu(editingId.value, payload)
      ElMessage.success('菜单已更新')
    } else {
      await createMenu(payload)
      ElMessage.success('菜单已创建')
    }
    dialogVisible.value = false
    await loadMenus()
  } finally {
    saving.value = false
  }
}

async function onDelete(row: MenuAdminItem) {
  await ElMessageBox.confirm(`确认删除菜单 ${row.name}？`, '删除确认', { type: 'warning' })
  await deleteMenu(row.id)
  ElMessage.success('菜单已删除')
  await loadMenus()
}

function typeLabel(type: number) {
  return type === 1 ? '目录' : type === 2 ? '菜单' : '按钮'
}

onMounted(loadMenus)
</script>

<template>
  <el-card>
    <template #header>
      <div class="toolbar">
        <span>菜单管理</span>
        <el-button v-permission="'system:menu:create'" type="primary" @click="openCreate()">新增菜单</el-button>
      </div>
    </template>

    <el-table v-loading="loading" :data="menus" row-key="id" default-expand-all stripe>
      <el-table-column prop="name" label="名称" min-width="180" />
      <el-table-column label="类型" width="90">
        <template #default="{ row }">{{ typeLabel(row.type) }}</template>
      </el-table-column>
      <el-table-column prop="path" label="路由" min-width="140" />
      <el-table-column prop="permission" label="权限编码" min-width="160" />
      <el-table-column prop="sort" label="排序" width="80" />
      <el-table-column label="状态" width="80">
        <template #default="{ row }">{{ statusLabel(row.status) }}</template>
      </el-table-column>
      <el-table-column label="操作" width="220" fixed="right">
        <template #default="{ row }">
          <el-button v-permission="'system:menu:create'" link type="primary" @click="openCreate(row.id)">新增</el-button>
          <el-button v-permission="'system:menu:update'" link type="primary" @click="openEdit(row)">编辑</el-button>
          <el-button v-permission="'system:menu:delete'" link type="danger" @click="onDelete(row)">删除</el-button>
        </template>
      </el-table-column>
    </el-table>
  </el-card>

  <el-dialog v-model="dialogVisible" :title="editingId ? '编辑菜单' : '新增菜单'" width="560px">
    <el-form label-width="96px">
      <el-form-item label="上级菜单">
        <el-select v-model="form.parentId" style="width: 100%">
          <el-option v-for="item in parentOptions" :key="item.id" :label="item.name" :value="item.id" />
        </el-select>
      </el-form-item>
      <el-form-item label="菜单类型">
        <el-radio-group v-model="form.menuType">
          <el-radio :value="1">目录</el-radio>
          <el-radio :value="2">菜单</el-radio>
          <el-radio :value="3">按钮</el-radio>
        </el-radio-group>
      </el-form-item>
      <el-form-item label="菜单名称">
        <el-input v-model="form.menuName" />
      </el-form-item>
      <el-form-item v-if="form.menuType !== 3" label="路由路径">
        <el-input v-model="form.routePath" />
      </el-form-item>
      <el-form-item v-if="form.menuType === 2" label="路由名称">
        <el-input v-model="form.routeName" />
      </el-form-item>
      <el-form-item v-if="form.menuType === 2" label="组件标识">
        <el-input v-model="form.component" placeholder="例如 system/user/index" />
      </el-form-item>
      <el-form-item label="权限编码">
        <el-input v-model="form.permission" placeholder="例如 system:user:list" />
      </el-form-item>
      <el-form-item v-if="form.menuType !== 3" label="图标">
        <el-input v-model="form.icon" />
      </el-form-item>
      <el-form-item label="排序">
        <el-input-number v-model="form.sort" :min="0" />
      </el-form-item>
      <el-form-item label="显示">
        <el-switch v-model="form.visible" />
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
