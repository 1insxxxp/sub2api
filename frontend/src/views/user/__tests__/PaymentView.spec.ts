import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, shallowMount } from '@vue/test-utils'
import PaymentView from '../PaymentView.vue'
import {
  getPaymentRecoveryStorageKey,
  PAYMENT_RECOVERY_STORAGE_KEY,
} from '@/components/payment/paymentFlow'
import { formatPaymentAmount } from '@/components/payment/currency'
import AmountInput from '@/components/payment/AmountInput.vue'
import SubscriptionPlanCard from '@/components/payment/SubscriptionPlanCard.vue'
import type { CheckoutInfoResponse, MethodLimit, SubscriptionPlan } from '@/types/payment'

const purchaseControls = {
  PButton: false, PSegmentedControl: false, PInlineAlert: false, PEmptyState: false, AmountInput: false,
  PDialog: { props: ['open'], template: '<div v-if="open"><slot /></div>' },
  SubscriptionPlanCard: { name: 'SubscriptionPlanCard', props: ['plan', 'priceLabel', 'originalLabel'], template: '<article>{{ priceLabel }} {{ originalLabel }}</article>' },
}

const routeState = vi.hoisted(() => ({
  path: '/purchase',
  query: {} as Record<string, unknown>,
}))

const routerReplace = vi.hoisted(() => vi.fn())
const routerPush = vi.hoisted(() => vi.fn())
const routerResolve = vi.hoisted(() => vi.fn(() => ({ href: '/payment/stripe?mock=1' })))
const createOrder = vi.hoisted(() => vi.fn())
const refreshUser = vi.hoisted(() => vi.fn())
const fetchActiveSubscriptions = vi.hoisted(() => vi.fn().mockResolvedValue(undefined))
const showError = vi.hoisted(() => vi.fn())
const showInfo = vi.hoisted(() => vi.fn())
const showWarning = vi.hoisted(() => vi.fn())
const getCheckoutInfo = vi.hoisted(() => vi.fn())
const bridgeInvoke = vi.hoisted(() => vi.fn())
const translate = vi.hoisted(() => vi.fn((key: string) => key))
// Public settings live in a reactive holder so tests can flip feature flags after mount
// and exercise the watchers that react to them.
const appStoreState = vi.hoisted(() => ({
  setPublicSettings: (_value: Record<string, unknown> | undefined) => {},
}))
const PAYMENT_RECOVERY_USER_KEY = getPaymentRecoveryStorageKey(9)

vi.mock('vue-router', async () => {
  const actual = await vi.importActual<typeof import('vue-router')>('vue-router')
  return {
    ...actual,
    useRoute: () => routeState,
    useRouter: () => ({
      replace: routerReplace,
      push: routerPush,
      resolve: routerResolve,
    }),
  }
})

vi.mock('vue-i18n', async () => {
  const actual = await vi.importActual<typeof import('vue-i18n')>('vue-i18n')
  return {
    ...actual,
    useI18n: () => ({
      t: translate,
    }),
  }
})

vi.mock('@/stores/auth', () => ({
  useAuthStore: () => ({
    user: {
      id: 9,
      username: 'demo-user',
      balance: 0,
    },
    refreshUser,
  }),
}))

vi.mock('@/stores/payment', () => ({
  usePaymentStore: () => ({
    createOrder,
  }),
}))

vi.mock('@/stores/subscriptions', () => ({
  useSubscriptionStore: () => ({
    activeSubscriptions: [],
    fetchActiveSubscriptions,
  }),
}))

vi.mock('@/stores', async () => {
  const { reactive } = await import('vue')
  const state = reactive({ cachedPublicSettings: undefined as Record<string, unknown> | undefined })
  appStoreState.setPublicSettings = (value) => {
    state.cachedPublicSettings = value
  }
  return {
    useAppStore: () => ({
      showError,
      showInfo,
      showWarning,
      get cachedPublicSettings() {
        return state.cachedPublicSettings
      },
    }),
  }
})

vi.mock('@/api/payment', () => ({
  paymentAPI: {
    getCheckoutInfo,
  },
}))

vi.mock('@/utils/device', () => ({
  isMobileDevice: () => true,
}))

function checkoutInfoFixture(overrides: Partial<CheckoutInfoResponse> = {}) {
  const wxpayMethod: MethodLimit = {
    daily_limit: 0,
    daily_used: 0,
    daily_remaining: 0,
    single_min: 0,
    single_max: 0,
    fee_rate: 0,
    available: true,
  }
  const data: CheckoutInfoResponse = {
    methods: {
      wxpay: wxpayMethod,
    },
    global_min: 0,
    global_max: 0,
    plans: [],
    balance_disabled: false,
    balance_recharge_multiplier: 1,
    subscription_usd_to_cny_rate: 0,
    recharge_fee_rate: 0,
    help_text: '',
    help_image_url: '',
    stripe_publishable_key: '',
  }

  return {
    data: { ...data, ...overrides },
  }
}

function checkoutInfoWithPlansFixture(options: {
  checkout?: Partial<CheckoutInfoResponse>
  method?: Partial<MethodLimit>
  plan?: Partial<SubscriptionPlan>
} = {}) {
  const base = checkoutInfoFixture(options.checkout).data
  const plan: SubscriptionPlan = {
    id: 7,
    group_id: 3,
    name: 'Starter',
    description: '',
    price: 128,
    original_price: 0,
    validity_days: 30,
    validity_unit: 'day',
    rate_multiplier: 1,
    daily_limit_usd: null,
    weekly_limit_usd: null,
    monthly_limit_usd: null,
    features: [],
    group_platform: 'openai',
    sort_order: 1,
    for_sale: true,
    group_name: 'OpenAI',
    ...options.plan,
  }

  return {
    data: {
      ...base,
      methods: {
        ...base.methods,
        wxpay: {
          ...base.methods.wxpay,
          ...options.method,
        },
      },
      plans: [plan],
    },
  }
}

function jsapiOrderFixture(resumeToken: string) {
  return {
    order_id: 123,
    amount: 88,
    pay_amount: 88,
    fee_rate: 0,
    expires_at: '2099-01-01T00:10:00.000Z',
    payment_type: 'wxpay',
    out_trade_no: 'sub2_jsapi_123',
    result_type: 'jsapi_ready' as const,
    resume_token: resumeToken,
    jsapi: {
      appId: 'wx123',
      timeStamp: '1712345678',
      nonceStr: 'nonce',
      package: 'prepay_id=wx123',
      signType: 'RSA',
      paySign: 'signed',
    },
  }
}

function oauthOrderFixture() {
  return {
    order_id: 456,
    amount: 128,
    pay_amount: 128,
    fee_rate: 0,
    expires_at: '2099-01-01T00:10:00.000Z',
    payment_type: 'wxpay',
    result_type: 'oauth_required' as const,
    oauth: {
      authorize_url: '/api/v1/auth/oauth/wechat/payment/start?payment_type=wxpay&redirect=%2Fpurchase%3Ffrom%3Dwechat',
      appid: 'wx123',
      scope: 'snsapi_base',
      redirect_url: '/auth/wechat/payment/callback',
    },
  }
}

async function mountSubscriptionConfirm(options: Parameters<typeof checkoutInfoWithPlansFixture>[0] = {}) {
  vi.useRealTimers()
  routeState.path = '/purchase'
  routeState.query = {
    tab: 'subscription',
    group: '3',
  }
  routerReplace.mockReset().mockResolvedValue(undefined)
  routerPush.mockReset().mockResolvedValue(undefined)
  routerResolve.mockClear()
  createOrder.mockReset()
  refreshUser.mockReset()
  fetchActiveSubscriptions.mockReset().mockResolvedValue(undefined)
  showError.mockReset()
  showInfo.mockReset()
  showWarning.mockReset()
  getCheckoutInfo.mockReset().mockResolvedValue(checkoutInfoWithPlansFixture(options))
  bridgeInvoke.mockReset()
  window.localStorage.clear()
  ;(window as Window & { WeixinJSBridge?: { invoke: typeof bridgeInvoke } }).WeixinJSBridge = undefined

  const wrapper = shallowMount(PaymentView, {
    global: {
      stubs: { ...purchaseControls,
        AppLayout: {
          template: '<div><slot /></div>',
        },
        Teleport: true,
        Transition: false,
      },
    },
  })
  await flushPromises()
  await flushPromises()
  return wrapper
}

async function mountSubscriptionPlanList(planCount: number) {
  vi.useRealTimers()
  routeState.path = '/purchase'
  routeState.query = { tab: 'subscription' }
  routerReplace.mockReset().mockResolvedValue(undefined)
  routerPush.mockReset().mockResolvedValue(undefined)
  routerResolve.mockClear()
  createOrder.mockReset()
  refreshUser.mockReset()
  fetchActiveSubscriptions.mockReset().mockResolvedValue(undefined)
  showError.mockReset()
  showInfo.mockReset()
  showWarning.mockReset()
  const basePlan = checkoutInfoWithPlansFixture().data.plans[0]
  const plans = Array.from({ length: planCount }, (_, index) => ({
    ...basePlan,
    id: index + 1,
    name: `Plan ${index + 1}`,
  }))
  getCheckoutInfo.mockReset().mockResolvedValue(checkoutInfoFixture({ plans }))
  bridgeInvoke.mockReset()
  window.localStorage.clear()
  ;(window as Window & { WeixinJSBridge?: { invoke: typeof bridgeInvoke } }).WeixinJSBridge = undefined

  const wrapper = shallowMount(PaymentView, {
    global: {
      stubs: { ...purchaseControls,
        AppLayout: {
          template: '<div><slot /></div>',
        },
        Teleport: true,
        Transition: false,
      },
    },
  })
  await flushPromises()
  await flushPromises()
  return wrapper
}

describe('PaymentView help text', () => {
  beforeEach(() => {
    vi.useRealTimers()
    routeState.path = '/purchase'
    routeState.query = {}
    createOrder.mockReset()
    window.localStorage.clear()
  })

  async function mountHelp(help_text: string, help_image_url = '', acceptAlipay = false) {
    const checkout = checkoutInfoFixture({ help_text, help_image_url })
    if (acceptAlipay) checkout.data.methods.alipay = { ...checkout.data.methods.wxpay }
    getCheckoutInfo.mockReset().mockResolvedValue(checkout)
    const wrapper = shallowMount(PaymentView, {
      global: {
        stubs: { ...purchaseControls,
          AppLayout: { template: '<div><slot /></div>' },
          Teleport: true,
          Transition: false,
        },
      },
    })
    await flushPromises()
    return wrapper
  }

  it('switches between WeChat and Alipay without a fallback reminder', async () => {
    const wrapper = await mountHelp('', '', true)
    const selector = wrapper.getComponent({ name: 'PaymentMethodSelector' })
    selector.vm.$emit('select', 'wxpay')
    await flushPromises()
    expect(selector.props('selected')).toBe('wxpay')
    expect(wrapper.find('[data-testid="wechat-payment-hint"]').exists()).toBe(false)
    selector.vm.$emit('select', 'alipay')
    await flushPromises()
    expect(selector.props('selected')).toBe('alipay')
  })

  it('shows plain payment instructions without an extra heading or order action', async () => {
    const wrapper = await mountHelp('Check your order before paying again.')
    const help = wrapper.get('.payment-help')
    expect(help.find('h2').exists()).toBe(false)
    expect(help.find('button').exists()).toBe(false)
    expect(help.get('.p-prose').text()).toBe('Check your order before paying again.')
    expect(createOrder).not.toHaveBeenCalled()
  })

  it('omits the help section when both instructions and image are absent', async () => {
    const wrapper = await mountHelp('')
    expect(wrapper.find('.payment-help').exists()).toBe(false)
  })

  it('renders headings, emphasis, links, and lists in payment help without starting checkout', async () => {
    const wrapper = await mountHelp('## Recharge help\n\n**Read first**\n\n- [Contact support](https://example.com/help)')
    const help = wrapper.get('.p-prose')
    expect(help.get('h2').text()).toBe('Recharge help')
    expect(wrapper.findAll('.payment-help h2')).toHaveLength(1)
    expect(help.get('strong').text()).toBe('Read first')
    expect(help.get('li a').attributes('href')).toBe('https://example.com/help')
    expect(createOrder).not.toHaveBeenCalled()
  })

  it('removes scripts, event handlers, and unsafe URLs from rendered help', async () => {
    const wrapper = await mountHelp([
      '<script>alert(1)</script>',
      '<img src="https://example.com/help.png" onerror="alert(1)">',
      '[Unsafe](javascript:alert%281%29)',
      '[Support](https://example.com/help)',
    ].join('\n\n'))
    const help = wrapper.get('.p-prose')
    expect(help.find('script').exists()).toBe(false)
    expect(help.get('img').attributes('onerror')).toBeUndefined()
    expect(help.findAll('a').map(link => link.attributes('href'))).toEqual([undefined, 'https://example.com/help'])
  })

  it('keeps plain-text soft line breaks and the separate help image preview', async () => {
    const wrapper = await mountHelp('First line\nSecond line', 'https://example.com/help.png')
    const help = wrapper.get('.p-prose')
    expect(help.get('p').text()).toBe('First line\nSecond line')
    expect(help.find('br').exists()).toBe(false)
    await wrapper.get('img').trigger('click')
    expect(wrapper.findAll('img')).toHaveLength(2)
    expect(wrapper.findAll('img')[1].attributes('src')).toBe('https://example.com/help.png')
  })

  it('keeps image-only help without an empty Markdown container', async () => {
    const wrapper = await mountHelp('', 'https://example.com/help.png')
    expect(wrapper.find('.p-prose').exists()).toBe(false)
    expect(wrapper.get('img').attributes('src')).toBe('https://example.com/help.png')
  })
})

describe('PaymentView subscription plan grid', () => {
  it.each([3, 4, 6])('keeps %i plans on the existing mobile/tablet/desktop grid', async (planCount) => {
    const wrapper = await mountSubscriptionPlanList(planCount)
    const cards = wrapper.findAllComponents(SubscriptionPlanCard)

    expect(cards).toHaveLength(planCount)
    expect(cards.every(card => card.element.parentElement?.classList.contains('plans'))).toBe(true)
  })
})

describe('PaymentView recharge rate preview', () => {
  it('shows only the tier uplift as bonus over the base multiplier', async () => {
    routeState.path = '/purchase'
    routeState.query = {}
    getCheckoutInfo.mockReset().mockResolvedValue(checkoutInfoFixture({
      balance_recharge_multiplier: 5,
      balance_recharge_tiers: [
        { amount: 10, multiplier: 5 }, { amount: 18, multiplier: 5.5555 }, { amount: 80, multiplier: 6.25 },
      ],
    }))
    const wrapper = shallowMount(PaymentView, { global: { stubs: { ...purchaseControls, AppLayout: { template: '<div><slot /></div>' }, Teleport: true, Transition: false } } })
    await flushPromises()

    const rows = wrapper.findAll('[data-testid="recharge-rule-row"]')
    expect(rows[0].get('[data-testid="quick-amount-credited"]').text()).toContain('$50.00')
    expect(rows[0].get('.credit-parts').text()).toBe('payment.rechargeOfferBase $50.00')
    expect(rows[1].text()).toContain('$100.00')
    expect(rows[1].text()).toContain('payment.rechargeOfferBase $90.00')
    expect(rows[1].text()).toContain('payment.rechargeOfferBonus $10.00')
    expect(rows[1].text()).toContain('$10.00')
    expect(rows[2].text()).toContain('$500.00')
    expect(rows[2].text()).toContain('payment.rechargeOfferBase $400.00')
    expect(rows[2].text()).toContain('payment.rechargeOfferBonus $100.00')
    expect(wrapper.get('[data-testid="recharge-rule-overview"]').text()).toContain('payment.rechargeOfferIncludedHint')
  })

  it('shows every configured quick amount with credited balance and bonus', async () => {
    routeState.path = '/purchase'
    routeState.query = {}
    getCheckoutInfo.mockReset().mockResolvedValue(checkoutInfoFixture({
      balance_recharge_multiplier: 1,
      balance_recharge_tiers: [
        { amount: 10, multiplier: 2 }, { amount: 18, multiplier: 3 }, { amount: 80, multiplier: 4 },
      ],
    }))
    const wrapper = shallowMount(PaymentView, { global: { stubs: { ...purchaseControls, AppLayout: { template: '<div><slot /></div>' }, Teleport: true, Transition: false } } })
    await flushPromises()

    const overview = wrapper.get('[data-testid="recharge-rule-overview"]')
    expect(overview.text()).toContain('10')
    expect(overview.text()).toContain('20')
    expect(overview.text()).toContain('18')
    expect(overview.text()).toContain('54')
    expect(overview.text()).toContain('80')
    expect(overview.text()).toContain('320')
    expect(overview.text()).not.toContain('rechargeRatePreview')
  })

  it('does not expose the multiplier on the selected payment summary', async () => {
    routeState.path = '/purchase'
    routeState.query = {}
    getCheckoutInfo.mockReset().mockResolvedValue(checkoutInfoFixture({
      balance_recharge_multiplier: 1,
      balance_recharge_tiers: [{ amount: 10, multiplier: 1 }],
    }))
    const wrapper = shallowMount(PaymentView, { global: { stubs: { ...purchaseControls, AppLayout: { template: '<div><slot /></div>' }, Teleport: true, Transition: false } } })
    await flushPromises()
    wrapper.getComponent(AmountInput).vm.$emit('update:modelValue', 10)
    await flushPromises()

    expect(wrapper.text()).not.toContain('payment.rechargeRatePreview')
    expect(wrapper.text()).toContain('payment.creditedBalance')
  })

  it('quotes each tier with its own multiplier even after selecting a different amount', async () => {
    routeState.query = {}
    getCheckoutInfo.mockReset().mockResolvedValue(checkoutInfoFixture({
      balance_recharge_tiers: [{ amount: 10, multiplier: 2 }, { amount: 20, multiplier: 4 }],
      recharge_bonus_tiers: [{ min_amount: 10, bonus_percent: 10 }],
    }))
    const wrapper = shallowMount(PaymentView, { global: { stubs: { ...purchaseControls, AppLayout: { template: '<div><slot /></div>' } } } })
    await flushPromises()
    for (const [amount, total] of [[10, '$22.00'], [20, '$88.00']] as const) {
      await wrapper.get(`[data-testid="quick-amount-${amount}"]`).trigger('click')
      expect(wrapper.get('[data-testid="recharge-credited-row"]').text()).toContain(total)
      expect(wrapper.get('[data-testid="quick-amount-10"]').text()).toContain('$22.00')
      expect(wrapper.get('[data-testid="quick-amount-20"]').text()).toContain('$88.00')
    }
    wrapper.unmount()
  })

  it('lists credited balances at tier boundaries', async () => {
    routeState.path = '/purchase'
    routeState.query = {}
    getCheckoutInfo.mockReset().mockResolvedValue(checkoutInfoFixture({
      balance_recharge_multiplier: 1,
      balance_recharge_tiers: [
        { amount: 10, multiplier: 2 }, { amount: 18, multiplier: 3 }, { amount: 80, multiplier: 4 },
      ],
    }))
    const wrapper = shallowMount(PaymentView, { global: { stubs: { ...purchaseControls, AppLayout: { template: '<div><slot /></div>' }, Teleport: true, Transition: false } } })
    await flushPromises()
    const rows = wrapper.findAll('[data-testid="recharge-rule-row"]')
    expect(rows).toHaveLength(3)
    expect(rows[0].text()).toContain('¥10.00')
    expect(rows[0].text()).toContain('$20.00')
    expect(rows[1].text()).toContain('¥18.00')
    expect(rows[1].text()).toContain('$54.00')
    expect(rows[2].text()).toContain('¥80.00')
    expect(rows[2].text()).toContain('$320.00')
  })

  it('uses active per-tier activity prices and shows its compact activity banner', async () => {
    routeState.path = '/purchase'
    routeState.query = {}
    getCheckoutInfo.mockReset().mockResolvedValue(checkoutInfoFixture({
      balance_recharge_multiplier: 1,
      balance_recharge_tiers: [
        { amount: 10, multiplier: 2 }, { amount: 18, multiplier: 3 }, { amount: 80, multiplier: 4 },
      ],
      balance_recharge_promotion: {
        active: true,
        name: '周年活动',
        price_tiers: [{ credited_amount: 20, price: 5 }],
        end_at: '2099-09-26T12:00:00.000Z',
      },
    }))
    const wrapper = shallowMount(PaymentView, { global: { stubs: { ...purchaseControls, AppLayout: { template: '<div><slot /></div>' }, Teleport: true, Transition: false } } })
    await flushPromises()

    expect(wrapper.get('[data-testid="recharge-promotion-banner"]').text()).toContain('周年活动')
    const rows = wrapper.findAll('[data-testid="recharge-rule-row"]')
    expect(rows[0].text()).toContain('¥5.00')
    expect(rows[0].text()).toContain('$20.00')
    expect(rows[0].get('.credit-parts').text()).toBe('payment.rechargeOfferBase $20.00')
    expect(rows[1].text()).toContain('$54.00')
  })

  it('shows an activity price while keeping the credited balance unchanged', async () => {
    routeState.path = '/purchase'
    routeState.query = {}
    getCheckoutInfo.mockReset().mockResolvedValue(checkoutInfoFixture({
      balance_recharge_multiplier: 1,
      balance_recharge_tiers: [{ amount: 10, multiplier: 5 }],
      balance_recharge_promotion: {
        active: true,
        name: '固定额度特价',
        price_tiers: [{ credited_amount: 50, price: 8 }],
        end_at: '2099-09-26T12:00:00.000Z',
      },
    }))
    const wrapper = shallowMount(PaymentView, { global: { stubs: { ...purchaseControls, AppLayout: { template: '<div><slot /></div>' }, Teleport: true, Transition: false } } })
    await flushPromises()

    expect(wrapper.getComponent(AmountInput).props('amounts')).toEqual([8])
    const row = wrapper.get('[data-testid="recharge-rule-row"]')
    expect(row.text()).toContain('¥8.00')
    expect(row.text()).toContain('$50.00')
    expect(row.get('.credit-parts').text()).toBe('payment.rechargeOfferBase $50.00')
  })

  it('shows the regular price, activity price, and savings in the offer and quick amount button', async () => {
    routeState.path = '/purchase'
    routeState.query = {}
    getCheckoutInfo.mockReset().mockResolvedValue(checkoutInfoFixture({
      balance_recharge_multiplier: 1,
      balance_recharge_tiers: [{ amount: 10, multiplier: 5 }],
      balance_recharge_promotion: {
        active: true,
        name: '固定额度特价',
        price_tiers: [{ credited_amount: 50, price: 8 }],
        end_at: '2099-09-26T12:00:00.000Z',
      },
    }))
    const wrapper = shallowMount(PaymentView, { global: { stubs: { ...purchaseControls, AppLayout: { template: '<div><slot /></div>' }, Teleport: true, Transition: false } } })
    await flushPromises()

    const row = wrapper.get('[data-testid="recharge-rule-row"]')
    expect(row.text()).toContain('¥10.00')
    expect(row.text()).toContain('¥8.00')
    expect(row.text()).toContain('payment.rechargePromotionSave')
    expect(wrapper.getComponent(AmountInput).props('amountDisplay')).toEqual({
      8: {
        original: '¥10.00',
        current: '¥8.00',
        savings: 'payment.rechargePromotionSave',
      },
    })
  })

  it('stops advertising an expired promotion and keeps the normal tier preview', async () => {
    routeState.path = '/purchase'
    routeState.query = {}
    getCheckoutInfo.mockReset().mockResolvedValue(checkoutInfoFixture({
      balance_recharge_multiplier: 1,
      balance_recharge_tiers: [{ amount: 10, multiplier: 2 }],
      balance_recharge_promotion: {
        active: true,
        name: 'Expired activity',
        price_tiers: [{ credited_amount: 20, price: 5 }],
        end_at: '2020-01-01T00:00:00.000Z',
      },
    }))
    const wrapper = shallowMount(PaymentView, { global: { stubs: { ...purchaseControls, AppLayout: { template: '<div><slot /></div>' }, Teleport: true, Transition: false } } })
    await flushPromises()

    expect(wrapper.find('[data-testid="recharge-promotion-banner"]').exists()).toBe(false)
    expect(wrapper.get('[data-testid="recharge-rule-row"]').text()).toContain('$20.00')
  })
  it('uses the selected payment method currency in the offer overview', async () => {
    routeState.path = '/purchase'
    routeState.query = {}
    getCheckoutInfo.mockReset().mockResolvedValue(checkoutInfoFixture({
      balance_recharge_multiplier: 0.5,
      methods: {
        stripe: {
          ...checkoutInfoFixture().data.methods.wxpay,
          currency: 'USD',
        },
      },
    }))

    const wrapper = shallowMount(PaymentView, {
      global: {
        stubs: { ...purchaseControls,
          AppLayout: { template: '<div><slot /></div>' },
          Teleport: true,
          Transition: false,
        },
      },
    })
    await flushPromises()
    wrapper.getComponent(AmountInput).vm.$emit('update:modelValue', 10)
    await flushPromises()

    const overview = wrapper.get('[data-testid="recharge-rule-overview"]')
    expect(overview.text()).toContain('$10.00')
    expect(overview.text()).toContain('$5.00')
    expect(wrapper.text()).not.toContain('payment.rechargeRatePreview')
  })

  it('refreshes checkout before submit and asks for retry when the promotion rate changed', async () => {
    routeState.path = '/purchase'
    routeState.query = {}
    const initial = checkoutInfoFixture({
      balance_recharge_multiplier: 1,
      balance_recharge_tiers: [{ amount: 10, multiplier: 1 }],
      balance_recharge_promotion: { active: true, price_tiers: [{ credited_amount: 10, price: 8 }], end_at: '2099-09-26T12:00:00.000Z' },
    })
    const refreshed = checkoutInfoFixture({
      balance_recharge_multiplier: 1,
      balance_recharge_tiers: [{ amount: 10, multiplier: 1 }],
      balance_recharge_promotion: { active: true, price_tiers: [{ credited_amount: 10, price: 9 }], end_at: '2099-09-26T12:00:00.000Z' },
    })
    getCheckoutInfo.mockReset().mockResolvedValueOnce(initial).mockResolvedValueOnce(refreshed)
    createOrder.mockReset()
    const wrapper = shallowMount(PaymentView, { global: { stubs: { ...purchaseControls, AppLayout: { template: '<div><slot /></div>' }, Teleport: true, Transition: false } } })
    await flushPromises()
    wrapper.getComponent(AmountInput).vm.$emit('update:modelValue', 8)
    await flushPromises()
    const submit = wrapper.findAll('button').find(button => button.text().includes('payment.createOrder'))
    expect(submit).toBeDefined()
    await submit!.trigger('click')
    await flushPromises()

    expect(getCheckoutInfo).toHaveBeenCalledTimes(2)
    expect(createOrder).not.toHaveBeenCalled()
    expect(showWarning).toHaveBeenCalledWith('payment.rechargeRateChanged')
  })
})

describe('PaymentView subscription confirmation amounts', () => {
  it('shows converted CNY pay amount using the subscription rate, not the balance multiplier', async () => {
    const wrapper = await mountSubscriptionConfirm({
      checkout: {
        balance_recharge_multiplier: 0.14,
        subscription_usd_to_cny_rate: 7.15,
      },
      method: {
        currency: 'CNY',
      },
      plan: {
        price: 9.99,
        original_price: 12.99,
      },
    })

    const text = wrapper.text()
    const convertedPrice = formatPaymentAmount(71.43, 'CNY')
    const convertedOriginalPrice = formatPaymentAmount(92.88, 'CNY')

    expect(text).toContain(convertedPrice)
    expect(text).toContain(convertedOriginalPrice)
    expect(text).not.toContain(formatPaymentAmount(9.99, 'CNY'))
    // 换算必须使用订阅汇率（×7.15），而不是余额倍率（÷0.14 = 71.36）
    expect(text).not.toContain(formatPaymentAmount(71.36, 'CNY'))
    expect(wrapper.findAll('button').some(button => button.text().includes(convertedPrice))).toBe(true)
  })

  it('keeps plan price when the subscription rate is not configured or payment currency is not CNY', async () => {
    // opt-in 回归锁：即使余额倍率已配置，未配置订阅汇率时 CNY 订阅仍按 price 直付
    const cnyWrapper = await mountSubscriptionConfirm({
      checkout: {
        balance_recharge_multiplier: 0.14,
        subscription_usd_to_cny_rate: 0,
      },
      method: {
        currency: 'CNY',
      },
      plan: {
        price: 7.99,
      },
    })

    expect(cnyWrapper.text()).toContain(formatPaymentAmount(7.99, 'CNY'))
    expect(cnyWrapper.text()).not.toContain(formatPaymentAmount(57.07, 'CNY'))
    expect(cnyWrapper.text()).not.toContain(formatPaymentAmount(57.13, 'CNY'))

    const usdWrapper = await mountSubscriptionConfirm({
      checkout: {
        subscription_usd_to_cny_rate: 7.15,
      },
      method: {
        currency: 'USD',
      },
      plan: {
        price: 7.99,
        original_price: 9.99,
      },
    })

    expect(usdWrapper.text()).toContain(formatPaymentAmount(7.99, 'USD'))
    expect(usdWrapper.text()).toContain(formatPaymentAmount(9.99, 'USD'))
  })

  it('adds fee rate after CNY rate conversion to match backend pay_amount', async () => {
    const wrapper = await mountSubscriptionConfirm({
      checkout: {
        subscription_usd_to_cny_rate: 7.15,
        recharge_fee_rate: 2.5,
      },
      method: {
        currency: 'CNY',
      },
      plan: {
        price: 9.99,
      },
    })

    const text = wrapper.text()
    const convertedPrice = formatPaymentAmount(71.43, 'CNY')
    const fee = formatPaymentAmount(1.79, 'CNY')
    const total = formatPaymentAmount(73.22, 'CNY')

    expect(text).toContain(convertedPrice)
    expect(text).toContain(fee)
    expect(text).toContain(total)
    expect(wrapper.findAll('button').some(button => button.text().includes(total))).toBe(true)
  })
})

describe('PaymentView payment recovery', () => {
  beforeEach(() => {
    vi.useRealTimers()
    routeState.path = '/purchase'
    routeState.query = {}
    routerReplace.mockReset().mockResolvedValue(undefined)
    routerPush.mockReset().mockResolvedValue(undefined)
    routerResolve.mockClear()
    createOrder.mockReset()
    refreshUser.mockReset()
    fetchActiveSubscriptions.mockReset().mockResolvedValue(undefined)
    showError.mockReset()
    showInfo.mockReset()
    showWarning.mockReset()
    bridgeInvoke.mockReset()
    window.localStorage.clear()
    ;(window as Window & { WeixinJSBridge?: { invoke: typeof bridgeInvoke } }).WeixinJSBridge = undefined
  })

  it('restores a custom EasyPay method as the selected payment method', async () => {
    getCheckoutInfo.mockResolvedValue(checkoutInfoFixture({
      methods: {
        wxpay: checkoutInfoFixture().data.methods.wxpay,
        ldc: {
          daily_limit: 0,
          daily_used: 0,
          daily_remaining: 0,
          single_min: 0,
          single_max: 0,
          fee_rate: 0,
          available: true,
          display_name: 'LDC Pay',
        },
      },
    }))
    window.localStorage.setItem(PAYMENT_RECOVERY_USER_KEY, JSON.stringify({
      orderId: 888,
      amount: 66,
      qrCode: 'ldc-qr',
      expiresAt: '2099-01-01T00:10:00.000Z',
      paymentType: 'ldc',
      payUrl: 'https://pay.example.com/ldc',
      outTradeNo: 'sub2_ldc_888',
      clientSecret: '',
      intentId: '',
      currency: '',
      countryCode: '',
      paymentEnv: '',
      payAmount: 66,
      orderType: 'balance',
      paymentMode: 'popup',
      resumeToken: '',
      createdAt: Date.now(),
    }))

    const wrapper = shallowMount(PaymentView, {
      global: {
        stubs: { ...purchaseControls,
          AppLayout: {
            template: '<div><slot /></div>',
          },
          PaymentStatusPanel: {
            template: '<button data-test="payment-done" @click="$emit(\'done\')" />',
          },
          PaymentMethodSelector: {
            props: ['selected'],
            template: '<div data-test="method-selector">{{ selected }}</div>',
          },
          Teleport: true,
          Transition: false,
        },
      },
    })
    await flushPromises()
    await flushPromises()
    await wrapper.find('[data-test="payment-done"]').trigger('click')
    await flushPromises()

    expect(wrapper.find('[data-test="method-selector"]').text()).toBe('ldc')
  })

  it.each(['balance', 'subscription'] as const)('hands off a paid %s order to the result page without refreshing the balance early', async (orderType) => {
    getCheckoutInfo.mockResolvedValue(checkoutInfoFixture())
    const recoverySnapshot = JSON.stringify({
      orderId: 42,
      amount: 88,
      qrCode: '',
      expiresAt: '2099-01-01T00:10:00.000Z',
      paymentType: 'wxpay',
      payUrl: 'https://pay.example.com/session/42',
      outTradeNo: 'sub2_wxpay_42',
      clientSecret: '',
      intentId: '',
      currency: '',
      countryCode: '',
      paymentEnv: '',
      payAmount: 88,
      orderType,
      paymentMode: 'popup',
      resumeToken: 'resume-42',
      createdAt: Date.now(),
    })
    window.localStorage.setItem(PAYMENT_RECOVERY_USER_KEY, recoverySnapshot)

    const wrapper = shallowMount(PaymentView, {
      global: {
        stubs: { ...purchaseControls,
          AppLayout: { template: '<div><slot /></div>' },
          PaymentStatusPanel: {
            template: '<button data-test="payment-success" @click="$emit(\'settled\', \'success\'); $emit(\'success\')" />',
          },
          Teleport: true,
          Transition: false,
        },
      },
    })
    await flushPromises()
    await wrapper.get('[data-test="payment-success"]').trigger('click')

    expect(routerPush).toHaveBeenCalledWith({
      path: '/payment/result',
      query: { order_id: '42', out_trade_no: 'sub2_wxpay_42', resume_token: 'resume-42' },
    })
    expect(refreshUser).not.toHaveBeenCalled()
    expect(window.localStorage.getItem(PAYMENT_RECOVERY_USER_KEY)).toBe(recoverySnapshot)
    if (orderType === 'subscription') {
      expect(fetchActiveSubscriptions).toHaveBeenCalledWith(true)
    }
    wrapper.unmount()
  })

  it('does not restore the global recovery snapshot for the current user', async () => {
    getCheckoutInfo.mockResolvedValue(checkoutInfoFixture())
    window.localStorage.setItem(PAYMENT_RECOVERY_STORAGE_KEY, JSON.stringify({
      orderId: 888,
      amount: 66,
      qrCode: 'foreign-user-qr',
      expiresAt: '2099-01-01T00:10:00.000Z',
      paymentType: 'wxpay',
      payUrl: 'https://pay.example.com/foreign-user',
      outTradeNo: 'sub2_foreign_user_888',
      clientSecret: '',
      intentId: '',
      currency: '',
      countryCode: '',
      paymentEnv: '',
      payAmount: 66,
      orderType: 'balance',
      paymentMode: 'popup',
      resumeToken: '',
      createdAt: Date.now(),
    }))

    const wrapper = shallowMount(PaymentView, {
      global: {
        stubs: { ...purchaseControls,
          AppLayout: {
            template: '<div><slot /></div>',
          },
          PaymentStatusPanel: {
            template: '<button data-test="payment-status" />',
          },
          PaymentMethodSelector: {
            props: ['selected'],
            template: '<div data-test="method-selector">{{ selected }}</div>',
          },
          Teleport: true,
          Transition: false,
        },
      },
    })
    await flushPromises()
    await flushPromises()

    expect(wrapper.find('[data-test="payment-status"]').exists()).toBe(false)
  })
})

describe('PaymentView WeChat JSAPI flow', () => {
  beforeEach(() => {
    routeState.path = '/purchase'
    routeState.query = {
      wechat_resume: '1',
      wechat_resume_token: 'resume-token-123',
    }
    routerReplace.mockReset().mockResolvedValue(undefined)
    routerPush.mockReset().mockResolvedValue(undefined)
    routerResolve.mockClear()
    createOrder.mockReset()
    refreshUser.mockReset()
    fetchActiveSubscriptions.mockReset().mockResolvedValue(undefined)
    showError.mockReset()
    showInfo.mockReset()
    showWarning.mockReset()
    getCheckoutInfo.mockReset().mockResolvedValue(checkoutInfoFixture())
    bridgeInvoke.mockReset()
    window.localStorage.clear()
    ;(window as Window & { WeixinJSBridge?: { invoke: typeof bridgeInvoke } }).WeixinJSBridge = {
      invoke: bridgeInvoke,
    }
  })

  it('preserves order recovery while redirecting to /payment/result after JSAPI reports success', async () => {
    createOrder.mockResolvedValue(jsapiOrderFixture('resume-token-123'))
    bridgeInvoke.mockImplementation((_action, _payload, callback) => {
      callback({ err_msg: 'get_brand_wcpay_request:ok' })
    })

    shallowMount(PaymentView, {
      global: {
        stubs: { ...purchaseControls,
          Teleport: true,
          Transition: false,
        },
      },
    })
    await flushPromises()
    await flushPromises()

    expect(routerReplace).toHaveBeenCalledWith({ path: '/purchase', query: {} })
    expect(routerPush).toHaveBeenCalledWith({
      path: '/payment/result',
      query: {
        order_id: '123',
        out_trade_no: 'sub2_jsapi_123',
        resume_token: 'resume-token-123',
      },
    })
    expect(JSON.parse(window.localStorage.getItem(PAYMENT_RECOVERY_USER_KEY) || 'null')).toMatchObject({
      orderId: 123,
      resumeToken: 'resume-token-123',
    })
  })

  it('resets payment state when JSAPI reports cancellation', async () => {
    createOrder.mockResolvedValue(jsapiOrderFixture('resume-token-cancel'))
    bridgeInvoke.mockImplementation((_action, _payload, callback) => {
      callback({ err_msg: 'get_brand_wcpay_request:cancel' })
    })

    shallowMount(PaymentView, {
      global: {
        stubs: { ...purchaseControls,
          Teleport: true,
          Transition: false,
        },
      },
    })
    await flushPromises()
    await flushPromises()

    expect(showInfo).toHaveBeenCalledWith('payment.qr.cancelled')
    expect(routerPush).not.toHaveBeenCalled()
    expect(window.localStorage.getItem(PAYMENT_RECOVERY_USER_KEY)).toBeNull()
  })

  it('clears stale recovery state when JSAPI never becomes available', async () => {
    vi.useFakeTimers()
    createOrder.mockResolvedValue(jsapiOrderFixture('resume-token-missing-bridge'))
    ;(window as Window & { WeixinJSBridge?: { invoke: typeof bridgeInvoke } }).WeixinJSBridge = undefined

    const wrapper = shallowMount(PaymentView, {
      global: {
        stubs: { ...purchaseControls,
          Teleport: true,
          Transition: false,
        },
      },
    })

    await flushPromises()
    await vi.advanceTimersByTimeAsync(4000)
    await flushPromises()
    await flushPromises()

    expect(showError).toHaveBeenCalledWith(
      'payment.errors.wechatJsapiUnavailable payment.errors.wechatOpenInWeChatHint',
    )
    expect(routerPush).not.toHaveBeenCalled()
    expect(window.localStorage.getItem(PAYMENT_RECOVERY_USER_KEY)).toBeNull()
    expect(wrapper.html()).not.toContain('payment-status-panel-stub')
  })

  it('clears a stale recovery snapshot before handling wechat resume callback params', async () => {
    createOrder.mockRejectedValueOnce(new Error('resume failed'))
    window.localStorage.setItem(PAYMENT_RECOVERY_USER_KEY, JSON.stringify({
      orderId: 999,
      amount: 66,
      qrCode: 'stale-qr',
      expiresAt: '2099-01-01T00:10:00.000Z',
      paymentType: 'alipay',
      payUrl: 'https://pay.example.com/stale',
      outTradeNo: 'stale-out-trade-no',
      clientSecret: '',
      intentId: '',
      currency: '',
      countryCode: '',
      paymentEnv: '',
      payAmount: 66,
      orderType: 'balance',
      paymentMode: 'popup',
      resumeToken: '',
      createdAt: Date.UTC(2099, 0, 1, 0, 0, 0),
    }))

    shallowMount(PaymentView, {
      global: {
        stubs: { ...purchaseControls,
          Teleport: true,
          Transition: false,
        },
      },
    })
    await flushPromises()
    await flushPromises()

    expect(createOrder).toHaveBeenCalledWith(expect.objectContaining({
      wechat_resume_token: 'resume-token-123',
    }))
    expect(window.localStorage.getItem(PAYMENT_RECOVERY_USER_KEY)).toBeNull()
  })

  it('keeps subscription resume context for token-only WeChat callbacks', async () => {
    routeState.query = {
      wechat_resume: '1',
      wechat_resume_token: 'resume-subscription-7',
      payment_type: 'wxpay_direct',
      order_type: 'subscription',
      plan_id: '7',
    }
    getCheckoutInfo.mockResolvedValue(checkoutInfoWithPlansFixture())
    createOrder.mockResolvedValue(oauthOrderFixture())

    const originalLocation = window.location
    const locationState = {
      href: 'http://localhost/purchase',
      origin: 'http://localhost',
    }
    Object.defineProperty(window, 'location', {
      configurable: true,
      value: locationState,
    })

    shallowMount(PaymentView, {
      global: {
        stubs: { ...purchaseControls,
          Teleport: true,
          Transition: false,
        },
      },
    })
    await flushPromises()
    await flushPromises()

    expect(routerReplace).toHaveBeenCalledWith({ path: '/purchase', query: {} })
    expect(createOrder).toHaveBeenCalledWith(expect.objectContaining({
      payment_type: 'wxpay',
      order_type: 'subscription',
      plan_id: 7,
      wechat_resume_token: 'resume-subscription-7',
    }))
    expect(locationState.href).toContain('/api/v1/auth/oauth/wechat/payment/start?')
    expect(new URL(locationState.href, 'http://localhost').searchParams.get('redirect')).toBe(
      '/purchase?from=wechat&payment_type=wxpay&order_type=subscription&plan_id=7',
    )

    Object.defineProperty(window, 'location', {
      configurable: true,
      value: originalLocation,
    })
  })

  it('falls back to QR flow when mobile WeChat payment is unavailable', async () => {
    routeState.query = {
      wechat_resume: '1',
      wechat_resume_token: 'resume-token-h5',
      payment_type: 'wxpay_direct',
    }
    createOrder
      .mockRejectedValueOnce({ reason: 'WECHAT_H5_NOT_AUTHORIZED' })
      .mockResolvedValueOnce({
        order_id: 778,
        amount: 88,
        pay_amount: 88,
        fee_rate: 0,
        expires_at: '2099-01-01T00:10:00.000Z',
        payment_type: 'wxpay',
        qr_code: 'weixin://wxpay/bizpayurl?pr=fallback-native',
        out_trade_no: 'sub2_qr_778',
      })

    shallowMount(PaymentView, {
      global: {
        stubs: { ...purchaseControls,
          Teleport: true,
          Transition: false,
        },
      },
    })
    await flushPromises()
    await flushPromises()

    expect(createOrder).toHaveBeenNthCalledWith(1, expect.objectContaining({
      payment_type: 'wxpay',
      is_mobile: true,
      wechat_resume_token: 'resume-token-h5',
    }))
    expect(createOrder).toHaveBeenNthCalledWith(2, expect.objectContaining({
      payment_type: 'wxpay',
      is_mobile: false,
      payment_source: 'hosted_redirect',
    }))
    expect(showWarning).toHaveBeenCalledWith('payment.errors.mobilePaymentFallbackToQr')
    expect(showError).not.toHaveBeenCalled()
    expect(window.localStorage.getItem(PAYMENT_RECOVERY_USER_KEY)).toContain('weixin://wxpay/bizpayurl?pr=fallback-native')
  })
})

describe('PaymentView subscription feature flag', () => {
  afterEach(() => {
    appStoreState.setPublicSettings(undefined)
  })

  function tabLabels(wrapper: Awaited<ReturnType<typeof mountSubscriptionPlanList>>) {
    return wrapper
      .findAll('[role="radiogroup"] label')
      .map((button) => button.text())
      .filter((text) => text === 'payment.tabTopUp' || text === 'payment.tabSubscribe' || text === 'nav.redeem')
  }

  it('keeps the top-up / subscribe switcher when subscription_enabled is absent (opt-out default)', async () => {
    const wrapper = await mountSubscriptionPlanList(2)

    expect(tabLabels(wrapper)).toEqual(['payment.tabTopUp', 'payment.tabSubscribe', 'nav.redeem'])
    expect(wrapper.findAllComponents(SubscriptionPlanCard)).toHaveLength(2)
  })

  it('keeps top-up and redeem tabs when subscriptions are disabled', async () => {
    appStoreState.setPublicSettings({ subscription_enabled: false })
    const wrapper = await mountSubscriptionPlanList(2)

    expect(tabLabels(wrapper)).toEqual(['payment.tabTopUp', 'nav.redeem'])
    expect(wrapper.findAllComponents(SubscriptionPlanCard)).toHaveLength(0)
    expect(wrapper.text()).toContain('payment.rechargeAccount')
    wrapper.unmount()
  })

  it('keeps redemption available when subscription and balance recharge are disabled', async () => {
    appStoreState.setPublicSettings({ subscription_enabled: false })
    const wrapper = await mountSubscriptionConfirm({ checkout: { balance_disabled: true } })

    expect(tabLabels(wrapper)).toEqual([])
    expect(wrapper.findAllComponents(SubscriptionPlanCard)).toHaveLength(0)
    expect(wrapper.text()).not.toContain('payment.confirmSubscription')
    expect(wrapper.text()).not.toContain('payment.rechargeAccount')
    expect(wrapper.text()).toContain('nav.redeem')
    wrapper.unmount()
  })

  it('falls back from the subscribe tab to top-up when the flag flips off after mount', async () => {
    const wrapper = await mountSubscriptionPlanList(2)
    expect(wrapper.findAllComponents(SubscriptionPlanCard)).toHaveLength(2)

    appStoreState.setPublicSettings({ subscription_enabled: false })
    await flushPromises()

    expect(tabLabels(wrapper)).toEqual(['payment.tabTopUp', 'nav.redeem'])
    expect(wrapper.findAllComponents(SubscriptionPlanCard)).toHaveLength(0)
    expect(wrapper.text()).toContain('payment.rechargeAccount')
    wrapper.unmount()
  })

  it('enters the subscribe tab when a subscription-only site turns subscriptions back on', async () => {
    appStoreState.setPublicSettings({ subscription_enabled: false })
    const wrapper = await mountSubscriptionConfirm({ checkout: { balance_disabled: true } })
    expect(wrapper.text()).toContain('nav.redeem')

    appStoreState.setPublicSettings({ subscription_enabled: true })
    await flushPromises()

    expect(tabLabels(wrapper)).toEqual(['payment.tabSubscribe', 'nav.redeem'])
    expect(wrapper.text()).not.toContain('payment.rechargeAccount')
    expect(wrapper.findAllComponents(SubscriptionPlanCard).length).toBeGreaterThan(0)
    wrapper.unmount()
  })
})

it('uses the selected provider fee in the preview and binds the order to that provider', async () => {
  routeState.path = '/purchase'
  routeState.query = {}
  createOrder.mockReset().mockResolvedValue({ order_id: 123, amount: 100, pay_amount: 100, fee_rate: 0, qr_code: 'qr', expires_at: '2099-01-01T00:00:00Z' })
  const base = checkoutInfoFixture().data.methods.wxpay
  getCheckoutInfo.mockResolvedValue(checkoutInfoFixture({
    recharge_fee_rate: 10,
    balance_recharge_tiers: [{ amount: 100, multiplier: 1 }],
    payment_options: [
      { ...base, id: '1:alipay', provider_instance_id: 1, provider_name: 'Provider A', payment_type: 'alipay', fee_rate: 2 },
      { ...base, id: '2:alipay', provider_instance_id: 2, provider_name: 'Provider B', payment_type: 'alipay', fee_rate: 0 },
    ],
  }))
  const wrapper = shallowMount(PaymentView, { global: { stubs: { ...purchaseControls, AppLayout: { template: '<div><slot /></div>' }, Teleport: true, Transition: false } } })
  await flushPromises()
  wrapper.getComponent(AmountInput).vm.$emit('update:modelValue', 100)
  await flushPromises()
  const selector = wrapper.getComponent({ name: 'PaymentMethodSelector' })
  expect(selector.props('methods')).toEqual(expect.arrayContaining([
    expect.objectContaining({ id: '1:alipay', type: 'alipay', fee_rate: 2 }),
    expect.objectContaining({ id: '2:alipay', type: 'alipay', fee_rate: 0 }),
  ]))
  expect(wrapper.text()).toContain('2%')
  expect(wrapper.text()).toContain('102.00')
  selector.vm.$emit('select', '2:alipay')
  await flushPromises()
  expect(wrapper.text()).not.toContain('2%')
  await wrapper.get('[data-testid="confirm-purchase"]').trigger('click')
  await flushPromises()
  expect(createOrder).toHaveBeenCalledWith(expect.objectContaining({ amount: 100, payment_type: 'alipay', provider_instance_id: 2 }))
  wrapper.unmount()
})

it('uses each provider fee when showing subscription payment options', async () => {
  const wrapper = await mountSubscriptionConfirm({ checkout: { payment_options: [
    { ...checkoutInfoFixture().data.methods.wxpay, id: '1:wxpay', provider_instance_id: 1, provider_name: 'Provider A', payment_type: 'wxpay', fee_rate: 2 },
    { ...checkoutInfoFixture().data.methods.wxpay, id: '2:wxpay', provider_instance_id: 2, provider_name: 'Provider B', payment_type: 'wxpay', fee_rate: 0 },
  ] }, plan: { price: 100 } })
  const selector = wrapper.getComponent({ name: 'PaymentMethodSelector' })
  expect(wrapper.text()).toContain('102.00')
  selector.vm.$emit('select', '2:wxpay')
  await flushPromises()
  expect(wrapper.text()).not.toContain('2%')
  expect(wrapper.text()).toContain('100.00')
  wrapper.unmount()
})

it('requires another confirmation when the selected provider fee changes before checkout', async () => {
  routeState.path = '/purchase'
  routeState.query = {}
  createOrder.mockReset()
  showWarning.mockReset()
  const base = checkoutInfoFixture().data.methods.wxpay
  const option = { ...base, id: '1:alipay', provider_instance_id: 1, provider_name: 'Provider A', payment_type: 'alipay', fee_rate: 1 }
  const initial = checkoutInfoFixture({ payment_options: [option] })
  const refreshed = checkoutInfoFixture({ payment_options: [{ ...option, fee_rate: 2 }] })
  getCheckoutInfo.mockReset().mockResolvedValueOnce(initial).mockResolvedValue(refreshed)
  const wrapper = shallowMount(PaymentView, { global: { stubs: { ...purchaseControls, AppLayout: { template: '<div><slot /></div>' }, Teleport: true, Transition: false } } })
  await flushPromises()
  wrapper.getComponent(AmountInput).vm.$emit('update:modelValue', 100)
  await flushPromises()
  await wrapper.get('[data-testid="confirm-purchase"]').trigger('click')
  await flushPromises()
  expect(createOrder).not.toHaveBeenCalled()
  expect(showWarning).toHaveBeenCalledWith('payment.paymentOptionChanged')
  wrapper.unmount()
})
