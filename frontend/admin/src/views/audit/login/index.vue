<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { fetchLoginLogs, type LoginLogItem } from '@/api/system'

const loading = ref(false)
const rows = ref<LoginLogItem[]>([])
const total = ref(0)

const query = reactive({
  page: 1,
  pageSize: 10,
  keyword: '',
  success: '' as number | '',
})

async function loadRows() {
  loading.value = true
  try {
    const result = await fetchLoginLogs({
      page: query.page,
      pageSize: query.pageSize,
      keyword: query.keyword,
      success: query.success === '' ? undefined : query.success,
    })
    rows.value = result.list
    total.value = result.total
  } finally {
    loading.value = false
  }
}

onMounted(loadRows)
</script>

<template>
  <el-card>
    <template #header>
      <span>登录日志</span>
    </template>

    <el-form inline>
      <el-form-item>
        <el-input v-model="query.keyword" placeholder="用户 / IP / 失败原因" clearable @keyup.enter="loadRows" />
      </el-form-item>
      <el-form-item>
        <el-select v-model="query.success" placeholder="结果" clearable style="width: 120px">
          <el-option label="成功" :value="1" />
          <el-option label="失败" :value="0" />
        </el-select>
      </el-form-item>
      <el-form-item>
        <el-button type="primary" @click="query.page = 1; loadRows()">查询</el-button>
      </el-form-item>
    </el-form>

    <el-table v-loading="loading" :data="rows" stripe>
      <el-table-column prop="username" label="用户" width="120" />
      <el-table-column label="结果" width="80">
        <template #default="{ row }">{{ row.success ? '成功' : '失败' }}</template>
      </el-table-column>
      <el-table-column prop="ip" label="IP" width="140" />
      <el-table-column prop="failReason" label="失败原因" min-width="160" show-overflow-tooltip />
      <el-table-column prop="userAgent" label="User-Agent" min-width="220" show-overflow-tooltip />
      <el-table-column prop="createdAt" label="时间" min-width="170" />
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
</template>

<style scoped>
.pager {
  display: flex;
  margin-top: 16px;
  justify-content: flex-end;
}
</style>
