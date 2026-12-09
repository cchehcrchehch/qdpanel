<template>
  <div class="stat-card">
    <div class="head">
      <div class="icon" :style="{ background: tint }">
        <el-icon :size="18"><component :is="icon" /></el-icon>
      </div>
      <span class="title">{{ title }}</span>
      <span v-if="badge" class="badge">{{ badge }}</span>
    </div>
    <div class="body">
      <div class="value">{{ value }}<small v-if="unit">{{ unit }}</small></div>
      <div class="sub">{{ sub }}</div>
    </div>
    <div v-if="percent !== undefined" class="bar">
      <div class="fill" :style="{ width: Math.min(percent, 100) + '%', background: color }"></div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'

const props = defineProps<{
  title: string
  value: string | number
  unit?: string
  sub?: string
  percent?: number
  icon: any
  color?: string
  badge?: string
}>()

const color = computed(() => props.color || 'linear-gradient(90deg,#3b82f6,#22d3ee)')
const tint = computed(() => (props.color ? props.color : 'rgba(59,130,246,.16)'))
</script>

<style scoped lang="scss">
.stat-card {
  background: linear-gradient(180deg, #151d2c 0%, #101724 100%);
  border: 1px solid var(--qd-border);
  border-radius: 12px;
  padding: 16px 18px;
  min-height: 118px;
  display: flex;
  flex-direction: column;
  gap: 10px;
  transition: border-color 0.2s, transform 0.2s;

  &:hover {
    border-color: var(--qd-border-strong);
    transform: translateY(-1px);
  }
}

.head {
  display: flex;
  align-items: center;
  gap: 9px;
}

.icon {
  width: 30px;
  height: 30px;
  border-radius: 9px;
  display: grid;
  place-items: center;
  color: #93c5fd;
}

.title {
  font-size: 12.5px;
  color: var(--qd-text-dim);
}

.badge {
  margin-left: auto;
  font-size: 10.5px;
  color: var(--qd-text-mute);
}

.value {
  font-size: 25px;
  font-weight: 650;
  letter-spacing: 0.4px;
  font-family: 'JetBrains Mono', monospace;

  small {
    font-size: 12px;
    color: var(--qd-text-mute);
    margin-left: 4px;
  }
}

.sub {
  font-size: 11.5px;
  color: var(--qd-text-mute);
}

.bar {
  height: 4px;
  border-radius: 4px;
  background: rgba(255, 255, 255, 0.06);
  overflow: hidden;

  .fill {
    height: 100%;
    border-radius: 4px;
    transition: width 0.5s ease;
  }
}
</style>
