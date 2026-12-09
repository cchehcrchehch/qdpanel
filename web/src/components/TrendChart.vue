<template>
  <div ref="el" class="chart"></div>
</template>

<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'
import * as echarts from 'echarts'

const props = defineProps<{
  cpu: number[]
  mem: number[]
  rx: number[]
  tx: number[]
}>()

const el = ref<HTMLDivElement>()
let chart: echarts.ECharts | null = null

function buildOption() {
  return {
    backgroundColor: 'transparent',
    grid: { left: 42, right: 46, top: 30, bottom: 26 },
    tooltip: { trigger: 'axis', backgroundColor: 'rgba(20,27,41,.95)', borderColor: 'rgba(255,255,255,.1)', textStyle: { color: '#e7eefb', fontSize: 12 } },
    legend: {
      top: 0,
      right: 0,
      itemWidth: 10,
      itemHeight: 10,
      textStyle: { color: '#8593a8', fontSize: 11 }
    },
    xAxis: {
      type: 'category',
      boundaryGap: false,
      data: props.cpu.map((_, i) => `${props.cpu.length - i}s`),
      axisLine: { lineStyle: { color: 'rgba(255,255,255,.08)' } },
      axisLabel: { color: '#5b6879', fontSize: 10, interval: 9 }
    },
    yAxis: [
      {
        type: 'value',
        min: 0,
        max: 100,
        splitLine: { lineStyle: { color: 'rgba(255,255,255,.05)' } },
        axisLabel: { color: '#5b6879', fontSize: 10, formatter: '{value}%' }
      },
      {
        type: 'value',
        splitLine: { show: false },
        axisLabel: { color: '#5b6879', fontSize: 10, formatter: (v: number) => `${v}M` }
      }
    ],
    series: [
      {
        name: 'CPU',
        type: 'line',
        smooth: true,
        showSymbol: false,
        data: props.cpu,
        lineStyle: { width: 2, color: '#3b82f6' },
        areaStyle: { color: new echarts.graphic.LinearGradient(0, 0, 0, 1, [{ offset: 0, color: 'rgba(59,130,246,.35)' }, { offset: 1, color: 'rgba(59,130,246,0)' }]) }
      },
      {
        name: '内存',
        type: 'line',
        smooth: true,
        showSymbol: false,
        data: props.mem,
        lineStyle: { width: 2, color: '#22d3ee' },
        areaStyle: { color: new echarts.graphic.LinearGradient(0, 0, 0, 1, [{ offset: 0, color: 'rgba(34,211,238,.25)' }, { offset: 1, color: 'rgba(34,211,238,0)' }]) }
      },
      {
        name: '下行',
        type: 'line',
        yAxisIndex: 1,
        smooth: true,
        showSymbol: false,
        data: props.rx,
        lineStyle: { width: 1.5, color: '#34d399' }
      },
      {
        name: '上行',
        type: 'line',
        yAxisIndex: 1,
        smooth: true,
        showSymbol: false,
        data: props.tx,
        lineStyle: { width: 1.5, color: '#fbbf24' }
      }
    ]
  }
}

function render() {
  if (!chart) return
  chart.setOption(buildOption(), true)
}

onMounted(() => {
  if (el.value) {
    chart = echarts.init(el.value)
    render()
  }
})

watch(() => [props.cpu, props.mem, props.rx, props.tx], render, { deep: true })

function onResize() {
  chart?.resize()
}

window.addEventListener('resize', onResize)

onBeforeUnmount(() => {
  window.removeEventListener('resize', onResize)
  chart?.dispose()
})
</script>

<style scoped lang="scss">
.chart {
  width: 100%;
  height: 260px;
}
</style>
