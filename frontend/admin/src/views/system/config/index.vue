<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  createConfig,
  deleteConfig,
  fetchConfigs,
  updateConfig,
  type ConfigItem,
} from '@/api/system'

const loading = ref(false)
const saving = ref(false)
const dialogVisible = ref(false)
const editingId = ref<number | null>(null)
const rows = ref<ConfigItem[]>([])
const total = ref(0)

const query = reactive({
  page: 1,
  pageSize: 10,
  keyword: '',
})

const form = reactive({
  configName: '',
  configKey: '',
  configValue: '',
  remark: '',
})

async function loadRows() {
  loading.value = true
  try {
    const result = await fetchConfigs({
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
  form.configName = ''
  form.configKey = ''
  form.configValue = ''
  form.remark = ''
  dialogVisible.value = true
}

function openEdit(row: ConfigItem) {
  editingId.value = row.id
  form.configName = row.configName
  form.configKey = row.configKey
  form.configValue = row.configValue
  form.remark = row.remark
  dialogVisible.value = true
}

async function submit() {
  saving.value = true
  try {
    if (editingId.value) {
      await updateConfig(editingId.value, { ...form })
      ElMessage.success('系统参数已更新')
    } else {
      await createConfig({ ...form })
      ElMessage.success('系统参数已创建')
    }
    dialogVisible.value = false
    await loadRows()
  } finally {
    saving.value = false
  }
}

async function onDelete(row: ConfigItem) {
  await ElMessageBox.confirm(`确认删除参数 ${row.configName}？`, '删除确认', { type: 'warning' })
  await deleteConfig(row.id)
  ElMessage.success('系统参数已删除')
  await loadRows()
}

onMounted(loadRows)
</script>

<template>
  <el-card>
    <template #header>
      <div class="toolbar">
        <span>系统参数</span>
        <el-button v-permission="'system:config:create'" type="primary" @click="openCreate">新增参数</el-button>
      </div>
    </template>

    <el-form inline>
      <el-form-item>
        <el-input v-model="query.keyword" placeholder="名称 / 参数键" clearable @keyup.enter="loadRows" />
      </el-form-item>
      <el-form-item>
        <el-button type="primary" @click="query.page = 1; loadRows()">查询</el-button>
      </el-form-item>
    </el-form>

    <el-table v-loading="loading" :data="rows" stripe>
      <el-table-column prop="configName" label="名称" min-width="140" />
      <el-table-column prop="configKey" label="参数键" min-width="160" />
      <el-table-column prop="configValue" label="参数值" min-width="180" show-overflow-tooltip />
      <el-table-column prop="remark" label="备注" min-width="160" show-overflow-tooltip />
      <el-table-column prop="createdAt" label="创建时间" min-width="170" />
      <el-table-column label="操作" width="160" fixed="right">
        <template #default="{ row }">
          <el-button v-permission="'system:config:update'" link type="primary" @click="openEdit(row)">编辑</el-button>
          <el-button v-permission="'system:config:delete'" link type="danger" @click="onDelete(row)">删除</el-button>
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

  <el-dialog v-model="dialogVisible" :title="editingId ? '编辑参数' : '新增参数'" width="560px" destroy-on-close>
    <el-form label-width="96px">
      <el-form-item label="名称">
        <el-input v-model="form.configName" />
      </el-form-item>
      <el-form-item label="参数键">
        <el-input v-model="form.configKey" />
      </el-form-item>
      <el-form-item label="参数值">
        <el-input v-model="form.configValue" type="textarea" :rows="3" />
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
