<template>
  <PChartFrame v-if="detailed" :title="t('dashboard.tokenUsageTrend')" :loading="loading" class="trend-frame">
    <template #chart>
      <PSkeleton v-if="loading && !chartData" :lines="6" animated />
      <PEmptyState v-else-if="!chartData" compact :title="t('dashboard.noDataAvailable')" />
      <template v-else>
        <div class="trend-plot" aria-hidden="true"><Line :data="chartData" :options="lineOptions" /></div>
        <details @toggle="showDetails = ($event.target as HTMLDetailsElement).open">
          <summary>{{ t('dashboard.trendDetails') }} <span>{{ chartData.labels[0] }} – {{ chartData.labels.at(-1) }}</span></summary>
          <template v-if="showDetails">
            <PTable :caption="t('dashboard.trendDetails')" class="trend-table" :key="page">
              <thead><tr><th scope="col">{{ t('dashboard.date') }}</th>
                <th v-for="key in columns" :key="key" scope="col" data-align="end">{{ t(`dashboard.${key}`) }}</th>
              </tr></thead>
              <tbody><tr v-for="row in visibleRows" :key="row.date">
                <th scope="row">{{ row.date }}</th>
                <td v-for="field in fields" :key="field" data-align="end">{{ row[field]?.toLocaleString() ?? '-' }}</td>
                <td data-align="end">{{ rateLabel(row) }}</td>
                <td data-align="end">${{ row.actual_cost.toFixed(4) }}</td>
                <td data-align="end">${{ row.cost.toFixed(4) }}</td>
              </tr></tbody>
            </PTable>
            <div v-if="pages > 1" class="trend-pages">
              <PIconButton icon="chevronLeft" :label="t('pagination.previous')" :disabled="page === 1" @click="page--" />
              <span aria-live="polite">{{ page }} / {{ pages }}</span>
              <PIconButton icon="chevronRight" :label="t('pagination.next')" :disabled="page === pages" @click="page++" />
            </div>
          </template>
        </details>
      </template>
    </template>
  </PChartFrame>
  <div v-else class="card p-4">
    <h3 class="mb-4 text-sm font-semibold text-gray-900 dark:text-white">
      {{ t('admin.dashboard.tokenUsageTrend') }}
    </h3>
    <div v-if="loading" class="flex h-48 items-center justify-center">
      <LoadingSpinner />
    </div>
    <div v-else-if="trendData.length > 0 && chartData" class="h-48">
      <Line :data="chartData" :options="lineOptions" />
    </div>
    <div
      v-else
      class="flex h-48 items-center justify-center text-sm text-gray-500 dark:text-gray-400"
    >
      {{ t('admin.dashboard.noDataAvailable') }}
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  Chart as ChartJS,
  CategoryScale,
  LinearScale,
  PointElement,
  LineElement,
  Title,
  Tooltip,
  Legend,
  Filler, type ChartOptions
} from 'chart.js'
import { Line } from 'vue-chartjs'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import { PChartFrame, PEmptyState, PIconButton, PSkeleton, PTable } from '@/components/passion'
import { usePassionColors } from '@/composables/usePassionAppearance'
import type { TrendDataPoint } from '@/types'
import { formatTokenCount } from '@/utils/format'
import { getLatestHourlyBuckets } from '@/utils/hourlyBuckets'

ChartJS.register(
  CategoryScale,
  LinearScale,
  PointElement,
  LineElement,
  Title,
  Tooltip,
  Legend,
  Filler
)

const { t } = useI18n()

const props = defineProps<{
  trendData: TrendDataPoint[]
  loading?: boolean
  latestHours?: number
  detailed?: boolean
}>()

const fields = ['requests', 'input_tokens', 'output_tokens', 'cache_creation_tokens', 'cache_read_tokens'] as const
const columns = ['requests', 'input', 'output', 'cacheWrite', 'cacheRead', 'hitRate', 'actual', 'standard']
const showDetails = ref(false)
const page = ref(1)
const pageSize = 31
const pages = computed(() => Math.ceil(props.trendData.length / pageSize))
const visibleRows = computed(() => props.trendData.slice((page.value - 1) * pageSize, page.value * pageSize))
watch(() => props.trendData, () => { page.value = 1 })

function hitRate(row: TrendDataPoint) {
  const prompt = row.input_tokens + row.cache_read_tokens + row.cache_creation_tokens
  if (!Number.isFinite(prompt)) return null
  return prompt > 0 ? row.cache_read_tokens / prompt * 100 : 0
}
function rateLabel(row: TrendDataPoint) {
  const rate = hitRate(row)
  return rate === null ? '-' : `${rate.toFixed(1)}%`
}

const isDarkMode = computed(() => {
  return document.documentElement.classList.contains('dark')
})

const theme = usePassionColors()
const chartColors = computed(() => props.detailed ? {
  text: theme.value.textSecondary, grid: theme.value.borderSubtle,
  input: theme.value.chart1, output: theme.value.chart5, cacheCreation: theme.value.chart3,
  cacheRead: theme.value.chart4, cacheHitRate: theme.value.chart2,
} : ({
  text: isDarkMode.value ? '#e5e7eb' : '#374151',
  grid: isDarkMode.value ? '#374151' : '#e5e7eb',
  input: theme.value.chart1,
  output: '#10b981',
  cacheCreation: '#f59e0b',
  cacheRead: '#06b6d4',
  cacheHitRate: '#8b5cf6'
}))

const chartData = computed(() => {
  if (!props.trendData?.length) return null

  const pointsByDate = new Map(props.trendData.map((point) => [point.date, point]))
  const labels = props.latestHours
    ? getLatestHourlyBuckets(props.latestHours)
    : props.trendData.map((point) => point.date)
  const orderedData = labels.map((date) => pointsByDate.get(date))
  const missing = props.detailed ? null : 0
  const line = props.detailed ? { tension: 0, fill: false, borderWidth: 2, pointRadius: labels.length > 32 ? 0 : 2 } : { tension: 0.3, fill: true }

  return {
    labels,
    datasets: [
      {
        label: props.detailed ? t('dashboard.input') : 'Input',
        data: orderedData.map((d) => d?.input_tokens ?? missing),
        borderColor: chartColors.value.input,
        backgroundColor: `${chartColors.value.input}20`,
        ...line
      },
      {
        label: props.detailed ? t('dashboard.output') : 'Output',
        data: orderedData.map((d) => d?.output_tokens ?? missing),
        borderColor: chartColors.value.output,
        backgroundColor: `${chartColors.value.output}20`,
        ...line
      },
      {
        label: props.detailed ? t('dashboard.cacheWrite') : 'Cache Creation',
        data: orderedData.map((d) => d?.cache_creation_tokens ?? missing),
        borderColor: chartColors.value.cacheCreation,
        backgroundColor: `${chartColors.value.cacheCreation}20`,
        ...line
      },
      {
        label: props.detailed ? t('dashboard.cacheRead') : 'Cache Read',
        data: orderedData.map((d) => d?.cache_read_tokens ?? missing),
        borderColor: chartColors.value.cacheRead,
        backgroundColor: `${chartColors.value.cacheRead}20`,
        ...line
      },
      {
        label: props.detailed ? t('dashboard.hitRate') : 'Cache Hit Rate',
        data: orderedData.map(d => d ? hitRate(d) ?? missing : missing),
        borderColor: chartColors.value.cacheHitRate,
        backgroundColor: `${chartColors.value.cacheHitRate}20`,
        borderDash: [5, 5],
        ...line,
        fill: false,
        yAxisID: 'yPercent'
      }
    ]
  }
})

const lineOptions = computed<ChartOptions<'line'>>(() => ({
  ...(props.detailed ? { animation: false as const } : {}),
  responsive: true,
  maintainAspectRatio: false,
  interaction: {
    intersect: false,
    mode: 'index' as const
  },
  plugins: {
    legend: {
      position: 'top' as const,
      labels: {
        color: chartColors.value.text,
        usePointStyle: true,
        pointStyle: 'circle',
        padding: 15,
        font: {
          size: 11
        }
      }
    },
    tooltip: {
      callbacks: {
        label: (context) => {
          const value = Number(context.raw)
          if (context.dataset.yAxisID === 'yPercent') {
            return `${context.dataset.label}: ${value.toFixed(1)}%`
          }
          return `${context.dataset.label}: ${props.detailed ? value.toLocaleString() : formatTokens(value)}`
        },
        footer: (tooltipItems) => {
          const dataIndex = tooltipItems[0]?.dataIndex
          const label = tooltipItems[0]?.label
          const data = props.trendData.find((point) => point.date === label)
          if (dataIndex !== undefined && data) {
            if (props.detailed) return [`${t('dashboard.actual')}: $${data.actual_cost.toFixed(4)}`, `${t('dashboard.standard')}: $${data.cost.toFixed(4)}`]
            return `Actual: $${formatCost(data.actual_cost)} | Standard: $${formatCost(data.cost)}`
          }
          return ''
        }
      }
    }
  },
  scales: {
    x: {
      grid: {
        color: chartColors.value.grid
      },
      ticks: {
        ...(props.detailed ? { maxTicksLimit: 6, maxRotation: 0, autoSkipPadding: 16 } : {}),
        color: chartColors.value.text,
        font: {
          size: 10
        }
      }
    },
    y: {
      ...(props.detailed ? { beginAtZero: true } : {}),
      grid: {
        color: chartColors.value.grid
      },
      ticks: {
        color: chartColors.value.text,
        font: {
          size: 10
        },
        callback: (value: string | number) => formatTokens(Number(value))
      }
    },
    yPercent: {
      position: 'right' as const,
      min: 0,
      max: 100,
      grid: {
        drawOnChartArea: false
      },
      ticks: {
        color: chartColors.value.cacheHitRate,
        font: {
          size: 10
        },
        callback: (value: string | number) => `${value}%`
      }
    }
  }
}))

const formatTokens = (value: number): string => {
  return formatTokenCount(value)
}

const formatCost = (value: number): string => {
  if (value >= 1000) {
    return (value / 1000).toFixed(2) + 'K'
  } else if (value >= 1) {
    return value.toFixed(2)
  } else if (value >= 0.01) {
    return value.toFixed(3)
  }
  return value.toFixed(4)
}
</script>

<style scoped>
.trend-plot { position: relative; height: 304px; }
summary { font: var(--p-type-label); line-height: var(--p-size-touch-target); color: var(--p-color-brand); cursor: pointer; }
summary span { margin-inline-start: var(--p-space-8); font: var(--p-type-caption); color: var(--p-color-text-secondary); }
.trend-table { max-height: 320px; font: var(--p-type-caption); white-space: nowrap; }
.trend-table thead th { position: sticky; top: 0; }
.trend-pages { display: flex; justify-content: flex-end; align-items: center; gap: var(--p-space-8); font: var(--p-type-label); }
</style>
