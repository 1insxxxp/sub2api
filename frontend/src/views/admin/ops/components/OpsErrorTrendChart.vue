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
import type { OpsErrorTrendPoint } from '@/api/admin/ops'
import type { ChartState } from '../types'
import { formatHistoryLabel, sumNumbers } from '../utils/opsFormatters'
import { PButton, PChartFrame, PEmptyState, PSkeleton, PTable } from '@/components/passion'
import { useOpsChartTheme } from '../utils/useOpsChartTheme'
import './ops-chart.css'

ChartJS.register(Title, Tooltip, Legend, LineElement, LinearScale, PointElement, CategoryScale, Filler)

interface Props {
  points: OpsErrorTrendPoint[]
  loading: boolean
  timeRange: string
}

const props = defineProps<Props>()
const emit = defineEmits<{
  (e: 'openRequestErrors'): void
  (e: 'openUpstreamErrors'): void
}>()
const { t } = useI18n()

const { colors, tooltip, animation } = useOpsChartTheme()

const totalRequestErrors = computed(() => sumNumbers(props.points.map((p) => p.error_count_sla ?? 0)))

const totalUpstreamErrors = computed(() =>
  sumNumbers(
    props.points.map((p) => (p.upstream_error_count_excl_429_529 ?? 0) + (p.upstream_429_count ?? 0) + (p.upstream_529_count ?? 0))
  )
)

const totalDisplayed = computed(() =>
  sumNumbers(props.points.map((p) => (p.error_count_sla ?? 0) + (p.upstream_error_count_excl_429_529 ?? 0) + (p.business_limited_count ?? 0)))
)

const hasRequestErrors = computed(() => totalRequestErrors.value > 0)
const hasUpstreamErrors = computed(() => totalUpstreamErrors.value > 0)

const chartData = computed(() => {
  if (!props.points.length || totalDisplayed.value <= 0) return null
  return {
    labels: props.points.map((p) => formatHistoryLabel(p.bucket_start, props.timeRange)),
    datasets: [
      {
        label: t('admin.ops.errorsSla'),
        data: props.points.map((p) => p.error_count_sla ?? 0),
        borderColor: colors.value.error,
        backgroundColor: colors.value.errorFill,
        fill: true,
        tension: 0.15,
        pointRadius: 0,
        pointHitRadius: 10
      },
      {
        label: t('admin.ops.upstreamExcl429529'),
        data: props.points.map((p) => p.upstream_error_count_excl_429_529 ?? 0),
        borderColor: colors.value.warning,
        backgroundColor: colors.value.warningFill,
        fill: true,
        tension: 0.15,
        pointRadius: 0,
        pointHitRadius: 10
      },
      {
        label: t('admin.ops.businessLimited'),
        data: props.points.map((p) => p.business_limited_count ?? 0),
        borderColor: colors.value.gray,
        backgroundColor: 'transparent',
        borderDash: [6, 6],
        fill: false,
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
        displayColors: true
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
        ticks: { color: c.text, font: { size: 10 }, precision: 0 }
      }
    }
  }
})
</script>

<template>
  <PChartFrame class="ops-chart" :title="t('admin.ops.errorTrend')" :loading="loading">
    <template #actions><div class="ops-chart-actions" ><PButton variant="ghost" :disabled="!hasRequestErrors" @click="emit('openRequestErrors')">{{ t('admin.ops.errorDetails.requestErrors') }}</PButton><PButton variant="ghost" :disabled="!hasUpstreamErrors" @click="emit('openUpstreamErrors')">{{ t('admin.ops.errorDetails.upstreamErrors') }}</PButton></div></template>

    <template #chart>

      <div class="ops-chart-plot">
        <Line v-if="state === 'ready' && chartData" :data="chartData" :options="options" aria-hidden="true" />
        <PSkeleton v-else-if="state === 'loading'" />
        <PEmptyState v-else :title="t('common.noData')" :description="t('admin.ops.charts.emptyError')" />
      </div>
    </template>
    <template #fallback>
      <details v-if="state === 'ready'" class="ops-chart-data"><summary>{{ t('admin.ops.requestDetails.details') }}</summary>
        <PTable :caption="t('admin.ops.errorTrend')"><thead><tr><th>{{ t('admin.ops.time') }}</th><th>{{ t('admin.ops.errorsSla') }}</th><th>{{ t('admin.ops.upstreamExcl429529') }}</th><th>{{ t('admin.ops.businessLimited') }}</th></tr></thead><tbody><tr v-for="point in points" :key="point.bucket_start"><td>{{ formatHistoryLabel(point.bucket_start, timeRange) }}</td><td>{{ point.error_count_sla ?? 0 }}</td><td>{{ point.upstream_error_count_excl_429_529 ?? 0 }}</td><td>{{ point.business_limited_count ?? 0 }}</td></tr></tbody></PTable>
      </details>
    </template>
  </PChartFrame>
</template>
