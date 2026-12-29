import { readFileSync } from 'node:fs'
import { dirname, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'

import { describe, expect, it } from 'vitest'

const currentDir = dirname(fileURLToPath(import.meta.url))
const redeemViewSource = readFileSync(resolve(currentDir, '../RedeemView.vue'), 'utf8')

describe('RedeemView visual layout', () => {
  it('uses the shared controls and a labelled form with an accessible guide', () => {
    expect(redeemViewSource).toContain("from '@/components/passion'")
    expect(redeemViewSource).toContain('<PStat')
    expect(redeemViewSource).toContain('<PFormField')
    expect(redeemViewSource).toContain('class="redeem-command-panel"')
    expect(redeemViewSource).toContain('class="redeem-command-layout"')
    expect(redeemViewSource).toContain('class="redeem-ledger"')
    expect(redeemViewSource).toContain(':aria-describedby="describedBy"')
    expect(redeemViewSource).toContain('<PDialog')
    expect(redeemViewSource).not.toContain('brand-surface')
  })

  it('uses theme tokens, provides a retry state and keeps the responsive activity readable', () => {
    expect(redeemViewSource).toContain('<PErrorState')
    expect(redeemViewSource).toContain('<PEmptyState')
    expect(redeemViewSource).toContain('overflow-wrap: anywhere')
    expect(redeemViewSource).toContain('var(--p-color-border-subtle)')
    expect(redeemViewSource).toContain('@media (max-width: 639px)')
    expect(redeemViewSource).toContain('@media (max-width: 900px)')
    expect(redeemViewSource).not.toMatch(/!important|rgba?\(|linear-gradient/)
  })

  it('uses a full-width command area and ledger without reserving space for the fixed support toolbar', () => {
    expect(redeemViewSource).toMatch(/\.redeem-shell\s*\{[^}]*grid-template-columns:\s*minmax\(0,\s*1fr\)/s)
    expect(redeemViewSource).toContain('grid-template-columns: minmax(0, 1.82fr) minmax(0, 1fr)')
    expect(redeemViewSource).toContain('class="redeem-ledger"')
    expect(redeemViewSource).not.toContain('padding-inline-end: 32px')
    expect(redeemViewSource).not.toContain('padding-inline-end: 52px')
    expect(redeemViewSource).not.toContain('redeem-activity-column')
  })
})
