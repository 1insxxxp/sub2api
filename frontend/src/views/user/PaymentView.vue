<template>
  <component :is="pageShell">
    <div v-bind="appearance" class="passion-ui user-workspace purchase-page purchase">
      <PPageHeader v-if="!embedded" :title="t('payment.title')" />
      <div v-if="loading" class="purchase-busy"><PSpinner :size="24" :label="t('common.loading')" announce /></div>
      <PaymentStatusPanel v-else-if="paymentPhase === 'paying'"
        :order-id="paymentState.orderId"
        :amount="paymentState.amount"
        :pay-amount="paymentState.payAmount"
        :qr-code="paymentState.qrCode"
        :expires-at="paymentState.expiresAt"
        :payment-type="paymentState.paymentType"
        :pay-url="paymentState.payUrl"
        :order-type="paymentState.orderType"
        :currency="paymentState.currency || selectedCurrency"
        :out-trade-no="paymentState.outTradeNo"
        :mobile-alipay-deep-link="paymentState.alipayMobilePrecreateDeepLink"
        @done="onPaymentDone"
        @orders="router.push('/orders')"
        @success="onPaymentSuccess"
        @settled="onPaymentSettled"
      />
      <template v-else>
        <header v-if="!selectedPlan && tabs.length" class="purchase-header">
          <PSegmentedControl v-if="tabs.length > 1" v-model="activeTab" :label="t('payment.title')"
            :options="tabs.map(tab => ({ value: tab.key, label: tab.label }))" />
          <h2 v-else>{{ tabs[0].label }}</h2>
          <dl v-if="activeTab === 'recharge'" class="account">
            <div class="account-owner">
              <dt>
                <PAvatar v-if="user?.avatar_url?.trim()" :src="user.avatar_url" :name="user.username || ''" :size="32" />
                <DefaultUserAvatar v-else size="sm" />
                {{ t('payment.rechargeAccount') }}
              </dt>
              <dd>{{ user?.username || '' }}</dd>
            </div>
            <div><dt>{{ t('payment.currentBalance') }}</dt><dd>{{ formatCreditedAmount(user?.balance ?? 0) }}</dd></div>
          </dl>
        </header>
        <RedeemView v-if="activeTab === 'redeem'" embedded />
        <PEmptyState v-else-if="!tabs.length" :title="t('payment.billingUnavailable')" illustration="empty" />
        <template v-else-if="activeTab === 'subscription' && !selectedPlan">
          <PEmptyState v-if="!checkout.plans.length" :title="t('payment.noPlans')" icon="gift" />
          <div v-else class="plans">
            <SubscriptionPlanCard v-for="plan in checkout.plans" :key="plan.id" :plan="plan" :active-subscriptions="activeSubscriptions" @select="selectPlan" />
          </div>
          <section v-if="activeSubscriptions.length" class="subscriptions">
            <h2>{{ t('payment.activeSubscription') }}</h2>
            <article v-for="sub in activeSubscriptions" :key="sub.id">
              <header><strong>{{ sub.group?.name || t('payment.groupFallback', { id: sub.group_id }) }}</strong>
                <PBadge>{{ platformLabel(sub.group?.platform || '') }}</PBadge>
                <PBadge tone="success">{{ t('userSubscriptions.status.active') }}</PBadge>
              </header>
              <div>
                <span>{{ t('payment.planCard.rate') }}: ×{{ sub.group?.rate_multiplier ?? 1 }}</span>
                <span v-if="subscriptionHasPeakRate(sub)">{{ t('payment.planCard.peakRate') }}: {{ subscriptionPeakRateLabel(sub) }}</span>
                <span v-if="sub.group?.daily_limit_usd == null && sub.group?.weekly_limit_usd == null && sub.group?.monthly_limit_usd == null">{{ t('payment.planCard.quota') }}: {{ t('payment.planCard.unlimited') }}</span>
                <span>{{ sub.expires_at ? t('userSubscriptions.daysRemaining', { days: getDaysRemaining(sub.expires_at) }) : t('userSubscriptions.noExpiration') }}</span>
              </div>
            </article>
          </section>
        </template>
        <div v-else class="purchase-grid">
          <section v-if="selectedPlan" class="selection">
            <h2>{{ t('payment.confirmSubscription') }}</h2>
            <SubscriptionPlanCard :plan="selectedPlan" :active-subscriptions="activeSubscriptions" confirm
              :price-label="formatSelectedPaymentAmount(subPaymentAmount)"
              :original-label="selectedPlan.original_price ? formatSelectedPaymentAmount(subscriptionPaymentAmountForCurrency(selectedPlan.original_price, selectedCurrency)) : undefined" />
          </section>
          <section v-else-if="enabledMethods.length" class="recharge-options" data-testid="recharge-rule-overview">
            <div v-if="rechargePromotion" data-testid="recharge-promotion-banner" class="promotion">
              <PBadge tone="brand">{{ t('payment.rechargePromotionBadge') }}</PBadge>
              <strong>{{ rechargePromotion.name || t('payment.rechargePromotionDefaultName') }}</strong>
              <small>{{ t('payment.rechargePromotionEndsAt', { date: formatRechargePromotionEndAt(rechargePromotion.end_at) }) }}</small>
            </div>
            <AmountInput v-model="amount" :amounts="quickRechargeAmounts" :amount-display="quickRechargeAmountDisplay"
              :allow-custom="false" :min="globalMinAmount" :max="globalMaxAmount" :bonus-tiers="rechargeBonusTiers"
              :bonus-mode="rechargeBonusMode" :currency="selectedCurrency">
              <template #credit="{ amount: tier }">
                <span v-if="rechargeOverview[tier].discounted != null">{{ t('payment.rechargeBonus.payShort', { amount: formatSelectedPaymentAmount(rechargeOverview[tier].discounted!) }) }}</span>
                <span class="credit-total" data-testid="quick-amount-credited">{{ t('payment.rechargeOfferCreditTotal') }} <b>{{ formatCreditedAmount(rechargeOverview[tier].credited) }}</b></span>
                <span v-if="rechargeOverview[tier].bonus > 0" class="credit-parts">
                  <span>{{ t('payment.rechargeOfferBase') }} <span>{{ formatCreditedAmount(rechargeOverview[tier].base) }}</span></span>
                  <span class="saving">{{ t('payment.rechargeOfferBonus') }} <span>{{ formatCreditedAmount(rechargeOverview[tier].bonus) }}</span></span>
                </span>
                <span v-if="rechargeOverview[tier].extra > 0" class="credit-extra saving">{{ t('payment.activityBonus') }} <span>+{{ formatCreditedAmount(rechargeOverview[tier].extra) }}</span></span>
              </template>
            </AmountInput>
            <small v-if="Object.values(rechargeOverview).some(option => option.bonus > 0 || option.extra > 0)" class="bonus-hint">
              <PIcon name="gift" size="small" />{{ t('payment.rechargeOfferIncludedHint') }}
            </small>
            <PInlineAlert v-if="amountError" tone="warning">{{ amountError }}</PInlineAlert>
            <div v-if="renderedBonusNotice" class="p-prose bonus-notice" data-testid="recharge-bonus-notice" v-html="renderedBonusNotice" />
          </section>
          <section v-if="enabledMethods.length" class="summary">
            <PaymentMethodSelector :methods="selectedPlan ? subMethodOptions : methodOptions" :selected="selectedMethod" @select="selectedMethod = $event" />
            <dl v-if="validAmount > 0 || selectedPlan" aria-live="polite">
              <div>
                <dt>{{ t('payment.paymentAmount') }}</dt>
                <dd :class="{ discounted: !selectedPlan && discountAmount > 0 }">{{ formatSelectedPaymentAmount(selectedPlan ? subPaymentAmount : validAmount) }}</dd>
              </div>
              <div v-if="!selectedPlan && discountAmount > 0" data-testid="recharge-discount-row">
                <dt>{{ t('payment.rechargeBonus.discountLabelWithPercent', { percent: formatRechargeBonusNumber(bonusQuote.percent) }) }}</dt>
                <dd class="saving">-{{ formatSelectedPaymentAmount(discountAmount) }}</dd>
              </div>
              <div v-if="feeRate > 0"><dt>{{ t('payment.fee') }} ({{ feeRate }}%)</dt><dd>{{ formatSelectedPaymentAmount(selectedPlan ? subFeeAmount : feeAmount) }}</dd></div>
              <div v-if="selectedPlan ? feeRate > 0 : showActualPay" class="total">
                <dt>{{ t('payment.actualPay') }}</dt><dd>{{ formatSelectedPaymentAmount(selectedPlan ? subTotalAmount : totalAmount) }}</dd>
              </div>
              <template v-if="!selectedPlan">
                <div v-if="rechargeOverview[validAmount]?.bonus > 0"><dt>{{ t('payment.tierBonus') }}</dt><dd class="saving">+{{ formatCreditedAmount(rechargeOverview[validAmount].bonus) }}</dd></div>
                <div v-if="showBonusRow" data-testid="recharge-bonus-row">
                  <dt>{{ t('payment.rechargeBonus.amountLabelWithPercent', { percent: formatRechargeBonusNumber(bonusQuote.percent) }) }}</dt>
                  <dd class="saving">+${{ bonusQuote.bonus.toFixed(2) }}</dd>
                </div>
                <div class="total" data-testid="recharge-credited-row"><dt>{{ t('payment.creditedBalance') }}</dt><dd>{{ formatCreditedAmount(creditedAmount) }}</dd></div>
              </template>
            </dl>
            <small v-if="!selectedPlan && validAmount > 0 && selectedCurrency === DEFAULT_PAYMENT_CURRENCY && balanceRechargeMultiplier !== 1">
              {{ t('payment.rechargeRatePreview', { currency: selectedCurrency, usd: formatBalanceRechargeMultiplier(balanceRechargeMultiplier) }) }}
            </small>
            <PButton variant="primary" size="comfortable" data-testid="confirm-purchase" :loading="submitting"
              :disabled="selectedPlan ? !canSubmitSubscription : !canSubmit" @click="selectedPlan ? confirmSubscribe() : handleSubmitRecharge()">
              {{ t('payment.createOrder') }}<span v-if="selectedPlan || validAmount > 0">{{ formatSelectedPaymentAmount(selectedPlan ? subTotalAmount : totalAmount) }}</span>
            </PButton>
            <PButton v-if="selectedPlan" @click="selectedPlan = null">{{ t('common.cancel') }}</PButton>
          </section>
          <section v-else class="summary unavailable">
            <PEmptyState :title="t('payment.notAvailable')" compact />
            <PButton v-if="selectedPlan" @click="selectedPlan = null">{{ t('common.cancel') }}</PButton>
          </section>
        </div>
        <section v-if="showPaymentHelp" class="payment-help" :aria-label="t('payment.helpTitle')">
          <h2 v-if="!helpHasHeading"><PIcon name="infoCircle" size="small" />{{ t('payment.helpTitle') }}</h2>
          <div v-if="checkout.help_text" class="p-prose" v-html="renderedHelpText" />
          <button v-if="checkout.help_image_url" type="button" :aria-label="t('payment.helpImage')" @click="previewImage = checkout.help_image_url">
            <img :src="checkout.help_image_url" alt="" />
          </button>
          <PButton v-if="online" variant="ghost" size="compact" class="order-lookup" @click="router.push('/orders')">
            {{ t('payment.result.viewOrders') }}<template #trailing><PIcon name="arrowRight" size="small" /></template>
          </PButton>
        </section>
      </template>
    </div>
    <PDialog :open="showRenewalModal" :title="t('payment.selectPlan')" :close-label="t('common.close')" close-on-backdrop @close="closeRenewalModal">
      <div class="renewals">
        <SubscriptionPlanCard v-for="plan in renewalPlans" :key="plan.id" :plan="plan" :active-subscriptions="activeSubscriptions" @select="selectPlanFromModal" />
      </div>
    </PDialog>
    <PDialog :open="!!previewImage" :title="t('payment.helpImage')" :close-label="t('common.close')" width="wide" close-on-backdrop @close="previewImage = ''">
      <button class="image-preview" type="button" :aria-label="t('common.close')" @click="previewImage = ''"><img :src="previewImage" :alt="t('payment.helpImage')" /></button>
    </PDialog>
  </component>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted, watch } from 'vue'
import RedeemView from './RedeemView.vue'
import { useI18n } from 'vue-i18n'
import { usePassionAppearance } from '@/composables/usePassionAppearance'
import { marked } from 'marked'
import DOMPurify from 'dompurify'
import DefaultUserAvatar from '@/components/common/DefaultUserAvatar.vue'
import { PAvatar, PBadge, PButton, PDialog, PEmptyState, PIcon, PInlineAlert, PPageHeader, PSegmentedControl, PSpinner } from '@/components/passion'
import { useRoute, useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { usePaymentStore } from '@/stores/payment'
import { useSubscriptionStore } from '@/stores/subscriptions'
import { useAppStore } from '@/stores'
import { FeatureFlags, resolveFeatureFlag } from '@/utils/featureFlags'
import { paymentAPI } from '@/api/payment'
import { extractApiErrorMessage, extractI18nErrorMessage } from '@/utils/apiError'
import { isMobileDevice } from '@/utils/device'
import { hasPeakRate, formatPeakRateWindow, serverTimezoneLabel, type PeakRateFields } from '@/utils/peak-rate'
import type { SubscriptionPlan, CheckoutInfoResponse, CreateOrderResult, OrderType, BalanceRechargePromotion } from '@/types/payment'
import { formatBalanceRechargeMultiplier, formatRechargeBonusNumber, normalizeRechargeBonusMode, normalizeRechargeBonusTiers, quoteRechargeBonus } from '@/utils/rechargeBonus'
import AppLayout from '@/components/layout/AppLayout.vue'
import AmountInput from '@/components/payment/AmountInput.vue'
import { resolveRechargeMultiplier, resolveRechargePaymentAmount, validRechargePromotion } from '@/components/payment/rechargeTiers'
import PaymentMethodSelector from '@/components/payment/PaymentMethodSelector.vue'
import { METHOD_ORDER, getPaymentPopupFeatures } from '@/components/payment/providerConfig'
import {
  buildCreateOrderPayload,
  clearPaymentRecoverySnapshot,
  decidePaymentLaunch,
  getPaymentRecoveryStorageKey,
  getCheckoutMethods,
  normalizeVisibleMethod,
  readPaymentRecoverySnapshot,
  type PaymentRecoverySnapshot,
  writePaymentRecoverySnapshot,
} from '@/components/payment/paymentFlow'
import { platformLabel } from '@/utils/platformColors'
import SubscriptionPlanCard from '@/components/payment/SubscriptionPlanCard.vue'
import PaymentStatusPanel from '@/components/payment/PaymentStatusPanel.vue'
import { DEFAULT_PAYMENT_CURRENCY, formatPaymentAmount, normalizePaymentCurrency } from '@/components/payment/currency'
import type { PaymentMethodOption } from '@/components/payment/PaymentMethodSelector.vue'
import { buildPaymentErrorToastMessage, describePaymentScenarioError } from './paymentUx'
import { hasWechatResumeQuery, parseWechatResumeRoute, stripWechatResumeQuery } from './paymentWechatResume'

const i18n = useI18n()
const { t } = i18n
const props = defineProps<{ embedded?: boolean }>()
const appearance = usePassionAppearance()
const route = useRoute()
const router = useRouter()
const authStore = useAuthStore()
const paymentStore = usePaymentStore()
const subscriptionStore = useSubscriptionStore()
const appStore = useAppStore()
const embedded = computed(() => props.embedded === true)
const pageShell = computed(() => embedded.value ? 'div' : AppLayout)

const user = computed(() => authStore.user)
const activeSubscriptions = computed(() => subscriptionStore.activeSubscriptions)

function getDaysRemaining(expiresAt: string): number {
  const diff = new Date(expiresAt).getTime() - Date.now()
  return Math.max(0, Math.ceil(diff / (1000 * 60 * 60 * 24)))
}

function subscriptionHasPeakRate(sub: { group?: PeakRateFields | null }): boolean {
  return hasPeakRate(sub.group)
}

function subscriptionPeakRateLabel(sub: { group?: PeakRateFields | null }): string {
  return formatPeakRateWindow(sub.group, serverTimezoneLabel(appStore.cachedPublicSettings?.server_utc_offset))
}

const loading = ref(true)
const submitting = ref(false)
const errorMessage = ref('')
const errorHintMessage = ref('')
type PurchaseTab = 'recharge' | 'subscription' | 'redeem'
const online = computed(() => appStore.cachedPublicSettings?.payment_enabled !== false)
const activeTab = ref<PurchaseTab>(!online.value || route.query.tab === 'redeem' ? 'redeem' : 'recharge')
const amount = ref<number | null>(null)
const selectedMethod = ref('')
const selectedPlan = ref<SubscriptionPlan | null>(null)
const previewImage = ref('')

const paymentPhase = ref<'select' | 'paying'>('select')

interface CreateOrderOptions {
  openid?: string
  wechatResumeToken?: string
  paymentType?: string
  isResume?: boolean
  mobileQrFallbackAttempted?: boolean
}

interface WeixinJSBridgeLike {
  invoke(
    action: string,
    payload: Record<string, unknown>,
    callback: (result: Record<string, unknown>) => void,
  ): void
}

function emptyPaymentState(): PaymentRecoverySnapshot {
  return {
    orderId: 0,
    amount: 0,
    qrCode: '',
    expiresAt: '',
    paymentType: '',
    payUrl: '',
    outTradeNo: '',
    clientSecret: '',
    intentId: '',
    currency: '',
    countryCode: '',
    paymentEnv: '',
    payAmount: 0,
    orderType: '',
    paymentMode: '',
    resumeToken: '',
    alipayMobilePrecreateDeepLink: false,
    createdAt: 0,
  }
}

function getWeixinJSBridge(): WeixinJSBridgeLike | undefined {
  return (window as Window & { WeixinJSBridge?: WeixinJSBridgeLike }).WeixinJSBridge
}

function waitForWeixinJSBridge(timeoutMs = 4000): Promise<WeixinJSBridgeLike | null> {
  const existing = getWeixinJSBridge()
  if (existing) return Promise.resolve(existing)

  return new Promise((resolve) => {
    let settled = false
    const finish = (bridge: WeixinJSBridgeLike | null) => {
      if (settled) return
      settled = true
      document.removeEventListener('WeixinJSBridgeReady', handleReady)
      document.removeEventListener('onWeixinJSBridgeReady', handleReady)
      window.clearTimeout(timer)
      resolve(bridge)
    }
    const handleReady = () => finish(getWeixinJSBridge() ?? null)
    const timer = window.setTimeout(() => finish(getWeixinJSBridge() ?? null), timeoutMs)
    document.addEventListener('WeixinJSBridgeReady', handleReady, false)
    document.addEventListener('onWeixinJSBridgeReady', handleReady, false)
  })
}

async function invokeWechatJsapiPayment(payload: Record<string, unknown>): Promise<Record<string, unknown>> {
  const bridge = await waitForWeixinJSBridge()
  if (!bridge) {
    throw new Error('WECHAT_JSAPI_UNAVAILABLE')
  }
  return new Promise((resolve) => {
    bridge.invoke('getBrandWCPayRequest', payload, (result) => resolve(result || {}))
  })
}

const paymentState = ref<PaymentRecoverySnapshot>(emptyPaymentState())

function persistRecoverySnapshot(snapshot: PaymentRecoverySnapshot) {
  const storageKey = getPaymentRecoveryStorageKey(authStore.user?.id)
  if (typeof window === 'undefined' || !snapshot.orderId || !storageKey) return
  writePaymentRecoverySnapshot(window.localStorage, snapshot, storageKey)
}

function removeRecoverySnapshot() {
  const storageKey = getPaymentRecoveryStorageKey(authStore.user?.id)
  if (typeof window === 'undefined' || !storageKey) return
  clearPaymentRecoverySnapshot(window.localStorage, storageKey)
}

function resetPayment({ keepRecoverySnapshot = false } = {}) {
  paymentPhase.value = 'select'
  paymentState.value = emptyPaymentState()
  if (!keepRecoverySnapshot) {
    removeRecoverySnapshot()
  }
}

async function redirectToPaymentResult(state: PaymentRecoverySnapshot): Promise<void> {
  const query: Record<string, string | undefined> = {}
  if (state.orderId > 0) {
    query.order_id = String(state.orderId)
  }
  if (state.outTradeNo) {
    query.out_trade_no = state.outTradeNo
  }
  if (state.resumeToken) {
    query.resume_token = state.resumeToken
  }
  await router.push({
    path: '/payment/result',
    query,
  })
}

function buildWechatOAuthAuthorizeUrl(
  authorizeUrl: string,
  context: { paymentType: string; orderType: OrderType; planId?: number; orderAmount: number },
): string {
  const normalizedUrl = authorizeUrl.trim()
  if (!normalizedUrl || typeof window === 'undefined') {
    return normalizedUrl
  }

  try {
    const targetUrl = new URL(normalizedUrl, window.location.origin)
    const redirectPath = targetUrl.searchParams.get('redirect') || '/purchase'
    const redirectUrl = new URL(redirectPath, window.location.origin)
    const paymentType = normalizeVisibleMethod(context.paymentType) || context.paymentType.trim() || 'wxpay'

    redirectUrl.searchParams.set('payment_type', paymentType)
    const providerId = targetUrl.searchParams.get('provider_instance_id')
    if (providerId) redirectUrl.searchParams.set('provider_instance_id', providerId)
    redirectUrl.searchParams.set('order_type', context.orderType)

    if (context.planId) {
      redirectUrl.searchParams.set('plan_id', String(context.planId))
    } else {
      redirectUrl.searchParams.delete('plan_id')
    }

    if (context.orderAmount > 0) {
      redirectUrl.searchParams.set('amount', String(context.orderAmount))
    } else {
      redirectUrl.searchParams.delete('amount')
    }

    targetUrl.searchParams.set('redirect', `${redirectUrl.pathname}${redirectUrl.search}`)
    return targetUrl.toString()
  } catch {
    return normalizedUrl
  }
}

function onPaymentDone() {
  const wasSubscription = paymentState.value.orderType === 'subscription'
  resetPayment()
  selectedPlan.value = null
  if (wasSubscription) {
    subscriptionStore.fetchActiveSubscriptions(true).catch(() => {})
  }
}

async function onPaymentSuccess() {
  const completedPayment = { ...paymentState.value }
  if (completedPayment.orderType === 'subscription') {
    subscriptionStore.fetchActiveSubscriptions(true).catch(() => {})
  }
  await redirectToPaymentResult(completedPayment)
}

function onPaymentSettled(outcome: 'success' | 'cancelled' | 'expired') {
  if (outcome !== 'success') {
    removeRecoverySnapshot()
  }
}

// All checkout data from single API call
const checkout = ref<CheckoutInfoResponse>({
  methods: {}, global_min: 0, global_max: 0,
  plans: [], balance_disabled: false, balance_recharge_multiplier: 1, subscription_usd_to_cny_rate: 0, recharge_fee_rate: 0, help_text: '', help_image_url: '', stripe_publishable_key: '',
  recharge_bonus_tiers: [], recharge_bonus_mode: 'bonus', recharge_bonus_notice: '',
})
const checkoutNow = ref(Date.now())
let promotionExpiryTimer: ReturnType<typeof setTimeout> | null = null
let checkoutRefreshInFlight: Promise<void> | null = null

function clearPromotionExpiryTimer() {
  if (promotionExpiryTimer !== null) {
    clearTimeout(promotionExpiryTimer)
    promotionExpiryTimer = null
  }
}

function schedulePromotionExpiryRefresh() {
  clearPromotionExpiryTimer()
  const promotion = checkout.value.balance_recharge_promotion
  if (!promotion) return
  const now = Date.now()
  const startTimestamp = promotion.start_at ? Date.parse(promotion.start_at) : Number.NaN
  const endTimestamp = promotion.end_at ? Date.parse(promotion.end_at) : Number.NaN
  const target = Number.isFinite(startTimestamp) && startTimestamp > now
    ? startTimestamp
    : endTimestamp
  if (!Number.isFinite(target) || target <= now) return
  const delay = Math.max(0, target - now) + 50
  promotionExpiryTimer = setTimeout(() => {
    checkoutNow.value = Date.now()
    if (Date.now() < target) {
      schedulePromotionExpiryRefresh()
    } else {
      void refreshCheckoutInfo()
    }
  }, Math.min(delay, 2_147_483_647))
}

async function refreshCheckoutInfo(): Promise<void> {
  if (checkoutRefreshInFlight) return checkoutRefreshInFlight
  checkoutRefreshInFlight = paymentAPI.getCheckoutInfo()
    .then((res) => {
      checkout.value = res.data
      checkoutNow.value = Date.now()
      schedulePromotionExpiryRefresh()
    })
    .catch(() => {})
    .finally(() => {
      checkoutRefreshInFlight = null
    })
  return checkoutRefreshInFlight
}

function handleCheckoutVisibilityChange() {
  if (typeof document === 'undefined' || document.visibilityState !== 'visible') return
  checkoutNow.value = Date.now()
  const promotion = checkout.value.balance_recharge_promotion
  if (promotion && (!validRechargePromotion(promotion, checkoutNow.value) ||
    (promotion.start_at && Date.parse(promotion.start_at) > checkoutNow.value))) {
    void refreshCheckoutInfo()
  }
}

const rechargePromotion = computed<BalanceRechargePromotion | null>(() => {
  const promotion = checkout.value.balance_recharge_promotion
  return validRechargePromotion(promotion, checkoutNow.value) ? promotion ?? null : null
})

const renderedHelpText = computed(() => DOMPurify.sanitize(
  marked.parse(checkout.value.help_text || '', { async: false, gfm: true, breaks: false }),
))
const helpHasHeading = computed(() => /^<h[1-6]\b/i.test(renderedHelpText.value.trimStart()))

// 充值赠送活动文案：后台 Markdown 配置，空字符串时金额卡顶部不渲染
const renderedBonusNotice = computed(() => {
  const raw = (checkout.value.recharge_bonus_notice || '').trim()
  if (!raw) return ''
  return DOMPurify.sanitize(marked.parse(raw, { async: false, gfm: true, breaks: true }))
})

const subscriptionEnabled = computed(() => resolveFeatureFlag(appStore.cachedPublicSettings, FeatureFlags.subscription))

const tabs = computed(() => {
  const result: { key: PurchaseTab; label: string }[] = []
  if (online.value && !checkout.value.balance_disabled) result.push({ key: 'recharge', label: t('payment.tabTopUp') })
  if (online.value && subscriptionEnabled.value) result.push({ key: 'subscription', label: t('payment.tabSubscribe') })
  if (!embedded.value) result.push({ key: 'redeem', label: t('nav.redeem') })
  return result
})

watch(() => route.query.tab, tab => {
  if (embedded.value || paymentPhase.value === 'paying') return
  selectedPlan.value = null
  activeTab.value = tabs.value.find(item => item.key === tab)?.key ?? tabs.value[0]?.key ?? 'redeem'
})
watch(activeTab, tab => {
  if (embedded.value || !online.value || (tab !== 'redeem' && route.query.tab !== 'redeem')) return
  void router.replace({ path: route.path, query: { ...route.query, tab } })
})

// tab 列表随 checkout（balance_disabled）与订阅开关变化。当前 tab 不在列表里时收敛到第一个可用 tab，
// 两个方向都覆盖：关闭订阅 → 回到充值；仅订阅站点重新打开订阅 → 进入订阅。列表为空时模板展示不可用提示。
watch(tabs, (available) => {
  const requested = available.find(tab => tab.key === route.query.tab)
  if (requested && requested.key !== activeTab.value) {
    activeTab.value = requested.key
    return
  }
  if (available.some((tab) => tab.key === activeTab.value)) return
  const leavingSubscription = activeTab.value === 'subscription'
  activeTab.value = available[0]?.key ?? 'recharge'
  if (leavingSubscription) selectedPlan.value = null
})

const visibleMethods = computed(() => getCheckoutMethods(checkout.value))
const enabledMethods = computed(() => Object.keys(visibleMethods.value))
const validAmount = computed(() => amount.value ?? 0)
const balanceRechargeMultiplier = computed(() => resolveRechargeMultiplier(
  validAmount.value,
  checkout.value.balance_recharge_tiers,
  checkout.value.balance_recharge_multiplier,
  checkout.value.balance_recharge_promotion,
  checkoutNow.value,
))
// 订阅 CNY 换算汇率（1 USD = X CNY）。0 = 未配置，订阅保持 price 直付（与后端 opt-in 条件严格镜像）。
const subscriptionUsdToCnyRate = computed(() => {
  const rate = checkout.value.subscription_usd_to_cny_rate
  return Number.isFinite(rate) && rate > 0 ? rate : 0
})
const defaultRechargeAmounts = [10, 20, 50, 100, 200, 500, 1000, 2000, 5000]
const rechargeTierOptions = computed(() => {
  const baseMultiplier = Number.isFinite(checkout.value.balance_recharge_multiplier)
    && checkout.value.balance_recharge_multiplier > 0
    ? checkout.value.balance_recharge_multiplier
    : 1
  if (checkout.value.balance_recharge_tiers) {
    return checkout.value.balance_recharge_tiers.map((tier) => {
      const amount = resolveRechargePaymentAmount(
        tier,
        checkout.value.balance_recharge_promotion,
        checkoutNow.value,
      )
      const activityPriceChanged = Math.abs(amount - tier.amount) >= 0.0000001
      return {
        amount,
        originalAmount: tier.amount,
        savings: Math.max(0, Math.round((tier.amount - amount) * 100) / 100),
        baseCredited: Math.round(
          (activityPriceChanged ? tier.amount * tier.multiplier : tier.amount * baseMultiplier) * 100,
        ) / 100,
      }
    })
  }
  return defaultRechargeAmounts.map((amount) => ({
    amount,
    originalAmount: amount,
    savings: 0,
    baseCredited: Math.round(amount * baseMultiplier * 100) / 100,
  }))
})
const quickRechargeAmounts = computed(() => rechargeTierOptions.value.map((option) => option.amount))
const quickRechargeAmountDisplay = computed(() => Object.fromEntries(
  rechargeTierOptions.value
    .filter((option) => option.savings > 0)
    .map((option) => [option.amount, {
      original: formatSelectedPaymentAmount(option.originalAmount),
      current: formatSelectedPaymentAmount(option.amount),
      savings: t('payment.rechargePromotionSave', { amount: formatSelectedPaymentAmount(option.savings) }),
    }]),
))
const rechargeBonusTiers = computed(() => normalizeRechargeBonusTiers(checkout.value.recharge_bonus_tiers))
const rechargeBonusMode = computed(() => normalizeRechargeBonusMode(checkout.value.recharge_bonus_mode))

// Check if an amount fits a method's [min, max]. 0 = no limit.
function amountFitsMethod(amt: number, methodType: string): boolean {
  const ml = visibleMethods.value[methodType]
  if (!ml) return false
  if (amt <= 0) return true
  if (ml.single_min > 0 && amt < ml.single_min) return false
  if (ml.single_max > 0 && amt > ml.single_max) return false
  return true
}

// Visible methods decide the amount range shown to users.
const globalMinAmount = computed(() => {
  const limits = Object.values(visibleMethods.value)
  if (limits.length === 0) return 0
  if (limits.some(limit => limit.single_min <= 0)) return 0
  return Math.min(...limits.map(limit => limit.single_min))
})
const globalMaxAmount = computed(() => {
  const limits = Object.values(visibleMethods.value)
  if (limits.length === 0) return 0
  if (limits.some(limit => limit.single_max <= 0)) return 0
  return Math.max(...limits.map(limit => limit.single_max))
})

// Selected method's limits (for validation and error messages)
const selectedLimit = computed(() => visibleMethods.value[selectedMethod.value])
const selectedPaymentType = computed(() => selectedLimit.value?.payment_type || selectedMethod.value)
const mobilePrecreateDeepLink = computed(() => selectedLimit.value?.alipay_mobile_precreate_deep_link
  ?? checkout.value.alipay_mobile_precreate_deep_link === true)
const showPaymentHelp = computed(() => !selectedPlan.value && Boolean(checkout.value.help_text || checkout.value.help_image_url))
const selectedCurrency = computed(() => normalizePaymentCurrency(selectedLimit.value?.currency))
const localeCode = computed(() => {
  const raw = i18n.locale as unknown
  if (typeof raw === 'string') return raw
  if (raw && typeof raw === 'object' && 'value' in raw) {
    return String((raw as { value?: string }).value || '')
  }
  return undefined
})

function currencyFractionDigits(currency: string): number {
  try {
    return new Intl.NumberFormat(undefined, {
      style: 'currency',
      currency,
    }).resolvedOptions().maximumFractionDigits ?? 2
  } catch {
    return 2
  }
}

function roundPaymentAmount(value: number, currency: string): number {
  if (!Number.isFinite(value)) return 0
  const factor = 10 ** currencyFractionDigits(currency)
  return Math.round(value * factor) / factor
}

function ceilPaymentAmount(value: number, currency: string): number {
  if (!Number.isFinite(value)) return 0
  const factor = 10 ** currencyFractionDigits(currency)
  return Math.ceil(value * factor) / factor
}

function subscriptionPaymentAmountForCurrency(value: number, currency: string): number {
  const rate = subscriptionUsdToCnyRate.value
  if (rate <= 0 || currency !== DEFAULT_PAYMENT_CURRENCY) return roundPaymentAmount(value, currency)
  return roundPaymentAmount(value * rate, currency)
}

function formatSelectedPaymentAmount(value: number): string {
  return formatPaymentAmount(value, selectedCurrency.value, localeCode.value)
}

function formatCreditedAmount(value: number): string {
  return formatPaymentAmount(value, 'USD', localeCode.value)
}

function formatRechargePromotionEndAt(endAt?: string): string {
  if (!endAt) return t('payment.rechargePromotionOngoing')
  const timestamp = Date.parse(endAt)
  if (!Number.isFinite(timestamp)) return t('payment.rechargePromotionOngoing')
  try {
    return new Intl.DateTimeFormat(localeCode.value || undefined, {
      dateStyle: 'medium',
      timeStyle: 'short',
    }).format(timestamp)
  } catch {
    return new Date(timestamp).toLocaleString()
  }
}


// 充值优惠：阈值按输入金额命中；赠金模式按到账基数（输入 × 倍率）加赠送，折扣模式按百分比减实付。
// 与后端 quoteRechargeBonus 一致；渠道限额、手续费、实付都按折后基数（payBaseAmount）计算，提交仍发送输入金额。
const bonusQuote = computed(() => quoteRechargeBonus(rechargeBonusTiers.value, validAmount.value, {
  multiplier: balanceRechargeMultiplier.value,
  mode: rechargeBonusMode.value,
  currencyDigits: currencyFractionDigits(selectedCurrency.value),
}))
// Quote each option independently. Changing the selection must not change another tier's preview.
const rechargeOverview = computed(() => Object.fromEntries(rechargeTierOptions.value.map(option => {
  const multiplier = resolveRechargeMultiplier(option.amount, checkout.value.balance_recharge_tiers,
    checkout.value.balance_recharge_multiplier, checkout.value.balance_recharge_promotion, checkoutNow.value)
  const quote = quoteRechargeBonus(rechargeBonusTiers.value, option.amount, {
    multiplier, mode: rechargeBonusMode.value, currencyDigits: currencyFractionDigits(selectedCurrency.value),
  })
  return [option.amount, {
    credited: quote.credited,
    base: option.baseCredited,
    bonus: Math.max(0, Math.round((quote.base - option.baseCredited) * 100) / 100),
    extra: quote.mode === 'bonus' ? quote.bonus : 0,
    discounted: quote.mode === 'discount' && quote.percent > 0 ? quote.payBase : null,
  }]
})))
const payBaseAmount = computed(() => bonusQuote.value.payBase)
const discountAmount = computed(() => roundPaymentAmount(validAmount.value - payBaseAmount.value, selectedCurrency.value))
const creditedAmount = computed(() => bonusQuote.value.credited)
const showBonusRow = computed(() => bonusQuote.value.mode !== 'discount' && bonusQuote.value.bonus > 0)

function rechargeTotalForMethod(key: string): number {
  const method = visibleMethods.value[key]
  const currency = normalizePaymentCurrency(method?.currency)
  const quote = quoteRechargeBonus(rechargeBonusTiers.value, validAmount.value, {
    multiplier: balanceRechargeMultiplier.value,
    mode: rechargeBonusMode.value,
    currencyDigits: currencyFractionDigits(currency),
  })
  const rate = method?.fee_rate ?? 0
  return roundPaymentAmount(quote.payBase + ceilPaymentAmount(quote.payBase * rate / 100, currency), currency)
}

const methodOptions = computed<PaymentMethodOption[]>(() =>
  enabledMethods.value.map((type) => {
    const ml = visibleMethods.value[type]
    return {
      id: type,
      type: ml?.payment_type || type,
      provider_name: ml?.provider_name,
      display_name: ml?.display_name,
      fee_rate: ml?.fee_rate ?? 0,
      available: ml?.available !== false && amountFitsMethod(rechargeTotalForMethod(type), type),
    }
  })
)

const feeRate = computed(() => selectedLimit.value?.fee_rate ?? checkout.value.recharge_fee_rate ?? 0)
const feeAmount = computed(() =>
  feeRate.value > 0 && payBaseAmount.value > 0
    ? ceilPaymentAmount((payBaseAmount.value * feeRate.value) / 100, selectedCurrency.value)
    : 0
)
const totalAmount = computed(() =>
  feeRate.value > 0 && payBaseAmount.value > 0
    ? roundPaymentAmount(payBaseAmount.value + feeAmount.value, selectedCurrency.value)
    : payBaseAmount.value
)
const showActualPay = computed(() => feeRate.value > 0 || discountAmount.value > 0)

const amountError = computed(() => {
  if (validAmount.value <= 0) return ''
  // No method can handle this amount
  if (!enabledMethods.value.some((m) => amountFitsMethod(rechargeTotalForMethod(m), m))) {
    return t('payment.amountNoMethod')
  }
  // Selected method can't handle this amount (but others can)
  const ml = selectedLimit.value
  if (ml) {
    if (ml.single_min > 0 && totalAmount.value < ml.single_min) return t('payment.amountTooLow', { min: formatSelectedPaymentAmount(ml.single_min) })
    if (ml.single_max > 0 && totalAmount.value > ml.single_max) return t('payment.amountTooHigh', { max: formatSelectedPaymentAmount(ml.single_max) })
  }
  return ''
})

const canSubmit = computed(() =>
  validAmount.value > 0
    && amountFitsMethod(totalAmount.value, selectedMethod.value)
    && selectedLimit.value?.available !== false
)

const subPaymentAmount = computed(() => {
  const price = selectedPlan.value?.price ?? 0
  return subscriptionPaymentAmountForCurrency(price, selectedCurrency.value)
})

const subFeeAmount = computed(() => {
  if (feeRate.value <= 0 || subPaymentAmount.value <= 0) return 0
  return ceilPaymentAmount((subPaymentAmount.value * feeRate.value) / 100, selectedCurrency.value)
})

const subTotalAmount = computed(() => {
  if (feeRate.value <= 0 || subPaymentAmount.value <= 0) return subPaymentAmount.value
  return roundPaymentAmount(subPaymentAmount.value + subFeeAmount.value, selectedCurrency.value)
})

function subscriptionTotalAmountForCurrency(value: number, currency: string, rate = feeRate.value): number {
  const paymentAmount = subscriptionPaymentAmountForCurrency(value, currency)
  if (rate <= 0 || paymentAmount <= 0) return paymentAmount
  const fee = ceilPaymentAmount((paymentAmount * rate) / 100, currency)
  return roundPaymentAmount(paymentAmount + fee, currency)
}

// Subscription-specific: method options based on gateway pay amount
const subMethodOptions = computed<PaymentMethodOption[]>(() => {
  const price = selectedPlan.value?.price ?? 0
  return enabledMethods.value.map((type) => {
    const ml = visibleMethods.value[type]
    const currency = normalizePaymentCurrency(ml?.currency)
    return {
      id: type,
      type: ml?.payment_type || type,
      provider_name: ml?.provider_name,
      display_name: ml?.display_name,
      fee_rate: ml?.fee_rate ?? 0,
      available: ml?.available !== false && amountFitsMethod(subscriptionTotalAmountForCurrency(price, currency, ml?.fee_rate ?? 0), type),
    }
  })
})

const canSubmitSubscription = computed(() =>
  selectedPlan.value !== null
    && amountFitsMethod(subTotalAmount.value, selectedMethod.value)
    && selectedLimit.value?.available !== false
)

// Keep the selection stable unless its actual payable amount exceeds the limits.
watch(() => [validAmount.value, selectedMethod.value] as const, ([amt, method]) => {
  if (amt <= 0 || amountFitsMethod(rechargeTotalForMethod(method), method)) return
  const available = enabledMethods.value.find((key) => amountFitsMethod(rechargeTotalForMethod(key), key))
  if (available) selectedMethod.value = available
})

// Renewal modal state
const showRenewalModal = ref(false)
const renewGroupId = ref<number | null>(null)
const renewalPlans = computed(() => {
  if (renewGroupId.value == null) return []
  return checkout.value.plans.filter(p => p.group_id === renewGroupId.value)
})

function selectPlan(plan: SubscriptionPlan) {
  selectedPlan.value = plan
  errorMessage.value = ''
}

function selectPlanFromModal(plan: SubscriptionPlan) {
  showRenewalModal.value = false
  renewGroupId.value = null
  selectedPlan.value = plan
  errorMessage.value = ''
}

function closeRenewalModal() {
  showRenewalModal.value = false
  renewGroupId.value = null
}

async function handleSubmitRecharge() {
  if (!canSubmit.value || submitting.value) return
  const previewMultiplier = balanceRechargeMultiplier.value
  const previewOption = selectedMethod.value
  const previewFee = feeRate.value
  const previewCurrency = selectedCurrency.value
  await refreshCheckoutInfo()
  if (!canSubmit.value || previewOption !== selectedMethod.value || previewFee !== feeRate.value || previewCurrency !== selectedCurrency.value) {
    errorMessage.value = t('payment.paymentOptionChanged')
    appStore.showWarning(errorMessage.value)
    return
  }
  const refreshedMultiplier = balanceRechargeMultiplier.value
  if (Math.abs(refreshedMultiplier - previewMultiplier) > 0.0000001) {
    errorMessage.value = t('payment.rechargeRateChanged')
    errorHintMessage.value = ''
    appStore.showWarning(errorMessage.value)
    return
  }
  await createOrder(validAmount.value, 'balance')
}

async function confirmSubscribe() {
  if (!selectedPlan.value || !canSubmitSubscription.value || submitting.value) return
  const previewOption = selectedMethod.value
  const previewFee = feeRate.value
  const previewCurrency = selectedCurrency.value
  await refreshCheckoutInfo()
  if (!canSubmitSubscription.value || previewOption !== selectedMethod.value || previewFee !== feeRate.value || previewCurrency !== selectedCurrency.value) {
    errorMessage.value = t('payment.paymentOptionChanged')
    appStore.showWarning(errorMessage.value)
    return
  }
  await createOrder(selectedPlan.value.price, 'subscription', selectedPlan.value.id)
}

async function createOrder(orderAmount: number, orderType: OrderType, planId?: number, options: CreateOrderOptions = {}) {
  submitting.value = true
  errorMessage.value = ''
  errorHintMessage.value = ''
  const requestType = normalizeVisibleMethod(options.paymentType || selectedPaymentType.value) || options.paymentType || selectedPaymentType.value
  try {
    const payload = buildCreateOrderPayload({
      amount: orderAmount,
      paymentType: requestType,
      orderType,
      planId,
      origin: typeof window !== 'undefined' ? window.location.origin : '',
      isMobile: isMobileDevice(),
      isWechatBrowser: typeof window !== 'undefined' && /MicroMessenger/i.test(window.navigator.userAgent),
      forceQRCode: !!(checkout.value.alipay_force_qrcode && normalizeVisibleMethod(requestType) === 'alipay'),
      mobilePrecreateDeepLink: mobilePrecreateDeepLink.value,
    })
    if (!options.wechatResumeToken) {
      payload.provider_instance_id = selectedLimit.value?.provider_instance_id
      if (payload.provider_instance_id) {
        payload.expected_fee_rate = feeRate.value
        payload.expected_currency = selectedCurrency.value
      }
    }
    if (options.openid) {
      payload.openid = options.openid
    }
    if (options.wechatResumeToken) {
      payload.wechat_resume_token = options.wechatResumeToken
    }

    const result = await paymentStore.createOrder(payload) as CreateOrderResult & { resume_token?: string }
    const openWindow = (url: string) => {
      const win = window.open(url, 'paymentPopup', getPaymentPopupFeatures())
      if (!win || win.closed) {
        window.location.href = url
      }
    }
    const visibleMethod = normalizeVisibleMethod(requestType) || requestType
    // When user clicks the dedicated Stripe button, leave method blank so the
    // landing page renders Stripe's full Payment Element (card/link/alipay/wxpay).
    const stripeMethod = visibleMethod === 'stripe'
      ? ''
      : visibleMethod === 'wxpay' ? 'wechat_pay' : 'alipay'
    const stripeRouteUrl = result.client_secret && visibleMethod !== 'airwallex'
      ? router.resolve({
        path: '/payment/stripe',
        query: {
          order_id: String(result.order_id),
          method: stripeMethod || undefined,
          resume_token: result.resume_token || undefined,
        },
      }).href
      : ''
    const airwallexRouteUrl = result.client_secret && result.intent_id
      ? router.resolve({
        path: '/payment/airwallex',
        query: {
          order_id: String(result.order_id),
          out_trade_no: result.out_trade_no || undefined,
          resume_token: result.resume_token || undefined,
        },
      }).href
      : ''
    const decision = decidePaymentLaunch(result, {
      visibleMethod,
      orderType,
      isMobile: isMobileDevice(),
      isWechatBrowser: typeof window !== 'undefined' && /MicroMessenger/i.test(window.navigator.userAgent),
      forceQRCode: !!(checkout.value.alipay_force_qrcode && visibleMethod === 'alipay'),
      mobilePrecreateDeepLink: mobilePrecreateDeepLink.value,
      stripePopupUrl: stripeRouteUrl,
      stripeRouteUrl,
      airwallexRouteUrl,
    })

    if (decision.kind === 'wechat_oauth' && decision.oauth?.authorize_url) {
      window.location.href = buildWechatOAuthAuthorizeUrl(decision.oauth.authorize_url, {
        paymentType: visibleMethod,
        orderType,
        planId,
        orderAmount,
      })
      return
    }

    if (decision.kind === 'unhandled') {
      applyScenarioError({ reason: 'UNHANDLED_PAYMENT_SCENARIO' }, visibleMethod)
      return
    }

    paymentState.value = decision.paymentState
    paymentPhase.value = 'paying'
    persistRecoverySnapshot(decision.recovery)

    if (decision.kind === 'stripe_popup') {
      openWindow(decision.paymentState.payUrl)
      return
    }
    if (decision.kind === 'stripe_route') {
      window.location.href = decision.paymentState.payUrl
      return
    }
    if (decision.kind === 'airwallex_route') {
      window.location.href = decision.paymentState.payUrl
      return
    }
    if (decision.kind === 'wechat_jsapi' && decision.jsapi) {
      try {
        const jsapiResult = await invokeWechatJsapiPayment(decision.jsapi as Record<string, unknown>)
        const errMsg = String(jsapiResult.err_msg || '').toLowerCase()
        if (errMsg.includes('cancel')) {
          appStore.showInfo(t('payment.qr.cancelled'))
          resetPayment()
        } else if (errMsg && !errMsg.includes('ok')) {
          resetPayment()
          const fallbackApplied = await attemptMobileQrFallback(
            { reason: 'WECHAT_JSAPI_FAILED', message: errMsg },
            {
              orderAmount,
              orderType,
              planId,
              paymentType: visibleMethod,
              attempted: options.mobileQrFallbackAttempted === true,
            },
          )
          if (!fallbackApplied) {
            applyScenarioError({ reason: 'WECHAT_JSAPI_FAILED', message: errMsg }, visibleMethod)
          }
        } else {
          const resultState = { ...decision.paymentState }
          resetPayment({ keepRecoverySnapshot: true })
          await redirectToPaymentResult(resultState)
        }
      } catch (err: unknown) {
        resetPayment()
        const fallbackApplied = await attemptMobileQrFallback(err, {
          orderAmount,
          orderType,
          planId,
          paymentType: visibleMethod,
          attempted: options.mobileQrFallbackAttempted === true,
        })
        if (!fallbackApplied) {
          throw err
        }
      }
      return
    }
    if (decision.kind === 'redirect_waiting' && decision.paymentState.payUrl) {
      if (isMobileDevice()) {
        window.location.href = decision.paymentState.payUrl
        return
      }
      openWindow(decision.paymentState.payUrl)
    }
  } catch (err: unknown) {
    const apiErr = err as Record<string, unknown>
    if (apiErr.reason === 'TOO_MANY_PENDING') {
      const metadata = apiErr.metadata as Record<string, unknown> | undefined
      errorMessage.value = t('payment.errors.tooManyPending', { max: metadata?.max || '' })
      errorHintMessage.value = ''
    } else if (apiErr.reason === 'CANCEL_RATE_LIMITED') {
      errorMessage.value = t('payment.errors.cancelRateLimited')
      errorHintMessage.value = ''
    } else if (await attemptMobileQrFallback(err, {
      orderAmount,
      orderType,
      planId,
      paymentType: requestType,
      attempted: options.mobileQrFallbackAttempted === true,
    })) {
      return
    } else {
      const handled = applyScenarioError(
        err,
        normalizeVisibleMethod(options.paymentType || selectedPaymentType.value) || selectedPaymentType.value,
      )
      if (!handled) {
        errorMessage.value = extractI18nErrorMessage(err, t, 'payment.errors', extractApiErrorMessage(err, t('payment.result.failed')))
        errorHintMessage.value = ''
      }
      if (handled) {
        return
      }
    }
    appStore.showError(buildPaymentErrorToastMessage(errorMessage.value, errorHintMessage.value))
  } finally {
    submitting.value = false
  }
}

interface MobileQrFallbackContext {
  orderAmount: number
  orderType: OrderType
  planId?: number
  paymentType: string
  attempted: boolean
}

function shouldFallbackToDesktopQr(err: unknown, paymentMethod: string, attempted: boolean): boolean {
  if (attempted || !isMobileDevice()) {
    return false
  }

  const normalizedMethod = normalizeVisibleMethod(paymentMethod) || paymentMethod
  const reason = typeof err === 'object' && err && 'reason' in err && typeof err.reason === 'string'
    ? err.reason
    : ''
  const message = err instanceof Error
    ? err.message
    : (typeof err === 'object' && err && 'message' in err && typeof err.message === 'string'
      ? err.message
      : '')
  const normalizedMessage = message.toLowerCase()

  if (normalizedMethod === 'wxpay') {
    return reason === 'WECHAT_H5_NOT_AUTHORIZED'
      || reason === 'WECHAT_PAYMENT_MP_NOT_CONFIGURED'
      || reason === 'WECHAT_JSAPI_FAILED'
      || reason === 'PAYMENT_GATEWAY_ERROR'
      || reason === 'UNHANDLED_PAYMENT_SCENARIO'
      || normalizedMessage.includes('weixinjsbridge is unavailable')
      || normalizedMessage.includes('wechat_jsapi_unavailable')
  }

  if (normalizedMethod === 'alipay') {
    return reason === 'PAYMENT_GATEWAY_ERROR' || reason === 'UNHANDLED_PAYMENT_SCENARIO'
  }

  return false
}

async function attemptMobileQrFallback(err: unknown, context: MobileQrFallbackContext): Promise<boolean> {
  if (!shouldFallbackToDesktopQr(err, context.paymentType, context.attempted)) {
    return false
  }

  try {
    const visibleMethod = normalizeVisibleMethod(context.paymentType) || context.paymentType
    const payload = buildCreateOrderPayload({
      amount: context.orderAmount,
      paymentType: visibleMethod,
      orderType: context.orderType,
      planId: context.planId,
      origin: typeof window !== 'undefined' ? window.location.origin : '',
      isMobile: false,
      isWechatBrowser: false,
    })
    const result = await paymentStore.createOrder(payload) as CreateOrderResult & { resume_token?: string }
    const stripeMethod = visibleMethod === 'wxpay' ? 'wechat_pay' : 'alipay'
    const stripeRouteUrl = result.client_secret
      ? router.resolve({
        path: '/payment/stripe',
        query: {
          order_id: String(result.order_id),
          method: stripeMethod,
          resume_token: result.resume_token || undefined,
        },
      }).href
      : ''
    const decision = decidePaymentLaunch(result, {
      visibleMethod,
      orderType: context.orderType,
      isMobile: false,
      isWechatBrowser: false,
      stripePopupUrl: stripeRouteUrl,
      stripeRouteUrl,
    })

    if (decision.kind !== 'qr_waiting' || !decision.paymentState.qrCode) {
      return false
    }

    errorMessage.value = ''
    errorHintMessage.value = ''
    paymentState.value = decision.paymentState
    paymentPhase.value = 'paying'
    persistRecoverySnapshot(decision.recovery)
    appStore.showWarning(t('payment.errors.mobilePaymentFallbackToQr'))
    return true
  } catch {
    return false
  }
}

function applyScenarioError(err: unknown, paymentMethod: string): boolean {
  const descriptor = describePaymentScenarioError(err, {
    paymentMethod,
    isMobile: isMobileDevice(),
    isWechatBrowser: typeof window !== 'undefined' && /MicroMessenger/i.test(window.navigator.userAgent),
  })
  if (!descriptor) {
    errorMessage.value = ''
    errorHintMessage.value = ''
    return false
  }
  errorMessage.value = t(descriptor.messageKey)
  errorHintMessage.value = descriptor.hintKey ? t(descriptor.hintKey) : ''
  appStore.showError(buildPaymentErrorToastMessage(errorMessage.value, errorHintMessage.value))
  return true
}

async function resumeWechatPaymentFromQuery() {
  const resume = parseWechatResumeRoute(route.query, checkout.value.plans, validAmount.value)
  if (!resume) {
    return
  }

  selectedMethod.value = enabledMethods.value.find(key => {
    const method = visibleMethods.value[key]
    return method.payment_type === resume.paymentType
      && (!resume.providerInstanceId || method.provider_instance_id === resume.providerInstanceId)
  }) || resume.paymentType
  if (resume.orderType === 'balance' && resume.orderAmount > 0) {
    amount.value = resume.orderAmount
  }
  if (resume.orderType === 'subscription' && resume.planId) {
    selectedPlan.value = checkout.value.plans.find(plan => plan.id === resume.planId) ?? null
  }

  await router.replace({ path: route.path, query: stripWechatResumeQuery(route.query) })

  if (resume.wechatResumeToken) {
    await createOrder(0, resume.orderType, resume.planId, {
      wechatResumeToken: resume.wechatResumeToken,
      paymentType: resume.paymentType,
      isResume: true,
    })
    return
  }

  if (resume.orderAmount > 0 && resume.openid) {
    await createOrder(resume.orderAmount, resume.orderType, resume.planId, {
      openid: resume.openid,
      paymentType: resume.paymentType,
      isResume: true,
    })
  }
}

onMounted(async () => {
  if (!online.value) { loading.value = false; return }
  if (typeof document !== 'undefined') {
    document.addEventListener('visibilitychange', handleCheckoutVisibilityChange)
  }
  try {
    const res = await paymentAPI.getCheckoutInfo()
    checkout.value = res.data
    checkoutNow.value = Date.now()
    schedulePromotionExpiryRefresh()
    if (enabledMethods.value.length) {
      const methods = [...enabledMethods.value]
      if (checkout.value.payment_options === undefined) {
        const order: readonly string[] = METHOD_ORDER
        methods.sort((a, b) => (order.indexOf(a) < 0 ? 999 : order.indexOf(a)) - (order.indexOf(b) < 0 ? 999 : order.indexOf(b)))
      }
      selectedMethod.value = methods[0]
    }
    if (activeTab.value === 'redeem') return
    if (typeof window !== 'undefined') {
      if (hasWechatResumeQuery(route.query)) {
        removeRecoverySnapshot()
      }
      const routeResumeToken = typeof route.query.resume_token === 'string'
        ? route.query.resume_token
        : typeof route.query.wechat_resume_token === 'string'
          ? route.query.wechat_resume_token
          : undefined
      const restored = readPaymentRecoverySnapshot(
        window.localStorage.getItem(getPaymentRecoveryStorageKey(authStore.user?.id)),
        { resumeToken: routeResumeToken, allowExpiredRecovery: true },
      )
      if (restored) {
        paymentState.value = restored
        paymentPhase.value = 'paying'
        const restoredMethod = normalizeVisibleMethod(restored.paymentType)
          || (visibleMethods.value[restored.paymentType] ? restored.paymentType : '')
        if (restoredMethod) {
          selectedMethod.value = enabledMethods.value.find(key => visibleMethods.value[key].payment_type === restoredMethod) || restoredMethod
        }
      } else {
        removeRecoverySnapshot()
      }
    }
    await resumeWechatPaymentFromQuery()
    // balance_disabled → the tabs watcher above moves activeTab to the subscription tab (when enabled).
    // Handle renewal navigation: ?tab=subscription&group=123 (ignored when subscriptions are disabled)
    if (route.query.tab === 'subscription' && subscriptionEnabled.value) {
      activeTab.value = 'subscription'
      if (route.query.group) {
        const groupId = Number(route.query.group)
        const groupPlans = checkout.value.plans.filter(p => p.group_id === groupId)
        if (groupPlans.length === 1) {
          selectedPlan.value = groupPlans[0]
        } else if (groupPlans.length > 1) {
          renewGroupId.value = groupId
          showRenewalModal.value = true
        }
      }
    }
  } catch (err: unknown) { appStore.showError(extractI18nErrorMessage(err, t, 'payment.errors', t('common.error'))) }
  finally { loading.value = false }
  // Fetch active subscriptions (uses cache, non-blocking); skipped when the subscription feature is off
  if (subscriptionEnabled.value) {
    subscriptionStore.fetchActiveSubscriptions().catch(() => {})
  }
})

onUnmounted(() => {
  clearPromotionExpiryTimer()
  if (typeof document !== 'undefined') {
    document.removeEventListener('visibilitychange', handleCheckoutVisibilityChange)
  }
})
</script>

<style scoped>
.purchase { container-type: inline-size; width: min(100%, 1080px); margin-inline: auto; display: grid; grid-template-columns: minmax(0, 1fr); gap: var(--p-space-24); font: var(--p-type-body); font-variant-numeric: tabular-nums; overflow-wrap: anywhere; color: var(--p-color-text); padding-bottom: var(--p-space-64); }
.purchase-page { min-width: 0; }
.purchase-busy { display: grid; min-height: 18rem; place-items: center; padding-block: var(--p-space-64); color: var(--p-color-text-secondary); }
.purchase-header, .account, .promotion, article header, article > div { display: flex; align-items: center; flex-wrap: wrap; gap: var(--p-space-8); }
.purchase-header { justify-content: space-between; gap: var(--p-space-16); }
.account { gap: var(--p-space-12) var(--p-space-32); margin: 0; }
.account div { min-width: 0; display: grid; gap: var(--p-space-2); }
.account-owner { position: relative; padding-inline-start: var(--p-space-48); }
.account-owner dt > :first-child { position: absolute; inset-inline-start: 0; top: 50%; transform: translateY(-50%); }
.account div:last-child { text-align: end; margin-inline-start: auto; }
.account div:last-child dd { font: var(--p-type-section); }
.account dd { font-weight: 600; }
.account dt, small, article > div { font: var(--p-type-caption); color: var(--p-color-text-secondary); }
h2 { font: var(--p-type-section); }
.purchase-grid, .selection, .recharge-options, .summary, .renewals, .payment-help { display: grid; align-content: start; gap: var(--p-space-16); grid-template-columns: minmax(0, 1fr); }
.purchase-grid { gap: var(--p-space-24); align-items: start; }
.selection, .summary { padding: var(--p-space-20); border: 1px solid var(--p-color-border-subtle); border-radius: var(--p-radius-surface); background: var(--p-color-surface); }
.recharge-options { gap: var(--p-space-12); }
.credit-total, .credit-extra, .credit-parts, .credit-parts > span { display: flex; flex-wrap: wrap; align-items: baseline; gap: 0 var(--p-space-4); }
.credit-total b { font: var(--p-type-label); color: var(--p-color-text); }
.credit-parts { justify-content: space-between; gap: var(--p-space-4); margin-top: var(--p-space-4); border-top: 1px dashed var(--p-color-border-subtle); padding-top: var(--p-space-6); }
.credit-parts > span { min-width: 0; }
.credit-parts .saving { margin-inline-start: auto; }
@container (max-width: 180px) {
  .credit-parts > span { flex-direction: column; }
  .credit-parts .saving { align-items: end; }
}
.credit-parts .saving, .credit-extra { font-weight: 500; }
.bonus-hint { display: flex; align-items: start; gap: var(--p-space-6); }
.bonus-hint .p-icon { flex: none; color: var(--p-color-brand); }
.summary dl { display: grid; gap: var(--p-space-8); border-top: 1px solid var(--p-color-border-subtle); padding-top: var(--p-space-16); }
.summary dl div { display: flex; align-items: baseline; justify-content: space-between; gap: var(--p-space-12); }
.summary dt { color: var(--p-color-text-secondary); }
.summary dd { text-align: end; }
.summary .total dd { font: var(--p-type-section); }
.summary :deep(.p-button) { min-height: var(--p-size-touch-target); }
.discounted { text-decoration: line-through; }
.saving { color: var(--p-color-success); }
.plans { display: grid; grid-template-columns: repeat(auto-fill, minmax(min(100%, 296px), 1fr)); gap: var(--p-space-16); }
.subscriptions { display: grid; gap: var(--p-space-12); }
.subscriptions h2 { margin: 0; }
.subscriptions article { display: grid; gap: var(--p-space-4); padding: var(--p-space-16); border: 1px solid var(--p-color-border-subtle); border-radius: var(--p-radius-surface); background: var(--p-color-surface); }
.payment-help { gap: var(--p-space-8); border-top: 1px solid var(--p-color-border-subtle); padding-top: var(--p-space-12); }
.payment-help h2 { display: flex; align-items: center; gap: var(--p-space-8); font: var(--p-type-body); font-weight: 600; }
.payment-help h2 .p-icon { color: var(--p-color-brand); }
.payment-help .p-prose { max-width: 74ch; font: var(--p-type-label); font-weight: 400; line-height: 1.7; color: var(--p-color-text-secondary); text-wrap: pretty; }
.payment-help .p-prose :deep(p:only-child) { text-wrap: balance; }
.payment-help .p-prose :deep(> :first-child) { margin-block-start: 0; }
.payment-help .p-prose :deep(> :last-child) { margin-block-end: 0; }
.payment-help .p-prose :deep(:is(h1, h2, h3, h4, h5, h6, strong)) { color: var(--p-color-text); }
.payment-help button { justify-self: start; min-height: var(--p-size-touch-target); max-width: 100%; }
.payment-help:has(> h2) { grid-template-columns: minmax(0, 1fr) auto; row-gap: var(--p-space-4); }
.payment-help:has(> h2) .order-lookup { grid-column: 2; grid-row: 1; }
.payment-help .p-prose, .payment-help button:not(.order-lookup) { grid-column: 1 / -1; }
.payment-help img { max-height: 160px; object-fit: contain; border-radius: var(--p-radius-control); }
.image-preview { display: grid; width: 100%; place-items: center; }
.image-preview img { max-height: 72svh; object-fit: contain; }
@container (min-width: 800px) {
  .payment-help:has(> h2) { column-gap: var(--p-space-32); padding-top: var(--p-space-20); }
  .payment-help:has(> h2) .p-prose { grid-column: 1; padding-inline-start: var(--p-space-24); }
  .payment-help:has(> h2) .order-lookup { grid-row: 1 / 3; align-self: center; }
  .purchase-grid { grid-template-columns: minmax(0, 1.6fr) minmax(344px, 1fr); gap: var(--p-space-32); }
  .summary { position: sticky; top: var(--p-space-16); }
  .unavailable:only-child { grid-column: 1 / -1; border: 0; }
}
@container (max-width: 520px) {
  .purchase-header > *, .account { width: 100%; }
  .account { justify-content: space-between; border-bottom: 1px solid var(--p-color-border-subtle); padding-bottom: var(--p-space-16); }
  .purchase-grid { gap: var(--p-space-16); }
  .selection, .summary { padding: var(--p-space-16); }
}
</style>
