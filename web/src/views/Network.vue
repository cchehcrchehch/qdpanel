<template>
  <div class="qd-page">
    <div class="qd-page-head">
      <div>
        <h2>网络</h2>
        <p>网卡、防火墙、端口转发与异地组网</p>
      </div>
    </div>

    <el-tabs v-model="tab" class="tabs">
      <el-tab-pane label="网卡" name="interfaces">
        <div class="qd-card">
          <div class="qd-card-title">
            <h3>网络接口</h3>
            <span class="sub">{{ interfaces.length }} 个</span>
          </div>
          <el-alert
            v-if="interfaces.length === 0"
            type="warning"
            :closable="false"
            title="未读取到网络接口"
            description="当前运行环境无法访问 /sys/class/net（常见于受限容器），在标准 Linux 主机上会自动显示网卡列表。"
            style="margin-bottom: 14px"
          />
          <el-table :data="interfaces" size="small" empty-text="暂无接口数据">
            <el-table-column label="接口" min-width="140">
              <template #default="{ row }">
                <div class="iface">
                  <span>{{ row.name }}</span>
                  <span class="qd-pill" :class="row.state === 'up' ? 'ok' : 'off'">{{ row.state }}</span>
                </div>
              </template>
            </el-table-column>
            <el-table-column label="地址" min-width="180">
              <template #default="{ row }">{{ (row.addrs || []).join(', ') || '-' }}</template>
            </el-table-column>
            <el-table-column prop="mac" label="MAC" width="160" class-name="qd-mono" />
            <el-table-column label="收发" width="190">
              <template #default="{ row }">↓ {{ fmtBytes(row.rx_bytes) }}  ↑ {{ fmtBytes(row.tx_bytes) }}</template>
            </el-table-column>
            <el-table-column label="类型" width="90">
              <template #default="{ row }">{{ row.virtual ? '虚拟' : '物理' }}</template>
            </el-table-column>
          </el-table>
        </div>
      </el-tab-pane>

      <el-tab-pane label="防火墙" name="firewall">
        <div class="qd-card">
          <div class="qd-card-title">
            <h3>防火墙规则</h3>
            <div class="title-right">
              <span class="qd-pill" :class="fw.installed ? 'ok' : 'off'">{{ fw.backend || '未检测到防火墙' }}</span>
              <el-button size="small" @click="ruleDialog = true">添加规则</el-button>
            </div>
          </div>
          <el-table :data="fw.rules" size="small" empty-text="暂无规则">
            <el-table-column prop="chain" label="链" width="110" />
            <el-table-column prop="proto" label="协议" width="90" />
            <el-table-column prop="port" label="端口" width="110" />
            <el-table-column prop="source" label="来源" min-width="150" />
            <el-table-column label="动作" width="100">
              <template #default="{ row }">
                <el-tag size="small" :type="row.target === 'DROP' ? 'danger' : 'success'">{{ row.target }}</el-tag>
              </template>
            </el-table-column>
            <el-table-column label="操作" width="90">
              <template #default="{ row }">
                <el-popconfirm title="删除该规则？" @confirm="removeRule(row.raw)">
                  <template #reference><el-button link size="small" type="danger">删除</el-button></template>
                </el-popconfirm>
              </template>
            </el-table-column>
          </el-table>
        </div>
      </el-tab-pane>

      <el-tab-pane label="端口转发" name="forwards">
        <div class="qd-card">
          <div class="qd-card-title">
            <h3>端口转发</h3>
            <el-button size="small" @click="forwardDialog = true">新增转发</el-button>
          </div>
          <el-table :data="forwards" size="small" empty-text="暂无转发规则">
            <el-table-column prop="name" label="名称" min-width="140" />
            <el-table-column prop="proto" label="协议" width="80" />
            <el-table-column label="源端口" width="100">
              <template #default="{ row }">{{ row.source_port }}</template>
            </el-table-column>
            <el-table-column label="目标" min-width="180">
              <template #default="{ row }">{{ row.target_addr }}:{{ row.target_port }}</template>
            </el-table-column>
            <el-table-column label="操作" width="90">
              <template #default="{ row }">
                <el-popconfirm title="删除该转发？" @confirm="removeForward(row.id)">
                  <template #reference><el-button link size="small" type="danger">删除</el-button></template>
                </el-popconfirm>
              </template>
            </el-table-column>
          </el-table>
        </div>
      </el-tab-pane>

      <el-tab-pane label="异地组网" name="mesh">
        <div class="mesh-grid">
          <div v-for="p in providers" :key="p.key" class="mesh-card" :class="{ active: p.running }">
            <div class="mesh-head">
              <div class="mesh-icon" :class="p.running ? 'on' : ''">
                <el-icon :size="18"><Share /></el-icon>
              </div>
              <div class="mesh-name">
                <strong>{{ p.name }}</strong>
                <span class="qd-dim">{{ p.key }}</span>
              </div>
              <span class="qd-pill" :class="p.running ? 'ok' : p.installed ? 'warn' : 'off'">
                {{ p.running ? '运行中' : p.installed ? '已安装' : '未安装' }}
              </span>
            </div>
            <p class="mesh-desc">{{ p.description }}</p>
            <div class="mesh-meta qd-dim">
              <span v-if="p.version">版本 {{ p.version }}</span>
              <span v-else>{{ p.installed ? '版本未知' : '可前往应用市场安装' }}</span>
            </div>
            <div class="mesh-foot">
              <template v-if="p.installed">
                <el-button v-if="!p.running" type="primary" size="small" @click="meshAct(p.key, 'start')">启动</el-button>
                <el-button v-else size="small" @click="meshAct(p.key, 'stop')">停止</el-button>
              </template>
              <el-button v-else type="primary" size="small" plain @click="$router.push('/apps')">安装</el-button>
            </div>
          </div>
        </div>
      </el-tab-pane>

      <el-tab-pane label="FRP" name="frp">
        <div class="qd-card">
          <div class="qd-card-title"><h3>FRP 中转</h3></div>
          <div class="kv">
            <div class="row"><span>状态</span><b>{{ frp.installed ? (frp.running ? '运行中' : '已安装未运行') : '未安装' }}</b></div>
            <div class="row"><span>模式</span><b>{{ frp.mode || '-' }}</b></div>
            <div class="row"><span>版本</span><b>{{ frp.version || '-' }}</b></div>
          </div>
        </div>
      </el-tab-pane>
    </el-tabs>

    <el-dialog v-model="ruleDialog" title="添加防火墙规则" width="460px">
      <el-form :model="rule" label-width="72px">
        <el-form-item label="协议">
          <el-radio-group v-model="rule.proto">
            <el-radio-button label="tcp">TCP</el-radio-button>
            <el-radio-button label="udp">UDP</el-radio-button>
          </el-radio-group>
        </el-form-item>
        <el-form-item label="端口"><el-input v-model="rule.port" placeholder="例如 8080 或 8000:8010" /></el-form-item>
        <el-form-item label="来源"><el-input v-model="rule.source" placeholder="留空表示所有来源" /></el-form-item>
        <el-form-item label="动作">
          <el-radio-group v-model="rule.action">
            <el-radio-button label="ACCEPT">放行</el-radio-button>
            <el-radio-button label="DROP">丢弃</el-radio-button>
          </el-radio-group>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="ruleDialog = false">取消</el-button>
        <el-button type="primary" @click="addRule">添加</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="forwardDialog" title="新增端口转发" width="480px">
      <el-form :model="forward" label-width="86px">
        <el-form-item label="名称"><el-input v-model="forward.name" placeholder="例如 内网 Web" /></el-form-item>
        <el-form-item label="协议">
          <el-radio-group v-model="forward.proto">
            <el-radio-button label="tcp">TCP</el-radio-button>
            <el-radio-button label="udp">UDP</el-radio-button>
          </el-radio-group>
        </el-form-item>
        <el-form-item label="源端口"><el-input-number v-model="forward.source_port" :min="1" :max="65535" /></el-form-item>
        <el-form-item label="目标地址"><el-input v-model="forward.target_addr" placeholder="10.0.0.8" /></el-form-item>
        <el-form-item label="目标端口"><el-input-number v-model="forward.target_port" :min="1" :max="65535" /></el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="forwardDialog = false">取消</el-button>
        <el-button type="primary" @click="addForward">保存</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { Share } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import { api, type FirewallRule, type MeshProvider } from '@/api'
import { fmtBytes } from '@/utils/format'

const tab = ref('interfaces')
const interfaces = ref<any[]>([])
const fw = reactive<{ installed: boolean; backend: string; rules: FirewallRule[] }>({ installed: false, backend: '', rules: [] })
const forwards = ref<any[]>([])
const providers = ref<MeshProvider[]>([])
const frp = reactive<any>({ installed: false, running: false, mode: '', version: '' })

const ruleDialog = ref(false)
const rule = reactive({ proto: 'tcp', port: '', source: '', action: 'ACCEPT' })
const forwardDialog = ref(false)
const forward = reactive({ name: '', proto: 'tcp', source_port: 8080, target_addr: '', target_port: 80 })

async function load() {
  const [itfs, firewall, fwds, mesh, frpRes] = await Promise.all([
    api.interfaces(),
    api.firewall(),
    api.forwards(),
    api.meshProviders(),
    api.frp()
  ])
  interfaces.value = itfs.items || []
  fw.installed = firewall.installed
  fw.backend = firewall.backend
  fw.rules = firewall.rules || []
  forwards.value = fwds.items || []
  providers.value = mesh.items || []
  Object.assign(frp, frpRes)
}

async function addRule() {
  try {
    const res = await api.addFirewallRule(rule)
    fw.rules = res.rules || []
    ruleDialog.value = false
    ElMessage.success('规则已添加')
  } catch {}
}

async function removeRule(raw: string) {
  try {
    const res = await api.deleteFirewallRule(raw)
    fw.rules = res.rules || []
  } catch {}
}

async function addForward() {
  try {
    await api.addForward({ ...forward })
    forwardDialog.value = false
    ElMessage.success('转发已创建')
    const res = await api.forwards()
    forwards.value = res.items || []
  } catch {}
}

async function removeForward(id: string) {
  try {
    await api.deleteForward(id)
    const res = await api.forwards()
    forwards.value = res.items || []
  } catch {}
}

async function meshAct(key: string, action: 'start' | 'stop') {
  try {
    const res = await api.meshAction(key, action)
    providers.value = res.items || []
    ElMessage.success(action === 'start' ? '已启动' : '已停止')
  } catch {}
}

onMounted(load)
</script>

<style scoped lang="scss">
.title-right {
  display: flex;
  align-items: center;
  gap: 10px;
}

.iface {
  display: flex;
  align-items: center;
  gap: 8px;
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

.mesh-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(300px, 1fr));
  gap: 16px;
}

.mesh-card {
  background: linear-gradient(180deg, #151d2c 0%, #101724 100%);
  border: 1px solid var(--qd-border);
  border-radius: 12px;
  padding: 18px;
  display: flex;
  flex-direction: column;
  gap: 12px;

  &.active {
    border-color: rgba(52, 211, 153, 0.35);
  }
}

.mesh-head {
  display: flex;
  align-items: center;
  gap: 12px;
}

.mesh-icon {
  width: 36px;
  height: 36px;
  border-radius: 10px;
  display: grid;
  place-items: center;
  background: rgba(255, 255, 255, 0.05);
  color: var(--qd-text-dim);

  &.on {
    background: rgba(52, 211, 153, 0.15);
    color: var(--qd-success);
  }
}

.mesh-name {
  flex: 1;
  display: flex;
  flex-direction: column;

  strong {
    font-size: 14px;
  }

  span {
    font-size: 11px;
  }
}

.mesh-desc {
  margin: 0;
  font-size: 12.5px;
  line-height: 1.6;
  color: var(--qd-text-dim);
  min-height: 42px;
}

.mesh-meta {
  font-size: 11.5px;
}

.mesh-foot {
  border-top: 1px solid var(--qd-border);
  padding-top: 12px;
}
</style>
