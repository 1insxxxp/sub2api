import { readFileSync } from 'node:fs'
import { resolve } from 'node:path'
import { describe, expect, it } from 'vitest'

const source = readFileSync(resolve(process.cwd(), 'src/components/payment/InvoicePanel.vue'), 'utf8')
const zhSource = readFileSync(resolve(process.cwd(), 'src/i18n/locales/zh/common.ts'), 'utf8')
const enSource = readFileSync(resolve(process.cwd(), 'src/i18n/locales/en/common.ts'), 'utf8')

describe('InvoicePanel layout', () => {
  it('keeps invoice metadata out of Tailwind positioning utility classes', () => {
    expect(source).toContain('class="invoice-meta"')
    expect(source).not.toMatch(/class="[^"]*\bfixed\b/)
    expect(source).toMatch(/\.invoice-meta\s*\{/)
  })

  it('collects a recipient email and explains the delivery window', () => {
    expect(source).toContain('recipient_email')
    expect(source).toContain('billing.processingWindow')
    expect(source.match(/class="invoice-processing-alert"/g)).toHaveLength(2)
    expect(source.match(/tone="neutral"/g)).toHaveLength(2)
    expect(source).toContain('var(--p-color-surface-muted)')
    expect(source).toContain('var(--p-color-border-subtle)')
    expect(source).toContain('var(--p-color-text-secondary)')
    expect(source).toContain('INVOICE_FEE_PERCENT')
    expect(source).toContain('invoiceFeePercent')
    expect(zhSource).toContain('申请审核通过后，我们会在 7 个工作日内完成开票，并发送至收件邮箱')
    expect(zhSource).not.toContain('申请审核通过后，我们会在 3 个工作日内完成开票')
    expect(enSource).toContain('within 7 business days')
    expect(enSource).not.toContain('within 3 business days')
  })

  it('uses Passion record surfaces for administrator review entries', () => {
    expect(source).toContain('PRecordCard')
  })
})
