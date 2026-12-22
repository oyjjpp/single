<script setup lang="ts">
import { onMounted, onUnmounted, ref } from 'vue'
import { fetchMonitor, type MonitorSnapshot } from '@/api/system'

const loading = ref(false)
const snapshot = ref<MonitorSnapshot | null>(null)
let timer = 0

async function loadSnapshot() {
  loading.value = true
  try {
    snapshot.value = await fetchMonitor()
  } finally {
    loading.value = false
  }
}

function formatRate(value: number) {
  return `${(value * 100).toFixed(2)}%`
}

function formatUptime(seconds: number) {
  const hours = Math.floor(seconds / 3600)
  const minutes = Math.floor((seconds % 3600) / 60)
  return `${hours} 小时 ${minutes} 分`
}

onMounted(() => {
  void loadSnapshot()
  timer = window.setInterval(() => {
    void loadSnapshot()
  }, 5000)
})

onUnmounted(() => {
  window.clearInterval(timer)
})
</script>

<template>
  <div v-loading="loading" class="monitor">
    <el-card>
      <template #header>
        <div class="toolbar">
          <span>运行监控</span>
          <el-button @click="loadSnapshot">刷新</el-button>
        </div>
      </template>
      <div v-if="snapshot" class="cards">
        <article>
          <span>请求量</span>
          <strong>{{ snapshot.requestTotal }}</strong>
        </article>
        <article>
          <span>错误数</span>
          <strong>{{ snapshot.errorTotal }}</strong>
        </article>
        <article>
          <span>错误率</span>
          <strong>{{ formatRate(snapshot.errorRate) }}</strong>
        </article>
        <article>
          <span>平均延迟</span>
          <strong>{{ snapshot.avgLatencyMs.toFixed(1) }} ms</strong>
        </article>
        <article>
          <span>P95 延迟</span>
          <strong>{{ snapshot.p95LatencyMs.toFixed(1) }} ms</strong>
        </article>
        <article>
          <span>运行时长</span>
          <strong>{{ formatUptime(snapshot.uptimeSeconds) }}</strong>
        </article>
      </div>
    </el-card>

    <el-card v-if="snapshot">
      <template #header>依赖状态</template>
      <el-descriptions :column="2" border>
        <el-descriptions-item label="数据库">
          {{ snapshot.database.ok ? '正常' : '异常' }} · {{ snapshot.database.latencyMs }} ms
        </el-descriptions-item>
        <el-descriptions-item label="缓存">
          {{ snapshot.cache.ok ? '正常' : '异常' }} · {{ snapshot.cache.latencyMs }} ms
        </el-descriptions-item>
        <el-descriptions-item label="Goroutine">{{ snapshot.goroutines }}</el-descriptions-item>
        <el-descriptions-item label="数据库说明">{{ snapshot.database.message }}</el-descriptions-item>
      </el-descriptions>
    </el-card>
  </div>
</template>

<style scoped>
.monitor {
  display: grid;
  gap: 16px;
}

.toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.cards {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 12px;
}

.cards article {
  padding: 16px;
  border: 1px solid var(--app-border);
  border-radius: 14px;
  background: var(--app-card-bg);
}

.cards span {
  color: var(--app-muted);
  font-size: 13px;
}

.cards strong {
  display: block;
  margin-top: 8px;
  font-size: 22px;
}

@media (max-width: 900px) {
  .cards {
    grid-template-columns: 1fr 1fr;
  }
}
</style>
