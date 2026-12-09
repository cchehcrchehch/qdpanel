<template>
  <div class="qd-page">
    <div class="qd-page-head">
      <div>
        <h2>集群管理</h2>
        <p>集中查看本机与已接入主机概况；「管理」维护接入关系</p>
      </div>
      <div class="head-actions">
        <el-button size="small" @click="openGrants">接入授权</el-button>
        <el-button size="small" @click="load" :loading="loading">
          <el-icon><Refresh /></el-icon>刷新
        </el-button>
        <el-button size="small" @click="$router.push('/cluster-monitor')">集群监控</el-button>
        <el-button type="primary" size="small" @click="openCreate">添加主机</el-button>
      </div>
    </div>

    <div class="stats">
      <div class="stat">
        <div class="stat-icon blue"><el-icon :size="18"><Monitor /></el-icon></div>
        <div class="stat-body"><span>节点总数</span><strong>{{ nodes.length }}</strong></div>
      </div>
      <div class="stat">
        <div class="stat-icon green"><el-icon :size="18"><CircleCheck /></el-icon></div>
        <div class="stat-body"><span>在线</span><strong class="ok">{{ onlineCount }}</strong></div>
      </div>
      <div class="stat">
        <div class="stat-icon gray"><el-icon :size="18"><CircleClose /></el-icon></div>
        <div class="stat-body"><span>离线</span><strong>{{ nodes.length - onlineCount }}</strong></div>
      </div>
      <div class="stat">
        <div class="stat-icon amber"><el-icon :size="18"><DataBoard /></el-icon></div>
        <div class="stat-body"><span>分组</span><strong>{{ groups.length }}</strong></div>
      </div>
    </div>

    <div class="qd-card table-card">
      <div class="toolbar">
        <div class="filters">
          <el-input v-model="keyword" size="small" placeholder="搜索节点名称或地址" clearable style="width: 220px">
            <template #prefix><el-icon><Search /></el-icon></template>
          </el-input>
          <el-select v-model="groupFilter" size="small" style="width: 150px">
            <el-option label="全部分组" value="all" />
            <el-option v-for="g in groups" :key="g" :label="g" :value="g" />
          </el-select>
        </div>
        <span class="qd-dim">平均延迟 {{ avgRtt }} ms</span>
      </div>

      <el-table :data="filtered" size="small" empty-text="暂无已接入主机，点击右上角添加">
        <el-table-column label="节点" min-width="200">
          <template #default="{ row }">
            <div class="node-cell">
              <div class="node-dot" :class="row.online ? 'on' : 'off'"></div>
              <div>
                <div class="node-name">{{ row.name }}</div>
                <div class="qd-dim qd-mono small">{{ row.addr }}</div>
              </div>
            </div>
          </template>
        </el-table-column>
        <el-table-column label="分组" width="130">
          <template #default="{ row }">
            <el-tag size="small" type="info">{{ row.group }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column label="状态" width="120">
          <template #default="{ row }">
            <span v-if="!row.joined" class="status pending">待接入</span>
            <span v-else class="status" :class="row.online ? 'on' : 'off'">{{ row.online ? '在线' : '离线' }}</span>
          </template>
        </el-table-column>
        <el-table-column label="延迟" width="100">
          <template #default="{ row }">
            <span class="qd-mono">{{ row.online ? row.rtt_ms + ' ms' : '-' }}</span>
          </template>
        </el-table-column>
        <el-table-column label="备注" min-width="160">
          <template #default="{ row }">{{ row.note || '-' }}</template>
        </el-table-column>
        <el-table-column label="操作" width="170">
          <template #default="{ row }">
            <el-button link size="small" @click="probe(row)">探测</el-button>
            <el-button link size="small" @click="connectPanel(row)">打开面板</el-button>
            <el-popconfirm title="移除该接入关系？" @confirm="remove(row.id)">
              <template #reference><el-button link size="small" type="danger">移除</el-button></template>
            </el-popconfirm>
          </template>
        </el-table-column>
      </el-table>
    </div>

    <el-dialog v-model="dialogVisible" title="添加主机" width="min(520px, 92vw)">
      <p class="join-desc">在目标面板的「集群管理 → 接入授权」复制接入凭据，然后在此完整粘贴。</p>
      <el-form label-position="top">
        <el-form-item label="主机名称（可选）">
          <el-input v-model="form.name" placeholder="例如：香港生产机" />
          <div class="hint">留空时使用目标主机名。</div>
        </el-form-item>
        <el-form-item label="接入凭据">
          <el-input
            v-model="form.credential"
            type="textarea"
            :rows="6"
            placeholder="在目标面板一键复制，然后完整粘贴到这里"
          />
          <div class="hint">凭据包含主机 URL 与一次性授权码，5 分钟内有效，不会保存到浏览器或审计日志。</div>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="joining" @click="submitJoin">添加主机</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="grantVisible" title="本机接入授权" width="min(640px, 94vw)">
      <p class="join-desc">本机可以同时被其他面板只读监控；授权可随时撤销。</p>

      <div class="grant-block">
        <h4>本机接入凭据</h4>
        <p class="hint">同时包含当前主机 URL 与一次性授权码，5 分钟内只能使用一次，权限固定为只读主机摘要。</p>
        <pre class="credential-box">{{ credential || '点击下方按钮生成接入凭据' }}</pre>
        <div class="grant-actions">
          <el-button size="small" :loading="genLoading" @click="genCredential">生成接入凭据</el-button>
          <el-button size="small" :disabled="!credential" @click="copyCredential">
            <el-icon><CopyDocument /></el-icon>复制接入凭据
          </el-button>
        </div>
        <div v-if="credentialExpire" class="hint">到期时间：{{ fmtTime(credentialExpire) }}</div>
      </div>

      <div class="grant-block">
        <div class="block-head">
          <h4>已授权控制端</h4>
          <el-button circle size="small" @click="loadGrants" :loading="grantsLoading">
            <el-icon><Refresh /></el-icon>
          </el-button>
        </div>
        <p class="hint">这里只列出可读取本机摘要的面板，不包含任何远程管理权限。</p>
        <div v-if="grants.length" class="grant-list">
          <div v-for="g in grants" :key="g.id" class="grant-item">
            <div>
              <div class="grant-name">{{ g.controller }}</div>
              <div class="qd-dim small">{{ g.address }} · {{ fmtTime(g.created_at) }}</div>
            </div>
            <el-button link size="small" type="danger" @click="revoke(g.id)">撤销</el-button>
          </div>
        </div>
        <div v-else class="qd-dim empty-grant">暂无已授权控制端。</div>
      </div>

      <template #footer>
        <el-button type="primary" @click="grantVisible = false">关闭</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import {
  CircleCheck, CircleClose, CopyDocument, DataBoard, Monitor, Refresh, Search
} from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import { api, type NodeItem } from '@/api'
import { fmtTime } from '@/utils/format'

const nodes = ref<NodeItem[]>([])
const loading = ref(false)
const keyword = ref('')
const groupFilter = ref('all')
const dialogVisible = ref(false)
const joining = ref(false)
const form = reactive({ name: '', credential: '' })

const grantVisible = ref(false)
const credential = ref('')
const credentialExpire = ref(0)
const genLoading = ref(false)
const grants = ref<any[]>([])
const grantsLoading = ref(false)

const onlineCount = computed(() => nodes.value.filter((n) => n.online).length)
const groups = computed(() => Array.from(new Set(nodes.value.map((n) => n.group).filter(Boolean))))
const avgRtt = computed(() => {
  const online = nodes.value.filter((n) => n.online)
  if (!online.length) return 0
  return Math.round(online.reduce((s, n) => s + n.rtt_ms, 0) / online.length)
})
const filtered = computed(() => {
  const kw = keyword.value.trim().toLowerCase()
  return nodes.value.filter((n) => {
    if (groupFilter.value !== 'all' && n.group !== groupFilter.value) return false
    if (kw && !`${n.name} ${n.addr}`.toLowerCase().includes(kw)) return false
    return true
  })
})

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
  form.credential = ''
  dialogVisible.value = true
}

async function submitJoin() {
  if (!form.credential.trim()) {
    ElMessage.warning('请粘贴接入凭据')
    return
  }
  joining.value = true
  try {
    await api.joinNode({ name: form.name.trim(), credential: form.credential.trim() })
    ElMessage.success('主机已接入')
    dialogVisible.value = false
    await load()
  } catch {
  } finally {
    joining.value = false
  }
}

async function probe(row: NodeItem) {
  try {
    const res = await api.probeNode(row.id)
    row.online = res.online
    row.rtt_ms = res.rtt_ms
    ElMessage.success(res.online ? `在线，延迟 ${res.rtt_ms}ms` : '节点离线')
  } catch {}
}

function connectPanel(row: NodeItem) {
  const addr = row.addr.includes('://') ? row.addr : `http://${row.addr}`
  window.open(addr, '_blank')
}

async function remove(id: string) {
  try {
    await api.deleteNode(id)
    await load()
  } catch {}
}

async function openGrants() {
  grantVisible.value = true
  credential.value = ''
  credentialExpire.value = 0
  await loadGrants()
}

async function genCredential() {
  genLoading.value = true
  try {
    const res = await api.clusterAccessToken()
    credential.value = res.credential
    credentialExpire.value = res.expires_at
    ElMessage.success('接入凭据已生成')
  } catch {
  } finally {
    genLoading.value = false
  }
}

async function copyCredential() {
  try {
    await navigator.clipboard.writeText(credential.value)
    ElMessage.success('已复制接入凭据')
  } catch {
    ElMessage.warning('复制失败，请手动选择文本')
  }
}

async function loadGrants() {
  grantsLoading.value = true
  try {
    const res = await api.clusterGrants()
    grants.value = res.items || []
  } catch {
  } finally {
    grantsLoading.value = false
  }
}

async function revoke(id: string) {
  try {
    await api.clusterRevokeGrant(id)
    await loadGrants()
    ElMessage.success('已撤销')
  } catch {}
}

onMounted(load)
</script>

<style scoped lang="scss">
.head-actions {
  display: flex;
  gap: 10px;
  flex-wrap: wrap;
}

.stats {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 14px;
}

.stat {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 16px 18px;
  background: var(--qd-card-bg);
  border: 1px solid var(--qd-border);
  border-radius: 12px;
  box-shadow: var(--qd-shadow);
}

.stat-icon {
  width: 38px;
  height: 38px;
  border-radius: 10px;
  display: grid;
  place-items: center;
  flex: 0 0 38px;

  &.blue {
    background: rgba(59, 130, 246, 0.12);
    color: #3b82f6;
  }

  &.green {
    background: rgba(52, 211, 153, 0.14);
    color: #059669;
  }

  &.gray {
    background: rgba(148, 163, 184, 0.16);
    color: #64748b;
  }

  &.amber {
    background: rgba(251, 191, 36, 0.16);
    color: #d97706;
  }
}

.stat-body {
  display: flex;
  flex-direction: column;
  gap: 4px;

  span {
    font-size: 12px;
    color: var(--qd-text-mute);
  }

  strong {
    font-size: 22px;
    font-family: 'JetBrains Mono', monospace;
    line-height: 1.1;

    &.ok {
      color: var(--qd-success);
    }
  }
}

.table-card {
  padding: 0;
  overflow: hidden;
}

.toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 14px 18px;
  border-bottom: 1px solid var(--qd-border);
  flex-wrap: wrap;
}

.filters {
  display: flex;
  gap: 10px;
  flex-wrap: wrap;
}

.table-card :deep(.el-table) {
  padding: 0 8px;
}

.node-cell {
  display: flex;
  align-items: center;
  gap: 10px;
}

.node-dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  background: var(--qd-text-mute);
  flex: 0 0 8px;

  &.on {
    background: var(--qd-success);
    box-shadow: 0 0 6px rgba(52, 211, 153, 0.7);
  }
}

.node-name {
  font-size: 13px;
  font-weight: 500;
}

.small {
  font-size: 11px;
}

.status {
  font-size: 12px;

  &.on {
    color: var(--qd-success);
  }

  &.off {
    color: var(--qd-text-mute);
  }

  &.pending {
    color: var(--qd-warning);
  }
}

.join-desc {
  margin: 0 0 14px;
  font-size: 12.5px;
  color: var(--qd-text-dim);
  line-height: 1.7;
}

.hint {
  font-size: 11.5px;
  color: var(--qd-text-mute);
  line-height: 1.6;
  margin-top: 4px;
}

.grant-block {
  border: 1px solid var(--qd-border);
  border-radius: 12px;
  padding: 16px;
  margin-bottom: 14px;

  h4 {
    margin: 0 0 6px;
    font-size: 14px;
  }
}

.block-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.credential-box {
  margin: 10px 0;
  padding: 14px;
  border-radius: 10px;
  background: #0a0e16;
  color: #8ee7d0;
  font-family: 'JetBrains Mono', monospace;
  font-size: 11.5px;
  line-height: 1.7;
  white-space: pre-wrap;
  word-break: break-all;
  max-height: 220px;
  overflow: auto;
}

.grant-actions {
  display: flex;
  gap: 10px;
}

.grant-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
  margin-top: 10px;
}

.grant-item {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 10px 12px;
  border: 1px solid var(--qd-border);
  border-radius: 10px;
}

.grant-name {
  font-size: 13px;
  font-weight: 500;
}

.empty-grant {
  padding: 10px 0;
  font-size: 12.5px;
}
</style>
