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
              <span class="hint">开启后显示数据中心与面板子账户管理</span>
            </el-form-item>
            <el-form-item v-if="app.compatible('kvm')" label="子账户门户">
              <el-switch v-model="form.portal_enabled" :disabled="!form.security_entry" />
              <span class="hint">
                {{ form.security_entry ? '开启后根路径提供子账户登录/注册门户，管理面板仅能通过安全入口访问' : '需先在「安全入口」中设置访问路径' }}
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
      <el-tab-pane label="AI Agent" name="ai">
        <div class="qd-card form-card">
          <p class="tip">
            接入 OpenAI 兼容接口（DeepSeek、通义、Kimi、OpenAI 等）。密钥仅保存在本机数据目录，接口返回时不会回传明文。
          </p>
                    <el-form :model="aiForm" label-width="120px">
            <el-form-item label="启用">
              <el-switch v-model="aiForm.enabled" />
            </el-form-item>
            <el-form-item label="服务商模板">
              <el-select v-model="aiForm.provider" placeholder="选择后自动填充地址与模型" style="width: 100%" @change="applyProvider">
                <el-option v-for="p in providers" :key="p.key" :label="p.name" :value="p.key" />
              </el-select>
              <div v-if="currentProvider && currentProvider.hint" class="hint">{{ currentProvider.hint }}</div>
            </el-form-item>
            <el-form-item label="接口地址">
              <el-input v-model="aiForm.base_url" placeholder="https://api.deepseek.com/v1" />
            </el-form-item>
            <el-form-item label="模型">
              <el-input v-model="aiForm.model" placeholder="deepseek-chat" />
            </el-form-item>
            <el-form-item label="API Key">
              <el-input
                v-model="aiForm.api_key"
                type="password"
                show-password
                :placeholder="aiForm.has_key ? '已保存，留空则不修改' : 'sk-...'"
              />
            </el-form-item>
            <el-form-item label="系统提示">
              <el-input v-model="aiForm.system_prompt" type="textarea" :rows="3" placeholder="留空使用内置提示" />
            </el-form-item>
            <el-form-item>
              <el-button type="primary" @click="saveAI">保存 AI 配置</el-button>
              <el-button v-if="aiForm.has_key" @click="clearAIKey">清除密钥</el-button>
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
import { api, type AIProvider, type DockerMirrorState, type Setting } from '@/api'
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
const aiForm = reactive({
  enabled: false,
  provider: '',
  base_url: '',
  model: '',
  api_key: '',
  system_prompt: '',
  has_key: false
})
const mirrorState = ref<DockerMirrorState | null>(null)
const mirrorText = ref('')
const mirrorMessage = ref('')
const updateInfo = ref<any>(null)
const updateError = ref('')
const checking = ref(false)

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
const providers = ref<AIProvider[]>([])
const currentProvider = computed(() => providers.value.find((p) => p.key === aiForm.provider))

function applyProvider(key: string) {
  const p = providers.value.find((x) => x.key === key)
  if (!p || p.key === 'custom') return
  aiForm.base_url = p.base_url
  aiForm.model = p.model
}
const pwd = reactive({ old: '', new1: '', new2: '' })

async function load() {
  const st = await api.settings()
  Object.assign(form, st)
  await loadMirrors().catch(() => {})
  const [cfg, pv] = await Promise.all([api.aiConfig(), api.aiProviders().catch(() => ({ items: [] }))])
  providers.value = pv.items || []
  aiForm.enabled = cfg.enabled
  aiForm.base_url = cfg.base_url
  aiForm.model = cfg.model
  aiForm.system_prompt = cfg.system_prompt
  aiForm.has_key = cfg.has_key
  aiForm.api_key = ''
  const matched = providers.value.find((p) => p.base_url && p.base_url === cfg.base_url)
  aiForm.provider = matched ? matched.key : cfg.base_url ? 'custom' : ''
}

function onThemeChange(theme: 'dark' | 'light') {
  app.setTheme(theme).catch(() => {})
}

async function saveAI() {
  try {
    const cfg = await api.aiUpdateConfig({
      enabled: aiForm.enabled,
      base_url: aiForm.base_url.trim(),
      model: aiForm.model.trim(),
      api_key: aiForm.api_key,
      system_prompt: aiForm.system_prompt
    })
    aiForm.has_key = cfg.has_key
    aiForm.api_key = ''
    ElMessage.success('AI 配置已保存')
  } catch {}
}

async function clearAIKey() {
  try {
    const cfg = await api.aiUpdateConfig({ enabled: aiForm.enabled, clear_key: true })
    aiForm.has_key = cfg.has_key
    ElMessage.info('密钥已清除')
  } catch {}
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
