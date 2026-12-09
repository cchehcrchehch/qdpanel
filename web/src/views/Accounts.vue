<template>
  <div class="qd-page">
    <div class="qd-page-head">
      <div>
        <h2>子账户</h2>
        <p>为团队创建面板子账户，按角色分配访问能力</p>
      </div>
      <div class="head-actions">
        <el-input v-model="keyword" size="small" placeholder="搜索账户" clearable style="width: 180px">
          <template #prefix><el-icon><Search /></el-icon></template>
        </el-input>
        <el-button type="primary" size="small" @click="openCreate">新建子账户</el-button>
      </div>
    </div>

    <div class="account-stats">
      <div class="account-stat">
        <span>账户总数</span>
        <strong>{{ users.length }}</strong>
      </div>
      <div class="account-stat">
        <span>启用中</span>
        <strong class="ok">{{ enabledCount }}</strong>
      </div>
      <div class="account-stat">
        <span>已禁用</span>
        <strong>{{ users.length - enabledCount }}</strong>
      </div>
      <div class="account-stat">
        <span>管理员</span>
        <strong>{{ adminCount }}</strong>
      </div>
    </div>

    <div class="qd-card">
      <el-table :data="filteredUsers" size="small" empty-text="暂无子账户">
        <el-table-column label="账户" min-width="180">
          <template #default="{ row }">
            <div class="user-cell">
              <div class="user-avatar">{{ row.username.slice(0, 1).toUpperCase() }}</div>
              <div>
                <div class="user-name">{{ row.username }}</div>
                <div class="qd-dim small">{{ row.note || '未填写备注' }}</div>
              </div>
            </div>
          </template>
        </el-table-column>
        <el-table-column label="角色" width="110">
          <template #default="{ row }">
            <el-tag size="small" :type="roleTag(row.role)">{{ roleLabel(row.role) }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column label="状态" width="96">
          <template #default="{ row }">
            <span class="status-dot" :class="row.disabled ? 'off' : 'on'">{{ row.disabled ? '已禁用' : '正常' }}</span>
          </template>
        </el-table-column>
        <el-table-column label="创建时间" width="150">
          <template #default="{ row }">{{ fmtTime(row.created_at) }}</template>
        </el-table-column>
        <el-table-column label="最后登录" width="150">
          <template #default="{ row }">{{ fmtTime(row.last_login) }}</template>
        </el-table-column>
        <el-table-column label="操作" width="150">
          <template #default="{ row }">
            <el-dropdown trigger="click" @command="(cmd: string) => onCommand(row, cmd)">
              <el-button link size="small">
                管理<el-icon class="el-icon--right"><ArrowDown /></el-icon>
              </el-button>
              <template #dropdown>
                <el-dropdown-menu>
                  <el-dropdown-item command="edit">编辑角色与备注</el-dropdown-item>
                  <el-dropdown-item command="password">重置密码</el-dropdown-item>
                  <el-dropdown-item command="toggle">{{ row.disabled ? '启用账户' : '禁用账户' }}</el-dropdown-item>
                  <el-dropdown-item command="delete" divided>删除账户</el-dropdown-item>
                </el-dropdown-menu>
              </template>
            </el-dropdown>
          </template>
        </el-table-column>
      </el-table>
    </div>

    <el-dialog v-model="dialogVisible" :title="editing ? '编辑子账户' : '新建子账户'" width="460px">
      <el-form :model="form" label-width="80px">
        <el-form-item label="用户名">
          <el-input v-model="form.username" :disabled="editing" placeholder="3-32 位字母、数字或下划线" />
        </el-form-item>
        <el-form-item v-if="!editing" label="初始密码">
          <el-input v-model="form.password" type="password" show-password placeholder="至少 6 位" />
        </el-form-item>
        <el-form-item label="角色">
          <el-radio-group v-model="form.role">
            <el-radio-button label="admin">管理员</el-radio-button>
            <el-radio-button label="operator">运维</el-radio-button>
            <el-radio-button label="viewer">只读</el-radio-button>
          </el-radio-group>
        </el-form-item>
        <el-form-item label="备注">
          <el-input v-model="form.note" placeholder="例如：运维值班账号" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" @click="submitUser">{{ editing ? '保存' : '创建' }}</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="pwdVisible" title="重置子账户密码" width="420px">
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
import { computed, onMounted, reactive, ref } from 'vue'
import { ArrowDown, Search } from '@element-plus/icons-vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { api } from '@/api'
import { fmtTime } from '@/utils/format'

const users = ref<any[]>([])
const keyword = ref('')
const dialogVisible = ref(false)
const editing = ref(false)
const form = reactive({ username: '', password: '', role: 'operator', note: '' })
const pwdVisible = ref(false)
const pwdUser = ref('')
const newPassword = ref('')

const enabledCount = computed(() => users.value.filter((u) => !u.disabled).length)
const adminCount = computed(() => users.value.filter((u) => u.role === 'admin').length)
const filteredUsers = computed(() => {
  const kw = keyword.value.trim().toLowerCase()
  if (!kw) return users.value
  return users.value.filter((u) => u.username.toLowerCase().includes(kw) || (u.note || '').toLowerCase().includes(kw))
})

function roleLabel(role: string) {
  return role === 'admin' ? '管理员' : role === 'operator' ? '运维' : '只读'
}
function roleTag(role: string) {
  return role === 'admin' ? 'danger' : role === 'operator' ? 'warning' : 'info'
}

async function load() {
  const list = await api.users()
  users.value = list || []
}

function openCreate() {
  editing.value = false
  form.username = ''
  form.password = ''
  form.role = 'operator'
  form.note = ''
  dialogVisible.value = true
}

function openEdit(row: any) {
  editing.value = true
  form.username = row.username
  form.password = ''
  form.role = row.role || 'operator'
  form.note = row.note || ''
  dialogVisible.value = true
}

async function submitUser() {
  if (!editing.value) {
    if (form.username.trim().length < 3 || form.password.length < 6) {
      ElMessage.warning('用户名至少 3 位，密码至少 6 位')
      return
    }
    try {
      await api.createUser({ username: form.username.trim(), password: form.password, role: form.role, note: form.note })
      dialogVisible.value = false
      ElMessage.success('子账户已创建')
      load()
    } catch {}
    return
  }
  try {
    await api.updateUser(form.username, { role: form.role, note: form.note })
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

async function removeUser(row: any) {
  try {
    await ElMessageBox.confirm(`确认删除子账户「${row.username}」？`, '删除账户', { type: 'warning' })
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
  if (cmd === 'password') return openPassword(row)
  if (cmd === 'toggle') return toggleDisabled(row)
  if (cmd === 'delete') return removeUser(row)
}

onMounted(load)
</script>

<style scoped lang="scss">
.head-actions {
  display: flex;
  gap: 10px;
  align-items: center;
}

.account-stats {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 14px;
}

.account-stat {
  padding: 14px 16px;
  border: 1px solid var(--qd-border);
  border-radius: 12px;
  background: var(--qd-card-bg);
  display: flex;
  flex-direction: column;
  gap: 6px;

  span {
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

.user-cell {
  display: flex;
  align-items: center;
  gap: 10px;
}

.user-avatar {
  width: 30px;
  height: 30px;
  border-radius: 9px;
  display: grid;
  place-items: center;
  font-size: 12px;
  font-weight: 700;
  color: #fff;
  background: linear-gradient(135deg, #3b82f6, #22d3ee);
  flex: 0 0 30px;
}

.user-name {
  font-size: 13px;
  font-weight: 500;
}

.small {
  font-size: 11px;
}

.status-dot {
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
}

@media (max-width: 1000px) {
  .account-stats {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}
</style>
