<template>
  <PChartFrame :title="t('payment.admin.dailyRevenue')" :loading="loading">
    <template #chart>
      <div class="revenue-plot">
        <PSpinner v-if="loading" :label="t('common.loading')" />
        <Line v-else-if="data.length" :data="chartData" :options="chartOptions" :aria-label="t('payment.admin.dailyRevenue')" />
        <PEmptyState v-else :title="t('payment.admin.noData')" illustration="empty" />
      </div>
    </template>
    <template #fallback>
      <details v-if="data.length && !loading" class="daily-details">
        <summary>{{ t('payment.admin.dailyDetails') }}</summary>
        <PTable :caption="t('payment.admin.dailyRevenue')">
          <thead><tr>
            <th scope="col">{{ t('payment.admin.revenueDate') }}</th>
            <th v-for="currency in currencies" :key="currency" scope="col">{{ currency }}</th>
            <th scope="col">{{ t('payment.admin.orderCount') }}</th>
          </tr></thead>
          <tbody>
            <tr v-for="day in data" :key="day.date">
              <th scope="row">{{ day.date }}</th>
              <td v-for="currency in currencies" :key="currency">{{ day.amount[currency] ?? 0 }}</td>
              <td>{{ day.count }}</td>
            </tr>
          </tbody>
        </PTable>
      </details>
    </template>
  </PChartFrame>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { Chart as ChartJS, CategoryScale, LinearScale, PointElement, LineElement, Tooltip, Legend, type ChartOptions } from 'chart.js'
import { Line } from 'vue-chartjs'
import { PChartFrame, PEmptyState, PSpinner, PTable } from '@/components/passion'
import { usePassionColors } from '@/composables/usePassionAppearance'
import type { DailyPaymentStats } from '@/types/payment'

ChartJS.register(CategoryScale, LinearScale, PointElement, LineElement, Tooltip, Legend)
const { t } = useI18n()
const props = defineProps<{ data: DailyPaymentStats[]; loading?: boolean }>()
const colors = usePassionColors()
const currencies = computed(() => [...new Set(props.data.flatMap(day => Object.keys(day.amount)))].sort())
const chartData = computed(() => {
  const { chart1, chart2, chart3, chart4, chart5, chart6 } = colors.value
  const palette = [chart1, chart3, chart2, chart4, chart5]
  return {
    labels: props.data.map(day => day.date),
    datasets: [
      ...currencies.value.map((currency, index) => ({
        label: currency + ' ' + t('payment.admin.revenue'),
        data: props.data.map(day => day.amount[currency] ?? 0),
        borderColor: palette[index % palette.length],
        backgroundColor: palette[index % palette.length],
      })),
      {
        label: t('payment.admin.orderCount'), data: props.data.map(day => day.count),
        borderColor: chart6, backgroundColor: chart6, borderDash: [5, 4], yAxisID: 'y1',
      },
    ],
  }
})
const chartOptions = computed<ChartOptions<'line'>>(() => {
  const { textSecondary, borderSubtle, surfaceRaised, text } = colors.value
  const ticks = { color: textSecondary, maxTicksLimit: 6 }
  return {
    responsive: true, maintainAspectRatio: false, animation: false,
    interaction: { mode: 'index', intersect: false },
    elements: { point: { radius: props.data.length > 14 ? 0 : 2, hoverRadius: 4 }, line: { borderWidth: 2, tension: 0.15 } },
    scales: {
      x: { ticks: { ...ticks, autoSkipPadding: 16, maxRotation: 0, callback: (_, i) => props.data[i]?.date.slice(5) }, grid: { display: false } },
      y: { position: 'left', beginAtZero: true, ticks, grid: { color: borderSubtle } },
      y1: { position: 'right', beginAtZero: true, ticks: { ...ticks, precision: 0 }, grid: { drawOnChartArea: false } },
    },
    plugins: {
      legend: { position: 'top', align: 'start', labels: { color: textSecondary, boxHeight: 2, boxWidth: 16 } },
      tooltip: { backgroundColor: surfaceRaised, borderColor: borderSubtle, borderWidth: 1, titleColor: text, bodyColor: text },
    },
  }
})
</script>

<style scoped>
.revenue-plot { position: relative; height: 288px; min-width: 0; }
.daily-details { color: var(--p-color-text-secondary); font: var(--p-type-label); font-variant-numeric: tabular-nums; }
.daily-details summary { cursor: pointer; padding-block: var(--p-space-12); min-height: var(--p-target); }
.daily-details :deep(.p-table-scroll) { max-height: 320px; overflow: auto; }
.daily-details :is(th, td):not(:first-child) { text-align: end; }
</style>
