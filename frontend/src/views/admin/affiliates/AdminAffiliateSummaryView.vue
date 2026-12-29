<template>
  <AppLayout>
    <TablePageLayout passion>
      <template #header>
        <PPageHeader :title="t('nav.affiliateSummary')" />
      </template>
      <template #filters>
        <PListToolbar class="aff-toolbar" :filter-label="t('common.filter')">
          <template #search>
            <PSearchInput v-model="filters.search" :clear-label="t('common.clear')"
              :label="t('admin.affiliates.summary.searchPlaceholder')"
              :placeholder="t('admin.affiliates.summary.searchPlaceholder')" @search="search" />
          </template>
          <template #actions>
            <PIconButton icon="refresh" :label="t('common.refresh')" :loading="loading" @click="loadSummaries" />
          </template>
          <template #secondary><p class="aff-sort">{{ t('admin.affiliates.summary.sortHint') }}</p></template>
        </PListToolbar>
      </template>

      <template #table>
        <PErrorState v-if="errorMessage" role="alert" :title="t('common.error')" :message="errorMessage"
          retryable :retry-label="t('common.retry')" @retry="loadSummaries" />
        <PDataTable v-else
          :columns="columns"
          :rows="summaries"
          row-key="inviter_id"
          :caption="t('nav.affiliateSummary')"
          :desktop-from="768"
          mobile-layout="records"
          :sort="tableSort"
          :loading="loading"
          @update:sort="handleSort"
        >
          <template #empty>
            <PEmptyState :title="t('common.noData')" :illustration="filters.search ? 'search' : 'empty'">
              <template v-if="filters.search" #action>
                <PButton @click="resetFilters">{{ t('common.reset') }}</PButton>
              </template>
            </PEmptyState>
          </template>
          <template #cell-inviter="{ row }">
            <div class="min-w-0 space-y-0.5 text-left">
              <div class="font-mono text-xs text-gray-500 dark:text-dark-400">#{{ row.inviter_id }}</div>
              <div class="max-w-56 truncate text-sm font-medium text-gray-900 dark:text-white">
                {{ row.inviter_email || '-' }}
              </div>
              <div class="max-w-56 truncate text-xs text-gray-500 dark:text-dark-400">
                {{ row.inviter_username || '-' }} · {{ row.aff_code || '-' }}
              </div>
            </div>
          </template>
          <template #cell-invited_count="{ row }">
            <strong class="aff-total">{{ row.invited_count }}</strong>
          </template>
          <template #cell-qualified_invitee_count="{ row }">
            <span class="aff-qualified">{{ row.qualified_invitee_count }}</span>
          </template>
          <template #cell-total_rebate="{ row }">
            <AmountText :value="row.total_rebate" strong />
          </template>
          <template #cell-available_quota="{ row }">
            <AmountText :value="row.available_quota" />
          </template>
          <template #cell-transferred_amount="{ row }">
            <AmountText :value="row.transferred_amount" />
          </template>
          <template #cell-rebate_record_count="{ row }">
            <span class="tabular-nums">{{ row.rebate_record_count }}</span>
          </template>
          <template #cell-last_invited_at="{ row }">
            <span class="text-sm text-gray-600 dark:text-dark-300">{{ formatDateTime(row.last_invited_at) }}</span>
          </template>
          <template #cell-actions="{ row }">
            <div class="aff-actions">
              <PButton size="compact"
                data-test="view-invite-records"
                @click="openRecords('invites', row.inviter_email)"
              >
                {{ t('admin.affiliates.summary.viewInvites') }}
              </PButton>
              <PButton size="compact"
                data-test="view-rebate-records"
                @click="openRecords('rebates', row.inviter_email)"
              >
                {{ t('admin.affiliates.summary.viewRebates') }}
              </PButton>
            </div>
          </template>
        </PDataTable>
      </template>

      <template #pagination>
        <Pagination passion :loading="loading"
          v-if="pagination.total > 0 && !errorMessage"
          :page="pagination.page"
          :total="pagination.total"
          :page-size="pagination.page_size"
          @update:page="handlePageChange"
          @update:pageSize="handlePageSizeChange"
        />
      </template>
    </TablePageLayout>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, defineComponent, h, onMounted, reactive } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import AppLayout from '@/components/layout/AppLayout.vue'
import TablePageLayout from '@/components/layout/TablePageLayout.vue'
import Pagination from '@/components/common/Pagination.vue'
import { PButton, PDataTable, PEmptyState, PErrorState, PIconButton, PListToolbar, PPageHeader, PSearchInput, type PDataTableColumn, type PDataTableSort } from '@/components/passion'
import { useAffiliateList } from './useAffiliateList'
import { affiliatesAPI, type AffiliateInviterSummary, type ListAffiliateRecordsParams } from '@/api/admin/affiliates'
import { formatDateTime as formatDisplayDateTime } from '@/utils/format'

const { t } = useI18n()
const router = useRouter()
const filters = reactive({ search: '' })
const pagination = reactive({ page: 1, page_size: 20, total: 0 })
const sortStorageKey = 'admin-affiliate-summary-table-sort'
const sortableKeys = new Set([
  'inviter',
  'invited_count',
  'qualified_invitee_count',
  'total_rebate',
  'available_quota',
  'transferred_amount',
  'rebate_record_count',
  'last_invited_at',
])

function loadInitialSortState(): { sort_by: string; sort_order: 'asc' | 'desc' } {
  const fallback = { sort_by: 'invited_count', sort_order: 'desc' as 'asc' | 'desc' }
  if (typeof window === 'undefined') return fallback
  try {
    const raw = localStorage.getItem(sortStorageKey)
    if (!raw) return fallback
    const parsed = JSON.parse(raw) as { key?: string; order?: string }
    if (typeof parsed.key !== 'string' || !sortableKeys.has(parsed.key)) return fallback
    return {
      sort_by: parsed.key,
      sort_order: parsed.order === 'asc' ? 'asc' : 'desc',
    }
  } catch {
    return fallback
  }
}

const sortState = reactive(loadInitialSortState())
const tableSort = computed<PDataTableSort>(() => ({
  key: sortState.sort_by,
  direction: sortState.sort_order,
}))

const columns = computed<PDataTableColumn<AffiliateInviterSummary>[]>(() => [
  { key: 'inviter', label: t('admin.affiliates.summary.inviter'), sortable: true, mobileRole: 'identity' },
  { key: 'invited_count', label: t('admin.affiliates.summary.invitedCount'), sortable: true, mobileRole: 'summary' },
  { key: 'qualified_invitee_count', label: t('admin.affiliates.summary.qualifiedCount'), sortable: true, mobileRole: 'summary' },
  { key: 'total_rebate', label: t('admin.affiliates.summary.totalRebate'), sortable: true, mobileRole: 'summary' },
  { key: 'available_quota', label: t('admin.affiliates.summary.availableQuota'), sortable: true, mobileRole: 'summary' },
  { key: 'transferred_amount', label: t('admin.affiliates.summary.transferredAmount'), sortable: true, mobileRole: 'detail' },
  { key: 'rebate_record_count', label: t('admin.affiliates.summary.rebateRecordCount'), sortable: true, mobileRole: 'detail' },
  { key: 'last_invited_at', label: t('admin.affiliates.summary.lastInvitedAt'), sortable: true, mobileRole: 'detail' },
  { key: 'actions', label: t('common.actions'), mobileRole: 'actions' },
])

function buildParams(): ListAffiliateRecordsParams {
  return {
    page: pagination.page,
    page_size: pagination.page_size,
    search: filters.search.trim() || undefined,
    sort_by: sortState.sort_by,
    sort_order: sortState.sort_order,
  }
}

const { items: summaries, loading, errorMessage, load: loadSummaries, search, reloadFromFirstPage } = useAffiliateList<AffiliateInviterSummary>(
  () => affiliatesAPI.listInviterSummaries(buildParams()), pagination,
)

function resetFilters() {
  filters.search = ''
  reloadFromFirstPage()
}

function handleSort(sort: PDataTableSort | null) {
  sortState.sort_by = sort?.key ?? 'invited_count'
  sortState.sort_order = sort?.direction ?? 'desc'
  try {
    localStorage.setItem(sortStorageKey, JSON.stringify({ key: sortState.sort_by, order: sortState.sort_order }))
  } catch {
    // Sorting still works when the browser blocks local storage.
  }
  reloadFromFirstPage()
}

function handlePageChange(page: number) {
  pagination.page = page
  void loadSummaries()
}

function handlePageSizeChange(pageSize: number) {
  pagination.page_size = pageSize
  reloadFromFirstPage()
}

function openRecords(type: 'invites' | 'rebates', email: string) {
  void router.push({
    path: `/admin/affiliates/${type}`,
    query: { search: email },
  })
}

function formatAmount(value: number | null | undefined): string {
  return Number(value || 0).toFixed(2)
}

function formatDateTime(value: string | null | undefined): string {
  return value ? formatDisplayDateTime(value) : '-'
}

const AmountText = defineComponent({
  props: {
    value: { type: Number, default: 0 },
    strong: { type: Boolean, default: false },
  },
  setup(props) {
    return () => h('span', {
      class: props.strong
        ? 'font-semibold tabular-nums text-emerald-600 dark:text-emerald-400'
        : 'tabular-nums text-gray-900 dark:text-white',
    }, `$${formatAmount(props.value)}`)
  },
})

onMounted(() => {
  void loadSummaries()
})
</script>

<style scoped>
.aff-toolbar { gap: var(--p-space-8); }
.aff-toolbar :deep(.p-search) { flex: 1 1 10rem; min-width: 0; }
.aff-sort { color: var(--p-color-text-secondary); font: var(--p-type-caption); }
.aff-actions { display: flex; gap: var(--p-space-8); flex-wrap: wrap; }
@media (pointer: coarse) {
  .aff-actions .p-button { min-height: var(--p-size-touch-target); }
}
.aff-total { font: var(--p-type-section); color: var(--p-color-brand); }
.aff-qualified { font-weight: 600; color: var(--p-color-success); }
</style>
