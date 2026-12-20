<template>
  <section class="dashboard-recent">
    <header><h2>{{ t('dashboard.recentUsage') }}</h2><span>{{ t('dashboard.last7Days') }}</span>
      <RouterLink to="/usage">{{ t('dashboard.viewAllUsage') }} <PIcon name="arrowRight" size="small" /></RouterLink>
    </header>
    <PSkeleton v-if="loading" :lines="5" animated />
    <PErrorState v-else-if="error" :title="t('dashboard.unavailable')" :message="t('common.tryAgain')"
      retryable :retry-label="t('common.retry')" @retry="$emit('retry')" />
    <PEmptyState v-else-if="!data.length" illustration="empty" :title="t('dashboard.noUsageRecords')" />
    <ul v-else>
      <li v-for="log in data" :key="log.id" class="dashboard-recent-row">
        <PlatformIcon :platform="log.group?.platform" size="sm" :class="platformIconClass(log.group?.platform || '')" />
        <div><p>{{ log.model }}</p><time :datetime="log.created_at">{{ formatDateTime(log.created_at) }}</time></div>
        <div class="dashboard-recent-cost">
          <strong :title="t('dashboard.actual')">${{ log.actual_cost.toFixed(4) }}</strong>
          <span :title="t('dashboard.standard')"> / ${{ log.total_cost.toFixed(4) }}</span>
          <p>{{ (log.input_tokens + log.output_tokens).toLocaleString() }} tokens</p>
        </div>
      </li>
    </ul>
  </section>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { PEmptyState, PErrorState, PIcon, PSkeleton } from '@/components/passion'
import PlatformIcon from '@/components/common/PlatformIcon.vue'
import { platformIconClass } from '@/utils/platformColors'
import { formatDateTime } from '@/utils/format'
import type { UsageLog } from '@/types'

defineProps<{ data: UsageLog[]; loading: boolean; error?: boolean }>()
defineEmits<{ retry: [] }>()
const { t } = useI18n()
</script>

<style scoped>
header, a { display: flex; align-items: center; gap: var(--p-space-8); }
a { color: var(--p-color-brand); margin-inline-start: auto; min-height: var(--p-size-touch-target); }
.dashboard-recent-row { display: grid; grid-template-columns: auto minmax(0, 1fr) fit-content(48%); align-items: center; gap: var(--p-space-12); padding-block: var(--p-space-12); border-bottom: 1px solid var(--p-color-border-subtle); }
header span, time, .dashboard-recent-cost { color: var(--p-color-text-secondary); font: var(--p-type-caption); }
.dashboard-recent-cost { text-align: end; font-variant-numeric: tabular-nums; }
strong { color: var(--p-color-text); font-size: 0.875rem; }
@media (max-width: 479px) { header { flex-wrap: wrap; } .dashboard-recent-cost span { display: block; } }
</style>
