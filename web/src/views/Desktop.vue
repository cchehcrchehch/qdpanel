<template>
  <div class="shell">
    <div class="desktop" @contextmenu.prevent="openCtx" @click="onDeskClick">
      <div class="wall">
        <div class="wall-glow a"></div>
        <div class="wall-glow b"></div>
      </div>

      <div class="desk-icons" :style="{ minHeight: deskIconsHeight + 'px' }">
        <div
          v-for="(item, i) in apps"
          :key="item.path"
          class="desk-icon"
          :class="{ dragging: iconDrag && iconDrag.path === item.path && iconDrag.moved }"
          :style="{ left: posOf(item.path, i).x + 'px', top: posOf(item.path, i).y + 'px' }"
          @pointerdown="startIconDrag($event, item.path, i)"
          @click.stop="onIconClick(item)"
        >
          <div class="desk-tile" :style="{ backgroundImage: item.color }">
            <el-icon :size="22"><component :is="item.icon" /></el-icon>
          </div>
          <span>{{ item.label }}</span>
        </div>
      </div>

      <div class="desk-files">
        <div v-for="f in deskFiles" :key="f.path" class="desk-file" @click.stop="openDeskFile(f)">
          <div class="desk-tile file" :class="{ dir: f.is_dir }">
            <el-icon :size="22"><Folder v-if="f.is_dir" /><Document v-else /></el-icon>
          </div>
          <span>{{ f.name }}</span>
        </div>
      </div>

      <div
        v-for="w in windows"
        :key="w.id"
        class="win"
        :class="{ maximized: w.max, minimized: w.min, focused: w.z === topZ, moving: dragging === w.id }"
        :style="winStyle(w)"
        @mousedown="focus(w)"
      >
        <div class="win-bar" @pointerdown.stop="startDrag($event, w)" @dblclick.stop="toggleMax(w)">
          <span class="win-ico" :style="{ background: w.color }">
            <el-icon :size="12"><component :is="w.icon" /></el-icon>
          </span>
          <span class="win-title">{{ w.title }}</span>
          <div class="win-actions">
            <button class="wbtn" title="最小化" @click.stop="minimize(w)">–</button>
            <button class="wbtn" title="最大化" @click.stop="toggleMax(w)">{{ w.max ? '❐' : '□' }}</button>
            <button class="wbtn close" title="关闭" @click.stop="closeWin(w)">✕</button>
          </div>
        </div>
        <div class="win-content">
          <component :is="w.comp" />
        </div>
        <template v-if="!w.max">
          <div class="rz n" @pointerdown.stop="startResize($event, w, 'n')"></div>
          <div class="rz s" @pointerdown.stop="startResize($event, w, 's')"></div>
          <div class="rz e" @pointerdown.stop="startResize($event, w, 'e')"></div>
          <div class="rz w" @pointerdown.stop="startResize($event, w, 'w')"></div>
          <div class="rz ne" @pointerdown.stop="startResize($event, w, 'ne')"></div>
          <div class="rz nw" @pointerdown.stop="startResize($event, w, 'nw')"></div>
          <div class="rz se" @pointerdown.stop="startResize($event, w, 'se')"></div>
          <div class="rz sw" @pointerdown.stop="startResize($event, w, 'sw')"></div>
        </template>
      </div>
    </div>

    <div v-if="ctx.visible" class="ctx-menu" :style="{ left: ctx.x + 'px', top: ctx.y + 'px' }" @click.stop>
      <div class="ctx-item" @click="ctxMkdir"><el-icon><FolderAdd /></el-icon>新建文件夹</div>
      <div class="ctx-item" @click="ctxTouch"><el-icon><DocumentAdd /></el-icon>新建文本文件</div>
      <div class="ctx-sep"></div>
      <div class="ctx-item" @click="ctxArrange"><el-icon><Grid /></el-icon>整理图标</div>
      <div class="ctx-item" @click="ctxRefresh"><el-icon><Refresh /></el-icon>刷新</div>
    </div>

    <div class="status-widget" @click="openStatusWidget">
      <div class="sw-head">
        <span class="dot" :class="online ? 'on' : ''"></span>
        <span>本机状态</span>
        <span class="sw-nodes">{{ nodeCount }} 节点</span>
      </div>
      <div class="sw-row">
        <span>CPU</span>
        <b>{{ widgetCpu }}</b>
        <div class="sw-bar"><i :style="{ width: widgetCpuRaw + '%' }"></i></div>
      </div>
      <div class="sw-row">
        <span>内存</span>
        <b>{{ widgetMem }}</b>
      </div>
      <div class="sw-row">
        <span>磁盘</span>
        <b>{{ widgetDisk }}</b>
      </div>
    </div>

    <div class="taskbar">
      <button class="start-btn" :class="{ open: startVisible }" @click.stop="startVisible = !startVisible">Q</button>
      <div class="tasks">
        <button
          v-for="w in windows"
          :key="w.id"
          class="task"
          :class="{ active: w.z === topZ && !w.min }"
          @click.stop="w.min ? restore(w) : w.z === topZ ? minimize(w) : focus(w)"
        >
          <el-icon :size="13"><component :is="w.icon" /></el-icon>
          <span>{{ w.title }}</span>
        </button>
      </div>
      <div class="tray">
        <span class="dot" :class="online ? 'on' : ''"></span>
        <span class="tray-time">{{ clock.text }}</span>
        <el-button size="small" text class="classic" @click="toClassic">经典模式</el-button>
      </div>
    </div>

    <div v-if="startVisible" class="start-menu" @click.stop>
      <div class="start-head">
        <div class="start-logo">Q</div>
        <div>
          <strong>{{ panelTitle }}</strong>
          <div class="sub">{{ hostname || '本机' }} · v{{ version }}</div>
        </div>
      </div>
      <div class="start-grid">
        <div v-for="item in allApps" :key="item.path" class="start-item" @click="openWindow(item)">
          <div class="start-tile" :style="{ background: item.color }">
            <el-icon :size="19"><component :is="item.icon" /></el-icon>
          </div>
          <span>{{ item.label }}</span>
        </div>
      </div>
      <div class="start-foot">
        <el-button size="small" text @click="toClassic">切换回经典模式</el-button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, defineAsyncComponent, defineComponent, h, onBeforeUnmount, onMounted, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import {
  Box, Compass, Document, DocumentAdd, Folder, FolderAdd, Grid, Lock, MagicStick, Monitor,
  Odometer, Platform, Link as LinkIcon, Refresh, Setting, UserFilled
} from '@element-plus/icons-vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { api } from '@/api'
import { useAppStore } from '@/stores/app'
import { useAuthStore } from '@/stores/auth'

const router = useRouter()
const app = useAppStore()
const auth = useAuthStore()

const LoadingBox = defineComponent({
  setup() {
    return () =>
      h('div', { class: 'win-loading' }, [
        h('span', { class: 'win-spinner' }),
        h('span', null, '正在加载页面…')
      ])
  }
})

const ErrorBox = defineComponent({
  setup() {
    return () =>
      h('div', { class: 'win-loading error' }, [
        h('div', null, '页面加载失败，可能是资源未更新或请求异常'),
        h(
          'button',
          { class: 'retry-btn', onClick: () => location.reload() },
          '重新加载'
        )
      ])
  }
})

function asyncView(loader: () => Promise<any>) {
  return defineAsyncComponent({
    loader,
    loadingComponent: LoadingBox,
    errorComponent: ErrorBox,
    delay: 120,
    timeout: 20000,
    onError(_err, retry, fail, attempts) {
      if (attempts <= 2) {
        retry()
      } else {
        fail()
      }
    }
  })
}

const viewMap: Record<string, any> = {
  '/overview': asyncView(() => import('@/views/Overview.vue')),
  '/files': asyncView(() => import('@/views/Files.vue')),
  '/terminal': asyncView(() => import('@/views/Terminal.vue')),
  '/containers': asyncView(() => import('@/views/Containers.vue')),
  '/vms': asyncView(() => import('@/views/VirtualMachines.vue')),
  '/nodes': asyncView(() => import('@/views/Nodes.vue')),
  '/cluster-monitor': asyncView(() => import('@/views/ClusterMonitor.vue')),
  '/websites': asyncView(() => import('@/views/Websites.vue')),
  '/apps': asyncView(() => import('@/views/Apps.vue')),
  '/ai': asyncView(() => import('@/views/AiAgent.vue')),
  '/security': asyncView(() => import('@/views/Security.vue')),
  '/settings': asyncView(() => import('@/views/Settings.vue')),
  '/profile': asyncView(() => import('@/views/Profile.vue'))
}

interface Win {
  id: number
  path: string
  title: string
  icon: any
  color: string
  comp: any
  x: number
  y: number
  w: number
  h: number
  z: number
  min: boolean
  max: boolean
}

const windows = reactive<Win[]>([])
const startVisible = ref(false)
const online = ref(true)
const nodeCount = ref(0)
const widgetCpu = ref('—')
const widgetCpuRaw = ref(0)
const widgetMem = ref('—')
const widgetDisk = ref('—')
let widgetTimer: number | undefined
const version = ref('1.0.0')
const hostname = ref('')
const clock = reactive({ text: '' })

const ICON_COL_W = 94
const ICON_ROW_H = 102
const ICON_COLS = 6
const iconCols = ref(6)
const deskIconsHeight = computed(() => Math.ceil(apps.value.length / iconCols.value) * 102 + 8)

function computeCols() {
  const w = window.innerWidth
  iconCols.value = w < 480 ? 3 : w < 640 ? 4 : w < 900 ? 5 : 6
}
const ICON_KEY = 'qd_desk_icon_pos'
const DESK_DIR = '/root/Desktop'
const deskFiles = ref<any[]>([])
const ctx = reactive({ visible: false, x: 0, y: 0 })
const dragging = ref(0)
const iconPos = reactive<Record<string, { x: number; y: number }>>({})
let iconDrag: { path: string; sx: number; sy: number; ox: number; oy: number; moved: boolean } | null = null
let suppressIconClick = false

let seq = 0
let zTop = 10
let drag: { win: Win; dx: number; dy: number } | null = null
let monTimer: number | undefined
let clockTimer: number | undefined

const isAdmin = computed(() => auth.user?.role === 'admin')
const vmVisible = computed(() => app.compatible('kvm') || app.virtualized || app.nested.supported || app.compatible('nested'))
const panelTitle = computed(() => app.settings?.panel_title || 'QdPanel')

const allApps = computed(() => {
  const list: any[] = [
    { path: '/overview', label: '首页', icon: Grid, color: 'linear-gradient(135deg,#2f6bff,#22d3ee)' },
    { path: '/files', label: '文件', icon: Folder, color: 'linear-gradient(135deg,#f59e0b,#fbbf24)' },
    { path: '/terminal', label: '终端', icon: Platform, color: 'linear-gradient(135deg,#059669,#34d399)' },
    { path: '/containers', label: '容器', icon: Box, color: 'linear-gradient(135deg,#0284c7,#38bdf8)' },
    { path: '/vms', label: '虚拟机', icon: Monitor, color: 'linear-gradient(135deg,#4f46e5,#818cf8)' },
    { path: '/nodes', label: '集群管理', icon: Compass, color: 'linear-gradient(135deg,#16a34a,#4ade80)' },
    { path: '/cluster-monitor', label: '集群监控', icon: Odometer, color: 'linear-gradient(135deg,#0ea5a4,#2dd4bf)' },
    { path: '/websites', label: '网站', icon: LinkIcon, color: 'linear-gradient(135deg,#d97706,#fbbf24)' },
    { path: '/apps', label: '应用中心', icon: Document, color: 'linear-gradient(135deg,#7c3aed,#a78bfa)' },
    { path: '/ai', label: 'AI 助手', icon: MagicStick, color: 'linear-gradient(135deg,#db2777,#f472b6)' }
  ]
  const filtered = list.filter((item) => {
    if (item.path === '/nodes' || item.path === '/cluster-monitor') return isAdmin.value && app.proMode
    if (item.path === '/vms') return vmVisible.value
    return true
  })
  if (isAdmin.value) {
    filtered.push({ path: '/security', label: '安全', icon: Lock, color: 'linear-gradient(135deg,#dc2626,#f87171)' })
    filtered.push({ path: '/settings', label: '设置', icon: Setting, color: 'linear-gradient(135deg,#475569,#94a3b8)' })
  }
  filtered.push({ path: '/profile', label: '账户', icon: UserFilled, color: 'linear-gradient(135deg,#64748b,#cbd5e1)' })
  return filtered
})

const apps = computed(() => allApps.value.slice(0, 10))

const topZ = computed(() => {
  const visible = windows.filter((w) => !w.min)
  return visible.length ? Math.max(...visible.map((w) => w.z)) : 0
})

const openWindowCount = computed(() => windows.filter((w) => !w.min).length)

function winStyle(w: Win) {
  if (w.min) {
    return { display: 'none' }
  }
  if (w.max) {
    return { left: '0px', top: '0px', width: '100%', height: 'calc(100% - 52px)', zIndex: w.z }
  }
  return { left: `${w.x}px`, top: `${w.y}px`, width: `${w.w}px`, height: `${w.h}px`, zIndex: w.z }
}

function posOf(path: string, index: number) {
  if (iconPos[path]) return iconPos[path]
  const col = Math.floor(index / iconCols.value)
  const row = index % iconCols.value
  return { x: col * ICON_COL_W, y: row * ICON_ROW_H }
}

function loadIconPos() {
  try {
    const raw = localStorage.getItem(ICON_KEY)
    if (!raw) return
    const saved = JSON.parse(raw)
    for (const key of Object.keys(saved)) {
      if (typeof saved[key]?.x === 'number' && typeof saved[key]?.y === 'number') {
        iconPos[key] = saved[key]
      }
    }
  } catch {}
}

function saveIconPos() {
  try {
    localStorage.setItem(ICON_KEY, JSON.stringify(iconPos))
  } catch {}
}

function startIconDrag(e: PointerEvent, path: string, index: number) {
  if (e.button !== 0) return
  const pos = posOf(path, index)
  iconDrag = { path, sx: e.clientX, sy: e.clientY, ox: pos.x, oy: pos.y, moved: false }
  window.addEventListener('pointermove', onIconMove)
  window.addEventListener('pointerup', endIconDrag)
}

function onIconMove(e: PointerEvent) {
  if (!iconDrag) return
  const dx = e.clientX - iconDrag.sx
  const dy = e.clientY - iconDrag.sy
  if (!iconDrag.moved && Math.abs(dx) < 4 && Math.abs(dy) < 4) return
  iconDrag.moved = true
  const maxX = Math.max(0, window.innerWidth - 120)
  const maxY = Math.max(0, window.innerHeight - 180)
  iconPos[iconDrag.path] = {
    x: Math.max(0, Math.min(maxX, iconDrag.ox + dx)),
    y: Math.max(0, Math.min(maxY, iconDrag.oy + dy))
  }
}

function endIconDrag() {
  if (iconDrag?.moved) {
    const pos = iconPos[iconDrag.path]
    if (pos) {
      const col = Math.max(0, Math.min(iconCols.value - 1, Math.round(pos.x / ICON_COL_W)))
      const row = Math.max(0, Math.round(pos.y / ICON_ROW_H))
      iconPos[iconDrag.path] = nearestFreeCell(col, row, iconDrag.path)
    }
    saveIconPos()
    suppressIconClick = true
    window.setTimeout(() => (suppressIconClick = false), 0)
  }
  iconDrag = null
  window.removeEventListener('pointermove', onIconMove)
  window.removeEventListener('pointerup', endIconDrag)
}

function cellTaken(col: number, row: number, exclude: string) {
  const x = col * ICON_COL_W
  const y = row * ICON_ROW_H
  return apps.value.some((item: any, i: number) => {
    if (item.path === exclude) return false
    const p = posOf(item.path, i)
    return p.x === x && p.y === y
  })
}

function nearestFreeCell(col: number, row: number, exclude: string) {
  const maxRow = 8
  if (!cellTaken(col, row, exclude)) return { x: col * ICON_COL_W, y: row * ICON_ROW_H }
  for (let radius = 1; radius <= 12; radius++) {
    for (let dc = -radius; dc <= radius; dc++) {
      for (let dr = -radius; dr <= radius; dr++) {
        if (Math.abs(dc) !== radius && Math.abs(dr) !== radius) continue
        const c = col + dc
        const r = row + dr
        if (c < 0 || c >= iconCols.value || r < 0 || r > maxRow) continue
        if (!cellTaken(c, r, exclude)) return { x: c * ICON_COL_W, y: r * ICON_ROW_H }
      }
    }
  }
  return { x: col * ICON_COL_W, y: row * ICON_ROW_H }
}

function onIconClick(item: any) {
  if (suppressIconClick) return
  openWindow(item)
}

function onDeskClick() {
  startVisible.value = false
  ctx.visible = false
}

async function ensureDeskDir() {
  try {
    await api.filesMkdir(DESK_DIR)
  } catch {}
}

async function loadDeskFiles() {
  try {
    await ensureDeskDir()
    const res = await api.filesList(DESK_DIR)
    deskFiles.value = (res.entries || []).slice(0, 30)
  } catch {
    deskFiles.value = []
  }
}

function openDeskFile(f: any) {
  openWindow({ path: '/files', label: '文件管理', icon: Folder, color: 'linear-gradient(135deg,#f59e0b,#fbbf24)' })
}

function openCtx(e: MouseEvent) {
  ctx.visible = true
  ctx.x = Math.min(e.clientX, window.innerWidth - 230)
  ctx.y = Math.min(e.clientY, window.innerHeight - 300)
}

async function ctxMkdir() {
  ctx.visible = false
  try {
    const { value } = await ElMessageBox.prompt('文件夹名称', '新建文件夹', {
      inputPattern: /^[^/\\]+$/,
      inputErrorMessage: '名称不能包含斜杠'
    })
    await api.filesMkdir(`${DESK_DIR}/${value}`)
    ElMessage.success('已创建文件夹')
    await loadDeskFiles()
  } catch {}
}

async function ctxTouch() {
  ctx.visible = false
  try {
    const { value } = await ElMessageBox.prompt('文件名（无需扩展名）', '新建文本文件', {
      inputValue: '新建文本文档',
      inputPattern: /^[^/\\]+$/,
      inputErrorMessage: '名称不能包含斜杠'
    })
    const name = value.endsWith('.txt') ? value : `${value}.txt`
    await api.filesTouch(`${DESK_DIR}/${name}`)
    ElMessage.success('已创建文件')
    await loadDeskFiles()
  } catch {}
}

function ctxArrange() {
  ctx.visible = false
  for (const key of Object.keys(iconPos)) delete iconPos[key]
  try {
    localStorage.removeItem(ICON_KEY)
  } catch {}
  ElMessage.success('图标已整理')
}

function ctxRefresh() {
  ctx.visible = false
  loadDeskFiles()
}

function openWindow(item: any) {
  startVisible.value = false
  const comp = viewMap[item.path]
  if (!comp) return
  const existing = windows.find((w) => w.path === item.path)
  if (existing) {
    existing.min = false
    focus(existing)
    return
  }
  seq += 1
  const offset = (seq - 1) % 6
  const vw = window.innerWidth
  const vh = window.innerHeight
  const width = Math.min(920, Math.max(360, vw - 160))
  const height = Math.min(620, Math.max(320, vh - 160))
  windows.push({
    id: seq,
    path: item.path,
    title: item.label,
    icon: item.icon,
    color: item.color,
    comp,
    x: Math.max(20, Math.round((vw - width) / 2) + offset * 18),
    y: Math.max(16, Math.round((vh - height) / 2) - 20 + offset * 16),
    w: width,
    h: height,
    z: ++zTop,
    min: false,
    max: false
  })
}

function focus(w: Win) {
  if (w.z !== zTop) w.z = ++zTop
}

function minimize(w: Win) {
  w.min = true
}

function restore(w: Win) {
  w.min = false
  w.z = ++zTop
  window.dispatchEvent(new Event('resize'))
}

function toggleMax(w: Win) {
  w.max = !w.max
  w.z = ++zTop
  window.setTimeout(() => window.dispatchEvent(new Event('resize')), 60)
}

function closeWin(w: Win) {
  const idx = windows.findIndex((x) => x.id === w.id)
  if (idx >= 0) windows.splice(idx, 1)
}

function startDrag(e: PointerEvent, w: Win) {
  if (w.max) return
  e.preventDefault()
  focus(w)
  dragging.value = w.id
  drag = { win: w, dx: e.clientX - w.x, dy: e.clientY - w.y }
  window.addEventListener('pointermove', onDrag)
  window.addEventListener('pointerup', endDrag)
  window.addEventListener('pointercancel', endDrag)
}

function onDrag(e: PointerEvent) {
  if (!drag) return
  const w = drag.win
  w.x = Math.round(Math.max(-w.w + 120, Math.min(window.innerWidth - 120, e.clientX - drag.dx)))
  w.y = Math.round(Math.max(0, Math.min(window.innerHeight - 120, e.clientY - drag.dy)))
}

function endDrag() {
  drag = null
  dragging.value = 0
  window.removeEventListener('pointermove', onDrag)
  window.removeEventListener('pointerup', endDrag)
  window.removeEventListener('pointercancel', endDrag)
}

let resizeState: {
  win: Win
  dir: string
  sx: number
  sy: number
  ox: number
  oy: number
  ow: number
  oh: number
} | null = null

function startResize(e: PointerEvent, w: Win, dir: string) {
  if (w.max) return
  e.preventDefault()
  focus(w)
  resizeState = { win: w, dir, sx: e.clientX, sy: e.clientY, ox: w.x, oy: w.y, ow: w.w, oh: w.h }
  window.addEventListener('pointermove', onResize)
  window.addEventListener('pointerup', endResize)
  window.addEventListener('pointercancel', endResize)
}

function onResize(e: PointerEvent) {
  const s = resizeState
  if (!s) return
  const dx = e.clientX - s.sx
  const dy = e.clientY - s.sy
  const minW = 320
  const minH = 220
  let x = s.ox
  let y = s.oy
  let w = s.ow
  let h = s.oh
  if (s.dir.includes('e')) w = Math.max(minW, s.ow + dx)
  if (s.dir.includes('s')) h = Math.max(minH, s.oh + dy)
  if (s.dir.includes('w')) {
    w = Math.max(minW, s.ow - dx)
    x = s.ox + (s.ow - w)
  }
  if (s.dir.includes('n')) {
    h = Math.max(minH, s.oh - dy)
    y = s.oy + (s.oh - h)
  }
  s.win.x = Math.round(x)
  s.win.y = Math.round(y)
  s.win.w = Math.round(w)
  s.win.h = Math.round(h)
}

function endResize() {
  resizeState = null
  window.removeEventListener('pointermove', onResize)
  window.removeEventListener('pointerup', endResize)
  window.removeEventListener('pointercancel', endResize)
  window.dispatchEvent(new Event('resize'))
}

function tickClock() {
  const d = new Date()
  const pad = (n: number) => String(n).padStart(2, '0')
  clock.text = `${pad(d.getHours())}:${pad(d.getMinutes())}  ${d.getFullYear()}/${pad(d.getMonth() + 1)}/${pad(d.getDate())}`
}

async function loadOverview() {
  try {
    const data = await api.overview()
    online.value = true
    const cpu = data.cpu?.available === false ? null : data.cpu?.usage
    widgetCpu.value = cpu === null ? '受限' : `${(cpu || 0).toFixed(0)}%`
    widgetCpuRaw.value = Math.min(100, Math.round(cpu || 0))
    widgetMem.value = data.mem?.total ? `${(data.mem.usage || 0).toFixed(1)}%` : '—'
    const root = (data.disks || []).find((d: any) => d.mount === '/') || (data.disks || [])[0]
    widgetDisk.value = root && root.total ? `${(root.usage || 0).toFixed(1)}%` : '—'
  } catch {
    online.value = false
  }
}

async function loadNodeCount() {
  try {
    const res = await api.nodes()
    nodeCount.value = (res.items || []).length
  } catch {}
}

function openStatusWidget() {
  openWindow({ path: '/cluster-monitor', label: '集群监控', icon: Odometer, color: 'linear-gradient(135deg,#0ea5a4,#2dd4bf)' })
}

function toClassic() {
  router.push('/overview')
}

onMounted(async () => {
  if (!app.loaded) await app.load().catch(() => {})
  computeCols()
  window.addEventListener('resize', computeCols)
  loadIconPos()
  loadDeskFiles()
  tickClock()
  clockTimer = window.setInterval(tickClock, 15000)
  await loadOverview()
  loadNodeCount()
  monTimer = window.setInterval(loadOverview, 5000)
  widgetTimer = window.setInterval(loadNodeCount, 20000)
  api
    .systemInfo()
    .then((info) => {
      version.value = info.version
      hostname.value = info.hostname
    })
    .catch(() => {})
})

onBeforeUnmount(() => {
  window.removeEventListener('resize', computeCols)
  if (clockTimer) window.clearInterval(clockTimer)
  if (monTimer) window.clearInterval(monTimer)
  if (widgetTimer) window.clearInterval(widgetTimer)
})
</script>

<style scoped lang="scss">
.shell {
  position: fixed;
  inset: 0;
  background: #f2f5fa;
  color: #1f2937;
  font-family: -apple-system, 'PingFang SC', 'Microsoft YaHei', 'Segoe UI', sans-serif;
  overflow: hidden;
}

.desktop {
  position: absolute;
  inset: 0 0 52px;
}

.wall {
  position: absolute;
  inset: 0;
  z-index: 0;
  background: linear-gradient(160deg, #eef4ff 0%, #f7f9fd 45%, #eaf7f6 100%);

  .wall-glow {
    position: absolute;
    border-radius: 50%;
    filter: blur(80px);
    opacity: 0.6;
  }

  .a {
    width: 520px;
    height: 420px;
    top: -120px;
    right: -60px;
    background: radial-gradient(circle, rgba(59, 130, 246, 0.28), transparent 65%);
  }

  .b {
    width: 480px;
    height: 420px;
    bottom: -140px;
    left: -40px;
    background: radial-gradient(circle, rgba(34, 211, 238, 0.22), transparent 65%);
  }
}

.desk-icons {
  position: absolute;
  inset: 22px;
  pointer-events: none;
}

.desk-icon {
  pointer-events: auto;
  position: absolute;
  width: 84px;
  height: 88px;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 7px;
  padding: 6px 2px;
  border-radius: 12px;
  cursor: default;
  user-select: none;
  touch-action: none;
  transition: left 0.12s ease, top 0.12s ease;

  &:hover {
    background: rgba(255, 255, 255, 0.7);
  }

  &.dragging {
    z-index: 50;
    background: rgba(255, 255, 255, 0.9);
    box-shadow: 0 10px 24px rgba(15, 23, 42, 0.16);
    cursor: grabbing;
    transition: none;
  }

  span {
    position: relative;
    z-index: 1;
    font-size: 11.5px;
    color: #374151;
  }
}

.desk-tile {
  position: relative;
  z-index: 1;
  width: 50px;
  height: 50px;
  border-radius: 14px;
  display: grid;
  place-items: center;
  color: #fff;
  background-color: #3b82f6;
  background-image: linear-gradient(135deg, #3b82f6, #22d3ee);
  box-shadow: 0 10px 22px rgba(15, 23, 42, 0.18), inset 0 0 0 1px rgba(255, 255, 255, 0.18);
}

.desk-files {
  position: absolute;
  left: 620px;
  top: 0;
  width: 360px;
  display: grid;
  grid-template-columns: repeat(auto-fill, 84px);
  grid-auto-rows: 88px;
  gap: 14px 10px;
  pointer-events: none;

  > * {
    pointer-events: auto;
  }
}

.desk-file {
  width: 84px;
  height: 88px;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 7px;
  padding: 6px 2px;
  border-radius: 12px;
  cursor: pointer;
  user-select: none;

  &:hover {
    background: rgba(255, 255, 255, 0.7);
  }

  span {
    font-size: 11px;
    color: #374151;
    max-width: 80px;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
}

.desk-tile.file {
  background-color: #64748b;
  background-image: linear-gradient(135deg, #64748b, #94a3b8);

  &.dir {
    background-color: #f59e0b;
    background-image: linear-gradient(135deg, #f59e0b, #fbbf24);
  }
}

.ctx-menu {
  position: fixed;
  z-index: 100002;
  min-width: 190px;
  padding: 6px;
  background: #fff;
  border: 1px solid #e6ebf3;
  border-radius: 10px;
  box-shadow: 0 16px 40px rgba(15, 23, 42, 0.18);
}

.ctx-item {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 8px 10px;
  border-radius: 7px;
  font-size: 12.5px;
  color: #374151;
  cursor: pointer;

  &:hover {
    background: #eef2f9;
  }
}

.ctx-sep {
  height: 1px;
  margin: 5px 6px;
  background: #eef1f6;
}

@media (max-width: 1100px) {
  .desktop {
    overflow-y: auto;
    padding: 0 0 76px;
  }

  .desk-icons {
    position: relative;
    z-index: 2;
    inset: auto;
    margin: 14px 16px 0;
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(76px, 1fr));
    grid-auto-rows: 92px;
    gap: 10px 8px;
    min-height: 0 !important;
  }

  .desk-icon {
    position: static !important;
    width: auto;
    height: auto;
    min-width: 0;
  }

  .desk-files {
    position: relative;
    z-index: 2;
    width: auto;
    margin: 10px 16px 90px;
    grid-template-columns: repeat(auto-fill, minmax(76px, 1fr));
    grid-auto-rows: 82px;
    max-height: none;
  }

  .status-widget {
    display: none;
  }
}

.win {
  position: absolute;
  display: flex;
  flex-direction: column;
  min-width: 320px;
  min-height: 220px;
  background: #fff;
  border-radius: 12px;
  border: 1px solid #e5eaf3;
  box-shadow: 0 22px 60px rgba(15, 23, 42, 0.18);
  overflow: hidden;
  touch-action: none;

  &.focused {
    box-shadow: 0 26px 70px rgba(15, 23, 42, 0.26);
  }

  &.maximized {
    border-radius: 0;
  }

  &.moving {
    opacity: 0.94;
  }
}

.rz {
  position: absolute;
  z-index: 5;
  touch-action: none;

  &.n,
  &.s {
    left: 10px;
    right: 10px;
    height: 6px;
    cursor: ns-resize;
  }

  &.n {
    top: -3px;
  }

  &.s {
    bottom: -3px;
  }

  &.e,
  &.w {
    top: 10px;
    bottom: 10px;
    width: 6px;
    cursor: ew-resize;
  }

  &.e {
    right: -3px;
  }

  &.w {
    left: -3px;
  }

  &.ne,
  &.nw,
  &.se,
  &.sw {
    width: 14px;
    height: 14px;
  }

  &.ne {
    top: -5px;
    right: -5px;
    cursor: nesw-resize;
  }

  &.sw {
    bottom: -5px;
    left: -5px;
    cursor: nesw-resize;
  }

  &.nw {
    top: -5px;
    left: -5px;
    cursor: nwse-resize;
  }

  &.se {
    bottom: -5px;
    right: -5px;
    cursor: nwse-resize;
  }
}

.win-bar {
  height: 38px;
  flex: 0 0 38px;
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 0 8px 0 10px;
  background: #f7f9fc;
  border-bottom: 1px solid #eceff5;
  cursor: default;
  user-select: none;
}

.win-ico {
  width: 20px;
  height: 20px;
  border-radius: 6px;
  display: grid;
  place-items: center;
  color: #fff;
  flex: 0 0 20px;
}

.win-title {
  font-size: 12.5px;
  color: #374151;
  flex: 1;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.win-actions {
  display: flex;
  gap: 2px;
}

.wbtn {
  width: 28px;
  height: 24px;
  border: none;
  background: transparent;
  border-radius: 6px;
  color: #6b7280;
  font-size: 12px;
  cursor: pointer;
  line-height: 1;

  &:hover {
    background: #e9edf5;
    color: #111827;
  }

  &.close:hover {
    background: #e11d48;
    color: #fff;
  }
}

.win-content {
  flex: 1;
  min-height: 0;
  overflow: auto;
  background: #fff;

  :deep(.qd-page) {
    padding: 14px 16px;
    min-height: 100%;
    box-sizing: border-box;
  }

  :deep(.qd-page-head h2) {
    font-size: 16px;
  }

  :deep(.terminal-page) {
    height: 100% !important;
    min-height: 0;
  }

  :deep(.chat-card) {
    height: calc(100% - 4px);
    min-height: 260px;
  }
}

.win-loading {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 12px;
  height: 100%;
  min-height: 180px;
  font-size: 12.5px;
  color: #8b94a3;

  &.error {
    color: #b91c1c;
  }
}

.win-spinner {
  width: 22px;
  height: 22px;
  border-radius: 50%;
  border: 2px solid #dbe3ef;
  border-top-color: #3b82f6;
  animation: win-spin 0.8s linear infinite;
}

@keyframes win-spin {
  to {
    transform: rotate(360deg);
  }
}

.retry-btn {
  padding: 6px 16px;
  border-radius: 8px;
  border: 1px solid #e5eaf3;
  background: #fff;
  color: #2563eb;
  font-size: 12px;
  cursor: pointer;

  &:hover {
    background: #f3f7ff;
  }
}

.status-widget {
  position: absolute;
  right: 18px;
  bottom: 66px;
  width: 214px;
  padding: 12px 14px;
  border-radius: 14px;
  background: rgba(255, 255, 255, 0.92);
  border: 1px solid #e6ebf3;
  box-shadow: 0 16px 36px rgba(15, 23, 42, 0.14);
  backdrop-filter: blur(12px);
  cursor: pointer;
  z-index: 90000;

  &:hover {
    box-shadow: 0 20px 44px rgba(15, 23, 42, 0.2);
  }
}

.sw-head {
  display: flex;
  align-items: center;
  gap: 7px;
  font-size: 12px;
  color: #374151;
  margin-bottom: 8px;
}

.sw-nodes {
  margin-left: auto;
  font-size: 11px;
  color: #8b94a3;
}

.sw-row {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 11.5px;
  padding: 3px 0;

  span {
    color: #8b94a3;
    width: 30px;
  }

  b {
    font-family: 'JetBrains Mono', monospace;
    font-size: 11.5px;
    margin-left: auto;
  }
}

.sw-bar {
  width: 56px;
  height: 4px;
  border-radius: 2px;
  background: #edf1f7;
  overflow: hidden;

  i {
    display: block;
    height: 100%;
    background: linear-gradient(90deg, #3b82f6, #22d3ee);
    transition: width 0.4s;
  }
}

.taskbar {
  position: absolute;
  left: 0;
  right: 0;
  bottom: 0;
  height: 52px;
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 0 14px;
  background: rgba(255, 255, 255, 0.92);
  border-top: 1px solid #e6ebf3;
  backdrop-filter: blur(14px);
  z-index: 100000;
}

.start-btn {
  width: 38px;
  height: 36px;
  border-radius: 10px;
  border: none;
  background: linear-gradient(135deg, #3b82f6, #22d3ee);
  color: #fff;
  font-weight: 800;
  font-size: 16px;
  cursor: pointer;

  &.open {
    filter: brightness(0.94);
  }
}

.tasks {
  flex: 1;
  display: flex;
  gap: 6px;
  overflow-x: auto;
}

.task {
  display: flex;
  align-items: center;
  gap: 6px;
  height: 36px;
  padding: 0 12px;
  border-radius: 9px;
  border: 1px solid transparent;
  background: transparent;
  color: #4b5563;
  font-size: 12px;
  cursor: pointer;
  white-space: nowrap;

  &:hover {
    background: #eef2f9;
  }

  &.active {
    background: #e8f0ff;
    border-color: #cddffb;
    color: #1d4ed8;
  }
}

.tray {
  display: flex;
  align-items: center;
  gap: 10px;
}

.tray-time {
  font-size: 12px;
  color: #4b5563;
  font-variant-numeric: tabular-nums;
}

.dot {
  width: 7px;
  height: 7px;
  border-radius: 50%;
  background: #cbd5e1;

  &.on {
    background: #22c55e;
  }
}

.classic {
  color: #4b5563;
}

.start-menu {
  position: absolute;
  left: 14px;
  bottom: 60px;
  width: min(460px, calc(100vw - 28px));
  background: #fff;
  border: 1px solid #e6ebf3;
  border-radius: 16px;
  box-shadow: 0 24px 60px rgba(15, 23, 42, 0.18);
  padding: 16px;
  z-index: 100001;
}

.start-head {
  display: flex;
  align-items: center;
  gap: 12px;
  padding-bottom: 12px;
  border-bottom: 1px solid #eef1f6;

  .sub {
    font-size: 11.5px;
    color: #8b94a3;
  }
}

.start-logo {
  width: 38px;
  height: 38px;
  border-radius: 11px;
  display: grid;
  place-items: center;
  font-weight: 800;
  color: #fff;
  background: linear-gradient(135deg, #3b82f6, #22d3ee);
}

.start-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(84px, 1fr));
  gap: 12px 8px;
  padding: 14px 0;
}

.start-item {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 6px;
  padding: 8px 2px;
  border-radius: 10px;
  cursor: pointer;

  &:hover {
    background: #f3f6fc;
  }

  span {
    font-size: 11px;
    color: #4b5563;
  }
}

.start-tile {
  width: 42px;
  height: 42px;
  border-radius: 12px;
  display: grid;
  place-items: center;
  color: #fff;
}

.start-foot {
  border-top: 1px solid #eef1f6;
  padding-top: 10px;
  text-align: right;
}
</style>
