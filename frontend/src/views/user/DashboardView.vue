<template>
  <AppLayout>
    <div v-bind="appearance" class="passion-ui user-workspace dashboard-workspace">
      <PPageHeader :title="t('dashboard.title')" :description="t('dashboard.welcomeMessage')" />
      <PSkeleton v-if="summary.loading && !summary.data" :lines="3" animated />
      <PErrorState v-if="summary.error" :title="t('dashboard.title')" :message="t('dashboard.unavailable')"
        retryable :retry-label="t('common.retry')" @retry="loadStats" />
      <UserDashboardStats v-else-if="summary.data" class="workspace-stats" :stats="summary.data" :balance="authStore.user?.balance || 0"
        :is-simple="authStore.isSimpleMode" :platform-quotas="quotas.data" :aria-busy="summary.loading" />
      <PErrorState v-if="quotas.error && !authStore.isSimpleMode" :title="t('dashboard.platformQuota.title')"
        :message="t('dashboard.unavailable')" retryable :retry-label="t('common.retry')" @retry="loadQuotas" />
      <UserDashboardCharts v-model:startDate="startDate" v-model:endDate="endDate" v-model:granularity="granularity"
        :loading="charts.loading" :error="charts.error" :trend="charts.data?.trend ?? []" :models="charts.data?.models ?? []"
        @dateRangeChange="loadRange" @granularityChange="loadCharts" @refresh="refreshAll" @retry="loadCharts" />
      <UserDashboardActivityHeatmap :start-date="startDate" :end-date="endDate" :days="activity.data ?? []"
        :loading="activity.loading" :error="activity.error" @retry="loadActivity" />
      <div class="dashboard-bottom">
        <UserDashboardRecentUsage :data="recent.data ?? []" :loading="recent.loading" :error="recent.error" @retry="loadRecent" />
        <UserDashboardQuickActions />
      </div>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { onMounted, ref, shallowReactive } from 'vue'
import { useI18n } from 'vue-i18n'
import { usePassionAppearance } from '@/composables/usePassionAppearance'
import { useAuthStore } from '@/stores/auth'
import { usageAPI } from '@/api/usage'
import { getMyPlatformQuotas } from '@/api/user'
import { formatDateLocalInput } from '@/utils/format'
import AppLayout from '@/components/layout/AppLayout.vue'
import { PErrorState, PPageHeader, PSkeleton } from '@/components/passion'
import UserDashboardStats from '@/components/user/dashboard/UserDashboardStats.vue'
import UserDashboardCharts from '@/components/user/dashboard/UserDashboardCharts.vue'
import UserDashboardActivityHeatmap from '@/components/user/dashboard/UserDashboardActivityHeatmap.vue'
import UserDashboardRecentUsage from '@/components/user/dashboard/UserDashboardRecentUsage.vue'
import UserDashboardQuickActions from '@/components/user/dashboard/UserDashboardQuickActions.vue'

const { t } = useI18n()
const appearance = usePassionAppearance()
const authStore = useAuthStore()
const startDate = ref(formatDateLocalInput(new Date(Date.now() - 364 * 86400000)))
const endDate = ref(formatDateLocalInput(new Date()))
const granularity = ref<'hour' | 'day'>('day')
const range = () => ({ start_date: startDate.value, end_date: endDate.value })

// Each panel refreshes independently. Late responses belong to a previous range.
function panel<T>(fetchData: () => Promise<T>) {
  const state = shallowReactive<{ data: T | null; loading: boolean; error: boolean }>({ data: null, loading: true, error: false })
  let generation = 0
  async function load() {
    const request = ++generation
    state.loading = true
    state.error = false
    try {
      const result = await fetchData()
      if (request === generation) state.data = result
    } catch {
      if (request === generation) state.error = true
    } finally {
      if (request === generation) state.loading = false
    }
  }
  return [state, load] as const
}

const [summary, loadStats] = panel(async () => {
  const [, stats] = await Promise.all([authStore.refreshUser({ reuseInFlight: true }), usageAPI.getDashboardStats()])
  return stats
})
const [charts, loadCharts] = panel(async () => {
  const [trend, models] = await Promise.all([
    usageAPI.getDashboardTrend({ ...range(), granularity: granularity.value }),
    usageAPI.getDashboardModels(range()),
  ])
  return { trend: trend.trend, models: models.models }
})
const [recent, loadRecent] = panel(async () => {
  const result = await usageAPI.getDashboardRecent({
    start_date: formatDateLocalInput(new Date(Date.now() - 6 * 86400000)),
    end_date: formatDateLocalInput(new Date()),
  })
  return result.items.slice(0, 5)
})
const [activity, loadActivity] = panel(async () => (await usageAPI.getDashboardActivity({ ...range(), timezone: 'Asia/Shanghai' })).days)
const [quotas, loadQuotas] = panel(async () => (await getMyPlatformQuotas()).platform_quotas ?? [])

function loadRange() {
  void loadCharts()
  void loadActivity()
}
function refreshAll() {
  void loadStats()
  loadRange()
  void loadRecent()
  void loadQuotas()
}
onMounted(refreshAll)
</script>

<style scoped>
.dashboard-workspace, .dashboard-bottom { display: grid; grid-template-columns: minmax(0, 1fr); gap: var(--p-space-24); }
.dashboard-workspace { min-width: 0; }
.dashboard-workspace :deep(.dashboard-stats) {
  min-width: 0;
  overflow: hidden;
  border: 1px solid var(--p-color-border-subtle);
  border-radius: var(--p-radius-surface);
  background: var(--p-color-surface);
}
.dashboard-workspace :deep(.dashboard-stat-grid) {
  overflow: visible;
  border: 0;
  border-radius: 0;
  background: transparent;
  padding: var(--p-space-16) var(--p-space-20);
}
.dashboard-workspace :deep(.dashboard-stat-grid > *) { background: transparent; }
.dashboard-workspace :deep(.dashboard-stat-grid.secondary) {
  margin-top: 0;
  border-top: 1px solid var(--p-color-border-subtle);
  padding-top: var(--p-space-16);
}
.dashboard-workspace :deep(.dashboard-platforms) { margin: 0 var(--p-space-20) var(--p-space-16); }
.dashboard-workspace :deep(.dashboard-charts) {
  padding: var(--p-space-16);
  border: 1px solid var(--p-color-border-subtle);
  border-radius: var(--p-radius-surface);
  background: var(--p-color-surface);
  overflow: hidden;
}
.dashboard-workspace :deep(.activity-heatmap),
.dashboard-workspace :deep(.dashboard-recent),
.dashboard-workspace :deep(.dashboard-quick-actions) {
  min-width: 0;
  padding: var(--p-space-16);
  border: 1px solid var(--p-color-border-subtle);
  border-radius: var(--p-radius-surface);
  background: var(--p-color-surface);
}
.dashboard-workspace > :is(.dashboard-charts, .activity-heatmap, .dashboard-bottom) { min-width: 0; }
.dashboard-bottom > * { min-width: 0; }
@media (min-width: 900px) { .dashboard-bottom { grid-template-columns: minmax(0, 2fr) minmax(240px, 1fr); gap: var(--p-space-32); } }
@media (max-width: 767px) {
  .dashboard-workspace, .dashboard-bottom { gap: var(--p-space-12); }
  .dashboard-workspace :deep(.dashboard-stat-grid) { padding: var(--p-space-12); }
  .dashboard-workspace :deep(.dashboard-platforms) { margin-inline: var(--p-space-12); }
  .dashboard-workspace :deep(.dashboard-charts) { padding: var(--p-space-12); }
  .dashboard-workspace :deep(.activity-heatmap),
  .dashboard-workspace :deep(.dashboard-recent),
  .dashboard-workspace :deep(.dashboard-quick-actions) { padding: var(--p-space-12); }
}
</style>
