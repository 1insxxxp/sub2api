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
  if (snapshot.scope !== 'wallet') return t('admin.accounts.upstreamBalance.notQueried')
  if (snapshot.unlimited || typeof snapshot.balance !== 'number' || !Number.isFinite(snapshot.balance)) {
    return t('admin.accounts.upstreamBalance.failed')
  }

  const unit = (snapshot.unit || '').toLowerCase()
  if (snapshot.source === 'newapi_wallet' && unit !== 'usd' && unit !== 'cny') {
    return t('admin.accounts.upstreamBalance.unsupported')
  }
  if (snapshot.source === 'newapi_wallet' && unit === 'cny') {
    return `¥${snapshot.balance.toLocaleString(locale, { minimumFractionDigits: 2, maximumFractionDigits: 2 })}`
  }

  const amount = snapshot.balance.toLocaleString(locale, Math.abs(snapshot.balance) > 0 && Math.abs(snapshot.balance) < 1e-8
    ? { notation: 'scientific', maximumSignificantDigits: 3 }
    : { maximumFractionDigits: 8 })
  switch (unit) {
    case 'usd': return `$${amount}`
    case 'cny':
    case 'rmb': return `¥${amount}`
    case 'tokens': return `${amount} tokens`
    default: return `${t('admin.accounts.upstreamBalance.upstreamCredit')}: ${amount}`
  }
}
