<template>
  <section class="activity-heatmap" data-testid="activity-heatmap" :aria-busy="loading" @keydown.esc="activeDate = null">
    <div class="activity-heatmap-header">
      <h2>{{ t('dashboard.activityHeatmap.title') }}</h2>
      <PSegmentedControl v-model="metric" :label="t('dashboard.activityHeatmap.metricLabel')" :options="metricOptions" />
    </div>
    <PSkeleton v-if="loading && !days.length" :lines="4" animated />
    <PErrorState v-else-if="error" :title="t('dashboard.activityHeatmap.failedToLoad')" :message="t('common.tryAgain')"
      retryable :retry-label="t('common.retry')" @retry="$emit('retry')" />
    <template v-else>
    <div ref="scroller" class="activity-heatmap-scroll">
      <div class="activity-heatmap-track">
        <div class="activity-heatmap-canvas" :style="{ '--activity-week-count': weekCount }">
          <div class="activity-heatmap-months" aria-hidden="true">
            <span
              v-for="month in monthLabels"
              :key="`${month.label}-${month.weekIndex}`"
              class="activity-heatmap-month"
              :style="{ gridColumn: `${month.weekIndex + 1} / span ${month.span}` }"
            >
              {{ month.label }}
            </span>
          </div>
          <div class="activity-heatmap-body">
            <div class="activity-heatmap-weekdays" aria-hidden="true">
              <span v-for="(label, index) in weekdayLabels" :key="index" :class="{ 'activity-heatmap-weekday-hidden': index % 2 === 1 }">
                {{ label }}
              </span>
            </div>
            <div class="activity-heatmap-grid" :style="{ gridTemplateColumns: `repeat(${weekCount}, var(--activity-cell-size))` }">
              <div
                v-for="(cell, index) in cells"
                :key="cell.date"
                class="activity-heatmap-cell-wrap"
                :style="{ gridColumn: cell.weekIndex + 1, gridRow: cell.weekday + 1 }"
                @mouseleave="closeOnLeave($event, cell.date)"
                @focusout="closeOnLeave($event, cell.date)"
                @keydown.esc.stop="activeDate = null"
              >
                <button
                  type="button"
                  class="activity-heatmap-cell"
                  :class="`activity-heatmap-level-${cellLevel(cell)}`"
                  :aria-label="cellLabel(cell)"
                  :tabindex="cell.date === focusDate ? 0 : -1"
                  :data-date="cell.date"
                  @keydown="navigate($event, index)"
                  @mouseenter="activeDate = cell.date"
                  @focus="selectDay(cell.date)"
                  @click="selectDay(cell.date)"
                />
                <div
                  v-if="activeDate === cell.date"
                  class="activity-heatmap-popover"
                  :class="`activity-heatmap-popover-${popoverPlacement(cell)}`"
                  role="status"
                >
                  <p class="activity-heatmap-popover-date">{{ cell.date }}</p>
                  <dl>
                    <div><dt>{{ t('dashboard.activityHeatmap.successRequests') }}</dt><dd>{{ formatNumber(cell.success_requests) }}</dd></div>
                    <div><dt>{{ t('dashboard.activityHeatmap.failedRequests') }}</dt><dd>{{ formatNumber(cell.failed_requests) }}</dd></div>
                    <div><dt>{{ t('dashboard.activityHeatmap.inputTokens') }}</dt><dd>{{ formatTokens(cell.input_tokens) }}</dd></div>
                    <div><dt>{{ t('dashboard.activityHeatmap.outputTokens') }}</dt><dd>{{ formatTokens(cell.output_tokens) }}</dd></div>
                    <div><dt>{{ t('dashboard.activityHeatmap.totalTokens') }}</dt><dd>{{ formatTokens(cell.total_tokens) }}</dd></div>
                    <div><dt>{{ t('dashboard.activityHeatmap.billedCost') }}</dt><dd>${{ formatCost(cell.billed_cost) }}</dd></div>
                    <div><dt>{{ t('dashboard.activityHeatmap.models') }}</dt><dd>{{ formatNumber(cell.model_count) }}</dd></div>
                  </dl>
                  <router-link
                    v-if="hasRetainedRecords(cell.date)"
                    class="activity-heatmap-link"
                    :to="{ path: '/usage', query: { start_date: cell.date, end_date: cell.date } }"
                  >
                    {{ t('dashboard.activityHeatmap.viewDay') }}
                  </router-link>
                </div>
              </div>
            </div>
          </div>
        </div>
        <div class="activity-heatmap-legend">
          <span>{{ t('dashboard.activityHeatmap.less') }}</span>
          <span v-for="level in 5" :key="level" class="activity-heatmap-legend-cell" :class="`activity-heatmap-level-${level - 1}`" />
          <span>{{ t('dashboard.activityHeatmap.more') }}</span>
        </div>
      </div>
    </div>
    <div v-if="selected" class="activity-daily">
      <input type="date" :aria-label="t('dashboard.date')" :min="startDate" :max="endDate" :value="selected.date"
        @change="goToDate(($event.target as HTMLInputElement).value)" />
      <dl aria-live="polite">
        <div v-for="field in dailyFields" :key="field.key">
          <dt>{{ t(`dashboard.activityHeatmap.${field.key}`) }}</dt><dd>{{ field.value }}</dd>
        </div>
      </dl>
      <router-link v-if="hasRetainedRecords(selected.date)" class="activity-heatmap-link"
        :to="{ path: '/usage', query: { start_date: selected.date, end_date: selected.date } }">
        {{ t('dashboard.activityHeatmap.viewDay') }}
      </router-link>
    </div>
    </template>
  </section>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { PErrorState, PSegmentedControl, PSkeleton } from '@/components/passion'
import { formatCostFixed, formatNumberLocaleString, formatTokenCount } from '@/utils/format'
import { buildActivityHeatmapCells, type ActivityHeatmapCell, type ActivityHeatmapDay } from './activityHeatmap'

type ActivityMetric = 'requests' | 'tokens' | 'cost'

const props = defineProps<{
  startDate: string
  endDate: string
  days: ActivityHeatmapDay[]
  loading: boolean
  error: boolean
}>()

defineEmits<{ retry: [] }>()

const { t } = useI18n()
const metric = ref<ActivityMetric>('requests')
const activeDate = ref<string | null>(null)
const retainedRecordDates = computed(() => new Set(props.days.map((day) => day.date)))

const hasRetainedRecords = (date: string): boolean => retainedRecordDates.value.has(date)

function closeOnLeave(event: MouseEvent | FocusEvent, date: string) {
  if (activeDate.value !== date) return
  const region = event.currentTarget
  if (region instanceof Node && event.relatedTarget instanceof Node && region.contains(event.relatedTarget)) return
  activeDate.value = null
}

const metricOptions = computed(() => [
  { value: 'requests', label: t('dashboard.activityHeatmap.metricRequests') },
  { value: 'tokens', label: t('dashboard.activityHeatmap.metricTokens') },
  { value: 'cost', label: t('dashboard.activityHeatmap.metricCost') },
] as const)

const cells = computed(() => buildActivityHeatmapCells(props.startDate, props.endDate, props.days))
const weekCount = computed(() => Math.max(1, ...cells.value.map((cell) => cell.weekIndex + 1)))
const scroller = ref<HTMLElement>()
const focusDate = ref(props.endDate)
const selected = computed(() => cells.value.find(cell => cell.date === focusDate.value))
watch([() => props.startDate, () => props.endDate], () => {
  focusDate.value = props.endDate
  activeDate.value = null
  if (scroller.value) scroller.value.scrollLeft = scroller.value.scrollWidth
}, { flush: 'post' })
watch(scroller, element => {
  if (element) element.scrollLeft = element.scrollWidth
}, { flush: 'post' })

function selectDay(date: string) {
  focusDate.value = date
  activeDate.value = date
}

function goToDate(date: string) {
  const target = cells.value.find(cell => cell.date === date)
  if (!target) return
  focusDate.value = target.date
  scroller.value?.querySelector(`[data-date="${target.date}"]`)?.scrollIntoView?.({ block: 'nearest', inline: 'nearest' })
}

function navigate(event: KeyboardEvent, index: number) {
  const positions: Record<string, number> = {
    ArrowLeft: index - 7, ArrowRight: index + 7, ArrowUp: index - 1, ArrowDown: index + 1,
    Home: 0, End: cells.value.length - 1,
  }
  if (!Object.prototype.hasOwnProperty.call(positions, event.key)) return
  event.preventDefault()
  const cell = cells.value[positions[event.key]]
  if (cell) scroller.value?.querySelector<HTMLButtonElement>(`[data-date="${cell.date}"]`)?.focus()
}

const valueForMetric = (cell: ActivityHeatmapDay) => {
  if (metric.value === 'tokens') return cell.total_tokens
  if (metric.value === 'cost') return cell.billed_cost
  return cell.success_requests
}

const levels = computed(() => {
  const values = cells.value.map(valueForMetric).filter(value => value > 0).sort((a, b) => a - b)
  const result = new Map<number, number>()
  values.forEach((value, i) => result.set(value, Math.ceil(4 * (i + 1) / values.length)))
  return result
})
const cellLevel = (cell: ActivityHeatmapDay) => levels.value.get(valueForMetric(cell)) ?? 0

const popoverPlacement = (cell: ActivityHeatmapCell) => {
  const edgeColumnCount = Math.min(8, Math.max(1, Math.floor(weekCount.value / 2)))
  const horizontal = cell.weekIndex < edgeColumnCount
    ? 'start'
    : cell.weekIndex >= weekCount.value - edgeColumnCount
      ? 'end'
      : 'center'
  const vertical = cell.weekday >= 3 ? 'above' : 'below'
  return `${vertical}-${horizontal}`
}

const monthLabels = computed(() => {
  const labels: Array<{ label: string; weekIndex: number; span: number }> = []
  let lastMonth = ''
  for (const cell of cells.value) {
    const month = cell.date.slice(0, 7)
    if (month === lastMonth) continue
    lastMonth = month
    const label = new Date(`${cell.date}T00:00:00Z`).toLocaleString(undefined, { month: 'short', timeZone: 'UTC' })
    const previous = labels[labels.length - 1]
    if (previous?.weekIndex === cell.weekIndex) {
      labels[labels.length - 1] = { label, weekIndex: cell.weekIndex, span: 1 }
    } else {
      labels.push({ label, weekIndex: cell.weekIndex, span: 1 })
    }
  }
  return labels.map((item, index) => ({ ...item, span: Math.max(1, (labels[index + 1]?.weekIndex ?? weekCount.value) - item.weekIndex) }))
})

const weekdayLabels = computed(() => [
  t('dashboard.activityHeatmap.weekdays.sun'),
  t('dashboard.activityHeatmap.weekdays.mon'),
  t('dashboard.activityHeatmap.weekdays.tue'),
  t('dashboard.activityHeatmap.weekdays.wed'),
  t('dashboard.activityHeatmap.weekdays.thu'),
  t('dashboard.activityHeatmap.weekdays.fri'),
  t('dashboard.activityHeatmap.weekdays.sat'),
])

const formatNumber = (value: number) => formatNumberLocaleString(value)
const formatTokens = (value: number) => formatTokenCount(value)
const formatCost = (value: number) => formatCostFixed(value)
const cellLabel = (cell: ActivityHeatmapDay) => `${cell.date}: ${metricOptions.value.find(option => option.value === metric.value)?.label} ${metric.value === 'cost' ? '$' + formatCost(cell.billed_cost) : formatNumber(valueForMetric(cell))}`
const dailyFields = computed(() => {
  const day = selected.value
  if (!day) return []
  return [
    { key: 'successRequests', value: formatNumber(day.success_requests) },
    { key: 'failedRequests', value: formatNumber(day.failed_requests) },
    { key: 'inputTokens', value: formatNumber(day.input_tokens) },
    { key: 'outputTokens', value: formatNumber(day.output_tokens) },
    { key: 'totalTokens', value: formatNumber(day.total_tokens) },
    { key: 'billedCost', value: '$' + formatCost(day.billed_cost) },
    { key: 'models', value: formatNumber(day.model_count) },
  ]
})
</script>

<style scoped>
.activity-heatmap { --activity-cell-size: 12px; --activity-cell-gap: 4px; --activity-primary: var(--p-color-brand); --activity-primary-soft: var(--p-color-brand-soft); min-width: 0; }
.activity-heatmap h2 { font: var(--p-type-section); }
.activity-heatmap-header { display: flex; align-items: flex-start; justify-content: space-between; gap: 1rem; }
.activity-heatmap-link { color: var(--activity-primary); font: var(--p-type-label); }
.activity-heatmap-scroll { overflow: visible; padding: var(--p-space-16) 0 var(--p-space-4); }
.activity-heatmap-track { width: max-content; margin: 0 auto; }
.activity-heatmap-canvas { width: max-content; min-width: calc(3rem + var(--activity-week-count) * (var(--activity-cell-size) + var(--activity-cell-gap))); }
.activity-heatmap-months, .activity-heatmap-grid { display: grid; column-gap: var(--activity-cell-gap); }
.activity-heatmap-months { margin-left: 2rem; grid-template-columns: repeat(var(--activity-week-count), var(--activity-cell-size)); min-height: 1.25rem; }
.activity-heatmap-month { overflow: hidden; color: var(--p-color-text-secondary); font: var(--p-type-caption); white-space: nowrap; }
.activity-heatmap-body { display: flex; gap: 0.45rem; }
.activity-heatmap-weekdays { display: grid; grid-template-rows: repeat(7, var(--activity-cell-size)); row-gap: var(--activity-cell-gap); width: 1.55rem; color: var(--p-color-text-secondary); font-size: 0.625rem; line-height: var(--activity-cell-size); text-align: right; }
.activity-heatmap-weekday-hidden { visibility: hidden; }
.activity-heatmap-grid { grid-template-rows: repeat(7, var(--activity-cell-size)); grid-auto-flow: column; row-gap: var(--activity-cell-gap); position: relative; }
.activity-heatmap-cell-wrap { position: relative; width: var(--activity-cell-size); height: var(--activity-cell-size); }
.activity-heatmap-cell, .activity-heatmap-legend-cell { display: block; width: var(--activity-cell-size); height: var(--activity-cell-size); border: 1px solid transparent; border-radius: var(--p-radius-small); background: var(--p-color-surface-muted); }
.activity-heatmap-cell { cursor: pointer; }
.activity-heatmap-cell:hover, .activity-heatmap-cell:focus-visible { outline: 2px solid var(--p-color-focus); outline-offset: 1px; }
.activity-heatmap-level-0 { background: var(--p-color-surface-muted); border-color: var(--p-color-border-subtle); }
.activity-heatmap-level-1 { background: color-mix(in srgb, var(--activity-primary-soft) 55%, var(--activity-primary)); }
.activity-heatmap-level-2 { background: color-mix(in srgb, var(--activity-primary-soft) 25%, var(--activity-primary)); }
.activity-heatmap-level-3 { background: var(--activity-primary); }
.activity-heatmap-level-4 { background: var(--p-color-brand-hover); }
.activity-heatmap-popover { position: absolute; z-index: var(--p-layer-popover); top: calc(100% + 0.45rem); left: 50%; width: 12rem; transform: translateX(-50%); border: 1px solid var(--p-color-border-subtle); border-radius: var(--p-radius-surface); background: var(--p-color-surface-raised); padding: var(--p-space-12); box-shadow: var(--p-color-shadow-popover); color: var(--p-color-text); }
.activity-heatmap-popover-above-start { top: auto; right: auto; bottom: calc(100% + 0.45rem); left: 0; transform: none; }
.activity-heatmap-popover-above-center { top: auto; right: auto; bottom: calc(100% + 0.45rem); left: 50%; transform: translateX(-50%); }
.activity-heatmap-popover-above-end { top: auto; right: 0; bottom: calc(100% + 0.45rem); left: auto; transform: none; }
.activity-heatmap-popover-below-start { right: auto; left: 0; transform: none; }
.activity-heatmap-popover-below-end { right: 0; left: auto; transform: none; }
/* Bridge the gap so the pointer can reach the record link without closing the popover. */
.activity-heatmap-popover::before { content: ''; position: absolute; right: 0; bottom: 100%; left: 0; height: 0.5rem; }
.activity-heatmap-popover-above-start::before,
.activity-heatmap-popover-above-center::before,
.activity-heatmap-popover-above-end::before { top: 100%; bottom: auto; }
.activity-heatmap-popover-date { margin-bottom: 0.45rem; font-size: 0.75rem; font-weight: 600; }
.activity-heatmap-popover dl { display: grid; gap: 0.25rem; margin: 0 0 0.55rem; font-size: 0.6875rem; }
.activity-heatmap-popover dl div { display: flex; justify-content: space-between; gap: 0.5rem; }
.activity-heatmap-popover dt { color: var(--p-color-text-secondary); }
.activity-heatmap-popover dd { margin: 0; font-variant-numeric: tabular-nums; }
.activity-heatmap-link { display: inline-flex; align-items: center; min-height: var(--p-size-touch-target); }
.activity-heatmap-legend { display: flex; align-items: center; justify-content: flex-end; gap: var(--p-space-4); padding-top: var(--p-space-8); color: var(--p-color-text-secondary); font: var(--p-type-caption); }
.activity-daily { display: none; }
@media (max-width: 1279px) {
  .activity-heatmap-header { flex-direction: column; }
  .activity-heatmap-header .p-segment { width: 100%; }
  .activity-heatmap-track { margin: 0; }
  .activity-heatmap-scroll { overflow-x: auto; overflow-y: hidden; }
  .activity-heatmap-popover { display: none; }
  .activity-daily { display: grid; gap: var(--p-space-12); margin-top: var(--p-space-16); }
  .activity-daily input { color-scheme: normal; min-height: var(--p-size-touch-target); padding-inline: var(--p-space-12); border: 1px solid var(--p-color-border-control); border-radius: var(--p-radius-control); background: var(--p-color-surface); color: var(--p-color-text); font: var(--p-type-body-large); width: 100%; min-width: 0; }
  .activity-daily dl { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: var(--p-space-8) var(--p-space-20); font: var(--p-type-label); }
  .activity-daily dt { color: var(--p-color-text-secondary); }
  .activity-daily dd { font-variant-numeric: tabular-nums; }
}
</style>
