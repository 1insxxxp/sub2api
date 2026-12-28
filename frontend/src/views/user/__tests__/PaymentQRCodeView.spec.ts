import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'

const routeState = vi.hoisted(() => ({ query: {} as Record<string, unknown> }))
const routerPush = vi.hoisted(() => vi.fn())
const pollOrderStatus = vi.hoisted(() => vi.fn())
const cancelOrder = vi.hoisted(() => vi.fn())
const verifyOrder = vi.hoisted(() => vi.fn())
const showError = vi.hoisted(() => vi.fn())

vi.mock('vue-router', async () => {
  const actual = await vi.importActual<typeof import('vue-router')>('vue-router')
  return {
    ...actual,
    useRoute: () => routeState,
    useRouter: () => ({ push: routerPush }),
  }
})

vi.mock('vue-i18n', async () => {
  const actual = await vi.importActual<typeof import('vue-i18n')>('vue-i18n')
  return {
    ...actual,
    useI18n: () => ({ t: (key: string) => key }),
  }
})

vi.mock('@/stores/payment', () => ({
  usePaymentStore: () => ({ pollOrderStatus }),
}))

vi.mock('@/api/payment', () => ({
  paymentAPI: { cancelOrder, verifyOrder },
}))

vi.mock('@/stores', () => ({
  useAppStore: () => ({ showError }),
}))

import PaymentQRCodeView from '../PaymentQRCodeView.vue'

describe('PaymentQRCodeView', () => {
  it('keeps a single cancel action pending, with an accessible external payment link', async () => {
    routeState.query = { order_id: '42', pay_url: 'https://pay.example.invalid/checkout' }
    let finish!: () => void
    cancelOrder.mockReturnValueOnce(new Promise<void>(resolve => { finish = resolve }))
    const wrapper = mount(PaymentQRCodeView, {
      global: { stubs: { AppLayout: { template: '<div><slot /></div>' } } },
    })
    await flushPromises()
    expect(wrapper.find('.qr-payment-card').exists()).toBe(true)
    expect(wrapper.find('.qr-payment-heading').text()).toContain('payment.qr.payInNewWindow')
    expect(wrapper.find('.qr-payment-link-area').exists()).toBe(true)
    expect(wrapper.find('.qr-payment-badge').text()).toContain('payment.status.pending')
    expect(wrapper.get('a').attributes('rel')).toContain('noopener')
    expect(wrapper.get('[role="timer"]').text()).toMatch(/\d{2}:\d{2}/)
    const cancel = wrapper.get('button')
    await cancel.trigger('click')
    expect(cancel.attributes('disabled')).toBeDefined()
    await cancel.trigger('click')
    expect(cancelOrder).toHaveBeenCalledTimes(1)
    finish()
    await flushPromises()
    expect(routerPush).toHaveBeenCalledWith('/purchase')
    wrapper.unmount()
  })

  beforeEach(() => {
    vi.useFakeTimers()
    routeState.query = {}
    routerPush.mockReset()
    pollOrderStatus.mockReset()
    cancelOrder.mockReset()
    verifyOrder.mockReset()
    showError.mockReset()
  })

  afterEach(() => {
    vi.useRealTimers()
  })

  it('keeps checking after expiry and redirects when a late payment completes', async () => {
    routeState.query = {
      order_id: '42',
      expires_at: new Date(Date.now() + 1000).toISOString(),
    }
    pollOrderStatus
      .mockResolvedValueOnce({ status: 'EXPIRED' })
      .mockResolvedValueOnce({ status: 'COMPLETED' })

    const wrapper = mount(PaymentQRCodeView, {
      global: {
        stubs: {
          AppLayout: { template: '<div><slot /></div>' },
        },
      },
    })

    await flushPromises()
    await vi.advanceTimersByTimeAsync(13_000)
    await flushPromises()

    expect(pollOrderStatus).toHaveBeenCalledTimes(2)
    expect(routerPush).toHaveBeenCalledWith({
      path: '/payment/result',
      query: { order_id: '42', status: 'success' },
    })
    expect(wrapper.text()).not.toContain('payment.qr.expired')
    wrapper.unmount()
  })

  it('keeps the expired order message and recovery actions inside the checkout panel', async () => {
    routeState.query = { expires_at: '2020-01-01T00:00:00Z' }
    const wrapper = mount(PaymentQRCodeView, {
      global: { stubs: { AppLayout: { template: '<div><slot /></div>' } } },
    })
    await flushPromises()
    expect(wrapper.find('.qr-payment-card').exists()).toBe(true)
    expect(wrapper.find('.p-alert').text()).toContain('payment.qr.expiredDesc')
    expect(wrapper.findAll('.qr-payment-actions button')).toHaveLength(2)
    wrapper.unmount()
  })

  it.each(['PENDING', 'EXPIRED'])('actively confirms a %s order when the callback is delayed', async (status) => {
    routeState.query = {
      order_id: '42',
      payment_type: 'wxpay',
      expires_at: new Date(Date.now() + (status === 'EXPIRED' ? -1000 : 60_000)).toISOString(),
    }
    pollOrderStatus.mockResolvedValue({ id: 42, status, payment_type: 'wxpay', out_trade_no: 'sub2_qr_42' })
    verifyOrder.mockResolvedValue({ data: { id: 42, status: 'COMPLETED' } })
    const wrapper = mount(PaymentQRCodeView, {
      global: { stubs: { AppLayout: { template: '<div><slot /></div>' } } },
    })
    await vi.advanceTimersByTimeAsync(10_000)
    await flushPromises()
    expect(verifyOrder).toHaveBeenCalledWith('sub2_qr_42')
    expect(routerPush).toHaveBeenCalledWith({
      path: '/payment/result', query: { order_id: '42', status: 'success' },
    })
    wrapper.unmount()
  })

  it('redirects RECHARGING orders and stops polling', async () => {
    routeState.query = { order_id: '42' }
    pollOrderStatus.mockResolvedValue({ id: 42, status: 'RECHARGING' })
    const wrapper = mount(PaymentQRCodeView, {
      global: { stubs: { AppLayout: { template: '<div><slot /></div>' } } },
    })
    await vi.advanceTimersByTimeAsync(30_000)
    expect(routerPush).toHaveBeenCalledTimes(1)
    expect(pollOrderStatus).toHaveBeenCalledTimes(1)
    wrapper.unmount()
  })
})
