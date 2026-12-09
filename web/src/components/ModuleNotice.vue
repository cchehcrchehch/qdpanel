<template>
  <div class="notice" :class="type">
    <div class="icon">
      <el-icon :size="22"><component :is="iconComp" /></el-icon>
    </div>
    <div class="body">
      <h4>{{ title }}</h4>
      <p>{{ desc }}</p>
      <div class="actions">
        <el-button v-if="actionText" type="primary" size="small" @click="$emit('action')">
          {{ actionText }}
        </el-button>
        <slot />
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { InfoFilled, WarningFilled, CircleCloseFilled, CircleCheckFilled } from '@element-plus/icons-vue'

const props = defineProps<{
  title: string
  desc: string
  type?: 'info' | 'warn' | 'error' | 'ok'
  actionText?: string
}>()

defineEmits<{ (e: 'action'): void }>()

const iconComp = computed(() => {
  switch (props.type) {
    case 'warn':
      return WarningFilled
    case 'error':
      return CircleCloseFilled
    case 'ok':
      return CircleCheckFilled
    default:
      return InfoFilled
  }
})
</script>

<style scoped lang="scss">
.notice {
  display: flex;
  gap: 14px;
  padding: 20px 22px;
  border-radius: 12px;
  border: 1px solid var(--qd-border);
  background: rgba(255, 255, 255, 0.02);

  .icon {
    width: 40px;
    height: 40px;
    border-radius: 10px;
    display: grid;
    place-items: center;
    background: rgba(59, 130, 246, 0.12);
    color: #93c5fd;
  }

  h4 {
    margin: 2px 0 6px;
    font-size: 14.5px;
  }

  p {
    margin: 0 0 12px;
    color: var(--qd-text-dim);
    font-size: 13px;
    line-height: 1.6;
  }

  &.warn .icon {
    background: rgba(251, 191, 36, 0.12);
    color: var(--qd-warning);
  }

  &.error .icon {
    background: rgba(248, 113, 113, 0.12);
    color: var(--qd-danger);
  }

  &.ok .icon {
    background: rgba(52, 211, 153, 0.12);
    color: var(--qd-success);
  }
}

.actions {
  display: flex;
  gap: 10px;
  align-items: center;
}
</style>
