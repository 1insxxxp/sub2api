<template>
  <PChartFrame class="commission-trend-section" :range="dateRange" :loading="loading"
    :title="t(metric === 'actual' ? 'adminWorkbench.commission.dailyConsumptionTitle' : 'adminWorkbench.commission.dailyChartTitle')">
    <template #chart>
      <div
        data-test="commission-trend-inspector"
        class="commission-trend-inspector"
        :tabindex="orderedDays.length && !loading ? 0 : undefined"
        role="group"
        :aria-label="t('adminWorkbench.commission.inspectTrend')"
        :aria-describedby="inspectedDay && !loading ? readoutId : undefined"
        @keydown="inspectKey"
      >
        <div data-test="commission-daily-chart" class="commission-daily-chart min-w-0 w-full overflow-hidden" @pointerleave="hoverDate = null">
          <div v-if="loading" data-test="commission-daily-chart-loading" class="trend-message" role="status">
            {{ t('common.loading') }}
          </div>
          <Line v-else-if="chartData" :data="chartData" :options="chartOptions" class="relative block h-full w-full min-w-0" />
          <div v-else data-test="commission-daily-chart-empty" class="trend-message" role="status">
            {{ t('adminWorkbench.commission.dailyChartEmpty') }}
          </div>
        </div>
      </div>
    </template>
    <template #fallback>
      <div v-if="orderedDays.length && !loading" class="commission-trend-footer">
        <div v-if="inspectedDay" :id="readoutId" data-test="commission-trend-readout" class="commission-trend-readout"
          aria-live="polite" aria-atomic="true">
          <time :datetime="inspectedDay.date">{{ inspectedDay.date }}</time>
          <strong>{{ formatTrendAmount(metric === 'actual' ? inspectedDay.actual_cost : inspectedDay.commission_amount) }}</strong>
        </div>
        <div class="commission-date-controls">
          <PIconButton icon="chevronLeft" :label="t('adminWorkbench.commission.previousDay')" :disabled="inspectedIndex <= 0" @click="moveDate(-1)" />
          <PIconButton icon="chevronRight" :label="t('adminWorkbench.commission.nextDay')" :disabled="inspectedIndex >= orderedDays.length - 1" @click="moveDate(1)" />
        </div>
      </div>
    </template>
  </PChartFrame>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, useId, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  CategoryScale,
  Chart as ChartJS,
  Filler,
  Legend,
  LineElement,
  LinearScale,
  PointElement,
  Title,
  Tooltip,
  type TooltipItem
} from 'chart.js'
import { Line } from 'vue-chartjs'
import type { SubAdminCommissionCalendarDay } from '@/api/admin/subAdminCommission'
import { formatTrendAmount } from './commissionTrendAmount'
import { PChartFrame, PIconButton } from '@/components/passion'
import { usePassionColors } from '@/composables/usePassionAppearance'

ChartJS.register(CategoryScale, Filler, Legend, LineElement, LinearScale, PointElement, Title, Tooltip)

const props = withDefaults(defineProps<{
  days: SubAdminCommissionCalendarDay[]
  loading?: boolean
  metric?: 'commission' | 'actual'
  selectedDate?: string
  previewDate?: string
}>(), { metric: 'commission', loading: false })

const emit = defineEmits<{
  (event: 'inspect', date: string): void
}>()
const { t } = useI18n()
const readoutId = `commission-trend-readout-${useId()}`
const hoverDate = ref<string | null>(null)
const focusedDate = ref('')

const colors = usePassionColors()
const series = computed(() => props.metric === 'actual' ? colors.value.chart3 : colors.value.chart1)
const motionQuery = typeof window !== 'undefined' && typeof window.matchMedia === 'function'
  ? window.matchMedia('(prefers-reduced-motion: reduce)')
  : null
const reducedMotion = ref(motionQuery?.matches ?? false)
let removeMotionListener: (() => void) | null = null

function syncMotionPreference() {
  reducedMotion.value = motionQuery?.matches ?? false
}

onMounted(() => {
  syncMotionPreference()
  if (motionQuery && typeof motionQuery.addEventListener === 'function') {
    motionQuery.addEventListener('change', syncMotionPreference)
    removeMotionListener = () => motionQuery.removeEventListener('change', syncMotionPreference)
  } else if (motionQuery && typeof motionQuery.addListener === 'function') {
    motionQuery.addListener(syncMotionPreference)
    removeMotionListener = () => motionQuery.removeListener(syncMotionPreference)
  }
})

onBeforeUnmount(() => {
  removeMotionListener?.()
  removeMotionListener = null
})

const orderedDays = computed(() =>
  [...(props.days ?? [])].sort((left, right) => left.date.localeCompare(right.date))
)
const inspectedIndex = computed(() => {
  const date = hoverDate.value || props.previewDate || focusedDate.value || props.selectedDate
  const index = orderedDays.value.findIndex(day => day.date === date)
  return index >= 0 ? index : orderedDays.value.length - 1
})
const inspectedDay = computed(() => orderedDays.value[inspectedIndex.value])
watch(() => inspectedDay.value?.date, date => emit('inspect', date ?? ''), { immediate: true })
const dateRange = computed(() => orderedDays.value.length ? `${orderedDays.value[0].date} — ${orderedDays.value[orderedDays.value.length - 1].date}` : '')
watch(() => props.days, () => { hoverDate.value = null; focusedDate.value = '' })
watch(() => props.selectedDate, () => { hoverDate.value = null; focusedDate.value = '' })

function focusDay(date: string) {
  hoverDate.value = null
  focusedDate.value = date
}
function moveDate(direction: number) {
  const index = Math.max(0, Math.min(orderedDays.value.length - 1, inspectedIndex.value + direction))
  hoverDate.value = null
  focusedDate.value = orderedDays.value[index]?.date ?? ''
}
function inspectKey(event: KeyboardEvent) {
  if (event.target !== event.currentTarget || !orderedDays.value.length || props.loading) return
  const actions: Record<string, () => void> = {
    ArrowLeft: () => moveDate(-1),
    ArrowRight: () => moveDate(1),
    Home: () => moveDate(-orderedDays.value.length),
    End: () => moveDate(orderedDays.value.length)
  }
  if (actions[event.key]) { event.preventDefault(); actions[event.key]() }
}

const chartData = computed(() => {
  if (orderedDays.value.length === 0) {
    return null
  }

  return {
    labels: orderedDays.value.map((day) => day.date.slice(5)),
    datasets: [
      {
        label: t(props.metric === 'actual' ? 'adminWorkbench.commission.actualCost' : 'adminWorkbench.commission.dailyChartCommission'),
        data: orderedDays.value.map((day) => (props.metric === 'actual' ? day.actual_cost : day.commission_amount) ?? 0),
        borderColor: series.value,
        borderWidth: 2,
        backgroundColor: series.value + '14',
        fill: true,
        tension: 0,
        pointRadius: 2,
        pointHoverRadius: 4,
        pointHitRadius: 10
      }
    ]
  }
})

const formatCurrency = (value: unknown) => {
  const number = typeof value === 'number' ? value : Number(value)
  return `$${(Number.isFinite(number) ? number : 0).toFixed(2)}`
}

const chartOptions = computed(() => ({
  responsive: true,
  maintainAspectRatio: false,
  animation: reducedMotion.value ? false as const : { duration: 180 },
  interaction: {
    intersect: false,
    mode: 'index' as const
  },
  onHover: (_event: unknown, elements: Array<{ index: number }>) => {
    hoverDate.value = orderedDays.value[elements[0]?.index]?.date ?? null
  },
  onClick: (_event: unknown, elements: Array<{ index: number }>) => {
    const day = orderedDays.value[elements[0]?.index]
    if (day) focusDay(day.date)
  },
  plugins: {
    legend: {
      display: false,
      position: 'top' as const,
      align: 'end' as const,
      labels: {
        color: colors.value.textSecondary,
        usePointStyle: true,
        pointStyle: 'circle',
        boxWidth: 7,
        padding: 10,
        font: { size: 12 }
      }
    },
    tooltip: {
      callbacks: {
        label: (context: TooltipItem<'line'>) =>
          `${context.dataset.label ?? ''}: ${formatTrendAmount(context.parsed.y)}`
      },
      backgroundColor: colors.value.surfaceRaised,
      titleColor: colors.value.text,
      bodyColor: colors.value.textSecondary,
      borderColor: colors.value.borderSubtle,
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
        color: colors.value.textSecondary,
        font: { size: 12 },
        maxTicksLimit: 6,
        autoSkip: true,
        autoSkipPadding: 4,
        maxRotation: 0
      }
    },
    y: {
      type: 'linear' as const,
      beginAtZero: true,
      grid: { color: colors.value.borderSubtle, borderDash: [4, 4] },
      ticks: {
        color: colors.value.textSecondary,
        font: { size: 12 },
        maxTicksLimit: 5,
        callback: (value: string | number) => formatCurrency(value)
      }
    }
  }
}))
</script>

<style scoped>
.commission-trend-section { container-type: inline-size; min-width: 0; margin-block-start: var(--p-space-20); }
.commission-trend-section :deep(figcaption > span) { margin-inline: auto 0; font: var(--p-type-caption); }
.commission-trend-section :deep(figcaption h2) { font: var(--p-type-label); }
.commission-trend-inspector { border-radius: var(--p-radius-small); }
.commission-daily-chart { position: relative; height: 250px; }
.trend-message { display: grid; height: 100%; place-items: center; color: var(--p-color-text-secondary); font: var(--p-type-label); }
.commission-trend-footer, .commission-trend-readout, .commission-date-controls { display: flex; align-items: center; gap: var(--p-space-8); }
.commission-trend-footer { justify-content: space-between; margin-top: var(--p-space-8); padding-block: var(--p-space-4); border-block: 1px solid var(--p-color-border-subtle); }
.commission-trend-readout { flex-wrap: wrap; align-items: baseline; row-gap: var(--p-space-2); }
.commission-trend-readout time { color: var(--p-color-text-secondary); font: var(--p-type-label); }
.commission-trend-readout strong { font: var(--p-type-section); }
.commission-date-controls { gap: var(--p-space-4); }
@container (max-width: 480px) {
  .commission-daily-chart { height: 192px; }
  .commission-trend-section :deep(figcaption > span) { margin-inline: 0; }
}
</style>
