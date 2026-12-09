<template>
  <div class="qd-page">
    <div class="qd-page-head">
      <div>
        <h2>游戏服面板</h2>
        <p>Minecraft / 帕鲁 等游戏服务端的统一管理入口</p>
      </div>
      <span class="qd-pill warn">规划中</span>
    </div>

    <div class="qd-card">
      <div class="qd-card-title"><h3>即将提供的能力</h3></div>
      <div class="plans">
        <div v-for="p in plans" :key="p.title" class="plan">
          <div class="plan-icon"><el-icon><component :is="p.icon" /></el-icon></div>
          <div>
            <strong>{{ p.title }}</strong>
            <p>{{ p.desc }}</p>
          </div>
        </div>
      </div>
      <p class="note">
        游戏服面板依赖容器与进程托管能力。在组件安装完成后，本页面将接入实例创建、启动参数、备份与定时任务。
      </p>
    </div>
  </div>
</template>

<script setup lang="ts">
import { Box, Clock, Folder, VideoPlay } from '@element-plus/icons-vue'

const plans = [
  { title: '实例创建', desc: '一键部署 Minecraft、Palworld 等服务端，自动分配端口与目录', icon: Box },
  { title: '启停与资源限制', desc: '绑定容器运行，限制 CPU 与内存，支持自动重启', icon: VideoPlay },
  { title: '备份与回档', desc: '定时打包存档，保留多份快照并支持一键回滚', icon: Folder },
  { title: '定时任务', desc: '按计划重启、广播与清理日志', icon: Clock }
]
</script>

<style scoped lang="scss">
.plans {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(260px, 1fr));
  gap: 14px;
}

.plan {
  display: flex;
  gap: 12px;
  padding: 16px;
  border: 1px solid var(--qd-border);
  border-radius: 12px;
  background: rgba(255, 255, 255, 0.02);

  p {
    margin: 6px 0 0;
    font-size: 12.5px;
    color: var(--qd-text-dim);
    line-height: 1.6;
  }
}

.plan-icon {
  width: 34px;
  height: 34px;
  border-radius: 10px;
  display: grid;
  place-items: center;
  background: rgba(59, 130, 246, 0.14);
  color: #93c5fd;
  flex: 0 0 34px;
}

.note {
  margin: 18px 0 0;
  font-size: 12px;
  color: var(--qd-text-mute);
}
</style>
