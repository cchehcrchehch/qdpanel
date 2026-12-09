<template>
  <div class="user-panel">
    <header class="bar">
      <div class="left">
        <div class="logo">Q</div>
        <div>
          <strong>QdPanel 用户面板</strong>
          <span>账户与虚拟机配置</span>
        </div>
      </div>
      <div class="right">
        <span class="who">{{ user?.username }}</span>
        <el-button size="small" text @click="logout">退出</el-button>
      </div>
    </header>

    <main class="content">
      <div class="qd-card">
        <div class="qd-card-title"><h3>账户设置</h3></div>
        <div class="grid-2">
          <div class="block">
            <h4>修改用户名</h4>
            <el-form label-width="88px" size="small">
              <el-form-item label="新用户名">
                <el-input v-model="account.newUsername" placeholder="3-32 位字母数字" />
              </el-form-item>
              <el-form-item label="当前密码">
                <el-input v-model="account.password" type="password" show-password />
              </el-form-item>
              <el-form-item>
                <el-button type="primary" size="small" @click="rename">保存用户名</el-button>
              </el-form-item>
            </el-form>
          </div>
          <div class="block">
            <h4>修改密码</h4>
            <el-form label-width="88px" size="small">
              <el-form-item label="当前密码">
                <el-input v-model="pwd.old" type="password" show-password />
              </el-form-item>
              <el-form-item label="新密码">
                <el-input v-model="pwd.new1" type="password" show-password />
              </el-form-item>
              <el-form-item label="确认密码">
                <el-input v-model="pwd.new2" type="password" show-password />
              </el-form-item>
              <el-form-item>
                <el-button type="primary" size="small" @click="changePassword">保存密码</el-button>
              </el-form-item>
            </el-form>
          </div>
          <div class="block" style="grid-column: 1 / -1">
            <h4>我的认证密钥</h4>
            <p class="key-tip">用于在子面板注册账户，无密钥时系统已自动生成；可直接复制使用。</p>
            <el-table :data="myKeys" size="small" empty-text="正在生成…">
              <el-table-column prop="name" label="名称" min-width="120" />
              <el-table-column label="密钥" min-width="250">
                <template #default="{ row }">
                  <span class="qd-mono key-text">{{ row.key }}</span>
                  <el-button link size="small" @click="copyText(row.key)">复制</el-button>
                </template>
              </el-table-column>
              <el-table-column label="创建时间" width="150">
                <template #default="{ row }">{{ fmtTime(row.created_at) }}</template>
              </el-table-column>
            </el-table>
          </div>
        </div>
      </div>

      <div class="qd-card">
        <div class="qd-card-title">
          <h3>虚拟机配置</h3>
          <span class="sub">{{ quotaHint }}</span>
        </div>
        <el-form :model="vm" label-width="96px" size="small" class="vm-form">
          <el-form-item label="操作系统">
            <el-select v-model="vm.os" style="width: 220px">
              <el-option v-for="o in osOptions" :key="o.value" :label="o.label" :value="o.value" />
            </el-select>
          </el-form-item>
          <el-form-item label="系统版本">
            <el-input v-model="vm.version" placeholder="例如 24.04" style="width: 220px" />
          </el-form-item>
          <el-form-item label="CPU 核数">
            <el-input-number v-model="vm.cpus" :min="1" :max="64" size="small" />
          </el-form-item>
          <el-form-item label="内存 GB">
            <el-input-number v-model="vm.mem_gb" :min="1" :max="65536" size="small" />
          </el-form-item>
          <el-form-item label="磁盘 GB">
            <el-input-number v-model="vm.disk_gb" :min="5" :max="10240" size="small" />
          </el-form-item>
          <el-form-item>
            <el-button type="primary" size="small" @click="saveVM">保存配置</el-button>
          </el-form-item>
        </el-form>
      </div>

      <div class="qd-card">
        <div class="qd-card-title">
          <h3>我的虚拟机</h3>
          <span class="sub">已用 {{ vmUsed.count }} 台 · {{ vmUsed.vcpu }} vCPU · {{ vmUsed.mem_gb }} GB</span>
        </div>
        <el-table :data="myVMs" size="small" empty-text="管理员尚未分配虚拟机">
          <el-table-column prop="name" label="名称" min-width="140" />
          <el-table-column label="规格" width="170">
            <template #default="{ row }">{{ row.cpus }}C / {{ row.mem_gb }}G / {{ row.disk_gb }}GB</template>
          </el-table-column>
          <el-table-column prop="pool" label="资源池" width="120" />
          <el-table-column label="状态" width="92">
            <template #default="{ row }">
              <span :class="row.state === 'running' ? 'on-text' : 'qd-dim'">{{ row.state === 'running' ? '运行中' : '已停止' }}</span>
            </template>
          </el-table-column>
          <el-table-column label="操作" width="96">
            <template #default="{ row }">
              <el-button link size="small" @click="vmToggle(row)">
                {{ row.state === 'running' ? '停止' : '启动' }}
              </el-button>
            </template>
          </el-table-column>
        </el-table>
      </div>

      <div class="qd-card">
        <div class="qd-card-title">
          <h3>端口转发</h3>
          <span class="sub">{{ forwards.length }} 条</span>
        </div>
        <el-table :data="forwards" size="small" empty-text="暂无转发规则">
          <el-table-column prop="name" label="名称" min-width="140" />
          <el-table-column prop="proto" label="协议" width="80" />
          <el-table-column label="源端口" width="100">
            <template #default="{ row }">{{ row.source_port }}</template>
          </el-table-column>
          <el-table-column label="目标" min-width="170">
            <template #default="{ row }">{{ row.target_addr }}:{{ row.target_port }}</template>
          </el-table-column>
          <el-table-column label="操作" width="90">
            <template #default="{ row }">
              <el-popconfirm title="删除该转发？" @confirm="removeForward(row.id)">
                <template #reference><el-button link size="small" type="danger">删除</el-button></template>
              </el-popconfirm>
            </template>
          </el-table-column>
        </el-table>

        <div class="forward-form">
          <el-input v-model="forward.name" size="small" placeholder="名称" style="width: 130px" />
          <el-select v-model="forward.proto" size="small" style="width: 86px">
            <el-option label="TCP" value="tcp" />
            <el-option label="UDP" value="udp" />
          </el-select>
          <el-input-number v-model="forward.source_port" :min="1" :max="65535" size="small" controls-position="right" style="width: 120px" />
          <span class="arrow">→</span>
          <el-input v-model="forward.target_addr" size="small" placeholder="目标地址" style="width: 140px" />
          <el-input-number v-model="forward.target_port" :min="1" :max="65535" size="small" controls-position="right" style="width: 120px" />
          <el-button type="primary" size="small" @click="addForward">添加</el-button>
        </div>
      </div>
    </main>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { api } from '@/api'
import { useAuthStore } from '@/stores/auth'

const auth = useAuthStore()
const router = useRouter()
const user = ref<any>(null)
const quota = ref<any>({})

const osOptions = [
  { label: 'Ubuntu', value: 'ubuntu' },
  { label: 'Debian', value: 'debian' },
  { label: 'CentOS', value: 'centos' },
  { label: 'Rocky Linux', value: 'rocky' },
  { label: 'Alpine', value: 'alpine' },
  { label: 'Windows', value: 'windows' },
  { label: 'OpenWrt', value: 'openwrt' },
  { label: '其他', value: 'other' }
]

const account = reactive({ newUsername: '', password: '' })
const pwd = reactive({ old: '', new1: '', new2: '' })
const vm = reactive({ os: 'ubuntu', version: '', cpus: 2, mem_gb: 4, disk_gb: 40 })
const forward = reactive({ name: '', proto: 'tcp', source_port: 8080, target_addr: '', target_port: 80 })
const forwards = ref<any[]>([])
const myVMs = ref<any[]>([])
const vmUsed = ref<any>({ vcpu: 0, mem_gb: 0, disk_gb: 0, count: 0 })
const myKeys = ref<any[]>([])

async function loadKeys() {
  try {
    const res = await api.myPairKeys()
    myKeys.value = res.items || []
  } catch {}
}

async function copyText(text: string) {
  try {
    await navigator.clipboard.writeText(text)
    ElMessage.success('已复制')
  } catch {
    ElMessage.warning('复制失败，请手动选择')
  }
}

async function loadVMs() {
  try {
    const res = await api.myVMs()
    myVMs.value = res.items || []
    vmUsed.value = res.used || { vcpu: 0, mem_gb: 0, disk_gb: 0, count: 0 }
  } catch {}
}

async function vmToggle(row: any) {
  try {
    await api.myVMAction(row.id, row.state === 'running' ? 'stop' : 'start')
    await loadVMs()
  } catch {}
}

const quotaHint = computed(() => {
  const q = quota.value || {}
  if (!q.vcpu && !q.mem_gb && !q.disk_gb && !q.vm_count) return '管理员未设置配额'
  return `配额上限：${q.vcpu || 0} vCPU / ${q.mem_gb || 0} GB 内存 / ${q.disk_gb || 0} GB 磁盘 / ${q.vm_count || 0} 台`
})

async function load() {
  try {
    user.value = await api.me()
    auth.user = user.value as any
  } catch {}
  const cfg = await api.userConfig().catch(() => null)
  if (cfg) {
    quota.value = cfg.quota || {}
    forwards.value = cfg.forwards || []
    Object.assign(vm, {
      os: cfg.vm_config?.os || 'ubuntu',
      version: cfg.vm_config?.version || '',
      cpus: cfg.vm_config?.cpus || 2,
      mem_gb: cfg.vm_config?.mem_gb || 4,
      disk_gb: cfg.vm_config?.disk_gb || 40
    })
    account.newUsername = user.value?.username || ''
  }
  await loadVMs()
  await loadKeys()
}

async function rename() {
  if (!account.newUsername || !account.password) {
    ElMessage.warning('请填写新用户名与当前密码')
    return
  }
  try {
    await api.userRename(account.newUsername.trim(), account.password)
    ElMessage.success('用户名已修改，请重新登录')
    auth.logout()
    router.push('/login')
  } catch {}
}

async function changePassword() {
  if (!pwd.old || !pwd.new1) {
    ElMessage.warning('请填写当前密码与新密码')
    return
  }
  if (pwd.new1 !== pwd.new2) {
    ElMessage.warning('两次输入的新密码不一致')
    return
  }
  try {
    await api.changePassword(pwd.old, pwd.new1)
    ElMessage.success('密码已修改')
    pwd.old = ''
    pwd.new1 = ''
    pwd.new2 = ''
  } catch {}
}

async function saveVM() {
  try {
    const cfg = await api.userUpdateConfig({ vm_config: { ...vm } })
    quota.value = cfg.quota || {}
    ElMessage.success('虚拟机配置已保存')
  } catch {}
}

async function addForward() {
  if (!forward.target_addr) {
    ElMessage.warning('请填写目标地址')
    return
  }
  try {
    const cfg = await api.userAddForward({ ...forward })
    forwards.value = cfg.forwards || []
    forward.name = ''
    forward.target_addr = ''
    ElMessage.success('转发已添加')
  } catch {}
}

async function removeForward(id: string) {
  try {
    const cfg = await api.userDeleteForward(id)
    forwards.value = cfg.forwards || []
  } catch {}
}

function logout() {
  auth.logout()
  router.push('/login')
}

onMounted(load)
</script>

<style scoped lang="scss">
.user-panel {
  min-height: 100%;
  background: var(--qd-bg);
}

.bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 12px 20px;
  border-bottom: 1px solid var(--qd-border);
  background: var(--qd-topbar-bg);
  backdrop-filter: blur(12px);
}

.left {
  display: flex;
  align-items: center;
  gap: 10px;

  .logo {
    width: 34px;
    height: 34px;
    border-radius: 10px;
    display: grid;
    place-items: center;
    color: #fff;
    font-weight: 700;
    background: linear-gradient(135deg, #3b82f6, #22d3ee);
  }

  strong {
    display: block;
    font-size: 14px;
  }

  span {
    font-size: 11.5px;
    color: var(--qd-text-mute);
  }
}

.right {
  display: flex;
  align-items: center;
  gap: 10px;
}

.who {
  font-size: 12.5px;
  color: var(--qd-text-dim);
}

.content {
  max-width: 1020px;
  margin: 0 auto;
  padding: 20px;
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.grid-2 {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 24px;
}

.block h4 {
  margin: 0 0 12px;
  font-size: 13.5px;
}

.vm-form {
  max-width: 520px;
}

.forward-form {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
  margin-top: 14px;
  padding-top: 14px;
  border-top: 1px dashed var(--qd-border);

  .arrow {
    color: var(--qd-text-mute);
  }
}

.on-text {
  color: var(--qd-success);
  font-size: 12.5px;
}

.key-tip {
  margin: 0 0 10px;
  font-size: 12px;
  color: var(--qd-text-mute);
  line-height: 1.6;
}

.key-text {
  font-size: 12px;
  word-break: break-all;
}

@media (max-width: 900px) {
  .grid-2 {
    grid-template-columns: minmax(0, 1fr);
  }
}
</style>
