<template>
  <BaseDialog :show="show" :title="t('admin.users.balanceHistoryTitle')" width="wide" :close-on-click-outside="true" :z-index="60" @close="emit('close')">
    <div v-if="user" class="p-fields ledger">
      <UserDialogIdentity :user="user">
        <p class="p-record-meta">{{ t('admin.users.createdAt') }}: {{ formatDateTime(user.created_at) }}</p>
        <template #aside>
          <dl class="p-amount-lines">
            <dt>{{ t('admin.users.currentBalance') }}</dt><dd><strong>${{ user.balance?.toFixed(2) || '0.00' }}</strong></dd>
            <dt>{{ t('admin.users.totalRecharged') }}</dt><dd>{{ totalRecharged === null ? '—' : `$${totalRecharged.toFixed(2)}` }}</dd>
          </dl>
        </template>
      </UserDialogIdentity>
      <p v-if="user.notes" class="p-record-meta">{{ t('admin.users.notes') }}: {{ user.notes }}</p>
      <div class="p-controls ledger-actions">
        <PSelect :model-value="typeFilter" :options="typeOptions" :label="t('admin.users.allTypes')" @update:model-value="filterHistory" />
        <div v-if="!hideActions" class="p-actions">
          <PButton size="compact" @click="emit('deposit')">{{ t('admin.users.deposit') }}</PButton>
          <PButton size="compact" @click="emit('withdraw')">{{ t('admin.users.withdraw') }}</PButton>
        </div>
      </div>
      <PSpinner v-if="loading" :label="t('common.loading')" announce />
      <PInlineAlert v-else-if="failed" tone="danger" urgent>
        {{ t('admin.users.failedToLoadBalanceHistory') }}
        <template #actions><PButton size="compact" @click="loadHistory(currentPage)">{{ t('common.retry') }}</PButton></template>
      </PInlineAlert>
      <p v-else-if="!history.length" class="p-help">{{ t('admin.users.noBalanceHistory') }}</p>
      <ol v-else class="p-record-list">
        <li v-for="item in history" :key="item.id" class="p-record-row" :data-stack="isSubscriptionType(item.type) || undefined">
          <div class="ledger-entry">
            <PIcon :name="getIconName(item)" />
            <div>
              <p class="p-record-title">{{ getItemTitle(item) }}</p>
              <p v-if="getItemDescription(item)" class="p-record-meta">{{ getItemDescription(item) }}</p>
              <time class="p-record-meta">{{ formatDateTime(item.used_at || item.created_at) }}</time>
            </div>
          </div>
          <div class="ledger-value">
            <strong :class="isSubscriptionType(item.type) ? '' : item.value < 0 ? 'debit' : 'credit'">{{ formatValue(item) }}</strong>
            <p v-if="isAdminType(item.type)" class="p-record-meta">{{ t('redeem.adminAdjustment') }}</p>
            <p v-else-if="isEmptyResponseType(item.type)" class="p-record-meta">{{ t('redeem.emptyResponseRefundDetail') }}</p>
            <code v-else-if="item.code" class="p-record-meta">{{ item.code.slice(0, 8) }}...</code>
          </div>
        </li>
      </ol>
    </div>
    <template v-if="total > pageSize && user" #footer>
      <PPagination :page="currentPage" :total="total" :page-size="pageSize" :loading="loading"
        :label="t('admin.users.balanceHistory')" :previous-label="t('pagination.previous')" :next-label="t('pagination.next')" @update:page="loadHistory" />
    </template>
  </BaseDialog>
</template>

<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { adminAPI, type BalanceHistoryItem } from '@/api/admin'
import { formatDateTime } from '@/utils/format'
import type { AdminUser } from '@/types'
import BaseDialog from '@/components/common/BaseDialog.vue'
import { PButton, PIcon, PInlineAlert, PPagination, PSelect, PSpinner } from '@/components/passion'
import UserDialogIdentity from './UserDialogIdentity.vue'

const props = defineProps<{ show: boolean; user: AdminUser | null; hideActions?: boolean }>()
const emit = defineEmits(['close', 'deposit', 'withdraw'])
const { t } = useI18n()

const history = ref<BalanceHistoryItem[]>([])
const loading = ref(false)
const currentPage = ref(1)
const total = ref(0)
const totalRecharged = ref<number | null>(null)
const failed = ref(false)
const pageSize = 15
const typeFilter = ref('')
let requestVersion = 0

// Type filter options
const typeOptions = computed(() => [
  { value: '', label: t('admin.users.allTypes') },
  { value: 'balance', label: t('admin.users.typeBalance') },
  { value: 'affiliate_balance', label: t('admin.users.typeAffiliateBalance') },
  { value: 'admin_balance', label: t('admin.users.typeAdminBalance') },
  { value: 'checkin_reward', label: t('admin.users.typeCheckinReward') },
  { value: 'empty_response', label: t('admin.users.typeEmptyResponse') },
  { value: 'concurrency', label: t('admin.users.typeConcurrency') },
  { value: 'admin_concurrency', label: t('admin.users.typeAdminConcurrency') },
  { value: 'subscription', label: t('admin.users.typeSubscription') }
])

watch([() => props.show, () => props.user?.id], ([shown, userID], _, cleanup) => {
  cleanup(() => { requestVersion++ })
  typeFilter.value = ''
  totalRecharged.value = null
  total.value = 0
  history.value = []
  if (shown && userID) void loadHistory(1)
}, { immediate: true })

function filterHistory(value: string | null) {
  typeFilter.value = value ?? ''
  total.value = 0
  void loadHistory(1)
}

async function loadHistory(page: number) {
  if (!props.user) return
  const version = ++requestVersion
  loading.value = true
  failed.value = false
  currentPage.value = page
  try {
    const res = await adminAPI.users.getUserBalanceHistory(
      props.user.id,
      page,
      pageSize,
      typeFilter.value || undefined
    )
    if (version !== requestVersion) return
    history.value = res.items || []
    total.value = res.total || 0
    totalRecharged.value = res.total_recharged || 0
  } catch (error) {
    if (version !== requestVersion) return
    failed.value = true
    history.value = []
    console.error('Failed to load balance history:', error)
  } finally {
    if (version === requestVersion) loading.value = false
  }
}

// Helper: check if admin type
const isAdminType = (type: string) => type === 'admin_balance' || type === 'admin_concurrency'

const isEmptyResponseType = (type: string) => type === 'empty_response'

// Helper: check if balance type (includes admin/admin/affiliate/check-in balance changes)
const isBalanceType = (type: string) =>
  type === 'balance' ||
  type === 'admin_balance' ||
  type === 'affiliate_balance' ||
  type === 'checkin_reward' ||
  isEmptyResponseType(type)

// Helper: check if subscription type
const isSubscriptionType = (type: string) => type === 'subscription'

// Icon name based on type
const getIconName = (item: BalanceHistoryItem) => {
  if (isEmptyResponseType(item.type)) return 'refresh'
  if (isBalanceType(item.type)) return 'dollar'
  if (isSubscriptionType(item.type)) return 'badge'
  return 'bolt' // concurrency
}

// Item title
const getItemTitle = (item: BalanceHistoryItem) => {
  switch (item.type) {
    case 'balance':
      return t('redeem.balanceAddedRedeem')
    case 'affiliate_balance':
      return t('redeem.balanceAddedAffiliate')
    case 'admin_balance':
      return item.value >= 0 ? t('redeem.balanceAddedAdmin') : t('redeem.balanceDeductedAdmin')
    case 'checkin_reward':
      return t('redeem.checkinReward')
    case 'empty_response':
      return t('redeem.emptyResponseRefund')
    case 'concurrency':
      return t('redeem.concurrencyAddedRedeem')
    case 'admin_concurrency':
      return item.value >= 0 ? t('redeem.concurrencyAddedAdmin') : t('redeem.concurrencyReducedAdmin')
    case 'subscription':
      return t('redeem.subscriptionAssigned')
    default:
      return t('common.unknown')
  }
}

const getItemDescription = (item: BalanceHistoryItem) => {
  const notes = item.notes?.trim() || ''
  if (!isEmptyResponseType(item.type)) {
    return notes
  }

  const usageLogID = notes.match(/usage log\s*#(\d+)/i)?.[1]
  return usageLogID
    ? t('admin.users.emptyResponseUsageLog', { id: usageLogID })
    : ''
}

// Format display value
const formatValue = (item: BalanceHistoryItem) => {
  if (isBalanceType(item.type)) {
    const sign = item.value >= 0 ? '+' : ''
    return `${sign}$${item.value.toFixed(2)}`
  }
  if (isSubscriptionType(item.type)) {
    const days = item.validity_days || Math.round(item.value)
    const groupName = item.group?.name || ''
    return groupName ? `${days}d - ${groupName}` : `${days}d`
  }
  // concurrency types
  const sign = item.value >= 0 ? '+' : ''
  return `${sign}${item.value}`
}
</script>

<style scoped>
.ledger { overflow-wrap: anywhere; }
.ledger .p-amount-lines { margin-inline-start: auto; gap: var(--p-space-2) var(--p-space-16); }
.ledger .p-amount-lines dt { color: var(--p-color-text-secondary); }
.ledger-actions .p-select { min-width: 0; flex: 1 1 200px; max-width: 304px; }
.ledger-entry { display: grid; grid-template-columns: auto minmax(0, 1fr); gap: var(--p-space-8); }
.ledger-entry .p-icon { margin-top: var(--p-space-2); color: var(--p-color-text-secondary); }
.ledger-value { text-align: end; max-width: 24rem; }
.ledger-value code { font-family: var(--p-font-mono); }
.ledger-value .credit { color: var(--p-color-success); }
.ledger-value .debit { color: var(--p-color-danger); }
@media (max-width: 639px) {
  .ledger-actions .p-select { flex-basis: 100%; max-width: none; }
  .ledger .p-amount-lines { width: 100%; }
  .ledger .p-record-row:not([data-stack]) { grid-template-columns: minmax(0, 1fr) minmax(0, 42%); column-gap: var(--p-space-8); }
}
</style>
