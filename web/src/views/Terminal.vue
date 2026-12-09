<template>
  <div class="qd-page terminal-page">
    <div class="qd-page-head">
      <div>
        <h2>终端</h2>
        <p>基于 WebSocket 的服务器 Shell，支持多会话</p>
      </div>
      <div class="head-actions">
        <el-select v-model="shell" size="small" style="width: 130px" @change="restart">
          <el-option label="sh" value="/bin/sh" />
          <el-option label="bash" value="/bin/bash" />
          <el-option label="ash" value="/bin/ash" />
        </el-select>
        <el-button size="small" @click="restart"><el-icon><RefreshRight /></el-icon>重连</el-button>
        <el-button size="small" @click="clear"><el-icon><Delete /></el-icon>清屏</el-button>
      </div>
    </div>

    <div class="qd-card terminal-card">
      <div class="term-status">
        <span class="dot" :class="status"></span>
        <span>{{ statusText }}</span>
        <span class="qd-dim qd-mono">{{ sizeText }}</span>
      </div>
      <div ref="termEl" class="term"></div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { Delete, RefreshRight } from '@element-plus/icons-vue'
import { Terminal } from '@xterm/xterm'
import { FitAddon } from '@xterm/addon-fit'
import { basePath } from '@/api/http'

const termEl = ref<HTMLDivElement>()
const shell = ref('/bin/sh')
const status = ref<'connecting' | 'open' | 'closed'>('connecting')
const sizeText = ref('')
let term: Terminal | null = null
let fit: FitAddon | null = null
let socket: WebSocket | null = null
let resizeObserver: ResizeObserver | null = null

const statusText = computed(() =>
  status.value === 'open' ? '已连接' : status.value === 'connecting' ? '连接中…' : '连接已断开'
)

function termTheme() {
  return {
    background: '#0a0e16',
    foreground: '#d7e0ee',
    cursor: '#3b82f6',
    selectionBackground: 'rgba(59,130,246,.35)',
    black: '#1b2230',
    red: '#f87171',
    green: '#34d399',
    yellow: '#fbbf24',
    blue: '#60a5fa',
    magenta: '#c084fc',
    cyan: '#22d3ee',
    white: '#e7eefb'
  }
}

function connect() {
  const token = localStorage.getItem('qd_token')
  if (!token) return
  const proto = location.protocol === 'https:' ? 'wss:' : 'ws:'
  const url = `${proto}//${location.host}${basePath()}api/terminal?shell=${encodeURIComponent(shell.value)}&token=${encodeURIComponent(token)}`
  status.value = 'connecting'
  socket = new WebSocket(url)
  socket.binaryType = 'arraybuffer'

  socket.onopen = () => {
    status.value = 'open'
    sendResize()
  }
  socket.onmessage = (ev) => {
    if (typeof ev.data === 'string') {
      term?.write(ev.data)
    } else {
      term?.write(new Uint8Array(ev.data as ArrayBuffer))
    }
  }
  socket.onclose = () => {
    status.value = 'closed'
    term?.write('\r\n\x1b[33m[连接已关闭]\x1b[0m\r\n')
  }
  socket.onerror = () => {
    status.value = 'closed'
  }
}

function sendResize() {
  if (!term || socket?.readyState !== WebSocket.OPEN) return
  const cols = term.cols
  const rows = term.rows
  sizeText.value = `${cols}×${rows}`
  socket.send(JSON.stringify({ type: 'resize', cols, rows }))
}

function restart() {
  socket?.close()
  term?.reset()
  socket = null
  connect()
}

function clear() {
  term?.clear()
}

onMounted(() => {
  if (!termEl.value) return
  term = new Terminal({
    fontFamily: "'JetBrains Mono', 'SFMono-Regular', Consolas, monospace",
    fontSize: 13,
    lineHeight: 1.35,
    cursorBlink: true,
    theme: termTheme(),
    scrollback: 3000,
    allowProposedApi: true
  })
  fit = new FitAddon()
  term.loadAddon(fit)
  term.open(termEl.value)
  fit.fit()
  term.onData((data) => {
    if (socket?.readyState === WebSocket.OPEN) {
      socket.send(new TextEncoder().encode(data))
    }
  })
  term.onResize(() => {
    sizeText.value = `${term!.cols}×${term!.rows}`
    sendResize()
  })
  resizeObserver = new ResizeObserver(() => {
    try {
      fit?.fit()
    } catch {}
  })
  resizeObserver.observe(termEl.value)
  connect()
  term.focus()
})

onBeforeUnmount(() => {
  resizeObserver?.disconnect()
  socket?.close()
  term?.dispose()
})
</script>

<style scoped lang="scss">
.head-actions {
  display: flex;
  gap: 10px;
}

.terminal-card {
  padding: 0;
  overflow: hidden;
  display: flex;
  flex-direction: column;
  height: calc(100vh - 220px);
  min-height: 380px;
}

.term-status {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 10px 16px;
  border-bottom: 1px solid var(--qd-border);
  font-size: 12px;
  color: var(--qd-text-dim);

  .dot {
    width: 8px;
    height: 8px;
    border-radius: 50%;
    background: var(--qd-text-mute);

    &.open {
      background: var(--qd-success);
      box-shadow: 0 0 8px rgba(52, 211, 153, 0.7);
    }

    &.connecting {
      background: var(--qd-warning);
    }

    &.closed {
      background: var(--qd-danger);
    }
  }

  .qd-mono {
    margin-left: auto;
    font-size: 11px;
  }
}

.term {
  flex: 1;
  min-height: 0;
  padding: 10px 12px;
  background: var(--qd-code-bg);

  :deep(.xterm) {
    height: 100%;
  }
}
</style>
