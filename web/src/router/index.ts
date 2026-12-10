import { createRouter, createWebHashHistory } from 'vue-router'
import { useAuthStore } from '@/stores/auth'

const routes = [
  { path: '/portal/login', name: 'portal-login', component: () => import('@/views/portal/PortalLogin.vue'), meta: { public: true } },
  { path: '/userhome', name: 'userhome', component: () => import('@/views/userpanel/UserHome.vue'), meta: { public: true } },
  { path: '/login', name: 'login', component: () => import('@/views/Login.vue'), meta: { public: true } },
  { path: '/desktop', name: 'desktop', component: () => import('@/views/Desktop.vue'), meta: { title: '桌面' } },
  {
    path: '/',
    component: () => import('@/layouts/DefaultLayout.vue'),
    children: [
      { path: '', redirect: '/overview' },
      { path: 'overview', name: 'overview', component: () => import('@/views/Overview.vue'), meta: { title: '首页' } },
      { path: 'apps', name: 'apps', component: () => import('@/views/Apps.vue'), meta: { title: '应用' } },
      { path: 'files', name: 'files', component: () => import('@/views/Files.vue'), meta: { title: '文件' } },
      { path: 'websites', name: 'websites', component: () => import('@/views/Websites.vue'), meta: { title: 'Web 服务' } },
      { path: 'containers', name: 'containers', component: () => import('@/views/Containers.vue'), meta: { title: '容器' } },
      { path: 'vms', name: 'vms', component: () => import('@/views/VirtualMachines.vue'), meta: { title: '虚拟机' } },
      { path: 'lxc', name: 'lxc', component: () => import('@/views/Lxc.vue'), meta: { title: 'LXC 容器' } },
      { path: 'network', name: 'network', component: () => import('@/views/Network.vue'), meta: { title: '网络' } },
      { path: 'domains', name: 'domains', component: () => import('@/views/Domains.vue'), meta: { title: '域名' } },
      { path: 'nodes', name: 'nodes', component: () => import('@/views/Nodes.vue'), meta: { title: '集群管理' } },
      { path: 'cluster-monitor', name: 'cluster-monitor', component: () => import('@/views/ClusterMonitor.vue'), meta: { title: '集群监控', adminOnly: true } },
      { path: 'terminal', name: 'terminal', component: () => import('@/views/Terminal.vue'), meta: { title: '终端' } },
      { path: 'accounts', name: 'accounts', component: () => import('@/views/Accounts.vue'), meta: { title: '云服务管理', adminOnly: true } },
      { path: 'security', name: 'security', component: () => import('@/views/Security.vue'), meta: { title: '安全', adminOnly: true } },
      { path: 'audit', name: 'audit', component: () => import('@/views/Audit.vue'), meta: { title: '活动记录', adminOnly: true } },
      { path: 'settings', name: 'settings', component: () => import('@/views/Settings.vue'), meta: { title: '设置', adminOnly: true } },
      { path: 'guide', name: 'guide', component: () => import('@/views/Guide.vue'), meta: { title: '新手引导' } },
      { path: 'profile', name: 'profile', component: () => import('@/views/Profile.vue'), meta: { title: '个人中心' } },
      { path: 'user-settings', name: 'user-settings', component: () => import('@/views/userpanel/UserSettings.vue'), meta: { title: '设置' } },
      { path: 'gaming', name: 'gaming', component: () => import('@/views/Gaming.vue'), meta: { title: '游戏服面板' } },
      { path: 'ai', name: 'ai', component: () => import('@/views/AiAgent.vue'), meta: { title: 'AI Agent' } }
    ]
  }
]

const router = createRouter({
  history: createWebHashHistory(),
  routes
})

router.beforeEach(async (to) => {
  const auth = useAuthStore()
  const isPortal = !!(window as any).__QD_PORTAL__
  const isUserPanel = !!(window as any).__QD_USER_PANEL__
  if (auth.loggedIn && !auth.user) {
    try {
      await auth.fetchMe()
    } catch {}
  }
  // 独立用户面板：正常布局，按角色过滤菜单
  if (isUserPanel) {
    if (!to.meta.public && !auth.loggedIn) {
      return { path: '/login' }
    }
    if (to.meta.public && auth.loggedIn && to.path !== '/userhome') {
      return { path: '/overview' }
    }
    return true
  }
  // 主面板内的普通账号：只显示账户与虚拟机配置、端口转发
  if (isPortal) {
    if (!auth.loggedIn) {
      return to.path === '/portal/login' ? true : { path: '/portal/login' }
    }
    return to.path === '/userhome' ? true : { path: '/userhome' }
  }
  if (!to.meta.public && !auth.loggedIn) {
    return { path: '/login', query: { redirect: to.fullPath } }
  }
  if (auth.user && auth.user.role !== 'admin') {
    return to.path === '/userhome' ? true : { path: '/userhome' }
  }
  if (to.meta.adminOnly && auth.user && auth.user.role !== 'admin') {
    return { path: '/overview' }
  }
  if (to.meta.public && auth.loggedIn && to.path !== '/userhome') {
    return { path: '/overview' }
  }
  return true
})

export default router
