<template>
  <div class="qd-page">
    <div class="qd-page-head">
      <div>
        <h2>运行概览</h2>
        <p>{{ info.os }} · {{ info.kernel }} · 已运行 {{ fmtUptime(overview.uptime) }}</p>
      </div>
      <div class="head-actions">
        <el-button size="small" @click="loadOnce" :loading="loading">
          <el-icon><Refresh /></el-icon>刷新
        </el-button>
      </div>
    </div>

    <div class="stats">
      <StatCard
        title="CPU 使用率"
        :value="cpuAvailable ? overview.cpu.usage.toFixed(1) : '—'"
        :unit="cpuAvailable ? '%' : ''"
        :sub="cpuAvailable ? `${overview.cpu.cores} 核 · ${overview.cpu.model}` : '当前环境无法读取 /proc/stat'"
        :percent="cpuAvailable ? overview.cpu.usage : 0"
        :icon="Cpu"
      />
      <StatCard
        title="内存使用率"
        :value="overview.mem.usage.toFixed(1)"
        unit="%"
        :sub="`${fmtBytes(overview.mem.used)} / ${fmtBytes(overview.mem.total)}`"
        :percent="overview.mem.usage"
        :icon="Coin"
        color="#22d3ee"
      />
      <StatCard
        title="磁盘占用"
        :value="rootDisk.usage.toFixed(1)"
        unit="%"
        :sub="`${fmtBytes(rootDisk.used)} / ${fmtBytes(rootDisk.total)} · ${rootDisk.mount || '/'}`"
        :percent="rootDisk.usage"
        :icon="Files"
        color="#a78bfa"
      />
      <StatCard
        title="网络吞吐"
        :value="netAvailable ? fmtSpeed(overview.net.rx_speed + overview.net.tx_speed) : '—'"
        :sub="netAvailable ? `↓ ${fmtSpeed(overview.net.rx_speed)}  ↑ ${fmtSpeed(overview.net.tx_speed)}` : '当前环境无法读取 /proc/net/dev'"
        :icon="Connection"
        color="#34d399"
      />
    </div>

    <div class="main-grid">
        <div class="qd-card chart-card">
        <div class="qd-card-title">
          <h3>实时监控</h3>
          <span class="sub">每 2 秒采样 · 最近 60 个点</span>
        </div>
        <div v-if="!cpuAvailable" class="stream-warn">
          当前运行环境（受限容器）禁止访问 /proc/stat 与 /proc/net/dev，曲线仅展示可用指标；在标准 Linux 主机上会自动恢复。
        </div>
        <TrendChart :cpu="history.cpu" :mem="history.mem" :rx="history.rx" :tx="history.tx" />
      </div>

      <div class="side-col">
        <div class="qd-card">
          <div class="qd-card-title"><h3>系统信息</h3></div>
          <div class="kv">
            <div class="row"><span>主机名</span><b>{{ overview.hostname || '-' }}</b></div>
            <div class="row"><span>访问地址</span><b class="qd-mono access-addr">{{ accessAddr }}</b></div>
            <div class="row"><span>系统</span><b>{{ overview.os || '-' }}</b></div>
            <div class="row"><span>内核</span><b class="qd-mono">{{ overview.kernel || '-' }}</b></div>
            <div class="row"><span>架构</span><b>{{ overview.cpu.arch || '-' }}</b></div>
            <div class="row"><span>负载</span><b class="qd-mono">{{ overview.cpu.load.map((v) => v.toFixed(2)).join(' / ') }}</b></div>
            <div class="row"><span>温度</span><b>{{ overview.cpu.temp ? overview.cpu.temp.toFixed(1) + ' ℃' : '不可用' }}</b></div>
            <div class="row"><span>交换分区</span><b>{{ fmtBytes(overview.mem.swap_used) }} / {{ fmtBytes(overview.mem.swap_total) }}</b></div>
          </div>
        </div>

        <div class="qd-card">
          <div class="qd-card-title">
            <h3>能力状态</h3>
            <router-link class="sub" to="/guide">新手引导</router-link>
          </div>
          <div class="caps">
            <div v-for="f in visibleFeatures" :key="f.key" class="cap">
              <span class="name">{{ f.name }}</span>
              <span class="qd-pill" :class="f.installed ? 'ok' : 'off'">
                {{ f.installed ? (f.version || '已安装') : '未安装' }}
              </span>
            </div>
          </div>
          <div v-if="!app.compatible('kvm')" class="hint">
            KVM 在当前平台不可用，已自动隐藏虚拟化入口
          </div>
        </div>
      </div>
    </div>

    <div class="bottom-grid">
      <div class="qd-card">
        <div class="qd-card-title">
          <h3>磁盘</h3>
          <span class="sub">{{ overview.disks.length }} 个挂载点</span>
        </div>
        <el-table :data="overview.disks" size="small" empty-text="无磁盘信息">
          <el-table-column prop="mount" label="挂载点" min-width="120" />
          <el-table-column prop="fs_type" label="文件系统" width="110" />
          <el-table-column label="已用 / 总量" min-width="170">
            <template #default="{ row }">{{ fmtBytes(row.used) }} / {{ fmtBytes(row.total) }}</template>
          </el-table-column>
          <el-table-column label="使用率" width="160">
            <template #default="{ row }">
              <div class="usage-cell">
                <el-progress :percentage="Math.round(row.usage)" :stroke-width="6" :show-text="false" :color="usageColor(row.usage)" />
                <span>{{ row.usage.toFixed(1) }}%</span>
              </div>
            </template>
          </el-table-column>
        </el-table>
      </div>

      <div class="qd-card">
        <div class="qd-card-title">
          <h3>GPU 设备</h3>
          <span class="sub">{{ overview.gpus.length }} 个</span>
        </div>
        <div v-if="overview.gpus.length === 0" class="empty-hint">未检测到 GPU 设备</div>
        <div v-else class="gpu-list">
          <div v-for="(g, i) in overview.gpus" :key="i" class="gpu">
            <div class="gpu-name">{{ g.vendor }} {{ g.name || 'GPU' }}</div>
            <div class="gpu-meta qd-dim">{{ g.driver || '驱动信息不可用' }}</div>
          </div>
        </div>
      </div>
    </div>

    <div class="qd-card history-card">
      <div class="qd-card-title">
        <h3>历史监控</h3>
        <el-radio-group v-model="historyRange" size="small" @change="loadHistory">
          <el-radio-button label="1h">1 小时</el-radio-button>
          <el-radio-button label="6h">6 小时</el-radio-button>
          <el-radio-button label="24h">24 小时</el-radio-button>
          <el-radio-button label="7d">7 天</el-radio-button>
        </el-radio-group>
      </div>
      <div v-if="historyPoints.length" class="history-stats">
        <span>CPU 峰值 <b>{{ historyStats.cpuMax }}%</b> · 平均 <b>{{ historyStats.cpuAvg }}%</b></span>
        <span>内存峰值 <b>{{ historyStats.memMax }}%</b> · 平均 <b>{{ historyStats.memAvg }}%</b></span>
        <span class="qd-dim">采样点 {{ historyPoints.length }}</span>
      </div>
      <HistoryChart v-if="historyPoints.length" :points="historyPoints" />
      <div v-else class="empty-hint history-empty">
        暂无历史数据；面板每分钟采样一次，运行一段时间后自动生成
      </div>
    </div>

    <ModuleNotice
      v-if="showGuideHint"
      title="完成初始化设置"
      desc="尚未设置安全入口，面板当前可直接通过根路径访问。建议在「设置 → 安全入口」中自定义访问路径。"
      type="warn"
      action-text="去设置"
      @action="$router.push('/settings')"
    />
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, reactive, ref } from 'vue'
import { Coin, Connection, Cpu, Files, Refresh } from '@element-plus/icons-vue'
import { api, type Overview } from '@/api'
import { apiURL } from '@/api/http'
import { useAppStore } from '@/stores/app'
import StatCard from '@/components/StatCard.vue'
import TrendChart from '@/components/TrendChart.vue'
import HistoryChart from '@/components/HistoryChart.vue'
import ModuleNotice from '@/components/ModuleNotice.vue'
import { fmtBytes, fmtSpeed, fmtUptime } from '@/utils/format'

const app = useAppStore()
const loading = ref(false)
const info = ref<{ os: string; kernel: string }>({ os: '', kernel: '' })

const emptyOverview: Overview = {
  cpu: { usage: 0, cores: 0, model: '', load: [0, 0, 0], temp: 0, arch: '' },
  mem: { total: 0, used: 0, free: 0, available: 0, cached: 0, usage: 0, swap_total: 0, swap_used: 0 },
  disks: [],
  net: { rx_bytes: 0, tx_bytes: 0, rx_speed: 0, tx_speed: 0, link_up: false },
  gpus: [],
  hostname: '',
  os: '',
  kernel: '',
  uptime: 0,
  time: 0
}

const overview = reactive<Overview>(JSON.parse(JSON.stringify(emptyOverview)))
const history = reactive<{ cpu: number[]; mem: number[]; rx: number[]; tx: number[] }>({
  cpu: [],
  mem: [],
  rx: [],
  tx: []
})

const rootDisk = computed(() => overview.disks.find((d) => d.mount === '/') || overview.disks[0] || { usage: 0, used: 0, total: 0, mount: '/', fs_type: '' })

const cpuAvailable = computed(() => overview.cpu.available !== false)
const netAvailable = computed(() => overview.net.available !== false)

const visibleFeatures = computed(() =>
  app.features.filter((f) => ['docker', 'kvm', 'lxc', 'nginx', 'meshlink', 'easytier', 'frp'].includes(f.key) && f.compatible)
)

const showGuideHint = computed(() => app.settings !== null && app.settings.security_entry === '')

let source: EventSource | null = null
let pollTimer: number | undefined

function pushHistory(ov: any) {
  const limit = 60
  const cpuOk = ov.cpu?.available !== false
  const netOk = ov.net?.available !== false
  history.mem.push(Math.round(ov.mem.usage * 10) / 10)
  if (cpuOk) history.cpu.push(Math.round(ov.cpu.usage * 10) / 10)
  if (netOk) {
    history.rx.push(Math.round((ov.net.rx_speed / 1048576) * 10) / 10)
    history.tx.push(Math.round((ov.net.tx_speed / 1048576) * 10) / 10)
  }
  ;(['cpu', 'mem', 'rx', 'tx'] as const).forEach((k) => {
    if (history[k].length > limit) history[k].splice(0, history[k].length - limit)
  })
}

function applyOverview(ov: any) {
  if (!Array.isArray(ov.disks)) ov.disks = []
  if (!Array.isArray(ov.gpus)) ov.gpus = []
  if (!ov.cpu) ov.cpu = emptyOverview.cpu
  if (!Array.isArray(ov.cpu.load)) ov.cpu.load = [0, 0, 0]
  Object.assign(overview, ov)
  pushHistory(ov)
}

async function loadOnce() {
  loading.value = true
  try {
    const ov = await api.overview()
    applyOverview(ov)
    info.value = { os: ov.os, kernel: ov.kernel }
    loadSystemInfo()
  } finally {
    loading.value = false
  }
}

const sysInfo = ref<any>({})
const accessAddr = computed(() => {
  const s = sysInfo.value
  const ip = s.public_ip || s.local_ip
  if (!ip) return location.origin
  const port = s.port && s.port !== '80' && s.port !== '443' ? `:${s.port}` : ''
  return `http://${ip}${port}/`
})

async function loadSystemInfo() {
  try {
    sysInfo.value = await api.systemInfo()
  } catch {}
}

function connectStream() {
  const token = localStorage.getItem('qd_token')
  if (!token) return
  try {
    source = new EventSource(apiURL('system/stream') + '?token=' + encodeURIComponent(token))
    source.onmessage = (e) => {
      try {
        applyOverview(JSON.parse(e.data))
      } catch {}
    }
    source.onerror = () => {
      source?.close()
      startPolling()
    }
  } catch {
    startPolling()
  }
}

function startPolling() {
  if (pollTimer) return
  pollTimer = window.setInterval(() => loadOnce(), 3000)
}

function usageColor(usage: number) {
  if (usage >= 90) return '#f87171'
  if (usage >= 75) return '#fbbf24'
  return '#3b82f6'
}

onMounted(async () => {
  if (!app.loaded) await app.load().catch(() => {})
  await loadOnce()
  loadHistory()
  connectStream()
})

onBeforeUnmount(() => {
  source?.close()
  if (pollTimer) window.clearInterval(pollTimer)
})

const historyRange = ref('24h')
const historyPoints = ref<Array<{ t: number; cpu: number; mem: number; rx: number; tx: number }>>([])
const historyStats = computed(() => {
  const list = historyPoints.value
  if (!list.length) return { cpuMax: '0', cpuAvg: '0', memMax: '0', memAvg: '0' }
  const cpuMax = Math.max(...list.map((p) => p.cpu))
  const memMax = Math.max(...list.map((p) => p.mem))
  const cpuAvg = list.reduce((s, p) => s + p.cpu, 0) / list.length
  const memAvg = list.reduce((s, p) => s + p.mem, 0) / list.length
  return {
    cpuMax: cpuMax.toFixed(1),
    cpuAvg: cpuAvg.toFixed(1),
    memMax: memMax.toFixed(1),
    memAvg: memAvg.toFixed(1)
  }
})

async function loadHistory() {
  try {
    const res = await api.history(historyRange.value)
    historyPoints.value = res.points || []
  } catch {}
}
</script>

<style scoped lang="scss">
.head-actions {
  display: flex;
  gap: 10px;
}

.stats {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 16px;
}

.main-grid {
  display: grid;
  grid-template-columns: minmax(0, 1.9fr) minmax(300px, 1fr);
  gap: 16px;
}

.side-col {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.stream-warn {
  margin: 0 0 8px;
  padding: 9px 12px;
  border-radius: 9px;
  border: 1px solid rgba(251, 191, 36, 0.25);
  background: rgba(251, 191, 36, 0.07);
  color: #e0b64f;
  font-size: 12px;
  line-height: 1.6;
}

.kv {
  display: flex;
  flex-direction: column;
  gap: 11px;

  .access-addr {
    font-size: 11.5px;
    word-break: break-all;
    text-align: right;
  }

  .row {
    display: flex;
    justify-content: space-between;
    gap: 12px;
    font-size: 12.5px;

    span {
      color: var(--qd-text-mute);
    }

    b {
      font-weight: 500;
      text-align: right;
      overflow: hidden;
      text-overflow: ellipsis;
      white-space: nowrap;
      max-width: 62%;
    }
  }
}

.caps {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.cap {
  display: flex;
  align-items: center;
  justify-content: space-between;
  font-size: 13px;
}

.hint {
  margin-top: 12px;
  font-size: 12px;
  color: var(--qd-text-mute);
  border-top: 1px dashed var(--qd-border);
  padding-top: 10px;
}

.bottom-grid {
  display: grid;
  grid-template-columns: minmax(0, 1.6fr) minmax(280px, 1fr);
  gap: 16px;
}

.usage-cell {
  display: flex;
  align-items: center;
  gap: 10px;

  :deep(.el-progress) {
    flex: 1;
  }

  span {
    font-family: 'JetBrains Mono', monospace;
    font-size: 12px;
    color: var(--qd-text-dim);
    width: 44px;
    text-align: right;
  }
}

.empty-hint {
  color: var(--qd-text-mute);
  font-size: 13px;
  padding: 18px 0;
}

.gpu-list {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.gpu {
  padding: 12px 14px;
  border: 1px solid var(--qd-border);
  border-radius: 10px;
  background: rgba(255, 255, 255, 0.02);
}

.gpu-name {
  font-size: 13px;
  margin-bottom: 4px;
}

.gpu-meta {
  font-size: 11.5px;
}

@media (max-width: 1280px) {
  .stats {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }

  .main-grid,
  .bottom-grid {
    grid-template-columns: minmax(0, 1fr);
  }
}
</style>
