<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { Chart as ChartJS, BarElement, CategoryScale, Legend, LinearScale, Tooltip } from 'chart.js'
import { Bar } from 'vue-chartjs'
import type { OpsLatencyHistogramResponse } from '@/api/admin/ops'
import type { ChartState } from '../types'
import { PChartFrame, PEmptyState, PSkeleton, PTable } from '@/components/passion'
import { useOpsChartTheme } from '../utils/useOpsChartTheme'
import './ops-chart.css'

ChartJS.register(BarElement, CategoryScale, LinearScale, Tooltip, Legend)

interface Props {
  latencyData: OpsLatencyHistogramResponse | null
  loading: boolean
}

const props = defineProps<Props>()
const { t } = useI18n()

const { colors, tooltip, animation } = useOpsChartTheme()

const hasData = computed(() => (props.latencyData?.total_requests ?? 0) > 0)

const state = computed<ChartState>(() => {
  if (hasData.value) return 'ready'
  if (props.loading) return 'loading'
  return 'empty'
})

const chartData = computed(() => {
  if (!props.latencyData || !hasData.value) return null
  const c = colors.value
  return {
    labels: props.latencyData.buckets.map((b) => b.range),
    datasets: [
      {
        label: t('admin.ops.requests'),
        data: props.latencyData.buckets.map((b) => b.count),
        backgroundColor: c.traffic,
        borderRadius: 4,
        barPercentage: 0.6
      }
    ]
  }
})

const options = computed(() => {
  const c = colors.value
  return {
    responsive: true,
    animation: animation.value,
    maintainAspectRatio: false,
    plugins: {
      legend: { display: false },
      tooltip: tooltip.value
    },
    scales: {
      x: {
        grid: { display: false },
        ticks: { color: c.text, font: { size: 10 } }
      },
      y: {
        beginAtZero: true,
        grid: { color: c.grid, borderDash: [4, 4] },
        ticks: { color: c.text, font: { size: 10 } }
      }
    }
  }
})
</script>

<template>
  <PChartFrame class="ops-chart" :title="t('admin.ops.latencyHistogram')" :loading="loading">


    <template #chart>

      <div class="ops-chart-plot">
        <Bar v-if="state === 'ready' && chartData" :data="chartData" :options="options" aria-hidden="true" />
        <PSkeleton v-else-if="state === 'loading'" />
        <PEmptyState v-else :title="t('common.noData')" :description="t('admin.ops.charts.emptyRequest')" />
      </div>
    </template>
    <template #fallback>
      <details v-if="state === 'ready'" class="ops-chart-data"><summary>{{ t('admin.ops.requestDetails.details') }}</summary>
        <PTable :caption="t('admin.ops.latencyHistogram')"><thead><tr><th>{{ t('admin.ops.latencyDuration') }}</th><th data-align="end">{{ t('admin.ops.requests') }}</th></tr></thead><tbody><tr v-for="item in latencyData?.buckets" :key="item.range"><td>{{ item.range }}</td><td data-align="end">{{ item.count }}</td></tr></tbody></PTable>
      </details>
    </template>
  </PChartFrame>
</template>
