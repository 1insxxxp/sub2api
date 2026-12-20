<script setup lang="ts">
import { computed } from 'vue'
import { Line } from 'vue-chartjs'
import { Chart, CategoryScale, LinearScale, LineElement, PointElement, Filler, Tooltip } from 'chart.js'
import { PChartFrame, PTable, themeColors, type ThemeMode, type ThemePalette } from '../src/components/passion'

Chart.register(CategoryScale, LinearScale, LineElement, PointElement, Filler, Tooltip)
const props = defineProps<{ theme: ThemeMode; palette: ThemePalette; values: number[]; labels: string[] }>()
const colors = computed(() => themeColors(props.palette, props.theme))
const data = computed(() => ({
  labels: props.labels,
  datasets: [{
    label: '请求次数', data: props.values, borderColor: colors.value.chart1, backgroundColor: colors.value.chart1 + '14',
    pointRadius: 0, pointHoverRadius: 4, borderWidth: 2, fill: true, tension: 0.25
  }]
}))
const options = computed(() => ({
  maintainAspectRatio: false, animation: false as const,
  interaction: { intersect: false, mode: 'index' as const },
  scales: {
    x: { border: { display: false }, grid: { display: false }, ticks: { color: colors.value.textSecondary, maxRotation: 0, maxTicksLimit: 8 } },
    y: { beginAtZero: true, border: { display: false }, grid: { color: colors.value.borderSubtle }, ticks: { color: colors.value.textSecondary, maxTicksLimit: 5 } }
  }
}))
</script>

<template>
  <PChartFrame title="请求趋势" unit="次">
    <template #chart><div class="trend"><Line :data="data" :options="options" aria-label="请求趋势" /></div></template>
    <template #fallback>
      <details>
        <summary>逐时读数</summary>
        <PTable caption="请求趋势明细">
          <thead><tr><th>时间</th><th data-align="end">请求次数</th></tr></thead>
          <tbody><tr v-for="(item, index) in values" :key="index"><td>{{ labels[index] }}</td><td data-align="end">{{ item.toLocaleString() }}</td></tr></tbody>
        </PTable>
      </details>
    </template>
  </PChartFrame>
</template>
