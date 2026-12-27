import { readFileSync } from 'node:fs'
import { dirname, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'
import { describe, expect, it } from 'vitest'

const source = readFileSync(resolve(dirname(fileURLToPath(import.meta.url)), '../RedeemView.vue'), 'utf8')

describe('admin redeem-code presentation', () => {
  it('uses shared form dialogs for generation, batch changes and results', () => {
    expect(source.match(/<PDialog\b/g)).toHaveLength(3)
    expect(source).toContain('<PFormField')
    expect(source).toContain('<PNumberInput')
    expect(source).toContain('<PCheckbox')
    expect(source).toContain('<PSegmentedControl')
    expect(source).not.toContain('<Teleport')
    expect(source).not.toContain('brand-floating')
    expect(source).not.toContain('class="input"')
    expect(source).not.toContain('border-blue-')
  })

  it('keeps copy and destructive commands accessible and long codes responsive', () => {
    expect(source).toContain(':icon="copiedCode === value ? \'check\' : \'copy\'"')
    expect(source).toContain('icon="trash"')
    expect(source).toContain('overflow-wrap: anywhere')
    expect(source).toContain('class="redeem-selection"')
    expect(source).not.toContain('<svg')
    expect(source).toContain('form="generate-redeem-codes"')
    expect(source).toContain('form="batch-update-redeem-codes"')
  })
})
