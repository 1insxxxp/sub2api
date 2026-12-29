<template>
  <CheckoutLayout>
    <template v-if="outcome === 'success'">
      <div class="checkout-status" role="status">
        <PIcon name="checkCircle" size="large" class="success" />
        <h1>{{ paidOrder?.status === 'COMPLETED' ? (props.orderType === 'subscription' ? t('payment.result.subscriptionSuccess') : t('payment.result.success')) : t('payment.status.paid') }}</h1>
        <p v-if="paidOrder?.status !== 'COMPLETED'">{{ t('payment.paidProcessing') }}</p>
      </div>
      <dl v-if="paidOrder">
        <div><dt>{{ t('payment.orders.orderId') }}</dt><dd>#{{ paidOrder.id }}</dd></div>
        <div v-if="paidOrder.out_trade_no"><dt>{{ t('payment.orders.orderNo') }}</dt><dd><bdi>{{ paidOrder.out_trade_no }}</bdi></dd></div>
        <div><dt>{{ t('payment.orders.amount') }}</dt><dd>
          {{ creditedAmountSymbol }}{{ paidOrder.amount.toFixed(2) }}
          <small v-if="(paidOrder.bonus_amount ?? 0) > 0">({{ t('payment.orders.bonusIncluded', { amount: creditedAmountSymbol + (paidOrder.bonus_amount ?? 0).toFixed(2) }) }})</small>
        </dd></div>
        <div><dt>{{ t('payment.orders.payAmount') }}</dt><dd>{{ formatGatewayAmount(paidOrder.pay_amount, paidOrder.currency) }}</dd></div>
      </dl>
      <div class="checkout-actions">
        <PButton v-if="paidOrder?.status !== 'COMPLETED'" @click="emit('orders')">{{ t('payment.result.viewOrders') }}</PButton>
        <PButton variant="primary" @click="handleDone">{{ t('common.confirm') }}</PButton>
      </div>
    </template>
    <template v-else-if="outcome === 'cancelled' || outcome === 'expired'">
      <div class="checkout-status" role="status">
        <PIcon :name="outcome === 'cancelled' ? 'x' : 'clock'" size="large" />
        <h1>{{ outcome === 'cancelled' ? t('payment.qr.cancelled') : t('payment.qr.expired') }}</h1>
        <p>{{ outcome === 'cancelled' ? t('payment.qr.cancelledDesc') : recoveryWindowClosed ? t('payment.qr.expiredDesc') : t('payment.result.processingHint') }}</p>
      </div>
      <PButton v-if="outcome === 'cancelled' || recoveryWindowClosed" variant="primary" @click="handleDone">{{ t('common.confirm') }}</PButton>
    </template>
    <template v-else>
      <div v-if="isMobileAlipayDeepLink && !deepLinkFallbackVisible" class="checkout-status" role="status">
        <PSpinner v-if="deepLinkState === 'launching'" :size="24" :label="t('payment.qr.alipayOpening')" />
        <PIcon v-else name="externalLink" size="large" />
        <h1>{{ deepLinkState === 'backgrounded' ? t('payment.qr.alipayContinueInApp') : t('payment.qr.alipayOpening') }}</h1>
        <p>{{ t('payment.qr.alipayWaitingHint') }}</p>
        <PButton v-if="deepLinkState === 'backgrounded'" data-test="reopen-alipay" @click="reopenAlipay">
          <PIcon name="externalLink" size="small" />{{ t('payment.qr.reopenAlipay') }}
        </PButton>
      </div>
      <div v-else-if="showQRCode" class="checkout-status" :data-test="isMobileAlipayDeepLink ? 'alipay-qr-fallback' : undefined">
        <h1>{{ isMobileAlipayDeepLink ? t('payment.qr.alipayFallbackTitle') : scanTitle }}</h1>
        <p v-if="isMobileAlipayDeepLink">{{ t('payment.qr.alipayFallbackHint') }}</p>
        <strong>{{ displayPaymentAmount }}</strong>
        <canvas ref="qrCanvas" class="checkout-code" role="img" :aria-label="scanTitle" />
        <p v-if="isMobileAlipayDeepLink">{{ t('payment.qr.alipaySaveAndScanHint') }}</p>
        <p v-else-if="scanHint">{{ scanHint }}</p>
      </div>
      <div v-else class="checkout-status" role="status">
        <PSpinner :size="24" :label="t('payment.qr.waitingPayment')" />
        <h1>{{ t('payment.qr.payInNewWindow') }}</h1>
        <p>{{ t('payment.qr.payInNewWindowHint') }}</p>
      </div>
      <dl>
        <div v-if="!showQRCode"><dt>{{ t('payment.orders.payAmount') }}</dt><dd>{{ displayPaymentAmount }}</dd></div>
        <div><dt>{{ t('payment.orders.orderNo') }}</dt><dd><bdi>{{ displayOrderNumber }}</bdi></dd></div>
        <div><dt>{{ t('payment.qr.expiresIn') }}</dt><dd role="timer">{{ countdownDisplay }}</dd></div>
      </dl>
      <div v-if="isMobileAlipayDeepLink && deepLinkFallbackVisible" class="checkout-actions">
        <PButton variant="primary" data-test="reopen-alipay" @click="reopenAlipay"><PIcon name="externalLink" size="small" />{{ t('payment.qr.reopenAlipay') }}</PButton>
        <PButton data-test="save-alipay-qr" @click="saveQRCode"><PIcon name="download" size="small" />{{ t('payment.qr.saveQRCode') }}</PButton>
        <PButton @click="handleDone">{{ t('payment.result.backToRecharge') }}</PButton>
      </div>
      <div v-else-if="!isMobileAlipayDeepLink" class="checkout-actions">
        <PButton v-if="payUrl" data-test="reopen-popup" @click="reopenPopup"><PIcon name="externalLink" size="small" />{{ t('payment.qr.openPayWindow') }}</PButton>
        <PButton :loading="cancelling" @click="handleCancel">{{ t('payment.qr.cancelOrder') }}</PButton>
      </div>
      <p v-if="!deepLinkFallbackVisible" class="waiting">{{ t('payment.qr.waitingPayment') }}</p>
    </template>
  </CheckoutLayout>
</template>

<script setup lang="ts">
import { ref, computed, watch, onMounted, onUnmounted, nextTick } from 'vue'
import { useI18n } from 'vue-i18n'
import { usePaymentStore } from '@/stores/payment'
import { useAppStore } from '@/stores'
import { paymentAPI } from '@/api/payment'
import { extractI18nErrorMessage } from '@/utils/apiError'
import { getPaymentPopupFeatures, isBuiltInAlipayMethod, isBuiltInWxpayMethod } from '@/components/payment/providerConfig'
import { PAYMENT_RECOVERY_GRACE_PERIOD_MS } from '@/components/payment/paymentFlow'
import { createPaymentOrderRecovery } from '@/components/payment/paymentOrderRecovery'
import { currencySymbol, formatPaymentAmount, normalizePaymentCurrency } from '@/components/payment/currency'
import type { PaymentOrder } from '@/types/payment'
import { PButton, PIcon, PSpinner } from '@/components/passion'
import CheckoutLayout from './CheckoutLayout.vue'
import QRCode from 'qrcode'
import {
  createAlipayDeepLinkLauncher,
  type AlipayDeepLinkLauncher,
  type AlipayDeepLinkState,
} from './alipayDeepLink'

const props = defineProps<{
  orderId: number
  amount?: number
  payAmount?: number
  qrCode: string
  expiresAt: string
  paymentType: string
  payUrl?: string
  orderType?: string
  currency?: string
  outTradeNo?: string
  mobileAlipayDeepLink?: boolean
}>()

type PaymentOutcome = 'success' | 'cancelled' | 'expired'

const emit = defineEmits<{
  orders: []
  done: []
  success: []
  settled: [outcome: PaymentOutcome]
}>()

const i18n = useI18n()
const { t } = i18n
const paymentStore = usePaymentStore()
const appStore = useAppStore()

const qrCanvas = ref<HTMLCanvasElement | null>(null)
const qrUrl = ref('')
const remainingSeconds = ref(0)
const cancelling = ref(false)
const paidOrder = ref<PaymentOrder | null>(null)
const deepLinkState = ref<AlipayDeepLinkState>('idle')
const deepLinkFallbackVisible = ref(false)
const recoveryWindowClosed = ref(false)
const paymentCurrency = computed(() => normalizePaymentCurrency(props.currency))
const creditedAmountSymbol = currencySymbol('USD')
const localeCode = computed(() => {
  const raw = i18n.locale as unknown
  if (typeof raw === 'string') return raw
  if (raw && typeof raw === 'object' && 'value' in raw) {
    return String((raw as { value?: string }).value || '')
  }
  return undefined
})

// Terminal outcome: null = still active, 'success' | 'cancelled' | 'expired'
const outcome = ref<PaymentOutcome | null>(null)

let pollTimer: ReturnType<typeof setInterval> | null = null
let countdownTimer: ReturnType<typeof setInterval> | null = null
let expiresAtMs = 0
let active = true
let alipayLauncher: AlipayDeepLinkLauncher | null = null
let settledEmitted = false

const PAYMENT_STATUS_POLL_INTERVAL_MS = 3000
const EXPIRED_PAYMENT_STATUS_POLL_INTERVAL_MS = 10000

const isAlipay = computed(() => isBuiltInAlipayMethod(props.paymentType))
const isWxpay = computed(() => isBuiltInWxpayMethod(props.paymentType))
const isMobileAlipayDeepLink = computed(() => props.mobileAlipayDeepLink === true && isAlipay.value && !!qrUrl.value)
const showQRCode = computed(() => !!qrUrl.value && (!isMobileAlipayDeepLink.value || deepLinkFallbackVisible.value))

const scanTitle = computed(() => {
  if (isAlipay.value) return t('payment.qr.scanAlipay')
  if (isWxpay.value) return t('payment.qr.scanWxpay')
  return t('payment.qr.scanToPay')
})

const scanHint = computed(() => {
  if (isAlipay.value) return t('payment.qr.scanAlipayHint')
  if (isWxpay.value) return t('payment.qr.scanWxpayHint')
  return ''
})

const countdownDisplay = computed(() => {
  const m = Math.floor(remainingSeconds.value / 60)
  const s = remainingSeconds.value % 60
  return m.toString().padStart(2, '0') + ':' + s.toString().padStart(2, '0')
})

const displayPaymentAmount = computed(() => formatGatewayAmount(props.payAmount || props.amount || 0))
const displayOrderNumber = computed(() => props.outTradeNo || `#${props.orderId}`)

function formatGatewayAmount(value: number, currency?: string | null): string {
  return formatPaymentAmount(value, currency || paymentCurrency.value, localeCode.value)
}

function isSuccessStatus(status: string | null | undefined): boolean {
  return status === 'COMPLETED' || status === 'PAID' || status === 'RECHARGING'
}

function reopenPopup() {
  if (props.payUrl) {
    const win = window.open(props.payUrl, 'paymentPopup', getPaymentPopupFeatures())
    if (!win || win.closed) {
      window.location.href = props.payUrl
    }
  }
}

function setOutcome(next: PaymentOutcome) {
  outcome.value = next
  if (!settledEmitted) {
    settledEmitted = true
    emit('settled', next)
  }
}

function startPolling(intervalMs: number) {
  if (pollTimer) clearInterval(pollTimer)
  pollTimer = setInterval(pollStatus, intervalMs)
}

function finishExpiredOrder() {
  if (recoveryWindowClosed.value) return
  recoveryWindowClosed.value = true
  cleanup()
  outcome.value = 'expired'
  if (!settledEmitted) {
    settledEmitted = true
    emit('settled', 'expired')
  }
}

function markOrderExpired() {
  if (outcome.value === 'success' || outcome.value === 'cancelled' || recoveryWindowClosed.value) return
  outcome.value = 'expired'
  if (countdownTimer) {
    clearInterval(countdownTimer)
    countdownTimer = null
  }

  if (Date.now() >= expiresAtMs + PAYMENT_RECOVERY_GRACE_PERIOD_MS) {
    finishExpiredOrder()
    return
  }

  startPolling(EXPIRED_PAYMENT_STATUS_POLL_INTERVAL_MS)
}

async function renderQR() {
  await nextTick()
  if (!showQRCode.value || !qrCanvas.value || !qrUrl.value) return
  await QRCode.toCanvas(qrCanvas.value, qrUrl.value, {
    width: 220, margin: 2,
    errorCorrectionLevel: 'M',
  })
}

function updateDeepLinkState(state: AlipayDeepLinkState) {
  deepLinkState.value = state
  if (state === 'fallback') {
    deepLinkFallbackVisible.value = true
    renderQR()
  } else if (state === 'backgrounded') {
    deepLinkFallbackVisible.value = false
  }
}

function reopenAlipay() {
  alipayLauncher?.launch()
}

function saveQRCode() {
  const canvas = qrCanvas.value
  if (!canvas) return
  const link = document.createElement('a')
  link.href = canvas.toDataURL('image/png')
  link.download = `alipay-${props.outTradeNo || props.orderId}.png`
  document.body.appendChild(link)
  link.click()
  link.remove()
}

let pollInFlight = false
async function pollStatus() {
  if (!active || !props.orderId || (outcome.value && outcome.value !== 'expired') || recoveryWindowClosed.value) return
  // 防重入：接口（含 verifyOrder 二次确认）响应慢于 3 秒轮询间隔时避免并发重叠请求。
  if (pollInFlight) return
  pollInFlight = true
  try {
    let order = await paymentStore.pollOrderStatus(props.orderId)
    if (!order) return
    // 已进入终态则不再处理迟到的响应。
    if (!active || recoveryWindowClosed.value || (outcome.value && outcome.value !== 'expired')) return
    order = await recoverOrder(order)
    if (!active || recoveryWindowClosed.value || (outcome.value && outcome.value !== 'expired')) return
    if (isSuccessStatus(order.status)) {
      cleanup()
      recoveryWindowClosed.value = true
      paidOrder.value = order
      setOutcome('success')
      emit('success')
    } else if (order.status === 'CANCELLED') {
      cleanup()
      setOutcome('cancelled')
    } else if (order.status === 'EXPIRED' || order.status === 'FAILED') {
      markOrderExpired()
    }
  } finally {
    pollInFlight = false
    if (active && outcome.value === 'expired' && Date.now() >= expiresAtMs + PAYMENT_RECOVERY_GRACE_PERIOD_MS) {
      finishExpiredOrder()
    }
  }
}

function startCountdown(seconds: number) {
  remainingSeconds.value = Math.max(0, seconds)
  const deadline = Date.now() + remainingSeconds.value * 1000
  if (remainingSeconds.value <= 0) { markOrderExpired(); return }
  countdownTimer = setInterval(() => {
    remainingSeconds.value = Math.max(0, Math.floor((deadline - Date.now()) / 1000))
    if (remainingSeconds.value <= 0) markOrderExpired()
  }, 1000)
}

async function handleCancel() {
  if (!props.orderId || cancelling.value) return
  cancelling.value = true
  try {
    await paymentAPI.cancelOrder(props.orderId)
    cleanup()
    setOutcome('cancelled')
  } catch (err: unknown) {
    appStore.showError(extractI18nErrorMessage(err, t, 'payment.errors', t('common.error')))
  } finally {
    cancelling.value = false
  }
}

function handleDone() { cleanup(); emit('done') }

function cleanup() {
  active = false
  if (pollTimer) { clearInterval(pollTimer); pollTimer = null }
  if (countdownTimer) { clearInterval(countdownTimer); countdownTimer = null }
  alipayLauncher?.dispose()
  alipayLauncher = null
}

// Initialize on mount
qrUrl.value = props.qrCode
let seconds = 30 * 60
if (props.expiresAt) {
  const parsedExpiresAt = Date.parse(props.expiresAt)
  if (Number.isFinite(parsedExpiresAt)) {
    expiresAtMs = parsedExpiresAt
    seconds = Math.floor((expiresAtMs - Date.now()) / 1000)
  }
}
if (!expiresAtMs) expiresAtMs = Date.now() + seconds * 1000
const recoverOrder = createPaymentOrderRecovery(expiresAtMs)
startPolling(PAYMENT_STATUS_POLL_INTERVAL_MS)
startCountdown(seconds)
renderQR()

watch([() => qrUrl.value, showQRCode], () => renderQR())
onMounted(() => {
  if (!isMobileAlipayDeepLink.value) return
  alipayLauncher = createAlipayDeepLinkLauncher({
    qrCode: qrUrl.value,
    document,
    lifecycleTarget: window,
    userAgent: window.navigator.userAgent,
    assignLocation: (url) => window.location.assign(url),
    onStateChange: updateDeepLinkState,
  })
  alipayLauncher.launch()
})
onUnmounted(() => cleanup())
</script>

<style scoped>
.success { color: var(--p-color-success); }
dl { margin: 0; padding: var(--p-space-12) var(--p-space-16); border: 1px solid var(--p-color-border-subtle); border-radius: var(--p-radius-surface); background: var(--p-color-surface); }
dl > div { display: grid; grid-template-columns: minmax(0, 2fr) minmax(0, 3fr); gap: var(--p-space-12); padding-block: var(--p-space-6); align-items: baseline; }
dt, .waiting { color: var(--p-color-text-secondary); }
dd { text-align: end; font-weight: 600; }
bdi { font: var(--p-type-code); }
small { color: var(--p-color-success); display: block; }
.waiting { text-align: center; font: var(--p-type-caption); }
.checkout-code { width: min(220px, 100%); height: auto; aspect-ratio: 1; }
</style>
