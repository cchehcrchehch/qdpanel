<template>
  <div class="qd-page">
    <div class="qd-page-head">
      <div>
        <h2>虚拟机</h2>
        <p>基于 KVM / libvirt 的虚拟化管理，仅在兼容平台显示</p>
      </div>
      <div class="head-actions" v-if="compatible && installed">
        <el-button size="small" @click="load" :loading="loading"><el-icon><Refresh /></el-icon>刷新</el-button>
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
      desc="平台支持硬件虚拟化，但未安装 KVM 组件。安装后可创建与管理虚拟机、快照，并支持 ISO 与 qcow2 镜像。"
      type="info"
      action-text="前往应用市场"
      @action="$router.push('/apps')"
    />

    <template v-else>
      <div class="qd-card">
        <div class="qd-card-title">
          <h3>虚拟机列表</h3>
          <div class="title-right">
            <span class="qd-pill" :class="nested.installed ? 'ok' : 'warn'">
              嵌套虚拟化 {{ nested.compatible ? (nested.installed ? '已开启' : '未开启') : '不可用' }}
            </span>
          </div>
        </div>
        <el-table :data="vms" size="small" empty-text="暂无虚拟机">
          <el-table-column label="名称" min-width="160">
            <template #default="{ row }">
              <div class="vm-name">
                <span class="state-dot" :class="row.state === 'running' ? 'on' : ''"></span>
                <div>
                  <div>{{ row.name }}</div>
                  <div class="qd-dim qd-mono" style="font-size: 11px">{{ row.id ? 'ID ' + row.id : '未运行' }}</div>
                </div>
              </div>
            </template>
          </el-table-column>
          <el-table-column prop="state" label="状态" width="120" />
          <el-table-column label="配置" width="160">
            <template #default="{ row }">{{ row.cpus || '-' }} vCPU · {{ row.memory ? fmtBytes(row.memory) : '-' }}</template>
          </el-table-column>
          <el-table-column prop="os" label="系统类型" width="130" />
          <el-table-column label="自启" width="80">
            <template #default="{ row }">{{ row.autostart ? '是' : '否' }}</template>
          </el-table-column>
          <el-table-column label="操作" width="260" fixed="right">
            <template #default="{ row }">
              <el-button v-if="row.state !== 'running'" link size="small" @click="act(row, 'start')">启动</el-button>
              <el-button v-else link size="small" @click="act(row, 'shutdown')">关机</el-button>
              <el-button link size="small" @click="act(row, 'reboot')">重启</el-button>
              <el-button link size="small" @click="openSnapshot(row)">快照</el-button>
              <el-popconfirm title="确认删除虚拟机及全部磁盘？" @confirm="act(row, 'delete')">
                <template #reference><el-button link size="small" type="danger">删除</el-button></template>
              </el-popconfirm>
            </template>
          </el-table-column>
        </el-table>
      </div>

      <div class="qd-card">
        <div class="qd-card-title">
          <h3>镜像文件</h3>
          <span class="sub">ISO / IMG / qcow2</span>
        </div>
        <el-table :data="isos" size="small" empty-text="镜像目录为空">
          <el-table-column prop="name" label="文件" min-width="200" />
          <el-table-column prop="path" label="路径" min-width="240" class-name="qd-mono" />
          <el-table-column label="大小" width="120">
            <template #default="{ row }">{{ fmtBytes(row.size) }}</template>
          </el-table-column>
        </el-table>
      </div>
    </template>

    <el-drawer v-model="snapVisible" :title="`快照 · ${currentVm}`" size="520px">
      <div class="snap-create">
        <el-input v-model="snapDesc" placeholder="快照描述（可选）" size="small" />
        <el-button type="primary" size="small" @click="createSnapshot">创建快照</el-button>
      </div>
      <el-table :data="snapshots" size="small" empty-text="暂无快照">
        <el-table-column prop="name" label="快照名称" />
      </el-table>
    </el-drawer>
  </div>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { Refresh } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import { api } from '@/api'
import ModuleNotice from '@/components/ModuleNotice.vue'
import { fmtBytes } from '@/utils/format'

const compatible = ref(true)
const installed = ref(false)
const loading = ref(false)
const vms = ref<any[]>([])
const isos = ref<any[]>([])
const nested = reactive({ compatible: false, installed: false, reason: '' })
const snapVisible = ref(false)
const snapshots = ref<any[]>([])
const currentVm = ref('')
const snapDesc = ref('')

async function load() {
  loading.value = true
  try {
    const res = await api.kvmList()
    compatible.value = res.compatible
    installed.value = res.installed
    vms.value = res.items || []
    if (res.nested) Object.assign(nested, res.nested)
    if (installed.value) {
      const isoRes = await api.kvmISO()
      isos.value = isoRes.items || []
    }
  } finally {
    loading.value = false
  }
}

async function act(row: any, action: string) {
  try {
    await api.kvmAction(row.name, action)
    ElMessage.success('操作已执行')
    load()
  } catch {}
}

async function openSnapshot(row: any) {
  currentVm.value = row.name
  snapVisible.value = true
  const res = await api.kvmSnapshots(row.name).catch(() => ({ items: [] }))
  snapshots.value = res.items || []
}

async function createSnapshot() {
  if (!currentVm.value) return
  try {
    await api.kvmCreateSnapshot(currentVm.value, snapDesc.value)
    ElMessage.success('快照已创建')
    snapDesc.value = ''
    const res = await api.kvmSnapshots(currentVm.value)
    snapshots.value = res.items || []
  } catch {}
}

onMounted(load)
</script>

<style scoped lang="scss">
.head-actions {
  display: flex;
  gap: 10px;
}

.title-right {
  display: flex;
  gap: 8px;
}

.vm-name {
  display: flex;
  align-items: center;
  gap: 10px;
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

.snap-create {
  display: flex;
  gap: 10px;
  margin-bottom: 14px;
}
</style>
