<template>
  <div class="qd-page">
    <div class="qd-page-head">
      <div>
        <h2>设置</h2>
        <p>面板个性化、安全入口与账户配置</p>
      </div>
    </div>

    <el-tabs v-model="tab" class="tabs">
      <el-tab-pane label="常规" name="general">
        <div class="qd-card form-card">
          <el-form :model="form" label-width="120px">
            <el-form-item label="面板标题">
              <el-input v-model="form.panel_title" />
            </el-form-item>
            <el-form-item label="监控保留天数">
              <el-input-number v-model="form.monitor_days" :min="1" :max="90" />
            </el-form-item>
            <el-form-item label="开机自启">
              <el-switch v-model="form.auto_start" />
              <span class="hint">需要系统服务托管时生效</span>
            </el-form-item>
            <el-form-item>
              <el-button type="primary" @click="save">保存设置</el-button>
            </el-form-item>
          </el-form>
        </div>
      </el-tab-pane>

      <el-tab-pane label="安全入口" name="entry">
        <div class="qd-card form-card">
          <p class="tip">
            安全入口是面板的访问路径前缀。启用后，未携带入口的请求将返回 404。设置后需要重新通过新地址访问面板。
          </p>
          <el-form label-width="120px">
            <el-form-item label="当前入口">
              <code class="qd-mono">{{ form.security_entry ? '/' + form.security_entry : '未设置' }}</code>
            </el-form-item>
            <el-form-item label="新入口">
              <el-input v-model="newEntry" placeholder="例如 qd-8f3ac1，仅支持字母、数字、下划线、中划线" />
            </el-form-item>
            <el-form-item>
              <el-button type="primary" @click="saveEntry">保存入口</el-button>
              <el-button v-if="form.security_entry" @click="clearEntry">取消入口限制</el-button>
            </el-form-item>
          </el-form>
        </div>
      </el-tab-pane>

      <el-tab-pane label="账户" name="account">
        <div class="qd-card form-card">
          <el-form label-width="120px">
            <el-form-item label="当前账户">
              <span>{{ auth.user?.username }}</span>
            </el-form-item>
            <el-form-item label="原密码">
              <el-input v-model="pwd.old" type="password" show-password />
            </el-form-item>
            <el-form-item label="新密码">
              <el-input v-model="pwd.new1" type="password" show-password />
            </el-form-item>
            <el-form-item label="确认新密码">
              <el-input v-model="pwd.new2" type="password" show-password />
            </el-form-item>
            <el-form-item>
              <el-button type="primary" @click="changePassword">修改密码</el-button>
            </el-form-item>
          </el-form>
        </div>

        <div v-if="administrators.length" class="qd-card form-card admin-card">
          <div class="qd-card-title">
            <h3>管理员账户</h3>
            <span class="sub">{{ administrators.length }} 个</span>
          </div>
          <el-table :data="administrators" size="small">
            <el-table-column label="用户名" min-width="140">
              <template #default="{ row }">
                <span>{{ row.username }}</span>
                <span v-if="row.username === auth.user?.username" class="self-tag">当前</span>
              </template>
            </el-table-column>
            <el-table-column label="备注" min-width="150">
              <template #default="{ row }">{{ row.note || '-' }}</template>
            </el-table-column>
            <el-table-column label="状态" width="90">
              <template #default="{ row }">{{ row.disabled ? '已禁用' : '正常' }}</template>
            </el-table-column>
            <el-table-column label="最后登录" width="150">
              <template #default="{ row }">{{ fmtTime(row.last_login) }}</template>
            </el-table-column>
            <el-table-column label="操作" width="140">
              <template #default="{ row }">
                <el-button link size="small" @click="resetAdminPassword(row)">重置密码</el-button>
                <el-button link size="small" @click="editAdminNote(row)">备注</el-button>
              </template>
            </el-table-column>
          </el-table>
          <p class="tip">管理员拥有全部权限，因此不在「云服务管理」中展示；子账户通过该页面创建与分配。</p>
        </div>
      </el-tab-pane>

      <el-tab-pane label="个性化" name="appearance">
        <div class="qd-card form-card">
          <el-form :model="form" label-width="120px">
            <el-form-item label="主题">
              <el-radio-group v-model="form.theme" @change="onThemeChange">
                <el-radio-button label="dark">深色</el-radio-button>
                <el-radio-button label="light">浅色</el-radio-button>
              </el-radio-group>
            </el-form-item>
            <el-form-item label="界面语言">
              <el-select v-model="form.language" style="width: 200px">
                <el-option label="简体中文" value="zh-CN" />
                <el-option label="English" value="en-US" />
              </el-select>
            </el-form-item>
            <el-form-item>
              <el-button type="primary" @click="save">保存设置</el-button>
            </el-form-item>
          </el-form>
        </div>
      </el-tab-pane>

      <el-tab-pane label="专业设置" name="advanced">
        <div class="qd-card form-card">
          <el-form :model="form" label-width="120px">
            <el-form-item label="专业模式">
              <el-switch v-model="form.pro_mode" />
              <span class="hint">开启后显示集群管理菜单</span>
            </el-form-item>
            <el-form-item label="开机自启">
              <el-switch v-model="autostart" :disabled="!autostartSupported" @change="toggleAutostart" />
              <span class="hint">
                {{ autostartSupported ? (autostart ? '已启用，服务器重启后自动拉起面板' : '未启用') : '非 systemd 托管，请用脚本菜单 8 设置' }}
              </span>
            </el-form-item>
            <el-form-item v-if="showPortalSwitch" label="公有云模式">
              <el-switch v-model="form.portal_enabled" :disabled="!form.security_entry" />
              <span class="hint">
                {{ form.security_entry ? '开启后根路径提供子账户登录/注册入口，管理面板仅能通过安全入口访问' : '需先在「安全入口」中设置访问路径' }}
              </span>
            </el-form-item>
            <el-form-item label="开发者模式">
              <el-switch v-model="form.developer_mode" />
              <span class="hint">显示接口原始响应与调试信息</span>
            </el-form-item>
            <el-form-item label="SSH 端口">
              <el-input-number v-model="form.ssh_port" :min="1" :max="65535" />
            </el-form-item>
            <el-form-item label="时区">
              <el-input v-model="form.timezone" />
            </el-form-item>
            <el-form-item label="面板版本">
              <code class="qd-mono">v{{ auth.user?.version || '1.0.0' }}</code>
            </el-form-item>
            <el-form-item>
              <el-button type="primary" @click="save">保存设置</el-button>
            </el-form-item>
          </el-form>
        </div>
      </el-tab-pane>
      <el-tab-pane label="Docker 镜像" name="docker">
        <div class="qd-card form-card">
          <p class="tip">
            Docker 镜像加速地址，每行一个。保存后写入 <code>{{ mirrorState?.config_path || '/etc/docker/daemon.json' }}</code>，
            并尽量重启 Docker 生效；默认已预置国内镜像源。
          </p>
          <el-form label-width="120px">
            <el-form-item label="镜像地址">
              <el-input v-model="mirrorText" type="textarea" :rows="6" placeholder="https://docker.1ms.run" />
            </el-form-item>
            <el-form-item label="当前生效">
              <span v-if="mirrorState && mirrorState.file_mirrors.length" class="qd-dim mirror-list">
                {{ mirrorState.file_mirrors.join(' , ') }}
              </span>
              <span v-else class="qd-dim">daemon.json 中尚未配置镜像</span>
            </el-form-item>
            <el-form-item label="Docker">
              <span class="qd-pill" :class="mirrorState?.installed ? 'ok' : 'off'">
                {{ mirrorState?.installed ? '已安装' : '未安装（配置仍会写入，安装后生效）' }}
              </span>
            </el-form-item>
            <el-form-item>
              <el-button type="primary" @click="saveMirrors">保存并应用</el-button>
              <el-button @click="resetMirrors">恢复默认国内源</el-button>
            </el-form-item>
          </el-form>
          <p v-if="mirrorMessage" class="tip">{{ mirrorMessage }}</p>
        </div>
      </el-tab-pane>
      <el-tab-pane label="更新" name="update">
        <div class="qd-card form-card">
          <div class="update-row">
            <div>
              <div class="update-title">面板版本</div>
              <div class="qd-dim">当前 v{{ updateInfo?.current || auth.user?.version || '1.1.1' }}</div>
            </div>
            <el-button :loading="checking" @click="checkUpdate">检测更新</el-button>
          </div>
          <div v-if="updateInfo" class="update-result">
            <div class="row"><span>最新版本</span><b>{{ updateInfo.latest }}</b></div>
            <div class="row"><span>来源</span><b>{{ updateInfo.source === 'gitee' ? 'Gitee' : 'GitHub' }}</b></div>
            <div class="row"><span>发布时间</span><b>{{ updateInfo.published_at || '-' }}</b></div>
            <div class="status" :class="updateInfo.has_update ? 'warn' : 'ok'">
              {{ updateInfo.has_update ? '发现新版本，可在服务器执行 qd update 升级' : '已是最新版本' }}
            </div>
            <pre v-if="updateInfo.notes" class="notes">{{ updateInfo.notes }}</pre>
            <el-link v-if="updateInfo.url" :href="updateInfo.url" target="_blank" type="primary">查看发布页</el-link>
          </div>
          <div v-if="updateError" class="update-error">{{ updateError }}</div>
          <p class="tip">升级命令：qd update（拉取最新安装包并重启服务）</p>
        </div>
      </el-tab-pane>
    </el-tabs>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { api, type DockerMirrorState, type Setting } from '@/api'
import { basePath } from '@/api/http'
import { useAuthStore } from '@/stores/auth'
import { useAppStore } from '@/stores/app'

const auth = useAuthStore()
const app = useAppStore()
const tab = ref('general')
const newEntry = ref('')
const form = reactive<Setting>({
  security_entry: '',
  panel_title: 'QdPanel',
  theme: 'dark',
  language: 'zh-CN',
  listen_addr: '',
  auto_start: false,
  monitor_days: 7,
  developer_mode: false,
  pro_mode: false,
  portal_enabled: false,
  ssh_port: 22,
  timezone: 'Asia/Shanghai',
  ai_enabled: false,
  ai_base_url: '',
  ai_model: '',
  ai_system_prompt: '',
  has_ai_key: false
})
const showPortalSwitch = computed(() => {
  if (!app.compatible('kvm')) return false
  return !app.virtualized || app.compatible('nested')
})

const mirrorState = ref<DockerMirrorState | null>(null)
const mirrorText = ref('')
const mirrorMessage = ref('')
const updateInfo = ref<any>(null)
const updateError = ref('')
const checking = ref(false)
const administrators = ref<any[]>([])

async function loadAdmins() {
  try {
    const list = await api.users()
    administrators.value = (list || []).filter((u: any) => u.role === 'admin')
  } catch {}
}

async function resetAdminPassword(row: any) {
  try {
    const { value } = await ElMessageBox.prompt(`为 ${row.username} 设置新密码（至少 6 位）`, '重置密码', {
      inputType: 'password',
      inputPattern: /^.{6,}$/,
      inputErrorMessage: '密码至少 6 位'
    })
    await api.updateUser(row.username, { password: value })
    ElMessage.success('密码已重置')
  } catch {}
}

async function editAdminNote(row: any) {
  try {
    const { value } = await ElMessageBox.prompt('备注', '编辑备注', { inputValue: row.note || '' })
    await api.updateUser(row.username, { note: value })
    ElMessage.success('已保存')
    await loadAdmins()
  } catch {}
}

async function checkUpdate() {
  checking.value = true
  updateError.value = ''
  try {
    updateInfo.value = await api.checkUpdate()
  } catch (e: any) {
    updateError.value = e.message || '检测失败'
  } finally {
    checking.value = false
  }
}

async function loadMirrors() {
  const st = await api.dockerMirrors()
  mirrorState.value = st
  mirrorText.value = (st.mirrors || []).join('\n')
}

async function saveMirrors() {
  const mirrors = mirrorText.value.split(/\n+/).map((s) => s.trim()).filter(Boolean)
  try {
    const st = await api.updateDockerMirrors({ mirrors, apply: true })
    mirrorState.value = st
    mirrorText.value = (st.mirrors || []).join('\n')
    mirrorMessage.value = st.restart_message || '配置已写入'
    ElMessage.success('镜像配置已保存')
  } catch {}
}

function resetMirrors() {
  mirrorText.value = ((mirrorState.value && mirrorState.value.defaults) || []).join('\n')
}
const pwd = reactive({ old: '', new1: '', new2: '' })

const autostart = ref(false)
const autostartSupported = ref(false)

async function loadAutostart() {
  try {
    const res = await api.autostart()
    autostart.value = res.enabled
    autostartSupported.value = res.supported
  } catch {}
}

async function toggleAutostart(val: boolean) {
  try {
    await api.setAutostart(val)
    ElMessage.success(val ? '已开启开机自启' : '已关闭开机自启')
  } catch (e: any) {
    ElMessage.error(e?.message || '设置失败')
    await loadAutostart()
  }
}

async function load() {
  const st = await api.settings()
  Object.assign(form, st)
  await loadMirrors().catch(() => {})
  await loadAdmins()
  await loadAutostart()
}

function onThemeChange(theme: 'dark' | 'light') {
  app.setTheme(theme).catch(() => {})
}

async function save() {
  try {
    const st = await api.updateSettings({ ...form })
    Object.assign(form, st)
    if (app.settings) app.settings = { ...st }
    ElMessage.success('设置已保存')
  } catch {}
}

async function saveEntry() {
  const entry = newEntry.value.trim()
  if (!/^[a-zA-Z0-9_-]{4,32}$/.test(entry)) {
    ElMessage.warning('入口仅支持 4-32 位字母、数字、下划线和中划线')
    return
  }
  try {
    await api.updateSettings({ ...form, new_entry: entry })
    const url = `${location.origin}${basePath()}${entry}/`
    ElMessage.success('入口已更新，即将跳转')
    setTimeout(() => {
      location.href = url
    }, 1200)
  } catch {}
}

async function clearEntry() {
  try {
    await api.updateSettings({ ...form, new_entry: '' })
    ElMessage.info('已取消入口限制，请通过根路径访问')
    load()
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

onMounted(load)
</script>

<style scoped lang="scss">
.form-card {
  max-width: 720px;
}

.tip {
  margin: 0 0 18px;
  font-size: 12.5px;
  line-height: 1.7;
  color: var(--qd-text-dim);
}

.update-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  padding-bottom: 16px;
  border-bottom: 1px solid var(--qd-border);
}

.update-title {
  font-size: 14px;
  font-weight: 600;
  margin-bottom: 6px;
}

.update-result {
  display: flex;
  flex-direction: column;
  gap: 10px;
  margin-top: 16px;

  .row {
    display: flex;
    justify-content: space-between;
    font-size: 12.5px;

    span {
      color: var(--qd-text-mute);
    }
  }

  .status {
    padding: 9px 12px;
    border-radius: 9px;
    font-size: 12.5px;

    &.ok {
      color: var(--qd-success);
      background: rgba(52, 211, 153, 0.1);
    }

    &.warn {
      color: var(--qd-warning);
      background: rgba(251, 191, 36, 0.1);
    }
  }

  .notes {
    margin: 0;
    max-height: 180px;
    overflow: auto;
    background: var(--qd-code-bg);
    border: 1px solid var(--qd-border);
    border-radius: 9px;
    padding: 12px;
    font-size: 12px;
    line-height: 1.7;
    white-space: pre-wrap;
  }
}

.update-error {
  margin-top: 14px;
  color: var(--qd-danger);
  font-size: 12.5px;
}

.admin-card {
  margin-top: 16px;
}

.self-tag {
  margin-left: 6px;
  font-size: 10px;
  padding: 0 6px;
  line-height: 16px;
  border-radius: 4px;
  color: var(--qd-primary);
  background: var(--qd-primary-soft);
}

.hint {
  margin-left: 12px;
  font-size: 12px;
  color: var(--qd-text-mute);
}

code {
  font-size: 12.5px;
  padding: 4px 10px;
  border-radius: 7px;
  background: rgba(255, 255, 255, 0.05);
}
</style>
