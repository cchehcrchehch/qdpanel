import { createRouter, createWebHashHistory } from 'vue-router'
import { useAuthStore } from '@/stores/auth'

const routes = [
  { path: '/portal/login', name: 'portal-login', component: () => import('@/views/portal/PortalLogin.vue'), meta: { public: true } },
  { path: '/portal', name: 'portal-home', component: () => import('@/views/portal/PortalHome.vue'), meta: { public: true } },
  { path: '/login', name: 'login', component: () => import('@/views/Login.vue'), meta: { public: true } },
  {
    path: '/',
    component: () => import('@/layouts/DefaultLayout.vue'),
    children: [
      { path: '', redirect: '/overview' },
      { path: 'overview', name: 'overview', component: () => import('@/views/Overview.vue'), meta: { title: '首页' } },
      { path: 'apps', name: 'apps', component: () => import('@/views/Apps.vue'), meta: { title: '应用' } },
      { path: 'websites', name: 'websites', component: () => import('@/views/Websites.vue'), meta: { title: 'Web 服务' } },
      { path: 'containers', name: 'containers', component: () => import('@/views/Containers.vue'), meta: { title: '容器' } },
      { path: 'vms', name: 'vms', component: () => import('@/views/VirtualMachines.vue'), meta: { title: '虚拟机' } },
      { path: 'lxc', name: 'lxc', component: () => import('@/views/Lxc.vue'), meta: { title: 'LXC 容器' } },
      { path: 'network', name: 'network', component: () => import('@/views/Network.vue'), meta: { title: '网络' } },
      { path: 'domains', name: 'domains', component: () => import('@/views/Domains.vue'), meta: { title: '域名' } },
      { path: 'nodes', name: 'nodes', component: () => import('@/views/Nodes.vue'), meta: { title: '数据中心' } },
      { path: 'terminal', name: 'terminal', component: () => import('@/views/Terminal.vue'), meta: { title: '终端' } },
      { path: 'accounts', name: 'accounts', component: () => import('@/views/Accounts.vue'), meta: { title: '子账户' } },
      { path: 'security', name: 'security', component: () => import('@/views/Security.vue'), meta: { title: '安全' } },
      { path: 'settings', name: 'settings', component: () => import('@/views/Settings.vue'), meta: { title: '设置' } },
      { path: 'guide', name: 'guide', component: () => import('@/views/Guide.vue'), meta: { title: '新手引导' } },
      { path: 'profile', name: 'profile', component: () => import('@/views/Profile.vue'), meta: { title: '个人中心' } },
      { path: 'gaming', name: 'gaming', component: () => import('@/views/Gaming.vue'), meta: { title: '游戏服面板' } },
      { path: 'ai', name: 'ai', component: () => import('@/views/AiAgent.vue'), meta: { title: 'AI Agent' } }
    ]
  }
]

const router = createRouter({
  history: createWebHashHistory(),
  routes
})

router.beforeEach((to) => {
  const auth = useAuthStore()
  const isPortal = !!(window as any).__QD_PORTAL__
  if (isPortal) {
    if (!to.path.startsWith('/portal')) {
      return { path: auth.loggedIn ? '/portal' : '/portal/login' }
    }
    if (to.path === '/portal/login' && auth.loggedIn) {
      return { path: '/portal' }
    }
    return true
  }
  if (!to.meta.public && !auth.loggedIn) {
    return { path: '/login', query: { redirect: to.fullPath } }
  }
  if (to.meta.public && auth.loggedIn) {
    return { path: '/overview' }
  }
  return true
})

export default router
