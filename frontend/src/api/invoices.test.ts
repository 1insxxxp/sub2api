import { describe, expect, it } from 'vitest'
import { invoiceQuote, type BillableOrder } from './invoices'

describe('invoiceQuote', () => {
  it('adds the RMB-equivalent fee to the invoice total', () => {
    const orders: BillableOrder[] = [{
      id: 1,
      paid_amount: 20,
      credited_amount: 100,
      bonus_amount: 0,
      currency: 'CNY',
      created_at: '2026-12-01T00:00:00Z',
    }]

    expect(invoiceQuote(orders)).toEqual({
      amount: 21.2,
      baseAmount: 20,
      currency: 'CNY',
      fee: 1.2,
      debit: 6,
    })
  })

  it('does not charge a fee on bonus credits', () => {
    const orders: BillableOrder[] = [{
      id: 2,
      paid_amount: 20,
      credited_amount: 120,
      bonus_amount: 20,
      currency: 'CNY',
      created_at: '2026-12-01T00:00:00Z',
    }]

    expect(invoiceQuote(orders)).toMatchObject({ amount: 21.2, baseAmount: 20, fee: 1.2, debit: 6 })
  })
})
