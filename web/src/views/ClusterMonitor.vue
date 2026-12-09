<template>
  <div class="qd-page monitor-page">
    <div class="summary-bar">
      <div class="summary-item">
        <strong>{{ hosts.length }}</strong>
        <span>全部节点</span>
      </div>
      <div class="divider"></div>
      <div class="summary-item">
        <strong class="ok">{{ onlineCount }}</strong>
        <span>在线</span>
      </div>
      <div class="divider"></div>
      <div class="summary-item">
        <strong :class="{ warn: hosts.length - onlineCount > 0 }">{{ hosts.length - onlineCount }}</strong>
        <span>需关注</span>
      </div>
      <div class="divider"></div>
      <div class="summary-item">
        <strong>100</strong>
        <span>远程上限</span>
      </div>
      <div class="summary-actions">
        <el-button circle size="small" @click="refreshAll" :loading="loading">
          <el-icon><Refresh /></el-icon>
        </el-button>
        <el-button type="primary" size="small" @click="$router.push('/nodes')">添加主机</el-button>
      </div>
    </div>

    <div class="filter-bar">
      <el-input v-model="keyword" placeholder="搜索名称、地址或分组" clearable size="default" class="search">
        <template #prefix><el-icon><Search /></el-icon></template>
      </el-input>
      <span class="qd-dim">上次刷新 {{ lastRefresh || '-' }}</span>
    </div>

    <div class="host-list">
      <div v-for="h in filteredHosts" :key="h.id" class="host-row">
        <div class="host-main">
          <div class="host-icon" :class="h.online ? 'on' : 'off'">{{ h.local ? '⌂' : h.name.slice(0, 1).toUpperCase() }}</div>
          <div class="host-meta">
            <div class="host-name">
              <strong>{{ h.name }}</strong>
              <span class="badge local">{{ h.local ? '本机' : '节点' }}</span>
              <span class="status" :class="h.online ? 'on' : 'off'">{{ h.online ? '在线' : '离线' }}</span>
            </div>
            <div class="host-url qd-mono">{{ h.addr }}</div>
            <div class="host-group qd-dim">{{ h.group }}</div>
          </div>
          <el-button circle size="small" class="refresh-one" @click="refreshOne(h)">
            <el-icon><Refresh /></el-icon>
          </el-button>
        </div>

        <div class="metric">
          <div class="metric-label"><el-icon><Cpu /></el-icon>CPU</div>
          <div class="metric-value">{{ h.cpuUsage === null ? '—' : h.cpuUsage.toFixed(h.cpuUsage < 1 ? 1 : 0) + '%' }}</div>
          <div class="metric-sub">{{ h.cores ? h.cores + ' 核' : '—' }}</div>
        </div>

        <div class="metric">
          <div class="metric-label"><el-icon><Coin /></el-icon>内存</div>
          <div class="metric-value">{{ h.memUsage === null ? '—' : h.memUsage.toFixed(1) + '%' }}</div>
          <div class="metric-sub">{{ h.memText }}</div>
        </div>

        <div class="metric">
          <div class="metric-label"><el-icon><Files /></el-icon>磁盘</div>
          <div class="metric-value">{{ h.diskUsage === null ? '—' : h.diskUsage.toFixed(1) + '%' }}</div>
          <div class="metric-sub">{{ h.diskText }}</div>
        </div>

        <div class="metric wide">
          <div class="metric-label">系统</div>
          <div class="metric-value small">{{ h.os || '—' }}</div>
          <div class="metric-sub qd-mono">{{ h.kernel || '' }}</div>
        </div>

        <div class="metric">
          <div class="metric-label">地区</div>
          <div class="metric-value small">{{ h.group }}</div>
          <div class="metric-sub">{{ h.online ? '延迟 ' + (h.local ? '本机' : h.rtt + ' ms') : '不可达' }}</div>
        </div>

        <div class="metric">
          <div class="metric-label">累计流量</div>
          <div class="metric-value small">↓ {{ h.rxText }}</div>
          <div class="metric-sub">↑ {{ h.txText }}</div>
        </div>

        <div class="metric">
          <div class="metric-label">运行时间</div>
          <div class="metric-value small">{{ h.uptimeText }}</div>
          <div class="metric-sub">{{ h.lastSeenText }}</div>
        </div>

        <div class="host-actions">
          <el-button size="small" @click="$router.push('/nodes')">管理</el-button>
          <el-button v-if="h.local" type="primary" size="small" @click="$router.push('/overview')">当前面板</el-button>
          <el-button v-else type="primary" size="small" @click="probe(h)">探测</el-button>
        </div>
      </div>

      <div v-if="!filteredHosts.length" class="empty-host">暂无主机，请到集群管理添加</div>
    </div>

    <div class="foot-hint">
      <span class="dot"></span>{{ onlineCount }} 个节点在线 · 本机资源每 3 秒刷新，节点每 15 秒探测
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, reactive, ref } from 'vue'
import { Coin, Cpu, Files, Refresh, Search } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import { api, type NodeItem } from '@/api'
import { fmtBytes, fmtUptime } from '@/utils/format'

const ov = reactive<any>({ cpu: {}, mem: {}, net: {}, disks: [] })
const nodes = ref<NodeItem[]>([])
const keyword = ref('')
const loading = ref(false)
const lastRefresh = ref('')

let fastTimer: number | undefined
let slowTimer: number | undefined

interface HostView {
  id: string
  name: string
  addr: string
  group: string
  local: boolean
  online: boolean
  rtt: number
  cpuUsage: number | null
  cores: number | null
  memUsage: number | null
  memText: string
  diskUsage: number | null
  diskText: string
  os: string
  kernel: string
  rxText: string
  txText: string
  uptimeText: string
  lastSeenText: string
}

function timeText(d: Date) {
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${pad(d.getHours())}:${pad(d.getMinutes())}`
}

const hosts = computed<HostView[]>(() => {
  const root = (ov.disks || []).find((d: any) => d.mount === '/') || (ov.disks || [])[0] || {}
  const local: HostView = {
    id: 'local',
    name: ov.hostname || '本机',
    addr: location.origin,
    group: '本机',
    local: true,
    online: true,
    rtt: 0,
    cpuUsage: ov.cpu?.available === false ? null : ov.cpu?.usage ?? null,
    cores: ov.cpu?.cores ?? null,
    memUsage: ov.mem?.total ? ov.mem?.usage ?? null : null,
    memText: ov.mem?.total ? `${fmtBytes(ov.mem.used)} / ${fmtBytes(ov.mem.total)}` : '—',
    diskUsage: root.total ? root.usage : null,
    diskText: root.total ? `${fmtBytes(root.used)} / ${fmtBytes(root.total)}` : '—',
    os: ov.os || '',
    kernel: ov.kernel ? `${ov.cpu?.arch || ''} · ${ov.kernel}` : '',
    rxText: fmtBytes(ov.net?.rx_bytes || 0),
    txText: fmtBytes(ov.net?.tx_bytes || 0),
    uptimeText: fmtUptime(ov.uptime || 0),
    lastSeenText: `采集于 ${timeText(new Date())}`
  }
  const remote = nodes.value.map((n) => ({
    id: n.id,
    name: n.name,
    addr: n.addr,
    group: n.group || '默认分组',
    local: false,
    online: !!n.online,
    rtt: n.rtt_ms,
    cpuUsage: null,
    cores: null,
    memUsage: null,
    memText: '需部署节点代理',
    diskUsage: null,
    diskText: '需部署节点代理',
    os: '',
    kernel: '',
    rxText: '—',
    txText: '—',
    uptimeText: '—',
    lastSeenText: n.online ? `探测于 ${timeText(new Date())}` : '不可达'
  }))
  return [local, ...remote]
})

const onlineCount = computed(() => hosts.value.filter((h) => h.online).length)
const filteredHosts = computed(() => {
  const kw = keyword.value.trim().toLowerCase()
  if (!kw) return hosts.value
  return hosts.value.filter((h) => `${h.name} ${h.addr} ${h.group}`.toLowerCase().includes(kw))
})

async function tick() {
  try {
    const data = await api.overview()
    Object.assign(ov, data)
  } catch {}
}

async function loadNodes() {
  try {
    const res = await api.nodes()
    nodes.value = res.items || []
    lastRefresh.value = timeText(new Date())
  } catch {}
}

async function refreshAll() {
  loading.value = true
  try {
    await Promise.all([tick(), loadNodes()])
  } finally {
    loading.value = false
  }
}

async function refreshOne(h: HostView) {
  if (h.local) {
    await tick()
    ElMessage.success('本机数据已刷新')
    return
  }
  await probe(h)
}

async function probe(h: HostView) {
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

onMounted(async () => {
  await refreshAll()
  fastTimer = window.setInterval(tick, 3000)
  slowTimer = window.setInterval(loadNodes, 15000)
})

onBeforeUnmount(() => {
  if (fastTimer) window.clearInterval(fastTimer)
  if (slowTimer) window.clearInterval(slowTimer)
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
  background: linear-gradient(120deg, rgba(99, 102, 241, 0.14), rgba(34, 211, 238, 0.08), transparent 70%), var(--qd-card-bg);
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

.filter-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 14px;
  margin: 16px 0 4px;
  flex-wrap: wrap;
}

.search {
  max-width: 420px;
}

.host-list {
  display: flex;
  flex-direction: column;
  gap: 12px;
  margin-top: 12px;
}

.host-row {
  display: grid;
  grid-template-columns: minmax(240px, 1.4fr) repeat(3, minmax(96px, 0.7fr)) minmax(150px, 1fr) minmax(110px, 0.8fr) minmax(120px, 0.9fr) minmax(110px, 0.9fr) minmax(170px, 1fr);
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

  &::before {
    content: '';
    width: 6px;
    height: 6px;
    border-radius: 50%;
    background: var(--qd-text-mute);
  }

  &.on {
    color: var(--qd-success);

    &::before {
      background: var(--qd-success);
    }
  }

  &.off {
    color: var(--qd-text-mute);
  }
}

.refresh-one {
  margin-left: auto;
}

.metric {
  display: flex;
  flex-direction: column;
  gap: 4px;
  min-width: 0;
}

.metric-label {
  display: flex;
  align-items: center;
  gap: 5px;
  font-size: 11.5px;
  color: var(--qd-text-mute);
}

.metric-value {
  font-size: 17px;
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

.foot-hint {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 12px;
  color: var(--qd-text-mute);
  padding: 4px 2px;

  .dot {
    width: 7px;
    height: 7px;
    border-radius: 50%;
    background: var(--qd-success);
  }
}

@media (max-width: 1500px) {
  .host-row {
    grid-template-columns: minmax(220px, 1.4fr) repeat(3, minmax(90px, 0.7fr)) minmax(140px, 1fr) minmax(120px, 0.9fr);
  }

  .host-row .metric:nth-of-type(n + 7) {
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

  .host-row .metric:nth-of-type(n + 7) {
    display: flex;
  }

  .host-actions {
    grid-column: 1 / -1;
    justify-content: flex-start;
  }
}
</style>
