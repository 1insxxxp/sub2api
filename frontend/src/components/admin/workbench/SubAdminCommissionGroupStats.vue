<template>
  <section class="commission-groups min-w-0 pt-5" :aria-label="t('adminWorkbench.commission.groupStats')">
    <header class="group-overview-heading">
      <h3 data-test="commission-group-overview-title">{{ t('adminWorkbench.commission.groupStats') }}</h3>
    </header>
    <p v-if="loading" class="py-10 text-center text-sm text-gray-500 dark:text-dark-400" role="status">{{ t('common.loading') }}</p>
    <p v-else-if="error" class="py-6 text-center text-sm text-gray-500 dark:text-dark-400" role="status">{{ t('adminWorkbench.commission.groupsUnavailable') }}</p>
    <p v-else-if="groups.length === 0" data-test="commission-groups-empty" class="py-10 text-center text-sm text-gray-500 dark:text-dark-400">{{ t('adminWorkbench.commission.groupsEmpty') }}</p>
    <template v-else>
      <div data-test="commission-group-chart-grid" class="group-chart-grid">
        <article v-for="group in panels" :key="group.group_id" class="group-chart-panel" :class="{ selected: selectedGroupId === group.group_id }">
          <button
            type="button" class="group-heading" :data-rank="group.rank"
            :data-test="`commission-group-${group.group_id}`" :aria-pressed="selectedGroupId === group.group_id"
            :title="`${t('adminWorkbench.commission.viewGroup')} ${group.group_name}`"
            @click="emit('select-group', group.group_id)"
          >
            <span class="group-heading-line">
              <span class="group-rank" aria-hidden="true">{{ String(group.rank).padStart(2, '0') }}</span>
              <strong>{{ group.group_name }}</strong>
              <Icon name="chevronRight" size="sm" />
            </span>
            <span class="group-readings">
              <span class="primary-reading">
                <small>{{ metricLabel }}</small>
                <b>{{ formatCurrency(metric === 'actual' ? group.actual : group.commission) }}</b>
              </span>
              <span>
                <small>{{ t('adminWorkbench.commission.earningsShare') }}</small>
                <b>{{ share(group.commission) }}</b>
              </span>
            </span>
          </button>
          <div class="group-chart">
            <Line :data="group.chart" :options="chartOptions" :aria-label="`${group.group_name}, ${metricLabel}`" />
          </div>
          <div class="group-footer">
            <span>{{ t(metric === 'actual' ? 'adminWorkbench.commission.commissionAmount' : 'adminWorkbench.commission.actualCost') }}</span>
            <strong>{{ formatCurrency(metric === 'actual' ? group.commission : group.actual) }}</strong>
          </div>
        </article>
      </div>
    </template>
  </section>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { CategoryScale, Chart as ChartJS, Filler, LinearScale, LineElement, PointElement, Tooltip, type ChartOptions } from 'chart.js'
import { Line } from 'vue-chartjs'
import { useMutationObserver } from '@vueuse/core'
import type { SubAdminCommissionMonthlyGroup } from '@/api/admin'
import Icon from '@/components/icons/Icon.vue'
import { trendPalette } from './commissionTrendPalette'

ChartJS.register(CategoryScale, LinearScale, LineElement, PointElement, Filler, Tooltip)

const props = withDefaults(defineProps<{
  groups: SubAdminCommissionMonthlyGroup[]
  month: string
  endDate: string
  totalCommission: number
  metric?: 'commission' | 'actual'
  selectedGroupId?: number | null
  loading?: boolean
  error?: string
}>(), { metric: 'commission', selectedGroupId: null, loading: false, error: '' })
const emit = defineEmits<{ (event: 'select-group', groupId: number): void }>()
const { t } = useI18n()
const metricLabel = computed(() => t(`adminWorkbench.commission.${props.metric === 'actual' ? 'actualCost' : 'commissionAmount'}`))
const sortedGroups = computed(() => props.groups.map(group => ({
  ...group,
  actual: group.days.reduce((sum, day) => sum + day.actual_cost, 0),
  commission: group.days.reduce((sum, day) => sum + day.commission_amount, 0)
})).sort((left, right) => right.commission - left.commission || left.group_id - right.group_id))
function formatCurrency(value: number) { return `$${value.toFixed(2)}` }
function share(value: number) { return `${(props.totalCommission > 0 ? value / props.totalCommission * 100 : 0).toFixed(1)}%` }
const themeRoot = typeof document !== 'undefined' ? document.documentElement : null
const dark = ref(themeRoot?.classList.contains('dark') ?? false)
useMutationObserver(themeRoot, () => { dark.value = themeRoot?.classList.contains('dark') ?? false }, {
  attributes: true, attributeFilter: ['class']
})
const palette = computed(() => trendPalette(props.metric, dark.value))
const dates = computed(() => {
  const count = props.endDate.startsWith(`${props.month}-`) ? Number(props.endDate.slice(8, 10)) : 0
  return Array.from({ length: count }, (_, index) => `${props.month}-${String(index + 1).padStart(2, '0')}`)
})
const panels = computed(() => {
  const labels = dates.value.map(date => date.slice(5))
  return sortedGroups.value.map((group, index) => {
    const byDate = new Map(group.days.map(day => [day.date, props.metric === 'actual' ? day.actual_cost : day.commission_amount]))
    return {
      ...group,
      rank: index + 1,
      chart: {
        labels,
        datasets: [{
          label: metricLabel.value,
          data: dates.value.map(date => byDate.get(date) ?? 0),
          borderColor: palette.value.line, backgroundColor: palette.value.fill,
          borderWidth: 2, fill: true, pointRadius: labels.length === 1 ? 2 : 0, pointHoverRadius: 3
        }]
      }
    }
  })
})
const chartOptions = computed<ChartOptions<'line'>>(() => {
  const ticks = { color: palette.value.text, font: { size: 10 }, maxRotation: 0 }
  return {
    responsive: true, maintainAspectRatio: false, animation: false,
    interaction: { mode: 'index', intersect: false },
    scales: {
      x: { grid: { display: false }, border: { display: false }, ticks: { ...ticks, maxTicksLimit: 4 } },
      y: { beginAtZero: true, grid: { color: palette.value.grid, drawTicks: false }, border: { display: false },
        ticks: { ...ticks, maxTicksLimit: 4, padding: 4 } }
    },
    plugins: {
      legend: { display: false },
      tooltip: {
        displayColors: false,
        callbacks: {
          title: items => dates.value[items[0]?.dataIndex] ?? '',
          label: item => `${metricLabel.value} ${formatCurrency(item.parsed.y ?? 0)}`
        }
      }
    }
  }
})
</script>

<style scoped>
.commission-groups { container-type: inline-size; }
.group-overview-heading { display: flex; align-items: center; justify-content: space-between; margin-bottom: .7rem; }
.group-overview-heading h3 { border-inline-start: 2px solid var(--metric); padding-inline-start: .65rem; font-size: .94rem; font-weight: 650; }
.group-chart-grid { display: grid; grid-template-columns: minmax(0, 1fr); gap: .85rem; }
@container (min-width: 550px) { .group-chart-grid { grid-template-columns: repeat(2, minmax(0, 1fr)); } }
@container (min-width: 865px) { .group-chart-grid { grid-template-columns: repeat(3, minmax(0, 1fr)); } }
.group-chart-panel {
  min-width: 0;
  display: flex;
  flex-direction: column;
  border: 1px solid var(--monitor-rule);
  border-radius: 6px;
  background: var(--monitor-surface);
}
.group-chart-panel.selected { border-color: var(--metric); box-shadow: inset 0 0 0 1px color-mix(in srgb, var(--metric) 45%, transparent); }
.group-heading { text-align: start; padding: .8rem 1rem .4rem; width: 100%; }
.group-heading:hover, .group-heading:focus-visible { background: var(--workspace-hover); }
.group-heading:focus-visible { outline: 2px solid var(--workspace-focus); outline-offset: -2px; }
.group-heading-line { display: grid; grid-template-columns: 2rem minmax(0, 1fr) auto; align-items: center; gap: .55rem; }
.group-rank { color: var(--metric); font: 600 .76rem var(--mono); font-variant-numeric: tabular-nums; }
.group-heading-line strong { font-size: .9rem; overflow-wrap: anywhere; }
.group-heading-line svg { align-self: center; margin-inline-start: auto; flex: none; color: var(--workspace-muted); }
.group-readings { display: flex; flex-wrap: wrap; justify-content: space-between; align-items: end; gap: .4rem 1rem; margin-top: .8rem; }
.group-readings small, .group-footer { display: block; color: var(--workspace-muted); font-size: .7rem; }
.group-readings b { display: block; margin-top: .2rem; font: 500 .9rem var(--mono); }
.group-readings .primary-reading b { font-size: 1.4rem; color: var(--metric); overflow-wrap: anywhere; }
.group-chart { position: relative; height: 112px; margin: auto .8rem .55rem; }
.group-footer { display: flex; flex-wrap: wrap; justify-content: space-between; gap: .25rem; border-top: 1px solid var(--workspace-divider); padding: .45rem 1rem; }
.group-footer strong { color: var(--workspace-ink); font: 500 .75rem var(--mono); overflow-wrap: anywhere; }
@media (prefers-reduced-motion: no-preference) {
  .group-chart-panel { transition: border-color 140ms ease, box-shadow 140ms ease; }
}
</style>
