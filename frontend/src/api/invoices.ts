import apiClient from './client'

export interface BillableOrder {
  id: number
  paid_amount: number
  credited_amount: number
  bonus_amount: number
  currency: string
  created_at: string
}

export type ReviewResult = 'issued' | 'rejected'
export const INVOICE_FEE_PERCENT = 6

export interface Invoice {
  id: number
  user_id: number
  order_ids: number[]
  title: string
  taxpayer_id: string
  recipient_email: string
  invoice_amount: number
  fee_amount: number
  currency: string
  balance_deduction: number
  status: 'pending' | ReviewResult
  admin_note: string
  created_at: string
}

export const invoices = {
  orders: () => apiClient.get<BillableOrder[]>('/invoices/orders'),
  list: () => apiClient.get<Invoice[]>('/invoices'),
  create: (order_ids: number[], title: string, taxpayer_id: string, recipient_email: string) =>
    apiClient.post<Invoice>('/invoices', { order_ids, title, taxpayer_id, recipient_email }),
  queue: (status: string) => apiClient.get<Invoice[]>('/admin/invoices', { params: { status } }),
  review: (id: number, status: ReviewResult, note: string) =>
    apiClient.post<Invoice>(`/admin/invoices/${id}/review`, { status, note })
}

export function invoiceQuote(orders: BillableOrder[]) {
  const cents = (value: number) => Math.round(value * 100)
  const paidCents = orders.reduce((sum, o) => sum + cents(o.paid_amount), 0)
  const principalCents = orders.reduce((sum, o) => sum + cents(o.credited_amount) - cents(o.bonus_amount), 0)
  const debit = Math.round(principalCents * INVOICE_FEE_PERCENT) / 10000
  const feeCents = Math.round(debit * 20)
  return {
    amount: (paidCents + feeCents) / 100,
    baseAmount: paidCents / 100,
    currency: orders[0]?.currency || 'CNY',
    fee: feeCents / 100,
    debit,
  }
}

export function money(amount: number, currency = 'USD') {
  return new Intl.NumberFormat('en-US', { style: 'currency', currency, currencyDisplay: 'narrowSymbol', minimumFractionDigits: 2, maximumFractionDigits: 4 }).format(amount)
}
