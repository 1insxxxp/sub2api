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
        <PButton v-if="selectedGroup" data-test="commission-all-groups" class="scope-toggle" variant="ghost" size="compact"
          :title="t('adminWorkbench.commission.backToAllGroups')" :aria-label="selectedGroup.group_name + ' · ' + t('adminWorkbench.commission.backToAllGroups')" @click="selectGroup(null)">
          {{ selectedGroup.group_name }} <PIcon name="x" size="small" />
        </PButton>
        <span v-else class="scope-label">{{ t('adminWorkbench.commission.allGroups') }}</span>
      </div>
      <div class="revenue-tools">
        <div ref="calendarControl" class="calendar-control" @keydown.esc.stop.prevent="closeCalendar" @focusout="handleCalendarFocusOut">
          <PButton data-test="commission-calendar-toggle" :aria-label="calendarLabel + ' ' + month" :title="calendarLabel"
            :aria-expanded="calendarOpen" :aria-controls="calendarId" @click="calendarOpen = !calendarOpen">
            <PIcon name="calendar" size="small" />{{ month }}
          </PButton>
          <section v-show="calendarOpen" :id="calendarId" data-test="commission-calendar-popover" class="date-popover" :aria-label="calendarLabel">
            <header class="rail-heading">
              <h3>{{ calendarLabel }}</h3>
              <span>{{ month }}</span>
            </header>
            <div v-if="loading" class="rail-message" role="status">{{ t('common.loading') }}</div>
            <PInlineAlert v-else-if="errorMessage" tone="danger" urgent>{{ errorMessage }}</PInlineAlert>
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
            <span class="instrument-label">{{ option.label }}</span>
            <strong :aria-busy="loading">{{ loading || errorMessage ? '—' : formatCurrency(option.value === 'commission' ? monthCommissionTotal : monthActualTotal) }}</strong>
          </button>
        </div>
        <SubAdminCommissionTrendChart
          :days="days" :loading="loading" :metric="metric" :selected-date="selectedMobileDate"
          :preview-date="previewDate" @inspect="chartDate = $event"
        />
    </div>
    <PInlineAlert v-if="errorMessage" tone="danger" urgent>
      {{ errorMessage }}
      <template #actions><PButton @click="fetchCalendar">{{ t('common.refresh') }}</PButton></template>
    </PInlineAlert>

    <SubAdminCommissionGroupStats
      :groups="groups" :total-commission="allMonthCommissionTotal"
      :metric="metric" :selected-group-id="selectedGroupId" :loading="loading" :error="errorMessage" @select-group="selectGroup"
    />
  </section>
</template>
<script setup lang="ts">
import { computed, nextTick, ref, useId, watch } from 'vue'
import { onClickOutside } from '@vueuse/core'
import { useI18n } from 'vue-i18n'
import { adminAPI } from '@/api/admin'
import { extractApiErrorMessage } from '@/utils/apiError'
import type { SubAdminCommissionCalendarDay, SubAdminCommissionMonthlyGroup } from '@/api/admin'
import SubAdminCommissionTrendChart from './SubAdminCommissionTrendChart.vue'
import SubAdminCommissionGroupStats from './SubAdminCommissionGroupStats.vue'
import { PButton, PIcon, PInlineAlert } from '@/components/passion'

const props = withDefaults(defineProps<{ refreshKey?: number }>(), { refreshKey: 0 })

const emit = defineEmits<{
  (event: 'select-day', date: string, day: SubAdminCommissionCalendarDay, groupId: number | null): void
  (event: 'scope-change'): void
}>()

const { t, locale } = useI18n()

const overview = ref<HTMLElement | null>(null)
const calendarControl = ref<HTMLElement | null>(null)
const calendarOpen = ref(false)
const calendarId = `revenue-calendar-${useId()}`
onClickOutside(calendarControl, () => { calendarOpen.value = false })
function closeCalendar() {
  calendarOpen.value = false
  calendarControl.value?.querySelector('button')?.focus()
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

const calendarLabel = computed(() => t(metric.value === 'actual' ? 'adminWorkbench.commission.calendar' : 'adminWorkbench.commission.earningsCalendar'))
const weekdays = computed(() => locale?.value === 'en' ? ['Sun', 'Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat'] : ['日', '一', '二', '三', '四', '五', '六'])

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

async function selectGroup(groupId: number | null) {
  if (groupId === selectedGroupId.value) return
  selectedGroupId.value = groupId
  selectedMobileDate.value = ''
  calendarOpen.value = false
  emit('scope-change')
  // A longer group name can change the toolbar height and trigger scroll anchoring.
  await nextTick()
  if (groupId !== selectedGroupId.value) return
  if (groupId !== null && typeof overview.value?.scrollIntoView === 'function') {
    const reduceMotion = window.matchMedia?.('(prefers-reduced-motion: reduce)').matches ?? false
    overview.value.scrollIntoView({ block: 'start', behavior: reduceMotion ? 'instant' : 'smooth' })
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
  --metric: var(--p-color-chart1);
  container-type: inline-size;
  scroll-margin-top: calc(var(--p-size-header) + var(--p-space-16));
  color: var(--p-color-text);
  font-variant-numeric: tabular-nums;
}
.revenue-console.is-actual { --metric: var(--p-color-chart3); }
.revenue-toolbar, .revenue-tools, .revenue-title, .rail-heading { display: flex; align-items: center; gap: var(--p-space-12); }
.revenue-toolbar { position: relative; justify-content: space-between; margin-bottom: var(--p-space-16); }
.revenue-title { min-width: 0; flex-wrap: wrap; gap: var(--p-space-8); }
.revenue-tools { flex: none; }
.scope-label { color: var(--p-color-text-secondary); font: var(--p-type-label); }
.scope-toggle { color: var(--p-color-brand); max-width: 100%; }
.scope-toggle :deep(.p-button-content) { white-space: normal; text-align: start; overflow-wrap: anywhere; }
.month-instruments { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); border-block: 1px solid var(--p-color-border-subtle); }
.month-instrument { display: grid; min-width: 0; gap: var(--p-space-4); padding: var(--p-space-12) var(--p-space-16); text-align: start; }
.month-instrument + .month-instrument { border-inline-start: 1px solid var(--p-color-border-subtle); }
.month-instrument:hover { background: var(--p-color-hover); }
.month-instrument[aria-pressed=true] { background: var(--p-color-surface); box-shadow: inset 0 -2px var(--metric); }
.instrument-label { color: var(--p-color-text-secondary); font: var(--p-type-label); }
.month-instrument strong { font: var(--p-type-metric); overflow-wrap: anywhere; }
.month-instrument[aria-pressed=true] .instrument-label { color: var(--metric); }
.date-popover {
  position: absolute; z-index: 20; top: calc(100% + var(--p-space-8)); inset-inline-end: 0;
  width: min(360px, 100%); max-height: min(65dvh, 32rem); overflow-y: auto; overscroll-behavior: contain;
  padding: var(--p-space-12); background: var(--p-color-surface-raised); border: 1px solid var(--p-color-border-subtle);
  border-radius: var(--p-radius-surface); box-shadow: var(--p-color-shadow-popover);
}
.rail-heading { justify-content: space-between; margin-bottom: var(--p-space-12); font: var(--p-type-label); }
.rail-heading span, .calendar-week, .day-snapshot dt, .rail-message { color: var(--p-color-text-secondary); font: var(--p-type-caption); }
.calendar-week, .date-grid { gap: var(--p-space-2); text-align: center; }
.calendar-week { margin-bottom: var(--p-space-6); }
.calendar-cell { border-radius: var(--p-radius-small); min-width: 0; min-height: max(var(--p-target), 36px); font: var(--p-type-label); text-align: center; background: color-mix(in srgb, var(--metric) var(--heat, 0%), transparent); }
.calendar-cell[data-level="1"] { --heat: 7%; }
.calendar-cell[data-level="2"] { --heat: 13%; }
.calendar-cell[data-level="3"] { --heat: 20%; }
.calendar-cell[data-level="4"] { --heat: 28%; }
.calendar-cell[data-inspected=true] { font-weight: 600; text-decoration: underline; text-underline-offset: 2px; }
.calendar-cell:disabled { color: var(--p-color-text-secondary); }
.day-snapshot { border-top: 1px solid var(--p-color-border-subtle); margin-top: var(--p-space-12); padding-top: var(--p-space-12); }
.day-snapshot time { font: var(--p-type-label); }
.day-snapshot dl { margin-top: var(--p-space-6); display: grid; grid-template-columns: repeat(2,minmax(0,1fr)); gap: var(--p-space-8); }
.day-snapshot dd { font: var(--p-type-section); overflow-wrap: anywhere; }
.rail-message { padding-block: var(--p-space-16); }
@container (max-width: 520px) {
  .month-instrument { padding-inline: var(--p-space-8); }
  .month-instrument strong { font-size: 1.125rem; }
  .revenue-title { display: grid; gap: var(--p-space-2); }
}
</style>
