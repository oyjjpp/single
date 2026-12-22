<template>
  <el-result icon="warning" title="页面不存在" sub-title="请检查访问地址，或从左侧菜单重新进入。">
    <template #extra>
      <el-button type="primary" @click="$router.push('/dashboard')">返回工作台</el-button>
    </template>
  </el-result>
</template>
