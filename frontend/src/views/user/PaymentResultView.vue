<template>
  <CheckoutLayout standalone :loading="loading">
    <header class="checkout-status" role="status">
      <PIllustration v-if="isSuccess" scene="complete" />
      <PSpinner v-else-if="isPending" :size="24" :label="statusTitle" />
      <PIcon v-else name="exclamationCircle" size="large" :class="unconfirmed ? 'unconfirmed' : 'p-danger'" />
      <h1>{{ statusTitle }}</h1>
      <p v-if="isPending">{{ t('payment.result.processingHint') }}</p>
      <p v-else-if="unconfirmed">{{ t('payment.result.unconfirmedHint') }}</p>
    </header>
    <dl v-if="order" class="receipt">
      <div v-if="hasOrderId(order)"><dt>{{ t('payment.orders.orderId') }}</dt><dd>#{{ order.id }}</dd></div>
      <div v-if="order.out_trade_no"><dt>{{ t('payment.orders.orderNo') }}</dt><dd><bdi>{{ order.out_trade_no }}</bdi></dd></div>
      <template v-if="hasAmountFields(order)">
        <div><dt>{{ t('payment.orders.baseAmount') }}</dt><dd>{{ formatGatewayAmount(baseAmount) }}</dd></div>
        <div v-if="order.fee_rate > 0"><dt>{{ t('payment.orders.fee') }} ({{ order.fee_rate }}%)</dt><dd>{{ formatGatewayAmount(feeAmount) }}</dd></div>
        <div class="paid"><dt>{{ t('payment.orders.payAmount') }}</dt><dd>{{ formatGatewayAmount(order.pay_amount) }}</dd></div>
        <div v-if="orderBonusAmount(order) > 0"><dt>{{ t('payment.orders.bonusAmount') }}</dt><dd>+${{ orderBonusAmount(order).toFixed(2) }}</dd></div>
        <div v-if="order.amount !== order.pay_amount || orderBonusAmount(order) > 0">
          <dt>{{ t('payment.orders.creditedAmount') }}</dt>
          <dd>{{ order.order_type === 'balance' ? '$' + order.amount.toFixed(2) : formatGatewayAmount(order.amount) }}</dd>
        </div>
      </template>
      <div v-if="hasPaymentType(order)">
        <dt>{{ t('payment.orders.paymentMethod') }}</dt>
        <dd>{{ t(paymentMethodI18nKey(order.payment_type), normalizedOrderPaymentType(order.payment_type)) }}</dd>
      </div>
      <div><dt>{{ t('payment.orders.status') }}</dt><dd><OrderStatusBadge passion :status="displayOrderStatus(order.status)" /></dd></div>
    </dl>
    <dl v-else-if="returnInfo" class="receipt">
      <div v-if="returnInfo.outTradeNo"><dt>{{ t('payment.orders.orderId') }}</dt><dd><bdi>{{ returnInfo.outTradeNo }}</bdi></dd></div>
      <div v-if="returnInfo.money"><dt>{{ t('payment.orders.payAmount') }}</dt><dd>{{ formatGatewayAmount(Number(returnInfo.money) || 0) }}</dd></div>
      <div v-if="returnInfo.type">
        <dt>{{ t('payment.orders.paymentMethod') }}</dt>
        <dd>{{ t(paymentMethodI18nKey(returnInfo.type), normalizedOrderPaymentType(returnInfo.type)) }}</dd>
      </div>
    </dl>
    <div class="checkout-actions">
      <PButton @click="router.push('/purchase')">{{ t('payment.result.backToRecharge') }}</PButton>
      <PButton variant="primary" @click="router.push('/orders')">{{ t('payment.result.viewOrders') }}</PButton>
    </div>
  </CheckoutLayout>
</template>

<script setup lang="ts">
import { ref, computed, onBeforeUnmount, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import OrderStatusBadge from '@/components/payment/OrderStatusBadge.vue'
import CheckoutLayout from '@/components/payment/CheckoutLayout.vue'
import { PButton, PIcon, PIllustration, PSpinner } from '@/components/passion'
import {
  clearPaymentRecoverySnapshot,
  getPaymentRecoveryStorageKey,
  PAYMENT_RECOVERY_GRACE_PERIOD_MS,
  readPaymentRecoverySnapshot,
} from '@/components/payment/paymentFlow'
import { usePaymentStore } from '@/stores/payment'
import { useAuthStore } from '@/stores/auth'
import { useSubscriptionStore } from '@/stores/subscriptions'
import { paymentAPI } from '@/api/payment'
import type { PublicOrderVerifyResult } from '@/api/payment'
import type { OrderStatus, PaymentOrder } from '@/types/payment'
import { formatPaymentAmount, normalizePaymentCurrency } from '@/components/payment/currency'
import { normalizePaymentMethodForDisplay, paymentMethodI18nKey } from './paymentUx'

const i18n = useI18n()
const { t } = i18n
const route = useRoute()
const router = useRouter()
const paymentStore = usePaymentStore()
const authStore = useAuthStore()
const subscriptionStore = useSubscriptionStore()

type ResolvedOrder = PaymentOrder | PublicOrderVerifyResult

const order = ref<ResolvedOrder | null>(null)
const loading = ref(true)
const currency = ref('CNY')

interface ReturnInfo {
  outTradeNo: string
  money: string
  type: string
  tradeStatus: string
}
const returnInfo = ref<ReturnInfo | null>(null)

const PENDING_STATUSES = new Set(['PENDING', 'CREATED', 'WAITING', 'PROCESSING', 'PAID', 'RECHARGING'])
const STATUS_REFRESH_INTERVAL_MS = 2000
const STATUS_REFRESH_SLOW_INTERVAL_MS = 10_000
const STATUS_REFRESH_FAST_ATTEMPTS = 15

let statusRefreshTimer: ReturnType<typeof setTimeout> | null = null
let unmounted = false
let disposed = false
let fulfillmentRefreshStarted = false
const refreshAttempts = ref(0)
const recoveryDeadlineMs = ref(0)

/** 充值金额 = pay_amount / (1 + fee_rate/100)，fee_rate=0 时等于 pay_amount */
const baseAmount = computed(() => {
  if (!hasAmountFields(order.value)) return 0
  const feeRate = Number(order.value.fee_rate) || 0
  if (feeRate <= 0) return order.value.pay_amount ?? 0
  return Math.round((order.value.pay_amount / (1 + feeRate / 100)) * 100) / 100
})

/** 手续费 = pay_amount - baseAmount */
const feeAmount = computed(() => {
  if (!hasAmountFields(order.value)) return 0
  const feeRate = Number(order.value.fee_rate) || 0
  if (feeRate <= 0) return 0
  return Math.round((order.value.pay_amount - baseAmount.value) * 100) / 100
})

const localeCode = computed(() => {
  const raw = i18n.locale as unknown
  if (typeof raw === 'string') return raw
  if (raw && typeof raw === 'object' && 'value' in raw) {
    return String((raw as { value?: string }).value || '')
  }
  return undefined
})

const isSuccess = computed(() => {
  return normalizeOrderStatus(order.value?.status) === 'COMPLETED'
})

const isPending = computed(() => {
  return isPendingStatus(order.value?.status)
})

const unconfirmed = computed(() => !order.value && Boolean(returnInfo.value || readRouteQueryString('resume_token') || Number(readRouteQueryString('order_id')) > 0))
const statusTitle = computed(() => {
  if (unconfirmed.value) return t('payment.result.unconfirmed')
  if (isSuccess.value) {
    return t('payment.result.success')
  }
  if (isPending.value) {
    return t('payment.result.processing')
  }
  if (order.value && normalizeOrderStatus(order.value.status) !== 'FAILED') return t('payment.result.title')
  return t('payment.result.failed')
})

function normalizedOrderPaymentType(paymentType: string): string {
  return normalizePaymentMethodForDisplay(paymentType || '') || paymentType || ''
}

function formatGatewayAmount(value: number): string {
  return formatPaymentAmount(value, currency.value, localeCode.value)
}

function setResolvedOrder(nextOrder: ResolvedOrder | null): void {
  order.value = nextOrder
  if (nextOrder?.expires_at) {
    const expiresAt = Date.parse(nextOrder.expires_at)
    if (Number.isFinite(expiresAt)) {
      recoveryDeadlineMs.value = expiresAt + PAYMENT_RECOVERY_GRACE_PERIOD_MS
    }
  }
  if (nextOrder && 'currency' in nextOrder && nextOrder.currency) {
    currency.value = normalizePaymentCurrency(nextOrder.currency)
  }
  refreshAfterFulfillment(nextOrder)
  if (nextOrder) {
    clearRecoverySnapshotForTerminalOrder(nextOrder)
  }
}

function refreshAfterFulfillment(nextOrder: ResolvedOrder | null): void {
  if (!nextOrder || fulfillmentRefreshStarted || normalizeOrderStatus(nextOrder.status) !== 'COMPLETED') {
    return
  }
  fulfillmentRefreshStarted = true
  if ('order_type' in nextOrder && nextOrder.order_type === 'subscription') {
    if (authStore.isAuthenticated) {
      void subscriptionStore.fetchActiveSubscriptions(true).catch(() => {
        // A refresh failure must not change the confirmed order status.
      })
    }
    return
  }
  if ('order_type' in nextOrder && nextOrder.order_type !== 'balance') {
    return
  }

  void authStore.refreshUser().catch(() => {
    // The order result remains authoritative even if refreshing profile data fails.
  })
}

function hasOrderId(nextOrder: ResolvedOrder | null): nextOrder is PaymentOrder {
  return !!nextOrder && 'id' in nextOrder && typeof nextOrder.id === 'number'
}

function hasAmountFields(nextOrder: ResolvedOrder | null): nextOrder is PaymentOrder {
  return !!nextOrder && 'pay_amount' in nextOrder && typeof nextOrder.pay_amount === 'number' && 'amount' in nextOrder && typeof nextOrder.amount === 'number'
}

/** 充值赠送额度（USD）；老接口/订阅订单没有该字段时视为 0 */
function orderBonusAmount(target: unknown): number {
  const value = (target as { bonus_amount?: unknown } | null | undefined)?.bonus_amount
  return typeof value === 'number' && Number.isFinite(value) && value > 0 ? value : 0
}

function hasPaymentType(nextOrder: ResolvedOrder | null): nextOrder is PaymentOrder {
  return !!nextOrder && 'payment_type' in nextOrder && typeof nextOrder.payment_type === 'string' && nextOrder.payment_type.trim() !== ''
}

function normalizeOrderStatus(status: string | null | undefined): string {
  return String(status || '').trim().toUpperCase()
}

function displayOrderStatus(status: string): OrderStatus {
  return normalizeOrderStatus(status) as OrderStatus
}

function isPendingStatus(status: string | null | undefined): boolean {
  return PENDING_STATUSES.has(normalizeOrderStatus(status))
}

function isRecoverableStatus(status: string | null | undefined): boolean {
  const normalized = normalizeOrderStatus(status)
  return isPendingStatus(normalized)
    || (normalized === 'EXPIRED' && Date.now() <= recoveryDeadlineMs.value)
}

function readRouteQueryString(key: string): string {
  const value = route.query[key]
  if (Array.isArray(value)) {
    return typeof value[0] === 'string' ? value[0] : ''
  }
  return typeof value === 'string' ? value : ''
}

function restoreRecoverySnapshot(context: {
  resumeToken: string
  routeOrderId: number
  routeOutTradeNo: string
}) {
  if (typeof window === 'undefined') {
    return null
  }

  const storageKey = getPaymentRecoveryStorageKey(authStore.user?.id)
  if (!storageKey) {
    return null
  }
  const rawSnapshot = window.localStorage.getItem(storageKey)
  if (!rawSnapshot) {
    return null
  }

  if (context.resumeToken) {
    return readPaymentRecoverySnapshot(rawSnapshot, {
      resumeToken: context.resumeToken,
      allowExpiredRecovery: true,
    })
  }

  if (!context.routeOrderId && !context.routeOutTradeNo) {
    return null
  }

  const restored = readPaymentRecoverySnapshot(rawSnapshot, { allowExpiredRecovery: true })
  if (!restored) {
    return null
  }

  if (context.routeOrderId > 0 && restored.orderId !== context.routeOrderId) {
    return null
  }

  if (context.routeOutTradeNo && restored.outTradeNo !== context.routeOutTradeNo) {
    return null
  }

  return restored
}

async function resolveOrderFromResumeToken(resumeToken: string): Promise<ResolvedOrder | null> {
  try {
    const result = await paymentAPI.resolveOrderPublicByResumeToken(resumeToken)
    return result.data
  } catch (_err: unknown) {
    return null
  }
}

async function resolveOrderFromOutTradeNo(outTradeNo: string): Promise<ResolvedOrder | null> {
  try {
    const result = await paymentAPI.verifyOrder(outTradeNo)
    return result.data
  } catch (_err: unknown) {
    if (disposed) return null
    try {
      const result = await paymentAPI.verifyOrderPublic(outTradeNo)
      return result.data
    } catch (_innerErr: unknown) {
      return null
    }
  }
}

function clearStatusRefreshTimer(): void {
  if (statusRefreshTimer !== null) {
    clearTimeout(statusRefreshTimer)
    statusRefreshTimer = null
  }
}

function clearRecoverySnapshotForTerminalOrder(nextOrder: ResolvedOrder): void {
  const normalizedStatus = normalizeOrderStatus(nextOrder.status)
  if (
    !normalizedStatus
    || isPendingStatus(normalizedStatus)
    || (normalizedStatus === 'EXPIRED' && Date.now() <= recoveryDeadlineMs.value)
  ) return
  const storageKey = getPaymentRecoveryStorageKey(authStore.user?.id)
  if (typeof window === 'undefined' || !storageKey) return
  const snapshot = readPaymentRecoverySnapshot(window.localStorage.getItem(storageKey))
  if (!snapshot) return

  const sameOrderId = hasOrderId(nextOrder) && nextOrder.id === snapshot.orderId
  const sameOrderNumber = snapshot.outTradeNo && nextOrder.out_trade_no === snapshot.outTradeNo
  if (sameOrderId || sameOrderNumber) {
    clearPaymentRecoverySnapshot(window.localStorage, storageKey)
  }
}

function scheduleStatusRefresh(refreshOrder: (() => Promise<ResolvedOrder | null>) | null): void {
  clearStatusRefreshTimer()
  if (!refreshOrder || !isRecoverableStatus(order.value?.status)) {
    if (order.value && normalizeOrderStatus(order.value.status) === 'EXPIRED') {
      clearRecoverySnapshotForTerminalOrder(order.value)
    }
    return
  }

  const delay = refreshAttempts.value < STATUS_REFRESH_FAST_ATTEMPTS
    ? STATUS_REFRESH_INTERVAL_MS
    : STATUS_REFRESH_SLOW_INTERVAL_MS
  statusRefreshTimer = setTimeout(async () => {
    refreshAttempts.value += 1
    const refreshedOrder = await refreshOrder()
    if (unmounted) return

    if (refreshedOrder) {
      setResolvedOrder(refreshedOrder)
    }

    if (isRecoverableStatus(order.value?.status)) {
      scheduleStatusRefresh(refreshOrder)
    } else if (order.value && normalizeOrderStatus(order.value.status) === 'EXPIRED') {
      clearRecoverySnapshotForTerminalOrder(order.value)
    }
  }, delay)
}

onMounted(async () => {
  const resumeToken = readRouteQueryString('resume_token')
  const routeOrderId = Number(readRouteQueryString('order_id')) || 0
  let outTradeNo = readRouteQueryString('out_trade_no')
  let orderId = 0
  let resumeTokenLookupFailed = false

  const restored = restoreRecoverySnapshot({
    resumeToken,
    routeOrderId,
    routeOutTradeNo: outTradeNo,
  })
  if (restored?.orderId) {
    orderId = restored.orderId
    const restoredExpiry = Date.parse(restored.expiresAt)
    if (Number.isFinite(restoredExpiry)) {
      recoveryDeadlineMs.value = restoredExpiry + PAYMENT_RECOVERY_GRACE_PERIOD_MS
    }
  }
  if (restored?.currency) {
    currency.value = normalizePaymentCurrency(restored.currency)
  }
  if (!outTradeNo && restored?.outTradeNo) {
    outTradeNo = restored.outTradeNo
  }

  if (resumeToken) {
    const resolvedOrder = await resolveOrderFromResumeToken(resumeToken)
    if (disposed) return
    if (resolvedOrder) {
      setResolvedOrder(resolvedOrder)
      if (!orderId) {
        orderId = hasOrderId(resolvedOrder) ? resolvedOrder.id : 0
      }
    } else if (routeOrderId > 0) {
      resumeTokenLookupFailed = true
      orderId = routeOrderId
    } else {
      resumeTokenLookupFailed = true
    }
  } else if (routeOrderId > 0) {
    orderId = routeOrderId
  }

  const hasLegacyFallbackContext = readRouteQueryString('trade_status').trim() !== ''
  const shouldUsePublicOutTradeNo = outTradeNo !== '' && (hasLegacyFallbackContext || routeOrderId > 0 || orderId > 0)

  if (!order.value && orderId && (!resumeToken || routeOrderId > 0)) {
    try {
      const result = await paymentStore.pollOrderStatus(orderId)
      if (disposed) return
      setResolvedOrder(result)
    } catch (_err: unknown) {
      if (disposed) return
      // Order lookup failed, will try legacy fallback below when possible.
    }
  }

  if (!order.value && shouldUsePublicOutTradeNo && (!resumeToken || resumeTokenLookupFailed)) {
    const legacyOrder = await resolveOrderFromOutTradeNo(outTradeNo)
    if (disposed) return
    if (legacyOrder) {
      setResolvedOrder(legacyOrder)
      if (!orderId) {
        orderId = hasOrderId(legacyOrder) ? legacyOrder.id : 0
      }
    }
  }

  if (!order.value && !orderId && outTradeNo && hasLegacyFallbackContext) {
    returnInfo.value = {
      outTradeNo,
      money: String(route.query.money || ''),
      type: String(route.query.type || ''),
      tradeStatus: String(route.query.trade_status || ''),
    }
  }

  const refreshOrder = async (): Promise<ResolvedOrder | null> => {
    const currentStatus = normalizeOrderStatus(order.value?.status)
    if (currentStatus === 'EXPIRED' && resumeToken) {
      const resolvedOrder = await resolveOrderFromResumeToken(resumeToken)
      if (disposed) return null
      if (resolvedOrder) {
        return resolvedOrder
      }
    }

    if (orderId) {
      try {
        const polledOrder = await paymentStore.pollOrderStatus(orderId)
        if (polledOrder) return polledOrder
      } catch (_err: unknown) {
        if (disposed) return null
        // Fall through to legacy public verification when order polling is unavailable.
      }
    }

    if (resumeToken) {
      const resolvedOrder = await resolveOrderFromResumeToken(resumeToken)
      if (resolvedOrder) return resolvedOrder
    }

    if (shouldUsePublicOutTradeNo) {
      return await resolveOrderFromOutTradeNo(outTradeNo)
    }

    return null
  }

  if (unmounted) return

  if (isRecoverableStatus(order.value?.status)) {
    scheduleStatusRefresh(refreshOrder)
  }
  loading.value = false
})

onBeforeUnmount(() => {
  unmounted = true
	disposed = true
  clearStatusRefreshTimer()
})
</script>

<style scoped>
.receipt { margin: 0; padding: var(--p-space-12) var(--p-space-16); border: 1px solid var(--p-color-border-subtle); border-radius: var(--p-radius-surface); background: var(--p-color-surface); }
.receipt > div { display: grid; grid-template-columns: minmax(0, 2fr) minmax(0, 3fr); gap: var(--p-space-12); align-items: baseline; padding-block: var(--p-space-6); }
dt { color: var(--p-color-text-secondary); }
dd { text-align: end; font-weight: 500; }
dd bdi { font: var(--p-type-code); }
.paid dd { font: var(--p-type-section); }
.unconfirmed { color: var(--p-color-warning); }
</style>
