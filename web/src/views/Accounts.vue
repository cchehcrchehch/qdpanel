<template>
  <div class="qd-page accounts-page">
    <div class="page-head">
      <div>
        <h2>云服务管理</h2>
        <p>为团队创建面板账户，按角色与资源池分配权限</p>
      </div>
      <div class="head-actions">
        <el-button size="small" @click="load" :loading="loading">
          <el-icon><Refresh /></el-icon>刷新
        </el-button>
        <el-button type="primary" size="small" @click="openCreate">
          <el-icon><Plus /></el-icon>新建子账户
        </el-button>
      </div>
    </div>

    <div class="stats">
      <div class="stat">
        <div class="stat-icon blue"><el-icon :size="18"><User /></el-icon></div>
        <div class="stat-body">
          <span>账户总数</span>
          <strong>{{ users.length }}</strong>
        </div>
      </div>
      <div class="stat">
        <div class="stat-icon green"><el-icon :size="18"><CircleCheck /></el-icon></div>
        <div class="stat-body">
          <span>启用中</span>
          <strong class="ok">{{ enabledCount }}</strong>
        </div>
      </div>
      <div class="stat">
        <div class="stat-icon gray"><el-icon :size="18"><CircleClose /></el-icon></div>
        <div class="stat-body">
          <span>已禁用</span>
          <strong>{{ users.length - enabledCount }}</strong>
        </div>
      </div>
      <div class="stat">
        <div class="stat-icon amber"><el-icon :size="18"><Setting /></el-icon></div>
        <div class="stat-body">
          <span>已分配 vCPU</span>
          <strong>{{ assignedCPU }}</strong>
        </div>
      </div>
    </div>

    <div class="qd-card table-card">
      <div class="toolbar">
        <div class="filters">
          <el-input v-model="keyword" size="small" placeholder="搜索账户或备注" clearable style="width: 200px">
            <template #prefix><el-icon><Search /></el-icon></template>
          </el-input>
          <el-select v-model="roleFilter" size="small" style="width: 130px">
            <el-option label="全部角色" value="all" />
            <el-option label="管理员" value="admin" />
            <el-option label="普通用户" value="user" />
          </el-select>
          <el-select v-model="statusFilter" size="small" style="width: 120px">
            <el-option label="全部状态" value="all" />
            <el-option label="正常" value="enabled" />
            <el-option label="已禁用" value="disabled" />
          </el-select>
        </div>
        <div class="batch" v-if="selection.length">
          <span class="qd-dim">已选 {{ selection.length }} 项</span>
          <el-button size="small" @click="batchSet(false)">批量启用</el-button>
          <el-button size="small" @click="batchSet(true)">批量禁用</el-button>
        </div>
      </div>

      <el-table
        :data="pagedUsers"
        size="small"
        row-key="username"
        empty-text="暂无子账户"
        @selection-change="(rows: any[]) => (selection = rows)"
      >
        <el-table-column type="selection" width="42" :selectable="(row: any) => row.username !== auth.user?.username" />
        <el-table-column label="账户" min-width="170">
          <template #default="{ row }">
            <div class="user-cell">
              <div class="user-avatar" :class="row.disabled ? 'off' : ''">{{ row.username.slice(0, 1).toUpperCase() }}</div>
              <div class="user-meta">
                <div class="user-name">
                  {{ row.username }}
                  <span v-if="row.username === auth.user?.username" class="self-tag">当前</span>
                </div>
                <div class="qd-dim small">{{ row.note || '未填写备注' }}</div>
              </div>
            </div>
          </template>
        </el-table-column>
        <el-table-column label="角色" width="88">
          <template #default="{ row }">
            <el-tag size="small" :type="roleTag(row.role)">{{ roleLabel(row.role) }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column label="资源池" width="120">
          <template #default="{ row }">
            <span v-if="row.pools && row.pools.length">{{ row.pools.join('、') }}</span>
            <span v-else class="qd-dim">不限制</span>
          </template>
        </el-table-column>
        <el-table-column label="配额" width="170">
          <template #default="{ row }">
            <span class="quota-text">{{ quotaText(row.quota) }}</span>
          </template>
        </el-table-column>
        <el-table-column label="状态" width="88">
          <template #default="{ row }">
            <span class="status" :class="row.disabled ? 'off' : 'on'">{{ row.disabled ? '已禁用' : '正常' }}</span>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="92">
          <template #default="{ row }">
            <el-dropdown trigger="click" @command="(cmd: string) => onCommand(row, cmd)">
              <el-button link size="small">
                管理<el-icon class="el-icon--right"><ArrowDown /></el-icon>
              </el-button>
              <template #dropdown>
                <el-dropdown-menu>
                  <el-dropdown-item command="edit">编辑角色与备注</el-dropdown-item>
                  <el-dropdown-item command="newvm">新建虚拟机</el-dropdown-item>
                  <el-dropdown-item command="vms">管理虚拟机</el-dropdown-item>
                  <el-dropdown-item command="keys">认证密钥</el-dropdown-item>
                  <el-dropdown-item command="password">重置密码</el-dropdown-item>
                  <el-dropdown-item command="toggle" :disabled="row.username === auth.user?.username">
                    {{ row.disabled ? '启用账户' : '禁用账户' }}
                  </el-dropdown-item>
                  <el-dropdown-item command="delete" divided :disabled="row.username === auth.user?.username">
                    删除账户
                  </el-dropdown-item>
                </el-dropdown-menu>
              </template>
            </el-dropdown>
          </template>
        </el-table-column>
      </el-table>

      <div class="pager">
        <span class="qd-dim">共 {{ filteredUsers.length }} 条</span>
        <el-pagination
          v-model:current-page="page"
          :page-size="pageSize"
          :total="filteredUsers.length"
          layout="prev, pager, next"
          background
          small
        />
      </div>
    </div>

    <el-dialog v-model="keysVisible" title="认证密钥" width="min(680px, 94vw)">
      <div class="key-create">
        <el-input v-model="keyForm.name" placeholder="用途说明，如 香港子面板" style="flex: 1" />
        <el-button type="primary" @click="createKey">生成</el-button>
      </div>
      <div v-if="newKey" class="key-result">
        <div class="qd-dim">请复制并保存，关闭后不再完整显示：</div>
        <div class="key-value qd-mono">{{ newKey }}</div>
        <el-button size="small" @click="copyKey">复制</el-button>
      </div>
      <el-table :data="filteredKeys" size="small" empty-text="暂无认证密钥">
        <el-table-column prop="name" label="名称" min-width="140" />
        <el-table-column prop="preview" label="密钥" width="160" class-name="qd-mono" />
        <el-table-column label="最后使用" width="150">
          <template #default="{ row }">{{ fmtTime(row.last_used) }}</template>
        </el-table-column>
        <el-table-column label="操作" width="80">
          <template #default="{ row }">
            <el-popconfirm title="删除该密钥？" @confirm="removeKey(row.id)">
              <template #reference><el-button link size="small" type="danger">删除</el-button></template>
            </el-popconfirm>
          </template>
        </el-table-column>
      </el-table>
    </el-dialog>

    <el-dialog v-model="dialogVisible" :title="editing ? '编辑子账户' : '新建子账户'" width="min(560px, 92vw)" class="account-dialog">
      <el-form :model="form" label-width="80px">
        <el-form-item label="用户名">
          <el-input v-model="form.username" :disabled="editing" placeholder="3-32 位字母、数字或下划线" />
        </el-form-item>
        <el-form-item v-if="!editing" label="初始密码">
          <el-input v-model="form.password" type="password" show-password placeholder="至少 6 位" />
        </el-form-item>
        <el-form-item label="备注">
          <el-input v-model="form.note" placeholder="例如：运维值班账号" />
        </el-form-item>
        <el-form-item v-if="!editing" label="认证密钥">
          <el-switch v-model="form.genKey" />
          <span class="pool-hint" style="margin-left: 10px">创建后自动生成并弹出认证密钥，供子面板注册使用</span>
        </el-form-item>
        <el-form-item label="资源池">
          <el-select
            v-model="form.pools"
            multiple
            filterable
            allow-create
            default-first-option
            placeholder="留空表示不限制"
            style="width: 100%"
          >
            <el-option v-for="p in poolOptions" :key="p" :label="p" :value="p" />
          </el-select>
          <div class="pool-hint">按数据中心分组限制子账户可见的节点，留空不限制</div>
        </el-form-item>
        <el-form-item label="配额">
          <div class="quota-grid">
            <div class="quota-item">
              <span>vCPU</span>
              <el-input-number v-model="form.quota.vcpu" :min="0" :max="256" size="small" controls-position="right" />
            </div>
            <div class="quota-item">
              <span>内存 GB</span>
              <el-input-number v-model="form.quota.mem_gb" :min="0" :max="4096" size="small" controls-position="right" />
            </div>
            <div class="quota-item">
              <span>磁盘 GB</span>
              <el-input-number v-model="form.quota.disk_gb" :min="0" :max="102400" size="small" controls-position="right" />
            </div>
            <div class="quota-item">
              <span>实例数</span>
              <el-input-number v-model="form.quota.vm_count" :min="0" :max="999" size="small" controls-position="right" />
            </div>
          </div>
          <div class="pool-hint">0 表示不限制；超出配额时面板会拦住对应操作</div>
        </el-form-item>
        <el-form-item label="角色">
          <div class="role-cards">
            <div
              v-for="r in roles"
              :key="r.value"
              class="role-card"
              :class="{ active: form.role === r.value }"
              @click="form.role = r.value"
            >
              <div class="role-head">
                <el-icon :size="16"><component :is="r.icon" /></el-icon>
                <strong>{{ r.label }}</strong>
                <el-icon v-if="form.role === r.value" class="check"><CircleCheckFilled /></el-icon>
              </div>
              <p>{{ r.desc }}</p>
            </div>
          </div>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" @click="submitUser">{{ editing ? '保存' : '创建' }}</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="quotaVisible" :title="`配额调整 · ${quotaUser}`" width="min(520px, 92vw)">
      <el-form label-width="82px">
        <el-form-item label="vCPU">
          <el-input-number v-model="quotaForm.vcpu" :min="0" :max="256" controls-position="right" />
        </el-form-item>
        <el-form-item label="内存 GB">
          <el-input-number v-model="quotaForm.mem_gb" :min="0" :max="4096" controls-position="right" />
        </el-form-item>
        <el-form-item label="磁盘 GB">
          <el-input-number v-model="quotaForm.disk_gb" :min="0" :max="102400" controls-position="right" />
        </el-form-item>
        <el-form-item label="实例数">
          <el-input-number v-model="quotaForm.vm_count" :min="0" :max="999" controls-position="right" />
        </el-form-item>
      </el-form>
      <div class="pool-hint">0 表示不限制；超出配额时面板会拦住对应操作</div>
      <template #footer>
        <el-button @click="quotaVisible = false">取消</el-button>
        <el-button type="primary" @click="submitQuota">保存配额</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="newVmVisible" :title="`新建虚拟机 · ${newVmUser}`" width="min(540px, 92vw)">
      <el-form :model="newVmForm" label-width="88px">
        <el-form-item label="名称"><el-input v-model="newVmForm.name" placeholder="例如 web-01" /></el-form-item>
        <el-form-item label="操作系统">
          <el-select v-model="newVmForm.os" style="width: 100%">
            <el-option v-for="o in osOptions" :key="o.value" :label="o.label" :value="o.value" />
          </el-select>
        </el-form-item>
        <el-form-item label="系统版本"><el-input v-model="newVmForm.version" placeholder="例如 24.04" /></el-form-item>
        <el-form-item label="资源池">
          <el-select v-model="newVmForm.pool" placeholder="选择已分配给该账户的资源池" clearable style="width: 100%">
            <el-option v-for="p in vmPools" :key="p" :label="p" :value="p" />
          </el-select>
        </el-form-item>
        <el-form-item label="CPU 核数"><el-input-number v-model="newVmForm.cpus" :min="1" :max="64" /></el-form-item>
        <el-form-item label="内存 GB"><el-input-number v-model="newVmForm.mem_gb" :min="1" :max="65536" /></el-form-item>
        <el-form-item label="磁盘 GB"><el-input-number v-model="newVmForm.disk_gb" :min="5" :max="10240" /></el-form-item>
      </el-form>
      <div class="pool-hint">累计资源不能超过该账户的配额（vCPU / 内存 / 磁盘 / 实例数）</div>
      <template #footer>
        <el-button @click="newVmVisible = false">取消</el-button>
        <el-button type="primary" @click="submitNewVM">创建</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="vmsVisible" :title="`管理虚拟机 · ${vmsUser}`" width="min(760px, 96vw)">
      <div class="vm-usage">
        <span>已用：{{ vmUsed.vcpu }} vCPU / {{ vmUsed.mem_gb }} GB / {{ vmUsed.disk_gb }} GB / {{ vmUsed.count }} 台</span>
        <span class="qd-dim">配额：{{ quotaSummary(vmQuota) }}</span>
        <el-button size="small" @click="openQuotaFromVMs">调整配额</el-button>
      </div>
      <el-table :data="vmList" size="small" empty-text="暂无虚拟机">
        <el-table-column prop="name" label="名称" min-width="140" />
        <el-table-column label="规格" width="170">
          <template #default="{ row }">{{ row.cpus }}C / {{ row.mem_gb }}G / {{ row.disk_gb }}GB</template>
        </el-table-column>
        <el-table-column prop="pool" label="资源池" width="120" />
        <el-table-column label="状态" width="92">
          <template #default="{ row }">
            <span class="status" :class="row.state === 'running' ? 'on' : ''">{{ row.state === 'running' ? '运行中' : '已停止' }}</span>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="140">
          <template #default="{ row }">
            <el-button link size="small" @click="vmAct(row, row.state === 'running' ? 'stop' : 'start')">
              {{ row.state === 'running' ? '停止' : '启动' }}
            </el-button>
            <el-popconfirm title="删除该虚拟机？" @confirm="vmRemove(row)">
              <template #reference><el-button link size="small" type="danger">删除</el-button></template>
            </el-popconfirm>
          </template>
        </el-table-column>
      </el-table>
      <template #footer>
        <el-button @click="viewUserKey">查看认证密钥</el-button>
        <el-button type="primary" @click="vmsVisible = false">关闭</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="pwdVisible" title="重置密码" width="420px">
      <el-form label-width="80px">
        <el-form-item label="账户"><span>{{ pwdUser }}</span></el-form-item>
        <el-form-item label="新密码">
          <el-input v-model="newPassword" type="password" show-password placeholder="至少 6 位" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="pwdVisible = false">取消</el-button>
        <el-button type="primary" @click="submitPassword">确认重置</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import {
  ArrowDown, CircleCheck, CircleCheckFilled, CircleClose, Key, Plus, Refresh, Search, Setting, User
} from '@element-plus/icons-vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { api } from '@/api'
import { useAuthStore } from '@/stores/auth'
import { fmtTime } from '@/utils/format'

const auth = useAuthStore()
const users = ref<any[]>([])
const loading = ref(false)
const keyword = ref('')
const roleFilter = ref('all')
const statusFilter = ref('all')
const page = ref(1)
const pageSize = 10
const selection = ref<any[]>([])

const dialogVisible = ref(false)
const editing = ref(false)
const form = reactive({
  username: '',
  password: '',
  role: 'user',
  note: '',
  pools: [] as string[],
  quota: { vcpu: 0, mem_gb: 0, disk_gb: 0, vm_count: 0 },
  genKey: true
})
const poolOptions = ref<string[]>([])

const pwdVisible = ref(false)
const pwdUser = ref('')
const newPassword = ref('')

const quotaVisible = ref(false)
const quotaUser = ref('')
const quotaForm = reactive({ vcpu: 0, mem_gb: 0, disk_gb: 0, vm_count: 0 })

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

const newVmVisible = ref(false)
const newVmUser = ref('')
const newVmPools = ref<string[]>([])
const newVmForm = reactive({ name: '', os: 'ubuntu', version: '', cpus: 2, mem_gb: 4, disk_gb: 40, pool: '' })
const vmPools = computed(() => (newVmPools.value.length ? newVmPools.value : poolOptions.value))

const vmsVisible = ref(false)
const vmsUser = ref('')
const vmList = ref<any[]>([])
const vmQuota = ref<any>({})
const vmUsed = ref<any>({ vcpu: 0, mem_gb: 0, disk_gb: 0, count: 0 })

function quotaSummary(q: any) {
  if (!q || (!q.vcpu && !q.mem_gb && !q.disk_gb && !q.vm_count)) return '不限制'
  return `${q.vcpu || 0} vCPU / ${q.mem_gb || 0} GB / ${q.disk_gb || 0} GB / ${q.vm_count || 0} 台`
}

function openNewVM(row: any) {
  newVmUser.value = row.username
  newVmPools.value = Array.isArray(row.pools) ? [...row.pools] : []
  Object.assign(newVmForm, {
    name: '', os: 'ubuntu', version: '', cpus: 2, mem_gb: 4, disk_gb: 40,
    pool: newVmPools.value[0] || ''
  })
  newVmVisible.value = true
}

async function submitNewVM() {
  if (!newVmForm.name.trim()) {
    ElMessage.warning('请填写虚拟机名称')
    return
  }
  try {
    await api.adminUserVMCreate(newVmUser.value, { ...newVmForm })
    ElMessage.success('虚拟机已创建')
    newVmVisible.value = false
    load()
  } catch {}
}

async function openVMs(row: any) {
  vmsUser.value = row.username
  vmsVisible.value = true
  await loadVMs(row.username)
}

async function loadVMs(name: string) {
  try {
    const res = await api.adminUserVMs(name)
    vmList.value = res.items || []
    vmQuota.value = res.quota || {}
    vmUsed.value = res.used || { vcpu: 0, mem_gb: 0, disk_gb: 0, count: 0 }
  } catch {}
}

async function vmAct(row: any, action: 'start' | 'stop') {
  try {
    await api.adminUserVMAction(vmsUser.value, row.id, action)
    await loadVMs(vmsUser.value)
  } catch {}
}

async function vmRemove(row: any) {
  try {
    await api.adminUserVMDelete(vmsUser.value, row.id)
    await loadVMs(vmsUser.value)
  } catch {}
}

function openQuotaFromVMs() {
  openQuota({ username: vmsUser.value, quota: vmQuota.value })
}

const keysVisible = ref(false)
const keyFilter = ref('')
const filteredKeys = computed(() => {
  if (!keyFilter.value) return keys.value
  return keys.value.filter((k: any) => k.username === keyFilter.value)
})

function viewUserKey() {
  keyFilter.value = vmsUser.value
  newKey.value = ''
  keysVisible.value = true
  loadKeys()
}
const keys = ref<any[]>([])
const newKey = ref('')
const keyForm = reactive({ name: '' })

async function openKeys() {
  keysVisible.value = true
  keyFilter.value = ''
  newKey.value = ''
  await loadKeys()
}

async function loadKeys() {
  try {
    const res = await api.pairKeys()
    keys.value = res.items || []
  } catch {}
}

async function createKey() {
  try {
    const k = await api.pairKeyCreate({ name: keyForm.name, expire_hours: 0 })
    newKey.value = k.key
    keyForm.name = ''
    await loadKeys()
  } catch {}
}

async function removeKey(id: string) {
  try {
    await api.pairKeyDelete(id)
    await loadKeys()
  } catch {}
}

async function copyKey() {
  try {
    await navigator.clipboard.writeText(newKey.value)
    ElMessage.success('已复制')
  } catch {
    ElMessage.warning('复制失败，请手动选择复制')
  }
}

function openQuota(row: any) {
  quotaUser.value = row.username
  quotaForm.vcpu = row.quota?.vcpu || 0
  quotaForm.mem_gb = row.quota?.mem_gb || 0
  quotaForm.disk_gb = row.quota?.disk_gb || 0
  quotaForm.vm_count = row.quota?.vm_count || 0
  quotaVisible.value = true
}

async function submitQuota() {
  try {
    await api.updateUser(quotaUser.value, { quota: { ...quotaForm } })
    quotaVisible.value = false
    ElMessage.success('配额已更新')
    load()
  } catch {}
}

const roles = [
  { value: 'user', label: '普通用户', desc: '容器、虚拟机、站点与网络操作', icon: User }
]

const enabledCount = computed(() => users.value.filter((u) => !u.disabled).length)
const assignedCPU = computed(() => users.value.reduce((sum, u) => sum + ((u.quota && u.quota.vcpu) || 0), 0))

function quotaText(q: any) {
  if (!q || (!q.vcpu && !q.mem_gb && !q.disk_gb && !q.vm_count)) return '不限制'
  return `${q.vcpu || 0}C / ${q.mem_gb || 0}G / ${q.disk_gb || 0}GB / ${q.vm_count || 0}台`
}

const filteredUsers = computed(() => {
  const kw = keyword.value.trim().toLowerCase()
  return users.value.filter((u) => {
    if (roleFilter.value !== 'all' && u.role !== roleFilter.value) return false
    if (statusFilter.value === 'enabled' && u.disabled) return false
    if (statusFilter.value === 'disabled' && !u.disabled) return false
    if (kw && !(`${u.username} ${u.note || ''}`.toLowerCase().includes(kw))) return false
    return true
  })
})

const pagedUsers = computed(() => {
  const start = (page.value - 1) * pageSize
  return filteredUsers.value.slice(start, start + pageSize)
})

watch([keyword, roleFilter, statusFilter], () => {
  page.value = 1
})

function roleLabel(role: string) {
  return role === 'admin' ? '管理员' : '普通用户'
}
function roleTag(role: string) {
  return role === 'admin' ? 'danger' : 'primary'
}

async function load() {
  loading.value = true
  try {
    const [list, pools] = await Promise.all([api.users(), api.resourcePools().catch(() => ({ items: [] }))])
    users.value = (list || []).filter((u: any) => u.role !== 'admin')
    poolOptions.value = pools.items || []
    selection.value = []
  } finally {
    loading.value = false
  }
}

function openCreate() {
  editing.value = false
  form.username = ''
  form.password = ''
  form.role = 'user'
  form.note = ''
  form.pools = []
  form.quota = { vcpu: 0, mem_gb: 0, disk_gb: 0, vm_count: 0 }
  dialogVisible.value = true
}

function openEdit(row: any) {
  editing.value = true
  form.username = row.username
  form.password = ''
  form.role = row.role || 'user'
  form.note = row.note || ''
  form.pools = Array.isArray(row.pools) ? [...row.pools] : []
  form.quota = {
    vcpu: row.quota?.vcpu || 0,
    mem_gb: row.quota?.mem_gb || 0,
    disk_gb: row.quota?.disk_gb || 0,
    vm_count: row.quota?.vm_count || 0
  }
  dialogVisible.value = true
}

async function submitUser() {
  if (!editing.value) {
    if (form.username.trim().length < 3 || form.password.length < 6) {
      ElMessage.warning('用户名至少 3 位，密码至少 6 位')
      return
    }
    try {
      const name = form.username.trim()
      await api.createUser({ username: name, password: form.password, role: form.role, note: form.note, pools: form.pools, quota: form.quota })
      dialogVisible.value = false
      if (form.genKey) {
        const k = await api.pairKeyCreate({ name: '账户:' + name, username: name })
        newKey.value = k.key
        keysVisible.value = true
        await loadKeys()
      }
      ElMessage.success('子账户已创建')
      load()
    } catch {}
    return
  }
  try {
    await api.updateUser(form.username, { role: form.role, note: form.note, pools: form.pools, quota: form.quota })
    dialogVisible.value = false
    ElMessage.success('已保存')
    load()
  } catch {}
}

function openPassword(row: any) {
  pwdUser.value = row.username
  newPassword.value = ''
  pwdVisible.value = true
}

async function submitPassword() {
  if (newPassword.value.length < 6) {
    ElMessage.warning('密码至少 6 位')
    return
  }
  try {
    await api.updateUser(pwdUser.value, { password: newPassword.value })
    pwdVisible.value = false
    ElMessage.success('密码已重置')
  } catch {}
}

async function toggleDisabled(row: any) {
  try {
    await api.updateUser(row.username, { disabled: !row.disabled })
    ElMessage.success(row.disabled ? '账户已启用' : '账户已禁用')
    load()
  } catch {}
}

async function batchSet(disabled: boolean) {
  if (!selection.value.length) return
  try {
    await ElMessageBox.confirm(
      `确认${disabled ? '禁用' : '启用'}选中的 ${selection.value.length} 个账户？`,
      disabled ? '批量禁用' : '批量启用',
      { type: 'warning' }
    )
  } catch {
    return
  }
  let done = 0
  for (const row of selection.value) {
    try {
      await api.updateUser(row.username, { disabled })
      done++
    } catch {}
  }
  ElMessage.success(`已处理 ${done} 个账户`)
  load()
}

async function removeUser(row: any) {
  try {
    await ElMessageBox.confirm(`确认删除子账户「${row.username}」？删除后不可恢复。`, '删除账户', {
      type: 'warning',
      confirmButtonText: '删除',
      cancelButtonText: '取消'
    })
  } catch {
    return
  }
  try {
    await api.deleteUser(row.username)
    ElMessage.success('账户已删除')
    load()
  } catch {}
}

function onCommand(row: any, cmd: string) {
  if (cmd === 'edit') return openEdit(row)
  if (cmd === 'newvm') return openNewVM(row)
  if (cmd === 'vms') return openVMs(row)
  if (cmd === 'quota') return openQuota(row)
  if (cmd === 'keys') return openKeys()
  if (cmd === 'password') return openPassword(row)
  if (cmd === 'toggle') return toggleDisabled(row)
  if (cmd === 'delete') return removeUser(row)
}

onMounted(load)
</script>

<style scoped lang="scss">
.accounts-page {
  gap: 18px;
}

.page-head {
  display: flex;
  align-items: flex-end;
  justify-content: space-between;
  gap: 16px;
  flex-wrap: wrap;

  h2 {
    margin: 0 0 4px;
    font-size: 20px;
    font-weight: 650;
  }

  p {
    margin: 0;
    font-size: 13px;
    color: var(--qd-text-dim);
  }
}

.head-actions {
  display: flex;
  gap: 10px;
}

.stats {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 14px;
}

.stat {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 16px 18px;
  background: var(--qd-card-bg);
  border: 1px solid var(--qd-border);
  border-radius: 12px;
  box-shadow: var(--qd-shadow);
}

.stat-icon {
  width: 38px;
  height: 38px;
  border-radius: 10px;
  display: grid;
  place-items: center;
  flex: 0 0 38px;

  &.blue {
    background: rgba(59, 130, 246, 0.12);
    color: #3b82f6;
  }

  &.green {
    background: rgba(52, 211, 153, 0.14);
    color: #059669;
  }

  &.gray {
    background: rgba(148, 163, 184, 0.16);
    color: #64748b;
  }

  &.amber {
    background: rgba(251, 191, 36, 0.16);
    color: #d97706;
  }
}

.stat-body {
  display: flex;
  flex-direction: column;
  gap: 4px;

  span {
    font-size: 12px;
    color: var(--qd-text-mute);
  }

  strong {
    font-size: 22px;
    font-family: 'JetBrains Mono', monospace;
    line-height: 1.1;

    &.ok {
      color: var(--qd-success);
    }
  }
}

.table-card {
  padding: 0;
  overflow: hidden;
}

.toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 14px 18px;
  border-bottom: 1px solid var(--qd-border);
  flex-wrap: wrap;
}

.filters {
  display: flex;
  gap: 10px;
  flex-wrap: wrap;
}

.batch {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 12.5px;
}

.table-card :deep(.el-table) {
  padding: 0 8px;
}

.user-cell {
  display: flex;
  align-items: center;
  gap: 10px;
}

.user-avatar {
  width: 32px;
  height: 32px;
  border-radius: 9px;
  display: grid;
  place-items: center;
  font-size: 12.5px;
  font-weight: 700;
  color: #fff;
  background: linear-gradient(135deg, #3b82f6, #22d3ee);
  flex: 0 0 32px;

  &.off {
    background: #94a3b8;
  }
}

.user-meta {
  min-width: 0;
}

.user-name {
  font-size: 13px;
  font-weight: 500;
  display: flex;
  align-items: center;
  gap: 6px;
}

.self-tag {
  font-size: 10px;
  padding: 0 6px;
  line-height: 16px;
  border-radius: 4px;
  color: var(--qd-primary);
  background: var(--qd-primary-soft);
}

.small {
  font-size: 11px;
}

.status {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-size: 12px;

  &::before {
    content: '';
    width: 7px;
    height: 7px;
    border-radius: 50%;
    background: var(--qd-text-mute);
  }

  &.on {
    color: var(--qd-success);

    &::before {
      background: var(--qd-success);
    }
  }

  &.off {
    color: var(--qd-text-mute);
  }
}

.pager {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 12px 18px;
  border-top: 1px solid var(--qd-border);
  font-size: 12.5px;
}

.role-cards {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 10px;
  width: 100%;
}

.pool-hint {
  margin-top: 6px;
  font-size: 11.5px;
  color: var(--qd-text-mute);
  line-height: 1.6;
}

.quota-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 10px;
  width: 100%;
}

@media (max-width: 600px) {
  .quota-grid {
    grid-template-columns: minmax(0, 1fr);
  }
}

.quota-item {
  display: flex;
  flex-direction: column;
  gap: 4px;

  span {
    font-size: 11.5px;
    color: var(--qd-text-mute);
  }
}

.quota-text {
  font-size: 12px;
  font-family: 'JetBrains Mono', monospace;
  color: var(--qd-text-dim);
}

.key-create {
  display: flex;
  gap: 10px;
  margin-bottom: 14px;
}

.key-result {
  padding: 12px 14px;
  border: 1px solid var(--qd-border);
  border-radius: 10px;
  background: var(--qd-card-hover);
  margin-bottom: 14px;
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.key-value {
  font-size: 15px;
  font-weight: 600;
  color: var(--qd-primary);
  letter-spacing: 0.5px;
  word-break: break-all;
}

.vm-usage {
  display: flex;
  align-items: center;
  gap: 12px;
  flex-wrap: wrap;
  font-size: 12.5px;
  margin-bottom: 12px;
}

.role-card {
  border: 1px solid var(--qd-border);
  border-radius: 10px;
  padding: 12px;
  cursor: pointer;
  transition: all 0.18s ease;
  background: var(--qd-card-hover);

  &:hover {
    border-color: var(--qd-border-strong);
  }

  &.active {
    border-color: var(--qd-primary);
    background: var(--qd-primary-soft);
  }

  .role-head {
    display: flex;
    align-items: center;
    gap: 6px;
    margin-bottom: 6px;
    font-size: 13px;

    .check {
      margin-left: auto;
      color: var(--qd-primary);
    }
  }

  p {
    margin: 0;
    font-size: 11.5px;
    line-height: 1.6;
    color: var(--qd-text-dim);
  }
}

@media (max-width: 1100px) {
  .stats {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }

  .role-cards {
    grid-template-columns: minmax(0, 1fr);
  }
}
</style>
