<template>
  <div class="terminal-page">
    <aside class="conn-panel" :class="{ collapsed: collapsed }">
      <div class="conn-head">
        <div>
          <strong>连接列表</strong>
          <span class="qd-dim">{{ connections.length }} 台主机</span>
        </div>
        <div class="conn-head-actions">
          <el-button circle size="small" @click="loadConnections" :loading="loadingConns">
            <el-icon><Refresh /></el-icon>
          </el-button>
          <el-button circle size="small" @click="collapsed = true">
            <el-icon><DArrowLeft /></el-icon>
          </el-button>
        </div>
      </div>

      <div class="conn-search">
        <el-input v-model="keyword" size="small" placeholder="搜索主机" clearable>
          <template #prefix><el-icon><Search /></el-icon></template>
        </el-input>
      </div>

      <div class="conn-list">
        <div
          v-for="c in filteredConnections"
          :key="c.id"
          class="conn-item"
          :class="{ active: activeHostId === c.id }"
          @click="connectHost(c)"
        >
          <div class="conn-icon" :class="c.online ? 'on' : 'off'">{{ c.name.slice(0, 1).toUpperCase() }}</div>
          <div class="conn-meta">
            <div class="conn-name">{{ c.name }}</div>
            <div class="conn-url qd-mono">{{ c.addr }}</div>
            <div class="conn-status" :class="c.online ? 'on' : 'off'">
              {{ c.local ? '本机 · 可连接' : c.online ? '在线 · 需部署代理' : '离线' }}
            </div>
          </div>
          <el-button circle size="small" class="conn-add" @click.stop="connectHost(c)">
            <el-icon><Plus /></el-icon>
          </el-button>
        </div>
        <div v-if="!filteredConnections.length" class="conn-empty">没有匹配的主机</div>
      </div>
    </aside>

    <main class="terminal-main">
      <div class="top-bar">
        <el-button v-if="collapsed" size="small" @click="collapsed = false">
          <el-icon><DArrowRight /></el-icon>连接列表
        </el-button>
        <div class="tabs">
          <div
            v-for="s in sessions"
            :key="s.id"
            class="tab"
            :class="{ active: s.id === activeId }"
            @click="activate(s.id)"
          >
            <span class="dot" :class="stateOf(s).status"></span>
            <span class="tab-title">{{ s.title }}</span>
            <el-icon v-if="sessions.length > 1" class="close" @click.stop="closeSession(s.id)"><Close /></el-icon>
          </div>
        </div>
        <div class="top-actions">
          <el-select v-model="shell" size="small" style="width: 104px" @change="onShellChange">
            <el-option label="sh" value="/bin/sh" />
            <el-option label="bash" value="/bin/bash" />
            <el-option label="ash" value="/bin/ash" />
          </el-select>
          <el-button size="small" @click="addSession()">
            <el-icon><Plus /></el-icon>
          </el-button>
          <el-button size="small" @click="reconnect">
            <el-icon><RefreshRight /></el-icon>
          </el-button>
          <el-button size="small" @click="clearScreen">
            <el-icon><Delete /></el-icon>
          </el-button>
        </div>
      </div>

      <div class="panes">
        <div
          v-for="s in sessions"
          :key="s.id"
          v-show="s.id === activeId"
          class="term-pane"
          :ref="(el) => bindRef(s.id, el)"
        ></div>
      </div>

      <div class="command-bar">
        <el-input
          v-model="command"
          size="default"
          placeholder="输入命令，按 Enter 整行发送"
          :disabled="!activeId"
          @keyup.enter="sendCommand"
        >
          <template #prefix><span class="prompt-symbol qd-mono">$</span></template>
        </el-input>
        <el-button type="primary" :disabled="!activeId || !command" @click="sendCommand">发送</el-button>
        <span class="size qd-dim qd-mono">{{ activeState.size }}</span>
      </div>
    </main>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, reactive, ref } from 'vue'
import { Close, DArrowLeft, DArrowRight, Delete, Plus, Refresh, RefreshRight, Search } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import { Terminal } from '@xterm/xterm'
import { FitAddon } from '@xterm/addon-fit'
import { api } from '@/api'
import { basePath } from '@/api/http'

type Status = 'connecting' | 'open' | 'closed'

interface Session {
  id: string
  title: string
  shell: string
  hostId: string
}

interface Runtime {
  term?: Terminal
  fit?: FitAddon
  ws?: WebSocket
  status: Status
  el?: HTMLElement
}

interface Connection {
  id: string
  name: string
  addr: string
  online: boolean
  local: boolean
}

const shell = ref('/bin/sh')
const sessions = reactive<Session[]>([])
const runtimes = reactive<Record<string, Runtime>>({})
const activeId = ref('')
const activeHostId = ref('')
const command = ref('')
const keyword = ref('')
const collapsed = ref(false)
const loadingConns = ref(false)
const remoteNodes = ref<any[]>([])

let seq = 0
let resizeObserver: ResizeObserver | null = null

const connections = computed<Connection[]>(() => {
  const local: Connection = {
    id: 'local',
    name: '本机',
    addr: location.host,
    online: true,
    local: true
  }
  const remote = remoteNodes.value.map((n) => ({
    id: n.id,
    name: n.name,
    addr: n.addr,
    online: !!n.online,
    local: false
  }))
  return [local, ...remote]
})

const filteredConnections = computed(() => {
  const kw = keyword.value.trim().toLowerCase()
  if (!kw) return connections.value
  return connections.value.filter((c) => `${c.name} ${c.addr}`.toLowerCase().includes(kw))
})

const activeState = computed(() => {
  const r = runtimes[activeId.value]
  if (!r) return { status: 'connecting' as Status, text: '未连接', size: '' }
  const text = r.status === 'open' ? '已连接' : r.status === 'connecting' ? '连接中…' : '连接已断开'
  const size = r.term ? `${r.term.cols}×${r.term.rows}` : ''
  return { status: r.status, text, size }
})

function stateOf(s: Session) {
  return runtimes[s.id] || { status: 'connecting' as Status }
}

function makeId() {
  seq += 1
  return `s${seq}`
}

function bindRef(id: string, el: any) {
  if (!el) return
  const runtime = runtimes[id]
  if (!runtime || runtime.el === el) return
  runtime.el = el as HTMLElement
  if (!runtime.term) initTerm(id)
}

function initTerm(id: string) {
  const runtime = runtimes[id]
  const el = runtime.el
  if (!el) return
  const term = new Terminal({
    fontFamily: "'JetBrains Mono', 'SFMono-Regular', Consolas, monospace",
    fontSize: 13,
    lineHeight: 1.35,
    cursorBlink: true,
    scrollback: 3000,
    theme: {
      background: '#0a0e16',
      foreground: '#d7e0ee',
      cursor: '#3b82f6',
      selectionBackground: 'rgba(59,130,246,.35)',
      red: '#f87171',
      green: '#34d399',
      yellow: '#fbbf24',
      blue: '#60a5fa',
      cyan: '#22d3ee',
      white: '#e7eefb'
    }
  })
  const fit = new FitAddon()
  term.loadAddon(fit)
  term.open(el)
  runtime.term = term
  runtime.fit = fit
  term.onData((data) => {
    const ws = runtime.ws
    if (ws && ws.readyState === WebSocket.OPEN) ws.send(new TextEncoder().encode(data))
  })
  term.onResize(() => sendResize(id))
  connect(id)
}

function connect(id: string) {
  const runtime = runtimes[id]
  const session = sessions.find((s) => s.id === id)
  if (!runtime || !session) return
  const token = localStorage.getItem('qd_token')
  if (!token) return
  runtime.status = 'connecting'
  const proto = location.protocol === 'https:' ? 'wss:' : 'ws:'
  const url = `${proto}//${location.host}${basePath()}api/terminal?shell=${encodeURIComponent(session.shell)}&token=${encodeURIComponent(token)}`
  const ws = new WebSocket(url)
  ws.binaryType = 'arraybuffer'
  runtime.ws = ws
  ws.onopen = () => {
    runtime.status = 'open'
    try {
      runtime.fit?.fit()
    } catch {}
    sendResize(id)
  }
  ws.onmessage = (ev) => {
    if (typeof ev.data === 'string') runtime.term?.write(ev.data)
    else runtime.term?.write(new Uint8Array(ev.data as ArrayBuffer))
  }
  ws.onclose = () => {
    runtime.status = 'closed'
    runtime.term?.write('\r\n\x1b[33m[连接已关闭]\x1b[0m\r\n')
  }
  ws.onerror = () => {
    runtime.status = 'closed'
  }
}

function sendResize(id: string) {
  const runtime = runtimes[id]
  if (!runtime?.term) return
  const ws = runtime.ws
  if (!ws || ws.readyState !== WebSocket.OPEN) return
  ws.send(JSON.stringify({ type: 'resize', cols: runtime.term.cols, rows: runtime.term.rows }))
}

function addSession(host?: Connection) {
  const id = makeId()
  const target = host || connections.value.find((c) => c.id === activeHostId.value) || connections.value[0]
  const title = target ? target.name : `会话 ${seq}`
  const session: Session = { id, title, shell: shell.value, hostId: target ? target.id : 'local' }
  runtimes[id] = { status: 'connecting' }
  sessions.push(session)
  activeId.value = id
  activeHostId.value = session.hostId
  nextTick(() => {
    const runtime = runtimes[id]
    if (runtime?.el && !runtime.term) initTerm(id)
  })
}

function connectHost(c: Connection) {
  if (!c.local) {
    ElMessage.warning('该节点尚未部署终端代理，远程 SSH 暂未开放；可在该节点安装子面板后使用其终端')
    return
  }
  activeHostId.value = c.id
  const existing = sessions.find((s) => s.hostId === c.id)
  if (existing) {
    activate(existing.id)
    return
  }
  addSession(c)
}

function closeSession(id: string) {
  const runtime = runtimes[id]
  if (runtime) {
    runtime.ws?.close()
    runtime.term?.dispose()
    delete runtimes[id]
  }
  const idx = sessions.findIndex((s) => s.id === id)
  if (idx >= 0) sessions.splice(idx, 1)
  if (activeId.value === id) {
    activeId.value = sessions.length ? sessions[Math.max(0, idx - 1)].id : ''
  }
  if (!sessions.length) addSession()
}

function activate(id: string) {
  activeId.value = id
  const session = sessions.find((s) => s.id === id)
  if (session) activeHostId.value = session.hostId
  nextTick(() => {
    const runtime = runtimes[id]
    try {
      runtime?.fit?.fit()
      runtime?.term?.focus()
    } catch {}
  })
}

function reconnect() {
  const id = activeId.value
  if (!id) return
  const runtime = runtimes[id]
  if (!runtime) return
  runtime.ws?.close()
  runtime.term?.reset()
  connect(id)
}

function clearScreen() {
  runtimes[activeId.value]?.term?.clear()
}

function sendCommand() {
  const text = command.value
  if (!text) return
  const runtime = runtimes[activeId.value]
  if (!runtime?.term) return
  runtime.term.write(text + '\r')
  command.value = ''
}

function onShellChange() {
  const session = sessions.find((s) => s.id === activeId.value)
  if (session) session.shell = shell.value
  reconnect()
}

async function loadConnections() {
  loadingConns.value = true
  try {
    const res = await api.nodes()
    remoteNodes.value = res.items || []
  } catch {
  } finally {
    loadingConns.value = false
  }
}

onMounted(async () => {
  await loadConnections()
  addSession()
  resizeObserver = new ResizeObserver(() => {
    for (const id of Object.keys(runtimes)) {
      try {
        runtimes[id].fit?.fit()
      } catch {}
    }
  })
  const el = document.querySelector('.panes')
  if (el) resizeObserver.observe(el)
})

onBeforeUnmount(() => {
  resizeObserver?.disconnect()
  for (const id of Object.keys(runtimes)) {
    runtimes[id].ws?.close()
    runtimes[id].term?.dispose()
  }
})
</script>

<style scoped lang="scss">
.terminal-page {
  display: flex;
  gap: 14px;
  height: calc(100vh - 100px);
  min-height: 480px;
}

.conn-panel {
  width: 262px;
  flex: 0 0 262px;
  display: flex;
  flex-direction: column;
  border: 1px solid var(--qd-border);
  border-radius: 12px;
  background: var(--qd-card-bg);
  overflow: hidden;

  &.collapsed {
    display: none;
  }
}

.conn-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  padding: 12px 14px 8px;

  strong {
    display: block;
    font-size: 14px;
  }

  span {
    font-size: 11.5px;
  }
}

.conn-head-actions {
  display: flex;
  gap: 6px;
}

.conn-search {
  padding: 0 12px 10px;
}

.conn-list {
  flex: 1;
  overflow-y: auto;
  padding: 0 8px 10px;
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.conn-item {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 9px 10px;
  border-radius: 10px;
  cursor: pointer;
  border: 1px solid transparent;

  &:hover {
    background: var(--qd-nav-hover-bg);
  }

  &.active {
    background: var(--qd-primary-soft);
    border-color: rgba(59, 130, 246, 0.35);
  }
}

.conn-icon {
  width: 30px;
  height: 30px;
  border-radius: 50%;
  display: grid;
  place-items: center;
  font-size: 12px;
  font-weight: 700;
  color: #fff;
  flex: 0 0 30px;
  background: linear-gradient(135deg, #f97316, #ef4444);

  &.on {
    background: linear-gradient(135deg, #22c55e, #0ea5e9);
  }
}

.conn-meta {
  flex: 1;
  min-width: 0;
}

.conn-name {
  font-size: 13px;
  font-weight: 500;
}

.conn-url {
  font-size: 11px;
  color: var(--qd-text-mute);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.conn-status {
  font-size: 10.5px;
  margin-top: 1px;
  color: var(--qd-text-mute);

  &.on {
    color: var(--qd-success);
  }
}

.conn-add {
  flex: 0 0 auto;
}

.conn-empty {
  padding: 20px 10px;
  text-align: center;
  color: var(--qd-text-mute);
  font-size: 12px;
}

.terminal-main {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  border: 1px solid var(--qd-border);
  border-radius: 12px;
  background: #0a0e16;
  overflow: hidden;
}

.top-bar {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 8px 10px;
  border-bottom: 1px solid var(--qd-border);
  background: var(--qd-card-bg);
}

.tabs {
  display: flex;
  gap: 4px;
  overflow-x: auto;
  flex: 1;
}

.tab {
  display: flex;
  align-items: center;
  gap: 7px;
  padding: 6px 11px;
  border-radius: 8px;
  font-size: 12.5px;
  color: var(--qd-text-dim);
  cursor: pointer;
  border: 1px solid transparent;
  white-space: nowrap;

  &:hover {
    background: var(--qd-nav-hover-bg);
  }

  &.active {
    color: var(--qd-text);
    background: var(--qd-card-hover);
    border-color: var(--qd-border);
  }

  .close {
    font-size: 12px;
    opacity: 0.5;

    &:hover {
      opacity: 1;
    }
  }
}

.top-actions {
  display: flex;
  align-items: center;
  gap: 6px;
}

.dot {
  width: 7px;
  height: 7px;
  border-radius: 50%;
  background: var(--qd-text-mute);
  flex: 0 0 7px;

  &.open {
    background: var(--qd-success);
    box-shadow: 0 0 6px rgba(52, 211, 153, 0.7);
  }

  &.connecting {
    background: var(--qd-warning);
  }

  &.closed {
    background: var(--qd-danger);
  }
}

.panes {
  flex: 1;
  min-height: 0;
}

.term-pane {
  width: 100%;
  height: 100%;
  padding: 8px 10px;

  :deep(.xterm) {
    height: 100%;
  }
}

.command-bar {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 10px 12px;
  border-top: 1px solid var(--qd-border);
  background: var(--qd-card-bg);

  .prompt-symbol {
    color: var(--qd-primary);
    font-weight: 700;
  }

  .size {
    font-size: 11px;
    margin-left: auto;
  }
}

@media (max-width: 900px) {
  .conn-panel {
    position: absolute;
    z-index: 5;
    height: calc(100vh - 140px);
    box-shadow: 0 10px 30px rgba(0, 0, 0, 0.25);
  }
}
</style>
