<template>
  <div class="qd-page">
    <div class="qd-page-head">
      <div>
        <h2>域名</h2>
        <p>动态域名解析（DDNS），支持 Cloudflare、DNSPod、NameSilo 与通用 Webhook</p>
      </div>
      <div class="head-actions">
        <el-button size="small" :loading="syncing" @click="syncAll">立即同步全部</el-button>
        <el-button type="primary" size="small" @click="openCreate">添加记录</el-button>
      </div>
    </div>

    <div class="top-grid">
      <div class="qd-card ip-card">
        <div class="qd-card-title">
          <h3>当前公网 IP</h3>
          <el-button link size="small" @click="loadIP">刷新</el-button>
        </div>
        <div class="ip-value qd-mono">{{ publicIP || '获取中…' }}</div>
        <div class="qd-dim small">{{ ipError || '来源：ipify / ifconfig.me / ip.sb' }}</div>
      </div>

      <div class="qd-card">
        <div class="qd-card-title"><h3>概览</h3></div>
        <div class="summary">
          <div class="item"><span>记录</span><strong>{{ records.length }}</strong></div>
          <div class="item"><span>启用</span><strong>{{ enabledCount }}</strong></div>
          <div class="item"><span>同步成功</span><strong class="ok">{{ successCount }}</strong></div>
          <div class="item"><span>失败</span><strong :class="{ bad: failedCount > 0 }">{{ failedCount }}</strong></div>
        </div>
      </div>
    </div>

    <div class="qd-card">
      <div class="qd-card-title">
        <h3>DDNS 记录</h3>
        <span class="sub">每 10 分钟自动同步一次</span>
      </div>
      <el-table :data="records" size="small" empty-text="暂无记录，点击右上角添加">
        <el-table-column label="名称 / 域名" min-width="200">
          <template #default="{ row }">
            <div class="name">{{ row.name }}</div>
            <div class="qd-dim qd-mono small">{{ row.domain }}</div>
          </template>
        </el-table-column>
        <el-table-column label="服务商" width="120">
          <template #default="{ row }">
            <el-tag size="small" type="info">{{ providerLabel(row.provider) }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="record_type" label="类型" width="76" />
        <el-table-column label="状态" width="100">
          <template #default="{ row }">
            <span class="status" :class="row.status === 'success' ? 'ok' : row.status === 'failed' ? 'bad' : ''">
              {{ row.status === 'success' ? '成功' : row.status === 'failed' ? '失败' : '未同步' }}
            </span>
          </template>
        </el-table-column>
        <el-table-column label="解析 IP" width="140">
          <template #default="{ row }"><span class="qd-mono">{{ row.last_ip || '-' }}</span></template>
        </el-table-column>
        <el-table-column label="最后更新" width="150">
          <template #default="{ row }">{{ fmtTime(row.last_update) }}</template>
        </el-table-column>
        <el-table-column label="启用" width="70">
          <template #default="{ row }">
            <el-switch :model-value="row.enabled" size="small" @change="(v: boolean) => toggle(row, v)" />
          </template>
        </el-table-column>
        <el-table-column label="操作" width="150">
          <template #default="{ row }">
            <el-button link size="small" @click="syncOne(row)">同步</el-button>
            <el-button link size="small" @click="openEdit(row)">编辑</el-button>
            <el-popconfirm title="删除该记录？" @confirm="remove(row)">
              <template #reference><el-button link size="small" type="danger">删除</el-button></template>
            </el-popconfirm>
          </template>
        </el-table-column>
      </el-table>
    </div>

    <el-dialog v-model="dialogVisible" :title="editing ? '编辑 DDNS 记录' : '添加 DDNS 记录'" width="540px">
      <el-form :model="form" label-width="96px">
        <el-form-item label="名称">
          <el-input v-model="form.name" placeholder="例如 家庭宽带" />
        </el-form-item>
        <el-form-item label="服务商">
          <el-select v-model="form.provider" style="width: 100%">
            <el-option label="Cloudflare" value="cloudflare" />
            <el-option label="DNSPod / 腾讯云" value="dnspod" />
            <el-option label="阿里云 DNS" value="aliyun" />
            <el-option label="华为云 DNS" value="huaweicloud" />
            <el-option label="NameSilo" value="namesilo" />
            <el-option label="通用 Webhook（Lucky 等）" value="webhook" />
          </el-select>
        </el-form-item>
        <el-form-item v-if="form.provider !== 'webhook'" label="完整域名">
          <el-input v-model="form.domain" placeholder="例如 home.example.com" />
        </el-form-item>
        <el-form-item v-if="form.provider !== 'webhook'" label="记录类型">
          <el-radio-group v-model="form.record_type">
            <el-radio-button label="A">A（IPv4）</el-radio-button>
            <el-radio-button label="AAAA">AAAA（IPv6）</el-radio-button>
          </el-radio-group>
        </el-form-item>
        <el-form-item v-if="form.provider !== 'webhook'" label="API Token">
          <el-input
            v-model="form.token"
            type="password"
            show-password
            :placeholder="form.has_token ? '已保存，留空不修改' : tokenHint"
          />
        </el-form-item>
        <el-form-item v-if="form.provider === 'cloudflare' || form.provider === 'huaweicloud'" label="Zone ID">
          <el-input v-model="form.zone_id" placeholder="可选，留空自动查询" />
        </el-form-item>
        <el-form-item v-if="form.provider === 'cloudflare' || form.provider === 'huaweicloud' || form.provider === 'aliyun'" label="Record ID">
          <el-input v-model="form.record_id" placeholder="可选，留空自动查询" />
        </el-form-item>
        <el-form-item v-if="form.provider === 'webhook'" label="Webhook">
          <el-input v-model="form.webhook" placeholder="https://example.com/ddns?ip={ip}&domain={domain}" />
        </el-form-item>
        <el-form-item label="启用">
          <el-switch v-model="form.enabled" />
        </el-form-item>
      </el-form>
      <div class="hint">{{ providerHint }}</div>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" @click="submit(editing ? 'edit' : 'create')">{{ editing ? '保存' : '添加' }}</el-button>
        <el-button v-if="!editing" @click="submit('create-and-sync')">添加并立即同步</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { api, type DDNSRecord } from '@/api'
import { fmtTime } from '@/utils/format'

const records = ref<DDNSRecord[]>([])
const publicIP = ref('')
const ipError = ref('')
const syncing = ref(false)
const dialogVisible = ref(false)
const editing = ref(false)

const form = reactive({
  id: '',
  name: '',
  provider: 'cloudflare',
  domain: '',
  record_type: 'A',
  zone_id: '',
  record_id: '',
  token: '',
  webhook: '',
  enabled: true,
  has_token: false
})

const enabledCount = computed(() => records.value.filter((r) => r.enabled).length)
const successCount = computed(() => records.value.filter((r) => r.status === 'success').length)
const failedCount = computed(() => records.value.filter((r) => r.status === 'failed').length)

const tokenHint = computed(() => {
  if (form.provider === 'cloudflare') return 'Cloudflare API Token（Zone.DNS 编辑权限）'
  if (form.provider === 'dnspod') return 'DNSPod 登录令牌，格式 ID,Token'
  if (form.provider === 'namesilo') return 'NameSilo API Key'
  if (form.provider === 'aliyun') return 'AccessKeyId,AccessKeySecret'
  if (form.provider === 'huaweicloud') return 'AccessKey,SecretKey'
  return 'API Token'
})

const providerHint = computed(() => {
  switch (form.provider) {
    case 'cloudflare':
      return 'Cloudflare：填写完整域名，Zone ID / Record ID 可留空自动查询；Token 需要 DNS 编辑权限。'
    case 'dnspod':
      return 'DNSPod：填写完整域名（如 home.example.com），Token 为「ID,Token」格式，留空 Record ID 时自动匹配子域记录。'
    case 'namesilo':
      return 'NameSilo：填写完整域名，Token 为账号 API Key（需在账号中开启 API）。'
    case 'aliyun':
      return '阿里云 DNS：填写完整域名；Token 为「AccessKeyId,AccessKeySecret」，建议使用仅授权 AliyunDNSFullAccess 的 RAM 子账号。'
    case 'huaweicloud':
      return '华为云 DNS：填写完整域名；Token 为「AccessKey,SecretKey」，Zone ID 可留空自动查询，需 DNS 服务权限。'
    default:
      return '通用 Webhook：GET 请求，支持 {ip} 与 {domain} 占位符，可直接对接 Lucky 等 DDNS 服务。'
  }
})

function providerLabel(p: string) {
  const map: Record<string, string> = {
    cloudflare: 'Cloudflare',
    dnspod: 'DNSPod',
    namesilo: 'NameSilo',
    aliyun: '阿里云 DNS',
    huaweicloud: '华为云 DNS',
    webhook: 'Webhook'
  }
  return map[p] || p
}

async function load() {
  const res = await api.ddnsRecords()
  records.value = res.items || []
}

async function loadIP() {
  ipError.value = ''
  try {
    const res = await api.ddnsStatus()
    publicIP.value = res.ip
    if (res.error) ipError.value = res.error
  } catch (e: any) {
    ipError.value = e?.message || '获取失败'
  }
}

function openCreate() {
  editing.value = false
  Object.assign(form, {
    id: '', name: '', provider: 'cloudflare', domain: '', record_type: 'A',
    zone_id: '', record_id: '', token: '', webhook: '', enabled: true, has_token: false
  })
  dialogVisible.value = true
}

function openEdit(row: DDNSRecord) {
  editing.value = true
  Object.assign(form, {
    id: row.id,
    name: row.name,
    provider: row.provider,
    domain: row.domain,
    record_type: row.record_type || 'A',
    zone_id: row.zone_id,
    record_id: row.record_id,
    token: '',
    webhook: row.webhook,
    enabled: row.enabled,
    has_token: row.has_token
  })
  dialogVisible.value = true
}

async function submit(mode: 'create' | 'edit' | 'create-and-sync') {
  const payload = {
    name: form.name,
    provider: form.provider,
    domain: form.domain,
    record_type: form.record_type,
    zone_id: form.zone_id,
    record_id: form.record_id,
    token: form.token,
    webhook: form.webhook,
    enabled: form.enabled
  }
  try {
    if (mode === 'edit') {
      await api.ddnsUpdate(form.id, payload)
      ElMessage.success('已保存')
    } else {
      const created = await api.ddnsCreate(payload)
      ElMessage.success('已添加')
      if (mode === 'create-and-sync' && created?.id) {
        await syncOne(created as any, true)
      }
    }
    dialogVisible.value = false
    await load()
  } catch {}
}

async function syncOne(row: any, silent = false) {
  try {
    await api.ddnsSync(row.id)
    if (!silent) ElMessage.success('同步成功')
    await load()
    await loadIP()
  } catch (e: any) {
    if (!silent) ElMessage.error(e?.message || '同步失败')
    await load()
  }
}

async function syncAll() {
  syncing.value = true
  try {
    const res = await api.ddnsSyncAll()
    ElMessage.success(`已同步 ${res.synced} 条${res.failed ? `，失败 ${res.failed} 条` : ''}`)
    await load()
    await loadIP()
  } finally {
    syncing.value = false
  }
}

async function toggle(row: any, enabled: boolean) {
  try {
    await api.ddnsUpdate(row.id, {
      name: row.name, provider: row.provider, domain: row.domain, record_type: row.record_type,
      zone_id: row.zone_id, record_id: row.record_id, webhook: row.webhook, enabled
    })
    row.enabled = enabled
  } catch {
    await load()
  }
}

async function remove(row: any) {
  try {
    await api.ddnsDelete(row.id)
    ElMessage.success('已删除')
    await load()
  } catch {}
}

onMounted(() => {
  load()
  loadIP()
})
</script>

<style scoped lang="scss">
.head-actions {
  display: flex;
  gap: 10px;
}

.top-grid {
  display: grid;
  grid-template-columns: minmax(0, 1fr) minmax(0, 1.2fr);
  gap: 16px;
}

.ip-value {
  font-size: 24px;
  font-weight: 600;
  margin-bottom: 8px;
}

.small {
  font-size: 11.5px;
}

.summary {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 12px;
}

.item {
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

    &.ok {
      color: var(--qd-success);
    }

    &.bad {
      color: var(--qd-danger);
    }
  }
}

.name {
  font-size: 13px;
  font-weight: 500;
}

.status {
  font-size: 12px;
  color: var(--qd-text-mute);

  &.ok {
    color: var(--qd-success);
  }

  &.bad {
    color: var(--qd-danger);
  }
}

.hint {
  margin: 0 6px 6px;
  font-size: 12px;
  color: var(--qd-text-mute);
  line-height: 1.7;
}

@media (max-width: 1000px) {
  .top-grid {
    grid-template-columns: minmax(0, 1fr);
  }
}
</style>
