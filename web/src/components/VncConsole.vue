<template>
  <div class="vnc-wrap">
    <div ref="screen" class="vnc-screen"></div>
    <div v-if="status !== 'connected'" class="vnc-mask">
      <el-icon v-if="status === 'connecting'" class="is-loading" :size="22"><Loading /></el-icon>
      <span>{{ text }}</span>
    </div>
  </div>
</template>

<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref } from 'vue'
import { Loading } from '@element-plus/icons-vue'
import { basePath, TOKEN_KEY } from '@/api/http'

const props = defineProps<{ vm: string }>()

const screen = ref<HTMLDivElement>()
const status = ref<'connecting' | 'connected' | 'closed'>('connecting')
const text = ref('正在连接控制台…')
let rfb: any = null

onMounted(async () => {
  try {
    // @ts-ignore noVNC 未附带类型声明，其 exports 指向 core/rfb.js
    const mod = await import('@novnc/novnc')
    const RFB = mod.default || mod
    const token = localStorage.getItem(TOKEN_KEY) || ''
    const proto = location.protocol === 'https:' ? 'wss:' : 'ws:'
    const url = `${proto}//${location.host}${basePath()}api/kvm/vms/${encodeURIComponent(props.vm)}/vnc?token=${encodeURIComponent(token)}`
    rfb = new RFB(screen.value, url)
    rfb.scaleViewport = true
    rfb.clipViewport = false
    rfb.addEventListener('connect', () => {
      status.value = 'connected'
    })
    rfb.addEventListener('disconnect', (e: any) => {
      status.value = 'closed'
      text.value = e?.detail?.clean ? '控制台已断开' : '控制台连接已断开'
    })
    rfb.addEventListener('securityfailure', () => {
      status.value = 'closed'
      text.value = 'VNC 认证失败'
    })
  } catch (e: any) {
    status.value = 'closed'
    text.value = '无法初始化控制台：' + (e?.message || e)
  }
})

onBeforeUnmount(() => {
  try {
    rfb?.disconnect()
  } catch {}
})
</script>

<style scoped lang="scss">
.vnc-wrap {
  position: relative;
  width: 100%;
  height: 100%;
  min-height: 420px;
  background: #000;
  border-radius: 10px;
  overflow: hidden;
}

.vnc-screen {
  width: 100%;
  height: 100%;
}

.vnc-mask {
  position: absolute;
  inset: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 10px;
  color: #cbd5e1;
  font-size: 13px;
  background: rgba(0, 0, 0, 0.72);
}
</style>
