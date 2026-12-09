<template>
  <div class="qd-page">
    <div class="qd-page-head">
      <div>
        <h2>设置</h2>
        <p>用户面板运行配置</p>
      </div>
    </div>

    <div class="qd-card">
      <div class="qd-card-title">
        <h3>嵌套虚拟化</h3>
        <span class="qd-pill" :class="state.enabled ? 'ok' : 'off'">{{ state.enabled ? '已开启' : '已关闭' }}</span>
      </div>
      <div v-if="state.supported" class="row">
        <div class="info">
          <strong>打开嵌套虚拟化</strong>
          <p>
            开启后将在本机写入 KVM 嵌套参数（需 root 与已加载 kvm 模块），并同时显示「虚拟机」与「LXC 容器」菜单；
            关闭后这两个菜单会隐藏。修改后需重启虚拟机生效。
          </p>
        </div>
        <el-switch v-model="enabled" :disabled="!state.supported" :loading="saving" @change="toggle" />
      </div>
      <p v-if="!state.supported" class="tip">当前环境不支持嵌套虚拟化：{{ state.reason || '未检测到 kvm 模块参数' }}</p>
    </div>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { api } from '@/api'
import { useAppStore } from '@/stores/app'

const app = useAppStore()
const state = ref({ supported: false, enabled: false, reason: '', path: '' })
const enabled = ref(false)
const saving = ref(false)

async function load() {
  try {
    const s = await api.kvmNested()
    state.value = { supported: !!s.supported, enabled: !!s.enabled, reason: s.reason || '', path: s.path || '' }
    enabled.value = s.enabled
    app.nested = { supported: !!s.supported, enabled: !!s.enabled, reason: s.reason || '' }
  } catch {}
}

async function toggle(val: boolean) {
  saving.value = true
  try {
    const s = await api.kvmNestedSet(val)
    state.value = { supported: !!s.supported, enabled: !!s.enabled, reason: s.reason || '', path: s.path || '' }
    enabled.value = s.enabled
    app.nested = { supported: !!s.supported, enabled: !!s.enabled, reason: s.reason || '' }
    ElMessage.success(val ? '已开启嵌套虚拟化，虚拟机与 LXC 菜单已显示' : '已关闭嵌套虚拟化，相关菜单已隐藏')
  } catch {
    enabled.value = !val
  } finally {
    saving.value = false
  }
}

onMounted(load)
</script>

<style scoped lang="scss">
.row {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 24px;
}

.info {
  max-width: 680px;

  strong {
    font-size: 14px;
  }

  p {
    margin: 8px 0 0;
    font-size: 12.5px;
    line-height: 1.7;
    color: var(--qd-text-dim);
  }
}

.tip {
  margin: 14px 0 0;
  font-size: 12px;
  color: var(--qd-text-mute);
  word-break: break-all;
}
</style>
