<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { fetchOpenAPI } from '@/api/system'

interface PathItem {
  method: string
  path: string
  summary: string
}

const loading = ref(false)
const document = ref<Record<string, unknown> | null>(null)

const rows = computed<PathItem[]>(() => {
  const paths = (document.value?.paths || {}) as Record<string, Record<string, { summary?: string }>>
  const list: PathItem[] = []
  for (const [path, methods] of Object.entries(paths)) {
    for (const [method, op] of Object.entries(methods)) {
      list.push({
        method: method.toUpperCase(),
        path,
        summary: op.summary || '',
      })
    }
  }
  return list.sort((a, b) => a.path.localeCompare(b.path) || a.method.localeCompare(b.method))
})

async function loadDoc() {
  loading.value = true
  try {
    document.value = await fetchOpenAPI()
  } finally {
    loading.value = false
  }
}

function download() {
  if (!document.value) {
    return
  }
  const blob = new Blob([JSON.stringify(document.value, null, 2)], { type: 'application/json' })
  const url = URL.createObjectURL(blob)
  const link = window.document.createElement('a')
  link.href = url
  link.download = 'openapi.json'
  link.click()
  URL.revokeObjectURL(url)
}

onMounted(loadDoc)
</script>

<template>
  <el-card v-loading="loading">
    <template #header>
      <div class="toolbar">
        <span>接口文档</span>
        <el-button type="primary" @click="download">下载 OpenAPI</el-button>
      </div>
    </template>
    <p class="lead">当前文档覆盖登录鉴权、系统管理和本批新增的底座接口。</p>
    <el-table :data="rows" stripe>
      <el-table-column prop="method" label="方法" width="100" />
      <el-table-column prop="path" label="路径" min-width="260" />
      <el-table-column prop="summary" label="说明" min-width="220" />
    </el-table>
  </el-card>
</template>

<style scoped>
.toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.lead {
  margin: 0 0 16px;
  color: var(--app-muted);
}
</style>
