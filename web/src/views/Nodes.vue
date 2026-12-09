<template>
  <div class="qd-page">
    <div class="qd-page-head">
      <div>
        <h2>数据中心</h2>
        <p>多节点统一管理，支持本地与异地服务器</p>
      </div>
      <div class="head-actions">
        <el-button size="small" @click="load" :loading="loading"><el-icon><Refresh /></el-icon>刷新</el-button>
        <el-button type="primary" size="small" @click="openCreate">添加服务器</el-button>
      </div>
    </div>

    <div class="node-grid" v-if="nodes.length">
      <div v-for="n in nodes" :key="n.id" class="node-card">
        <div class="node-head">
          <div class="node-icon">
            <el-icon :size="18"><Monitor /></el-icon>
          </div>
          <div class="node-name">
            <strong>{{ n.name }}</strong>
            <span class="qd-dim qd-mono">{{ n.addr }}</span>
          </div>
          <span class="qd-pill" :class="n.online ? 'ok' : 'off'">{{ n.online ? `在线 ${n.rtt_ms}ms` : '离线' }}</span>
        </div>
        <div class="node-meta">
          <span class="tag">{{ n.group }}</span>
          <span class="qd-dim">{{ n.note || '无备注' }}</span>
        </div>
        <div class="node-foot">
          <el-button link size="small" @click="probe(n)">探测</el-button>
          <el-popconfirm title="移除该节点？" @confirm="remove(n.id)">
            <template #reference><el-button link size="small" type="danger">移除</el-button></template>
          </el-popconfirm>
        </div>
      </div>
    </div>

    <div v-else class="qd-card empty-card">
      <el-empty description="尚未添加服务器">
        <el-button type="primary" @click="openCreate">添加第一台服务器</el-button>
      </el-empty>
    </div>

    <el-dialog v-model="dialogVisible" title="添加服务器" width="480px">
      <el-form :model="form" label-width="80px">
        <el-form-item label="名称"><el-input v-model="form.name" placeholder="例如 香港节点" /></el-form-item>
        <el-form-item label="地址"><el-input v-model="form.addr" placeholder="IP 或 IP:端口" /></el-form-item>
        <el-form-item label="分组">
          <el-select v-model="form.group" placeholder="选择或输入分组" allow-create filterable style="width: 100%">
            <el-option label="默认分组" value="默认分组" />
            <el-option label="本地机房" value="本地机房" />
            <el-option label="异地组网" value="异地组网" />
          </el-select>
        </el-form-item>
        <el-form-item label="备注"><el-input v-model="form.note" placeholder="可选" /></el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" @click="create">添加</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { Monitor, Refresh } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import { api, type NodeItem } from '@/api'

const nodes = ref<NodeItem[]>([])
const loading = ref(false)
const dialogVisible = ref(false)
const form = reactive({ name: '', addr: '', group: '默认分组', note: '' })

async function load() {
  loading.value = true
  try {
    const res = await api.nodes()
    nodes.value = res.items || []
  } finally {
    loading.value = false
  }
}

function openCreate() {
  form.name = ''
  form.addr = ''
  form.group = '默认分组'
  form.note = ''
  dialogVisible.value = true
}

async function create() {
  if (!form.name.trim() || !form.addr.trim()) {
    ElMessage.warning('名称与地址不能为空')
    return
  }
  try {
    await api.createNode({ ...form })
    dialogVisible.value = false
    await load()
  } catch {}
}

async function probe(n: NodeItem) {
  try {
    const res = await api.probeNode(n.id)
    n.online = res.online
    n.rtt_ms = res.rtt_ms
    ElMessage.success(res.online ? `在线，延迟 ${res.rtt_ms}ms` : '节点离线')
  } catch {}
}

async function remove(id: string) {
  try {
    await api.deleteNode(id)
    await load()
  } catch {}
}

onMounted(load)
</script>

<style scoped lang="scss">
.head-actions {
  display: flex;
  gap: 10px;
}

.node-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(300px, 1fr));
  gap: 16px;
}

.node-card {
  background: linear-gradient(180deg, #151d2c 0%, #101724 100%);
  border: 1px solid var(--qd-border);
  border-radius: 12px;
  padding: 18px;
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.node-head {
  display: flex;
  align-items: center;
  gap: 12px;
}

.node-icon {
  width: 36px;
  height: 36px;
  border-radius: 10px;
  display: grid;
  place-items: center;
  background: rgba(59, 130, 246, 0.14);
  color: #93c5fd;
}

.node-name {
  flex: 1;
  display: flex;
  flex-direction: column;

  strong {
    font-size: 14px;
  }

  span {
    font-size: 11.5px;
  }
}

.node-meta {
  display: flex;
  align-items: center;
  gap: 10px;
  font-size: 12px;

  .tag {
    padding: 1px 8px;
    border-radius: 6px;
    background: rgba(255, 255, 255, 0.05);
    color: var(--qd-text-dim);
  }
}

.node-foot {
  border-top: 1px solid var(--qd-border);
  padding-top: 10px;
}

.empty-card {
  padding: 30px;
}
</style>
