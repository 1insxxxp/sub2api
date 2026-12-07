import { describe, expect, it } from 'vitest'

import { formatUpstreamAccountBalance } from '../upstreamAccountBalance'
import type { UpstreamAccountBalanceSnapshot } from '@/types'

const t = (key: string) => key
const snapshot = (overrides: Partial<UpstreamAccountBalanceSnapshot>): UpstreamAccountBalanceSnapshot => ({
  status: 'ok',
  fetched_at: '2026-12-07T00:00:00Z',
  ...overrides
})

describe('formatUpstreamAccountBalance', () => {
  it('distinguishes missing, unsupported, and failed values from a zero balance', () => {
    expect(formatUpstreamAccountBalance(undefined, t)).toBe('admin.accounts.upstreamBalance.notQueried')
    expect(formatUpstreamAccountBalance(snapshot({ status: 'unsupported' }), t)).toBe('admin.accounts.upstreamBalance.unsupported')
    expect(formatUpstreamAccountBalance(snapshot({ status: 'failed' }), t)).toBe('admin.accounts.upstreamBalance.failed')
  })

  it('formats confirmed zero and known currencies without changing the amount', () => {
    expect(formatUpstreamAccountBalance(snapshot({ balance: 0, unit: 'USD' }), t)).toBe('$0')
    expect(formatUpstreamAccountBalance(snapshot({ balance: 12.5, unit: 'CNY' }), t)).toBe('¥12.5')
  })

  it('preserves small non-zero balances', () => {
    expect(formatUpstreamAccountBalance(snapshot({ balance: 0.00004, unit: 'USD' }), t)).toBe('$0.00004')
  })

  it('shows a diagnosed failure and labels raw key quota units', () => {
    expect(formatUpstreamAccountBalance(snapshot({ status: 'failed', error: '密钥所属的上游分组已删除' }), t)).toBe('密钥所属的上游分组已删除')
    expect(formatUpstreamAccountBalance(snapshot({ balance: 735, unit: 'quota_units' }), t)).toBe('735 admin.accounts.upstreamBalance.rawQuotaUnit')
  })

  it('does not label NewAPI quota units as dollars', () => {
    expect(formatUpstreamAccountBalance(snapshot({ balance: 3.25, unit: 'upstream_credit' }), t))
      .toBe('admin.accounts.upstreamBalance.upstreamCredit: 3.25')
  })

  it('handles unlimited and invalid numeric values explicitly', () => {
    expect(formatUpstreamAccountBalance(snapshot({ unlimited: true }), t)).toBe('admin.accounts.upstreamBalance.unlimited')
    expect(formatUpstreamAccountBalance(snapshot({ balance: Number.NaN }), t)).toBe('admin.accounts.upstreamBalance.failed')
  })
})
