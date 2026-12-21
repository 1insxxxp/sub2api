<template>
  <section class="usage-stats-section">
    <button
      v-if="!alwaysExpanded"
      type="button"
      class="usage-stats-toggle sm:hidden" data-testid="usage-stats-toggle"
      :aria-expanded="statsExpanded"
      @click="toggleStats"
    >
      <span>{{ t('usage.analytics.title') }}</span>
      <span class="inline-flex items-center gap-1 text-xs text-gray-500 dark:text-gray-400">
        {{ statsExpanded ? t('common.collapse') : t('common.expand') }}
        <Icon name="chevronDown" size="sm" :class="{ 'rotate-180': statsExpanded }" />
      </span>
    </button>
  <div v-if="passion" v-show="alwaysExpanded || statsExpanded" data-test="usage-stats-grid" class="passion-usage-stats">
    <PStat :label="t('usage.totalRequests')" :value="stats?.total_requests?.toLocaleString() || '0'" :trend="t('usage.inSelectedRange')" />
    <div>
      <PStat :label="t('usage.totalTokens')" :value="formatTokens(stats?.total_tokens || 0)" />
      <p class="usage-summary-detail">{{ t('usage.in') }} {{ formatTokens(stats?.total_input_tokens || 0) }} / {{ t('usage.out') }} {{ formatTokens(stats?.total_output_tokens || 0) }}</p>
      <details class="usage-cache-detail">
        <summary>{{ cacheLabel() }} {{ formatTokens(stats?.total_cache_tokens || 0) }}</summary>
        <dl>
          <div><dt>{{ t('usage.cacheCreationTokensLabel') }}</dt><dd>{{ formatTokens(stats?.total_cache_creation_tokens || 0) }}</dd></div>
          <div><dt>{{ t('usage.cacheReadTokensLabel') }}</dt><dd>{{ formatTokens(stats?.total_cache_read_tokens || 0) }}</dd></div>
        </dl>
      </details>
    </div>
    <div>
      <PStat :label="t('usage.totalCost')" :value="`$${(stats?.total_actual_cost || 0).toFixed(4)}`" />
      <p v-if="showAccountCost && totalAccountCost != null" class="usage-summary-detail">{{ t('usage.accountCost') }} ${{ totalAccountCost.toFixed(4) }}</p>
      <p class="usage-summary-detail">{{ t('usage.standardCost') }} <span :class="{ 'line-through': strikeStandardCost }">${{ (stats?.total_cost || 0).toFixed(4) }}</span></p>
    </div>
    <PStat :label="t('usage.avgDuration')" :value="formatDuration(stats?.average_duration_ms || 0)" />
  </div>
  <div v-else v-show="alwaysExpanded || statsExpanded" data-test="usage-stats-grid" class="usage-stats-grid grid grid-cols-1 gap-4 min-[360px]:grid-cols-2 lg:grid-cols-4">
    <div class="stat-card !gap-3 !p-4 sm:!gap-4 sm:!p-5">
      <div class="stat-icon shrink-0 bg-blue-100 text-blue-600 dark:bg-blue-900/30 dark:text-blue-300">
        <Icon name="document" size="md" />
      </div>
      <div class="min-w-0">
        <p class="stat-label">{{ t('usage.totalRequests') }}</p>
        <p data-test="usage-stat-value" class="stat-value !text-xl sm:!text-2xl">{{ stats?.total_requests?.toLocaleString() || '0' }}</p>
        <p class="stat-trend">{{ t('usage.inSelectedRange') }}</p>
      </div>
    </div>
    <div class="stat-card !gap-3 !p-4 sm:!gap-4 sm:!p-5 overflow-visible" data-test="usage-total-token-card">
      <div class="stat-icon shrink-0 bg-amber-100 text-amber-600 dark:bg-amber-900/30 dark:text-amber-300">
        <Icon name="cube" size="md" />
      </div>
      <div class="min-w-0">
        <p class="stat-label">{{ t('usage.totalTokens') }}</p>
        <p class="stat-value !text-xl sm:!text-2xl">{{ formatTokens(stats?.total_tokens || 0) }}</p>
        <p class="flex flex-wrap items-center gap-x-1 text-xs text-gray-500 dark:text-gray-400">
          <span>{{ t('usage.in') }}: {{ formatTokens(stats?.total_input_tokens || 0) }}</span>
          <span>/</span>
          <span>{{ t('usage.out') }}: {{ formatTokens(stats?.total_output_tokens || 0) }}</span>
          <span>/</span>
          <HelpTooltip width-class="w-56">
            <template #trigger>
              <span class="inline-flex cursor-help items-center gap-0.5">
                <span>{{ cacheLabel() }}: {{ formatTokens(stats?.total_cache_tokens || 0) }}</span>
                <svg
                  class="h-3.5 w-3.5 text-gray-400"
                  fill="none"
                  stroke="currentColor"
                  viewBox="0 0 24 24"
                >
                  <path
                    stroke-linecap="round"
                    stroke-linejoin="round"
                    stroke-width="2"
                    d="M13 16h-1v-4h-1m1-4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z"
                  />
                </svg>
              </span>
            </template>
            <span class="mb-2 block font-medium">{{ cacheDetailLabel() }}</span>
            <span class="flex items-center justify-between gap-3 text-gray-300">
              <span>{{ t('usage.cacheCreationTokensLabel') }}</span>
              <span class="tabular-nums">
                {{ formatTokens(stats?.total_cache_creation_tokens || 0) }}
              </span>
            </span>
            <span class="mt-1 flex items-center justify-between gap-3 text-gray-300">
              <span>{{ t('usage.cacheReadTokensLabel') }}</span>
              <span class="tabular-nums">
                {{ formatTokens(stats?.total_cache_read_tokens || 0) }}
              </span>
            </span>
          </HelpTooltip>
        </p>
      </div>
    </div>
    <div class="stat-card !gap-3 !p-4 sm:!gap-4 sm:!p-5">
      <div class="stat-icon shrink-0 bg-emerald-100 text-emerald-600 dark:bg-emerald-900/30 dark:text-emerald-300">
        <Icon name="dollar" size="md" />
      </div>
      <div class="min-w-0 flex-1">
        <p class="stat-label">{{ t('usage.totalCost') }}</p>
        <p data-test="usage-total-cost-value" class="stat-value !text-lg text-emerald-600 min-[430px]:!text-xl sm:!text-2xl dark:text-emerald-300">
          ${{ (stats?.total_actual_cost || 0).toFixed(4) }}
        </p>
        <p class="text-xs text-gray-500 dark:text-gray-400">
          <template v-if="showAccountCost && totalAccountCost != null">
            <span class="text-orange-500">{{ t('usage.accountCost') }} ${{ totalAccountCost.toFixed(4) }}</span>
            <span> · </span>
          </template>
          <span>
            {{ t('usage.standardCost') }}
            <span :class="{ 'line-through': strikeStandardCost }">${{ (stats?.total_cost || 0).toFixed(4) }}</span>
          </span>
        </p>
      </div>
    </div>
    <div class="stat-card !gap-3 !p-4 sm:!gap-4 sm:!p-5">
      <div class="stat-icon shrink-0 bg-violet-100 text-violet-600 dark:bg-violet-900/30 dark:text-violet-300">
        <Icon name="clock" size="md" />
      </div>
      <div class="min-w-0">
        <p class="stat-label">{{ t('usage.avgDuration') }}</p>
        <p class="stat-value !text-xl sm:!text-2xl">{{ formatDuration(stats?.average_duration_ms || 0) }}</p>
      </div>
    </div>
  </div>
  </section>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import type { AdminUsageStatsResponse } from '@/api/admin/usage'
import type { UsageStatsResponse } from '@/types'
import Icon from '@/components/icons/Icon.vue'
import { formatTokenCount } from '@/utils/format'
import HelpTooltip from '@/components/common/HelpTooltip.vue'
import { PStat } from '@/components/passion'

const props = withDefaults(defineProps<{
  stats: (AdminUsageStatsResponse | UsageStatsResponse) | null
  alwaysExpanded?: boolean
  showAccountCost?: boolean
  strikeStandardCost?: boolean
  passion?: boolean
}>(), {
  showAccountCost: true,
  strikeStandardCost: false,
})

const { t } = useI18n()

const storageKey = computed(() => `usage-stats-expanded:${props.showAccountCost ? 'admin' : 'user'}`)
const statsExpanded = ref(readExpanded())
function readExpanded() {
  try { return localStorage.getItem(storageKey.value) === 'true' } catch { return false }
}
function toggleStats() {
  statsExpanded.value = !statsExpanded.value
  try { localStorage.setItem(storageKey.value, String(statsExpanded.value)) } catch { /* Storage may be unavailable. */ }
}

const totalAccountCost = computed(() => {
  const stats = props.stats as (AdminUsageStatsResponse & { total_account_cost?: number }) | null
  return stats?.total_account_cost ?? null
})
const showAccountCost = computed(() => props.showAccountCost)
const strikeStandardCost = computed(() => props.strikeStandardCost)

const formatDuration = (ms: number) =>
  ms < 1000 ? `${ms.toFixed(0)}ms` : `${(ms / 1000).toFixed(2)}s`

const formatTokens = (value: number) => {
  return formatTokenCount(value)
}

const cacheLabel = () => t('usage.cacheTotal')
const cacheDetailLabel = () => t('usage.cacheBreakdown')
</script>
<style scoped>
.passion-usage-stats { display: grid; grid-template-columns: repeat(4, minmax(0, 1fr)); gap: 20px; padding-block: 8px 24px; border-bottom: 1px solid var(--p-color-border-subtle); }
.passion-usage-stats > * { min-width: 0; }
.passion-usage-stats :deep(.p-stat dd:first-of-type) { font-size: 22px; overflow-wrap: anywhere; }
.passion-usage-stats :deep(.p-stat dd + dd), .usage-summary-detail, .usage-cache-detail { margin-top: 6px; color: var(--p-color-text-secondary); font: var(--p-type-label); overflow-wrap: anywhere; }
.usage-cache-detail summary { width: fit-content; min-height: 32px; cursor: pointer; padding-block: 6px; }
.usage-cache-detail summary:focus-visible { outline: 2px solid var(--p-color-focus); outline-offset: 2px; }
.usage-cache-detail dl { display: grid; gap: 8px; }
.usage-cache-detail dl > div { display: flex; flex-wrap: wrap; justify-content: space-between; gap: 8px; }
.usage-cache-detail dd { margin: 0; font-variant-numeric: tabular-nums; }
.usage-stats-toggle { display: flex; width: 100%; align-items: center; justify-content: space-between; padding: 0.75rem 0; font-weight: 500; }
@media (max-width: 1023px) { .passion-usage-stats { grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 20px 16px; } }
@media (max-width: 639px) { .usage-cache-detail summary { min-height: 44px; padding-block: 12px; } .passion-usage-stats :deep(.p-stat dd:first-of-type) { font-size: 20px; } }
@media (min-width: 640px) {
  .usage-stats-toggle { display: none; }
  .usage-stats-grid { display: grid !important; }
}
</style>
