import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { PaymentOrder } from '@/types/payment'
import { createPaymentOrderRecovery } from '../paymentOrderRecovery'
import { PAYMENT_RECOVERY_GRACE_PERIOD_MS } from '../paymentFlow'

const verifyOrder = vi.hoisted(() => vi.fn())
vi.mock('@/api/payment', () => ({ paymentAPI: { verifyOrder } }))

function order(overrides: Partial<PaymentOrder> = {}): PaymentOrder {
  return {
    id: 42, user_id: 9, amount: 80, pay_amount: 80, fee_rate: 0,
    payment_type: 'wxpay', status: 'PENDING', out_trade_no: 'sub2_recovery_42',
    order_type: 'balance', created_at: new Date().toISOString(),
    expires_at: new Date(Date.now() + 60_000).toISOString(), refund_amount: 0,
    ...overrides,
  }
}

describe('payment order recovery', () => {
  beforeEach(() => {
    vi.useFakeTimers()
    verifyOrder.mockReset().mockResolvedValue({ data: order() })
  })
  afterEach(() => vi.useRealTimers())

  it('limits active verification to once per 15 seconds', async () => {
    const recover = createPaymentOrderRecovery(Date.now() + 600_000)
    const pending = order()
    await recover(pending)
    await recover(pending)
    await vi.advanceTimersByTimeAsync(14_999)
    await recover(pending)
    expect(verifyOrder).toHaveBeenCalledTimes(1)
    await vi.advanceTimersByTimeAsync(1)
    await recover(pending)
    expect(verifyOrder).toHaveBeenCalledTimes(2)
  })

  it('backs off to one minute after six attempts without permanently giving up', async () => {
    const recover = createPaymentOrderRecovery(Date.now() + 600_000)
    const pending = order()
    for (let attempt = 0; attempt < 6; attempt++) {
      await recover(pending)
      await vi.advanceTimersByTimeAsync(15_000)
    }
    await recover(pending)
    expect(verifyOrder).toHaveBeenCalledTimes(6)
    await vi.advanceTimersByTimeAsync(45_000)
    await recover(pending)
    expect(verifyOrder).toHaveBeenCalledTimes(7)
  })

  it.each(['alipay', 'alipay_direct', 'wxpay', 'wxpay_direct'])('recovers expired %s orders within the grace period', async (payment_type) => {
    const recover = createPaymentOrderRecovery(Date.now() - 1000)
    const completed = order({ status: 'COMPLETED', payment_type })
    verifyOrder.mockResolvedValue({ data: completed })
    expect(await recover(order({ status: 'EXPIRED', payment_type }))).toBe(completed)
  })

  it.each(['COMPLETED', 'PAID', 'RECHARGING', 'CANCELLED', 'FAILED'])('does not query upstream for %s orders', async (status) => {
    const recover = createPaymentOrderRecovery(Date.now() + 600_000)
    const stored = order({ status })
    expect(await recover(stored)).toBe(stored)
    expect(verifyOrder).not.toHaveBeenCalled()
  })

  it('stops upstream checks after the recovery deadline', async () => {
    const recover = createPaymentOrderRecovery(Date.now() - PAYMENT_RECOVERY_GRACE_PERIOD_MS - 1)
    await recover(order({ status: 'EXPIRED' }))
    expect(verifyOrder).not.toHaveBeenCalled()
  })

  it('skips missing order numbers and unrelated payment providers', async () => {
    const recover = createPaymentOrderRecovery(Date.now() + 60_000)
    await recover(order({ out_trade_no: '' }))
    await recover(order({ payment_type: 'stripe' }))
    expect(verifyOrder).not.toHaveBeenCalled()
  })

  it('keeps polling the stored order after an upstream error', async () => {
    const recover = createPaymentOrderRecovery(Date.now() + 60_000)
    const pending = order()
    verifyOrder.mockRejectedValue(new Error('HTTP 522'))
    expect(await recover(pending)).toBe(pending)
    await vi.advanceTimersByTimeAsync(15_000)
    verifyOrder.mockResolvedValue({ data: order({ status: 'COMPLETED' }) })
    expect((await recover(pending)).status).toBe('COMPLETED')
  })

  it('does not overlap slow requests even when the retry interval has elapsed', async () => {
    const recover = createPaymentOrderRecovery(Date.now() + 600_000)
    const pending = order()
    let resolveVerify!: (value: unknown) => void
    verifyOrder.mockImplementation(() => new Promise(resolve => { resolveVerify = resolve }))
    const first = recover(pending)
    await vi.advanceTimersByTimeAsync(60_000)
    expect(await recover(pending)).toBe(pending)
    expect(verifyOrder).toHaveBeenCalledTimes(1)
    resolveVerify({ data: pending })
    await first
  })
})
