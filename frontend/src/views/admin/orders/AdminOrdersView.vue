<template>
  <AppLayout>
    <div class="admin-operations admin-orders">
      <PPageHeader :title="t('nav.orderList')" />
      <PListToolbar v-model:filters-open="filtersOpen" :filter-label="t('common.filter')" :active-filters="filterCount">
        <template #search>
          <PSearchInput v-model="orderSearch" :label="t('payment.admin.searchOrders')" :placeholder="t('payment.admin.searchOrders')"
            :clear-label="t('common.clear')" @search="debounceLoadOrders" />
        </template>
        <template #actions>
          <PIconButton icon="refresh" :label="t('common.refresh')" :loading="ordersLoading" @click="loadOrders" />
        </template>
        <template #filters>
          <PSelect :model-value="orderFilters.status" :options="statusFilterOptions" :label="t('payment.orders.status')"
            @update:model-value="setFilter('status', $event)" />
          <PSelect :model-value="orderFilters.payment_type" :options="paymentTypeFilterOptions" :label="t('payment.orders.paymentMethod')"
            @update:model-value="setFilter('payment_type', $event)" />
          <PSelect :model-value="orderFilters.order_type" :options="orderTypeFilterOptions" :label="t('payment.admin.orderType')"
            @update:model-value="setFilter('order_type', $event)" />
        </template>
      </PListToolbar>
      <PErrorState v-if="loadError" role="alert" :title="t('payment.orders.loadFailed')" :message="loadError"
        retryable :retry-label="t('common.retry')" @retry="loadOrders" />
      <PEmptyState v-else-if="!ordersLoading && !orders.length" :title="t('payment.orders.empty')"
        :illustration="filterCount || orderSearch ? 'search' : 'empty'" />
      <div v-else class="order-results">
        <OrderTable :orders="orders" :loading="ordersLoading" show-user passion>
          <template #actions="{ row }">
            <div class="order-actions">
              <PButton size="compact" variant="ghost" @click="showOrderDetail(row)">
                <template #leading><PIcon name="eye" size="small" /></template>{{ t('common.view') }}
              </PButton>
              <PButton v-if="row.status === 'PENDING'" size="compact" @click="handleCancelOrder(row)">{{ t('payment.orders.cancel') }}</PButton>
              <PButton v-if="row.status === 'FAILED'" size="compact" @click="handleRetryOrder(row)">{{ t('payment.admin.retry') }}</PButton>
              <template v-if="row.status === 'REFUND_REQUESTED'">
                <PBadge v-if="row.refund_amount" tone="warning">{{ creditedAmountSymbol }}{{ row.refund_amount.toFixed(2) }}</PBadge>
                <PButton size="compact" @click="openRefundDialog(row)">{{ t('payment.admin.approveRefund') }}</PButton>
              </template>
              <PButton v-else-if="row.status === 'REFUND_FAILED'" size="compact" @click="openRefundDialog(row)">{{ t('payment.admin.retryRefund') }}</PButton>
              <PButton v-else-if="row.status === 'REFUND_PENDING'" size="compact" :loading="refundQueryingIds.has(row.id)"
                @click="handleQueryRefund(row)">{{ t('payment.admin.queryRefundStatus') }}</PButton>
              <PButton v-else-if="row.status === 'COMPLETED' || row.status === 'PARTIALLY_REFUNDED'" size="compact"
                @click="openRefundDialog(row)">{{ t('payment.admin.refund') }}</PButton>
            </div>
          </template>
        </OrderTable>
      </div>
      <Pagination passion :loading="ordersLoading" v-if="orderPagination.total > 0 && !loadError" :page="orderPagination.page" :total="orderPagination.total" :page-size="orderPagination.page_size" @update:page="handleOrderPageChange" @update:pageSize="handleOrderPageSizeChange" />
    </div>

    <!-- Order Detail Dialog -->
    <BaseDialog :show="showDetailDialog" :title="t('payment.admin.orderDetail')" width="wide" @close="showDetailDialog = false">
      <div v-if="selectedOrder" class="order-detail admin-surface">
        <div class="order-detail-grid">
          <div class="order-detail-field"><span class="order-detail-label">{{ t('payment.orders.orderId') }}</span><strong class="order-detail-value order-detail-code">#{{ selectedOrder.id }}</strong></div>
          <div class="order-detail-field"><span class="order-detail-label">{{ t('payment.orders.orderNo') }}</span><strong class="order-detail-value order-detail-code">{{ selectedOrder.out_trade_no }}</strong></div>
          <div class="order-detail-field"><span class="order-detail-label">{{ t('payment.orders.status') }}</span><span class="order-detail-value"><OrderStatusBadge passion :status="selectedOrder.status" /></span></div>
          <div class="order-detail-field"><span class="order-detail-label">{{ t('payment.orders.amount') }}</span><strong class="order-detail-value order-detail-emphasis">{{ creditedAmountSymbol }}{{ selectedOrder.amount.toFixed(2) }}</strong></div>
          <div class="order-detail-field"><span class="order-detail-label">{{ t('payment.orders.payAmount') }}</span><strong class="order-detail-value order-detail-emphasis">{{ paymentAmountSymbol(selectedOrder) }}{{ selectedOrder.pay_amount.toFixed(2) }}</strong></div>
          <div class="order-detail-field"><span class="order-detail-label">{{ t('payment.orders.paymentMethod') }}</span><span class="order-detail-value">{{ t('payment.methods.' + selectedOrder.payment_type, selectedOrder.payment_type) }}</span></div>
          <div class="order-detail-field"><span class="order-detail-label">{{ t('payment.admin.feeRate') }}</span><span class="order-detail-value">{{ selectedOrder.fee_rate }}%</span></div>
          <div class="order-detail-field"><span class="order-detail-label">{{ t('payment.orders.createdAt') }}</span><time class="order-detail-value" :datetime="selectedOrder.created_at">{{ formatDateTime(selectedOrder.created_at) }}</time></div>
          <div class="order-detail-field"><span class="order-detail-label">{{ t('payment.admin.expiresAt') }}</span><time class="order-detail-value" :datetime="selectedOrder.expires_at">{{ formatDateTime(selectedOrder.expires_at) }}</time></div>
          <div v-if="selectedOrder.paid_at" class="order-detail-field"><span class="order-detail-label">{{ t('payment.admin.paidAt') }}</span><time class="order-detail-value" :datetime="selectedOrder.paid_at">{{ formatDateTime(selectedOrder.paid_at) }}</time></div>
          <div v-if="selectedOrder.refund_amount" class="order-detail-field"><span class="order-detail-label">{{ t('payment.admin.refundAmount') }}</span><strong class="order-detail-value order-detail-emphasis order-detail-danger">{{ creditedAmountSymbol }}{{ selectedOrder.refund_amount.toFixed(2) }}</strong></div>
          <div v-if="selectedOrder.refund_reason" class="order-detail-field order-detail-field-wide"><span class="order-detail-label">{{ t('payment.admin.refundReason') }}</span><span class="order-detail-value">{{ selectedOrder.refund_reason }}</span></div>
        </div>

        <section v-if="selectedOrder.refund_requested_at" class="order-detail-subsection order-detail-refund-request">
          <h3>{{ t('payment.admin.refundRequestInfo') }}</h3>
          <div class="order-detail-grid order-detail-grid-secondary">
            <div class="order-detail-field"><span class="order-detail-label">{{ t('payment.admin.refundRequestedAt') }}</span><time class="order-detail-value" :datetime="selectedOrder.refund_requested_at">{{ formatDateTime(selectedOrder.refund_requested_at) }}</time></div>
            <div class="order-detail-field"><span class="order-detail-label">{{ t('payment.admin.refundRequestedBy') }}</span><span class="order-detail-value order-detail-code">#{{ selectedOrder.refund_requested_by }}</span></div>
            <div class="order-detail-field order-detail-field-wide"><span class="order-detail-label">{{ t('payment.admin.refundRequestReason') }}</span><span class="order-detail-value">{{ selectedOrder.refund_request_reason }}</span></div>
          </div>
        </section>

        <section v-if="orderAuditLogs.length > 0" class="order-detail-subsection">
          <h3>{{ t('payment.admin.auditLogs') }}</h3>
          <div class="order-audit-list">
            <div v-for="log in orderAuditLogs" :key="log.id" class="order-audit-row">
              <div class="order-audit-heading"><strong>{{ log.action }}</strong><time :datetime="log.created_at">{{ formatDateTime(log.created_at) }}</time></div>
              <p v-if="log.detail">{{ log.detail }}</p>
              <span v-if="log.operator">{{ t('payment.admin.operator') }}: {{ log.operator }}</span>
            </div>
          </div>
        </section>
      </div>
    </BaseDialog>

    <AdminRefundDialog :show="showRefundDialog" :order="selectedOrder" :submitting="refundSubmitting" :require-force="refundRequireForce" :warning="refundWarning" @confirm="handleRefund" @cancel="closeRefundDialog" />
  </AppLayout>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted, onBeforeUnmount } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores/app'
import { adminPaymentAPI } from '@/api/admin/payment'
import { extractI18nErrorMessage } from '@/utils/apiError'
import { formatOrderDateTime } from '@/components/payment/orderUtils'
import type { PaymentOrder } from '@/types/payment'
import AppLayout from '@/components/layout/AppLayout.vue'
import Pagination from '@/components/common/Pagination.vue'
import BaseDialog from '@/components/common/BaseDialog.vue'
import { PBadge, PButton, PEmptyState, PErrorState, PIcon, PIconButton, PListToolbar, PPageHeader, PSearchInput, PSelect } from '@/components/passion'
import AdminRefundDialog from '@/components/admin/payment/AdminRefundDialog.vue'
import OrderStatusBadge from '@/components/payment/OrderStatusBadge.vue'
import OrderTable from '@/components/payment/OrderTable.vue'
import { currencySymbol } from '@/components/payment/currency'

interface AuditLog {
  id: number
  action: string
  detail: string | null
  operator: string | null
  created_at: string
}

const { t } = useI18n()
const appStore = useAppStore()

const filtersOpen = ref(window.innerWidth >= 768)
const loadError = ref('')
const ordersLoading = ref(false)
const orders = ref<PaymentOrder[]>([])
const orderSearch = ref('')
const orderFilters = reactive({ status: '', payment_type: '', order_type: '' })
const filterCount = computed(() => Object.values(orderFilters).filter(Boolean).length)
const orderPagination = reactive({ page: 1, page_size: 20, total: 0 })
const selectedOrder = ref<PaymentOrder | null>(null)
const showDetailDialog = ref(false)
const showRefundDialog = ref(false)
const refundSubmitting = ref(false)
const refundRequireForce = ref(false)
const refundWarning = ref('')
const refundQueryingIds = ref(new Set<number>())
const orderAuditLogs = ref<AuditLog[]>([])
const creditedAmountSymbol = currencySymbol('USD')

function paymentAmountSymbol(order: PaymentOrder | null | undefined): string {
  return currencySymbol(order?.currency)
}

let debounceTimer: ReturnType<typeof setTimeout> | null = null
let listRequest = 0
let detailRequest = 0
function setFilter(key: keyof typeof orderFilters, value: string | null) {
  orderFilters[key] = value ?? ''
  handleOrderPageChange(1)
}
function debounceLoadOrders() {
  if (debounceTimer) clearTimeout(debounceTimer)
  debounceTimer = setTimeout(() => handleOrderPageChange(1), 300)
}

async function loadOrders() {
  if (debounceTimer) clearTimeout(debounceTimer)
  const current = ++listRequest
  ordersLoading.value = true
  loadError.value = ''
  try {
    const res = await adminPaymentAPI.getOrders({
      page: orderPagination.page, page_size: orderPagination.page_size,
      keyword: orderSearch.value || undefined, status: orderFilters.status || undefined,
      payment_type: orderFilters.payment_type || undefined, order_type: orderFilters.order_type || undefined,
    })
    if (current !== listRequest) return
    orders.value = res.data.items || []
    orderPagination.total = res.data.total || 0
  } catch (err: unknown) {
    if (current === listRequest) loadError.value = extractI18nErrorMessage(err, t, 'payment.errors', t('common.error'))
  } finally { if (current === listRequest) ordersLoading.value = false }
}

function handleOrderPageChange(page: number) { orderPagination.page = page; loadOrders() }
function handleOrderPageSizeChange(size: number) { orderPagination.page_size = size; orderPagination.page = 1; loadOrders() }

const statusFilterOptions = computed(() => [
  { value: '', label: t('payment.admin.allStatuses') },
  { value: 'PENDING', label: t('payment.status.pending') },
  { value: 'PAID', label: t('payment.status.paid') },
  { value: 'COMPLETED', label: t('payment.status.completed') },
  { value: 'EXPIRED', label: t('payment.status.expired') },
  { value: 'CANCELLED', label: t('payment.status.cancelled') },
  { value: 'FAILED', label: t('payment.status.failed') },
  { value: 'REFUNDED', label: t('payment.status.refunded') },
  { value: 'REFUND_REQUESTED', label: t('payment.status.refund_requested') },
  { value: 'REFUND_PENDING', label: t('payment.status.refund_pending') },
  { value: 'REFUND_FAILED', label: t('payment.status.refund_failed') },
])

const paymentTypeFilterOptions = computed(() => [
  { value: '', label: t('payment.admin.allPaymentTypes') },
  { value: 'alipay', label: t('payment.methods.alipay') },
  { value: 'wxpay', label: t('payment.methods.wxpay') },
  { value: 'stripe', label: t('payment.methods.stripe') },
  { value: 'airwallex', label: t('payment.methods.airwallex') },
])

const orderTypeFilterOptions = computed(() => [
  { value: '', label: t('payment.admin.allOrderTypes') },
  { value: 'balance', label: t('payment.admin.balanceOrder') },
  { value: 'subscription', label: t('payment.admin.subscriptionOrder') },
])

async function showOrderDetail(order: PaymentOrder) {
  selectedOrder.value = order
  const current = ++detailRequest
  orderAuditLogs.value = []
  showDetailDialog.value = true
  try {
    const res = await adminPaymentAPI.getOrder(order.id)
    if (current !== detailRequest || !showDetailDialog.value) return
    const data = res.data as unknown as Record<string, unknown>
    if (data.order) selectedOrder.value = data.order as PaymentOrder
    orderAuditLogs.value = ((data.auditLogs || data.audit_logs || []) as unknown) as AuditLog[]
  } catch (_err: unknown) { /* keep cached order data */ }
}

async function handleCancelOrder(order: PaymentOrder) {
  try { await adminPaymentAPI.cancelOrder(order.id); appStore.showSuccess(t('payment.admin.orderCancelled')); loadOrders() }
  catch (err: unknown) { appStore.showError(extractI18nErrorMessage(err, t, 'payment.errors', t('common.error'))) }
}

async function handleRetryOrder(order: PaymentOrder) {
  try { await adminPaymentAPI.retryRecharge(order.id); appStore.showSuccess(t('payment.admin.retrySuccess')); loadOrders() }
  catch (err: unknown) { appStore.showError(extractI18nErrorMessage(err, t, 'payment.errors', t('common.error'))) }
}

function openRefundDialog(order: PaymentOrder) {
  detailRequest++
  selectedOrder.value = order
  refundRequireForce.value = false
  refundWarning.value = ''
  showRefundDialog.value = true
}

function closeRefundDialog() {
  showRefundDialog.value = false
  refundRequireForce.value = false
  refundWarning.value = ''
}

function isRefundPendingWarning(warning: string | undefined): boolean {
  return /pending|处理中|待/.test(String(warning || '').toLowerCase())
}

async function handleRefund(data: { amount: number; reason: string; deduct_balance: boolean; force: boolean }) {
  if (!selectedOrder.value) return
  refundSubmitting.value = true
  try {
    const res = await adminPaymentAPI.refundOrder(selectedOrder.value.id, { amount: data.amount, reason: data.reason, deduct_balance: data.deduct_balance, force: data.force })
    if (res.data.success) {
      appStore.showSuccess(t('payment.admin.refundSuccess'))
      closeRefundDialog()
      loadOrders()
      return
    }
    if (isRefundPendingWarning(res.data.warning)) {
      appStore.showSuccess(t('payment.admin.refundPending'))
      closeRefundDialog()
      loadOrders()
      return
    }
    if (res.data.require_force) {
      // Backend needs an explicit force confirmation (e.g. the user spent their
      // balance after requesting the refund). Keep the dialog open and surface
      // the force checkbox instead of dropping the admin back to the list.
      refundRequireForce.value = true
      refundWarning.value = res.data.warning || ''
      return
    }
    appStore.showError(res.data.warning || t('common.error'))
  } catch (err: unknown) { appStore.showError(extractI18nErrorMessage(err, t, 'payment.errors', t('common.error'))) }
  finally { refundSubmitting.value = false }
}

async function handleQueryRefund(order: PaymentOrder) {
  refundQueryingIds.value = new Set(refundQueryingIds.value).add(order.id)
  try {
    const res = await adminPaymentAPI.queryRefund(order.id)
    if (res.data.success) {
      appStore.showSuccess(t('payment.admin.refundSuccess'))
    } else if (isRefundPendingWarning(res.data.warning)) {
      appStore.showSuccess(t('payment.admin.refundPending'))
    } else {
      appStore.showError(res.data.warning || t('common.error'))
    }
    loadOrders()
  } catch (err: unknown) {
    appStore.showError(extractI18nErrorMessage(err, t, 'payment.errors', t('common.error')))
  } finally {
    const next = new Set(refundQueryingIds.value)
    next.delete(order.id)
    refundQueryingIds.value = next
  }
}

function formatDateTime(dateStr: string): string { return formatOrderDateTime(dateStr) }

onMounted(loadOrders)
onBeforeUnmount(() => {
  if (debounceTimer) clearTimeout(debounceTimer)
  listRequest++
  detailRequest++
})
</script>

<style scoped>
.admin-orders { display: grid; grid-template-columns: minmax(0, 1fr); gap: var(--p-space-16); }
.admin-orders :deep(.p-search) { flex: 1 1 12rem; max-width: 26rem; min-width: 0; }
.order-results, .order-detail { min-width: 0; overflow-wrap: anywhere; }
.order-actions { display: flex; align-items: center; gap: var(--p-space-8); flex-wrap: wrap; }
.order-actions .p-button { white-space: normal; }
.admin-orders .order-results :deep([data-mobile-table-row]) { padding: 0; }
.order-results :deep(.order-card header > div) { min-width: 0; }
.order-detail { display: grid; min-width: 0; gap: var(--p-space-24); color: var(--p-color-text); }
.order-detail-grid { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: var(--p-space-16) var(--p-space-24); min-width: 0; }
.order-detail-grid-secondary { margin-block-start: var(--p-space-16); }
.order-detail-field { display: grid; min-width: 0; gap: 4px; }
.order-detail-field-wide { grid-column: 1 / -1; }
.order-detail-label { color: var(--p-color-text-secondary); font: var(--p-type-caption); }
.order-detail-value { min-width: 0; color: var(--p-color-text); font: var(--p-type-body); overflow-wrap: anywhere; }
.order-detail-code { font: var(--p-type-code); }
.order-detail-emphasis { font-weight: 600; font-variant-numeric: tabular-nums; }
.order-detail-danger { color: var(--p-color-danger); }
.order-detail-subsection { display: grid; min-width: 0; gap: 0; border-block-start: 1px solid var(--p-color-border-subtle); padding-block-start: var(--p-space-16); }
.order-detail-subsection h3 { margin: 0; color: var(--p-color-text); font: var(--p-type-label); font-weight: 600; }
.order-detail-refund-request h3 { color: var(--p-color-warning); }
.order-audit-list { display: grid; max-height: 12rem; margin-block-start: var(--p-space-12); gap: var(--p-space-8); overflow-y: auto; }
.order-audit-row { display: grid; min-width: 0; gap: 4px; border: 1px solid var(--p-color-border-subtle); border-radius: var(--p-radius-control); background: var(--p-color-surface); padding: var(--p-space-12); }
.order-audit-heading { display: flex; min-width: 0; align-items: baseline; justify-content: space-between; gap: var(--p-space-12); }
.order-audit-heading strong { min-width: 0; color: var(--p-color-text); font: var(--p-type-label); overflow-wrap: anywhere; }
.order-audit-heading time, .order-audit-row span, .order-audit-row p { margin: 0; color: var(--p-color-text-secondary); font: var(--p-type-caption); overflow-wrap: anywhere; }
@media (min-width: 768px) and (max-width: 1279px) {
  .order-results :deep(> div) { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: var(--p-space-12); }
  .order-results :deep([data-mobile-table-row]) { margin-block: 0; }
  .order-results :deep(.order-card) { height: 100%; grid-template-rows: auto 1fr auto; }
}
@media (max-width: 767px) {
  .admin-orders :deep(.p-search) { flex-basis: 100%; max-width: none; }
  .admin-orders :deep(.p-toolbar) { gap: var(--p-space-8); }
  .order-actions .p-button { min-height: 44px; }
  .order-detail-grid { grid-template-columns: minmax(0, 1fr); gap: var(--p-space-12); }
  .order-detail-field-wide { grid-column: auto; }
  .order-audit-heading { align-items: flex-start; flex-direction: column; gap: 2px; }
}
</style>
