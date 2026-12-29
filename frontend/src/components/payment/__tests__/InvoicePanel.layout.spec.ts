import { readFileSync } from 'node:fs'
import { resolve } from 'node:path'
import { describe, expect, it } from 'vitest'

const source = readFileSync(resolve(process.cwd(), 'src/components/payment/InvoicePanel.vue'), 'utf8')

describe('InvoicePanel layout', () => {
  it('keeps invoice metadata out of Tailwind positioning utility classes', () => {
    expect(source).toContain('class="invoice-meta"')
    expect(source).not.toMatch(/class="[^"]*\bfixed\b/)
    expect(source).toMatch(/\.invoice-meta\s*\{/)
  })

  it('collects a recipient email and explains the delivery window', () => {
    expect(source).toContain('recipient_email')
    expect(source).toContain('billing.processingWindow')
  })

  it('uses Passion record surfaces for administrator review entries', () => {
    expect(source).toContain('PRecordCard')
  })
})
