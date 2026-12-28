<template>
  <AppLayout>
    <CheckoutLayout class="qr-payment-layout">
      <section class="qr-payment-card" :class="{ 'qr-payment-card-expired': expired }">
        <template v-if="expired">
          <PInlineAlert tone="warning" :title="t('payment.qr.expired')">{{ t('payment.qr.expiredDesc') }}</PInlineAlert>
          <div class="qr-payment-actions">
            <PButton @click="router.push('/orders')">{{ t('payment.result.viewOrders') }}</PButton>
            <PButton variant="primary" @click="router.push('/purchase')">{{ t('payment.result.backToRecharge') }}</PButton>
          </div>
        </template>
        <template v-else>
          <header class="qr-payment-heading">
            <div class="qr-payment-method-mark" aria-hidden="true">
              <img v-if="isAlipay" :src="alipayIcon" alt="" />
              <img v-else-if="isWxpay" :src="wxpayIcon" alt="" />
              <PIcon v-else name="creditCard" />
            </div>
            <div class="qr-payment-copy">
              <p class="qr-payment-eyebrow">{{ t('payment.paymentMethod') }}</p>
              <h1>{{ qrUrl ? scanTitle : t('payment.qr.payInNewWindow') }}</h1>
              <p v-if="qrUrl && scanHint">{{ scanHint }}</p>
              <p v-else-if="!qrUrl">{{ t('payment.qr.payInNewWindowHint') }}</p>
            </div>
            <PStatusBadge class="qr-payment-badge" role="status" :label="t('payment.status.pending')" />
          </header>

          <div v-if="qrUrl" class="qr-payment-code-area">
            <div class="qr-payment-code-frame">
              <canvas v-if="qrUrl" ref="qrCanvas" width="256" height="256" class="checkout-code" role="img" :aria-label="scanTitle" />
            </div>
            <div class="qr-payment-countdown">
              <div class="qr-payment-countdown-line">
                <span>{{ t('payment.qr.expiresIn') }}</span>
                <strong role="timer" :aria-label="t('payment.qr.expiresIn')">{{ countdownDisplay }}</strong>
              </div>
              <div
                class="qr-payment-progress"
                role="progressbar"
                :aria-label="t('payment.qr.expiresIn')"
                aria-valuemin="0"
                aria-valuemax="100"
                :aria-valuenow="Math.round(countdownProgress)"
              >
                <span :style="{ width: `${countdownProgress}%` }" />
              </div>
            </div>
          </div>
          <div v-else class="qr-payment-link-area">
            <div class="qr-payment-countdown-line">
              <span>{{ t('payment.qr.expiresIn') }}</span>
              <strong role="timer" :aria-label="t('payment.qr.expiresIn')">{{ countdownDisplay }}</strong>
            </div>
          </div>

          <div class="qr-payment-actions">
            <a v-if="payUrl && !qrUrl" :href="payUrl" target="_blank" rel="noopener noreferrer" class="p-button" data-variant="primary">
              {{ t('payment.qr.openPayWindow') }}
            </a>
            <PButton v-if="orderId" :loading="cancelling" @click="handleCancel">
              {{ cancelling ? t('common.processing') : t('payment.qr.cancelOrder') }}
            </PButton>
          </div>
        </template>
      </section>
    </CheckoutLayout>
  </AppLayout>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted, nextTick } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import AppLayout from '@/components/layout/AppLayout.vue'
import CheckoutLayout from '@/components/payment/CheckoutLayout.vue'
import { PButton, PIcon, PInlineAlert, PStatusBadge } from '@/components/passion'
import { usePaymentStore } from '@/stores/payment'
import { paymentAPI } from '@/api/payment'
import { extractI18nErrorMessage } from '@/utils/apiError'
import { useAppStore } from '@/stores'
import { isBuiltInAlipayMethod, isBuiltInWxpayMethod } from '@/components/payment/providerConfig'
import { PAYMENT_RECOVERY_GRACE_PERIOD_MS } from '@/components/payment/paymentFlow'
import { createPaymentOrderRecovery } from '@/components/payment/paymentOrderRecovery'
import QRCode from 'qrcode'
import alipayIcon from '@/assets/icons/alipay.svg'
import wxpayIcon from '@/assets/icons/wxpay.svg'

const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const paymentStore = usePaymentStore()
const appStore = useAppStore()

const qrCanvas = ref<HTMLCanvasElement | null>(null)
const qrUrl = ref('')
const payUrl = ref('')
const orderId = ref(0)
const remainingSeconds = ref(0)
const initialRemainingSeconds = ref(0)
const expired = ref(false)
const cancelling = ref(false)
const paymentType = ref('')

let pollTimer: ReturnType<typeof setTimeout> | null = null
let countdownTimer: ReturnType<typeof setInterval> | null = null
let expiresAtMs = 0
let pollingActive = false
let recoverOrder: ReturnType<typeof createPaymentOrderRecovery>

const countdownDisplay = computed(() => {
  const m = Math.floor(remainingSeconds.value / 60)
  const s = remainingSeconds.value % 60
  return m.toString().padStart(2, '0') + ':' + s.toString().padStart(2, '0')
})
const countdownProgress = computed(() => initialRemainingSeconds.value > 0
  ? Math.max(0, Math.min(100, remainingSeconds.value / initialRemainingSeconds.value * 100))
  : 0)

const isAlipay = computed(() => isBuiltInAlipayMethod(paymentType.value))
const isWxpay = computed(() => isBuiltInWxpayMethod(paymentType.value))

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

function getLogoForType(): string | null {
  if (isAlipay.value) return alipayIcon
  if (isWxpay.value) return wxpayIcon
  return null
}

async function renderQR() {
  await nextTick()
  if (!qrCanvas.value || !qrUrl.value) return

  // Use medium error correction to support logo overlay while keeping QR code scannable
  const logoSrc = getLogoForType()
  await QRCode.toCanvas(qrCanvas.value, qrUrl.value, {
    width: 256,
    margin: 2,
    errorCorrectionLevel: logoSrc ? 'M' : 'L',
  })

  // Let the layout shrink the square on narrow screens after QRCode writes inline dimensions.
  if (!qrCanvas.value) return
  qrCanvas.value.style.removeProperty('height')
  if (!logoSrc) return

  // Draw logo in center of QR code
  const canvas = qrCanvas.value
  const ctx = canvas.getContext('2d')
  if (!ctx) return

  const img = new Image()
  img.src = logoSrc
  img.onload = () => {
    const logoSize = 48
    const x = (canvas.width - logoSize) / 2
    const y = (canvas.height - logoSize) / 2
    // White background with rounded corners
    const pad = 5
    ctx.fillStyle = '#FFFFFF'
    ctx.beginPath()
    const r = 6
    ctx.moveTo(x - pad + r, y - pad)
    ctx.arcTo(x + logoSize + pad, y - pad, x + logoSize + pad, y + logoSize + pad, r)
    ctx.arcTo(x + logoSize + pad, y + logoSize + pad, x - pad, y + logoSize + pad, r)
    ctx.arcTo(x - pad, y + logoSize + pad, x - pad, y - pad, r)
    ctx.arcTo(x - pad, y - pad, x + logoSize + pad, y - pad, r)
    ctx.fill()
    // Draw logo
    ctx.drawImage(img, x, y, logoSize, logoSize)
  }
}

let pollInFlight = false
async function pollStatus() {
  if (!orderId.value || !pollingActive) return
  // 防重入：接口响应慢于 3 秒轮询间隔时避免并发重叠请求与重复跳转。
  if (pollInFlight) return
  pollInFlight = true
  try {
    let order = await paymentStore.pollOrderStatus(orderId.value)
    if (!order) return
    if (!pollingActive) return
    order = await recoverOrder(order)
    if (!pollingActive) return
    if (order.status === 'COMPLETED' || order.status === 'PAID' || order.status === 'RECHARGING') {
      expired.value = false
      cleanup()
      router.push({ path: '/payment/result', query: { order_id: String(orderId.value), status: 'success' } })
      return
    }
    if (order.status === 'EXPIRED') {
      expired.value = true
    } else if (order.status === 'CANCELLED' || order.status === 'FAILED') {
      cleanup()
      expired.value = true
      return
    }
  } finally {
    pollInFlight = false
    schedulePoll()
  }
}

function schedulePoll() {
  if (!pollingActive || pollTimer) return
  if (Date.now() >= expiresAtMs + PAYMENT_RECOVERY_GRACE_PERIOD_MS) {
    cleanup()
    expired.value = true
    return
  }
  const normalDelay = Date.now() >= expiresAtMs ? 10_000 : 3_000
  const delay = Math.min(normalDelay, expiresAtMs + PAYMENT_RECOVERY_GRACE_PERIOD_MS - Date.now())
  pollTimer = setTimeout(() => {
    pollTimer = null
    void pollStatus()
  }, delay)
}

function startCountdown(seconds: number) {
  remainingSeconds.value = Math.max(0, seconds)
  initialRemainingSeconds.value = remainingSeconds.value
  const deadline = Date.now() + remainingSeconds.value * 1000
  if (remainingSeconds.value <= 0) {
    expired.value = true
    return
  }
  countdownTimer = setInterval(() => {
    remainingSeconds.value = Math.max(0, Math.floor((deadline - Date.now()) / 1000))
    if (remainingSeconds.value <= 0) {
      expired.value = true
      if (countdownTimer) {
        clearInterval(countdownTimer)
        countdownTimer = null
      }
    }
  }, 1000)
}

async function handleCancel() {
  if (!orderId.value || cancelling.value) return
  cancelling.value = true
  try {
    await paymentAPI.cancelOrder(orderId.value)
    cleanup()
    router.push('/purchase')
  } catch (err: unknown) {
    appStore.showError(extractI18nErrorMessage(err, t, 'payment.errors', t('common.error')))
  } finally {
    cancelling.value = false
  }
}

function cleanup() {
  pollingActive = false
  if (pollTimer) { clearTimeout(pollTimer); pollTimer = null }
  if (countdownTimer) { clearInterval(countdownTimer); countdownTimer = null }
}

onMounted(() => {
  orderId.value = Number(route.query.order_id) || 0
  qrUrl.value = String(route.query.qr || '')
  payUrl.value = String(route.query.pay_url || '')
  paymentType.value = String(route.query.payment_type || '')

  // Calculate countdown from expiresAt
  const expiresAtStr = String(route.query.expires_at || '')
  let seconds = 30 * 60 // fallback: 30 minutes
  if (expiresAtStr) {
    const expiresAt = new Date(expiresAtStr)
    const now = new Date()
    if (Number.isFinite(expiresAt.getTime())) {
      expiresAtMs = expiresAt.getTime()
      seconds = Math.floor((expiresAtMs - now.getTime()) / 1000)
    }
  }
  if (!expiresAtMs) expiresAtMs = Date.now() + seconds * 1000
  recoverOrder = createPaymentOrderRecovery(expiresAtMs)
  startCountdown(seconds)
  pollingActive = orderId.value > 0
  schedulePoll()
  renderQR()
})

onUnmounted(() => cleanup())
</script>

<style scoped>
.qr-payment-layout :deep(.checkout-content) { width: min(100%, 520px); }
.qr-payment-card {
  --qr-code-paper: #fff;
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  gap: 20px;
  width: 100%;
  min-width: 0;
  box-sizing: border-box;
  padding: 24px;
  border: 1px solid var(--p-color-border-subtle);
  border-radius: var(--p-radius-surface);
  background: var(--p-color-surface);
  color: var(--p-color-text);
}
.qr-payment-heading { display: grid; grid-template-columns: 40px minmax(0, 1fr) auto; align-items: start; gap: 12px; }
.qr-payment-method-mark {
  display: grid;
  width: 40px;
  aspect-ratio: 1;
  place-items: center;
  overflow: hidden;
  border: 1px solid var(--p-color-border-subtle);
  border-radius: var(--p-radius-control);
  background: var(--p-color-surface-muted);
  color: var(--p-color-text);
}
.qr-payment-method-mark img { width: 26px; height: 26px; object-fit: contain; }
.qr-payment-copy { display: grid; min-width: 0; gap: 4px; }
.qr-payment-copy h1 { margin: 0; font: var(--p-type-section); text-wrap: balance; }
.qr-payment-copy p { margin: 0; color: var(--p-color-text-secondary); font: var(--p-type-label); overflow-wrap: anywhere; }
.qr-payment-copy .qr-payment-eyebrow { color: var(--p-color-text-secondary); font: var(--p-type-caption); }
.qr-payment-badge { justify-self: end; margin-block-start: 2px; }
.qr-payment-code-area { display: grid; grid-template-columns: minmax(0, 1fr); justify-items: center; gap: 20px; padding-block: 4px 0; }
.qr-payment-code-frame {
  display: grid;
  width: min(100%, 304px);
  box-sizing: border-box;
  aspect-ratio: 1;
  place-items: center;
  padding: 20px;
  border: 1px solid var(--p-color-border-subtle);
  border-radius: var(--p-radius-surface);
  background: var(--qr-code-paper);
}
.qr-payment-code-frame :deep(.checkout-code) { width: 100%; max-width: 100%; aspect-ratio: 1; height: auto; }
.qr-payment-countdown { display: grid; width: min(100%, 304px); gap: 8px; }
.qr-payment-countdown-line { display: flex; align-items: baseline; justify-content: space-between; gap: 12px; color: var(--p-color-text-secondary); font: var(--p-type-label); }
.qr-payment-countdown-line strong { color: var(--p-color-text); font: var(--p-type-metric); font-variant-numeric: tabular-nums; }
.qr-payment-progress { height: 4px; overflow: hidden; border-radius: 999px; background: var(--p-color-surface-muted); }
.qr-payment-progress span { display: block; height: 100%; border-radius: inherit; background: var(--p-color-brand); transition: width 900ms linear; }
.qr-payment-link-area { display: flex; align-items: center; justify-content: space-between; gap: 12px; padding: 14px 16px; border: 1px solid var(--p-color-border-subtle); border-radius: var(--p-radius-control); background: var(--p-color-surface-muted); }
.qr-payment-actions { display: flex; justify-content: flex-end; gap: 8px; padding-block-start: 4px; border-block-start: 1px solid var(--p-color-border-subtle); }
.qr-payment-actions > * { box-sizing: border-box; flex: 1 1 148px; min-height: var(--p-size-touch-target); }
.qr-payment-card-expired { align-content: center; }
@media (max-width: 639px) {
  .qr-payment-card { gap: 16px; padding: 18px; }
  .qr-payment-heading { grid-template-columns: 36px minmax(0, 1fr); gap: 10px; }
  .qr-payment-method-mark { width: 36px; }
  .qr-payment-badge { grid-column: 2; justify-self: start; margin-block-start: 0; }
  .qr-payment-code-frame { width: min(100%, 288px); padding: 16px; }
  .qr-payment-actions { flex-direction: column-reverse; }
  .qr-payment-actions > * { flex-basis: auto; width: 100%; }
}
@media (prefers-reduced-motion: reduce) {
  .qr-payment-progress span { transition: none; }
}
</style>
