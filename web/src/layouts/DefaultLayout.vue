<template>
  <div class="layout">
    <aside class="sidebar">
      <NavMenu />
    </aside>

    <el-drawer v-model="drawer" direction="ltr" size="238px" :with-header="false" class="nav-drawer">
      <NavMenu @navigate="drawer = false" />
    </el-drawer>

    <div class="main">
      <header class="topbar">
        <div class="crumb">
          <el-button class="menu-btn" text @click="drawer = true">
            <el-icon :size="18"><Expand /></el-icon>
          </el-button>
          <span class="muted">QdPanel</span>
          <span class="sep">/</span>
          <span>{{ currentTitle }}</span>
        </div>
        <div class="top-right">
          <button
            class="theme-toggle"
            :title="app.theme === 'dark' ? '切换到浅色' : '切换到深色'"
            @click="app.toggleTheme()"
          >
            <el-icon :size="16"><Sunny v-if="app.theme === 'dark'" /><Moon v-else /></el-icon>
          </button>
          <div class="metric">
            <span class="metric-label">CPU</span>
            <span class="metric-value">{{ stats.cpuOk ? stats.cpu.toFixed(0) + '%' : '--' }}</span>
          </div>
          <div class="metric">
            <span class="metric-label">内存</span>
            <span class="metric-value">{{ stats.mem.toFixed(0) }}%</span>
          </div>
          <div class="metric">
            <span class="metric-label">负载</span>
            <span class="metric-value">{{ stats.load.toFixed(2) }}</span>
          </div>
          <el-dropdown trigger="click" @command="onCommand">
            <div class="user">
              <div class="avatar">{{ initials }}</div>
              <div class="user-meta">
                <strong>{{ auth.user?.username || 'admin' }}</strong>
                <span>{{ auth.user?.role === 'admin' ? '超级管理员' : '普通用户' }}</span>
              </div>
              <el-icon><ArrowDown /></el-icon>
            </div>
            <template #dropdown>
              <el-dropdown-menu>
                <el-dropdown-item command="profile">个人中心</el-dropdown-item>
                <el-dropdown-item command="logout" divided>退出登录</el-dropdown-item>
              </el-dropdown-menu>
            </template>
          </el-dropdown>
        </div>
      </header>

      <main class="content">
        <router-view v-slot="{ Component }">
          <component :is="Component" />
        </router-view>
      </main>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ArrowDown, Expand, Moon, Sunny } from '@element-plus/icons-vue'
import { api } from '@/api'
import { useAuthStore } from '@/stores/auth'
import { useAppStore } from '@/stores/app'
import NavMenu from '@/components/NavMenu.vue'

const auth = useAuthStore()
const app = useAppStore()
const route = useRoute()
const router = useRouter()

const drawer = ref(false)
const stats = ref({ cpu: 0, mem: 0, load: 0, cpuOk: true })

const currentTitle = computed(() => (route.meta.title as string) || '首页')
const initials = computed(() => (auth.user?.username || 'admin').slice(0, 1).toUpperCase())

let timer: number | undefined

async function refreshStats() {
  try {
    const ov = await api.overview()
    stats.value = { cpu: ov.cpu.usage, mem: ov.mem.usage, load: ov.cpu.load?.[0] ?? 0, cpuOk: ov.cpu.available !== false }
  } catch {}
}

function onCommand(cmd: string) {
  if (cmd === 'logout') {
    auth.logout()
    router.push('/login')
  } else if (cmd === 'settings') {
    router.push('/settings')
  } else if (cmd === 'profile') {
    router.push('/profile')
  }
}

onMounted(async () => {
  if (!auth.user) auth.fetchMe().catch(() => {})
  if (!app.loaded) app.load().catch(() => {})
  refreshStats()
  timer = window.setInterval(refreshStats, 5000)
  rememberVisit()
})

// 记录访问过的页面，供桌面模式的「最近打开」使用
function rememberVisit() {
  watch(
    () => route.path,
    (path) => {
      if (!path || path.startsWith('/login') || path.startsWith('/portal') || path.startsWith('/userhome')) return
      try {
        const raw = localStorage.getItem('qd_recent_apps')
        const paths: string[] = raw ? JSON.parse(raw) : []
        const next = [path, ...paths.filter((p) => p !== path)].slice(0, 6)
        localStorage.setItem('qd_recent_apps', JSON.stringify(next))
      } catch {}
    },
    { immediate: true }
  )
}

onBeforeUnmount(() => {
  if (timer) window.clearInterval(timer)
})
</script>

<style scoped lang="scss">
.layout {
  display: flex;
  height: 100%;
  background: radial-gradient(1200px 600px at 80% -10%, rgba(59, 130, 246, 0.12), transparent 60%), var(--qd-bg);
}

.sidebar {
  width: 218px;
  flex: 0 0 218px;
  border-right: 1px solid var(--qd-border);
}

.main {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
}

.topbar {
  height: 60px;
  flex: 0 0 60px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0 22px;
  border-bottom: 1px solid var(--qd-border);
  background: var(--qd-topbar-bg);
  backdrop-filter: blur(12px);
}

.crumb {
  display: flex;
  align-items: center;
  font-size: 13.5px;
  font-weight: 500;

  .muted {
    color: var(--qd-text-mute);
  }

  .sep {
    padding: 0 8px;
    color: var(--qd-text-mute);
  }
}

.menu-btn {
  display: none;
  margin-right: 8px;
}

.top-right {
  display: flex;
  align-items: center;
  gap: 18px;
}

.metric {
  display: flex;
  align-items: baseline;
  gap: 6px;
  font-size: 12px;

  .metric-label {
    color: var(--qd-text-mute);
  }

  .metric-value {
    font-family: 'JetBrains Mono', monospace;
    color: var(--qd-text);
  }
}

.user {
  display: flex;
  align-items: center;
  gap: 9px;
  cursor: pointer;
  padding: 5px 10px;
  border-radius: 9px;
  border: 1px solid transparent;

  &:hover {
    border-color: var(--qd-border);
    background: rgba(255, 255, 255, 0.03);
  }
}

.avatar {
  width: 30px;
  height: 30px;
  border-radius: 9px;
  background: linear-gradient(135deg, #3b82f6, #22d3ee);
  display: grid;
  place-items: center;
  font-size: 13px;
  font-weight: 700;
  color: #fff;
}

.user-meta {
  display: flex;
  flex-direction: column;
  line-height: 1.25;

  strong {
    font-size: 12.5px;
  }

  span {
    font-size: 10.5px;
    color: var(--qd-text-mute);
  }
}

.content {
  flex: 1;
  overflow-y: auto;
  padding: 20px 22px 32px;
}

:deep(.nav-drawer .el-drawer__body) {
  padding: 0;
}

@media (max-width: 900px) {
  .sidebar {
    display: none;
  }

  .menu-btn {
    display: inline-flex;
  }

  .metric {
    display: none;
  }

  .user-meta {
    display: none;
  }

  .content {
    padding: 14px 14px 24px;
  }

  .topbar {
    padding: 0 14px;
  }
}
</style>
