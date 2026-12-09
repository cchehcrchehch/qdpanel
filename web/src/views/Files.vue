<template>
  <div class="qd-page file-page">
    <div class="quick-paths">
      <span class="chip" :class="{ active: currentPath === '/' }" @click="go('/')">根目录 /</span>
      <span class="chip" :class="{ active: currentPath === '/home' }" @click="go('/home')">/home</span>
      <span class="chip" :class="{ active: currentPath === '/root' }" @click="go('/root')">/root</span>
      <span class="chip" :class="{ active: currentPath === '/etc' }" @click="go('/etc')">/etc</span>
      <span class="chip" :class="{ active: currentPath === '/var' }" @click="go('/var')">/var</span>
    </div>

    <div class="toolbar">
      <div class="left">
        <el-button circle size="small" @click="load(currentPath)" :loading="loading">
          <el-icon><Refresh /></el-icon>
        </el-button>
      </div>
      <div class="right">
        <el-button size="small" @click="openMkdir">
          <el-icon><Plus /></el-icon>新建目录
        </el-button>
        <el-button type="primary" size="small" @click="pickFile">
          <el-icon><Upload /></el-icon>上传文件
        </el-button>
        <input ref="fileInput" type="file" multiple style="display: none" @change="onFilesPicked" />
      </div>
    </div>

    <div class="qd-card content-card">
      <div class="content-head">
        <div class="path-line">
          <span class="host">当前主机 · 本机</span>
          <span class="crumb" @click="go('/')">根目录</span>
          <template v-for="(seg, i) in segments" :key="i">
            <span class="sep">›</span>
            <span class="crumb" @click="go(seg.path)">{{ seg.name }}</span>
          </template>
        </div>
        <div class="head-right">
          <el-input v-model="keyword" size="small" placeholder="搜索当前目录" clearable style="width: 200px">
            <template #prefix><el-icon><Search /></el-icon></template>
          </el-input>
          <el-button-group>
            <el-button size="small" :type="view === 'list' ? 'primary' : ''" @click="view = 'list'">
              <el-icon><List /></el-icon>
            </el-button>
            <el-button size="small" :type="view === 'grid' ? 'primary' : ''" @click="view = 'grid'">
              <el-icon><Grid /></el-icon>
            </el-button>
          </el-button-group>
        </div>
      </div>

      <div v-if="selected.length" class="batch-bar">
        <span>已选 {{ selected.length }} 项</span>
        <el-popconfirm title="确认删除选中的文件/目录？" @confirm="batchDelete">
          <template #reference><el-button size="small" type="danger">批量删除</el-button></template>
        </el-popconfirm>
        <el-button size="small" text @click="selected = []">取消</el-button>
      </div>

      <el-table
        v-if="view === 'list'"
        :data="filtered"
        size="small"
        row-key="path"
        empty-text="目录为空"
        @selection-change="(rows: any[]) => (selected = rows.map((r) => r.path))"
      >
        <el-table-column type="selection" width="42" />
        <el-table-column label="名称" min-width="240">
          <template #default="{ row }">
            <div class="name-cell" @dblclick="openEntry(row)">
              <div class="file-icon" :class="row.is_dir ? 'dir' : 'file'">
                <el-icon><Folder v-if="row.is_dir" /><Document v-else /></el-icon>
              </div>
              <div class="name-meta">
                <div class="name" :class="{ link: row.is_dir }" @click="row.is_dir && openEntry(row)">{{ row.name }}</div>
                <div class="qd-dim small">{{ row.is_dir ? '文件夹' : '文件' }}</div>
              </div>
            </div>
          </template>
        </el-table-column>
        <el-table-column label="大小" width="110">
          <template #default="{ row }">{{ row.is_dir ? '—' : fmtBytes(row.size) }}</template>
        </el-table-column>
        <el-table-column prop="mode" label="权限" width="130" class-name="qd-mono" />
        <el-table-column prop="owner" label="所有者" width="120" class-name="qd-mono" />
        <el-table-column label="修改时间" width="150">
          <template #default="{ row }">{{ fmtTime(row.mod_time) }}</template>
        </el-table-column>
        <el-table-column label="操作" width="90">
          <template #default="{ row }">
            <el-dropdown trigger="click" @command="(cmd: string) => onCommand(row, cmd)">
              <el-button link size="small"><el-icon><MoreFilled /></el-icon></el-button>
              <template #dropdown>
                <el-dropdown-menu>
                  <el-dropdown-item v-if="row.is_dir" command="open">打开</el-dropdown-item>
                  <el-dropdown-item v-else command="download">下载</el-dropdown-item>
                  <el-dropdown-item command="rename">重命名</el-dropdown-item>
                  <el-dropdown-item command="delete" divided>删除</el-dropdown-item>
                </el-dropdown-menu>
              </template>
            </el-dropdown>
          </template>
        </el-table-column>
      </el-table>

      <div v-else class="grid-view">
        <div v-for="row in filtered" :key="row.path" class="grid-item" @dblclick="openEntry(row)">
          <div class="file-icon" :class="row.is_dir ? 'dir' : 'file'">
            <el-icon :size="20"><Folder v-if="row.is_dir" /><Document v-else /></el-icon>
          </div>
          <div class="grid-name">{{ row.name }}</div>
          <div class="qd-dim small">{{ row.is_dir ? '文件夹' : fmtBytes(row.size) }}</div>
          <div class="grid-actions">
            <el-button link size="small" @click="onCommand(row, row.is_dir ? 'open' : 'download')">
              {{ row.is_dir ? '打开' : '下载' }}
            </el-button>
            <el-popconfirm title="删除？" @confirm="remove(row)">
              <template #reference><el-button link size="small" type="danger">删除</el-button></template>
            </el-popconfirm>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import {
  Document, Folder, Grid, List, MoreFilled, Plus, Refresh, Search, Upload
} from '@element-plus/icons-vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { api } from '@/api'
import { apiURL, TOKEN_KEY } from '@/api/http'
import { fmtBytes, fmtTime } from '@/utils/format'

const currentPath = ref('/')
const entries = ref<any[]>([])
const keyword = ref('')
const view = ref<'list' | 'grid'>('list')
const loading = ref(false)
const selected = ref<string[]>([])
const fileInput = ref<HTMLInputElement>()

const segments = computed(() => {
  const parts = currentPath.value.split('/').filter(Boolean)
  const out: { name: string; path: string }[] = []
  let acc = ''
  for (const p of parts) {
    acc += '/' + p
    out.push({ name: p, path: acc })
  }
  return out
})

const filtered = computed(() => {
  const kw = keyword.value.trim().toLowerCase()
  if (!kw) return entries.value
  return entries.value.filter((e) => e.name.toLowerCase().includes(kw))
})

async function load(path: string) {
  loading.value = true
  try {
    const res = await api.filesList(path)
    currentPath.value = res.path
    entries.value = res.entries || []
    selected.value = []
  } catch {
  } finally {
    loading.value = false
  }
}

function go(path: string) {
  load(path)
}

function openEntry(row: any) {
  if (row.is_dir) load(row.path)
}

function pickFile() {
  fileInput.value?.click()
}

async function onFilesPicked(e: Event) {
  const input = e.target as HTMLInputElement
  const files = Array.from(input.files || [])
  if (!files.length) return
  let ok = 0
  for (const f of files) {
    try {
      await api.filesUpload(currentPath.value, f)
      ok++
    } catch {}
  }
  input.value = ''
  if (ok) ElMessage.success(`已上传 ${ok} 个文件`)
  load(currentPath.value)
}

async function openMkdir() {
  try {
    const { value } = await ElMessageBox.prompt('目录名称', '新建目录', {
      inputPattern: /^[^/\\]+$/,
      inputErrorMessage: '名称不能包含斜杠'
    })
    const target = `${currentPath.value.replace(/\/$/, '')}/${value}`
    await api.filesMkdir(target)
    ElMessage.success('目录已创建')
    load(currentPath.value)
  } catch {}
}

async function onCommand(row: any, cmd: string) {
  if (cmd === 'open') return openEntry(row)
  if (cmd === 'download') return download(row.path)
  if (cmd === 'rename') return rename(row)
  if (cmd === 'delete') return remove(row)
}

function download(path: string) {
  const token = localStorage.getItem(TOKEN_KEY) || ''
  window.open(apiURL('files/download') + `?path=${encodeURIComponent(path)}&token=${encodeURIComponent(token)}`, '_blank')
}

async function rename(row: any) {
  try {
    const { value } = await ElMessageBox.prompt('新名称', '重命名', {
      inputValue: row.name,
      inputPattern: /^[^/\\]+$/,
      inputErrorMessage: '名称不能包含斜杠'
    })
    await api.filesRename(row.path, value)
    ElMessage.success('已重命名')
    load(currentPath.value)
  } catch {}
}

async function remove(row: any) {
  if (row.path === '/' || row.path === '/home' || row.path === '/root') {
    ElMessage.warning('该目录受保护，无法删除')
    return
  }
  try {
    await api.filesDelete(row.path)
    ElMessage.success('已删除')
    load(currentPath.value)
  } catch {}
}

async function batchDelete() {
  let ok = 0
  for (const p of selected.value) {
    try {
      await api.filesDelete(p)
      ok++
    } catch {}
  }
  ElMessage.success(`已删除 ${ok} 项`)
  load(currentPath.value)
}

onMounted(() => {
  const pending = localStorage.getItem('qd_files_path')
  if (pending) {
    localStorage.removeItem('qd_files_path')
    load(pending)
  } else {
    load('/')
  }
})
</script>

<style scoped lang="scss">
.quick-paths {
  display: flex;
  gap: 8px;
  flex-wrap: wrap;
}

.chip {
  padding: 6px 14px;
  border-radius: 999px;
  border: 1px solid var(--qd-border);
  font-size: 12.5px;
  color: var(--qd-text-dim);
  cursor: pointer;

  &:hover {
    border-color: var(--qd-border-strong);
    color: var(--qd-text);
  }

  &.active {
    color: var(--qd-primary);
    border-color: rgba(59, 130, 246, 0.4);
    background: var(--qd-primary-soft);
  }
}

.toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
}

.toolbar .right {
  display: flex;
  gap: 10px;
}

.content-card {
  padding: 0;
  overflow: hidden;
}

.content-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 14px;
  padding: 12px 16px;
  border-bottom: 1px solid var(--qd-border);
  flex-wrap: wrap;
}

.path-line {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
  font-size: 13px;

  .host {
    padding: 4px 10px;
    border-radius: 8px;
    border: 1px solid var(--qd-border);
    font-size: 12px;
    color: var(--qd-text-dim);
  }

  .crumb {
    cursor: pointer;
    color: var(--qd-text-dim);

    &:hover {
      color: var(--qd-primary);
    }
  }

  .sep {
    color: var(--qd-text-mute);
  }
}

.head-right {
  display: flex;
  align-items: center;
  gap: 8px;
}

.batch-bar {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 8px 16px;
  background: var(--qd-primary-soft);
  font-size: 12.5px;
}

.name-cell {
  display: flex;
  align-items: center;
  gap: 10px;
}

.file-icon {
  width: 30px;
  height: 30px;
  border-radius: 8px;
  display: grid;
  place-items: center;
  flex: 0 0 30px;

  &.dir {
    background: rgba(59, 130, 246, 0.12);
    color: #3b82f6;
  }

  &.file {
    background: rgba(148, 163, 184, 0.16);
    color: #64748b;
  }
}

.name {
  font-size: 13px;

  &.link {
    cursor: pointer;

    &:hover {
      color: var(--qd-primary);
    }
  }
}

.small {
  font-size: 11px;
}

.grid-view {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(150px, 1fr));
  gap: 12px;
  padding: 16px;
}

.grid-item {
  border: 1px solid var(--qd-border);
  border-radius: 10px;
  padding: 14px 12px;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 6px;
  text-align: center;

  &:hover {
    border-color: var(--qd-border-strong);
  }
}

.grid-name {
  font-size: 12.5px;
  word-break: break-all;
}

.grid-actions {
  display: flex;
  gap: 4px;
}
</style>
