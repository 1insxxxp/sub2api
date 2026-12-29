import { readFileSync } from 'node:fs'
import { resolve } from 'node:path'
import { describe, expect, it } from 'vitest'

const source = readFileSync(resolve(process.cwd(), 'src/views/admin/orders/InvoiceReviewView.vue'), 'utf8')

describe('invoice review workspace layout', () => {
  it('uses the standard admin page header and table page layout', () => {
    expect(source).toContain('<PPageHeader')
    expect(source).toContain('usePassionAppearance')
    expect(source).toContain('billing.adminDescription')
  })
})
