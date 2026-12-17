import { paymentAPI } from '@/api/payment'
import type { PaymentOrder } from '@/types/payment'
import { PAYMENT_RECOVERY_GRACE_PERIOD_MS } from './paymentFlow'
import { isBuiltInAlipayMethod, isBuiltInWxpayMethod } from './providerConfig'

// Retry quickly at first, then back off while the payment or recovery window is open.
export function createPaymentOrderRecovery(expiresAtMs: number) {
  let attempts = 0
  let lastVerifyAt = Number.NEGATIVE_INFINITY
  let inFlight = false

  return async (order: PaymentOrder): Promise<PaymentOrder> => {
    const status = String(order.status || '').trim().toUpperCase()
    const outTradeNo = String(order.out_trade_no || '').trim()
    const now = Date.now()
    const retryInterval = attempts < 6 ? 15_000 : 60_000
    if (
      inFlight || !outTradeNo || !Number.isFinite(expiresAtMs)
      || now > expiresAtMs + PAYMENT_RECOVERY_GRACE_PERIOD_MS
      || (status !== 'PENDING' && status !== 'EXPIRED')
      || (!isBuiltInAlipayMethod(order.payment_type) && !isBuiltInWxpayMethod(order.payment_type))
      || now - lastVerifyAt < retryInterval
    ) return order

    lastVerifyAt = now
    attempts += 1
    inFlight = true
    try {
      const result = await paymentAPI.verifyOrder(outTradeNo)
      return result.data ?? order
    } catch {
      return order
    } finally {
      inFlight = false
    }
  }
}
