<template>
  <div class="qd-page">
    <div class="qd-page-head">
      <div>
        <h2>LXC 容器</h2>
        <p>系统级容器管理，仅在支持的主机平台显示</p>
      </div>
      <div class="head-actions" v-if="compatible">
        <el-button size="small" @click="load" :loading="loading"><el-icon><Refresh /></el-icon>刷新</el-button>
      </div>
    </div>

    <ModuleNotice
      v-if="!compatible"
      title="当前平台不支持 LXC"
      desc="面板运行在受限容器环境中，无法创建系统级 LXC 容器，因此不显示该模块入口。"
      type="error"
    />

    <ModuleNotice
      v-else-if="!installed"
      title="LXC 未安装"
      desc="LXC 属于选装组件。安装后可在本页管理系统级容器。"
      type="info"
      action-text="前往应用市场"
      @action="$router.push('/apps')"
    />

    <div v-else class="qd-card">
      <div class="qd-card-title">
        <h3>容器列表</h3>
        <span class="sub">{{ items.length }} 个</span>
      </div>
      <el-table :data="items" size="small" empty-text="暂无 LXC 容器">
        <el-table-column prop="name" label="名称" min-width="180" />
        <el-table-column label="状态" width="120">
          <template #default="{ row }">
            <el-tag size="small" :type="row.state === 'running' ? 'success' : 'info'">{{ row.state }}</el-tag>
          </template>
        </el-table-column>
      </el-table>
    </div>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { Refresh } from '@element-plus/icons-vue'
import { api } from '@/api'
import ModuleNotice from '@/components/ModuleNotice.vue'

const compatible = ref(true)
const installed = ref(false)
const loading = ref(false)
const items = ref<any[]>([])

async function load() {
  loading.value = true
  try {
    const res = await api.lxcList()
    compatible.value = res.compatible
    installed.value = res.installed
    items.value = res.items || []
  } finally {
    loading.value = false
  }
}

onMounted(load)
</script>

<style scoped lang="scss">
.head-actions {
  display: flex;
  gap: 10px;
}
</style>
