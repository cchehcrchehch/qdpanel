<template>
  <div class="portal-home">
    <header class="bar">
      <div class="left">
        <div class="logo">Q</div>
        <div>
          <strong>QdPanel</strong>
          <span>子账户门户</span>
        </div>
      </div>
      <div class="right">
        <span class="who">{{ user?.username }} · {{ roleLabel }}</span>
        <el-button size="small" text @click="$router.push('/profile')">个人中心</el-button>
        <el-button v-if="isAdmin" size="small" @click="openAdmin">管理面板</el-button>
        <el-button size="small" text @click="logout">退出</el-button>
      </div>
    </header>

    <main class="content">
      <div class="qd-card">
        <div class="qd-card-title">
          <h3>资源概览</h3>
          <span class="sub">只读数据 · 每 5 秒刷新</span>
        </div>
        <div class="metrics">
          <div class="metric">
            <span>CPU</span>
            <strong>{{ cpuText }}</strong>
          </div>
          <div class="metric">
            <span>内存</span>
            <strong>{{ memText }}</strong>
          </div>
          <div class="metric">
            <span>磁盘</span>
            <strong>{{ diskText }}</strong>
          </div>
          <div class="metric">
            <span>运行时长</span>
            <strong>{{ uptime }}</strong>
          </div>
        </div>
      </div>

      <div class="qd-card">
        <div class="qd-card-title"><h3>我的账户</h3></div>
        <div class="kv">
          <div class="row"><span>用户名</span><b>{{ user?.username }}</b></div>
          <div class="row"><span>角色</span><b>{{ roleLabel }}</b></div>
          <div class="row"><span>备注</span><b>{{ user?.note || '未填写' }}</b></div>
          <div class="row"><span>资源池</span><b>{{ (user?.pools || []).join('、') || '不限制' }}</b></div>
          <div class="row"><span>配额</span><b>{{ quotaText }}</b></div>
          <div class="row"><span>最后登录</span><b>{{ fmtTime(user?.last_login) }}</b></div>
        </div>
        <p class="tip">{{ roleDesc }}</p>
      </div>

      <div class="qd-card">
        <div class="qd-card-title"><h3>可用能力</h3></div>
        <div class="caps">
          <router-link v-for="c in capabilities" :key="c.path" :to="c.path" class="cap">
            <strong>{{ c.title }}</strong>
            <span>{{ c.desc }}</span>
          </router-link>
        </div>
      </div>
    </main>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { api } from '@/api'
import { useAuthStore } from '@/stores/auth'
import { fmtBytes, fmtTime, fmtUptime } from '@/utils/format'

const auth = useAuthStore()
const router = useRouter()
const user = ref<any>(null)
const ov = reactive<any>({ cpu: { usage: 0, available: true }, mem: { usage: 0 }, disks: [], uptime: 0 })

let timer: number | undefined

const roleLabel = computed(() => (user.value?.role === 'admin' ? '管理员' : '普通用户'))

const isAdmin = computed(() => user.value?.role === 'admin')

const quotaText = computed(() => {
  const q = user.value?.quota
  if (!q || (!q.vcpu && !q.mem_gb && !q.disk_gb && !q.vm_count)) return '不限制'
  return `${q.vcpu || 0} vCPU / ${q.mem_gb || 0} GB 内存 / ${q.disk_gb || 0} GB 磁盘 / ${q.vm_count || 0} 台实例`
})

const roleDesc = computed(() => {
  const r = user.value?.role
  if (r === 'admin') return '管理员账户，可通过安全入口进入完整管理面板。'
  return '普通用户：可执行容器、虚拟机与站点操作，账户与面板设置由管理员维护。'
})

const cpuText = computed(() => (ov.cpu?.available === false ? '不可用' : `${(ov.cpu?.usage || 0).toFixed(0)}%`))
const memText = computed(() => `${(ov.mem?.usage || 0).toFixed(0)}%`)
const diskText = computed(() => {
  const d = (ov.disks || []).find((x: any) => x.mount === '/') || (ov.disks || [])[0]
  return d ? `${d.usage.toFixed(0)}%` : '-'
})
const uptime = computed(() => fmtUptime(ov.uptime || 0))

const capabilities = computed(() => {
  const base = [
    { title: '资源状态', desc: '查看主机资源与运行状态', path: '/portal' },
    { title: '个人中心', desc: '修改密码与查看账户信息', path: '/profile' }
  ]
  if (user.value?.role !== 'user') {
    base.push(
      { title: '容器', desc: '查看与管理容器', path: '/containers' },
      { title: '虚拟机', desc: '查看与管理虚拟机', path: '/vms' }
    )
  }
  if (user.value?.role === 'admin') {
    base.push({ title: '管理面板', desc: '通过安全入口进入完整面板', path: '/settings' })
  }
  return base
})

async function load() {
  try {
    user.value = await api.me()
    auth.user = user.value as any
    const data = await api.overview()
    Object.assign(ov, data)
  } catch {}
}

function openAdmin() {
  const entry = (window as any).__QD_ENTRY__ || ''
  if (entry) {
    location.href = `/${entry}/`
  }
}

function logout() {
  auth.logout()
  router.push('/portal/login')
}

onMounted(() => {
  load()
  timer = window.setInterval(load, 5000)
})

onBeforeUnmount(() => {
  if (timer) window.clearInterval(timer)
})
</script>

<style scoped lang="scss">
.portal-home {
  min-height: 100%;
  background: var(--qd-bg);
}

.bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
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
  gap: 8px;
  flex-wrap: wrap;
}

.who {
  font-size: 12.5px;
  color: var(--qd-text-dim);
}

.content {
  max-width: 980px;
  margin: 0 auto;
  padding: 20px;
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.metrics {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 14px;
}

.metric {
  padding: 14px;
  border-radius: 10px;
  border: 1px solid var(--qd-border);
  background: var(--qd-card-hover);
  display: flex;
  flex-direction: column;
  gap: 6px;

  span {
    font-size: 12px;
    color: var(--qd-text-mute);
  }

  strong {
    font-size: 20px;
    font-family: 'JetBrains Mono', monospace;
  }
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

.tip {
  margin: 14px 0 0;
  font-size: 12px;
  color: var(--qd-text-mute);
  line-height: 1.7;
}

.caps {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(220px, 1fr));
  gap: 12px;
}

.cap {
  display: flex;
  flex-direction: column;
  gap: 6px;
  padding: 14px;
  border-radius: 10px;
  border: 1px solid var(--qd-border);
  background: var(--qd-card-hover);
  transition: border-color 0.18s;

  &:hover {
    border-color: var(--qd-border-strong);
  }

  strong {
    font-size: 13.5px;
    color: var(--qd-text);
  }

  span {
    font-size: 12px;
    color: var(--qd-text-dim);
  }
}

@media (max-width: 900px) {
  .metrics {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}
</style>
