<template>
  <div class="qd-page ai-page">
    <div class="qd-page-head">
      <div>
        <h2>AI Agent</h2>
        <p>用自然语言诊断服务器，工具调用只做只读查询</p>
      </div>
      <div class="head-actions">
        <el-button size="small" @click="openSettings">
          <el-icon><Setting /></el-icon>API 设置
        </el-button>
        <el-select v-model="sessionId" placeholder="选择会话" size="small" style="width: 160px" @change="loadSession">
          <el-option v-for="s in sessions" :key="s.id" :label="s.title || '未命名会话'" :value="s.id" />
        </el-select>
        <el-button size="small" @click="newSession"><el-icon><Plus /></el-icon>新会话</el-button>
        <el-button size="small" @click="clearCurrent" :disabled="!sessionId">清空</el-button>
      </div>
    </div>

    <ModuleNotice
      v-if="!ready"
      title="AI Agent 尚未配置"
      :desc="noticeText"
      type="warn"
      action-text="API 设置"
      @action="openSettings"
    />

    <div v-else class="chat-card">
      <div ref="listEl" class="messages">
        <div v-if="messages.length === 0" class="empty">
          <div class="empty-title">可以这样问</div>
          <div class="examples">
            <button v-for="e in examples" :key="e" class="example" @click="useExample(e)">{{ e }}</button>
          </div>
        </div>
        <div v-for="(m, i) in messages" :key="i" class="msg" :class="m.role">
          <div class="avatar">{{ m.role === 'user' ? '你' : 'AI' }}</div>
          <div class="bubble">
            <div v-if="m.tools && m.tools.length" class="tools">
              <span v-for="(t, ti) in m.tools" :key="ti" class="tool-chip">
                <el-icon><Tools /></el-icon>{{ toolLabel(t.name) }}
              </span>
            </div>
            <div class="content" v-html="render(m.content)"></div>
            <span v-if="sending && i === messages.length - 1 && m.role === 'assistant'" class="caret"></span>
          </div>
        </div>
      </div>

      <div class="composer">
        <el-input
          v-model="input"
          type="textarea"
          :autosize="{ minRows: 1, maxRows: 4 }"
          resize="none"
          placeholder="描述你要排查的问题，Enter 发送，Shift+Enter 换行"
          @keydown.enter.exact.prevent="send"
        />
        <el-button type="primary" :loading="sending" @click="send">发送</el-button>
      </div>
      <div v-if="errorText" class="error">{{ errorText }}</div>
    </div>
    <el-drawer v-model="settingsVisible" title="AI Agent API 设置" size="min(520px, 94vw)">
      <p class="drawer-tip">
        接入 OpenAI 兼容接口（DeepSeek、OpenAI、Moonshot、通义、智谱、石基流动、Ollama 等）。密钥仅保存在本机数据目录，接口返回时不会回传明文。
      </p>
      <el-form :model="aiForm" label-width="100px">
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
          <el-button type="primary" :loading="saving" @click="saveAI">保存配置</el-button>
          <el-button v-if="aiForm.has_key" @click="clearAIKey">清除密钥</el-button>
        </el-form-item>
      </el-form>
    </el-drawer>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onMounted, reactive, ref } from 'vue'
import { Plus, Setting, Tools } from '@element-plus/icons-vue'
import { api, type AIChatMessage, type AIConfig, type AIProvider, type AISession } from '@/api'
import { ElMessage } from 'element-plus'
import { apiURL, TOKEN_KEY } from '@/api/http'
import ModuleNotice from '@/components/ModuleNotice.vue'

const config = ref<AIConfig | null>(null)
const sessions = ref<AISession[]>([])
const sessionId = ref('')
const messages = ref<AIChatMessage[]>([])
const input = ref('')
const sending = ref(false)
const errorText = ref('')
const listEl = ref<HTMLElement>()

const settingsVisible = ref(false)
const saving = ref(false)
const providers = ref<AIProvider[]>([])
const aiForm = reactive({
  enabled: false,
  provider: '',
  base_url: '',
  model: '',
  api_key: '',
  system_prompt: '',
  has_key: false
})
const currentProvider = computed(() => providers.value.find((p) => p.key === aiForm.provider))

async function loadAIConfig() {
  const [cfg, pv] = await Promise.all([
    api.aiConfig().catch(() => null),
    api.aiProviders().catch(() => ({ items: [] as AIProvider[] }))
  ])
  config.value = cfg
  providers.value = pv.items || []
  if (!cfg) return
  aiForm.enabled = cfg.enabled
  aiForm.base_url = cfg.base_url
  aiForm.model = cfg.model
  aiForm.system_prompt = cfg.system_prompt
  aiForm.has_key = cfg.has_key
  aiForm.api_key = ''
  const matched = providers.value.find((p) => p.base_url && p.base_url === cfg.base_url)
  aiForm.provider = matched ? matched.key : cfg.base_url ? 'custom' : ''
}

function openSettings() {
  settingsVisible.value = true
  loadAIConfig().catch(() => {})
}

function applyProvider(key: string) {
  const p = providers.value.find((x) => x.key === key)
  if (!p || p.key === 'custom') return
  aiForm.base_url = p.base_url
  aiForm.model = p.model
}

async function saveAI() {
  saving.value = true
  try {
    const cfg = await api.aiUpdateConfig({
      enabled: aiForm.enabled,
      base_url: aiForm.base_url.trim(),
      model: aiForm.model.trim(),
      api_key: aiForm.api_key,
      system_prompt: aiForm.system_prompt
    })
    config.value = cfg
    aiForm.has_key = cfg.has_key
    aiForm.api_key = ''
    ElMessage.success('AI 配置已保存')
  } catch {
  } finally {
    saving.value = false
  }
}

async function clearAIKey() {
  try {
    const cfg = await api.aiUpdateConfig({ enabled: aiForm.enabled, clear_key: true })
    config.value = cfg
    aiForm.has_key = cfg.has_key
    ElMessage.info('密钥已清除')
  } catch {}
}

const examples = [
  '当前 CPU 与内存占用情况如何？',
  '列出正在运行的容器，哪些占用偏高？',
  '检查网站站点配置有没有明显问题',
  'KVM 为什么不可用？'
]

const ready = computed(() => !!config.value && config.value.enabled && config.value.has_key && config.value.base_url !== '' && config.value.model !== '')

const noticeText = computed(() => {
  const c = config.value
  if (!c) return '正在读取配置…'
  if (!c.enabled) return 'AI Agent 未启用。点击右上角「API 设置」填写接口地址、模型与密钥并开启。'
  const missing: string[] = []
  if (!c.base_url) missing.push('接口地址')
  if (!c.model) missing.push('模型')
  if (!c.has_key) missing.push('API Key')
  return `缺少 ${missing.join('、')}，请点击右上角「API 设置」补充。`
})

const toolLabels: Record<string, string> = {
  system_overview: '读取主机概览',
  disk_usage: '读取磁盘',
  capabilities: '读取组件能力',
  list_containers: '查看容器',
  list_vms: '查看虚拟机',
  list_sites: '查看站点',
  list_nodes: '查看节点',
  firewall_rules: '读取防火墙'
}

function toolLabel(name: string) {
  return toolLabels[name] || name
}

function render(text: string) {
  const esc = (text || '').replace(/[&<>]/g, (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;' }[c] as string))
  return esc.replace(/\n/g, '<br/>')
}

async function scrollBottom() {
  await nextTick()
  if (listEl.value) listEl.value.scrollTop = listEl.value.scrollHeight
}

function useExample(text: string) {
  input.value = text
}

async function newSession() {
  sessionId.value = ''
  messages.value = []
  errorText.value = ''
}

async function clearCurrent() {
  if (!sessionId.value) return
  await api.aiClearSession(sessionId.value)
  messages.value = []
}

async function loadSession(id: string) {
  if (!id) return
  const detail = await api.aiSession(id)
  messages.value = (detail.messages || []).map((m) => ({ role: m.role, content: m.content }))
  await scrollBottom()
}

async function refreshSessions() {
  const res = await api.aiSessions()
  sessions.value = res.items || []
}

async function send() {
  const text = input.value.trim()
  if (!text || sending.value) return
  input.value = ''
  errorText.value = ''
  messages.value.push({ role: 'user', content: text })
  const assistant: AIChatMessage = { role: 'assistant', content: '', tools: [] }
  messages.value.push(assistant)
  sending.value = true
  await scrollBottom()

  try {
    const token = localStorage.getItem(TOKEN_KEY) || ''
    const resp = await fetch(apiURL('ai/chat'), {
      method: 'POST',
      headers: { 'Content-Type': 'application/json', Authorization: `Bearer ${token}` },
      body: JSON.stringify({ session_id: sessionId.value, message: text })
    })
    if (!resp.ok) {
      const body = await resp.json().catch(() => ({}))
      throw new Error(body.msg || `请求失败（${resp.status}）`)
    }
    if (!resp.body) throw new Error('浏览器不支持流式响应')
    const reader = resp.body.getReader()
    const decoder = new TextDecoder()
    let buffer = ''
    for (;;) {
      const { done, value } = await reader.read()
      if (done) break
      buffer += decoder.decode(value, { stream: true })
      let idx = 0
      while ((idx = buffer.indexOf('\n\n')) >= 0) {
        const chunk = buffer.slice(0, idx)
        buffer = buffer.slice(idx + 2)
        const ev = parseEvent(chunk)
        if (!ev) continue
        if (ev.event === 'meta' && ev.data.session_id) {
          sessionId.value = ev.data.session_id
        } else if (ev.event === 'tool') {
          assistant.tools!.push({ name: ev.data.name, arguments: ev.data.arguments })
          await scrollBottom()
        } else if (ev.event === 'delta') {
          assistant.content += ev.data.content || ''
          await scrollBottom()
        } else if (ev.event === 'error') {
          errorText.value = ev.data.message || '模型调用失败'
        }
      }
    }
  } catch (e: any) {
    errorText.value = e.message || '请求失败'
  } finally {
    sending.value = false
    await refreshSessions()
  }
}

function parseEvent(chunk: string): { event: string; data: any } | null {
  let event = 'message'
  const dataLines: string[] = []
  for (const line of chunk.split('\n')) {
    if (line.startsWith('event:')) event = line.slice(6).trim()
    else if (line.startsWith('data:')) dataLines.push(line.slice(5).trim())
  }
  if (!dataLines.length) return null
  try {
    return { event, data: JSON.parse(dataLines.join('\n')) }
  } catch {
    return null
  }
}

onMounted(async () => {
  await loadAIConfig().catch(() => {})
  await refreshSessions()
  if (sessions.value.length) {
    sessionId.value = sessions.value[0].id
    await loadSession(sessionId.value)
  }
})
</script>

<style scoped lang="scss">
.head-actions {
  display: flex;
  gap: 10px;
  flex-wrap: wrap;
}

.drawer-tip {
  margin: 0 0 16px;
  font-size: 12.5px;
  color: var(--qd-text-dim);
  line-height: 1.7;
}

.hint {
  font-size: 11.5px;
  color: var(--qd-text-mute);
  margin-top: 4px;
}

.chat-card {
  display: flex;
  flex-direction: column;
  border: 1px solid var(--qd-border);
  border-radius: 12px;
  background: var(--qd-card-bg);
  height: calc(100vh - 210px);
  min-height: 420px;
  overflow: hidden;
}

.messages {
  flex: 1;
  overflow-y: auto;
  padding: 20px;
  display: flex;
  flex-direction: column;
  gap: 18px;
}

.empty {
  margin: auto;
  text-align: center;
  max-width: 520px;

  .empty-title {
    font-size: 13px;
    color: var(--qd-text-mute);
    margin-bottom: 12px;
  }
}

.examples {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.example {
  border: 1px dashed var(--qd-border);
  background: transparent;
  color: var(--qd-text-dim);
  padding: 9px 14px;
  border-radius: 10px;
  font-size: 12.5px;
  cursor: pointer;
  text-align: left;

  &:hover {
    border-color: var(--qd-border-strong);
    color: var(--qd-text);
  }
}

.msg {
  display: flex;
  gap: 10px;
  max-width: 100%;

  &.user {
    flex-direction: row-reverse;

    .bubble {
      background: rgba(59, 130, 246, 0.16);
      border-color: rgba(59, 130, 246, 0.3);
    }
  }
}

.avatar {
  width: 28px;
  height: 28px;
  flex: 0 0 28px;
  border-radius: 8px;
  display: grid;
  place-items: center;
  font-size: 11px;
  background: rgba(255, 255, 255, 0.06);
  color: var(--qd-text-dim);

  .user & {
    background: linear-gradient(135deg, #3b82f6, #22d3ee);
    color: #fff;
  }
}

.bubble {
  max-width: min(680px, 82%);
  border: 1px solid var(--qd-border);
  border-radius: 12px;
  padding: 11px 14px;
  background: rgba(255, 255, 255, 0.03);
  font-size: 13.5px;
  line-height: 1.7;
  word-break: break-word;
}

.tools {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  margin-bottom: 8px;
}

.tool-chip {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  font-size: 11.5px;
  padding: 2px 8px;
  border-radius: 6px;
  background: rgba(34, 211, 238, 0.1);
  color: #7dd3fc;
}

.caret {
  display: inline-block;
  width: 7px;
  height: 14px;
  margin-left: 2px;
  background: var(--qd-primary);
  animation: blink 1s steps(2) infinite;
  vertical-align: text-bottom;
}

@keyframes blink {
  50% {
    opacity: 0;
  }
}

.composer {
  display: flex;
  gap: 10px;
  padding: 12px 16px;
  border-top: 1px solid var(--qd-border);
  align-items: flex-end;

  :deep(.el-textarea__inner) {
    background: rgba(0, 0, 0, 0.25);
  }
}

.error {
  padding: 8px 16px 14px;
  color: var(--qd-danger);
  font-size: 12.5px;
}
</style>
