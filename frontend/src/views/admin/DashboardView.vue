<template>
  <AppLayout>
    <div class="passion-ui admin-dashboard" v-bind="appearance">
      <PPageHeader :title="t('admin.dashboard.title')">
        <template #actions>
          <nav class="dashboard-shortcuts" :aria-label="t('admin.dashboard.quickActions')">
            <PButton variant="ghost" @click="router.push('/admin/accounts')"><template #leading><Icon name="server" size="sm" /></template>{{ t('admin.dashboard.manageAccounts') }}</PButton>
            <PButton variant="ghost" @click="router.push('/admin/users')"><template #leading><Icon name="users" size="sm" /></template>{{ t('admin.dashboard.manageUsers') }}</PButton>
            <PButton variant="ghost" @click="router.push('/admin/groups')"><template #leading><Icon name="grid" size="sm" /></template>{{ t('admin.dashboard.groupPricing') }}</PButton>
            <PButton v-if="canUseBatchImage" variant="ghost" @click="router.push('/batch-image')"><template #leading><Icon name="sparkles" size="sm" /></template>{{ t('admin.dashboard.batchImage') }}</PButton>
          </nav>
        </template>
      </PPageHeader>
      <div v-if="loading && !stats" class="dashboard-metrics" :aria-label="t('common.loading')" aria-busy="true">
        <PSkeleton v-for="item in 8" :key="item" :lines="3" animated />
      </div>
      <PErrorState v-else-if="!stats && dashboardError" :title="t('admin.dashboard.failedToLoad')" :message="t('common.tryAgain')"
        retryable :retry-label="t('common.retry')" :retrying="loading" @retry="loadDashboardStats" />
      <template v-else-if="stats">
        <section data-test="dashboard-core-metrics" class="dashboard-metrics" :aria-label="t('admin.dashboard.coreMetrics')">
          <div class="dashboard-metric"><PStat class="dashboard-keys" :label="t('admin.dashboard.apiKeys')" :value="formatNumber(stats.total_api_keys)"
            :trend="formatNumber(stats.active_api_keys) + ' ' + t('common.active')" /></div>
          <div class="dashboard-metric"><PStat :label="t('admin.dashboard.accounts')" :value="formatNumber(stats.total_accounts)" />
            <p class="dashboard-metric-detail"><span class="dashboard-metric-active">{{ formatNumber(stats.normal_accounts) }} {{ t('common.active') }}</span>
              <span v-if="stats.error_accounts > 0" class="dashboard-metric-error">{{ formatNumber(stats.error_accounts) }} {{ t('common.error') }}</span></p>
          </div>
          <div class="dashboard-metric"><PStat :label="t('admin.dashboard.todayRequests')" :value="formatNumber(stats.today_requests)"
            :trend="t('common.total') + ' ' + formatNumber(stats.total_requests)" /></div>
          <div class="dashboard-metric"><PStat class="dashboard-new-users" :label="t('admin.dashboard.newUsersToday')" :value="'+' + formatNumber(stats.today_new_users)"
            :trend="t('common.total') + ' ' + formatNumber(stats.total_users)" /></div>
        </section>
        <section data-test="dashboard-secondary-metrics" class="dashboard-metrics dashboard-secondary" :aria-label="t('admin.dashboard.usageMetrics')">
          <div class="dashboard-metric"><PStat :label="t('admin.dashboard.todayTokens')" :value="formatTokens(stats.today_tokens)" />
            <dl class="dashboard-costs" data-test="today-costs">
              <div><dt>{{ t('admin.dashboard.actualCostLabel') }}</dt><dd class="dashboard-cost-actual">${{ formatCost(stats.today_actual_cost) }}</dd></div>
              <div><dt>{{ t('admin.dashboard.accountCostLabel') }}</dt><dd class="dashboard-cost-account">${{ formatCost(stats.today_account_cost) }}</dd></div>
              <div><dt>{{ t('admin.dashboard.standardCostLabel') }}</dt><dd>${{ formatCost(stats.today_cost) }}</dd></div>
            </dl>
          </div>
          <div class="dashboard-metric"><PStat :label="t('admin.dashboard.totalTokens')" :value="formatTokens(stats.total_tokens)" />
            <dl class="dashboard-costs" data-test="total-costs">
              <div><dt>{{ t('admin.dashboard.actualCostLabel') }}</dt><dd class="dashboard-cost-actual">${{ formatCost(stats.total_actual_cost) }}</dd></div>
              <div><dt>{{ t('admin.dashboard.accountCostLabel') }}</dt><dd class="dashboard-cost-account">${{ formatCost(stats.total_account_cost) }}</dd></div>
              <div><dt>{{ t('admin.dashboard.standardCostLabel') }}</dt><dd>${{ formatCost(stats.total_cost) }}</dd></div>
            </dl>
          </div>
          <div class="dashboard-metric"><PStat class="dashboard-performance" :label="t('admin.dashboard.performance')" :value="formatTokens(stats.rpm)" unit="RPM"
            :trend="formatTokens(stats.tpm) + ' TPM'" /></div>
          <div class="dashboard-metric"><PStat :label="t('admin.dashboard.avgResponse')" :value="formatDuration(stats.average_duration_ms)"
            :trend="formatNumber(stats.active_users) + ' ' + t('admin.dashboard.activeUsers')" /></div>
        </section>
        <section class="dashboard-analysis" :aria-label="t('admin.dashboard.recentUsage')">
          <div data-test="dashboard-workbench-controls" class="dashboard-analysis-controls">
            <div data-test="dashboard-filter-row" class="dashboard-filter-row">
              <div class="dashboard-date-controls"><DateRangePicker passion v-model:start-date="startDate" v-model:end-date="endDate" @change="onDateRangeChange" /></div>
              <div data-test="dashboard-chart-actions" class="dashboard-chart-actions">
                <PSegmentedControl :model-value="granularity" :label="t('admin.dashboard.granularity')" :options="granularityOptions" @update:model-value="setGranularity" />
                <AutoRefreshButton data-test="dashboard-auto-refresh" variant="admin" :enabled="autoRefreshEnabled" :interval-seconds="autoRefreshIntervalSeconds"
                  :countdown="autoRefreshCountdown" :intervals="autoRefresh.intervals" @update:enabled="autoRefresh.setEnabled" @update:interval="autoRefresh.setInterval" />
                <PIconButton data-test="dashboard-refresh" icon="refresh" :label="t('common.refresh')" :loading="chartsLoading" @click="loadDashboardStats" />
              </div>
            </div>
          </div>
          <PInlineAlert v-if="dashboardError" tone="danger" :title="t('admin.dashboard.failedToLoad')">
            {{ t('admin.dashboard.previousData') }}
            <template #actions><PButton @click="loadDashboardStats">{{ t('common.retry') }}</PButton></template>
          </PInlineAlert>
          <div class="dashboard-charts-grid">
            <TokenUsageTrend detailed :trend-data="trendData" :loading="chartsLoading" :latest-hours="latestHourlyBucketCount" />
            <ModelDistributionChart passion :model-stats="modelStats" :enable-ranking-view="true" :ranking-items="rankingItems"
              :ranking-total-actual-cost="rankingTotalActualCost" :ranking-total-requests="rankingTotalRequests" :ranking-total-tokens="rankingTotalTokens"
              :loading="chartsLoading" :ranking-loading="rankingLoading" :ranking-error="rankingError" :start-date="startDate" :end-date="endDate"
              @ranking-click="goToUserUsage" @ranking-retry="loadUserSpendingRanking(createDashboardRangeParams())" />
          </div>
          <PChartFrame data-test="dashboard-user-trend-surface" :title="t('admin.dashboard.userUsageTrend')" :range="startDate + ' – ' + endDate"
            :loading="userTrendLoading" class="dashboard-user-trend">
            <template #actions><PSegmentedControl :model-value="userTrendMetric" :label="t('admin.dashboard.userUsageTrend')"
              :options="userTrendOptions" @update:model-value="setUserTrendMetric" /></template>
            <template #chart>
              <PSkeleton v-if="userTrendLoading" :lines="6" animated />
              <PErrorState v-else-if="userTrendError" :title="t('admin.dashboard.failedToLoad')" :message="t('common.tryAgain')"
                retryable :retry-label="t('common.retry')" @retry="loadUsersTrend(createDashboardRangeParams())" />
              <template v-else-if="userTrendChartData">
                <div class="dashboard-user-plot" aria-hidden="true"><Line :data="userTrendChartData" :options="lineOptions" /></div>
                <details class="dashboard-user-details" @toggle="userDetailsOpen = ($event.target as HTMLDetailsElement).open">
                  <summary>{{ t('admin.dashboard.userTrendDetails') }}</summary>
                  <template v-if="userDetailsOpen">
                    <PTable :caption="t('admin.dashboard.userUsageTrend')" :key="userDetailsPage">
                      <thead><tr><th scope="col">{{ t('dashboard.date') }}</th>
                        <th v-for="(series, index) in userTrendChartData.datasets" :key="index" scope="col" data-align="end">{{ series.label }}</th>
                      </tr></thead>
                      <tbody><tr v-for="row in userDetailsRows" :key="row.date"><th scope="row">{{ row.date }}</th>
                        <td v-for="(value, index) in row.values" :key="index" data-align="end">{{ formatUserTrendValue(value) }}</td>
                      </tr></tbody>
                    </PTable>
                    <div v-if="userDetailsPages > 1" class="dashboard-user-pages">
                      <PIconButton icon="chevronLeft" :label="t('pagination.previous')" :disabled="userDetailsPage === 1" @click="userDetailsPage--" />
                      <span aria-live="polite">{{ userDetailsPage }} / {{ userDetailsPages }}</span>
                      <PIconButton icon="chevronRight" :label="t('pagination.next')" :disabled="userDetailsPage === userDetailsPages" @click="userDetailsPage++" />
                    </div>
                  </template>
                </details>
              </template>
              <PEmptyState v-else compact :title="t('admin.dashboard.noDataAvailable')" />
            </template>
          </PChartFrame>
        </section>
      </template>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'

const { t } = useI18n()
import { adminAPI } from '@/api/admin'
import type {
  DashboardStats,
  TrendDataPoint,
  ModelStat,
  UserUsageTrendPoint,
  UserSpendingRankingItem
} from '@/types'
import AppLayout from '@/components/layout/AppLayout.vue'
import { PButton, PChartFrame, PEmptyState, PErrorState, PIconButton, PInlineAlert, PPageHeader, PSegmentedControl, PSkeleton, PStat, PTable } from '@/components/passion'
import { usePassionAppearance, usePassionColors } from '@/composables/usePassionAppearance'
import AutoRefreshButton from '@/components/common/AutoRefreshButton.vue'
import Icon from '@/components/icons/Icon.vue'
import DateRangePicker from '@/components/common/DateRangePicker.vue'
import ModelDistributionChart from '@/components/charts/ModelDistributionChart.vue'
import TokenUsageTrend from '@/components/charts/TokenUsageTrend.vue'
import { formatTokenCount } from '@/utils/format'
import { getLatestHourlyBuckets } from '@/utils/hourlyBuckets'
import { useBatchImageAccess } from '@/composables/useBatchImageAccess'
import { useAutoRefresh } from '@/composables/useAutoRefresh'

import {
  Chart as ChartJS,
  CategoryScale,
  LinearScale,
  PointElement,
  LineElement,
  Tooltip,
  Legend,
  Filler, type ChartOptions
} from 'chart.js'
import { Line } from 'vue-chartjs'

// Register Chart.js components
ChartJS.register(
  CategoryScale,
  LinearScale,
  PointElement,
  LineElement,
  Tooltip,
  Legend,
  Filler
)

const router = useRouter()
const { canUseBatchImage, refreshBatchImageAccess } = useBatchImageAccess()
const stats = ref<DashboardStats | null>(null)
const loading = ref(false)
const chartsLoading = ref(false)
const userTrendLoading = ref(false)
const rankingLoading = ref(false)
const rankingError = ref(false)
const dashboardError = ref(false)
const userTrendError = ref(false)
const appearance = usePassionAppearance()
const theme = usePassionColors()
const userDetailsOpen = ref(false)
const userDetailsPage = ref(1)
const userDetailsPageSize = 31

// Chart data
const trendData = ref<TrendDataPoint[]>([])
const modelStats = ref<ModelStat[]>([])
const userTrend = ref<UserUsageTrendPoint[]>([])
const userTrendMetric = ref<'tokens' | 'actual_cost'>('tokens')
const rankingItems = ref<UserSpendingRankingItem[]>([])
const rankingTotalActualCost = ref(0)
const rankingTotalRequests = ref(0)
const rankingTotalTokens = ref(0)
let chartLoadSeq = 0
let usersTrendLoadSeq = 0
let rankingLoadSeq = 0
const rankingLimit = 12

// Helper function to format date in local timezone
const formatLocalDate = (date: Date): string => {
  return `${date.getFullYear()}-${String(date.getMonth() + 1).padStart(2, '0')}-${String(date.getDate()).padStart(2, '0')}`
}

const getLast24HoursRangeDates = (): { start: string; end: string } => {
  const end = new Date()
  const start = new Date(end.getTime() - 24 * 60 * 60 * 1000)
  return {
    start: formatLocalDate(start),
    end: formatLocalDate(end)
  }
}

// Date range
const granularity = ref<'day' | 'hour'>('hour')
const defaultRange = getLast24HoursRangeDates()
const startDate = ref(defaultRange.start)
const endDate = ref(defaultRange.end)

const isDefaultRollingRange = computed(
  () =>
    granularity.value === 'hour' &&
    startDate.value === defaultRange.start &&
    endDate.value === defaultRange.end
)

const shouldFillLatestHourlyBuckets = computed(
  () =>
    granularity.value === 'hour' &&
    (
      isDefaultRollingRange.value ||
      (
        startDate.value === formatLocalDate(new Date()) &&
        endDate.value === startDate.value
      )
    )
)

const latestHourlyBucketCount = computed(() => {
  if (!shouldFillLatestHourlyBuckets.value) return undefined
  return isDefaultRollingRange.value ? 25 : 24
})

type DashboardRangeParams = {
  start_date: string
  end_date: string
  start_time?: string
  end_time?: string
  granularity: 'day' | 'hour'
}

const createDashboardRangeParams = (): DashboardRangeParams => {
  const params: DashboardRangeParams = {
    start_date: startDate.value,
    end_date: endDate.value,
    granularity: granularity.value
  }

  if (isDefaultRollingRange.value) {
    const end = new Date()
    const start = new Date(end.getTime() - 24 * 60 * 60 * 1000)
    params.start_time = start.toISOString()
    params.end_time = end.toISOString()
  }

  return params
}

// Granularity options for Select component
const granularityOptions = computed(() => [
  { value: 'day' as const, label: t('admin.dashboard.day') },
  { value: 'hour' as const, label: t('admin.dashboard.hour') }
])

const userTrendOptions = computed(() => [
  { value: 'tokens' as const, label: t('admin.dashboard.tokens') },
  { value: 'actual_cost' as const, label: t('admin.dashboard.actualSpending') }
])

const setGranularity = (value: 'day' | 'hour') => {
  if (granularity.value === value) return
  granularity.value = value
  void loadChartData()
}

const lineOptions = computed<ChartOptions<'line'>>(() => ({
  responsive: true,
  maintainAspectRatio: false,
  animation: false,
  interaction: { intersect: false, mode: 'index' },
  plugins: {
    legend: {
      position: 'bottom',
      labels: { color: theme.value.textSecondary, usePointStyle: true, boxWidth: 8, padding: 16, font: { size: 11 } }
    },
    tooltip: {
      itemSort: (a, b) => Number(b.parsed.y ?? 0) - Number(a.parsed.y ?? 0),
      callbacks: { label: context => context.dataset.label + ': ' + formatUserTrendValue(Number(context.raw)) }
    }
  },
  scales: {
    x: {
      grid: { display: false },
      ticks: { color: theme.value.textSecondary, maxTicksLimit: 8, maxRotation: 0, font: { size: 11 } }
    },
    y: {
      beginAtZero: true,
      border: { display: false },
      grid: { color: theme.value.borderSubtle },
      ticks: { color: theme.value.textSecondary, font: { size: 11 }, callback: value => formatUserTrendValue(Number(value)) }
    }
  }
}))

// User trend chart data
const userTrendChartData = computed(() => {
  if (!userTrend.value?.length) return null

  const getDisplayName = (point: UserUsageTrendPoint): string => {
    const username = point.username?.trim()
    if (username) {
      return username
    }

    const email = point.email?.trim()
    if (email) {
      return email
    }

    return t('admin.redeem.userPrefix', { id: point.user_id })
  }

  // Group by user_id to avoid merging different users with the same display name
  const userGroups = new Map<number, { name: string; data: Map<string, number> }>()
  const allDates = new Set<string>()

  userTrend.value.forEach((point) => {
    allDates.add(point.date)
    const key = point.user_id
    if (!userGroups.has(key)) {
      userGroups.set(key, { name: getDisplayName(point), data: new Map() })
    }
    userGroups.get(key)!.data.set(point.date, userTrendMetric.value === 'tokens' ? point.tokens : point.actual_cost)
  })

  const sortedDates = latestHourlyBucketCount.value
    ? getLatestHourlyBuckets(latestHourlyBucketCount.value)
    : Array.from(allDates).sort()
  const colors = [theme.value.chart1, theme.value.chart2, theme.value.chart3, theme.value.chart4, theme.value.chart5, theme.value.chart6]

  const datasets = Array.from(userGroups.values()).map((group, idx) => ({
    label: group.name,
    data: sortedDates.map((date) => group.data.get(date) || 0),
    borderColor: colors[idx % colors.length],
    backgroundColor: `${colors[idx % colors.length]}20`,
    fill: false,
    borderWidth: 2,
    borderDash: idx >= colors.length ? [5, 3] : undefined,
    pointStyle: idx >= colors.length ? 'rect' as const : 'circle' as const,
    pointRadius: sortedDates.length > 32 ? 0 : 2,
    tension: 0
  }))

  return {
    labels: sortedDates,
    datasets
  }
})

const userDetailsPages = computed(() => Math.ceil((userTrendChartData.value?.labels.length ?? 0) / userDetailsPageSize))
const userDetailsRows = computed(() => {
  const data = userTrendChartData.value
  if (!data) return []
  const offset = (userDetailsPage.value - 1) * userDetailsPageSize
  return data.labels.slice(offset, offset + userDetailsPageSize).map((date, index) => ({
    date, values: data.datasets.map(series => series.data[offset + index])
  }))
})
watch([userTrend, userTrendMetric, startDate, endDate], () => { userDetailsPage.value = 1 })

// Format helpers
const formatUserTrendValue = (value: number): string =>
  userTrendMetric.value === 'tokens' ? formatTokens(value) : `$${formatCost(value)}`

const formatTokens = (value: number | undefined): string => {
  if (value === undefined || value === null) return '0'
  return formatTokenCount(value)
}

const toFiniteNumber = (value: unknown): number => {
  const numberValue = Number(value)
  return Number.isFinite(numberValue) ? numberValue : 0
}

const formatNumber = (value: number | null | undefined): string => {
  return toFiniteNumber(value).toLocaleString()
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

const formatDuration = (ms: number): string => {
  if (ms >= 1000) {
    return `${(ms / 1000).toFixed(2)}s`
  }
  return `${Math.round(ms)}ms`
}

const goToUserUsage = (item: UserSpendingRankingItem) => {
  void router.push({
    path: '/admin/usage',
    query: {
      user_id: String(item.user_id),
      start_date: startDate.value,
      end_date: endDate.value
    }
  })
}

// Date range change handler
const onDateRangeChange = (range: {
  startDate: string
  endDate: string
  preset: string | null
}) => {
  // Auto-select granularity based on date range
  const start = new Date(range.startDate)
  const end = new Date(range.endDate)
  const daysDiff = Math.ceil((end.getTime() - start.getTime()) / (1000 * 60 * 60 * 24))

  // If range is 1 day, use hourly granularity
  if (daysDiff <= 1) {
    granularity.value = 'hour'
  } else {
    granularity.value = 'day'
  }

  loadChartData()
}

// Load data
let dashboardDisposed = false
let snapshotController: AbortController | undefined
let trendController: AbortController | undefined
let rankingController: AbortController | undefined
let dashboardLoadSeq = 0
const loadDashboardSnapshot = async (includeStats: boolean, range: DashboardRangeParams) => {
  snapshotController?.abort()
  const controller = new AbortController()
  snapshotController = controller
  const currentSeq = ++chartLoadSeq
  if (includeStats && !stats.value) {
    loading.value = true
  }
  chartsLoading.value = true
  dashboardError.value = false
  try {
    const response = await adminAPI.dashboard.getSnapshotV2({
      ...range,
      include_stats: includeStats,
      include_trend: true,
      include_model_stats: true,
      include_group_stats: false,
      include_users_trend: false
    }, { signal: controller.signal })
    if (controller.signal.aborted || currentSeq !== chartLoadSeq) return
    if (includeStats && response.stats) {
      stats.value = response.stats
    }
    trendData.value = response.trend || []
    modelStats.value = response.models || []
  } catch (error) {
    if (controller.signal.aborted || currentSeq !== chartLoadSeq) return
    dashboardError.value = true
    console.error('Error loading dashboard snapshot:', error)
  } finally {
    if (currentSeq === chartLoadSeq) {
      loading.value = false
      chartsLoading.value = false
    }
  }
}

const setUserTrendMetric = (metric: 'tokens' | 'actual_cost') => {
  if (userTrendMetric.value === metric) return
  userTrendMetric.value = metric
  userTrend.value = []
  void loadUsersTrend(createDashboardRangeParams())
}

const loadUsersTrend = async (range: DashboardRangeParams) => {
  trendController?.abort()
  const controller = new AbortController()
  trendController = controller
  const currentSeq = ++usersTrendLoadSeq
  userTrendLoading.value = true
  userTrendError.value = false
  try {
    const response = await adminAPI.dashboard.getUserUsageTrend({
      ...range,
      limit: 12,
      metric: userTrendMetric.value
    }, { signal: controller.signal })
    if (controller.signal.aborted || currentSeq !== usersTrendLoadSeq) return
    userTrend.value = response.trend || []
  } catch (error) {
    if (controller.signal.aborted || currentSeq !== usersTrendLoadSeq) return
    userTrendError.value = true
    console.error('Error loading users trend:', error)
    userTrend.value = []
  } finally {
    if (currentSeq === usersTrendLoadSeq) {
      userTrendLoading.value = false
    }
  }
}

const loadUserSpendingRanking = async (range: DashboardRangeParams) => {
  rankingController?.abort()
  const controller = new AbortController()
  rankingController = controller
  const currentSeq = ++rankingLoadSeq
  rankingLoading.value = true
  rankingError.value = false
  try {
    const response = await adminAPI.dashboard.getUserSpendingRanking({
      ...range,
      limit: rankingLimit
    }, { signal: controller.signal })
    if (controller.signal.aborted || currentSeq !== rankingLoadSeq) return
    rankingItems.value = response.ranking || []
    rankingTotalActualCost.value = response.total_actual_cost || 0
    rankingTotalRequests.value = response.total_requests || 0
    rankingTotalTokens.value = response.total_tokens || 0
  } catch (error) {
    if (controller.signal.aborted || currentSeq !== rankingLoadSeq) return
    console.error('Error loading user spending ranking:', error)
    rankingItems.value = []
    rankingTotalActualCost.value = 0
    rankingTotalRequests.value = 0
    rankingTotalTokens.value = 0
    rankingError.value = true
  } finally {
    if (currentSeq === rankingLoadSeq) {
      rankingLoading.value = false
    }
  }
}

const loadDashboardStats = async () => {
  const seq = ++dashboardLoadSeq
  rankingController?.abort()
  rankingLoadSeq++
  const range = createDashboardRangeParams()
  await Promise.all([
    loadDashboardSnapshot(true, range),
    loadUsersTrend(range)
  ])
  if (dashboardDisposed || seq !== dashboardLoadSeq) return
  // 排行统计可能扫描大量 usage_logs，不阻塞首屏核心指标和趋势。
  void loadUserSpendingRanking(range)
}

const autoRefresh = useAutoRefresh({
  storageKey: 'admin-dashboard-auto-refresh',
  intervals: [5, 10, 15, 30] as const,
  defaultInterval: 30,
  onRefresh: loadDashboardStats,
  shouldPause: () => (
    (typeof document !== 'undefined' && document.hidden) ||
    loading.value ||
    chartsLoading.value
  )
})
const autoRefreshEnabled = autoRefresh.enabled
const autoRefreshIntervalSeconds = autoRefresh.intervalSeconds
const autoRefreshCountdown = autoRefresh.countdown

const loadChartData = async () => {
  const seq = ++dashboardLoadSeq
  rankingController?.abort()
  rankingLoadSeq++
  const range = createDashboardRangeParams()
  await Promise.all([
    loadDashboardSnapshot(!stats.value, range),
    loadUsersTrend(range)
  ])
  if (dashboardDisposed || seq !== dashboardLoadSeq) return
  void loadUserSpendingRanking(range)
}

onMounted(async () => {
  void refreshBatchImageAccess()
  await loadDashboardStats()
  if (!dashboardDisposed && autoRefresh.enabled.value) autoRefresh.start()
})

onUnmounted(() => {
  dashboardDisposed = true
  chartLoadSeq++
  usersTrendLoadSeq++
  rankingLoadSeq++
  snapshotController?.abort()
  trendController?.abort()
  rankingController?.abort()
})
</script>

<style scoped>
.admin-dashboard { display: grid; min-width: 0; gap: 24px; color: var(--p-color-text); }
.admin-dashboard :deep(.p-page-header) { align-items: center; margin-block-end: 0; }
.dashboard-shortcuts { display: flex; flex-wrap: wrap; gap: 4px; }
.dashboard-shortcuts :deep(.p-button) {
  min-height: var(--p-size-control-compact);
  padding-inline: var(--p-space-8);
  border: 1px solid transparent;
  border-radius: var(--p-radius-control);
  color: var(--p-color-text-secondary);
}
.dashboard-shortcuts :deep(.p-button:hover) { border-color: var(--p-color-border-subtle); color: var(--p-color-text); }
.dashboard-metrics {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  min-width: 0;
  gap: 1px;
  overflow: hidden;
  border: 1px solid var(--p-color-border-subtle);
  border-radius: var(--p-radius-surface);
  background: var(--p-color-border-subtle);
}
.dashboard-metric {
  min-width: 0;
  min-height: 112px;
  padding: var(--p-space-16) var(--p-space-20);
  background: var(--p-color-surface);
}
.dashboard-metric :deep(.p-stat dd) { overflow-wrap: anywhere; }
.dashboard-keys { --dashboard-trend-color: var(--p-color-success); }
.dashboard-performance { --dashboard-trend-color: var(--p-color-brand); }
.admin-dashboard .dashboard-metric :deep(.p-stat .p-help) {
  margin-block-start: 8px;
  color: var(--dashboard-trend-color, var(--p-color-text-secondary));
  font-variant-numeric: tabular-nums;
}
.dashboard-new-users :deep(dd:first-of-type) { color: var(--p-color-brand); }
.dashboard-performance :deep(small) { color: var(--p-color-text-secondary); }
.dashboard-secondary { padding-block-start: 8px; border-block-start: 1px solid var(--p-color-border-subtle); }
.dashboard-metric-detail { display: flex; flex-wrap: wrap; gap: 8px; margin-block-start: 8px; font: var(--p-type-label); font-variant-numeric: tabular-nums; }
.dashboard-metric-active, .dashboard-cost-actual { color: var(--p-color-success); }
.dashboard-metric-error { color: var(--p-color-danger); }
.dashboard-costs { display: grid; gap: 6px; margin-block-start: 12px; color: var(--p-color-text-secondary); font: var(--p-type-label); }
.dashboard-costs > div { display: flex; flex-wrap: wrap; justify-content: space-between; gap: 4px 12px; }
.dashboard-cost-account { color: var(--p-color-warning); }
.dashboard-costs dd { font-variant-numeric: tabular-nums; overflow-wrap: anywhere; }
.dashboard-analysis { display: grid; min-width: 0; gap: 16px; }
.dashboard-analysis-controls {
  padding: var(--p-space-8);
  border: 1px solid var(--p-color-border-subtle);
  border-radius: var(--p-radius-surface);
  background: var(--p-color-surface);
}
.dashboard-filter-row, .dashboard-chart-actions { display: flex; flex-wrap: wrap; align-items: center; gap: 8px 12px; }
.dashboard-filter-row { justify-content: space-between; }
.dashboard-date-controls { min-width: 0; }
.dashboard-charts-grid { display: grid; grid-template-columns: minmax(0, 1.15fr) minmax(0, 1fr); min-width: 0; gap: 16px; }
.dashboard-charts-grid > :deep(*), .dashboard-user-trend {
  min-width: 0;
  padding: var(--p-space-16);
  border: 1px solid var(--p-color-border-subtle);
  border-radius: var(--p-radius-surface);
  background: var(--p-color-surface);
}
.dashboard-user-trend :deep(figcaption) { align-items: center; }
.dashboard-user-trend :deep(figcaption > .p-segment) { margin-inline-start: auto; }
.dashboard-user-plot { height: 288px; min-width: 0; }
.dashboard-user-details { min-width: 0; margin-block-start: 16px; }
.dashboard-user-details summary { display: flex; align-items: center; min-height: 44px; cursor: pointer; color: var(--p-color-brand); font: var(--p-type-label); }
.dashboard-user-details summary::before { content: '+'; margin-inline-end: 8px; }
.dashboard-user-details[open] summary::before { content: '-'; }
.dashboard-user-details :deep(th) { min-width: 96px; max-width: 200px; overflow-wrap: anywhere; }
.dashboard-user-pages { display: flex; justify-content: end; align-items: center; gap: 8px; margin-block-start: 8px; font: var(--p-type-label); }
.dashboard-chart-actions :deep(.dashboard-auto-refresh-action) { min-height: max(var(--p-target), 36px); background: var(--p-color-surface); color: var(--p-color-text-secondary); border-color: var(--p-color-border-control); border-radius: var(--p-radius-control); box-shadow: none; }
@media (min-width: 1440px) {
  .dashboard-charts-grid { grid-template-columns: minmax(0, 1.15fr) minmax(0, 1fr); }
}
@media (max-width: 1023px) {
  .dashboard-metrics { grid-template-columns: repeat(2, minmax(0, 1fr)); }
  .dashboard-metric { min-height: 104px; padding: var(--p-space-16); }
  .dashboard-charts-grid { grid-template-columns: minmax(0, 1fr); }
}
@media (max-width: 639px) {
  .admin-dashboard { gap: 20px; }
  .dashboard-shortcuts { gap: 4px; }
  .dashboard-shortcuts :deep(.p-button) { padding-inline: 8px; }
  .dashboard-filter-row { align-items: stretch; }
  .dashboard-date-controls { width: 100%; }
  .dashboard-date-controls :deep(.passion-date-picker), .dashboard-date-controls :deep(.date-picker-trigger) { width: 100%; }
  .dashboard-chart-actions { width: 100%; justify-content: space-between; gap: 8px; }
  .dashboard-chart-actions :deep(.dashboard-auto-refresh-action) { padding-inline: 8px; }
  .dashboard-user-trend :deep(figcaption > .p-segment) { margin-inline-start: 0; }
  .dashboard-user-plot { height: 256px; }
  .dashboard-analysis-controls { padding: var(--p-space-4); }
}
@media (max-width: 359px) {
  .dashboard-metrics { grid-template-columns: minmax(0, 1fr); gap: 16px; }
  .dashboard-metrics { gap: 1px; }
  .dashboard-metric { min-height: 0; padding: var(--p-space-16); }
  .dashboard-costs > div { flex-wrap: nowrap; }
  .dashboard-chart-actions { justify-content: start; }
  .dashboard-chart-actions > :last-child { margin-inline-start: auto; }
}
</style>
