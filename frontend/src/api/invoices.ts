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
export interface Invoice {
  id: number
  user_id: number
  order_ids: number[]
  title: string
  taxpayer_id: string
  invoice_amount: number
  currency: string
  balance_deduction: number
  status: 'pending' | ReviewResult
  admin_note: string
  created_at: string
}

export const invoices = {
  orders: () => apiClient.get<BillableOrder[]>('/invoices/orders'),
  list: () => apiClient.get<Invoice[]>('/invoices'),
  create: (order_ids: number[], title: string, taxpayer_id: string) =>
    apiClient.post<Invoice>('/invoices', { order_ids, title, taxpayer_id }),
  queue: (status: string) => apiClient.get<Invoice[]>('/admin/invoices', { params: { status } }),
  review: (id: number, status: ReviewResult, note: string) =>
    apiClient.post<Invoice>(`/admin/invoices/${id}/review`, { status, note })
}

export function invoiceQuote(orders: BillableOrder[]) {
  const cents = (value: number) => Math.round(value * 100)
  const paid = orders.reduce((sum, o) => sum + cents(o.paid_amount), 0)
  const principal = orders.reduce((sum, o) => sum + cents(o.credited_amount) - cents(o.bonus_amount), 0)
  return { amount: paid / 100, currency: orders[0]?.currency || 'CNY', fee: paid * 5 / 10000, debit: Math.round(principal * 5) / 10000 }
}

export function money(amount: number, currency = 'USD') {
  return new Intl.NumberFormat('en-US', { style: 'currency', currency, currencyDisplay: 'narrowSymbol', minimumFractionDigits: 2, maximumFractionDigits: 4 }).format(amount)
}
