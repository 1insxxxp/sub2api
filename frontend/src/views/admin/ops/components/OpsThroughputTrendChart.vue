<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { Chart as ChartJS, CategoryScale, Filler, Legend, LineElement, LinearScale, PointElement, Title, Tooltip } from 'chart.js'
import { Line } from 'vue-chartjs'
import type { ChartComponentRef } from 'vue-chartjs'
import type { OpsThroughputGroupBreakdownItem, OpsThroughputPlatformBreakdownItem, OpsThroughputTrendPoint } from '@/api/admin/ops'
import type { ChartState } from '../types'
import { formatHistoryLabel, sumNumbers } from '../utils/opsFormatters'
import { PButton, PChartFrame, PEmptyState, PIconButton, PSkeleton, PTable } from '@/components/passion'
import { useOpsChartTheme } from '../utils/useOpsChartTheme'
import './ops-chart.css'
import { formatNumber } from '@/utils/format'

ChartJS.register(Title, Tooltip, Legend, LineElement, LinearScale, PointElement, CategoryScale, Filler)

interface Props {
  points: OpsThroughputTrendPoint[]
  loading: boolean
  timeRange: string
  byPlatform?: OpsThroughputPlatformBreakdownItem[]
  topGroups?: OpsThroughputGroupBreakdownItem[]
  fullscreen?: boolean
}

const props = defineProps<Props>()
const { t } = useI18n()
const emit = defineEmits<{
  (e: 'selectPlatform', platform: string): void
  (e: 'selectGroup', groupId: number): void
  (e: 'openDetails'): void
}>()

const throughputChartRef = ref<ChartComponentRef | null>(null)
watch(() => props.timeRange, resetZoom, { flush: 'post' })

const { colors, tooltip, animation } = useOpsChartTheme()

const totalRequests = computed(() => sumNumbers(props.points.map((p) => p.request_count)))

const chartData = computed(() => {
  if (!props.points.length || totalRequests.value <= 0) return null
  return {
    labels: props.points.map((p) => formatHistoryLabel(p.bucket_start, props.timeRange)),
    datasets: [
      {
        label: 'QPS',
        data: props.points.map((p) => p.qps ?? 0),
        borderColor: colors.value.traffic,
        backgroundColor: colors.value.trafficFill,
        fill: true,
        tension: 0.15,
        pointRadius: 0,
        pointHitRadius: 10
      },
      {
        label: t('admin.ops.tpsK'),
        data: props.points.map((p) => (p.tps ?? 0) / 1000),
        borderColor: colors.value.secondary,
        backgroundColor: colors.value.secondaryFill,
        fill: true,
        tension: 0.15,
        pointRadius: 0,
        pointHitRadius: 10,
        yAxisID: 'y1'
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
            let label = context.dataset.label || ''
            if (label) label += ': '
            if (context.raw !== null) label += context.parsed.y.toFixed(1)
            return label
          }
        }
      },
      // Optional: if chartjs-plugin-zoom is installed, these options will enable zoom/pan.
      zoom: {
        pan: { enabled: true, mode: 'x' as const, modifierKey: 'ctrl' as const },
        zoom: { wheel: { enabled: true }, pinch: { enabled: true }, mode: 'x' as const }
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
        ticks: { color: c.text, font: { size: 10 } }
      },
      y1: {
        type: 'linear' as const,
        display: true,
        position: 'right' as const,
        grid: { display: false },
        ticks: { color: c.secondary, font: { size: 10 } }
      }
    }
  }
})

function resetZoom() {
  const chart: any = throughputChartRef.value?.chart
  if (chart && typeof chart.resetZoom === 'function') chart.resetZoom()
}

function downloadChart() {
  const chart: any = throughputChartRef.value?.chart
  if (!chart || typeof chart.toBase64Image !== 'function') return
  const url = chart.toBase64Image('image/png', 1)
  const a = document.createElement('a')
  a.href = url
  a.download = `ops-throughput-${new Date().toISOString().slice(0, 19).replace(/[:T]/g, '-')}.png`
  a.click()
}
</script>

<template>
  <PChartFrame class="ops-chart" :title="t('admin.ops.throughputTrend')" :loading="loading">
    <template #actions><div class="ops-chart-actions" data-testid="throughput-chart-toolbar"><template v-if="!fullscreen"><PIconButton icon="arrowRight" :label="t('admin.ops.requestDetails.title')" :disabled="state !== 'ready'" @click="emit('openDetails')" /><PIconButton icon="refresh" :label="t('admin.ops.charts.resetZoom')" :disabled="state !== 'ready'" @click="resetZoom" /><PIconButton icon="download" :label="t('admin.ops.charts.downloadChart')" :disabled="state !== 'ready'" @click="downloadChart" /></template></div></template>

    <template #chart>
      <div v-if="(topGroups?.length ?? 0) > 0" class="ops-chart-filter"><PButton v-for="g in topGroups" :key="g.group_id" variant="ghost" @click="emit('selectGroup', g.group_id)"><span>{{ g.group_name || '#' + g.group_id }} · {{ formatNumber(g.request_count) }}</span></PButton></div><div v-else-if="(byPlatform?.length ?? 0) > 0" class="ops-chart-filter"><PButton v-for="p in byPlatform" :key="p.platform" variant="ghost" @click="emit('selectPlatform', p.platform)"><span>{{ p.platform }} · {{ formatNumber(p.request_count) }}</span></PButton></div>
      <div class="ops-chart-plot">
        <Line v-if="state === 'ready' && chartData" ref="throughputChartRef" :data="chartData" :options="options" aria-hidden="true" />
        <PSkeleton v-else-if="state === 'loading'" />
        <PEmptyState v-else :title="t('common.noData')" :description="t('admin.ops.charts.emptyRequest')" />
      </div>
    </template>
    <template #fallback>
      <details v-if="state === 'ready'" class="ops-chart-data"><summary>{{ t('admin.ops.requestDetails.details') }}</summary>
        <PTable :caption="t('admin.ops.throughputTrend')"><thead><tr><th>{{ t('admin.ops.time') }}</th><th data-align="end">QPS</th><th data-align="end">{{ t('admin.ops.tpsK') }}</th><th data-align="end">{{ t('admin.ops.requests') }}</th></tr></thead><tbody><tr v-for="point in points" :key="point.bucket_start"><td>{{ formatHistoryLabel(point.bucket_start, timeRange) }}</td><td data-align="end">{{ (point.qps ?? 0).toFixed(1) }}</td><td data-align="end">{{ ((point.tps ?? 0) / 1000).toFixed(1) }}</td><td data-align="end">{{ point.request_count }}</td></tr></tbody></PTable>
      </details>
    </template>
  </PChartFrame>
</template>
