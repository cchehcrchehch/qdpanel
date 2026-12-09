<template>
  <div class="qd-page">
    <div class="qd-page-head">
      <div>
        <h2>Web 服务</h2>
        <p>站点、反向代理与 Nginx 管理</p>
      </div>
      <div class="head-actions">
        <el-button v-if="nginx.installed" size="small" @click="reload" :loading="reloading">
          <el-icon><Refresh /></el-icon>重载 Nginx
        </el-button>
        <el-button type="primary" size="small" @click="openCreate">新建站点</el-button>
      </div>
    </div>

    <ModuleNotice
      v-if="!nginx.installed"
      title="Nginx 未安装"
      desc="Web 服务依赖 Nginx。安装后可在此创建静态站点与反向代理，配置会写入 conf.d 并通过 nginx -t 校验。"
      type="info"
      action-text="前往应用市场"
      @action="$router.push('/apps')"
    />

    <div class="qd-card" v-if="nginx.installed">
      <div class="qd-card-title">
        <h3>Nginx 状态</h3>
        <span class="qd-pill" :class="nginx.running ? 'ok' : 'warn'">{{ nginx.running ? '运行中' : '未运行' }}</span>
      </div>
      <div class="kv">
        <div class="row"><span>版本</span><b>{{ nginx.version || '-' }}</b></div>
        <div class="row"><span>配置目录</span><b class="qd-mono">{{ nginx.config_dir }}</b></div>
      </div>
    </div>

    <div class="qd-card">
      <div class="qd-card-title">
        <h3>站点</h3>
        <span class="sub">{{ sites.length }} 个</span>
      </div>
      <el-table :data="sites" size="small" empty-text="暂无站点，点击右上角新建">
        <el-table-column label="名称" min-width="140">
          <template #default="{ row }">
            <div>{{ row.name }}</div>
            <div class="qd-dim" style="font-size: 11px">{{ (row.domains || []).join(', ') }}</div>
          </template>
        </el-table-column>
        <el-table-column label="类型" width="110">
          <template #default="{ row }">
            <el-tag size="small" :type="row.type === 'proxy' ? 'warning' : 'info'">{{ row.type === 'proxy' ? '反向代理' : '静态站点' }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column label="目标" min-width="200" show-overflow-tooltip>
          <template #default="{ row }">{{ row.type === 'proxy' ? row.upstream : row.root || '/var/www/' + row.name }}</template>
        </el-table-column>
        <el-table-column label="状态" width="100">
          <template #default="{ row }">
            <el-tag size="small" :type="row.enabled ? 'success' : 'info'">{{ row.enabled ? '启用' : '停用' }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="180" fixed="right">
          <template #default="{ row }">
            <el-button link size="small" @click="toggle(row)">{{ row.enabled ? '停用' : '启用' }}</el-button>
            <el-popconfirm title="确认删除该站点？" @confirm="remove(row)">
              <template #reference><el-button link size="small" type="danger">删除</el-button></template>
            </el-popconfirm>
          </template>
        </el-table-column>
      </el-table>
    </div>

    <el-dialog v-model="dialogVisible" title="新建站点" width="520px">
      <el-form :model="form" label-width="88px">
        <el-form-item label="站点名称">
          <el-input v-model="form.name" placeholder="例如 blog" />
        </el-form-item>
        <el-form-item label="域名">
          <el-input v-model="domainText" placeholder="多个域名用逗号分隔，如 blog.example.com" />
        </el-form-item>
        <el-form-item label="类型">
          <el-radio-group v-model="form.type">
            <el-radio-button label="static">静态站点</el-radio-button>
            <el-radio-button label="proxy">反向代理</el-radio-button>
          </el-radio-group>
        </el-form-item>
        <el-form-item v-if="form.type === 'static'" label="站点目录">
          <el-input v-model="form.root" placeholder="留空则使用 /var/www/<名称>" />
        </el-form-item>
        <el-form-item v-else label="上游地址">
          <el-input v-model="form.upstream" placeholder="http://127.0.0.1:8080" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="saving" @click="create">创建</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { Refresh } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import { api, type SiteItem } from '@/api'
import ModuleNotice from '@/components/ModuleNotice.vue'

const nginx = reactive({ installed: false, running: false, version: '', config_dir: '' })
const sites = ref<SiteItem[]>([])
const dialogVisible = ref(false)
const saving = ref(false)
const reloading = ref(false)
const domainText = ref('')
const form = reactive({ name: '', type: 'static', root: '', upstream: '' })

async function load() {
  const res = await api.sites()
  sites.value = res.items || []
  Object.assign(nginx, res.nginx)
}

async function reload() {
  reloading.value = true
  try {
    const ng = await api.nginxReload()
    Object.assign(nginx, ng)
    ElMessage.success('Nginx 已重载')
  } finally {
    reloading.value = false
  }
}

function openCreate() {
  form.name = ''
  form.type = 'static'
  form.root = ''
  form.upstream = ''
  domainText.value = ''
  dialogVisible.value = true
}

async function create() {
  if (!form.name.trim()) {
    ElMessage.warning('请输入站点名称')
    return
  }
  saving.value = true
  try {
    await api.createSite({
      name: form.name.trim(),
      type: form.type,
      root: form.root.trim(),
      upstream: form.upstream.trim(),
      domains: domainText.value.split(',').map((s) => s.trim()).filter(Boolean)
    })
    ElMessage.success('站点已创建')
    dialogVisible.value = false
    load()
  } catch {
  } finally {
    saving.value = false
  }
}

async function toggle(row: SiteItem) {
  try {
    await api.toggleSite(row.id)
    load()
  } catch {}
}

async function remove(row: SiteItem) {
  try {
    await api.deleteSite(row.id)
    ElMessage.success('站点已删除')
    load()
  } catch {}
}

onMounted(load)
</script>

<style scoped lang="scss">
.head-actions {
  display: flex;
  gap: 10px;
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
</style>
