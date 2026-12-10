<template>
  <div class="qd-page cluster-page">
    <div class="summary-bar">
      <div class="summary-item">
        <strong>{{ hosts.length }}</strong>
        <span>全部节点</span>
      </div>
      <span class="divider"></span>
      <div class="summary-item">
        <strong class="ok">{{ onlineCount }}</strong>
        <span>在线</span>
      </div>
      <span class="divider"></span>
      <div class="summary-item">
        <strong :class="{ warn: hosts.length - onlineCount > 0 }">{{ hosts.length - onlineCount }}</strong>
        <span>需关注</span>
      </div>
      <span class="divider"></span>
      <div class="summary-item">
        <strong>{{ nodes.length }}</strong>
        <span>已接入主机</span>
      </div>
      <div class="summary-actions">
        <el-button size="small" @click="openGrants">接入授权</el-button>
        <el-button size="small" @click="refreshAll" :loading="loading">
          <el-icon><Refresh /></el-icon>
        </el-button>
        <el-button type="primary" size="small" @click="openCreate">添加主机</el-button>
      </div>
    </div>

    <div class="toolbar">
      <el-input v-model="keyword" size="small" placeholder="搜索名称、地址或分组" clearable style="width: 260px">
        <template #prefix><el-icon><Search /></el-icon></template>
      </el-input>
      <div class="view-switch">
        <el-button-group>
          <el-button size="small" :type="view === 'list' ? 'primary' : ''" @click="view = 'list'">列表</el-button>
          <el-button size="small" :type="view === 'card' ? 'primary' : ''" @click="view = 'card'">卡片</el-button>
        </el-button-group>
      </div>
    </div>

    <div v-if="view === 'list'" class="host-list">
      <div v-for="h in filtered" :key="h.id" class="host-row">
        <div class="host-main">
          <div class="host-icon" :class="h.online ? 'on' : 'off'">{{ h.local ? '⌂' : h.name.slice(0, 1).toUpperCase() }}</div>
          <div class="host-meta">
            <div class="host-name">
              <strong>{{ h.name }}</strong>
              <span class="badge">{{ h.local ? '本机' : '节点' }}</span>
              <span class="status" :class="h.online ? 'on' : 'off'">{{ h.online ? '在线' : '离线' }}</span>
            </div>
            <div class="host-url qd-mono">{{ h.url }}</div>
            <div class="host-group qd-dim">{{ h.group }}</div>
          </div>
          <el-button circle size="small" @click="refreshOne(h)">
            <el-icon><Refresh /></el-icon>
          </el-button>
        </div>

        <div class="metric">
          <div class="metric-label">CPU</div>
          <div class="metric-value">{{ h.cpuText }}</div>
          <div class="metric-sub">{{ h.coresText }}</div>
        </div>
        <div class="metric">
          <div class="metric-label">内存</div>
          <div class="metric-value">{{ h.memText }}</div>
          <div class="metric-sub">{{ h.memDetail }}</div>
        </div>
        <div class="metric">
          <div class="metric-label">磁盘</div>
          <div class="metric-value">{{ h.diskText }}</div>
          <div class="metric-sub">{{ h.diskDetail }}</div>
        </div>
        <div class="metric wide">
          <div class="metric-label">系统</div>
          <div class="metric-value small">{{ h.os || '—' }}</div>
          <div class="metric-sub qd-mono">{{ h.kernel || '' }}</div>
        </div>
        <div class="metric">
          <div class="metric-label">流量</div>
          <div class="metric-value small">↓{{ h.rxText }}</div>
          <div class="metric-sub">↑{{ h.txText }}</div>
        </div>
        <div class="metric">
          <div class="metric-label">运行时间</div>
          <div class="metric-value small">{{ h.uptimeText }}</div>
          <div class="metric-sub">{{ h.lastSeenText }}</div>
        </div>

        <div class="host-actions">
          <el-button v-if="h.local" size="small" @click="$router.push('/cluster-monitor')">监控</el-button>
          <template v-else>
            <el-button size="small" @click="probeNode(h)">探测</el-button>
            <el-button size="small" @click="openPanel(h)">打开面板</el-button>
            <el-popconfirm title="移除该接入关系？" @confirm="removeNode(h)">
              <template #reference><el-button link size="small" type="danger">移除</el-button></template>
            </el-popconfirm>
          </template>
        </div>
      </div>
      <div v-if="!filtered.length" class="empty-host">暂无主机，点击右上角「添加主机」接入</div>
    </div>

    <div v-else class="host-cards">
      <div v-for="h in filtered" :key="h.id" class="host-card">
        <div class="card-head">
          <div class="host-icon" :class="h.online ? 'on' : 'off'">{{ h.local ? '⌂' : h.name.slice(0, 1).toUpperCase() }}</div>
          <div>
            <div class="host-name">
              <strong>{{ h.name }}</strong>
              <span class="status" :class="h.online ? 'on' : 'off'">{{ h.online ? '在线' : '离线' }}</span>
            </div>
            <div class="host-url qd-mono">{{ h.url }}</div>
          </div>
        </div>
        <div class="card-stats">
          <span>CPU {{ h.cpuText }}</span>
          <span>内存 {{ h.memText }}</span>
          <span>磁盘 {{ h.diskText }}</span>
        </div>
        <div class="card-foot">
          <span class="qd-dim">{{ h.group }}</span>
          <el-button size="small" @click="h.local ? $router.push('/cluster-monitor') : openPanel(h)">
            {{ h.local ? '监控' : '打开面板' }}
          </el-button>
        </div>
      </div>
      <div v-if="!filtered.length" class="empty-host">暂无主机</div>
    </div>

    <el-dialog v-model="dialogVisible" title="添加主机" width="min(520px, 92vw)">
      <p class="join-desc">在目标面板的「集群管理 → 接入授权」复制接入凭据，然后在此完整粘贴。</p>
      <el-form label-position="top">
        <el-form-item label="主机名称（可选）">
          <el-input v-model="form.name" placeholder="例如：香港生产机" />
          <div class="hint">留空时使用目标主机名。</div>
        </el-form-item>
        <el-form-item label="接入凭据">
          <el-input v-model="form.credential" type="textarea" :rows="6" placeholder="在目标面板一键复制，然后完整粘贴到这里" />
          <div class="hint">凭据包含主机 URL 与一次性授权码，5 分钟内有效。</div>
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
        <p class="hint">同时包含当前主机 URL 与一次性授权码，5 分钟内只能使用一次。</p>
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
import { computed, onBeforeUnmount, onMounted, reactive, ref } from 'vue'
import { CopyDocument, Refresh, Search } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import { api, type NodeItem } from '@/api'
import { fmtBytes, fmtSpeed, fmtTime, fmtUptime } from '@/utils/format'

const nodes = ref<NodeItem[]>([])
const ov = reactive<any>({ cpu: {}, mem: {}, net: {}, disks: [] })
const keyword = ref('')
const view = ref<'list' | 'card'>('list')
const loading = ref(false)

const dialogVisible = ref(false)
const joining = ref(false)
const form = reactive({ name: '', credential: '' })

const grantVisible = ref(false)
const credential = ref('')
const credentialExpire = ref(0)
const genLoading = ref(false)
const grants = ref<any[]>([])
const grantsLoading = ref(false)

let monTimer: number | undefined
let nodeTimer: number | undefined

interface HostView {
  id: string
  name: string
  url: string
  group: string
  local: boolean
  online: boolean
  cpuText: string
  coresText: string
  memText: string
  memDetail: string
  diskText: string
  diskDetail: string
  os: string
  kernel: string
  rxText: string
  txText: string
  uptimeText: string
  lastSeenText: string
  raw: any
}

const hosts = computed<HostView[]>(() => {
  const root = (ov.disks || []).find((d: any) => d.mount === '/') || (ov.disks || [])[0] || {}
  const local: HostView = {
    id: 'local',
    name: ov.hostname || '本机',
    url: location.origin,
    group: '本机',
    local: true,
    online: true,
    cpuText: ov.cpu?.available === false ? '受限' : `${(ov.cpu?.usage || 0).toFixed(0)}%`,
    coresText: ov.cpu?.cores ? `${ov.cpu.cores} 核` : '—',
    memText: ov.mem?.total ? `${(ov.mem.usage || 0).toFixed(1)}%` : '—',
    memDetail: ov.mem?.total ? `${fmtBytes(ov.mem.used)} / ${fmtBytes(ov.mem.total)}` : '—',
    diskText: root.total ? `${(root.usage || 0).toFixed(1)}%` : '—',
    diskDetail: root.total ? `${fmtBytes(root.used)} / ${fmtBytes(root.total)}` : '—',
    os: ov.os || '',
    kernel: ov.cpu?.arch ? `${ov.cpu.arch} · ${ov.kernel || ''}` : ov.kernel || '',
    rxText: fmtSpeed(ov.net?.rx_speed || 0),
    txText: fmtSpeed(ov.net?.tx_speed || 0),
    uptimeText: fmtUptime(ov.uptime || 0),
    lastSeenText: '实时采集中',
    raw: null
  }
  const remote = nodes.value.map((n) => ({
    id: n.id,
    name: n.name,
    url: n.addr.includes('://') ? n.addr : `http://${n.addr}`,
    group: n.group || '默认分组',
    local: false,
    online: !!n.online,
    cpuText: '—',
    coresText: '需代理',
    memText: '—',
    memDetail: '需部署节点代理',
    diskText: '—',
    diskDetail: '需部署节点代理',
    os: '',
    kernel: '',
    rxText: '—',
    txText: '—',
    uptimeText: '—',
    lastSeenText: n.online ? `延迟 ${n.rtt_ms} ms` : '不可达',
    raw: n
  }))
  return [local, ...remote]
})

const onlineCount = computed(() => hosts.value.filter((h) => h.online).length)
const filtered = computed(() => {
  const kw = keyword.value.trim().toLowerCase()
  if (!kw) return hosts.value
  return hosts.value.filter((h) => `${h.name} ${h.url} ${h.group}`.toLowerCase().includes(kw))
})

async function loadOverview() {
  try {
    const data = await api.overview()
    Object.assign(ov, data)
  } catch {}
}

async function loadNodes() {
  try {
    const res = await api.nodes()
    nodes.value = res.items || []
  } catch {}
}

async function refreshAll() {
  loading.value = true
  try {
    await Promise.all([loadOverview(), loadNodes()])
  } finally {
    loading.value = false
  }
}

async function refreshOne(h: HostView) {
  if (h.local) {
    await loadOverview()
    ElMessage.success('本机数据已刷新')
    return
  }
  await probeNode(h)
}

async function probeNode(h: HostView) {
  try {
    const res = await api.probeNode(h.id)
    const target = nodes.value.find((n) => n.id === h.id)
    if (target) {
      target.online = res.online
      target.rtt_ms = res.rtt_ms
    }
    ElMessage.success(res.online ? `在线，延迟 ${res.rtt_ms}ms` : '节点离线')
  } catch {}
}

function openPanel(h: HostView) {
  window.open(h.url, '_blank')
}

async function removeNode(h: HostView) {
  try {
    await api.deleteNode(h.id)
    await loadNodes()
  } catch {}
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
    await loadNodes()
  } catch {
  } finally {
    joining.value = false
  }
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

onMounted(async () => {
  await refreshAll()
  monTimer = window.setInterval(loadOverview, 5000)
  nodeTimer = window.setInterval(loadNodes, 20000)
})

onBeforeUnmount(() => {
  if (monTimer) window.clearInterval(monTimer)
  if (nodeTimer) window.clearInterval(nodeTimer)
})
</script>

<style scoped lang="scss">
.summary-bar {
  display: flex;
  align-items: center;
  gap: 22px;
  padding: 16px 22px;
  border-radius: 16px;
  border: 1px solid var(--qd-border);
  background: linear-gradient(120deg, rgba(59, 130, 246, 0.1), rgba(34, 211, 238, 0.06), transparent 70%), var(--qd-card-bg);
  box-shadow: var(--qd-shadow);
  flex-wrap: wrap;
}

.summary-item {
  display: flex;
  flex-direction: column;
  gap: 4px;

  strong {
    font-size: 24px;
    font-family: 'JetBrains Mono', monospace;

    &.ok {
      color: var(--qd-success);
    }

    &.warn {
      color: var(--qd-warning);
    }
  }

  span {
    font-size: 12px;
    color: var(--qd-text-mute);
  }
}

.divider {
  width: 1px;
  height: 34px;
  background: var(--qd-border);
}

.summary-actions {
  margin-left: auto;
  display: flex;
  align-items: center;
  gap: 10px;
}

.toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 14px;
  margin: 16px 0 4px;
  flex-wrap: wrap;
}

.host-list {
  display: flex;
  flex-direction: column;
  gap: 12px;
  margin-top: 10px;
}

.host-row {
  display: grid;
  grid-template-columns: minmax(240px, 1.4fr) repeat(3, minmax(92px, 0.7fr)) minmax(150px, 1fr) minmax(110px, 0.8fr) minmax(120px, 0.9fr) minmax(180px, 1fr);
  align-items: center;
  gap: 16px;
  padding: 16px 20px;
  border: 1px solid var(--qd-border);
  border-radius: 14px;
  background: var(--qd-card-bg);
  box-shadow: var(--qd-shadow);
  transition: border-color 0.18s;

  &:hover {
    border-color: var(--qd-border-strong);
  }
}

.host-main {
  display: flex;
  align-items: center;
  gap: 12px;
  min-width: 0;
}

.host-icon {
  width: 40px;
  height: 40px;
  border-radius: 50%;
  display: grid;
  place-items: center;
  font-size: 16px;
  font-weight: 700;
  color: #fff;
  flex: 0 0 40px;
  background: linear-gradient(135deg, #3b82f6, #22d3ee);

  &.off {
    background: #94a3b8;
  }
}

.host-meta {
  min-width: 0;
  flex: 1;
}

.host-name {
  display: flex;
  align-items: center;
  gap: 8px;

  strong {
    font-size: 14.5px;
  }
}

.badge {
  font-size: 10.5px;
  padding: 1px 7px;
  border-radius: 5px;
  background: var(--qd-primary-soft);
  color: var(--qd-primary);
}

.host-url {
  font-size: 11.5px;
  color: var(--qd-text-dim);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.host-group {
  font-size: 11px;
}

.status {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  font-size: 11.5px;
  color: var(--qd-text-mute);

  &::before {
    content: '';
    width: 6px;
    height: 6px;
    border-radius: 50%;
    background: currentColor;
  }

  &.on {
    color: var(--qd-success);
  }
}

.metric {
  display: flex;
  flex-direction: column;
  gap: 4px;
  min-width: 0;
}

.metric-label {
  font-size: 11.5px;
  color: var(--qd-text-mute);
}

.metric-value {
  font-size: 16px;
  font-weight: 600;
  font-family: 'JetBrains Mono', monospace;

  &.small {
    font-size: 12.5px;
    font-weight: 500;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
}

.metric-sub {
  font-size: 11px;
  color: var(--qd-text-mute);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.host-actions {
  display: flex;
  align-items: center;
  gap: 8px;
  justify-content: flex-end;
  flex-wrap: wrap;
}

.empty-host {
  padding: 30px;
  text-align: center;
  color: var(--qd-text-mute);
  font-size: 13px;
  border: 1px dashed var(--qd-border);
  border-radius: 14px;
}

.host-cards {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(280px, 1fr));
  gap: 14px;
  margin-top: 10px;
}

.host-card {
  border: 1px solid var(--qd-border);
  border-radius: 14px;
  background: var(--qd-card-bg);
  box-shadow: var(--qd-shadow);
  padding: 16px;
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.card-head {
  display: flex;
  align-items: center;
  gap: 12px;
}

.card-stats {
  display: flex;
  justify-content: space-between;
  gap: 10px;
  font-size: 12px;
  color: var(--qd-text-dim);
  border-top: 1px solid var(--qd-border);
  padding-top: 10px;
}

.card-foot {
  display: flex;
  align-items: center;
  justify-content: space-between;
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

.small {
  font-size: 11px;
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

@media (max-width: 1500px) {
  .host-row {
    grid-template-columns: minmax(220px, 1.4fr) repeat(3, minmax(88px, 0.7fr)) minmax(140px, 1fr) minmax(160px, 1fr);
  }

  .host-row .metric:nth-of-type(n + 6) {
    display: none;
  }
}

@media (max-width: 1000px) {
  .host-row {
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 12px 16px;
  }

  .host-main {
    grid-column: 1 / -1;
  }

  .host-row .metric:nth-of-type(n + 6) {
    display: flex;
  }

  .host-actions {
    grid-column: 1 / -1;
    justify-content: flex-start;
  }
}
</style>
