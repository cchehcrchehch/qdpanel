<template>
  <div class="qd-page">
    <div class="qd-page-head">
      <div>
        <h2>容器管理</h2>
        <p>Docker 为选装组件，未安装时可前往应用市场安装</p>
      </div>
      <div class="head-actions">
        <el-button v-if="available" size="small" @click="load" :loading="loading">
          <el-icon><Refresh /></el-icon>刷新
        </el-button>
        <el-button v-if="available" size="small" @click="pullVisible = true">
          <el-icon><Download /></el-icon>拉取镜像
        </el-button>
      </div>
    </div>

    <ModuleNotice
      v-if="!available"
      title="Docker 未安装"
      desc="当前服务器未检测到可用的 Docker 守护进程。Docker 属于选装组件，安装后本页面自动启用容器管理能力。"
      type="info"
      action-text="前往应用市场"
      @action="$router.push('/apps')"
    />

    <template v-else>
      <div class="summary">
        <div class="sum-card">
          <span class="label">容器</span>
          <strong>{{ summary.containers }}</strong>
          <span class="qd-dim">运行 {{ summary.running }} · 停止 {{ summary.stopped }}</span>
        </div>
        <div class="sum-card">
          <span class="label">镜像</span>
          <strong>{{ summary.images }}</strong>
          <span class="qd-dim">{{ summary.driver || 'overlay2' }}</span>
        </div>
        <div class="sum-card">
          <span class="label">服务端版本</span>
          <strong class="small">{{ summary.version || '-' }}</strong>
          <span class="qd-dim">{{ summary.root_dir || '/var/lib/docker' }}</span>
        </div>
        <div class="sum-card">
          <span class="label">资源上限</span>
          <strong class="small">{{ summary.cpu_total }} 核</strong>
          <span class="qd-dim">{{ fmtBytes(summary.mem_total) }} 内存</span>
        </div>
      </div>

      <el-tabs v-model="tab" class="tabs">
        <el-tab-pane label="容器" name="containers">
          <div class="qd-card">
            <el-table :data="containers" size="small" empty-text="暂无容器">
              <el-table-column label="名称" min-width="180">
                <template #default="{ row }">
                  <div class="name-cell">
                    <span class="state-dot" :class="row.state"></span>
                    <div>
                      <div>{{ row.name }}</div>
                      <div class="qd-dim qd-mono id">{{ row.id.slice(0, 12) }}</div>
                    </div>
                  </div>
                </template>
              </el-table-column>
              <el-table-column prop="image" label="镜像" min-width="180" show-overflow-tooltip />
              <el-table-column label="状态" width="130">
                <template #default="{ row }">
                  <el-tag size="small" :type="row.state === 'running' ? 'success' : 'info'">{{ row.status }}</el-tag>
                </template>
              </el-table-column>
              <el-table-column label="CPU" width="90">
                <template #default="{ row }">
                  <span class="qd-mono">{{ row.cpu ? row.cpu.toFixed(1) + '%' : '-' }}</span>
                </template>
              </el-table-column>
              <el-table-column label="内存" width="130">
                <template #default="{ row }">
                  <span class="qd-mono">{{ row.mem_usage ? fmtBytes(row.mem_usage) : '-' }}</span>
                </template>
              </el-table-column>
              <el-table-column prop="ports" label="端口" min-width="150" show-overflow-tooltip />
              <el-table-column label="操作" width="230" fixed="right">
                <template #default="{ row }">
                  <el-button link size="small" @click="viewLogs(row)">日志</el-button>
                  <el-button v-if="row.state === 'running'" link size="small" @click="act(row, 'stop')">停止</el-button>
                  <el-button v-else link size="small" @click="act(row, 'start')">启动</el-button>
                  <el-button link size="small" @click="act(row, 'restart')">重启</el-button>
                  <el-popconfirm title="确认删除该容器？" @confirm="act(row, 'remove')">
                    <template #reference><el-button link size="small" type="danger">删除</el-button></template>
                  </el-popconfirm>
                </template>
              </el-table-column>
            </el-table>
          </div>
        </el-tab-pane>

        <el-tab-pane label="镜像" name="images">
          <div class="qd-card">
            <el-table :data="images" size="small" empty-text="暂无镜像">
              <el-table-column prop="repo" label="仓库" min-width="180" />
              <el-table-column prop="tag" label="标签" width="120" />
              <el-table-column prop="id" label="镜像 ID" min-width="160" show-overflow-tooltip />
              <el-table-column prop="size" label="大小" width="100" />
              <el-table-column prop="created" label="创建时间" width="140" />
            </el-table>
          </div>
        </el-tab-pane>
      </el-tabs>
    </template>

    <el-drawer v-model="logVisible" title="容器日志" size="560px">
      <pre class="log">{{ logText || '暂无日志' }}</pre>
    </el-drawer>

    <el-dialog v-model="pullVisible" title="拉取镜像" width="480px">
      <el-input v-model="pullImage" placeholder="例如 nginx:latest" />
      <template #footer>
        <el-button @click="pullVisible = false">取消</el-button>
        <el-button type="primary" :loading="pulling" @click="doPull">拉取</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { Download, Refresh } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import { api, type ContainerItem } from '@/api'
import ModuleNotice from '@/components/ModuleNotice.vue'
import { fmtBytes } from '@/utils/format'

const available = ref(false)
const loading = ref(false)
const tab = ref('containers')
const containers = ref<ContainerItem[]>([])
const images = ref<any[]>([])
const summary = reactive<any>({ containers: 0, running: 0, stopped: 0, images: 0, version: '', driver: '', root_dir: '', cpu_total: 0, mem_total: 0 })
const logVisible = ref(false)
const logText = ref('')
const pullVisible = ref(false)
const pullImage = ref('')
const pulling = ref(false)

async function load() {
  loading.value = true
  try {
    const [sum, list, imgs] = await Promise.all([api.dockerSummary(), api.containers(), api.images()])
    Object.assign(summary, sum)
    available.value = sum.available
    containers.value = list.items || []
    images.value = imgs.items || []
  } finally {
    loading.value = false
  }
}

async function act(row: ContainerItem, action: string) {
  try {
    await api.containerAction(row.id, action)
    ElMessage.success('操作已执行')
    load()
  } catch {}
}

async function viewLogs(row: ContainerItem) {
  try {
    const res = await api.containerLogs(row.id, 300)
    logText.value = res.logs
    logVisible.value = true
  } catch {}
}

async function doPull() {
  if (!pullImage.value.trim()) return
  pulling.value = true
  try {
    await api.pullImage(pullImage.value.trim())
    ElMessage.success('镜像拉取完成')
    pullVisible.value = false
    pullImage.value = ''
    load()
  } catch {
  } finally {
    pulling.value = false
  }
}

onMounted(load)
</script>

<style scoped lang="scss">
.head-actions {
  display: flex;
  gap: 10px;
}

.summary {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 16px;
}

.sum-card {
  background: linear-gradient(180deg, #151d2c 0%, #101724 100%);
  border: 1px solid var(--qd-border);
  border-radius: 12px;
  padding: 16px 18px;
  display: flex;
  flex-direction: column;
  gap: 6px;

  .label {
    font-size: 12px;
    color: var(--qd-text-mute);
  }

  strong {
    font-size: 24px;
    font-family: 'JetBrains Mono', monospace;

    &.small {
      font-size: 15px;
      word-break: break-all;
    }
  }
}

.name-cell {
  display: flex;
  align-items: center;
  gap: 10px;

  .id {
    font-size: 11px;
  }
}

.state-dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  background: var(--qd-text-mute);
  flex: 0 0 8px;

  &.running {
    background: var(--qd-success);
    box-shadow: 0 0 6px rgba(52, 211, 153, 0.7);
  }
}

.log {
  margin: 0;
  height: 100%;
  overflow: auto;
  background: #0a0e16;
  border: 1px solid var(--qd-border);
  border-radius: 10px;
  padding: 14px;
  font-family: 'JetBrains Mono', monospace;
  font-size: 12px;
  line-height: 1.65;
  color: #b6c2d4;
  white-space: pre-wrap;
  word-break: break-all;
}

@media (max-width: 1100px) {
  .summary {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}
</style>
