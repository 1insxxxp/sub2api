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
    expect(redeemViewSource).toContain(':aria-describedby="describedBy"')
    expect(redeemViewSource).toContain('<PDialog')
    expect(redeemViewSource).not.toContain('brand-surface')
  })

  it('uses theme tokens, provides a retry state and keeps the scrollable activity readable', () => {
    expect(redeemViewSource).toContain('<PErrorState')
    expect(redeemViewSource).toContain('<PEmptyState')
    expect(redeemViewSource).toContain('overflow-wrap: anywhere')
    expect(redeemViewSource).toContain('var(--p-color-border-subtle)')
    expect(redeemViewSource).not.toMatch(/!important|rgba?\(|linear-gradient/)
  })
})
