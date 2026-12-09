<template>
  <div class="qd-page">
    <div class="qd-page-head">
      <div>
        <h2>虚拟机</h2>
        <p>KVM / libvirt 管理，参考 PVE 的虚拟化操作方式</p>
      </div>
      <div class="head-actions" v-if="compatible && installed">
        <el-button size="small" @click="load" :loading="loading"><el-icon><Refresh /></el-icon>刷新</el-button>
        <el-button type="primary" size="small" @click="openCreate"><el-icon><Plus /></el-icon>新建虚拟机</el-button>
      </div>
    </div>

    <ModuleNotice
      v-if="!compatible"
      title="当前平台不支持 KVM"
      desc="未检测到可用的硬件虚拟化能力（/dev/kvm 或 CPU 虚拟化扩展）。该平台不会显示虚拟机入口，也无法安装 KVM 组件。"
      type="error"
    />

    <ModuleNotice
      v-else-if="!installed"
      title="KVM / libvirt 未安装"
      desc="平台支持硬件虚拟化，但未安装 KVM 组件。安装后可创建虚拟机、管理快照与磁盘。"
      type="info"
      action-text="前往应用市场"
      @action="$router.push('/apps')"
    />

    <template v-else>
      <div class="stats">
        <div class="stat">
          <span class="label">虚拟机</span>
          <strong>{{ vms.length }}</strong>
        </div>
        <div class="stat">
          <span class="label">运行中</span>
          <strong class="ok">{{ runningCount }}</strong>
        </div>
        <div class="stat">
          <span class="label">已停止</span>
          <strong>{{ vms.length - runningCount }}</strong>
        </div>
        <div class="stat">
          <span class="label">存储池</span>
          <strong>{{ pools.length }}</strong>
        </div>
      </div>

      <div class="qd-card nested-card">
        <div class="nested-row">
          <div>
            <div class="nested-title">
              <strong>嵌套虚拟化</strong>
              <span class="qd-pill" :class="nestedState.enabled ? 'ok' : 'off'">
                {{ nestedState.supported ? (nestedState.enabled ? '已开启' : '已关闭') : '不可用' }}
              </span>
            </div>
            <div class="qd-dim nested-desc">
              {{ nestedState.supported ? '允许在虚拟机内部再运行 KVM，修改后需重启虚拟机生效' : (nestedState.reason || '当前平台不支持') }}
            </div>
          </div>
          <el-switch
            v-model="nestedEnabled"
            :disabled="!nestedState.supported"
            :loading="nestedSaving"
            @change="toggleNested"
          />
        </div>
      </div>

      <div class="qd-card">
        <div class="qd-card-title">
          <h3>虚拟机列表</h3>
          <span class="sub">{{ vms.length }} 台</span>
        </div>
        <el-table :data="vms" size="small" empty-text="暂无虚拟机，点击右上角新建" @row-click="openDetail" class="vm-table">
          <el-table-column label="名称" min-width="150">
            <template #default="{ row }">
              <div class="vm-name">
                <span class="state-dot" :class="row.state === 'running' ? 'on' : ''"></span>
                <div>
                  <div class="name">{{ row.name }}</div>
                  <div class="qd-dim qd-mono sub">{{ row.id ? 'ID ' + row.id : '未运行' }}</div>
                </div>
              </div>
            </template>
          </el-table-column>
          <el-table-column label="状态" width="96">
            <template #default="{ row }">
              <el-tag size="small" :type="row.state === 'running' ? 'success' : 'info'">{{ stateLabel(row.state) }}</el-tag>
            </template>
          </el-table-column>
          <el-table-column label="配置" width="140">
            <template #default="{ row }">{{ row.cpus || '-' }} vCPU · {{ row.memory ? fmtBytes(row.memory) : '-' }}</template>
          </el-table-column>
          <el-table-column prop="os" label="系统" width="90" />
          <el-table-column label="自启" width="70">
            <template #default="{ row }">{{ row.autostart ? '是' : '否' }}</template>
          </el-table-column>
          <el-table-column label="操作" width="90">
            <template #default="{ row }">
              <el-dropdown trigger="click" @command="(cmd: string) => onCommand(row, cmd)">
                <el-button link size="small">
                  操作<el-icon class="el-icon--right"><ArrowDown /></el-icon>
                </el-button>
                <template #dropdown>
                  <el-dropdown-menu>
                    <el-dropdown-item v-if="row.state !== 'running'" command="start">启动</el-dropdown-item>
                    <el-dropdown-item v-else command="shutdown">关机</el-dropdown-item>
                    <el-dropdown-item command="reboot">重启</el-dropdown-item>
                    <el-dropdown-item command="snapshots">快照</el-dropdown-item>
                    <el-dropdown-item command="delete" divided>删除</el-dropdown-item>
                  </el-dropdown-menu>
                </template>
              </el-dropdown>
            </template>
          </el-table-column>
        </el-table>
      </div>

      <div class="bottom-grid">
        <div class="qd-card">
          <div class="qd-card-title">
            <h3>镜像文件</h3>
            <span class="sub">ISO / IMG / qcow2</span>
          </div>
          <el-table :data="isos" size="small" empty-text="镜像目录为空">
            <el-table-column prop="name" label="文件" min-width="180" />
            <el-table-column label="大小" width="100">
              <template #default="{ row }">{{ fmtBytes(row.size) }}</template>
            </el-table-column>
            <el-table-column label="操作" width="90">
              <template #default="{ row }">
                <el-button link size="small" @click="prefillISO(row)">用于新建</el-button>
              </template>
            </el-table-column>
          </el-table>
        </div>

        <div class="qd-card">
          <div class="qd-card-title">
            <h3>存储池</h3>
            <span class="sub">{{ pools.length }} 个</span>
          </div>
          <div v-if="pools.length === 0" class="empty-hint">未读取到存储池</div>
          <div v-for="p in pools" :key="p.name" class="pool">
            <div class="pool-head">
              <strong>{{ p.name }}</strong>
              <span class="qd-pill" :class="p.state === 'running' ? 'ok' : 'off'">{{ p.state }}</span>
            </div>
            <div class="qd-dim pool-path">{{ p.path || '-' }} · {{ (p.volumes || []).length }} 个卷</div>
          </div>
        </div>
      </div>
    </template>

    <el-drawer v-model="detailVisible" :title="`虚拟机 · ${detail.name || ''}`" size="620px">
      <div v-if="detail.name" class="detail">
        <div class="detail-section">
          <div class="section-head">
            <h4>概要</h4>
            <el-button size="small" type="primary" @click="openConsole">打开控制台</el-button>
          </div>
          <div class="kv">
            <div class="row"><span>名称</span><b>{{ detail.name }}</b></div>
            <div class="row"><span>状态</span><b>{{ stateLabel(detail.state) }}</b></div>
            <div class="row"><span>vCPU</span><b>{{ detail.vcpu || '-' }}</b></div>
            <div class="row"><span>内存</span><b>{{ detail.memory ? fmtBytes(detail.memory) : '-' }}</b></div>
            <div class="row"><span>自启</span><b>{{ detail.autostart ? '是' : '否' }}</b></div>
            <div class="row"><span>UUID</span><b class="qd-mono">{{ detail.uuid || '-' }}</b></div>
          </div>
        </div>

        <div class="detail-section">
          <h4>磁盘</h4>
          <div v-for="d in detail.disks || []" :key="d.target" class="row-line">
            <div>
              <div class="qd-mono">{{ d.target }} · {{ d.device }}</div>
              <div class="qd-dim qd-mono small">{{ d.source }}</div>
            </div>
            <el-button link size="small" @click="openResize(d)">扩容</el-button>
          </div>
        </div>

        <div class="detail-section">
          <h4>网卡</h4>
          <div v-for="(n, i) in detail.interfaces || []" :key="i" class="row-line">
            <div>
              <div class="qd-mono">{{ n.mac }}</div>
              <div class="qd-dim small">{{ n.source }} · {{ n.model }}</div>
            </div>
          </div>
        </div>

        <div class="detail-section">
          <div class="section-head">
            <h4>快照</h4>
            <el-button link size="small" @click="createSnapshotFor(detail.name)">新建快照</el-button>
          </div>
          <el-table :data="snapshots" size="small" empty-text="暂无快照">
            <el-table-column prop="name" label="名称" />
            <el-table-column prop="created_at" label="时间" width="150" />
            <el-table-column label="操作" width="120">
              <template #default="{ row }">
                <el-popconfirm title="回滚会丢弃当前状态，确认？" @confirm="snapAction(detail.name, row.name, 'revert')">
                  <template #reference><el-button link size="small">回滚</el-button></template>
                </el-popconfirm>
                <el-popconfirm title="删除该快照？" @confirm="snapAction(detail.name, row.name, 'delete')">
                  <template #reference><el-button link size="small" type="danger">删除</el-button></template>
                </el-popconfirm>
              </template>
            </el-table-column>
          </el-table>
        </div>

        <div class="detail-section">
          <h4>克隆</h4>
          <div class="clone-row">
            <el-input v-model="cloneName" size="small" placeholder="新虚拟机名称" />
            <el-button size="small" @click="cloneVM(detail.name)">克隆</el-button>
          </div>
        </div>
      </div>
    </el-drawer>

    <el-dialog v-model="createVisible" title="新建虚拟机" width="560px">
      <el-form :model="spec" label-width="96px">
        <el-form-item label="名称"><el-input v-model="spec.name" placeholder="仅字母数字点下划线中划线" /></el-form-item>
        <el-form-item label="安装镜像">
          <el-select v-model="spec.iso" placeholder="选择 ISO（可留空）" clearable filterable allow-create style="width: 100%">
            <el-option v-for="i in isos" :key="i.path" :label="i.name" :value="i.path" />
          </el-select>
        </el-form-item>
        <el-form-item label="CPU 核数"><el-input-number v-model="spec.cpus" :min="1" :max="64" /></el-form-item>
        <el-form-item label="内存 MB"><el-input-number v-model="spec.memory_mb" :min="256" :max="262144" :step="512" /></el-form-item>
        <el-form-item label="磁盘 GB"><el-input-number v-model="spec.disk_gb" :min="5" :max="2048" /></el-form-item>
        <el-form-item label="网络"><el-input v-model="spec.network" placeholder="default" /></el-form-item>
        <el-form-item label="系统类型"><el-input v-model="spec.os_variant" placeholder="generic" /></el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="createVisible = false">取消</el-button>
        <el-button type="primary" :loading="creating" @click="createVM">创建</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="snapDialog" title="新建快照" width="420px">
      <el-input v-model="snapDesc" placeholder="快照描述（可选）" />
      <template #footer>
        <el-button @click="snapDialog = false">取消</el-button>
        <el-button type="primary" @click="doCreateSnapshot">创建</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="consoleVisible" fullscreen destroy-on-close :title="`控制台 · ${consoleVm}`" class="console-dialog">
      <VncConsole v-if="consoleVisible" :vm="consoleVm" />
    </el-dialog>

    <el-dialog v-model="resizeDialog" title="磁盘扩容" width="420px">
      <el-form label-width="90px">
        <el-form-item label="磁盘">
          <span class="qd-mono">{{ resizeTarget }}</span>
        </el-form-item>
        <el-form-item label="目标大小 GB">
          <el-input-number v-model="resizeGB" :min="5" :max="10240" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="resizeDialog = false">取消</el-button>
        <el-button type="primary" @click="doResize">确认扩容</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, defineAsyncComponent, onMounted, reactive, ref } from 'vue'
import { ArrowDown, Plus, Refresh } from '@element-plus/icons-vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { api, type KVMSpec } from '@/api'
import ModuleNotice from '@/components/ModuleNotice.vue'
import { fmtBytes } from '@/utils/format'

const compatible = ref(true)
const installed = ref(false)
const loading = ref(false)
const vms = ref<any[]>([])
const isos = ref<any[]>([])
const pools = ref<any[]>([])
const nested = reactive({ compatible: false, installed: false, reason: '' })
const nestedState = ref<{ supported: boolean; enabled: boolean; reason: string; path?: string }>({
  supported: false,
  enabled: false,
  reason: ''
})
const nestedEnabled = ref(false)
const nestedSaving = ref(false)

async function loadNested() {
  try {
    const s = await api.kvmNested()
    nestedState.value = s
    nestedEnabled.value = s.enabled
  } catch {}
}

async function toggleNested(val: boolean) {
  nestedSaving.value = true
  try {
    const s = await api.kvmNestedSet(val)
    nestedState.value = s
    nestedEnabled.value = s.enabled
    ElMessage.success(val ? '已开启嵌套虚拟化，重启虚拟机后生效' : '已关闭嵌套虚拟化')
  } catch {
    nestedEnabled.value = !val
  } finally {
    nestedSaving.value = false
  }
}

async function onCommand(row: any, cmd: string) {
  if (cmd === 'snapshots') return openSnapshots(row)
  if (cmd === 'delete') {
    try {
      await ElMessageBox.confirm('确认删除该虚拟机及全部磁盘？', '删除虚拟机', {
        type: 'warning',
        confirmButtonText: '删除',
        cancelButtonText: '取消'
      })
    } catch {
      return
    }
    return act(row, 'delete')
  }
  return act(row, cmd)
}

const createVisible = ref(false)
const creating = ref(false)
const spec = reactive<KVMSpec>({
  name: '',
  iso: '',
  cpus: 2,
  memory_mb: 2048,
  disk_gb: 20,
  network: 'default',
  os_variant: 'generic',
  disk_dir: ''
})

const detailVisible = ref(false)
const detail = reactive<any>({})
const snapshots = ref<any[]>([])
const snapDialog = ref(false)
const snapDesc = ref('')
const snapVm = ref('')
const cloneName = ref('')
const resizeDialog = ref(false)
const resizeTarget = ref('')
const resizeSource = ref('')
const resizeGB = ref(20)
const resizeVm = ref('')
const consoleVisible = ref(false)
const consoleVm = ref('')
const VncConsole = defineAsyncComponent(() => import('@/components/VncConsole.vue'))

function openConsole() {
  if (!detail.name) return
  consoleVm.value = detail.name
  consoleVisible.value = true
}

const runningCount = computed(() => vms.value.filter((v) => v.state === 'running').length)

function stateLabel(state: string) {
  if (!state) return '-'
  if (state.includes('running')) return '运行中'
  if (state.includes('shut')) return '已停止'
  if (state.includes('paused')) return '已暂停'
  if (state.includes('crashed')) return '已崩溃'
  return state
}

async function load() {
  loading.value = true
  try {
    const res = await api.kvmList()
    compatible.value = res.compatible
    installed.value = res.installed
    vms.value = res.items || []
    if (res.nested) Object.assign(nested, res.nested)
    if (installed.value) {
      const [isoRes, storageRes] = await Promise.all([api.kvmISO(), api.kvmStorage().catch(() => ({ items: [] }))])
      isos.value = isoRes.items || []
      pools.value = (storageRes as any).items || []
      await loadNested()
    }
  } finally {
    loading.value = false
  }
}

async function act(row: any, action: string) {
  try {
    await api.kvmAction(row.name, action)
    ElMessage.success('操作已执行')
    await load()
  } catch {}
}

async function openDetail(row: any) {
  try {
    const d = await api.kvmDetail(row.name)
    Object.assign(detail, d)
    detailVisible.value = true
    const res = await api.kvmSnapshots(row.name).catch(() => ({ items: [] }))
    snapshots.value = res.items || []
    cloneName.value = ''
  } catch {}
}

async function openSnapshots(row: any) {
  await openDetail(row)
}

async function createSnapshotFor(vm: string) {
  snapVm.value = vm
  snapDesc.value = ''
  snapDialog.value = true
}

async function doCreateSnapshot() {
  try {
    await api.kvmCreateSnapshot(snapVm.value, snapDesc.value)
    ElMessage.success('快照已创建')
    snapDialog.value = false
    const res = await api.kvmSnapshots(snapVm.value)
    snapshots.value = res.items || []
  } catch {}
}

async function snapAction(vm: string, snap: string, action: 'revert' | 'delete') {
  try {
    await api.kvmSnapshotAction(vm, snap, action)
    ElMessage.success(action === 'revert' ? '已回滚' : '已删除')
    const res = await api.kvmSnapshots(vm)
    snapshots.value = res.items || []
    await load()
  } catch {}
}

async function cloneVM(name: string) {
  if (!cloneName.value.trim()) {
    ElMessage.warning('请填写新虚拟机名称')
    return
  }
  try {
    await api.kvmClone(name, cloneName.value.trim())
    ElMessage.success('克隆完成')
    cloneName.value = ''
    await load()
  } catch {}
}

function openResize(disk: any) {
  resizeVm.value = detail.name
  resizeTarget.value = disk.target
  resizeSource.value = disk.source
  resizeGB.value = 20
  resizeDialog.value = true
}

async function doResize() {
  try {
    await api.kvmResize(resizeVm.value, resizeTarget.value, resizeGB.value)
    ElMessage.success('扩容完成，如在线生效需在系统内刷新分区')
    resizeDialog.value = false
    await load()
  } catch {}
}

function openCreate() {
  spec.name = ''
  spec.iso = ''
  spec.cpus = 2
  spec.memory_mb = 2048
  spec.disk_gb = 20
  spec.network = 'default'
  spec.os_variant = 'generic'
  createVisible.value = true
}

function prefillISO(iso: any) {
  spec.iso = iso.path
  createVisible.value = true
}

async function createVM() {
  if (!spec.name.trim()) {
    ElMessage.warning('请填写虚拟机名称')
    return
  }
  creating.value = true
  try {
    const res = await api.kvmCreate({ ...spec })
    ElMessage.success(res.message || '创建成功')
    createVisible.value = false
    await load()
  } catch {
  } finally {
    creating.value = false
  }
}

onMounted(load)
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

.stat {
  background: var(--qd-card-bg);
  border: 1px solid var(--qd-border);
  border-radius: 12px;
  padding: 14px 18px;
  display: flex;
  flex-direction: column;
  gap: 6px;

  .label {
    font-size: 12px;
    color: var(--qd-text-mute);
  }

  strong {
    font-size: 22px;
    font-family: 'JetBrains Mono', monospace;

    &.ok {
      color: var(--qd-success);
    }
  }
}

.vm-table {
  :deep(.el-table__row) {
    cursor: pointer;
  }
}

.vm-name {
  display: flex;
  align-items: center;
  gap: 10px;

  .name {
    font-weight: 500;
  }

  .sub {
    font-size: 11px;
  }
}

.state-dot {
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

.nested-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
}

.nested-title {
  display: flex;
  align-items: center;
  gap: 10px;
  font-size: 14px;
}

.nested-desc {
  font-size: 12px;
  margin-top: 6px;
  line-height: 1.6;
}

.bottom-grid {
  display: grid;
  grid-template-columns: minmax(0, 1.4fr) minmax(260px, 1fr);
  gap: 16px;
}

.empty-hint {
  color: var(--qd-text-mute);
  font-size: 13px;
  padding: 12px 0;
}

.pool {
  padding: 10px 0;
  border-bottom: 1px solid var(--qd-border);

  &:last-child {
    border-bottom: none;
  }
}

.pool-head {
  display: flex;
  align-items: center;
  gap: 10px;
  font-size: 13px;
}

.pool-path {
  font-size: 11.5px;
  margin-top: 4px;
  word-break: break-all;
}

.detail {
  display: flex;
  flex-direction: column;
  gap: 22px;
}

.detail-section {
  h4 {
    margin: 0 0 10px;
    font-size: 13.5px;
  }
}

.section-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.kv {
  display: flex;
  flex-direction: column;
  gap: 9px;

  .row {
    display: flex;
    justify-content: space-between;
    font-size: 12.5px;

    span {
      color: var(--qd-text-mute);
    }

    b {
      font-weight: 500;
      max-width: 65%;
      overflow: hidden;
      text-overflow: ellipsis;
      white-space: nowrap;
    }
  }
}

.row-line {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 8px 0;
  border-bottom: 1px dashed var(--qd-border);
  font-size: 12.5px;

  .small {
    font-size: 11px;
    word-break: break-all;
  }
}

.clone-row {
  display: flex;
  gap: 10px;
  max-width: 380px;
}

@media (max-width: 1100px) {
  .stats {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }

  .bottom-grid {
    grid-template-columns: minmax(0, 1fr);
  }
}
</style>
