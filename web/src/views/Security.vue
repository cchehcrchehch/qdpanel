<template>
  <div class="qd-page">
    <div class="qd-page-head">
      <div>
        <h2>安全</h2>
        <p>访问入口、防火墙与账户安全</p>
      </div>
    </div>

    <div class="two-col">
      <div class="qd-card">
        <div class="qd-card-title">
          <h3>安全入口</h3>
          <router-link class="sub" to="/settings">修改</router-link>
        </div>
        <div class="entry">
          <span class="qd-pill" :class="entry ? 'ok' : 'warn'">{{ entry ? '已启用' : '未设置' }}</span>
          <code class="qd-mono">{{ entry ? '/' + entry + '/api' : '面板可直接通过根路径访问' }}</code>
        </div>
        <p class="desc">启用后，除入口路径外的所有访问都会返回 404，可有效规避端口扫描与暴力探测。</p>
      </div>

      <div class="qd-card">
        <div class="qd-card-title"><h3>登录保护</h3></div>
        <div class="kv">
          <div class="row"><span>失败锁定</span><b>连续 5 次失败后锁定 5 分钟</b></div>
          <div class="row"><span>令牌有效期</span><b>7 天</b></div>
          <div class="row"><span>当前账户</span><b>{{ auth.user?.username || '-' }}</b></div>
        </div>
      </div>
    </div>

    <div class="qd-card">
      <div class="qd-card-title">
        <h3>防火墙</h3>
        <router-link class="sub" to="/network">前往管理</router-link>
      </div>
      <div class="fw-summary">
        <div class="fw-item">
          <span>规则数量</span>
          <strong>{{ ruleCount }}</strong>
        </div>
        <div class="fw-item">
          <span>后端</span>
          <strong>{{ fwBackend || '未检测到' }}</strong>
        </div>
        <div class="fw-item">
          <span>端口转发</span>
          <strong>{{ forwardCount }}</strong>
        </div>
      </div>
    </div>

    <div v-if="app.proMode" class="qd-card">
      <div class="qd-card-title">
        <h3>面板子账户</h3>
        <el-button size="small" @click="openCreate">新建用户</el-button>
      </div>
      <el-table :data="users" size="small">
        <el-table-column prop="username" label="用户名" min-width="140" />
        <el-table-column label="角色" width="120">
          <template #default="{ row }">{{ row.role === 'admin' ? '管理员' : '普通用户' }}</template>
        </el-table-column>
        <el-table-column label="最后登录" width="170">
          <template #default="{ row }">{{ fmtTime(row.last_login) }}</template>
        </el-table-column>
        <el-table-column label="操作" width="90">
          <template #default="{ row }">
            <el-popconfirm title="确认删除该账户？" @confirm="removeUser(row.username)">
              <template #reference>
                <el-button link size="small" type="danger" :disabled="row.username === auth.user?.username">删除</el-button>
              </template>
            </el-popconfirm>
          </template>
        </el-table-column>
      </el-table>
    </div>

    <div v-else class="qd-card">
      <div class="qd-card-title"><h3>面板子账户</h3></div>
      <p class="desc">面板子账户管理仅在专业模式下可用。到「设置 → 专业设置」开启专业模式后即可创建与管理子账户。</p>
      <router-link to="/settings"><el-button size="small">前往设置</el-button></router-link>
    </div>

    <el-dialog v-model="dialogVisible" title="新建用户" width="440px">
      <el-form :model="form" label-width="72px">
        <el-form-item label="用户名"><el-input v-model="form.username" /></el-form-item>
        <el-form-item label="密码"><el-input v-model="form.password" type="password" show-password /></el-form-item>
        <el-form-item label="角色">
          <el-radio-group v-model="form.role">
            <el-radio-button label="admin">管理员</el-radio-button>
            <el-radio-button label="user">普通用户</el-radio-button>
          </el-radio-group>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" @click="createUser">创建</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { api } from '@/api'
import { useAuthStore } from '@/stores/auth'
import { useAppStore } from '@/stores/app'
import { fmtTime } from '@/utils/format'

const auth = useAuthStore()
const app = useAppStore()
const entry = ref('')
const fwBackend = ref('')
const ruleCount = ref(0)
const forwardCount = ref(0)
const users = ref<any[]>([])
const dialogVisible = ref(false)
const form = reactive({ username: '', password: '', role: 'user' })

async function load() {
  const [firewall, forwards, userList] = await Promise.all([api.firewall(), api.forwards(), api.users()])
  fwBackend.value = firewall.backend
  ruleCount.value = (firewall.rules || []).length
  forwardCount.value = (forwards.items || []).length
  users.value = userList || []
  const st = await api.settings()
  entry.value = st.security_entry
  app.settings = st
}

function openCreate() {
  form.username = ''
  form.password = ''
  form.role = 'user'
  dialogVisible.value = true
}

async function createUser() {
  try {
    await api.createUser({ ...form })
    dialogVisible.value = false
    ElMessage.success('用户已创建')
    load()
  } catch {}
}

async function removeUser(name: string) {
  try {
    await api.deleteUser(name)
    ElMessage.success('用户已删除')
    load()
  } catch {}
}

onMounted(load)
</script>

<style scoped lang="scss">
.two-col {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 16px;
}

.entry {
  display: flex;
  align-items: center;
  gap: 12px;
  flex-wrap: wrap;
  margin-bottom: 10px;

  code {
    font-size: 12px;
    padding: 4px 10px;
    border-radius: 7px;
    background: rgba(255, 255, 255, 0.05);
    color: var(--qd-text-dim);
  }
}

.desc {
  margin: 0;
  color: var(--qd-text-dim);
  font-size: 12.5px;
  line-height: 1.6;
}

.kv {
  display: flex;
  flex-direction: column;
  gap: 10px;

  .row {
    display: flex;
    justify-content: space-between;
    font-size: 12.5px;

    span {
      color: var(--qd-text-mute);
    }
  }
}

.fw-summary {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 16px;
}

.fw-item {
  display: flex;
  flex-direction: column;
  gap: 6px;
  padding: 14px 16px;
  border-radius: 10px;
  border: 1px solid var(--qd-border);
  background: rgba(255, 255, 255, 0.02);

  span {
    font-size: 12px;
    color: var(--qd-text-mute);
  }

  strong {
    font-size: 18px;
    font-family: 'JetBrains Mono', monospace;
  }
}

@media (max-width: 1000px) {
  .two-col {
    grid-template-columns: minmax(0, 1fr);
  }
}
</style>
