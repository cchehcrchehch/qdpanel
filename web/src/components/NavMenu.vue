<template>
  <div class="nav-shell">
    <div class="brand">
      <div class="logo">
        <svg viewBox="0 0 32 32" width="28" height="28">
          <defs>
            <linearGradient id="qd-g" x1="0" y1="0" x2="1" y2="1">
              <stop offset="0" stop-color="#3b82f6" />
              <stop offset="1" stop-color="#22d3ee" />
            </linearGradient>
          </defs>
          <rect width="32" height="32" rx="9" fill="url(#qd-g)" />
          <path d="M10 21V11h6.5a5 5 0 0 1 0 10H13" stroke="#fff" stroke-width="2.4" fill="none" stroke-linecap="round" />
          <path d="M14 24l4 4" stroke="#fff" stroke-width="2.4" stroke-linecap="round" />
        </svg>
      </div>
      <div class="brand-text">
        <strong>{{ app.settings?.panel_title || 'QdPanel' }}</strong>
        <span>Linux Server</span>
      </div>
    </div>

    <nav class="nav">
      <template v-for="group in menu" :key="group.label">
        <div class="group-label">{{ group.label }}</div>
        <router-link
          v-for="item in group.items"
          :key="item.path"
          :to="item.path"
          class="nav-item"
          @click="$emit('navigate')"
        >
          <el-icon class="nav-icon"><component :is="item.icon" /></el-icon>
          <span>{{ item.label }}</span>
        </router-link>
      </template>
    </nav>

    <div class="sidebar-footer">
      <span class="dot"></span>
      <span>v{{ version }}</span>
      <span class="host">{{ hostname }}</span>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import {
  Box, Compass, Connection, Cpu, DataBoard, Grid, Link, Lock, MagicStick, Monitor,
  Odometer, Platform, Setting, Trophy, UserFilled
} from '@element-plus/icons-vue'
import { api } from '@/api'
import { useAppStore } from '@/stores/app'
import { useAuthStore } from '@/stores/auth'

defineEmits<{ (e: 'navigate'): void }>()

const app = useAppStore()
const auth = useAuthStore()
const role = computed(() => auth.user?.role || 'admin')
const version = ref('1.0.0')
const hostname = ref('')

api
  .systemInfo()
  .then((info) => {
    version.value = info.version
    hostname.value = info.hostname
  })
  .catch(() => {})

const menu = computed(() => {
  const groups = [
    { label: '总览', items: [{ path: '/overview', label: '首页', icon: Odometer }] },
    {
      label: '资源',
      items: [
        { path: '/apps', label: '应用', icon: Grid },
        { path: '/websites', label: 'Web 服务', icon: Monitor },
        { path: '/containers', label: '容器', icon: Box },
        { path: '/vms', label: '虚拟机', icon: Cpu },
        { path: '/lxc', label: 'LXC 容器', icon: DataBoard }
      ]
    },
    {
      label: '网络',
      items: [
        { path: '/network', label: '网络', icon: Connection },
        { path: '/domains', label: '域名', icon: Link },
        { path: '/nodes', label: '数据中心', icon: Compass }
      ]
    },
    {
      label: '运维',
      items: [
        { path: '/terminal', label: '终端', icon: Platform },
        { path: '/security', label: '安全', icon: Lock },
        { path: '/accounts', label: '子账户', icon: UserFilled }
      ]
    },
    {
      label: '系统',
      items: [
        { path: '/settings', label: '设置', icon: Setting },
        { path: '/guide', label: '新手引导', icon: MagicStick },
        { path: '/gaming', label: '游戏服面板', icon: Trophy },
        { path: '/ai', label: 'AI Agent', icon: MagicStick }
      ]
    }
  ]
  return groups
    .map((g) => ({
      ...g,
      items: g.items.filter((item) => {
        if (item.path === '/vms') return app.compatible('kvm')
        if (item.path === '/lxc') return app.compatible('lxc')
        if (item.path === '/nodes') return app.proMode && role.value !== 'viewer'
        if (item.path === '/accounts') return app.proMode && role.value === 'admin'
        if (role.value === 'viewer') {
          return ['/overview', '/apps', '/websites', '/containers', '/vms', '/lxc', '/network', '/ai'].includes(item.path)
        }
        if (role.value === 'operator') {
          return ['/settings', '/security', '/guide', '/accounts'].indexOf(item.path) === -1
        }
        return true
      })
    }))
    .filter((g) => g.items.length > 0)
})
</script>

<style scoped lang="scss">
.nav-shell {
  display: flex;
  flex-direction: column;
  height: 100%;
  background: var(--qd-sidebar-bg);
}

.brand {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 18px 18px 14px;
}

.brand-text {
  display: flex;
  flex-direction: column;
  line-height: 1.2;

  strong {
    font-size: 15px;
    letter-spacing: 0.3px;
  }

  span {
    font-size: 11px;
    color: var(--qd-text-mute);
  }
}

.nav {
  flex: 1;
  overflow-y: auto;
  padding: 4px 10px 16px;
}

.group-label {
  padding: 14px 10px 6px;
  font-size: 11px;
  letter-spacing: 1px;
  color: var(--qd-text-mute);
}

.nav-item {
  position: relative;
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 9px 12px;
  border-radius: 9px;
  color: var(--qd-text-dim);
  font-size: 13.5px;
  transition: all 0.18s ease;

  & + .nav-item {
    margin-top: 2px;
  }

  &:hover {
    background: rgba(255, 255, 255, 0.04);
    color: var(--qd-text);
  }

  &.router-link-active {
    color: #fff;
    background: linear-gradient(90deg, rgba(59, 130, 246, 0.22), rgba(59, 130, 246, 0.04));

    &::before {
      content: '';
      position: absolute;
      left: 0;
      top: 8px;
      bottom: 8px;
      width: 3px;
      border-radius: 3px;
      background: linear-gradient(180deg, #3b82f6, #22d3ee);
    }
  }
}

.nav-icon {
  font-size: 16px;
}

.sidebar-footer {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 12px 18px;
  border-top: 1px solid var(--qd-border);
  color: var(--qd-text-mute);
  font-size: 11.5px;

  .dot {
    width: 7px;
    height: 7px;
    border-radius: 50%;
    background: var(--qd-success);
    box-shadow: 0 0 8px rgba(52, 211, 153, 0.8);
  }

  .host {
    margin-left: auto;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    max-width: 110px;
  }
}
</style>
