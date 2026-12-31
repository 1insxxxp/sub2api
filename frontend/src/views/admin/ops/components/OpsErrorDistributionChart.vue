<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { Chart as ChartJS, ArcElement, Legend, Tooltip } from 'chart.js'
import { Doughnut } from 'vue-chartjs'
import type { OpsErrorDistributionResponse } from '@/api/admin/ops'
import type { ChartState } from '../types'
import { PChartFrame, PEmptyState, PIconButton, PSkeleton, PTable } from '@/components/passion'
import { useOpsChartTheme } from '../utils/useOpsChartTheme'
import './ops-chart.css'

ChartJS.register(ArcElement, Tooltip, Legend)

interface Props {
  data: OpsErrorDistributionResponse | null
  loading: boolean
}

const props = defineProps<Props>()
const emit = defineEmits<{
  (e: 'openDetails'): void
}>()
const { t } = useI18n()

const { colors, tooltip, animation } = useOpsChartTheme()

const totalSlaErrors = computed(() =>
  (props.data?.items ?? []).reduce((total, item) => total + Number(item.sla || 0), 0)
)

const hasData = computed(() => totalSlaErrors.value > 0)

const state = computed<ChartState>(() => {
  if (hasData.value) return 'ready'
  if (props.loading) return 'loading'
  return 'empty'
})

interface ErrorCategory {
  label: string
  count: number
  color: string
}

const categories = computed<ErrorCategory[]>(() => {
  if (!props.data) return []

  let upstream = 0 // 502, 503, 504
  let client = 0 // 4xx
  let system = 0 // 500
  let other = 0

  for (const item of props.data.items || []) {
    const code = Number(item.status_code || 0)
    const count = Number(item.sla || 0)
    if (!Number.isFinite(code) || !Number.isFinite(count)) continue

    if ([502, 503, 504].includes(code)) upstream += count
    else if (code >= 400 && code < 500) client += count
    else if (code === 500) system += count
    else other += count
  }

  const out: ErrorCategory[] = []
  if (upstream > 0) out.push({ label: t('admin.ops.upstream'), count: upstream, color: colors.value.warning })
  if (client > 0) out.push({ label: t('admin.ops.client'), count: client, color: colors.value.clientError })
  if (system > 0) out.push({ label: t('admin.ops.system'), count: system, color: colors.value.error })
  if (other > 0) out.push({ label: t('admin.ops.other'), count: other, color: colors.value.gray })
  return out
})

const chartData = computed(() => {
  if (!hasData.value || categories.value.length === 0) return null
  return {
    labels: categories.value.map((c) => c.label),
    datasets: [
      {
        data: categories.value.map((c) => c.count),
        backgroundColor: categories.value.map((c) => c.color),
        borderWidth: 0
      }
    ]
  }
})

const options = computed(() => ({
  responsive: true,
  animation: animation.value,
  maintainAspectRatio: false,
  plugins: {
    legend: { display: false },
    tooltip: {
      ...tooltip.value,
    }
  }
}))
</script>

<template>
  <PChartFrame class="ops-chart" :title="t('admin.ops.errorDistribution')" :loading="loading">
    <template #actions><div class="ops-chart-actions" ><PIconButton icon="arrowRight" :label="t('admin.ops.requestDetails.details')" :disabled="state !== 'ready'" @click="emit('openDetails')" /></div></template>
    <template #legend><div class="ops-chart-legend"><span v-for="item in categories" :key="item.label"><i :style="{ backgroundColor: item.color }" aria-hidden="true" />{{ item.label }} {{ item.count }}</span></div></template>
    <template #chart>

      <div class="ops-chart-plot">
        <Doughnut v-if="state === 'ready' && chartData" :data="chartData" :options="{ ...options, cutout: '65%' }" aria-hidden="true" />
        <PSkeleton v-else-if="state === 'loading'" />
        <PEmptyState v-else :title="t('common.noData')" :description="t('admin.ops.charts.emptyError')" />
      </div>
    </template>
    <template #fallback>
      <details v-if="state === 'ready'" class="ops-chart-data"><summary>{{ t('admin.ops.requestDetails.details') }}</summary>
        <PTable :caption="t('admin.ops.errorDistribution')"><thead><tr><th>{{ t('admin.ops.category') }}</th><th data-align="end">{{ t('admin.ops.requests') }}</th></tr></thead><tbody><tr v-for="item in categories" :key="item.label"><td>{{ item.label }}</td><td data-align="end">{{ item.count }}</td></tr></tbody></PTable>
      </details>
    </template>
  </PChartFrame>
</template>
