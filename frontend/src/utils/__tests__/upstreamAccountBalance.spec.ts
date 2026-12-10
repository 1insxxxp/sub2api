import { describe, expect, it } from 'vitest'

import { formatUpstreamAccountBalance } from '../upstreamAccountBalance'
import type { UpstreamAccountBalanceSnapshot } from '@/types'

const t = (key: string) => key
const snapshot = (overrides: Partial<UpstreamAccountBalanceSnapshot>): UpstreamAccountBalanceSnapshot => ({
  status: 'ok',
  scope: 'wallet',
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

  it('displays New API yuan balances to the nearest cent like the upstream wallet', () => {
    const wallet = { unit: 'CNY', source: 'newapi_wallet' }
    expect(formatUpstreamAccountBalance(snapshot({ ...wallet, balance: 142.865786 }), t, 'en-US')).toBe('¥142.87')
    expect(formatUpstreamAccountBalance(snapshot({ ...wallet, balance: 0 }), t, 'en-US')).toBe('¥0.00')
  })

  it('does not display legacy unconverted New API quota units as a wallet balance', () => {
    expect(formatUpstreamAccountBalance(snapshot({ source: 'newapi_wallet', unit: 'quota_units', balance: 33078670 }), t))
      .toBe('admin.accounts.upstreamBalance.unsupported')
  })

  it('shows a diagnosed failure and hides legacy quota snapshots', () => {
    expect(formatUpstreamAccountBalance(snapshot({ status: 'failed', error: '密钥所属的上游分组已删除' }), t)).toBe('密钥所属的上游分组已删除')
    for (const scope of ['key', 'subscription', undefined] as const) {
      expect(formatUpstreamAccountBalance(snapshot({ scope, balance: 735 }), t)).toBe('admin.accounts.upstreamBalance.notQueried')
    }
  })

  it('does not display unlimited as a wallet amount', () => {
    expect(formatUpstreamAccountBalance(snapshot({ unlimited: true }), t)).toBe('admin.accounts.upstreamBalance.failed')
    expect(formatUpstreamAccountBalance(snapshot({ balance: Number.NaN }), t)).toBe('admin.accounts.upstreamBalance.failed')
  })
})
