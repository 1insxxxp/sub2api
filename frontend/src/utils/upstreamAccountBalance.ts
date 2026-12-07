import type { UpstreamAccountBalanceSnapshot } from '@/types'

type Translate = (key: string) => string

export function formatUpstreamAccountBalance(
  snapshot: UpstreamAccountBalanceSnapshot | null | undefined,
  t: Translate,
  locale?: string
): string {
  if (!snapshot) return t('admin.accounts.upstreamBalance.notQueried')
  if (snapshot.status === 'unsupported') return t('admin.accounts.upstreamBalance.unsupported')
  if (snapshot.status !== 'ok') return snapshot.error || t('admin.accounts.upstreamBalance.failed')
  if (snapshot.unlimited) return t('admin.accounts.upstreamBalance.unlimited')
  if (typeof snapshot.balance !== 'number' || !Number.isFinite(snapshot.balance)) {
    return t('admin.accounts.upstreamBalance.failed')
  }

  const amount = snapshot.balance.toLocaleString(locale, Math.abs(snapshot.balance) > 0 && Math.abs(snapshot.balance) < 1e-8
    ? { notation: 'scientific', maximumSignificantDigits: 3 }
    : { maximumFractionDigits: 8 })
  switch ((snapshot.unit || '').toLowerCase()) {
    case 'usd': return `$${amount}`
    case 'cny':
    case 'rmb': return `¥${amount}`
    case 'tokens': return `${amount} tokens`
    case 'quota_units': return `${amount} ${t('admin.accounts.upstreamBalance.rawQuotaUnit')}`
    default: return `${t('admin.accounts.upstreamBalance.upstreamCredit')}: ${amount}`
  }
}
