<template>
  <section class="commission-groups min-w-0 pt-5" :aria-labelledby="headingId">
    <div class="mb-3 flex min-w-0 flex-wrap items-center justify-between gap-3">
      <div class="min-w-0">
        <h3 :id="headingId" class="text-sm font-semibold text-gray-950 dark:text-white">
          {{ t('adminWorkbench.commission.groupStats') }}
          <span v-if="!loading && !error" class="ml-1 text-xs font-normal text-gray-500 dark:text-dark-400">{{ groups.length }}</span>
        </h3>
      </div>
      <input
        v-model="search"
        data-test="commission-groups-search"
        type="search"
        :aria-label="t('adminWorkbench.commission.searchGroups')"
        :placeholder="t('adminWorkbench.commission.searchGroups')"
        :disabled="loading || Boolean(error)"
        class="input min-h-11 w-full sm:w-64"
      />
    </div>

    <p v-if="loading" class="py-10 text-center text-sm text-gray-500 dark:text-dark-400" role="status">{{ t('common.loading') }}</p>
    <p v-else-if="error" class="py-6 text-center text-sm text-gray-500 dark:text-dark-400" role="status">{{ t('adminWorkbench.commission.groupsUnavailable') }}</p>
    <p v-else-if="groups.length === 0" data-test="commission-groups-empty" class="py-10 text-center text-sm text-gray-500 dark:text-dark-400">{{ t('adminWorkbench.commission.groupsEmpty') }}</p>
    <p v-else-if="filteredGroups.length === 0" data-test="commission-groups-no-match" class="py-10 text-center text-sm text-gray-500 dark:text-dark-400">{{ t('adminWorkbench.commission.groupsNoMatch') }}</p>
    <template v-else>
      <div data-test="commission-group-chart-grid" class="group-chart-grid">
        <article v-for="group in panels" :key="group.group_id" class="group-chart-panel" :class="{ selected: selectedGroupId === group.group_id }">
          <button
            type="button" class="group-heading"
            :data-test="`commission-group-${group.group_id}`" :aria-pressed="selectedGroupId === group.group_id"
            :title="`${t('adminWorkbench.commission.viewGroup')} ${group.group_name}`"
            @click="emit('select-group', group.group_id)"
          >
            <span class="group-heading-line">
              <strong>{{ group.group_name }}</strong>
              <small>#{{ group.group_id }}</small>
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
      <nav v-if="filteredGroups.length > pageSize" class="mt-3 flex items-center justify-end gap-2 text-xs text-gray-500 dark:text-dark-400" :aria-label="t('adminWorkbench.commission.groupsPagination')">
        <button type="button" data-test="commission-groups-prev" class="btn btn-secondary min-h-11 min-w-11 px-3" :disabled="page === 1" @click="page--">{{ t('adminWorkbench.commission.previousPage') }}</button>
        <span class="tabular-nums">{{ page }} / {{ totalPages }}</span>
        <button type="button" data-test="commission-groups-next" class="btn btn-secondary min-h-11 min-w-11 px-3" :disabled="page === totalPages" @click="page++">{{ t('adminWorkbench.commission.nextPage') }}</button>
      </nav>
    </template>
  </section>
</template>

<script setup lang="ts">
import { computed, ref, useId, watch } from 'vue'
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
const headingId = `commission-group-stats-${useId()}`
const search = ref('')
const page = ref(1)
const pageSize = 10
const metricLabel = computed(() => t(`adminWorkbench.commission.${props.metric === 'actual' ? 'actualCost' : 'commissionAmount'}`))
const sortedGroups = computed(() => props.groups.map(group => ({
  ...group,
  actual: group.days.reduce((sum, day) => sum + day.actual_cost, 0),
  commission: group.days.reduce((sum, day) => sum + day.commission_amount, 0)
})).sort((left, right) => right.commission - left.commission || left.group_id - right.group_id))
const filteredGroups = computed(() => {
  const keyword = search.value.trim().toLocaleLowerCase()
  return sortedGroups.value.filter(group => !keyword || group.group_name.toLocaleLowerCase().includes(keyword) || String(group.group_id).includes(keyword))
})
const totalPages = computed(() => Math.max(1, Math.ceil(filteredGroups.value.length / pageSize)))
const pagedGroups = computed(() => filteredGroups.value.slice((page.value - 1) * pageSize, page.value * pageSize))
watch([search, () => props.month, () => props.groups], () => { page.value = 1 })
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
  return pagedGroups.value.map(group => {
    const byDate = new Map(group.days.map(day => [day.date, props.metric === 'actual' ? day.actual_cost : day.commission_amount]))
    return {
      ...group,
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
.group-chart-panel.selected { border-color: var(--metric); }
.group-heading { text-align: start; padding: .8rem 1rem .4rem; width: 100%; }
.group-heading:hover, .group-heading:focus-visible { background: var(--workspace-hover); }
.group-heading:focus-visible { outline: 2px solid var(--workspace-focus); outline-offset: -2px; }
.group-heading-line { display: flex; align-items: baseline; gap: .5rem; }
.group-heading-line strong { font-size: .9rem; overflow-wrap: anywhere; }
.group-heading-line small { color: var(--workspace-muted); font: .68rem var(--mono); }
.group-heading-line svg { align-self: center; margin-inline-start: auto; flex: none; color: var(--workspace-muted); }
.group-readings { display: flex; flex-wrap: wrap; justify-content: space-between; align-items: end; gap: .4rem 1rem; margin-top: .8rem; }
.group-readings small, .group-footer { display: block; color: var(--workspace-muted); font-size: .7rem; }
.group-readings b { display: block; margin-top: .2rem; font: 500 .9rem var(--mono); }
.group-readings .primary-reading b { font-size: 1.4rem; color: var(--metric); overflow-wrap: anywhere; }
.group-chart { position: relative; height: 112px; margin: auto .8rem .55rem; }
.group-footer { display: flex; flex-wrap: wrap; justify-content: space-between; gap: .25rem; border-top: 1px solid var(--workspace-divider); padding: .45rem 1rem; }
.group-footer strong { color: var(--workspace-ink); font: 500 .75rem var(--mono); overflow-wrap: anywhere; }
</style>
