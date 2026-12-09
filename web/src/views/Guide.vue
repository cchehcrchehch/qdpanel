<template>
  <div class="qd-page">
    <div class="qd-page-head">
      <div>
        <h2>新手引导</h2>
        <p>按步骤完成面板初始化，所有组件均为按需启用</p>
      </div>
      <div class="progress-box">
        <el-progress type="circle" :percentage="percent" :width="64" :stroke-width="6" />
      </div>
    </div>

    <div class="steps">
      <div v-for="(s, i) in steps" :key="s.key" class="step" :class="{ done: s.done }">
        <div class="index">{{ s.done ? '✓' : i + 1 }}</div>
        <div class="body">
          <div class="title-row">
            <strong>{{ s.title }}</strong>
            <el-tag v-if="s.optional" size="small" type="info">选装</el-tag>
            <el-tag v-else size="small" type="danger">必设</el-tag>
            <span v-if="s.done" class="qd-pill ok">已完成</span>
          </div>
          <p>{{ s.desc }}</p>
        </div>
        <div class="action">
          <el-button size="small" :type="s.done ? 'default' : 'primary'" @click="jump(s)">
            {{ s.done ? '查看' : actionText(s) }}
          </el-button>
        </div>
      </div>
    </div>

    <div class="qd-card">
      <div class="qd-card-title"><h3>组件状态</h3></div>
      <div class="feat-grid">
        <div v-for="f in features" :key="f.key" class="feat">
          <div class="feat-name">
            <span>{{ f.name }}</span>
            <span v-if="f.optional" class="qd-dim">选装</span>
          </div>
          <span class="qd-pill" :class="f.installed ? 'ok' : f.compatible ? 'off' : 'warn'">
            {{ !f.compatible ? '平台不支持' : f.installed ? '已安装' : '未安装' }}
          </span>
        </div>
      </div>
      <p class="note">未安装的组件也可随时到「设置 → 应用市场」安装；平台不支持的组件不会出现在菜单中。</p>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { api, type Feature, type GuideStep } from '@/api'
import { useAppStore } from '@/stores/app'

const router = useRouter()
const app = useAppStore()
const steps = ref<GuideStep[]>([])
const features = ref<Feature[]>([])

const percent = computed(() => {
  if (!steps.value.length) return 0
  return Math.round((steps.value.filter((s) => s.done).length / steps.value.length) * 100)
})

function actionText(s: GuideStep) {
  const map: Record<string, string> = {
    security_entry: '去设置',
    web: '前往应用',
    docker: '前往应用',
    kvm: '前往应用',
    mesh: '前往网络',
    nodes: '添加节点'
  }
  return map[s.key] || '前往'
}

function jump(s: GuideStep) {
  const map: Record<string, string> = {
    security_entry: '/settings',
    web: '/apps',
    docker: '/apps',
    kvm: '/apps',
    mesh: '/network',
    nodes: '/nodes'
  }
  router.push(map[s.key] || '/apps')
}

onMounted(async () => {
  const [guide, cap] = await Promise.all([api.guide(), api.capabilities()])
  steps.value = guide.steps
  features.value = cap.features.filter((f) => f.optional)
  app.features = cap.features
})
</script>

<style scoped lang="scss">
.progress-box {
  display: flex;
  align-items: center;
}

.steps {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.step {
  display: flex;
  align-items: center;
  gap: 16px;
  padding: 18px 20px;
  border: 1px solid var(--qd-border);
  border-radius: 12px;
  background: linear-gradient(180deg, #151d2c 0%, #101724 100%);

  &.done {
    border-color: rgba(52, 211, 153, 0.25);
  }
}

.index {
  width: 32px;
  height: 32px;
  border-radius: 10px;
  display: grid;
  place-items: center;
  font-size: 13px;
  font-weight: 600;
  background: rgba(59, 130, 246, 0.14);
  color: #93c5fd;
  flex: 0 0 32px;

  .step.done & {
    background: rgba(52, 211, 153, 0.16);
    color: var(--qd-success);
  }
}

.body {
  flex: 1;
  min-width: 0;

  p {
    margin: 6px 0 0;
    font-size: 12.5px;
    color: var(--qd-text-dim);
  }
}

.title-row {
  display: flex;
  align-items: center;
  gap: 10px;

  strong {
    font-size: 14px;
  }
}

.feat-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(220px, 1fr));
  gap: 12px;
}

.feat {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 12px 14px;
  border: 1px solid var(--qd-border);
  border-radius: 10px;
  font-size: 13px;
}

.feat-name {
  display: flex;
  align-items: center;
  gap: 8px;

  .qd-dim {
    font-size: 11px;
  }
}

.note {
  margin: 16px 0 0;
  font-size: 12px;
  color: var(--qd-text-mute);
}
</style>
