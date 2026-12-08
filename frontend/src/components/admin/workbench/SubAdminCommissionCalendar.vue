<template>
  <section
    ref="overview"
    data-test="sub-admin-commission-calendar"
    class="revenue-console min-w-0"
    :class="{ 'is-actual': metric === 'actual' }"
  >
    <header class="revenue-toolbar">
      <div class="revenue-title">
        <h2>{{ t('adminWorkbench.commission.overview') }}</h2>
        <button v-if="selectedGroup" type="button" data-test="commission-all-groups" class="scope-toggle" :title="t('adminWorkbench.commission.backToAllGroups')" :aria-label="t('adminWorkbench.commission.backToAllGroups')" @click="selectGroup(null)">
          {{ selectedGroup.group_name }} <Icon name="x" size="xs" />
        </button>
        <span v-else class="scope-label">{{ t('adminWorkbench.commission.allGroups') }}</span>
      </div>
      <div class="revenue-tools">
        <div ref="calendarControl" class="calendar-control" @keydown.esc.stop.prevent="closeCalendar" @focusout="handleCalendarFocusOut">
          <button ref="calendarToggle" type="button" data-test="commission-calendar-toggle" class="calendar-toggle" :aria-label="t('adminWorkbench.commission.earningsCalendar')" :title="t('adminWorkbench.commission.earningsCalendar')" :aria-expanded="calendarOpen" :aria-controls="calendarId" @click="calendarOpen = !calendarOpen">
            <Icon name="calendar" size="sm" />
          </button>
          <section v-show="calendarOpen" :id="calendarId" data-test="commission-calendar-popover" class="date-popover" :aria-label="t('adminWorkbench.commission.earningsCalendar')">
            <header class="rail-heading">
              <h3>{{ t(metric === 'actual' ? 'adminWorkbench.commission.calendar' : 'adminWorkbench.commission.earningsCalendar') }}</h3>
              <span>{{ month }}</span>
            </header>
            <div v-if="loading" class="rail-message" role="status">{{ t('common.loading') }}</div>
            <div v-else-if="errorMessage" class="rail-message text-red-600 dark:text-red-300" role="alert">{{ errorMessage }}</div>
            <template v-else>
              <div class="calendar-week grid grid-cols-7" aria-hidden="true">
                <span v-for="day in weekdays" :key="day">{{ day }}</span>
              </div>
              <div data-test="commission-calendar-grid" class="date-grid grid grid-cols-7" @pointerleave="hoveredDate = ''">
                <template v-for="cell in calendarCells" :key="cell.key">
                  <span v-if="!cell.date" aria-hidden="true" />
                  <button
                    v-else type="button" class="calendar-cell"
                    :data-test="`commission-calendar-day-${cell.date}`"
                    :data-level="intensity(cell.day)" :data-inspected="cell.date === inspectedDay?.date"
                    :aria-label="calendarCellAriaLabel(cell)" :title="calendarCellAriaLabel(cell)"
                    :aria-pressed="cell.selectable ? cell.date === selectedMobileDate : undefined"
                    :disabled="!cell.selectable" @click="selectDay(cell.date)"
                    @pointerenter="hoveredDate = $event.pointerType !== 'touch' && cell.selectable ? cell.date : ''"
                    @focus="focusedDate = cell.date" @blur="focusedDate = ''"
                  >{{ cell.label }}</button>
                </template>
              </div>
              <div v-if="inspectedDay" class="day-snapshot">
                <time :datetime="inspectedDay.date">{{ inspectedDay.date }}</time>
                <dl>
                  <div><dt>{{ t('adminWorkbench.commission.commissionAmount') }}</dt><dd>{{ formatCurrency(inspectedDay.commission_amount) }}</dd></div>
                  <div><dt>{{ t('adminWorkbench.commission.actualCost') }}</dt><dd>{{ formatCurrency(inspectedDay.actual_cost) }}</dd></div>
                </dl>
              </div>
              <p v-else class="rail-message">{{ t('adminWorkbench.commission.emptyGrants') }}</p>
            </template>
          </section>
        </div>
        <slot name="actions" />
      </div>
    </header>

    <div data-test="commission-trend-band" class="trend-band">
        <div data-test="commission-calendar-month-summary" class="month-instruments month-instruments--compact" role="group" :aria-label="t('adminWorkbench.commission.chartMetric')">
          <button
            v-for="option in metricOptions" :key="option.value" type="button"
            :data-test="`commission-metric-${option.value}`" :aria-pressed="metric === option.value"
            class="month-instrument" :class="option.value" @click="metric = option.value"
          >
            <span class="instrument-label"><i aria-hidden="true" />{{ option.label }}</span>
            <strong :aria-busy="loading">{{ loading || errorMessage ? '—' : formatCurrency(option.value === 'commission' ? monthCommissionTotal : monthActualTotal) }}</strong>
          </button>
        </div>
        <SubAdminCommissionTrendChart
          :days="days" :loading="loading" :metric="metric" :selected-date="selectedMobileDate"
          :preview-date="previewDate" @inspect="chartDate = $event"
        />
    </div>
    <p v-if="errorMessage" class="report-error" role="alert">{{ errorMessage }}</p>

    <SubAdminCommissionGroupStats
      :groups="groups" :total-commission="allMonthCommissionTotal"
      :metric="metric" :selected-group-id="selectedGroupId" :loading="loading" :error="errorMessage" @select-group="selectGroup"
    />
  </section>
</template>
<script setup lang="ts">
import { computed, ref, useId, watch } from 'vue'
import { onClickOutside } from '@vueuse/core'
import { useI18n } from 'vue-i18n'
import { adminAPI } from '@/api/admin'
import { extractApiErrorMessage } from '@/utils/apiError'
import type { SubAdminCommissionCalendarDay, SubAdminCommissionMonthlyGroup } from '@/api/admin'
import SubAdminCommissionTrendChart from './SubAdminCommissionTrendChart.vue'
import SubAdminCommissionGroupStats from './SubAdminCommissionGroupStats.vue'
import Icon from '@/components/icons/Icon.vue'

const props = withDefaults(defineProps<{ refreshKey?: number }>(), { refreshKey: 0 })

const emit = defineEmits<{
  (event: 'select-day', date: string, day: SubAdminCommissionCalendarDay, groupId: number | null): void
  (event: 'scope-change'): void
}>()

const { t } = useI18n()

const overview = ref<HTMLElement | null>(null)
const calendarControl = ref<HTMLElement | null>(null)
const calendarToggle = ref<HTMLButtonElement | null>(null)
const calendarOpen = ref(false)
const calendarId = `revenue-calendar-${useId()}`
onClickOutside(calendarControl, () => { calendarOpen.value = false })
function closeCalendar() {
  calendarOpen.value = false
  calendarToggle.value?.focus()
}
function handleCalendarFocusOut(event: FocusEvent) {
  if (event.relatedTarget instanceof Node && !calendarControl.value?.contains(event.relatedTarget)) {
    calendarOpen.value = false
  }
}
const month = ref(formatLocalMonth(new Date()))
const allDays = ref<SubAdminCommissionCalendarDay[]>([])
const groups = ref<SubAdminCommissionMonthlyGroup[]>([])
const selectedGroupId = ref<number | null>(null)
const selectedGroup = computed(() => groups.value.find(group => group.group_id === selectedGroupId.value))
const days = computed(() => selectedGroup.value?.days ?? allDays.value)
const metric = ref<'commission' | 'actual'>('commission')
const metricOptions = computed(() => [
  { value: 'commission' as const, label: t('adminWorkbench.commission.commissionAmount') },
  { value: 'actual' as const, label: t('adminWorkbench.commission.actualCost') }
])
const loading = ref(false)
const errorMessage = ref('')
const selectedMobileDate = ref('')
let calendarRequestId = 0

const weekdays = ['日', '一', '二', '三', '四', '五', '六']

function formatLocalMonth(value: Date) {
  return `${value.getFullYear()}-${String(value.getMonth() + 1).padStart(2, '0')}`
}

const dayByDate = computed(() => {
  const map = new Map<string, SubAdminCommissionCalendarDay>()
  for (const day of days.value) {
    map.set(day.date, day)
  }
  return map
})

const monthActualTotal = computed(() =>
  days.value.reduce((sum, day) => sum + day.actual_cost, 0)
)
const allMonthCommissionTotal = computed(() =>
  allDays.value.reduce((sum, day) => sum + day.commission_amount, 0)
)
const monthCommissionTotal = computed(() =>
  days.value.reduce((sum, day) => sum + day.commission_amount, 0)
)

const visibleDayRows = computed(() =>
  [...days.value]
    .filter((day) => day.enabled || day.actual_cost > 0 || day.commission_amount > 0)
    .sort((a, b) => a.date.localeCompare(b.date))
)

function formatCurrency(value: number) {
  return `$${value.toFixed(2)}`
}

const hoveredDate = ref('')
const focusedDate = ref('')
const chartDate = ref('')
const previewDate = computed(() => hoveredDate.value || focusedDate.value)
watch(calendarOpen, open => {
  if (!open) {
    hoveredDate.value = ''
    focusedDate.value = ''
  }
})
const inspectedDay = computed(() =>
  dayByDate.value.get(chartDate.value || previewDate.value || selectedMobileDate.value) ?? visibleDayRows.value.at(-1)
)
const metricValue = (day: SubAdminCommissionCalendarDay) => metric.value === 'actual' ? day.actual_cost : day.commission_amount
const peak = computed(() => days.value.reduce((max, day) => Math.max(max, Math.abs(metricValue(day))), 0))

function intensity(day?: SubAdminCommissionCalendarDay) {
  if (!day || !peak.value) return 0
  return Math.ceil(4 * Math.abs(metricValue(day)) / peak.value)
}

watch(days, () => {
  hoveredDate.value = ''
  focusedDate.value = ''
  chartDate.value = ''
})
function calendarCellAriaLabel(cell: { date: string; day?: SubAdminCommissionCalendarDay }) {
  if (!cell.date) {
    return undefined
  }
  if (!cell.day) {
    return cell.date
  }
  return [
    cell.date,
    `${t('adminWorkbench.commission.actualCost')} ${formatCurrency(cell.day.actual_cost)}`,
    `${t('adminWorkbench.commission.commissionAmount')} ${formatCurrency(cell.day.commission_amount)}`
  ].join(', ')
}

const calendarCells = computed(() => {
  const [year, monthIndex] = month.value.split('-').map(Number)
  if (!year || !monthIndex) {
    return []
  }
  const first = new Date(year, monthIndex - 1, 1)
  const count = new Date(year, monthIndex, 0).getDate()
  const cells: Array<{
    key: string
    date: string
    label: string
    day?: SubAdminCommissionCalendarDay
    selectable: boolean
  }> = []
  for (let i = 0; i < first.getDay(); i += 1) {
    cells.push({ key: `blank-${i}`, date: '', label: '', selectable: false })
  }
  for (let date = 1; date <= count; date += 1) {
    const value = `${year}-${String(monthIndex).padStart(2, '0')}-${String(date).padStart(2, '0')}`
    const day = dayByDate.value.get(value)
    cells.push({
      key: value,
      date: value,
      label: String(date),
      day,
      selectable: Boolean(day && (day.enabled || day.actual_cost > 0 || day.commission_amount > 0))
    })
  }
  return cells
})


function selectDay(date: string) {
  const day = dayByDate.value.get(date)
  if (!day) {
    return
  }
  selectedMobileDate.value = date
  if (calendarOpen.value) closeCalendar()
  emit('select-day', date, day, selectedGroupId.value)
}

function selectGroup(groupId: number | null) {
  if (groupId === selectedGroupId.value) return
  selectedGroupId.value = groupId
  selectedMobileDate.value = ''
  calendarOpen.value = false
  emit('scope-change')
  if (groupId !== null && typeof overview.value?.scrollIntoView === 'function') {
    const reduceMotion = window.matchMedia?.('(prefers-reduced-motion: reduce)').matches ?? false
    overview.value.scrollIntoView({ block: 'start', behavior: reduceMotion ? 'auto' : 'smooth' })
  }
}

async function fetchCalendar() {
  const requestId = ++calendarRequestId
  const requestedMonth = month.value
  loading.value = true
  errorMessage.value = ''
  // Clear the previous month's data immediately so totals, chart, and calendar
  // cells cannot briefly show stale values while the new month is loading (or
  // after its request fails).
  allDays.value = []
  groups.value = []
  selectedGroupId.value = null
  selectedMobileDate.value = ''
  emit('scope-change')
  try {
    const report = await adminAPI.subAdminCommission.getWorkbenchMonthlyReport({ month: requestedMonth })
    if (requestId === calendarRequestId && month.value === requestedMonth) {
      allDays.value = report.days
      groups.value = report.groups
    }
  } catch (error: any) {
    if (requestId === calendarRequestId && month.value === requestedMonth) {
      errorMessage.value = extractApiErrorMessage(error, t('adminWorkbench.commission.loadFailed'))
    }
  } finally {
    if (requestId === calendarRequestId) {
      loading.value = false
    }
  }
}

watch([month, () => props.refreshKey], () => {
  void fetchCalendar()
}, { immediate: true })

watch(visibleDayRows, (rows) => {
  if (rows.length === 0) {
    selectedMobileDate.value = ''
    return
  }
  if (!rows.some((day) => day.date === selectedMobileDate.value)) {
    selectedMobileDate.value = ''
  }
}, { immediate: true })
</script>

<style scoped>
.revenue-console {
  --earnings: #087f7b;
  --consumption: #a66520;
  --monitor-surface: #fff;
  --monitor-rule: #d5e5e4;
  --chart-stage: #f2f6f4;
  --chart-grid: rgb(14 90 78 / 5%);
  --metric: var(--earnings);
  --mono: ui-monospace, SFMono-Regular, Consolas, monospace;
  container-type: inline-size;
  scroll-margin-top: 5rem;
  color: var(--workspace-ink);
}
.dark .revenue-console { --earnings: #4ddbd1; --consumption: #deb675; --monitor-surface: #1e2426; --monitor-rule: #354345; --chart-stage: #141d1c; --chart-grid: rgb(170 209 196 / 6%); }
.revenue-console.is-actual { --metric: var(--consumption); }
.revenue-toolbar, .revenue-tools, .revenue-title, .scope-toggle, .rail-heading {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: .65rem;
}
.revenue-toolbar { justify-content: space-between; padding: .25rem 0 1rem; }
.revenue-title { gap: .75rem; min-width: 0; }
.revenue-title h2 { font-size: 1.3rem; font-weight: 650; }
.scope-label, .scope-toggle { border-left: 1px solid var(--workspace-rule); padding-left: .75rem; font-size: .76rem; color: var(--workspace-muted); overflow-wrap: anywhere; }
.scope-toggle { color: var(--consumption); min-height: 32px; }
.revenue-tools :deep(.btn) { min-height: 40px; }
.trend-band { min-width: 0; padding: 0 1.25rem .55rem; border: 1px solid var(--monitor-rule); border-radius: 6px; background: var(--monitor-surface); }
.month-instruments { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); border-bottom: 1px solid var(--workspace-divider); }
.month-instrument { position: relative; display: flex; min-width: 0; width: 100%; align-items: center; justify-content: space-between; gap: .75rem; text-align: start; padding: .65rem .85rem; color: var(--workspace-muted); }
.month-instrument + .month-instrument { border-inline-start: 1px solid var(--workspace-divider); }
.month-instrument.commission { --series: var(--earnings); }
.month-instrument.actual { --series: var(--consumption); }
.month-instrument[aria-pressed=true] { color: var(--workspace-ink); }
.month-instrument[aria-pressed=true]::after { content: ''; position: absolute; inset: auto 0 -1px; height: 2px; background: var(--series); }
.instrument-label { display: flex; min-width: 0; align-items: center; gap: .45rem; font-size: .75rem; }
.instrument-label i { width: .5rem; height: .5rem; border: 1.5px solid var(--series); border-radius: 50%; }
[aria-pressed=true] .instrument-label i { background: var(--series); }
.month-instrument strong { display: block; flex: none; font: 550 1.25rem/1.2 var(--mono); font-variant-numeric: tabular-nums; overflow-wrap: anywhere; }
.month-instrument[aria-pressed=true] strong { color: var(--series); }
.calendar-control { position: relative; }
.calendar-toggle { display: flex; width: 40px; height: 40px; align-items: center; justify-content: center; border: 1px solid var(--workspace-rule); border-radius: 6px; color: var(--workspace-muted); background: var(--workspace-control); }
.calendar-toggle:hover, .calendar-toggle[aria-expanded=true] { color: var(--earnings); border-color: var(--earnings); }
.date-popover { position: absolute; z-index: 20; top: calc(100% + .5rem); right: 0; width: min(348px, calc(100vw - 2rem)); padding: 1rem; background: var(--workspace-solid); border: 1px solid var(--workspace-rule); border-radius: 6px; box-shadow: 0 12px 32px rgb(0 0 0 / 14%); }
.rail-heading { justify-content: space-between; margin-bottom: 1rem; }
.rail-heading h3 { font-size: .9rem; font-weight: 650; }
.rail-heading span { font: .75rem var(--mono); color: var(--workspace-muted); }
.calendar-week, .date-grid { gap: 3px; text-align: center; }
.calendar-week { margin-bottom: .45rem; color: var(--workspace-muted); font-size: .68rem; }
.calendar-cell { border-radius: 4px; min-width: 0; height: 34px; font: 500 .76rem var(--mono); background: color-mix(in srgb, var(--metric) var(--heat, 0%), transparent); }
.calendar-cell[data-level="1"] { --heat: 7%; }
.calendar-cell[data-level="2"] { --heat: 14%; }
.calendar-cell[data-level="3"] { --heat: 23%; }
.calendar-cell[data-level="4"] { --heat: 33%; }
.calendar-cell[data-inspected=true] { box-shadow: inset 0 0 0 1.5px var(--metric); }
.calendar-cell:disabled { color: var(--workspace-muted); opacity: .6; }
.revenue-console button:focus-visible { outline: 2px solid var(--workspace-focus); outline-offset: 1px; }
.day-snapshot { border-top: 1px solid var(--workspace-rule); margin-top: 1rem; padding-top: .75rem; }
.day-snapshot time { font: .74rem var(--mono); }
.day-snapshot dl { margin-top: .4rem; display: grid; grid-template-columns: repeat(2,minmax(0,1fr)); gap: .5rem; }
.day-snapshot dt { font-size: .7rem; color: var(--workspace-muted); }
.day-snapshot dd { font: 550 .9rem var(--mono); margin-top: .15rem; overflow-wrap: anywhere; }
.rail-message { padding-block: 1.5rem; font-size: .8rem; }
.report-error { padding-block: 1rem; color: #b91c1c; font-size: .8rem; }
.dark .report-error { color: #fca5a5; }
@container (max-width: 520px) {
  .trend-band { padding-inline: .55rem; }
  .month-instrument { flex: 1; }
  .month-instrument { gap: .4rem; padding-inline: .55rem; }
  .instrument-label { gap: .3rem; font-size: .66rem; }
  .month-instrument strong { font-size: clamp(.82rem, 4.2vw, 1.05rem); }
  .calendar-cell { height: 44px; }
  .revenue-tools { position: relative; gap: .375rem; width: 100%; }
  .calendar-control { position: static; }
  .calendar-toggle { width: 44px; height: 44px; }
  .date-popover { left: 0; right: auto; max-width: 100%; }
  .revenue-tools :deep(.btn) { min-height: 44px; }
}
</style>
