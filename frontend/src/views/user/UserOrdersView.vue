<template>
  <component :is="pageShell">
    <section v-bind="appearance" class="passion-ui user-workspace user-orders" :aria-label="t('payment.orders.title')">
      <PPageHeader v-if="!embedded" :title="t('payment.orders.title')" />
      <PSegmentedControl v-if="!embedded" v-model="section" class="orders-switch p-mobile-section-nav" :label="t('nav.myOrders')"
        :options="[{ value: 'orders', label: t('billing.orders') }, { value: 'apply', label: t('billing.apply') }, { value: 'records', label: t('billing.records') }]" />
      <InvoicePanel v-if="section !== 'orders'" :mode="section" @submitted="section = 'records'" />
      <template v-else>
        <PListToolbar :filter-label="t('common.filter')">
        <template #search>
          <PSelect :model-value="currentFilter" :label="t('payment.orders.status')"
            :options="statusFilters" @update:model-value="setStatus" />
        </template>
        <template #actions>
          <PButton variant="primary" @click="router.push('/purchase')">{{ t('payment.result.backToRecharge') }}</PButton>
          <PIconButton icon="refresh" :label="t('common.refresh')" :loading="loading" @click="fetchOrders" />
        </template>
        </PListToolbar>

        <div v-if="loading" role="status" :aria-label="t('common.loading')">
          <PSkeleton :lines="5" height="44px" />
        </div>
        <PErrorState v-else-if="loadError" role="alert" :title="t('payment.orders.loadFailed')"
          :message="loadError" retryable :retry-label="t('common.retry')" @retry="fetchOrders" />
        <PEmptyState v-else-if="!orders.length" :illustration="currentFilter ? 'search' : 'empty'"
          :title="t(currentFilter ? 'payment.orders.noMatches' : 'payment.orders.empty')">
          <template v-if="currentFilter" #action>
            <PButton @click="setStatus('')">{{ t('common.reset') }}</PButton>
          </template>
        </PEmptyState>
        <div v-else class="order-results">
          <OrderTable :orders="orders" :loading="loading" passion>
            <template #actions="{ row }">
              <PButton v-if="row.status === 'PENDING'" size="compact" @click="handleCancel(row.id)">
                {{ t('payment.orders.cancel') }}
              </PButton>
              <PButton v-else-if="canRequestRefund(row)" size="compact" @click="openRefundDialog(row)">
                {{ t('payment.orders.requestRefund') }}
              </PButton>
            </template>
          </OrderTable>
        </div>
        <Pagination passion :loading="loading" v-if="pagination.total > 0 && !loadError" variant="compact"
          :page="pagination.page" :total="pagination.total" :page-size="pagination.page_size"
          @update:page="handlePageChange" @update:page-size="handlePageSizeChange" />

      </template>
      <PDialog :open="cancelTargetId !== null" :title="t('payment.orders.cancel')" width="narrow"
        :close-label="t('common.close')" :dismissible="!actionLoading" @close="cancelTargetId = null">
        <p>{{ t('payment.confirmCancel') }}</p>
        <p class="order-reference">{{ t('payment.orders.orderId') }} <code>#{{ cancelTargetId }}</code></p>
        <template #footer>
          <PButton :disabled="actionLoading" @click="cancelTargetId = null">{{ t('common.cancel') }}</PButton>
          <PButton variant="danger" :loading="actionLoading" @click="confirmCancel">{{ t('payment.orders.cancel') }}</PButton>
        </template>
      </PDialog>
      <PDialog :open="!!refundTarget" :title="t('payment.orders.requestRefund')" :close-label="t('common.close')"
        :dismissible="!actionLoading" @close="refundTarget = null">
        <div v-if="refundTarget" class="refund-form">
          <dl>
            <dt>{{ t('payment.orders.orderId') }}</dt><dd><code>#{{ refundTarget.id }}</code></dd>
            <dt>{{ t('payment.orders.amount') }}</dt><dd>${{ refundTarget.amount.toFixed(2) }}</dd>
          </dl>
          <label for="order-refund-reason">{{ t('payment.refundReason') }}</label>
          <PTextarea id="order-refund-reason" v-model="refundReason" :rows="3" :disabled="actionLoading"
            :placeholder="t('payment.refundReasonPlaceholder')" />
        </div>
        <template #footer>
          <PButton :disabled="actionLoading" @click="refundTarget = null">{{ t('common.cancel') }}</PButton>
          <PButton variant="primary" :loading="actionLoading" :disabled="!refundReason.trim()" @click="confirmRefund">
            {{ t('payment.orders.requestRefund') }}
          </PButton>
        </template>
      </PDialog>
    </section>
  </component>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import { useAppStore } from '@/stores'
import { paymentAPI } from '@/api/payment'
import { extractI18nErrorMessage } from '@/utils/apiError'
import type { PaymentOrder } from '@/types/payment'
import AppLayout from '@/components/layout/AppLayout.vue'
import { usePassionAppearance } from '@/composables/usePassionAppearance'
import Pagination from '@/components/common/Pagination.vue'
import { PButton, PDialog, PEmptyState, PErrorState, PIconButton, PListToolbar, PPageHeader, PSelect, PSkeleton, PTextarea } from '@/components/passion'
import OrderTable from '@/components/payment/OrderTable.vue'
import InvoicePanel from '@/components/payment/InvoicePanel.vue'
import { PSegmentedControl } from '@/components/passion'

const section = ref<'orders' | 'apply' | 'records'>('orders')
const { t } = useI18n()
const props = defineProps<{ embedded?: boolean }>()
const appearance = usePassionAppearance()
const router = useRouter()
const appStore = useAppStore()
const embedded = computed(() => props.embedded === true)
const pageShell = computed(() => embedded.value ? 'div' : AppLayout)

const loading = ref(false)
const loadError = ref('')
let latestRequest = 0
const actionLoading = ref(false)
const orders = ref<PaymentOrder[]>([])
const refundEligibleProviders = ref<Set<string>>(new Set())
const currentFilter = ref('')
const cancelTargetId = ref<number | null>(null)
const refundTarget = ref<PaymentOrder | null>(null)
const refundReason = ref('')
const pagination = reactive({ page: 1, page_size: 20, total: 0 })

const statusFilters = computed(() => [
  { value: '', label: t('common.all') },
  { value: 'PENDING', label: t('payment.status.pending') },
  { value: 'COMPLETED', label: t('payment.status.completed') },
  { value: 'FAILED', label: t('payment.status.failed') },
  { value: 'REFUNDED', label: t('payment.status.refunded') },
])

function setStatus(status: string | null) {
  currentFilter.value = status ?? ''
  handlePageChange(1)
}

async function fetchOrders() {
  const request = ++latestRequest
  loadError.value = ''
  loading.value = true
  try {
    const res = await paymentAPI.getMyOrders({
      page: pagination.page,
      page_size: pagination.page_size,
      status: currentFilter.value || undefined,
    })
    if (request !== latestRequest) return
    orders.value = res.data.items || []
    pagination.total = res.data.total || 0
  } catch (err: unknown) {
    if (request !== latestRequest) return
    loadError.value = extractI18nErrorMessage(err, t, 'payment.errors', t('payment.orders.retryLater'))
  } finally {
    if (request === latestRequest) loading.value = false
  }
}

function handlePageChange(page: number) { pagination.page = page; fetchOrders() }
function handlePageSizeChange(size: number) { pagination.page_size = size; pagination.page = 1; fetchOrders() }

function handleCancel(orderId: number) { cancelTargetId.value = orderId }

async function confirmCancel() {
  if (actionLoading.value || !cancelTargetId.value) return
  actionLoading.value = true
  try {
    await paymentAPI.cancelOrder(cancelTargetId.value)
    appStore.showSuccess(t('common.success'))
    cancelTargetId.value = null
    await fetchOrders()
  } catch (err: unknown) {
    appStore.showError(extractI18nErrorMessage(err, t, 'payment.errors', t('common.error')))
  } finally {
    actionLoading.value = false
  }
}

function openRefundDialog(order: PaymentOrder) { refundTarget.value = order; refundReason.value = '' }

async function confirmRefund() {
  if (actionLoading.value || !refundTarget.value || !refundReason.value.trim()) return
  actionLoading.value = true
  try {
    await paymentAPI.requestRefund(refundTarget.value.id, { reason: refundReason.value.trim() })
    appStore.showSuccess(t('common.success'))
    refundTarget.value = null
    refundReason.value = ''
    await fetchOrders()
  } catch (err: unknown) {
    appStore.showError(extractI18nErrorMessage(err, t, 'payment.errors', t('common.error')))
  } finally {
    actionLoading.value = false
  }
}

function canRequestRefund(order: PaymentOrder): boolean {
  if (order.status !== 'COMPLETED') return false
  if (!order.provider_instance_id) return false
  return refundEligibleProviders.value.has(order.provider_instance_id)
}

async function loadRefundEligibility() {
  try {
    const res = await paymentAPI.getRefundEligibleProviders()
    refundEligibleProviders.value = new Set(res.data.provider_instance_ids || [])
  } catch { /* ignore — default to hiding refund button */ }
}

onMounted(() => { fetchOrders(); loadRefundEligibility() })
</script>

<style scoped>
.orders-switch { justify-self: start; max-width: 100%; }
.user-orders { display: grid; grid-template-columns: minmax(0, 1fr); gap: var(--p-space-24); }
.user-orders :deep(.p-search) { flex: 0 1 12rem; min-width: 0; }
.order-reference { margin-block-start: var(--p-space-12); color: var(--p-color-text-secondary); }
.refund-form { display: grid; gap: var(--p-space-8); }
.refund-form dl { display: grid; grid-template-columns: 1fr auto; gap: var(--p-space-8); padding-block-end: var(--p-space-16); margin-block-end: var(--p-space-8); border-block-end: 1px solid var(--p-color-border-subtle); }
.refund-form dt { color: var(--p-color-text-secondary); }
.refund-form dd { text-align: end; font-variant-numeric: tabular-nums; }
.order-results { min-width: 0; }
.order-results :deep(.table-wrapper) { border-radius: var(--p-radius-surface); }
@media (min-width: 768px) and (max-width: 1279px) {
  .order-results :deep(> div) { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: var(--p-space-12); }
  .order-results :deep([data-mobile-table-row]) { margin-block: 0; }
  .order-results :deep(.order-card) { height: 100%; grid-template-rows: auto 1fr auto; }
}
@media (max-width: 767px) {
  .user-orders { gap: var(--p-space-8); }
  .user-orders :deep(.p-controls) { display: grid; grid-template-columns: minmax(0, 1fr) auto; }
  .user-orders :deep(.p-search) { max-width: none; }
  .order-results :deep(> .space-y-3) { display: grid; gap: var(--p-space-8); }
  .order-results :deep([data-mobile-table-row]) { margin-block: 0; }
}
</style>
