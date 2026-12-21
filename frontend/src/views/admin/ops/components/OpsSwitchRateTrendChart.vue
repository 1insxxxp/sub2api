<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  Chart as ChartJS,
  CategoryScale,
  Filler,
  Legend,
  LineElement,
  LinearScale,
  PointElement,
  Title,
  Tooltip
} from 'chart.js'
import { Line } from 'vue-chartjs'
import type { OpsThroughputTrendPoint } from '@/api/admin/ops'
import type { ChartState } from '../types'
import { formatHistoryLabel, sumNumbers } from '../utils/opsFormatters'
import { PChartFrame, PEmptyState, PSkeleton, PTable } from '@/components/passion'
import { useOpsChartTheme } from '../utils/useOpsChartTheme'
import './ops-chart.css'

ChartJS.register(Title, Tooltip, Legend, LineElement, LinearScale, PointElement, CategoryScale, Filler)

interface Props {
  points: OpsThroughputTrendPoint[]
  loading: boolean
  timeRange: string
  fullscreen?: boolean
}

const props = defineProps<Props>()
const { t } = useI18n()

const { colors, tooltip, animation } = useOpsChartTheme()

const totalRequests = computed(() => sumNumbers(props.points.map((p) => p.request_count)))

const chartData = computed(() => {
  if (!props.points.length || totalRequests.value <= 0) return null
  return {
    labels: props.points.map((p) => formatHistoryLabel(p.bucket_start, props.timeRange)),
    datasets: [
      {
        label: t('admin.ops.switchRate'),
        data: props.points.map((p) => {
          const requests = p.request_count ?? 0
          const switches = p.switch_count ?? 0
          if (requests <= 0) return 0
          return switches / requests
        }),
        borderColor: colors.value.primary,
        backgroundColor: colors.value.primaryAlpha,
        fill: true,
        tension: 0.15,
        pointRadius: 0,
        pointHitRadius: 10
      }
    ]
  }
})

const state = computed<ChartState>(() => {
  if (chartData.value) return 'ready'
  if (props.loading) return 'loading'
  return 'empty'
})

const options = computed(() => {
  const c = colors.value
  return {
    responsive: true,
    animation: animation.value,
    maintainAspectRatio: false,
    interaction: { intersect: false, mode: 'index' as const },
    plugins: {
      legend: {
        position: 'top' as const,
        align: 'end' as const,
        labels: { color: c.text, usePointStyle: true, boxWidth: 6, font: { size: 10 } }
      },
      tooltip: {
        ...tooltip.value,
        borderColor: c.grid,
        borderWidth: 1,
        padding: 10,
        displayColors: true,
        callbacks: {
          label: (context: any) => {
            const value = typeof context?.parsed?.y === 'number' ? context.parsed.y : 0
            return `${t('admin.ops.switchRate')}: ${value.toFixed(3)}`
          }
        }
      }
    },
    scales: {
      x: {
        type: 'category' as const,
        grid: { display: false },
        ticks: {
          color: c.text,
          font: { size: 10 },
          maxTicksLimit: 8,
          autoSkip: true,
          autoSkipPadding: 10
        }
      },
      y: {
        type: 'linear' as const,
        display: true,
        position: 'left' as const,
        grid: { color: c.grid, borderDash: [4, 4] },
        ticks: {
          color: c.text,
          font: { size: 10 },
          callback: (value: any) => Number(value).toFixed(3)
        }
      }
    }
  }
})
</script>

<template>
  <PChartFrame class="ops-chart" :title="t('admin.ops.switchRateTrend')" :loading="loading">


    <template #chart>

      <div class="ops-chart-plot">
        <Line v-if="state === 'ready' && chartData" :data="chartData" :options="options" aria-hidden="true" />
        <PSkeleton v-else-if="state === 'loading'" />
        <PEmptyState v-else :title="t('common.noData')" :description="t('admin.ops.charts.emptyRequest')" />
      </div>
    </template>
    <template #fallback>
      <details v-if="state === 'ready'" class="ops-chart-data"><summary>{{ t('admin.ops.requestDetails.details') }}</summary>
        <PTable :caption="t('admin.ops.switchRateTrend')"><thead><tr><th>{{ t('admin.ops.time') }}</th><th data-align="end">{{ t('admin.ops.switchRate') }}</th></tr></thead><tbody><tr v-for="point in points" :key="point.bucket_start"><td>{{ formatHistoryLabel(point.bucket_start, timeRange) }}</td><td data-align="end">{{ point.request_count > 0 ? ((point.switch_count ?? 0) / point.request_count).toFixed(3) : '0.000' }}</td></tr></tbody></PTable>
      </details>
    </template>
  </PChartFrame>
</template>
