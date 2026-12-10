<template>
  <div class="qd-page">
    <div class="qd-page-head">
      <div>
        <h2>活动记录</h2>
        <p>记录写操作与登录行为，最多保留 500 条</p>
      </div>
      <div class="head-actions">
        <el-select v-model="methodFilter" size="small" style="width: 120px">
          <el-option label="全部方法" value="all" />
          <el-option label="POST" value="POST" />
          <el-option label="PUT" value="PUT" />
          <el-option label="DELETE" value="DELETE" />
        </el-select>
        <el-button size="small" @click="load" :loading="loading">
          <el-icon><Refresh /></el-icon>刷新
        </el-button>
      </div>
    </div>

    <div class="qd-card table-card">
      <div class="summary">
        <span>共 {{ items.length }} 条</span>
        <span class="qd-dim">失败 {{ failedCount }} 条</span>
        <el-input v-model="keyword" size="small" placeholder="搜索路径或用户" clearable style="width: 220px" />
      </div>
      <el-table :data="filtered" size="small" empty-text="暂无记录">
        <el-table-column label="时间" width="170">
          <template #default="{ row }">{{ fmtTime(row.time) }}</template>
        </el-table-column>
        <el-table-column label="用户" width="120">
          <template #default="{ row }">{{ row.user || '-' }}</template>
        </el-table-column>
        <el-table-column label="方法" width="92">
          <template #default="{ row }">
            <el-tag size="small" :type="methodType(row.method)">{{ row.method }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="path" label="路径" min-width="240" class-name="qd-mono" />
        <el-table-column label="状态" width="96">
          <template #default="{ row }">
            <span :class="row.status < 400 ? 'ok-text' : 'err-text'">{{ row.status }}</span>
          </template>
        </el-table-column>
        <el-table-column prop="ip" label="IP" width="140" class-name="qd-mono" />
      </el-table>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { Refresh } from '@element-plus/icons-vue'
import { api } from '@/api'
import { fmtTime } from '@/utils/format'

const items = ref<any[]>([])
const loading = ref(false)
const keyword = ref('')
const methodFilter = ref('all')

const failedCount = computed(() => items.value.filter((i) => i.status >= 400).length)

const filtered = computed(() => {
  const kw = keyword.value.trim().toLowerCase()
  return items.value.filter((i) => {
    if (methodFilter.value !== 'all' && i.method !== methodFilter.value) return false
    if (kw && !`${i.path} ${i.user}`.toLowerCase().includes(kw)) return false
    return true
  })
})

function methodType(method: string) {
  if (method === 'DELETE') return 'danger'
  if (method === 'PUT') return 'warning'
  return 'primary'
}

async function load() {
  loading.value = true
  try {
    const res = await api.audit(500)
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

.table-card {
  padding: 0;
  overflow: hidden;
}

.summary {
  display: flex;
  align-items: center;
  gap: 16px;
  padding: 12px 16px;
  border-bottom: 1px solid var(--qd-border);
  font-size: 12.5px;
}

.table-card :deep(.el-table) {
  padding: 0 8px;
}

.ok-text {
  color: var(--qd-success);
  font-family: 'JetBrains Mono', monospace;
}

.err-text {
  color: var(--qd-danger);
  font-family: 'JetBrains Mono', monospace;
}
</style>
