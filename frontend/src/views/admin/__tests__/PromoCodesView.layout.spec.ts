import { readFileSync } from 'node:fs'
import { dirname, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'

import { describe, expect, it } from 'vitest'

const currentDir = dirname(fileURLToPath(import.meta.url))
const source = readFileSync(resolve(currentDir, '../PromoCodesView.vue'), 'utf8')

describe('PromoCodesView Passion surfaces', () => {
  it('uses the shared dialog and form controls for every promo-code workflow', () => {
    expect(source).toContain('<PDialog')
    expect(source).toContain('<PFormField')
    expect(source).toContain('<PNumberInput')
    expect(source).toContain('<PTextarea')
    expect(source).toContain('<PEmptyState')
    expect(source).not.toContain('BaseDialog')
    expect(source).not.toContain('class="input"')
    expect(source).not.toContain('class="input-label"')
    expect(source.match(/<PNumberInput[^>]*:precision="2"[^>]*required/g)).toHaveLength(2)
    expect(source.match(/<PNumberInput[^>]*:precision="0"/g)).toHaveLength(2)
  })

  it('keeps compact row actions and readable usage records on narrow screens', () => {
    expect(source).toContain('class="promo-row-actions"')
    expect(source).toContain('class="promo-usage-row"')
    expect(source).toContain('@media (max-width: 640px)')
    expect(source).toContain('overflow-wrap: anywhere')
  })
})
