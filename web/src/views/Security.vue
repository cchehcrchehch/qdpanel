<template>
  <div class="qd-page">
    <div class="qd-page-head">
      <div>
        <h2>安全</h2>
        <p>访问入口、登录保护与防火墙</p>
      </div>
    </div>

    <div class="two-col">
      <div class="qd-card">
        <div class="qd-card-title">
          <h3>安全入口</h3>
          <router-link class="sub" to="/settings">修改</router-link>
        </div>
        <div class="entry">
          <span class="qd-pill" :class="entry ? 'ok' : 'warn'">{{ entry ? '已启用' : '未设置' }}</span>
          <code class="qd-mono">{{ entry ? '/' + entry + '/api' : '面板可直接通过根路径访问' }}</code>
        </div>
        <p class="desc">启用后，除入口路径外的所有访问都会返回 404，可有效规避端口扫描与暴力探测。</p>
      </div>

      <div class="qd-card">
        <div class="qd-card-title"><h3>登录保护</h3></div>
        <div class="kv">
          <div class="row"><span>失败锁定</span><b>连续 5 次失败后锁定 5 分钟</b></div>
          <div class="row"><span>令牌有效期</span><b>7 天</b></div>
          <div class="row"><span>子账户禁用</span><b>登录直接拒绝并提示联系管理员</b></div>
          <div class="row"><span>角色</span><b>管理员 / 运维 / 只读</b></div>
        </div>
      </div>
    </div>

    <div class="qd-card">
      <div class="qd-card-title">
        <h3>防火墙</h3>
        <router-link class="sub" to="/network">前往管理</router-link>
      </div>
      <div class="fw-summary">
        <div class="fw-item">
          <span>规则数量</span>
          <strong>{{ ruleCount }}</strong>
        </div>
        <div class="fw-item">
          <span>后端</span>
          <strong>{{ fwBackend || '未检测到' }}</strong>
        </div>
        <div class="fw-item">
          <span>端口转发</span>
          <strong>{{ forwardCount }}</strong>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { api } from '@/api'

const entry = ref('')
const fwBackend = ref('')
const ruleCount = ref(0)
const forwardCount = ref(0)

async function load() {
  const [firewall, forwards, st] = await Promise.all([api.firewall(), api.forwards(), api.settings()])
  fwBackend.value = firewall.backend
  ruleCount.value = (firewall.rules || []).length
  forwardCount.value = (forwards.items || []).length
  entry.value = st.security_entry
}

onMounted(load)
</script>

<style scoped lang="scss">
.two-col {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 16px;
}

.entry {
  display: flex;
  align-items: center;
  gap: 12px;
  flex-wrap: wrap;
  margin-bottom: 10px;

  code {
    font-size: 12px;
    padding: 4px 10px;
    border-radius: 7px;
    background: var(--qd-card-hover);
    color: var(--qd-text-dim);
  }
}

.desc {
  margin: 0;
  color: var(--qd-text-dim);
  font-size: 12.5px;
  line-height: 1.6;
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

.fw-summary {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 16px;
}

.fw-item {
  display: flex;
  flex-direction: column;
  gap: 6px;
  padding: 14px 16px;
  border-radius: 10px;
  border: 1px solid var(--qd-border);
  background: var(--qd-card-hover);

  span {
    font-size: 12px;
    color: var(--qd-text-mute);
  }

  strong {
    font-size: 18px;
    font-family: 'JetBrains Mono', monospace;
  }
}

@media (max-width: 1000px) {
  .two-col {
    grid-template-columns: minmax(0, 1fr);
  }
}
</style>
