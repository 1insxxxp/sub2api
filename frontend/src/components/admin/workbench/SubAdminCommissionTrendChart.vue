<template>
  <section
    class="commission-trend-section min-w-0 max-w-full overflow-hidden pt-4"
    :class="{ 'is-actual': metric === 'actual' }"
  >
    <div class="mb-3 flex min-w-0 items-start justify-between gap-3 px-1">
      <div class="min-w-0">
        <h3 class="text-sm font-semibold text-gray-950 dark:text-white">
          {{ t(metric === 'actual' ? 'adminWorkbench.commission.dailyConsumptionTitle' : 'adminWorkbench.commission.dailyChartTitle') }}
        </h3>
        <p class="mt-1 text-xs text-gray-500 dark:text-dark-400">{{ dateRange }}</p>
      </div>
      <div v-if="inspectedDay && !loading" :id="readoutId" data-test="commission-trend-readout" class="commission-trend-readout" aria-live="polite" aria-atomic="true">
        <span>{{ inspectedDay.date }}</span>
        <strong>{{ formatCurrency(metric === 'actual' ? inspectedDay.actual_cost : inspectedDay.commission_amount) }}</strong>
      </div>
    </div>

    <div
      data-test="commission-trend-inspector"
      class="commission-trend-inspector"
      :tabindex="orderedDays.length && !loading ? 0 : undefined"
      role="group"
      :aria-label="t('adminWorkbench.commission.inspectTrend')"
      :aria-describedby="inspectedDay && !loading ? readoutId : undefined"
      @keydown="inspectKey"
    >
    <div data-test="commission-daily-chart" class="commission-daily-chart min-w-0 w-full h-48 overflow-hidden sm:h-64" @pointerleave="hoverDate = null">
      <div
        v-if="loading"
        data-test="commission-daily-chart-loading"
        class="flex h-full items-center justify-center rounded-md text-sm text-gray-500 dark:text-dark-400"
      >
        <span class="animate-pulse motion-reduce:animate-none">{{ t('common.loading') }}</span>
      </div>
      <CommissionTrendScene
        v-else-if="chartData && useWebGL"
        :points="scenePoints"
        :dark="isDarkMode"
        :metric="metric"
        :reduced-motion="reducedMotion"
        :selected-date="inspectedDay?.date ?? ''"
        @inspect="hoverDate = $event"
        @select="openDay"
        @unavailable="useWebGL = false"
      />
      <Line
        v-else-if="chartData"
        :data="chartData"
        :options="chartOptions"
        class="relative block h-full w-full min-w-0"
      />
      <div
        v-else
        data-test="commission-daily-chart-empty"
        class="flex h-full items-center justify-center rounded-md text-sm text-gray-500 dark:text-dark-400"
      >
        {{ t('adminWorkbench.commission.dailyChartEmpty') }}
      </div>
    </div>
    </div>
    <div v-if="orderedDays.length && !loading" class="commission-trend-footer">
      <span class="commission-series-key">{{ t(metric === 'actual' ? 'adminWorkbench.commission.actualCost' : 'adminWorkbench.commission.commissionAmount') }}</span>
      <div class="commission-date-controls">
        <button type="button" :aria-label="t('adminWorkbench.commission.previousDay')" :title="t('adminWorkbench.commission.previousDay')" :disabled="inspectedIndex <= 0" @click="moveDate(-1)"><Icon name="chevronLeft" size="sm" /></button>
        <button type="button" class="commission-day-details" :disabled="!canOpen(inspectedDay)" @click="inspectedDay && openDay(inspectedDay.date)">{{ t('adminWorkbench.commission.dayDetails') }}<Icon name="chevronRight" size="xs" /></button>
        <button type="button" :aria-label="t('adminWorkbench.commission.nextDay')" :title="t('adminWorkbench.commission.nextDay')" :disabled="inspectedIndex >= orderedDays.length - 1" @click="moveDate(1)"><Icon name="chevronRight" size="sm" /></button>
      </div>
    </div>
  </section>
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
import CommissionTrendScene from './CommissionTrendScene.vue'
import Icon from '@/components/icons/Icon.vue'

ChartJS.register(CategoryScale, Filler, Legend, LineElement, LinearScale, PointElement, Title, Tooltip)

const props = withDefaults(defineProps<{
  days: SubAdminCommissionCalendarDay[]
  loading?: boolean
  metric?: 'commission' | 'actual'
  selectedDate?: string
}>(), { metric: 'commission', loading: false })

const emit = defineEmits<{ (event: 'select-day', date: string): void }>()
const { t } = useI18n()
const readoutId = `commission-trend-readout-${useId()}`
const useWebGL = ref(typeof WebGL2RenderingContext !== 'undefined')
const hoverDate = ref<string | null>(null)
const focusedDate = ref('')

function readIsDarkMode() {
  if (typeof document === 'undefined') {
    return false
  }
  return document.documentElement?.classList.contains('dark') ?? false
}

const isDarkMode = ref(readIsDarkMode())
let themeObserver: MutationObserver | null = null
const motionQuery = typeof window !== 'undefined' && typeof window.matchMedia === 'function'
  ? window.matchMedia('(prefers-reduced-motion: reduce)')
  : null
const reducedMotion = ref(motionQuery?.matches ?? false)
let removeMotionListener: (() => void) | null = null

function syncMotionPreference() {
  reducedMotion.value = motionQuery?.matches ?? false
}

function syncTheme() {
  isDarkMode.value = readIsDarkMode()
}

onMounted(() => {
  syncTheme()
  syncMotionPreference()
  if (motionQuery && typeof motionQuery.addEventListener === 'function') {
    motionQuery.addEventListener('change', syncMotionPreference)
    removeMotionListener = () => motionQuery.removeEventListener('change', syncMotionPreference)
  } else if (motionQuery && typeof motionQuery.addListener === 'function') {
    motionQuery.addListener(syncMotionPreference)
    removeMotionListener = () => motionQuery.removeListener(syncMotionPreference)
  }
  if (typeof MutationObserver === 'undefined' || typeof document === 'undefined') {
    return
  }
  themeObserver = new MutationObserver(syncTheme)
  themeObserver.observe(document.documentElement, {
    attributes: true,
    attributeFilter: ['class']
  })
})

onBeforeUnmount(() => {
  themeObserver?.disconnect()
  themeObserver = null
  removeMotionListener?.()
  removeMotionListener = null
})

const colors = computed(() => ({
  text: isDarkMode.value ? '#d1d5db' : '#4b5563',
  grid: isDarkMode.value ? '#374151' : '#e5e7eb',
  commission: props.metric === 'actual' ? '#3b82f6' : '#10b981',
  commissionFill: props.metric === 'actual'
    ? (isDarkMode.value ? 'rgba(59, 130, 246, 0.18)' : 'rgba(59, 130, 246, 0.12)')
    : (isDarkMode.value ? 'rgba(16, 185, 129, 0.18)' : 'rgba(16, 185, 129, 0.12)')
}))

const orderedDays = computed(() =>
  [...(props.days ?? [])].sort((left, right) => left.date.localeCompare(right.date))
)
const scenePoints = computed(() => orderedDays.value.map(day => ({
  date: day.date,
  value: props.metric === 'actual' ? day.actual_cost : day.commission_amount
})))
const inspectedIndex = computed(() => {
  const date = hoverDate.value || focusedDate.value || props.selectedDate
  const index = orderedDays.value.findIndex(day => day.date === date)
  return index >= 0 ? index : orderedDays.value.length - 1
})
const inspectedDay = computed(() => orderedDays.value[inspectedIndex.value])
const dateRange = computed(() => orderedDays.value.length ? `${orderedDays.value[0].date} — ${orderedDays.value[orderedDays.value.length - 1].date}` : '')
watch(() => props.days, () => { hoverDate.value = null; focusedDate.value = '' })
watch(() => props.selectedDate, () => { hoverDate.value = null; focusedDate.value = '' })

function canOpen(day?: SubAdminCommissionCalendarDay) {
  return Boolean(day && (day.enabled || day.actual_cost > 0 || day.commission_amount > 0))
}
function openDay(date: string) {
  if (canOpen(orderedDays.value.find(day => day.date === date))) {
    focusedDate.value = date
    emit('select-day', date)
  }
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
    End: () => moveDate(orderedDays.value.length),
    Enter: () => inspectedDay.value && openDay(inspectedDay.value.date),
    ' ': () => inspectedDay.value && openDay(inspectedDay.value.date)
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
        borderColor: colors.value.commission,
        backgroundColor: colors.value.commissionFill,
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
    if (day) openDay(day.date)
  },
  plugins: {
    legend: {
      position: 'top' as const,
      align: 'end' as const,
      labels: {
        color: colors.value.text,
        usePointStyle: true,
        pointStyle: 'circle',
        boxWidth: 7,
        padding: 10,
        font: { size: 10 }
      }
    },
    tooltip: {
      callbacks: {
        label: (context: TooltipItem<'line'>) =>
          `${context.dataset.label ?? ''}: ${formatCurrency(context.parsed.y)}`
      },
      backgroundColor: isDarkMode.value ? '#1f2937' : '#ffffff',
      titleColor: isDarkMode.value ? '#f3f4f6' : '#111827',
      bodyColor: isDarkMode.value ? '#d1d5db' : '#4b5563',
      borderColor: colors.value.grid,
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
        color: colors.value.text,
        font: { size: 10 },
        maxTicksLimit: 6,
        autoSkip: true,
        autoSkipPadding: 4,
        maxRotation: 0
      }
    },
    y: {
      type: 'linear' as const,
      beginAtZero: true,
      grid: { color: colors.value.grid, borderDash: [4, 4] },
      ticks: {
        color: colors.value.text,
        font: { size: 10 },
        maxTicksLimit: 5,
        callback: (value: string | number) => formatCurrency(value)
      }
    }
  }
}))
</script>

<style scoped>
.commission-trend-section {
  --trend-accent: #168a71;
  border-top: 1px solid var(--workspace-divider, rgb(148 163 184 / 14%));
  background: radial-gradient(ellipse at 50% 70%, rgb(33 169 139 / 5%), transparent 70%);
}
.commission-trend-section.is-actual { --trend-accent: #428cd9; }
.commission-trend-readout { display: flex; flex-direction: column; align-items: flex-end; min-width: 0; font-variant-numeric: tabular-nums; }
.commission-trend-readout span { font-size: 11px; color: var(--workspace-muted, #6b7280); }
.commission-trend-readout strong { font-family: ui-monospace, SFMono-Regular, monospace; font-size: 20px; font-weight: 500; color: var(--trend-accent); overflow-wrap: anywhere; }
.commission-trend-inspector { border-radius: 4px; }
.commission-trend-inspector:focus-visible { outline: 2px solid var(--workspace-focus); outline-offset: 2px; }
.commission-daily-chart { height: 310px; }
.commission-trend-footer { display: flex; align-items: center; justify-content: space-between; gap: 12px; padding: 0 4px 8px; color: var(--workspace-muted, #6b7280); font-size: 11px; }
.commission-series-key { display: inline-flex; align-items: center; gap: 6px; }
.commission-series-key::before { content: ''; width: 7px; height: 7px; border-radius: 2px; background: var(--trend-accent); }
.commission-date-controls { display: flex; align-items: center; gap: 4px; }
.commission-date-controls button { display: inline-flex; align-items: center; justify-content: center; min-width: 36px; min-height: 36px; border-radius: 4px; }
.commission-date-controls button:hover:enabled { background: var(--workspace-hover); color: var(--workspace-ink); }
.commission-date-controls button:disabled { opacity: .35; }
.commission-date-controls .commission-day-details { gap: 5px; padding: 0 8px; }
.commission-daily-chart :deep(canvas) {
  display: block;
  width: 100% !important;
  max-width: 100%;
  height: 100% !important;
}
@media (min-width: 640px) { .commission-daily-chart { height: 370px; } }
@media (max-width: 639px) {
  .commission-trend-readout strong { font-size: 17px; }
  .commission-date-controls button { min-width: 44px; min-height: 44px; }
}
</style>
