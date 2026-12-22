<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  createDictData,
  createDictType,
  deleteDictData,
  deleteDictType,
  fetchDictData,
  fetchDictTypes,
  updateDictData,
  updateDictType,
  type DictDataItem,
  type DictTypeItem,
} from '@/api/system'
import { useStatusDict } from '@/composables/useDict'

const { statusLabel } = useStatusDict()
const typeLoading = ref(false)
const dataLoading = ref(false)
const typeSaving = ref(false)
const dataSaving = ref(false)
const typeDialogVisible = ref(false)
const dataDialogVisible = ref(false)
const editingTypeId = ref<number | null>(null)
const editingDataId = ref<number | null>(null)
const types = ref<DictTypeItem[]>([])
const items = ref<DictDataItem[]>([])
const selectedType = ref<DictTypeItem | null>(null)
const total = ref(0)

const query = reactive({
  page: 1,
  pageSize: 10,
  keyword: '',
})

const typeForm = reactive({
  dictName: '',
  dictType: '',
  status: 1,
  remark: '',
})

const dataForm = reactive({
  dictLabel: '',
  dictValue: '',
  sort: 0,
  status: 1,
  remark: '',
})

async function loadTypes() {
  typeLoading.value = true
  try {
    const result = await fetchDictTypes({
      page: query.page,
      pageSize: query.pageSize,
      keyword: query.keyword,
    })
    types.value = result.list
    total.value = result.total
    if (selectedType.value) {
      const current = types.value.find((item) => item.id === selectedType.value?.id)
      selectedType.value = current ?? types.value[0] ?? null
    } else {
      selectedType.value = types.value[0] ?? null
    }
    await loadItems()
  } finally {
    typeLoading.value = false
  }
}

async function loadItems() {
  if (!selectedType.value) {
    items.value = []
    return
  }
  dataLoading.value = true
  try {
    items.value = await fetchDictData(selectedType.value.id)
  } finally {
    dataLoading.value = false
  }
}

function onSelectType(row: DictTypeItem) {
  selectedType.value = row
  void loadItems()
}

function openCreateType() {
  editingTypeId.value = null
  typeForm.dictName = ''
  typeForm.dictType = ''
  typeForm.status = 1
  typeForm.remark = ''
  typeDialogVisible.value = true
}

function openEditType(row: DictTypeItem) {
  editingTypeId.value = row.id
  typeForm.dictName = row.dictName
  typeForm.dictType = row.dictType
  typeForm.status = row.status
  typeForm.remark = row.remark
  typeDialogVisible.value = true
}

async function submitType() {
  typeSaving.value = true
  try {
    if (editingTypeId.value) {
      await updateDictType(editingTypeId.value, { ...typeForm })
      ElMessage.success('字典类型已更新')
    } else {
      await createDictType({ ...typeForm })
      ElMessage.success('字典类型已创建')
    }
    typeDialogVisible.value = false
    await loadTypes()
  } finally {
    typeSaving.value = false
  }
}

async function onDeleteType(row: DictTypeItem) {
  await ElMessageBox.confirm(`确认删除字典类型 ${row.dictName}？`, '删除确认', { type: 'warning' })
  await deleteDictType(row.id)
  ElMessage.success('字典类型已删除')
  if (selectedType.value?.id === row.id) {
    selectedType.value = null
  }
  await loadTypes()
}

function openCreateData() {
  if (!selectedType.value) {
    ElMessage.warning('请先选择字典类型')
    return
  }
  editingDataId.value = null
  dataForm.dictLabel = ''
  dataForm.dictValue = ''
  dataForm.sort = 0
  dataForm.status = 1
  dataForm.remark = ''
  dataDialogVisible.value = true
}

function openEditData(row: DictDataItem) {
  editingDataId.value = row.id
  dataForm.dictLabel = row.dictLabel
  dataForm.dictValue = row.dictValue
  dataForm.sort = row.sort
  dataForm.status = row.status
  dataForm.remark = row.remark
  dataDialogVisible.value = true
}

async function submitData() {
  if (!selectedType.value) {
    return
  }
  dataSaving.value = true
  try {
    const payload = { ...dataForm, dictType: selectedType.value.dictType }
    if (editingDataId.value) {
      await updateDictData(editingDataId.value, payload)
      ElMessage.success('字典数据已更新')
    } else {
      await createDictData(payload)
      ElMessage.success('字典数据已创建')
    }
    dataDialogVisible.value = false
    await loadItems()
  } finally {
    dataSaving.value = false
  }
}

async function onDeleteData(row: DictDataItem) {
  await ElMessageBox.confirm(`确认删除字典项 ${row.dictLabel}？`, '删除确认', { type: 'warning' })
  await deleteDictData(row.id)
  ElMessage.success('字典数据已删除')
  await loadItems()
}

onMounted(loadTypes)
</script>

<template>
  <div class="dict-page">
    <el-card class="type-card">
      <template #header>
        <div class="toolbar">
          <span>字典类型</span>
          <el-button v-permission="'system:dict:create'" type="primary" @click="openCreateType">新增类型</el-button>
        </div>
      </template>

      <el-form inline>
        <el-form-item>
          <el-input v-model="query.keyword" placeholder="名称 / 类型编码" clearable @keyup.enter="loadTypes" />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="query.page = 1; loadTypes()">查询</el-button>
        </el-form-item>
      </el-form>

      <el-table
        v-loading="typeLoading"
        :data="types"
        stripe
        highlight-current-row
        @row-click="onSelectType"
      >
        <el-table-column prop="dictName" label="名称" min-width="120" />
        <el-table-column prop="dictType" label="类型编码" min-width="140" />
        <el-table-column label="状态" width="80">
          <template #default="{ row }">{{ statusLabel(row.status) }}</template>
        </el-table-column>
        <el-table-column label="操作" width="140" fixed="right">
          <template #default="{ row }">
            <el-button v-permission="'system:dict:update'" link type="primary" @click.stop="openEditType(row)">编辑</el-button>
            <el-button v-permission="'system:dict:delete'" link type="danger" @click.stop="onDeleteType(row)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>

      <div class="pager">
        <el-pagination
          v-model:current-page="query.page"
          layout="total, prev, pager, next"
          :total="total"
          @current-change="loadTypes"
        />
      </div>
    </el-card>

    <el-card class="data-card">
      <template #header>
        <div class="toolbar">
          <span>{{ selectedType ? `字典数据：${selectedType.dictName}` : '字典数据' }}</span>
          <el-button v-permission="'system:dict:create'" type="primary" @click="openCreateData">新增数据</el-button>
        </div>
      </template>

      <el-table v-loading="dataLoading" :data="items" stripe>
        <el-table-column prop="dictLabel" label="标签" min-width="120" />
        <el-table-column prop="dictValue" label="值" min-width="100" />
        <el-table-column prop="sort" label="排序" width="80" />
        <el-table-column label="状态" width="80">
          <template #default="{ row }">{{ statusLabel(row.status) }}</template>
        </el-table-column>
        <el-table-column label="操作" width="140" fixed="right">
          <template #default="{ row }">
            <el-button v-permission="'system:dict:update'" link type="primary" @click="openEditData(row)">编辑</el-button>
            <el-button v-permission="'system:dict:delete'" link type="danger" @click="onDeleteData(row)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>
  </div>

  <el-dialog v-model="typeDialogVisible" :title="editingTypeId ? '编辑字典类型' : '新增字典类型'" width="520px" destroy-on-close>
    <el-form label-width="96px">
      <el-form-item label="名称">
        <el-input v-model="typeForm.dictName" />
      </el-form-item>
      <el-form-item label="类型编码">
        <el-input v-model="typeForm.dictType" />
      </el-form-item>
      <el-form-item label="备注">
        <el-input v-model="typeForm.remark" />
      </el-form-item>
      <el-form-item label="状态">
        <el-switch v-model="typeForm.status" :active-value="1" :inactive-value="0" />
      </el-form-item>
    </el-form>
    <template #footer>
      <el-button @click="typeDialogVisible = false">取消</el-button>
      <el-button type="primary" :loading="typeSaving" @click="submitType">保存</el-button>
    </template>
  </el-dialog>

  <el-dialog v-model="dataDialogVisible" :title="editingDataId ? '编辑字典数据' : '新增字典数据'" width="520px" destroy-on-close>
    <el-form label-width="96px">
      <el-form-item label="标签">
        <el-input v-model="dataForm.dictLabel" />
      </el-form-item>
      <el-form-item label="值">
        <el-input v-model="dataForm.dictValue" />
      </el-form-item>
      <el-form-item label="排序">
        <el-input-number v-model="dataForm.sort" :min="0" />
      </el-form-item>
      <el-form-item label="备注">
        <el-input v-model="dataForm.remark" />
      </el-form-item>
      <el-form-item label="状态">
        <el-switch v-model="dataForm.status" :active-value="1" :inactive-value="0" />
      </el-form-item>
    </el-form>
    <template #footer>
      <el-button @click="dataDialogVisible = false">取消</el-button>
      <el-button type="primary" :loading="dataSaving" @click="submitData">保存</el-button>
    </template>
  </el-dialog>
</template>

<style scoped>
.dict-page {
  display: grid;
  grid-template-columns: minmax(360px, 1fr) minmax(360px, 1.2fr);
  gap: 16px;
}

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

@media (max-width: 1100px) {
  .dict-page {
    grid-template-columns: 1fr;
  }
}
</style>
