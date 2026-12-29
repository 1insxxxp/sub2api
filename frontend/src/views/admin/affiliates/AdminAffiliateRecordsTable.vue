<template>
  <AppLayout>
    <TablePageLayout passion class="aff-records">
      <template #header>
        <PPageHeader :title="pageTitle" />
      </template>
      <template #filters>
        <PListToolbar class="aff-toolbar" :filter-label="t('common.filter')" :active-filters="activeDates">
          <template #search>
            <PSearchInput v-model="filters.search" :clear-label="t('common.clear')"
              :label="t('admin.affiliates.records.searchPlaceholder')"
              :placeholder="t('admin.affiliates.records.searchPlaceholder')" @search="search" />
          </template>
          <template #actions>
            <PIconButton icon="refresh" :label="t('common.refresh')" :loading="loading" @click="loadRecords" />
            <PButton v-if="props.type === 'transfers'" variant="primary" data-test="affiliate-withdraw-open" @click="withdrawDialog = true">
              {{ t('admin.affiliates.withdraw.button') }}
            </PButton>
          </template>
          <template #filters>
            <label class="aff-date">{{ t('admin.affiliates.records.startAt') }}
              <PInput v-model="filters.start_at" type="date" @change="reloadFromFirstPage" />
            </label>
            <label class="aff-date">{{ t('admin.affiliates.records.endAt') }}
              <PInput v-model="filters.end_at" type="date" @change="reloadFromFirstPage" />
            </label>
            <PButton :disabled="!activeDates" @click="resetDates">{{ t('common.reset') }}</PButton>
          </template>
        </PListToolbar>
      </template>

      <template #table>
        <PErrorState v-if="errorMessage" role="alert" :title="t('common.error')" :message="errorMessage"
          retryable :retry-label="t('common.retry')" @retry="loadRecords" />
        <PDataTable v-else
          :columns="columns"
          :rows="records"
          :row-key="recordKey"
          :caption="pageTitle"
          :desktop-from="768"
          mobile-layout="records"
          :mobile-subtitle="mobileSubtitleKey"
          :sort="tableSort"
          :loading="loading"
          @update:sort="handleSort"
        >
          <template #empty>
            <PEmptyState :title="t('common.noData')" :illustration="filters.search || activeDates ? 'search' : 'empty'">
              <template v-if="filters.search || activeDates" #action>
                <PButton @click="resetFilters">{{ t('common.reset') }}</PButton>
              </template>
            </PEmptyState>
          </template>
          <template #cell-inviter="{ row }">
            <div>
              <UserCell
                :id="row.inviter_id"
                :email="row.inviter_email"
                :username="row.inviter_username"
                :clickable="props.type !== 'transfers'"
                @open="openUserOverview"
              />
              <div
                v-if="props.type === 'invites'"
                data-test="mobile-inviter-tier"
                class="mt-2 border-t border-gray-100 pt-1.5 text-xs text-gray-500 dark:border-dark-700 dark:text-dark-400 md:hidden"
              >
                {{ t('admin.affiliates.records.automaticTier') }}:
                <span class="font-medium text-gray-800 dark:text-gray-200">{{ tierLabel(row.automatic_level) }}</span>
              </div>
            </div>
          </template>
          <template #cell-invitee="{ row }">
            <div>
              <span v-if="row.invitee_id == null" class="text-sm text-gray-400 dark:text-dark-500">-</span>
              <UserCell
                v-else
                :id="row.invitee_id"
                :email="row.invitee_email"
                :username="row.invitee_username"
                :clickable="props.type !== 'transfers'"
                @open="openUserOverview"
              />
              <div
                v-if="props.type === 'invites'"
                data-test="mobile-invitee-qualification"
                class="mt-2 border-t border-gray-100 pt-1.5 text-xs text-gray-500 dark:border-dark-700 dark:text-dark-400 md:hidden"
              >
                <div :class="row.qualified ? 'text-emerald-600 dark:text-emerald-400' : ''">
                  {{ formatInviteQualification(row.qualified) }}
                </div>
                <div>{{ formatQualifiedInviteeSummary(row.qualified_invitee_count, row.invited_count) }}</div>
              </div>
            </div>
          </template>
          <template #cell-user="{ row }">
            <UserCell
              :id="row.user_id"
              :email="row.user_email"
              :username="row.username"
              :clickable="true"
              @open="openUserOverview"
            />
          </template>
          <template #cell-aff_code="{ row }">
            <span class="font-mono text-sm text-gray-700 dark:text-gray-300">{{ row.aff_code || '-' }}</span>
          </template>
          <template #cell-tier="{ row }">
            <span class="text-sm font-medium text-gray-900 dark:text-white">{{ tierLabel(row.automatic_level) }}</span>
          </template>
          <template #cell-qualified="{ row }">
            <div class="space-y-0.5 text-sm">
              <span :class="row.qualified ? 'text-emerald-600 dark:text-emerald-400' : 'text-gray-500 dark:text-dark-400'">
                {{ formatInviteQualification(row.qualified) }}
              </span>
              <div class="text-xs text-gray-500 dark:text-dark-400">{{ formatQualifiedInviteeSummary(row.qualified_invitee_count, row.invited_count) }}</div>
            </div>
          </template>
          <template #cell-rate="{ row }">
            <div data-test="invite-rate-details" class="aff-rates">
              <div>{{ t('admin.affiliates.records.effectiveRate') }}
                <strong data-test="rate-value">{{ formatPercent(row.effective_rebate_rate_percent) }}</strong>
              </div>
              <div>{{ t('admin.affiliates.records.customOverride') }}
                <span data-test="rate-value" class="aff-override">
                  {{ row.custom_rebate_rate_percent == null ? '-' : formatPercent(row.custom_rebate_rate_percent) }}
                </span>
              </div>
            </div>
          </template>
          <template #cell-order="{ row }">
            <span v-if="row.order_id == null" class="text-sm text-gray-400 dark:text-dark-500">-</span>
            <div v-else class="space-y-0.5">
              <div class="font-mono text-sm text-gray-900 dark:text-white">#{{ row.order_id }}</div>
              <div class="max-w-56 truncate text-sm text-gray-500 dark:text-dark-400">{{ row.out_trade_no }}</div>
            </div>
          </template>
          <template #cell-payment_type="{ row }">
            <template v-if="row.payment_type">{{ t('payment.methods.' + row.payment_type, row.payment_type) }}</template>
            <span v-else class="text-sm text-gray-400 dark:text-dark-500">-</span>
          </template>
          <template #cell-order_status="{ row }">
            <OrderStatusBadge v-if="row.order_status" :status="row.order_status" passion />
            <span v-else class="text-sm text-gray-400 dark:text-dark-500">-</span>
          </template>
          <template #cell-total_rebate="{ row }">
            <AmountText :value="row.total_rebate" />
          </template>
          <template #cell-order_amount="{ row }">
            <NullableAmountText :value="row.order_amount" />
          </template>
          <template #cell-pay_amount="{ row }">
            <span v-if="row.pay_amount == null" class="text-sm text-gray-400 dark:text-dark-500">-</span>
            <span v-else class="text-sm text-gray-900 dark:text-white">¥{{ formatAmount(row.pay_amount) }}</span>
          </template>
          <template #cell-rebate_amount="{ row }">
            <AmountText :value="row.rebate_amount" strong />
            <span v-if="row.rebate_amount < 0" class="aff-clawback">{{ t('admin.affiliates.records.refundClawback') }}</span>
          </template>
          <template #cell-action="{ row }">
            <PStatusBadge :tone="row.action === 'withdraw' ? 'warning' : 'brand'" :label="outflowTypeLabel(row.action)" />
          </template>
          <template #cell-amount="{ row }">
            <AmountText :value="row.amount" strong />
          </template>
          <template #cell-balance_after="{ row }">
            <NullableAmountText :value="row.balance_after" />
          </template>
          <template #cell-available_quota_after="{ row }">
            <NullableAmountText :value="row.available_quota_after" />
          </template>
          <template #cell-frozen_quota_after="{ row }">
            <NullableAmountText :value="row.frozen_quota_after" />
          </template>
          <template #cell-history_quota_after="{ row }">
            <NullableAmountText :value="row.history_quota_after" />
          </template>
          <template #cell-created_at="{ row }">
            <span class="text-sm text-gray-700 dark:text-gray-300">{{ formatDateTime(row.created_at) }}</span>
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

    <AffiliateOfflineWithdrawDialog
      v-if="props.type === 'transfers'"
      :show="withdrawDialog"
      @close="withdrawDialog = false"
      @success="handleWithdrawSuccess"
    />

    <PDialog
      :open="overviewDialog"
      :title="t('admin.affiliates.overview.title')"
      :close-label="t('common.close')"
      width="normal"
      @update:open="overviewDialog = $event"
    >
      <div v-if="overviewLoading" class="flex justify-center py-8">
        <div class="h-6 w-6 animate-spin rounded-full border-2 border-primary-500 border-t-transparent"></div>
      </div>
      <div v-else-if="selectedOverview" class="space-y-4">
        <div class="admin-form-section !space-y-1 !p-4">
          <div class="font-mono text-sm text-gray-900 dark:text-white">#{{ selectedOverview.user_id }}</div>
          <div class="mt-1 text-sm font-medium text-gray-900 dark:text-white">{{ selectedOverview.email || '-' }}</div>
          <div class="mt-0.5 text-sm text-gray-500 dark:text-dark-400">{{ selectedOverview.username || '-' }}</div>
        </div>
        <div class="grid gap-3 sm:grid-cols-2">
          <OverviewStat :label="t('admin.affiliates.overview.affCode')" :value="selectedOverview.aff_code || '-'" mono />
          <OverviewStat :label="t('admin.affiliates.overview.rebateRate')" :value="formatPercent(selectedOverview.rebate_rate_percent)" />
          <OverviewStat :label="t('admin.affiliates.overview.invitedCount')" :value="String(selectedOverview.invited_count)" />
          <OverviewStat :label="t('admin.affiliates.overview.rebatedInviteeCount')" :value="String(selectedOverview.rebated_invitee_count)" />
          <OverviewStat :label="t('admin.affiliates.overview.automaticTier')" :value="tierLabel(selectedOverview.automatic_level)" />
          <OverviewStat :label="t('admin.affiliates.overview.qualifiedInvitees')" :value="formatOverviewQualifiedInviteeSummary(selectedOverview.qualified_invitee_count, selectedOverview.invited_count)" />
          <OverviewStat :label="t('admin.affiliates.overview.automaticRate')" :value="formatPercent(selectedOverview.automatic_rebate_rate_percent)" />
          <OverviewStat :label="t('admin.affiliates.overview.customOverride')" :value="selectedOverview.has_custom_rebate_rate ? formatPercent(selectedOverview.custom_rebate_rate_percent) : t('admin.affiliates.overview.none')" />
          <OverviewStat :label="t('admin.affiliates.overview.effectiveRate')" :value="formatPercent(selectedOverview.effective_rebate_rate_percent)" />
          <OverviewStat :label="t('admin.affiliates.overview.availableQuota')" :value="'$' + formatAmount(selectedOverview.available_quota)" />
          <OverviewStat :label="t('admin.affiliates.overview.historyQuota')" :value="'$' + formatAmount(selectedOverview.history_quota)" />
        </div>
      </div>
    </PDialog>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, defineComponent, h, onMounted, reactive, ref, type PropType } from 'vue'
import { useI18n } from 'vue-i18n'
import { normalizeAffiliateTier } from '@/config/affiliateTierPresentation'
import AppLayout from '@/components/layout/AppLayout.vue'
import TablePageLayout from '@/components/layout/TablePageLayout.vue'
import Pagination from '@/components/common/Pagination.vue'
import { PButton, PDataTable, PDialog, PEmptyState, PErrorState, PIconButton, PListToolbar, PPageHeader, PSearchInput, PInput, PStatusBadge, type PDataTableColumn, type PDataTableSort } from '@/components/passion'
import { useAffiliateList } from './useAffiliateList'
import OrderStatusBadge from '@/components/payment/OrderStatusBadge.vue'
import AffiliateOfflineWithdrawDialog from './AffiliateOfflineWithdrawDialog.vue'
import { useAppStore } from '@/stores/app'
import { affiliatesAPI, type AffiliateInviteRecord, type AffiliateRebateRecord, type AffiliateTransferRecord, type AffiliateUserOverview, type ListAffiliateRecordsParams } from '@/api/admin/affiliates'
import type { PaginatedResponse } from '@/types'
import { extractI18nErrorMessage } from '@/utils/apiError'
import { formatDateTime as formatDisplayDateTime } from '@/utils/format'

type RecordType = 'invites' | 'rebates' | 'transfers'
type AffiliateRecord = AffiliateInviteRecord | AffiliateRebateRecord | AffiliateTransferRecord

const props = defineProps<{
  type: RecordType
}>()

const { t } = useI18n()
const pageTitle = computed(() => t({
  invites: 'nav.affiliateInviteRecords',
  rebates: 'nav.affiliateRebateRecords',
  transfers: 'nav.affiliateTransferRecords',
}[props.type]))
const appStore = useAppStore()
const initialSearch = typeof window === 'undefined'
  ? ''
  : new URLSearchParams(window.location.search).get('search') || ''
const filters = reactive({ search: initialSearch, start_at: '', end_at: '' })
const pagination = reactive({ page: 1, page_size: 20, total: 0 })
const overviewDialog = ref(false)
const overviewLoading = ref(false)
const selectedOverview = ref<AffiliateUserOverview | null>(null)
const withdrawDialog = ref(false)

const mobileSubtitleKey = computed(() => ({
  invites: 'inviter',
  rebates: 'invitee',
  transfers: 'action',
}[props.type]))

const columns = computed<PDataTableColumn<AffiliateRecord>[]>(() => {
  const mobileRoles: Record<string, PDataTableColumn<AffiliateRecord>['mobileRole']> = {
    ...(props.type === 'invites'
      ? { invitee: 'identity', rate: 'summary', total_rebate: 'summary', created_at: 'summary' }
      : props.type === 'rebates'
        ? { order: 'identity', order_status: 'status', order_amount: 'summary', rebate_amount: 'summary', created_at: 'summary' }
        : { user: 'identity', amount: 'summary', balance_after: 'summary', created_at: 'summary' }),
  }
  if (props.type === 'invites') {
    return [
      { key: 'inviter', label: t('admin.affiliates.records.inviter'), sortable: true },
      { key: 'invitee', label: t('admin.affiliates.records.invitee'), sortable: true },
      { key: 'aff_code', label: t('admin.affiliates.records.affCode'), sortable: true },
      { key: 'tier', label: t('admin.affiliates.records.automaticTier') },
      { key: 'qualified', label: t('admin.affiliates.records.qualifiedInvitees') },
      { key: 'rate', label: t('admin.affiliates.records.effectiveRate') },
      { key: 'total_rebate', label: t('admin.affiliates.records.totalRebate'), sortable: true },
      { key: 'created_at', label: t('admin.affiliates.records.invitedAt'), sortable: true },
    ].map(column => ({
      ...column,
      mobileRole: ['aff_code', 'tier', 'qualified'].includes(column.key)
        ? 'hidden'
        : mobileRoles[column.key] ?? 'detail',
    }))
  }
  if (props.type === 'rebates') {
    return [
      { key: 'order', label: t('admin.affiliates.records.order'), sortable: true },
      { key: 'inviter', label: t('admin.affiliates.records.inviter'), sortable: true },
      { key: 'invitee', label: t('admin.affiliates.records.invitee'), sortable: true },
      { key: 'order_amount', label: t('admin.affiliates.records.orderAmount'), sortable: true },
      { key: 'pay_amount', label: t('admin.affiliates.records.payAmount'), sortable: true },
      { key: 'rebate_amount', label: t('admin.affiliates.records.rebateAmount') },
      { key: 'payment_type', label: t('admin.affiliates.records.paymentType'), sortable: true },
      { key: 'order_status', label: t('admin.affiliates.records.orderStatus'), sortable: true },
      { key: 'created_at', label: t('admin.affiliates.records.rebatedAt'), sortable: true },
    ].map(column => ({ ...column, mobileRole: mobileRoles[column.key] ?? 'detail' }))
  }
  return [
    { key: 'user', label: t('admin.affiliates.records.user'), sortable: true },
    { key: 'action', label: t('admin.affiliates.records.outflowType'), sortable: true },
    { key: 'amount', label: t('admin.affiliates.records.transferAmount'), sortable: true },
    { key: 'balance_after', label: t('admin.affiliates.records.balanceAfter'), sortable: true },
    { key: 'available_quota_after', label: t('admin.affiliates.records.availableQuotaAfter'), sortable: true },
    { key: 'frozen_quota_after', label: t('admin.affiliates.records.frozenQuotaAfter'), sortable: true },
    { key: 'history_quota_after', label: t('admin.affiliates.records.historyQuotaAfter'), sortable: true },
    { key: 'created_at', label: t('admin.affiliates.records.transferredAt'), sortable: true },
  ].map(column => ({ ...column, mobileRole: mobileRoles[column.key] ?? 'detail' }))
})

const sortStorageKey = computed(() => `admin-affiliate-${props.type}-table-sort`)
const tableSort = computed<PDataTableSort | null>(() => ({
  key: sortState.sort_by,
  direction: sortState.sort_order,
}))

function recordKey(row: AffiliateRecord): string | number {
  if ('ledger_id' in row) return row.ledger_id
  if ('order_id' in row && row.order_id !== null) return row.order_id
  return `${'inviter_id' in row ? row.inviter_id : 0}:${'invitee_id' in row ? row.invitee_id ?? 0 : 0}:${row.created_at}`
}

function loadInitialSortState(): { sort_by: string; sort_order: 'asc' | 'desc' } {
  const fallback = { sort_by: 'created_at', sort_order: 'desc' as 'asc' | 'desc' }
  try {
    const raw = localStorage.getItem(sortStorageKey.value)
    if (!raw) return fallback
    const parsed = JSON.parse(raw) as { key?: string; order?: string }
    const key = typeof parsed.key === 'string' ? parsed.key : ''
    if (!columns.value.some((column) => column.key === key && column.sortable)) return fallback
    return {
      sort_by: key,
      sort_order: parsed.order === 'asc' ? 'asc' : 'desc',
    }
  } catch {
    return fallback
  }
}

const sortState = reactive(loadInitialSortState())

function userTimezone(): string {
  try {
    return Intl.DateTimeFormat().resolvedOptions().timeZone
  } catch {
    return 'UTC'
  }
}

function buildParams(): ListAffiliateRecordsParams {
  return {
    page: pagination.page,
    page_size: pagination.page_size,
    search: filters.search.trim() || undefined,
    start_at: filters.start_at || undefined,
    end_at: filters.end_at || undefined,
    sort_by: sortState.sort_by,
    sort_order: sortState.sort_order,
    timezone: userTimezone(),
  }
}

async function fetchRecords(params: ListAffiliateRecordsParams): Promise<PaginatedResponse<AffiliateRecord>> {
  if (props.type === 'invites') {
    return affiliatesAPI.listInviteRecords(params)
  }
  if (props.type === 'rebates') {
    return affiliatesAPI.listRebateRecords(params)
  }
  return affiliatesAPI.listTransferRecords(params)
}

const { items: records, loading, errorMessage, load: loadRecords, search, reloadFromFirstPage } = useAffiliateList<AffiliateRecord>(
  () => fetchRecords(buildParams()), pagination,
)

const activeDates = computed(() => Number(!!filters.start_at) + Number(!!filters.end_at))

function resetDates() {
  filters.start_at = ''
  filters.end_at = ''
  reloadFromFirstPage()
}

function resetFilters() {
  filters.search = ''
  resetDates()
}

function handlePageChange(page: number) {
  pagination.page = page
  void loadRecords()
}

function handlePageSizeChange(size: number) {
  pagination.page_size = size
  pagination.page = 1
  void loadRecords()
}

function handleSort(sort: PDataTableSort | null) {
  sortState.sort_by = sort?.key ?? 'created_at'
  sortState.sort_order = sort?.direction ?? 'desc'
  try {
    localStorage.setItem(sortStorageKey.value, JSON.stringify({ key: sortState.sort_by, order: sortState.sort_order }))
  } catch {
    // Sorting still works when the browser blocks local storage.
  }
  pagination.page = 1
  void loadRecords()
}

function handleWithdrawSuccess() {
  withdrawDialog.value = false
  reloadFromFirstPage()
}

function outflowTypeLabel(action: string | null | undefined): string {
  return action === 'withdraw'
    ? t('admin.affiliates.outflowTypes.withdraw')
    : t('admin.affiliates.outflowTypes.transfer')
}

function formatAmount(value: number | null | undefined): string {
  return Number(value || 0).toFixed(2)
}

function formatPercent(value: number | null | undefined): string {
  const rounded = Math.round(Number(value || 0) * 100) / 100
  return `${Number.isInteger(rounded) ? rounded.toString() : rounded.toString()}%`
}

function tierLabel(level: AffiliateInviteRecord['automatic_level']): string {
  return t(`admin.affiliates.tiers.${normalizeAffiliateTier(level)}`)
}

function normalizeCount(value: number): number {
  return Number(value || 0)
}

function formatInviteQualification(qualified: boolean): string {
  return t(`admin.affiliates.records.${qualified ? 'qualifiedInvite' : 'unqualifiedInvite'}`)
}

function formatQualifiedInviteeSummary(qualified: number, invited: number): string {
  return t('admin.affiliates.records.qualifiedInviteesSummary', {
    qualified: normalizeCount(qualified),
    invited: normalizeCount(invited),
  })
}

function formatOverviewQualifiedInviteeSummary(qualified: number, invited: number): string {
  return t('admin.affiliates.overview.qualifiedInviteesSummary', {
    qualified: normalizeCount(qualified),
    invited: normalizeCount(invited),
  })
}

function formatDateTime(value: string | null | undefined): string {
  return value ? formatDisplayDateTime(value) : '-'
}

let overviewRequest = 0
async function openUserOverview(userId: number) {
  if (!userId) return
  const id = ++overviewRequest
  overviewDialog.value = true
  overviewLoading.value = true
  selectedOverview.value = null
  try {
    const overview = await affiliatesAPI.getUserOverview(userId)
    if (id === overviewRequest) selectedOverview.value = overview
  } catch (error) {
    if (id !== overviewRequest) return
    overviewDialog.value = false
    appStore.showError(extractI18nErrorMessage(error, t, 'admin.affiliates.errors', t('common.error')))
  } finally {
    if (id === overviewRequest) overviewLoading.value = false
  }
}

const UserCell = defineComponent({
  props: {
    id: { type: Number, required: true },
    email: { type: String, default: '' },
    username: { type: String, default: '' },
    clickable: { type: Boolean, default: false },
  },
  emits: ['open'],
  setup(cellProps, { emit }) {
    return () => h('div', { class: 'space-y-0.5' }, [
      h('div', { class: 'font-mono text-sm text-gray-900 dark:text-white' }, `#${cellProps.id}`),
      h(cellProps.clickable ? 'button' : 'div', {
        class: cellProps.clickable
          ? 'aff-contact'
          : 'max-w-56 truncate text-sm text-gray-700 dark:text-gray-300',
        type: cellProps.clickable ? 'button' : undefined,
        onClick: cellProps.clickable ? () => emit('open', cellProps.id) : undefined,
      }, cellProps.email || '-'),
      h('div', { class: 'max-w-56 truncate text-sm text-gray-500 dark:text-dark-400' }, cellProps.username || '-'),
    ])
  },
})

const AmountText = defineComponent({
  props: {
    value: { type: Number, default: 0 },
    strong: { type: Boolean, default: false },
  },
  setup(amountProps) {
    return () => h('span', {
      class: ['aff-amount', { 'aff-highlight': amountProps.strong, 'aff-reversal': amountProps.value < 0 }],
    }, `$${formatAmount(amountProps.value)}`)
  },
})

const NullableAmountText = defineComponent({
  props: {
    value: { type: Number as PropType<number | null | undefined>, default: null },
  },
  setup(amountProps) {
    return () => {
      const value = amountProps.value
      if (value === null || value === undefined) {
        return h('span', { class: 'text-sm text-gray-400 dark:text-dark-500' }, '-')
      }
      return h(AmountText, { value })
    }
  },
})

const OverviewStat = defineComponent({
  props: {
    label: { type: String, required: true },
    value: { type: String, required: true },
    mono: { type: Boolean, default: false },
  },
  setup(statProps) {
    return () => h('div', { class: 'admin-form-section !space-y-1 !p-3' }, [
      h('div', { class: 'text-sm text-gray-500 dark:text-dark-400' }, statProps.label),
      h('div', {
        class: statProps.mono
          ? 'mt-1 font-mono text-base font-semibold text-gray-900 dark:text-white'
          : 'mt-1 text-base font-semibold text-gray-900 dark:text-white',
      }, statProps.value),
    ])
  },
})

onMounted(() => {
  void loadRecords()
})
</script>

<style scoped>
.aff-toolbar { gap: var(--p-space-8); }
.aff-date { display: grid; gap: var(--p-space-4); min-width: 0; font: var(--p-type-label); color: var(--p-color-text-secondary); }
.aff-date :deep(input) { color: var(--p-color-text); width: 100%; }
.aff-toolbar :deep(.p-filters) { grid-template-columns: repeat(2, minmax(0, 12rem)) auto; justify-content: start; }
.aff-clawback { color: var(--p-color-warning); margin-inline-start: var(--p-space-4); font: var(--p-type-caption); }
.aff-rates { font: var(--p-type-caption); color: var(--p-color-text-secondary); }
.aff-rates strong { color: var(--p-color-text); font: var(--p-type-body); font-weight: 600; }
.aff-records :deep(.aff-amount) { font-variant-numeric: tabular-nums; }
.aff-records :deep(.aff-highlight) { font-weight: 600; color: var(--p-color-success); }
.aff-records :deep(.aff-reversal) { color: var(--p-color-warning); }
.aff-records :deep(.aff-contact) { max-width: min(100%, 14rem); text-align: start; font: var(--p-type-body); color: var(--p-color-brand); white-space: normal; overflow-wrap: anywhere; }
.aff-records :deep(.aff-contact:hover) { text-decoration: underline; }
@media (pointer: coarse) {
  .aff-records :deep(.aff-contact) { min-height: var(--p-size-touch-target); }
}
.aff-override { font-weight: 500; color: var(--p-color-brand); }
@media (max-width: 639px) {
  .aff-toolbar :deep(.p-filters) { grid-template-columns: minmax(0, 1fr); gap: var(--p-space-8); }
}
</style>
