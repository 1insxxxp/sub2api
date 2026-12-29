<template>
  <div :class="passion ? 'usage-distribution' : 'card p-4'">
    <div data-test="distribution-chart-header" class="mb-4 flex flex-col items-start gap-3 sm:flex-row sm:items-center sm:justify-between">
      <h3 class="text-sm font-semibold text-gray-900 dark:text-white">
        {{ !enableRankingView || activeView === 'model_distribution'
          ? t('admin.dashboard.modelDistribution')
          : t('admin.dashboard.spendingRankingTitle') }}
      </h3>
      <div class="flex w-full flex-wrap items-center justify-start gap-2 sm:w-auto sm:justify-end">
        <div
          v-if="showSourceToggle"
          class="inline-flex rounded-2xl border border-primary-200/80 bg-white/80 p-1 shadow-sm shadow-primary-500/5 dark:border-primary-500/20 dark:bg-white/5"
        >
          <button
            type="button"
            class="rounded-xl px-2.5 py-1 text-xs font-semibold transition-all"
            :class="source === 'requested'
              ? 'bg-primary-500 text-white shadow-sm shadow-primary-500/20'
              : 'text-gray-500 hover:bg-primary-50 hover:text-primary-700 dark:text-gray-400 dark:hover:bg-primary-500/10 dark:hover:text-primary-200'"
            @click="emit('update:source', 'requested')"
          >
            {{ t('usage.requestedModel') }}
          </button>
          <button
            type="button"
            class="rounded-xl px-2.5 py-1 text-xs font-semibold transition-all"
            :class="source === 'upstream'
              ? 'bg-primary-500 text-white shadow-sm shadow-primary-500/20'
              : 'text-gray-500 hover:bg-primary-50 hover:text-primary-700 dark:text-gray-400 dark:hover:bg-primary-500/10 dark:hover:text-primary-200'"
            @click="emit('update:source', 'upstream')"
          >
            {{ t('usage.upstreamModel') }}
          </button>
          <button
            type="button"
            class="rounded-xl px-2.5 py-1 text-xs font-semibold transition-all"
            :class="source === 'mapping'
              ? 'bg-primary-500 text-white shadow-sm shadow-primary-500/20'
              : 'text-gray-500 hover:bg-primary-50 hover:text-primary-700 dark:text-gray-400 dark:hover:bg-primary-500/10 dark:hover:text-primary-200'"
            @click="emit('update:source', 'mapping')"
          >
            {{ t('usage.mapping') }}
          </button>
        </div>
        <PSegmentedControl v-if="passion && showMetricToggle" :model-value="metric" :label="t('admin.dashboard.modelDistribution')"
          :options="[{ value: 'tokens', label: t('admin.dashboard.metricTokens') }, { value: 'actual_cost', label: t('admin.dashboard.metricActualCost') }]"
          @update:model-value="emit('update:metric', $event as DistributionMetric)" />
        <div
          v-else-if="showMetricToggle"
          class="inline-flex rounded-2xl border border-primary-200/80 bg-white/80 p-1 shadow-sm shadow-primary-500/5 dark:border-primary-500/20 dark:bg-white/5"
        >
          <button
            type="button"
            class="rounded-xl px-2.5 py-1 text-xs font-semibold transition-all"
            :class="metric === 'tokens'
              ? 'bg-primary-500 text-white shadow-sm shadow-primary-500/20'
              : 'text-gray-500 hover:bg-primary-50 hover:text-primary-700 dark:text-gray-400 dark:hover:bg-primary-500/10 dark:hover:text-primary-200'"
            @click="emit('update:metric', 'tokens')"
          >
            {{ t('admin.dashboard.metricTokens') }}
          </button>
          <button
            type="button"
            class="rounded-xl px-2.5 py-1 text-xs font-semibold transition-all"
            :class="metric === 'actual_cost'
              ? 'bg-primary-500 text-white shadow-sm shadow-primary-500/20'
              : 'text-gray-500 hover:bg-primary-50 hover:text-primary-700 dark:text-gray-400 dark:hover:bg-primary-500/10 dark:hover:text-primary-200'"
            @click="emit('update:metric', 'actual_cost')"
          >
            {{ t('admin.dashboard.metricActualCost') }}
          </button>
        </div>
        <PSegmentedControl v-if="passion && enableRankingView" v-model="activeView" :label="t('admin.dashboard.distributionView')"
          :options="[{ value: 'model_distribution', label: t('admin.dashboard.viewModelDistribution') }, { value: 'spending_ranking', label: t('admin.dashboard.viewSpendingRanking') }]" />
        <div
          v-else-if="enableRankingView"
          class="inline-flex rounded-2xl border border-primary-200/80 bg-white/80 p-1 shadow-sm shadow-primary-500/5 dark:border-primary-500/20 dark:bg-white/5"
        >
          <button
            type="button"
            class="rounded-xl px-2.5 py-1 text-xs font-semibold transition-all"
            :class="
              activeView === 'model_distribution'
                ? 'bg-primary-500 text-white shadow-sm shadow-primary-500/20'
                : 'text-gray-500 hover:bg-primary-50 hover:text-primary-700 dark:text-gray-400 dark:hover:bg-primary-500/10 dark:hover:text-primary-200'
            "
            @click="activeView = 'model_distribution'"
          >
            {{ t('admin.dashboard.viewModelDistribution') }}
          </button>
          <button
            type="button"
            class="rounded-xl px-2.5 py-1 text-xs font-semibold transition-all"
            :class="
              activeView === 'spending_ranking'
                ? 'bg-primary-500 text-white shadow-sm shadow-primary-500/20'
                : 'text-gray-500 hover:bg-primary-50 hover:text-primary-700 dark:text-gray-400 dark:hover:bg-primary-500/10 dark:hover:text-primary-200'
            "
            @click="activeView = 'spending_ranking'"
          >
            {{ t('admin.dashboard.viewSpendingRanking') }}
          </button>
        </div>
      </div>
    </div>

    <div v-if="activeView === 'model_distribution' && loading" class="flex h-48 items-center justify-center">
      <PSpinner v-if="passion" :label="t('common.loading')" /><LoadingSpinner v-else />
    </div>
    <div
      v-else-if="activeView === 'model_distribution' && displayModelStats.length > 0 && chartData"
      data-test="distribution-chart-content"
      class="flex flex-col items-stretch gap-4 sm:flex-row sm:items-center sm:gap-6"
    >
      <div :class="passion ? 'usage-chart-ring' : 'mx-auto h-44 w-44 shrink-0 sm:h-48 sm:w-48'">
        <Doughnut :data="chartData" :options="doughnutOptions" />
      </div>
      <div class="max-h-48 min-w-0 w-full flex-1 overflow-x-auto overflow-y-auto" :tabindex="passion ? 0 : undefined" :role="passion ? 'region' : undefined" :aria-label="passion ? t('admin.dashboard.modelDistribution') : undefined">
        <table class="w-full text-xs">
          <thead>
            <tr class="text-gray-500 dark:text-gray-400">
              <th scope="col" class="pb-2 text-left">{{ t('admin.dashboard.model') }}</th>
              <th scope="col" class="pb-2 text-right">{{ t('admin.dashboard.requests') }}</th>
              <th scope="col" class="pb-2 text-right">{{ t('admin.dashboard.tokens') }}</th>
              <th scope="col" class="pb-2 text-right">{{ t('admin.dashboard.actual') }}</th>
              <th v-if="showAccountCost" class="pb-2 text-right">{{ t('admin.dashboard.accountCost') }}</th>
              <th scope="col" class="pb-2 text-right">{{ t('admin.dashboard.standard') }}</th>
            </tr>
          </thead>
          <tbody>
            <template v-for="model in displayModelStats" :key="model.model">
              <tr
                class="border-t border-gray-100 transition-colors dark:border-gray-700"
                :class="enableBreakdown ? 'cursor-pointer hover:bg-gray-50 dark:hover:bg-dark-700/40' : ''"
                @click="enableBreakdown && toggleBreakdown('model', model.model)"
              >
                <td
                  class="max-w-[100px] truncate py-1.5 font-medium"
                  :class="enableBreakdown ? 'text-blue-600 hover:text-blue-800 dark:text-blue-400 dark:hover:text-blue-300' : 'text-gray-900 dark:text-white'"
                  :title="model.model"
                >
                  <button v-if="passion && enableBreakdown" type="button" class="distribution-name-button" :aria-expanded="expandedKey === 'model-' + model.model" @click.stop="toggleBreakdown('model', model.model)">
                    <PIcon :name="expandedKey === 'model-' + model.model ? 'chevronDown' : 'chevronRight'" size="small" />{{ model.model }}
                  </button>
                  <span v-else class="inline-flex items-center gap-1">
                    <svg v-if="enableBreakdown && expandedKey === `model-${model.model}`" class="h-3 w-3 shrink-0" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 9l-7 7-7-7"/></svg>
                    <svg v-else-if="enableBreakdown" class="h-3 w-3 shrink-0" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 5l7 7-7 7"/></svg>
                    {{ model.model }}
                  </span>
                </td>
                <td class="py-1.5 text-right text-gray-600 dark:text-gray-400">
                  {{ formatNumber(model.requests) }}
                </td>
                <td class="py-1.5 text-right text-gray-600 dark:text-gray-400">
                  {{ formatTokens(model.total_tokens) }}
                </td>
                <td class="py-1.5 text-right text-green-600 dark:text-green-400">
                  ${{ formatCost(model.actual_cost) }}
                </td>
                <td v-if="showAccountCost" class="py-1.5 text-right text-orange-500 dark:text-orange-400">
                  ${{ formatCost(model.account_cost) }}
                </td>
                <td class="py-1.5 text-right text-gray-400 dark:text-gray-500">
                  ${{ formatCost(model.cost) }}
                </td>
              </tr>
              <tr v-if="expandedKey === `model-${model.model}`">
                <td :colspan="distributionColspan" class="p-0">
                  <UserBreakdownSubTable
                    :items="breakdownItems"
                    :loading="breakdownLoading"
                    :show-account-cost="showAccountCost"
                  />
                </td>
              </tr>
            </template>
          </tbody>
        </table>
      </div>
    </div>
    <div
      v-else-if="activeView === 'model_distribution'"
      class="flex h-48 items-center justify-center text-sm text-gray-500 dark:text-gray-400"
    >
      {{ t('admin.dashboard.noDataAvailable') }}
    </div>

    <div v-else-if="rankingLoading" class="flex h-48 items-center justify-center">
      <PSpinner v-if="passion" :label="t('common.loading')" /><LoadingSpinner v-else />
    </div>
    <PErrorState v-else-if="passion && rankingError" :title="t('admin.dashboard.failedToLoad')" :message="t('common.tryAgain')"
      retryable :retry-label="t('common.retry')" @retry="emit('ranking-retry')" />
    <div
      v-else-if="rankingError"
      class="flex h-48 items-center justify-center text-sm text-gray-500 dark:text-gray-400"
    >
      {{ t('admin.dashboard.failedToLoad') }}
    </div>
    <div v-else-if="rankingDisplayItems.length > 0 && rankingChartData" class="flex flex-col items-stretch gap-4 sm:flex-row sm:items-center sm:gap-6">
      <div :class="passion ? 'usage-chart-ring' : 'mx-auto h-44 w-44 shrink-0 sm:h-48 sm:w-48'">
        <Doughnut :data="rankingChartData" :options="rankingDoughnutOptions" />
      </div>
      <div class="max-h-48 min-w-0 w-full flex-1 overflow-x-auto overflow-y-auto" :tabindex="passion ? 0 : undefined" :role="passion ? 'region' : undefined" :aria-label="passion ? t('admin.dashboard.spendingRankingTitle') : undefined">
        <table class="w-full text-xs">
          <thead>
            <tr class="text-gray-500 dark:text-gray-400">
              <th scope="col" class="pb-2 text-left">{{ t('admin.dashboard.spendingRankingUser') }}</th>
              <th scope="col" class="pb-2 text-right">{{ t('admin.dashboard.spendingRankingRequests') }}</th>
              <th scope="col" class="pb-2 text-right">{{ t('admin.dashboard.spendingRankingTokens') }}</th>
              <th scope="col" class="pb-2 text-right">{{ t('admin.dashboard.spendingRankingSpend') }}</th>
            </tr>
          </thead>
          <tbody>
            <tr
              v-for="(item, index) in rankingDisplayItems"
              :key="item.isOther ? 'others' : `${item.user_id}-${index}`"
              class="border-t border-gray-100 transition-colors dark:border-gray-700"
              :class="item.isOther
                ? 'bg-gray-50/70 dark:bg-dark-700/20'
                : 'cursor-pointer hover:bg-gray-50 dark:hover:bg-dark-700/40'"
              @click="item.isOther ? undefined : emit('ranking-click', item)"
            >
              <td class="py-1.5">
                <div class="flex min-w-0 items-center gap-2">
                  <span class="shrink-0 text-[11px] font-semibold text-gray-500 dark:text-gray-400">
                    {{ item.isOther ? 'Σ' : `#${index + 1}` }}
                  </span>
                  <button v-if="passion && !item.isOther" type="button" class="distribution-name-button max-w-[140px] truncate" :title="getRankingRowLabel(item)" @click.stop="emit('ranking-click', item)">{{ getRankingRowLabel(item) }}</button>
                  <span v-else
                    class="block max-w-[140px] truncate font-medium text-gray-900 dark:text-white"
                    :title="getRankingRowLabel(item)"
                  >
                    {{ getRankingRowLabel(item) }}
                  </span>
                </div>
              </td>
              <td class="py-1.5 text-right text-gray-600 dark:text-gray-400">
                {{ formatNumber(item.requests) }}
              </td>
              <td class="py-1.5 text-right text-gray-600 dark:text-gray-400">
                {{ formatTokens(item.tokens) }}
              </td>
              <td class="py-1.5 text-right text-green-600 dark:text-green-400">
                ${{ formatCost(item.actual_cost) }}
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>
    <div
      v-else
      class="flex h-48 items-center justify-center text-sm text-gray-500 dark:text-gray-400"
    >
      {{ t('admin.dashboard.noDataAvailable') }}
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { Chart as ChartJS, ArcElement, Tooltip, Legend } from 'chart.js'
import { Doughnut } from 'vue-chartjs'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import UserBreakdownSubTable from './UserBreakdownSubTable.vue'
import type { ModelStat, UserSpendingRankingItem, UserBreakdownItem } from '@/types'
import { getUserBreakdown } from '@/api/admin/dashboard'
import { formatCompactNumber, formatTokenCount } from '@/utils/format'
import { PErrorState, PIcon, PSegmentedControl, PSpinner } from '@/components/passion'
import { usePassionColors } from '@/composables/usePassionAppearance'

ChartJS.register(ArcElement, Tooltip, Legend)

const { t } = useI18n()

type DistributionMetric = 'tokens' | 'actual_cost'
type ModelSource = 'requested' | 'upstream' | 'mapping'
type RankingDisplayItem = UserSpendingRankingItem & { isOther?: boolean }
const props = withDefaults(defineProps<{
  modelStats: ModelStat[]
  passion?: boolean
  upstreamModelStats?: ModelStat[]
  mappingModelStats?: ModelStat[]
  source?: ModelSource
  enableRankingView?: boolean
  rankingItems?: UserSpendingRankingItem[]
  rankingTotalActualCost?: number
  rankingTotalRequests?: number
  rankingTotalTokens?: number
  loading?: boolean
  metric?: DistributionMetric
  showSourceToggle?: boolean
  showMetricToggle?: boolean
  enableBreakdown?: boolean
  showAccountCost?: boolean
  rankingLoading?: boolean
  rankingError?: boolean
  startDate?: string
  endDate?: string
  filters?: Record<string, any>
}>(), {
  upstreamModelStats: () => [],
  mappingModelStats: () => [],
  source: 'requested',
  enableRankingView: false,
  rankingItems: () => [],
  rankingTotalActualCost: 0,
  rankingTotalRequests: 0,
  rankingTotalTokens: 0,
  loading: false,
  metric: 'tokens',
  showSourceToggle: false,
  showMetricToggle: false,
  enableBreakdown: true,
  showAccountCost: true,
  rankingLoading: false,
  rankingError: false
})

const expandedKey = ref<string | null>(null)
const breakdownItems = ref<UserBreakdownItem[]>([])
const breakdownLoading = ref(false)

const toggleBreakdown = async (type: string, id: string) => {
  const key = `${type}-${id}`
  if (expandedKey.value === key) {
    expandedKey.value = null
    return
  }
  expandedKey.value = key
  breakdownLoading.value = true
  breakdownItems.value = []
  try {
    const res = await getUserBreakdown({
      ...props.filters,
      start_date: props.startDate,
      end_date: props.endDate,
      model: id,
      model_source: props.source,
    })
    breakdownItems.value = res.users || []
  } catch {
    breakdownItems.value = []
  } finally {
    breakdownLoading.value = false
  }
}

const emit = defineEmits<{
  'update:metric': [value: DistributionMetric]
  'update:source': [value: ModelSource]
  'ranking-retry': []
  'ranking-click': [item: UserSpendingRankingItem]
}>()

const enableRankingView = computed(() => props.enableRankingView)
const showAccountCost = computed(() => props.showAccountCost)
const distributionColspan = computed(() => showAccountCost.value ? 6 : 5)
const activeView = ref<'model_distribution' | 'spending_ranking'>('model_distribution')

const theme = usePassionColors()
const chartColors = computed(() => props.passion
  ? [theme.value.chart1, theme.value.chart2, theme.value.chart3, theme.value.chart4, theme.value.chart5, theme.value.chart6]
  : [
  theme.value.chart1,
  '#10b981',
  '#f59e0b',
  '#ef4444',
  '#8b5cf6',
  '#ec4899',
  '#06b6d4',
  '#f97316',
  '#6366f1',
  '#84cc16',
  '#0ea5e9',
  '#a855f7'
])

const displayModelStats = computed(() => {
  const sourceStats = props.source === 'upstream'
    ? props.upstreamModelStats
    : props.source === 'mapping'
      ? props.mappingModelStats
      : props.modelStats
  if (!sourceStats?.length) return []

  const metricKey = props.metric === 'actual_cost' ? 'actual_cost' : 'total_tokens'
  return [...sourceStats].sort((a, b) => toFiniteNumber(b[metricKey]) - toFiniteNumber(a[metricKey]))
})

const chartData = computed(() => {
  if (!displayModelStats.value.length) return null

  return {
    labels: displayModelStats.value.map((m) => m.model),
    datasets: [
      {
        data: displayModelStats.value.map((m) => toFiniteNumber(props.metric === 'actual_cost' ? m.actual_cost : m.total_tokens)),
        backgroundColor: props.passion ? displayModelStats.value.map((_, i) => chartColors.value[i % chartColors.value.length]) : chartColors.value.slice(0, displayModelStats.value.length),
        borderWidth: 0
      }
    ]
  }
})

const rankingChartData = computed(() => {
  if (!props.rankingItems?.length) return null

  const labels = props.rankingItems.map((item, index) => `#${index + 1} ${getRankingUserLabel(item)}`)
  const data = props.rankingItems.map((item) => toFiniteNumber(item.actual_cost))
  const backgroundColor = props.passion ? props.rankingItems.map((_, i) => chartColors.value[i % chartColors.value.length]) : chartColors.value.slice(0, props.rankingItems.length)

  if (otherRankingItem.value) {
    labels.push(t('admin.dashboard.spendingRankingOther'))
    data.push(otherRankingItem.value.actual_cost)
    backgroundColor.push(props.passion ? theme.value.chart6 : '#94a3b8')
  }

  return {
    labels,
    datasets: [
      {
        data,
        backgroundColor,
        borderWidth: 0
      }
    ]
  }
})

const otherRankingItem = computed<RankingDisplayItem | null>(() => {
  if (!props.rankingItems?.length) return null

  const rankedActualCost = props.rankingItems.reduce((sum, item) => sum + toFiniteNumber(item.actual_cost), 0)
  const rankedRequests = props.rankingItems.reduce((sum, item) => sum + toFiniteNumber(item.requests), 0)
  const rankedTokens = props.rankingItems.reduce((sum, item) => sum + toFiniteNumber(item.tokens), 0)

  const otherActualCost = Math.max((props.rankingTotalActualCost || 0) - rankedActualCost, 0)
  const otherRequests = Math.max((props.rankingTotalRequests || 0) - rankedRequests, 0)
  const otherTokens = Math.max((props.rankingTotalTokens || 0) - rankedTokens, 0)

  if (otherActualCost <= 0.000001 && otherRequests <= 0 && otherTokens <= 0) return null

  return {
    user_id: 0,
    email: '',
    username: '',
    actual_cost: otherActualCost,
    requests: otherRequests,
    tokens: otherTokens,
    isOther: true
  }
})

const rankingDisplayItems = computed<RankingDisplayItem[]>(() => {
  if (!props.rankingItems?.length) return []
  return otherRankingItem.value
    ? [...props.rankingItems, otherRankingItem.value]
    : [...props.rankingItems]
})

const doughnutOptions = computed(() => ({
  ...(props.passion ? { animation: false as const, cutout: '76%' } : {}),
  responsive: true,
  maintainAspectRatio: false,
  plugins: {
    legend: {
      display: false
    },
    tooltip: {
      callbacks: {
        label: (context: any) => {
          const value = context.raw as number
          const total = context.dataset.data.reduce((a: number, b: number) => a + b, 0)
          const percentage = total > 0 ? ((value / total) * 100).toFixed(1) : '0.0'
          const formattedValue = props.metric === 'actual_cost'
            ? `$${formatCost(value)}`
            : formatTooltipTokens(value)
          return `${context.label}: ${formattedValue} (${percentage}%)`
        }
      }
    }
  }
}))

const rankingDoughnutOptions = computed(() => ({
  ...(props.passion ? { animation: false as const, cutout: '76%' } : {}),
  responsive: true,
  maintainAspectRatio: false,
  plugins: {
    legend: {
      display: false
    },
    tooltip: {
      callbacks: {
        label: (context: any) => {
          const value = context.raw as number
          const total = context.dataset.data.reduce((a: number, b: number) => a + b, 0)
          const percentage = total > 0 ? ((value / total) * 100).toFixed(1) : '0.0'
          return `${context.label}: $${formatCost(value)} (${percentage}%)`
        }
      }
    }
  }
}))

const formatTokens = (value: number): string => {
  value = toFiniteNumber(value)
  return formatTokenCount(value)
}

const formatTooltipTokens = (value: number): string => {
  value = toFiniteNumber(value)
  return value >= 1000 ? `${(value / 1000).toFixed(2)}K` : formatCompactNumber(value)
}

const formatNumber = (value: number): string => {
  return toFiniteNumber(value).toLocaleString()
}

const getRankingUserLabel = (item: UserSpendingRankingItem): string => {
  if (item.username?.trim()) return item.username.trim()
  if (item.email?.trim()) return item.email.trim()
  return t('admin.redeem.userPrefix', { id: item.user_id })
}

const getRankingRowLabel = (item: RankingDisplayItem): string => {
  if (item.isOther) return t('admin.dashboard.spendingRankingOther')
  return getRankingUserLabel(item)
}

const toFiniteNumber = (value: unknown): number => {
  const numberValue = Number(value)
  return Number.isFinite(numberValue) ? numberValue : 0
}

const formatCost = (value: number | null | undefined): string => {
  const safeValue = toFiniteNumber(value)
  if (safeValue >= 1000) {
    return (safeValue / 1000).toFixed(2) + 'K'
  } else if (safeValue >= 1) {
    return safeValue.toFixed(2)
  } else if (safeValue >= 0.01) {
    return safeValue.toFixed(3)
  }
  return safeValue.toFixed(4)
}
</script>

<style scoped>
.usage-distribution { min-width: 0; padding-block: 16px; border-block-start: 1px solid var(--p-color-border-subtle); }
.usage-distribution > div:first-child { align-items: start; }
.usage-chart-ring { position: relative; width: 132px; height: 132px; flex: 0 0 132px; margin-inline: auto; }
.usage-distribution h3 { color: var(--p-color-text); font: var(--p-type-section); }
.usage-distribution :is(table, th, td) { border-color: var(--p-color-border-subtle); }
.usage-distribution :is(th, td) { padding: 8px; white-space: nowrap; font: var(--p-type-label); }
.usage-distribution th { color: var(--p-color-text-secondary); font-weight: 500; }
.usage-distribution td { color: var(--p-color-text); }
.usage-distribution :is(td:first-child, th:first-child) { padding-inline-start: 0; }
.usage-distribution :is(td:last-child, th:last-child) { padding-inline-end: 0; }
.usage-distribution .text-green-600 { color: var(--p-color-success); }
.usage-distribution > div:last-child { color: var(--p-color-text-secondary); }

.usage-distribution .distribution-name-button { min-height: 32px; color: var(--p-color-brand); font-weight: 500; text-align: start; }
.usage-distribution .distribution-name-button .p-icon { display: inline-block; margin-inline-end: 4px; vertical-align: middle; }
.usage-distribution .distribution-name-button:focus-visible { outline: 2px solid var(--p-color-focus); outline-offset: 2px; border-radius: var(--p-radius-small); }
.usage-distribution [role='region']:focus-visible { outline: 2px solid var(--p-color-focus); outline-offset: 2px; }
@media (pointer: coarse) { .usage-distribution .distribution-name-button { min-height: 44px; } }
</style>
