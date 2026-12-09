<template>
  <div class="qd-page">
    <div class="qd-page-head">
      <div>
        <h2>AI Agent</h2>
        <p>用自然语言运维服务器：查看状态、排查异常、执行安全操作</p>
      </div>
      <span class="qd-pill warn">接入准备中</span>
    </div>

    <div class="qd-grid two">
      <div class="qd-card">
        <div class="qd-card-title"><h3>可对接能力</h3></div>
        <div class="caps">
          <div v-for="c in caps" :key="c" class="cap">
            <el-icon><CircleCheck /></el-icon>
            <span>{{ c }}</span>
          </div>
        </div>
      </div>
      <div class="qd-card">
        <div class="qd-card-title"><h3>安全约束</h3></div>
        <ul class="rules">
          <li>只读诊断默认放行，写操作须二次确认</li>
          <li>模型密钥保存在本地，不随面板导出</li>
          <li>所有工具调用记录审计日志</li>
        </ul>
      </div>
    </div>

    <div class="qd-card">
      <div class="qd-card-title"><h3>示例指令</h3></div>
      <div class="examples">
        <div v-for="e in examples" :key="e" class="example qd-mono">{{ e }}</div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { CircleCheck } from '@element-plus/icons-vue'

const caps = ['读取监控指标与日志', '解释容器 / 虚拟机异常', '生成运维命令并显示风险等级', '编排多节点任务']
const examples = [
  '查看最近 10 分钟的 CPU 峰值与对应进程',
  '检查 nginx 站点配置并指出可能的语法错误',
  '为 blog 站点创建反向代理到 127.0.0.1:8080'
]
</script>

<style scoped lang="scss">
.two {
  grid-template-columns: repeat(2, minmax(0, 1fr));
}

.caps {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.cap {
  display: flex;
  align-items: center;
  gap: 10px;
  font-size: 13px;
  color: var(--qd-text-dim);
}

.rules {
  margin: 0;
  padding-left: 18px;
  color: var(--qd-text-dim);
  font-size: 12.5px;
  line-height: 2;
}

.examples {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.example {
  padding: 12px 14px;
  border: 1px dashed var(--qd-border);
  border-radius: 10px;
  font-size: 12.5px;
  color: var(--qd-text-dim);
}

@media (max-width: 1000px) {
  .two {
    grid-template-columns: minmax(0, 1fr);
  }
}
</style>
