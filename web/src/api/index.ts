import { http } from './http'

export interface Overview {
  cpu: { usage: number; available?: boolean; cores: number; model: string; load: number[]; temp: number; arch: string }
  mem: { total: number; used: number; free: number; available: number; cached: number; usage: number; swap_total: number; swap_used: number }
  disks: Array<{ mount: string; fs_type: string; total: number; used: number; free: number; usage: number }>
  net: { rx_bytes: number; tx_bytes: number; rx_speed: number; tx_speed: number; link_up: boolean; available?: boolean }
  gpus: Array<{ name: string; vendor: string; driver: string; mem_total: number; mem_used: number; usage: number; temp: number }>
  hostname: string
  os: string
  kernel: string
  uptime: number
  time: number
}

export interface Feature {
  key: string
  name: string
  group: string
  optional: boolean
  compatible: boolean
  installed: boolean
  version: string
  reason: string
  install_cmd: string
  icon: string
}

export interface AppItem {
  key: string
  name: string
  category: string
  description: string
  version: string
  size: string
  icon: string
  requires: string[] | null
  install_cmd: string
  homepage: string
  tags: string[] | null
  installed: boolean
  compatible: boolean
  state_reason: string
}

export interface MeshProvider {
  key: string
  name: string
  description: string
  binary: string
  installed: boolean
  running: boolean
  version: string
  install_cmd: string
  docs: string
}

export interface ContainerItem {
  id: string
  name: string
  image: string
  state: string
  status: string
  ports: string
  running_for: string
  cpu: number
  mem_usage: number
  mem_limit: number
  mem_percent: number
  net_io: string
  block_io: string
  pids: number
}

export interface SiteItem {
  id: string
  name: string
  domains: string[] | null
  type: 'static' | 'proxy'
  root: string
  upstream: string
  ssl: boolean
  enabled: boolean
  created_at: number
  conf_path: string
  has_conf: boolean
}

export interface NodeItem {
  id: string
  name: string
  addr: string
  group: string
  note: string
  created_at: number
  online: boolean
  rtt_ms: number
}

export interface FirewallRule {
  id: string
  chain: string
  proto: string
  port: string
  source: string
  target: string
  comment: string
  raw: string
}

export interface GuideStep {
  key: string
  title: string
  desc: string
  requires: string
  done: boolean
  optional: boolean
}

export interface Setting {
  security_entry: string
  panel_title: string
  theme: string
  language: string
  listen_addr: string
  auto_start: boolean
  monitor_days: number
  developer_mode: boolean
  pro_mode: boolean
  portal_enabled: boolean
  ssh_port: number
  timezone: string
  ai_enabled: boolean
  ai_base_url: string
  ai_model: string
  ai_system_prompt: string
  has_ai_key: boolean
}

export interface AIConfig {
  enabled: boolean
  base_url: string
  model: string
  has_key: boolean
  system_prompt: string
}

export interface DDNSRecord {
  id: string
  name: string
  provider: string
  domain: string
  record_type: string
  zone_id: string
  record_id: string
  webhook: string
  has_token: boolean
  enabled: boolean
  last_ip: string
  last_update: number
  status: string
}

export interface DockerMirrorState {
  mirrors: string[]
  file_mirrors: string[]
  defaults: string[]
  installed: boolean
  config_path: string
  restart_message?: string
}

export interface KVMSpec {
  name: string
  iso: string
  cpus: number
  memory_mb: number
  disk_gb: number
  network: string
  os_variant: string
  disk_dir: string
}

export interface AIProvider {
  key: string
  name: string
  base_url: string
  model: string
  hint: string
  key_required: boolean
}

export interface AISession {
  id: string
  title: string
  created_at: number
  updated_at: number
}

export interface AIChatMessage {
  role: 'user' | 'assistant'
  content: string
  tools?: Array<{ name: string; arguments: string }>
}

export const api = {
  login: (username: string, password: string, pairKey = '') =>
    http.post<any, { token: string; user: { username: string; role: string } }>('/auth/login', { username, password, pair_key: pairKey }),
  register: (payload: { username: string; password: string; pair_key: string }) =>
    http.post<any, any>('/auth/register', payload),
  me: () => http.get<any, any>('/auth/me'),
  logout: () => http.post('/auth/logout'),
  changePassword: (old_password: string, new_password: string) =>
    http.post<any, any>('/auth/password', { old_password, new_password }),

  overview: () => http.get<any, Overview>('/system/overview'),
  history: (range: string) => http.get<any, { range: string; points: any[] }>('/system/history', { params: { range } }),
  autostart: () => http.get<any, { supported: boolean; enabled: boolean; state: string }>('/system/autostart'),
  setAutostart: (enabled: boolean) => http.post<any, any>('/system/autostart', { enabled }),
  capabilities: () => http.get<any, { features: Feature[]; virtualized: boolean }>('/system/capabilities'),
  systemInfo: () => http.get<any, any>('/system/info'),
  checkUpdate: () => http.get<any, { current: string; latest: string; has_update: boolean; notes: string; url: string; source: string; published_at: string }>('/system/update'),
  portalConfig: () => http.get<any, { enabled: boolean; has_entry: boolean }>('/portal/config'),
  pairKeys: () => http.get<any, { items: any[] }>('/pair/keys'),
  pairKeyCreate: (payload: { name: string; expire_hours: number }) => http.post<any, any>('/pair/keys', payload),
  pairKeyDelete: (id: string) => http.delete(`/pair/keys/${id}`),
  userConfig: () => http.get<any, any>('/user/config'),
  myPairKeys: () => http.get<any, { items: any[] }>('/user/pair-keys'),
  userUpdateConfig: (payload: any) => http.put<any, any>('/user/config', payload),
  userAddForward: (payload: any) => http.post<any, any>('/user/forwards', payload),
  userDeleteForward: (id: string) => http.delete<any, any>(`/user/forwards/${id}`),
  userRename: (username: string, password: string) => http.put<any, any>('/user/username', { username, password }),
  portalRegister: (payload: { username: string; password: string; note?: string }) =>
    http.post<any, any>('/portal/register', payload),

  dockerSummary: () => http.get<any, any>('/docker/summary'),
  containers: () => http.get<any, { available: boolean; items: ContainerItem[] }>('/docker/containers'),
  containerAction: (id: string, action: string) => http.post(`/docker/containers/${id}/${action}`),
  containerLogs: (id: string, tail = 200) => http.get<any, { logs: string }>(`/docker/containers/${id}/logs`, { params: { tail } }),
  images: () => http.get<any, { available: boolean; items: any[] }>('/docker/images'),
  pullImage: (image: string) => http.post<any, any>('/docker/images/pull', { image }),

  kvmList: () => http.get<any, any>('/kvm/vms'),
  kvmAction: (name: string, action: string) => http.post(`/kvm/vms/${encodeURIComponent(name)}/${action}`),
  kvmISO: () => http.get<any, { items: any[] }>('/kvm/iso'),
  kvmSnapshots: (name: string) => http.get<any, { items: any[] }>('/kvm/snapshots', { params: { name } }),
  kvmCreateSnapshot: (name: string, description: string) => http.post('/kvm/snapshots', { name, description }),
  kvmCreate: (spec: KVMSpec) => http.post<any, { message: string }>('/kvm/vms', spec),
  kvmDetail: (name: string) => http.get<any, any>(`/kvm/vms/${encodeURIComponent(name)}`),
  kvmSnapshotAction: (vm: string, snap: string, action: 'revert' | 'delete') =>
    http.post(`/kvm/vms/${encodeURIComponent(vm)}/snapshots/${encodeURIComponent(snap)}/${action}`),
  kvmClone: (name: string, newName: string) => http.post(`/kvm/vms/${encodeURIComponent(name)}/clone`, { name: newName }),
  kvmResize: (name: string, disk: string, sizeGB: number) =>
    http.post(`/kvm/vms/${encodeURIComponent(name)}/resize`, { disk, size_gb: sizeGB }),
  kvmStorage: () => http.get<any, { available: boolean; reason?: string; items: any[] }>('/kvm/storage'),
  kvmNested: () => http.get<any, { supported: boolean; enabled: boolean; path: string; reason: string }>('/kvm/nested'),
  kvmNestedSet: (enabled: boolean) => http.post<any, any>('/kvm/nested', { enabled }),

  ddnsRecords: () => http.get<any, { items: DDNSRecord[] }>('/ddns/records'),
  ddnsCreate: (payload: any) => http.post<any, DDNSRecord>('/ddns/records', payload),
  ddnsUpdate: (id: string, payload: any) => http.put<any, any>(`/ddns/records/${id}`, payload),
  ddnsDelete: (id: string) => http.delete(`/ddns/records/${id}`),
  ddnsSync: (id: string) => http.post<any, DDNSRecord>(`/ddns/records/${id}/sync`),
  ddnsSyncAll: () => http.post<any, { synced: number; failed: number }>('/ddns/sync'),
  ddnsStatus: () => http.get<any, { ip: string; error?: string }>('/ddns/status'),

  dockerMirrors: () => http.get<any, DockerMirrorState>('/docker/mirrors'),
  dockerApps: () => http.get<any, { items: any[] }>('/docker/apps'),
  dockerAppDeploy: (payload: { key: string; name: string; ports: string[]; env?: string[] }) =>
    http.post<any, any>('/docker/apps/deploy', payload, { timeout: 320000 }),
  dockerAppRemove: (key: string) => http.delete<any, any>(`/docker/apps/${key}`),
  updateDockerMirrors: (payload: { mirrors: string[]; apply?: boolean }) =>
    http.put<any, DockerMirrorState>('/docker/mirrors', payload),
  lxcList: () => http.get<any, any>('/lxc/containers'),

  interfaces: () => http.get<any, { items: any[] }>('/net/interfaces'),
  firewall: () => http.get<any, any>('/net/firewall'),
  addFirewallRule: (payload: any) => http.post<any, any>('/net/firewall/rules', payload),
  deleteFirewallRule: (raw: string) => http.delete<any, any>('/net/firewall/rules', { data: { raw } }),
  forwards: () => http.get<any, { items: any[] }>('/net/forwards'),
  addForward: (payload: any) => http.post<any, any>('/net/forwards', payload),
  deleteForward: (id: string) => http.delete(`/net/forwards/${id}`),
  meshProviders: () => http.get<any, { items: MeshProvider[] }>('/net/mesh/providers'),
  meshAction: (key: string, action: 'start' | 'stop') => http.post<any, any>(`/net/mesh/${key}/${action}`),
  frp: () => http.get<any, any>('/net/frp'),

  nginx: () => http.get<any, any>('/web/nginx'),
  nginxReload: () => http.post<any, any>('/web/nginx/reload'),
  sites: () => http.get<any, { items: SiteItem[]; nginx: any }>('/web/sites'),
  createSite: (payload: any) => http.post<any, any>('/web/sites', payload),
  deleteSite: (id: string) => http.delete(`/web/sites/${id}`),
  toggleSite: (id: string) => http.post(`/web/sites/${id}/toggle`),

  apps: () => http.get<any, { items: AppItem[] }>('/apps'),
  installApp: (key: string) => http.post<any, any>('/apps/install', { key }),
  appTask: (id: string) => http.get<any, any>(`/apps/tasks/${id}`),

  nodes: () => http.get<any, { items: NodeItem[] }>('/nodes'),
  createNode: (payload: any) => http.post<any, any>('/nodes', payload),
  nodeJoinKey: (name: string) => http.post<any, { key: string; id: string; created_at: number }>('/nodes/join-key', { name }),
  joinNode: (payload: { name: string; credential: string }) => http.post<any, any>('/nodes/join', payload),
  clusterAccessToken: () => http.post<any, { credential: string; expires_at: number; url: string }>('/cluster/access-token'),
  clusterGrants: () => http.get<any, { items: any[] }>('/cluster/grants'),
  clusterRevokeGrant: (id: string) => http.delete(`/cluster/grants/${id}`),
  deleteNode: (id: string) => http.delete(`/nodes/${id}`),
  probeNode: (id: string) => http.post<any, any>(`/nodes/${id}/probe`),

  settings: () => http.get<any, Setting>('/settings'),
  updateSettings: (payload: any) => http.put<any, Setting>('/settings', payload),
  users: () => http.get<any, any[]>('/users'),
  resourcePools: () => http.get<any, { items: string[] }>('/resource-pools'),
  adminUserVMs: (name: string) => http.get<any, any>(`/users/${encodeURIComponent(name)}/vms`),
  adminUserVMCreate: (name: string, payload: any) => http.post<any, any>(`/users/${encodeURIComponent(name)}/vms`, payload),
  adminUserVMDelete: (name: string, id: string) => http.delete(`/users/${encodeURIComponent(name)}/vms/${id}`),
  adminUserVMAction: (name: string, id: string, action: 'start' | 'stop') =>
    http.post(`/users/${encodeURIComponent(name)}/vms/${id}/${action}`),
  myVMs: () => http.get<any, any>('/user/vms'),
  filesList: (path: string) => http.get<any, any>('/files/list', { params: { path } }),
  filesMkdir: (path: string) => http.post<any, any>('/files/mkdir', { path }),
  filesTouch: (path: string) => http.post<any, any>('/files/touch', { path }),
  audit: (limit = 200) => http.get<any, { items: any[] }>('/audit', { params: { limit } }),
  filesRename: (path: string, newName: string) => http.post<any, any>('/files/rename', { path, new_name: newName }),
  filesDelete: (path: string) => http.delete<any, any>('/files', { params: { path } }),
  filesUpload: (dir: string, file: File) => {
    const form = new FormData()
    form.append('file', file)
    return http.post<any, any>(`/files/upload?path=${encodeURIComponent(dir)}`, form, {
      headers: { 'Content-Type': 'multipart/form-data' },
      timeout: 120000
    })
  },
  myVMAction: (id: string, action: 'start' | 'stop') => http.post(`/user/vms/${id}/${action}`),
  createUser: (payload: any) => http.post('/users', payload),
  updateUser: (name: string, payload: any) => http.put(`/users/${encodeURIComponent(name)}`, payload),
  deleteUser: (name: string) => http.delete(`/users/${encodeURIComponent(name)}`),

  guide: () => http.get<any, { steps: GuideStep[]; completed: number; total: number }>('/guide'),
  completeGuide: (key: string) => http.put('/guide', { key }),

  aiConfig: () => http.get<any, AIConfig>('/ai/config'),
  aiProviders: () => http.get<any, { items: AIProvider[] }>('/ai/providers'),
  aiUpdateConfig: (payload: any) => http.put<any, AIConfig>('/ai/config', payload),
  aiSessions: () => http.get<any, { items: AISession[] }>('/ai/sessions'),
  aiSession: (id: string) => http.get<any, { id: string; title: string; messages: AIChatMessage[] }>(`/ai/sessions/${id}`),
  aiClearSession: (id: string) => http.post(`/ai/sessions/${id}/clear`),
  aiDeleteSession: (id: string) => http.delete(`/ai/sessions/${id}`)
}
