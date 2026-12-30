<template>
  <section class="dashboard-charts">
    <div class="chart-controls">
      <DateRangePicker :start-date="startDate" :end-date="endDate" @update:startDate="emit('update:startDate', $event)"
        @update:endDate="emit('update:endDate', $event)" @change="emit('dateRangeChange', $event)" />
      <PIconButton icon="refresh" :label="t('common.refresh')" :loading="loading" @click="emit('refresh')" />
      <PSegmentedControl :model-value="granularity" :label="t('dashboard.granularity')"
        :options="[{ value: 'day', label: t('dashboard.day') }, { value: 'hour', label: t('dashboard.hour') }]"
        @update:model-value="changeGranularity" />
    </div>
    <PErrorState v-if="error" :title="t('dashboard.unavailable')" :message="t('common.tryAgain')"
      retryable :retry-label="t('common.retry')" @retry="emit('retry')" />
    <div v-else class="chart-grid">
      <TokenUsageTrend :trend-data="trend" :loading="loading" detailed />
      <PChartFrame :title="t('dashboard.modelDistribution')" :loading="loading">
        <template #chart>
          <PSkeleton v-if="loading && !models.length" :lines="5" animated />
          <PEmptyState v-else-if="!models.length" compact :title="t('dashboard.noDataAvailable')" />
          <template v-else>
            <div v-if="segments.length" class="model-breakdown">
              <div class="model-chart" aria-hidden="true"><Doughnut :data="modelData" :options="doughnutOptions" /></div>
              <ul>
                <li v-for="(slice, index) in segments" :key="index">
                  <i :style="{ backgroundColor: colors[index] }" /><span :title="slice.name">{{ slice.name }}</span>
                  <strong>{{ formatTokens(slice.value) }}</strong>
                </li>
              </ul>
            </div>
            <PTable class="model-table" :caption="t('dashboard.modelDistribution')">
              <thead><tr>
                <th scope="col">{{ t('dashboard.model') }}</th>
                <th v-for="column in ['requests', 'tokens', 'actual', 'standard']" :key="column" scope="col" data-align="end">{{ t(`dashboard.${column}`) }}</th>
              </tr></thead>
              <tbody>
                <tr v-for="model in models" :key="model.model">
                  <th scope="row">{{ model.model }}</th>
                  <td data-align="end">{{ formatNumber(model.requests) }}</td>
                  <td data-align="end" :title="formatNumber(model.total_tokens)">{{ formatTokens(model.total_tokens) }}</td>
                  <td data-align="end">${{ formatCost(model.actual_cost) }}</td>
                  <td data-align="end">${{ formatCost(model.cost) }}</td>
                </tr>
              </tbody>
            </PTable>
          </template>
        </template>
      </PChartFrame>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { Doughnut } from 'vue-chartjs'
import { Chart as ChartJS, ArcElement, Tooltip, type ChartOptions } from 'chart.js'
import { PChartFrame, PEmptyState, PErrorState, PIconButton, PSegmentedControl, PSkeleton, PTable } from '@/components/passion'
import { usePassionColors } from '@/composables/usePassionAppearance'
import DateRangePicker from '@/components/common/DateRangePicker.vue'
import TokenUsageTrend from '@/components/charts/TokenUsageTrend.vue'
import type { TrendDataPoint, ModelStat } from '@/types'
import { formatCostFixed as formatCost, formatNumberLocaleString as formatNumber, formatTokensK as formatTokens } from '@/utils/format'

ChartJS.register(ArcElement, Tooltip)
const props = defineProps<{
  loading: boolean; error?: boolean; startDate: string; endDate: string
  granularity: 'day' | 'hour'; trend: TrendDataPoint[]; models: ModelStat[]
}>()
const emit = defineEmits(['update:startDate', 'update:endDate', 'update:granularity', 'dateRangeChange', 'granularityChange', 'refresh', 'retry'])
const { t } = useI18n()
const theme = usePassionColors()
const colors = computed(() => {
  const c = theme.value
  return [c.chart1, c.chart5, c.chart3, c.chart4, c.chart2, c.chart6]
})

function changeGranularity(value: string) {
  emit('update:granularity', value)
  emit('granularityChange')
}

// Keep the table exhaustive and in API order, even when the legend groups the long tail.
const segments = computed(() => {
  const ordered = props.models.filter(row => row.total_tokens > 0)
    .map(row => ({ name: row.model, value: row.total_tokens })).sort((a, b) => b.value - a.value)
  if (ordered.length <= colors.value.length) return ordered
  return [...ordered.slice(0, 5), { name: t('dashboard.otherModels'), value: ordered.slice(5).reduce((sum, row) => sum + row.value, 0) }]
})
const modelData = computed(() => ({
  labels: segments.value.map(row => row.name),
  datasets: [{ data: segments.value.map(row => row.value), backgroundColor: colors.value, borderColor: theme.value.surface }],
}))
const doughnutOptions: ChartOptions<'doughnut'> = {
  responsive: true, maintainAspectRatio: false, animation: false, cutout: '72%',
  plugins: { legend: { display: false }, tooltip: { callbacks: { label: context => `${context.label}: ${formatNumber(context.parsed)} tokens` } } },
}
</script>

<style scoped>
.dashboard-charts { container: charts / inline-size; min-width: 0; }
.chart-controls { display: flex; flex-wrap: wrap; align-items: center; gap: var(--p-space-8); margin-bottom: var(--p-space-20); }
.chart-controls > :first-child { min-width: 0; max-width: 100%; }
.chart-controls :deep(.date-picker-trigger) { background: var(--p-color-surface); border: 1px solid var(--p-color-border-control); border-radius: var(--p-radius-control); color: var(--p-color-text); min-height: var(--p-target); box-shadow: none; }
.chart-controls .p-segment { margin-inline-start: auto; }
.chart-grid { display: grid; grid-template-columns: minmax(0, 1.25fr) minmax(0, 1fr); gap: var(--p-space-32); }
.chart-grid > * { min-width: 0; }
.model-breakdown { display: grid; grid-template-columns: 124px minmax(0, 1fr); align-items: center; gap: var(--p-space-20); margin-bottom: var(--p-space-16); }
.model-chart { position: relative; height: 124px; }
li { display: grid; grid-template-columns: auto minmax(0, 1fr) auto; align-items: center; gap: var(--p-space-8); min-height: 24px; font: var(--p-type-label); }
li i { width: var(--p-space-8); height: var(--p-space-8); border-radius: var(--p-radius-small); }
li span { white-space: nowrap; text-overflow: ellipsis; overflow: hidden; }
.model-table { max-height: 196px; font: var(--p-type-caption); }
.model-table :is(th, td) { padding-inline: var(--p-space-8); height: var(--p-size-table-row-compact); white-space: nowrap; }
.model-table thead th { position: sticky; top: 0; }
.model-table tbody th { min-width: 100px; max-width: 240px; overflow-wrap: anywhere; white-space: normal; background: transparent; color: var(--p-color-text); }
@container charts (max-width: 960px) { .chart-grid { grid-template-columns: minmax(0, 1fr); } }
@container charts (max-width: 479px) {
  .chart-controls {
    display: grid;
    grid-template-columns: minmax(0, 1fr) auto;
    margin-block-end: var(--p-space-12);
  }
  .chart-controls > :first-child, .chart-controls :deep(.date-picker-trigger) { width: 100%; }
  .chart-controls .p-segment { grid-column: 1 / -1; width: 100%; }
  .chart-grid { gap: var(--p-space-20); }
  .model-breakdown { grid-template-columns: 88px minmax(0, 1fr); gap: var(--p-space-12); }
  .model-chart { height: 88px; }
}
</style>
