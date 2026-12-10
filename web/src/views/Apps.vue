<template>
  <div class="qd-page">
    <div class="qd-page-head">
      <div>
        <h2>应用市场</h2>
        <p>按需安装面板组件，未安装的模块不会影响面板运行</p>
      </div>
      <div class="head-actions">
        <span class="qd-dim installed-count">已安装 {{ installedCount }} / {{ items.length }}</span>
        <el-button size="small" @click="load" :loading="loadingList">
          <el-icon><Refresh /></el-icon>
        </el-button>
        <el-input v-model="keyword" size="small" placeholder="搜索应用" clearable style="width: 220px">
          <template #prefix><el-icon><Search /></el-icon></template>
        </el-input>
      </div>
    </div>

    <div class="cats">
      <button
        v-for="c in categories"
        :key="c.key"
        class="cat"
        :class="{ active: activeCat === c.key }"
        @click="activeCat = c.key"
      >
        {{ c.label }}
        <span class="count">{{ countOf(c.key) }}</span>
      </button>
    </div>

    <div class="app-grid">
      <div v-for="a in filtered" :key="a.key" class="app-card">
        <div class="app-head">
          <div class="app-icon" :class="a.installed ? 'on' : ''">
            <el-icon :size="20"><component :is="iconOf(a.icon)" /></el-icon>
          </div>
          <div class="app-title">
            <strong>{{ a.name }}</strong>
            <span class="qd-dim">{{ a.version }} · {{ a.size }}</span>
          </div>
          <span class="qd-pill" :class="a.installed ? 'ok' : 'off'">{{ a.installed ? '已安装' : '未安装' }}</span>
        </div>
        <p class="desc">{{ a.description }}</p>
        <div class="tags">
          <span v-for="t in a.tags || []" :key="t" class="tag">{{ t }}</span>
        </div>
        <div class="app-foot">
          <span class="qd-dim">需要 {{ a.requires?.length ? a.requires.join('、') : '无特殊依赖' }}</span>
          <el-button v-if="!a.installed" type="primary" size="small" :loading="installingKey === a.key" @click="install(a)">安装</el-button>
          <el-button v-else size="small" disabled>已就绪</el-button>
        </div>
      </div>
    </div>

    <div v-if="filtered.length === 0" class="empty">
      <el-empty description="没有匹配的应用" />
    </div>

    <el-dialog v-model="taskVisible" title="安装组件" width="640px" :close-on-click-modal="false">
      <div v-if="task" class="task">
        <div class="task-head">
          <span>{{ task.app_name }}</span>
          <el-tag :type="task.status === 'success' ? 'success' : task.status === 'failed' ? 'danger' : 'warning'" size="small">
            {{ statusText(task.status) }}
          </el-tag>
        </div>
        <pre ref="logEl" class="log">{{ task.log || '等待输出…' }}</pre>
      </div>
      <template #footer>
        <el-button @click="taskVisible = false">关闭</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, ref } from 'vue'
import {
  Box, Coin, Files, Folder, Grid, Monitor, Platform, Refresh, Search, Share, Tools, VideoCamera
} from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import { api, type AppItem } from '@/api'
import { useAppStore } from '@/stores/app'

const app = useAppStore()
const items = ref<AppItem[]>([])
const keyword = ref('')
const activeCat = ref('all')
const taskVisible = ref(false)
const task = ref<any>(null)
const logEl = ref<HTMLElement>()
const installingKey = ref('')
const loadingList = ref(false)
const installedCount = computed(() => items.value.filter((a) => a.installed).length)
let timer: number | undefined

const categories = [
  { key: 'all', label: '全部' },
  { key: 'web', label: 'Web' },
  { key: 'database', label: '数据库' },
  { key: 'container', label: '虚拟化' },
  { key: 'network', label: '网络' },
  { key: 'storage', label: '存储' },
  { key: 'remote', label: '远程' },
  { key: 'tool', label: '工具' }
]

const filtered = computed(() => {
  const kw = keyword.value.trim().toLowerCase()
  return items.value.filter((a) => {
    const catOk = activeCat.value === 'all' || a.category === activeCat.value
    const kwOk = !kw || a.name.toLowerCase().includes(kw) || a.description.toLowerCase().includes(kw)
    return catOk && kwOk
  })
})

function countOf(key: string) {
  if (key === 'all') return items.value.length
  return items.value.filter((a) => a.category === key).length
}

function iconOf(name: string) {
  const map: Record<string, any> = {
    globe: Monitor,
    database: Files,
    box: Box,
    cpu: VideoCamera,
    layers: Grid,
    share: Share,
    route: Share,
    folder: Folder,
    terminal: Platform,
    activity: Coin,
    tools: Tools
  }
  return map[name] || Box
}

function statusText(s: string) {
  return s === 'running' ? '安装中' : s === 'success' ? '安装完成' : s === 'failed' ? '安装失败' : s
}

async function load() {
  loadingList.value = true
  try {
    const res = await api.apps()
    items.value = res.items
  } finally {
    loadingList.value = false
  }
}

async function install(a: AppItem) {
  installingKey.value = a.key
  try {
    const t = await api.installApp(a.key)
    task.value = t
    taskVisible.value = true
    poll(t.id)
  } catch {
    installingKey.value = ''
  }
}

function poll(id: string) {
  if (timer) window.clearInterval(timer)
  timer = window.setInterval(async () => {
    try {
      const t = await api.appTask(id)
      task.value = t
      await nextTick()
      if (logEl.value) logEl.value.scrollTop = logEl.value.scrollHeight
      if (t.status !== 'running') {
        window.clearInterval(timer)
        installingKey.value = ''
        await app.refresh()
        await load()
        if (t.status === 'success') {
          ElMessage.success(`${t.app_name} 安装完成`)
        } else {
          const last = (t.log || '').trim().split('\n').filter(Boolean).slice(-1)[0]
          ElMessage.error(last || `${t.app_name} 安装失败`)
        }
      }
    } catch {
      if (timer) window.clearInterval(timer)
    }
  }, 1500)
}

onBeforeUnmount(() => {
  if (timer) window.clearInterval(timer)
})

load().catch(() => {})
</script>

<style scoped lang="scss">
.head-actions {
  display: flex;
  align-items: center;
  gap: 10px;
}

.installed-count {
  font-size: 12px;
}

.cats {
  display: flex;
  gap: 8px;
  flex-wrap: wrap;
}

.cat {
  border: 1px solid var(--qd-border);
  background: transparent;
  color: var(--qd-text-dim);
  padding: 7px 14px;
  border-radius: 999px;
  font-size: 12.5px;
  cursor: pointer;
  display: inline-flex;
  align-items: center;
  gap: 6px;
  transition: all 0.18s;

  &:hover {
    color: var(--qd-text);
    border-color: var(--qd-border-strong);
  }

  &.active {
    color: #fff;
    background: linear-gradient(135deg, rgba(59, 130, 246, 0.9), rgba(37, 99, 235, 0.9));
    border-color: transparent;
  }

  .count {
    font-size: 11px;
    opacity: 0.7;
  }
}

.app-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(300px, 1fr));
  gap: 16px;
}

.app-card {
  background: var(--qd-card-bg);
  border: 1px solid var(--qd-border);
  border-radius: 12px;
  padding: 18px;
  display: flex;
  flex-direction: column;
  gap: 12px;
  transition: all 0.2s;

  &:hover {
    border-color: var(--qd-border-strong);
    transform: translateY(-2px);
  }
}

.app-head {
  display: flex;
  align-items: center;
  gap: 12px;
}

.app-icon {
  width: 40px;
  height: 40px;
  border-radius: 11px;
  display: grid;
  place-items: center;
  background: linear-gradient(135deg, rgba(148, 163, 184, 0.18), rgba(148, 163, 184, 0.08));
  color: var(--qd-text-dim);

  &.on {
    background: linear-gradient(135deg, rgba(59, 130, 246, 0.25), rgba(34, 211, 238, 0.18));
    color: #93c5fd;
  }
}

.app-title {
  display: flex;
  flex-direction: column;
  gap: 3px;
  flex: 1;
  min-width: 0;

  strong {
    font-size: 14.5px;
  }

  span {
    font-size: 11.5px;
  }
}

.desc {
  margin: 0;
  color: var(--qd-text-dim);
  font-size: 12.5px;
  line-height: 1.6;
  min-height: 40px;
}

.tags {
  display: flex;
  gap: 6px;
  flex-wrap: wrap;
}

.tag {
  font-size: 11px;
  padding: 1px 8px;
  border-radius: 6px;
  background: rgba(255, 255, 255, 0.04);
  color: var(--qd-text-mute);
}

.app-foot {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  border-top: 1px solid var(--qd-border);
  padding-top: 12px;
  margin-top: auto;

  .qd-dim {
    font-size: 11.5px;
  }
}

.task-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 10px;
  font-size: 13px;
}

.log {
  margin: 0;
  height: 300px;
  overflow: auto;
  background: var(--qd-code-bg);
  border: 1px solid var(--qd-border);
  border-radius: 10px;
  padding: 12px;
  font-family: 'JetBrains Mono', monospace;
  font-size: 12px;
  line-height: 1.65;
  color: #b6c2d4;
  white-space: pre-wrap;
  word-break: break-all;
}

.empty {
  padding: 40px 0;
}
</style>
