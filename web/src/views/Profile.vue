<template>
  <div class="qd-page">
    <div class="qd-page-head">
      <div>
        <h2>个人中心</h2>
        <p>账户信息、密码与登录状态</p>
      </div>
      <el-button size="small" @click="logout">退出登录</el-button>
    </div>

    <div class="qd-card profile-card">
      <div class="profile-head">
        <div class="avatar">{{ (user?.username || 'A').slice(0, 1).toUpperCase() }}</div>
        <div class="identity">
          <div class="name-row">
            <strong>{{ user?.username }}</strong>
            <el-tag size="small" :type="roleTag">{{ roleLabel }}</el-tag>
          </div>
          <div class="qd-dim">{{ user?.note || '未填写备注' }}</div>
        </div>
        <span class="qd-pill" :class="user?.disabled ? 'off' : 'ok'">{{ user?.disabled ? '已禁用' : '账户正常' }}</span>
      </div>

      <div class="grid">
        <div class="row"><span>账户角色</span><b>{{ roleLabel }}</b></div>
        <div class="row"><span>创建时间</span><b>{{ fmtTime(user?.created_at) }}</b></div>
        <div class="row"><span>最后登录</span><b>{{ fmtTime(user?.last_login) }}</b></div>
        <div class="row"><span>令牌有效期</span><b>7 天</b></div>
        <div class="row"><span>资源池</span><b>{{ (user?.pools || []).join('、') || '不限制' }}</b></div>
        <div class="row"><span>配额</span><b>{{ quotaText }}</b></div>
      </div>

      <div class="role-note">
        {{ roleDesc }}
      </div>
    </div>

    <div class="two-col">
      <div class="qd-card">
        <div class="qd-card-title"><h3>修改密码</h3></div>
        <el-form label-width="88px">
          <el-form-item label="原密码">
            <el-input v-model="pwd.old" type="password" show-password />
          </el-form-item>
          <el-form-item label="新密码">
            <el-input v-model="pwd.new1" type="password" show-password />
          </el-form-item>
          <el-form-item label="确认密码">
            <el-input v-model="pwd.new2" type="password" show-password />
          </el-form-item>
          <el-form-item>
            <el-button type="primary" @click="changePassword">保存新密码</el-button>
          </el-form-item>
        </el-form>
      </div>

      <div class="qd-card">
        <div class="qd-card-title"><h3>登录安全</h3></div>
        <div class="grid">
          <div class="row"><span>失败锁定</span><b>连续 5 次失败锁定 5 分钟</b></div>
          <div class="row"><span>密码存储</span><b>PBKDF2-HMAC-SHA256</b></div>
          <div class="row"><span>令牌</span><b>HS256 JWT，7 天过期</b></div>
        </div>
        <p class="tip">修改密码后，其他设备上的旧令牌仍然有效直到过期；如需立即失效，请联系管理员重置密码。</p>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { api } from '@/api'
import { useAuthStore } from '@/stores/auth'
import { fmtTime } from '@/utils/format'

const auth = useAuthStore()
const router = useRouter()
const user = ref<any>(auth.user || null)
const pwd = reactive({ old: '', new1: '', new2: '' })

const roleLabel = computed(() => (user.value?.role === 'admin' ? '管理员' : '普通用户'))

const roleTag = computed(() => (user.value?.role === 'admin' ? 'danger' : 'primary'))

const quotaText = computed(() => {
  const q = user.value?.quota
  if (!q || (!q.vcpu && !q.mem_gb && !q.disk_gb && !q.vm_count)) return '不限制'
  return `${q.vcpu || 0} vCPU / ${q.mem_gb || 0} GB 内存 / ${q.disk_gb || 0} GB 磁盘 / ${q.vm_count || 0} 台实例`
})

const roleDesc = computed(() => {
  const r = user.value?.role
  if (r === 'admin') return '管理员：可管理账户、设置、组件安装与全部运维操作。'
  return '普通用户：可执行容器、虚拟机、站点与网络操作，账户与面板设置由管理员维护。'
})

async function load() {
  try {
    const me = await api.me()
    user.value = me
    auth.user = me as any
  } catch {}
}

async function changePassword() {
  if (!pwd.old || !pwd.new1) {
    ElMessage.warning('请填写原密码与新密码')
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

function logout() {
  auth.logout()
  router.push('/login')
}

onMounted(load)
</script>

<style scoped lang="scss">
.profile-card {
  display: flex;
  flex-direction: column;
  gap: 18px;
}

.profile-head {
  display: flex;
  align-items: center;
  gap: 14px;
}

.avatar {
  width: 52px;
  height: 52px;
  border-radius: 14px;
  display: grid;
  place-items: center;
  font-size: 22px;
  font-weight: 700;
  color: #fff;
  background: linear-gradient(135deg, #3b82f6, #22d3ee);
}

.identity {
  flex: 1;

  .name-row {
    display: flex;
    align-items: center;
    gap: 10px;
    margin-bottom: 4px;

    strong {
      font-size: 16px;
    }
  }
}

.grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 12px 24px;

  .row {
    display: flex;
    justify-content: space-between;
    font-size: 12.5px;
    gap: 12px;

    span {
      color: var(--qd-text-mute);
      flex: 0 0 auto;
    }

    b {
      font-weight: 500;
      text-align: right;
    }
  }
}

.role-note {
  padding: 10px 12px;
  border-radius: 9px;
  border: 1px dashed var(--qd-border);
  font-size: 12.5px;
  color: var(--qd-text-dim);
  line-height: 1.7;
}

.two-col {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 16px;
}

.tip {
  margin: 14px 0 0;
  font-size: 12px;
  color: var(--qd-text-mute);
  line-height: 1.7;
}

@media (max-width: 1000px) {
  .two-col {
    grid-template-columns: minmax(0, 1fr);
  }

  .grid {
    grid-template-columns: minmax(0, 1fr);
  }
}
</style>
