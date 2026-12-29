import { readFileSync } from 'node:fs'
import { dirname, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'

import { describe, expect, it } from 'vitest'

const currentDir = dirname(fileURLToPath(import.meta.url))
const paymentViewSource = readFileSync(resolve(currentDir, '../PaymentView.vue'), 'utf8')
const balanceTransferSource = readFileSync(resolve(currentDir, '../BalanceTransferView.vue'), 'utf8')

describe('user purchase layout', () => {
  it('does not reserve mobile or tablet width for the floating support toolbar', () => {
    expect(paymentViewSource).not.toContain('padding-inline-end: 32px')
    expect(paymentViewSource).not.toContain('padding-inline-end: 52px')
    expect(paymentViewSource).not.toContain('width: calc(100% - 16px)')
    expect(balanceTransferSource).not.toContain('padding-inline-end: 32px')
    expect(balanceTransferSource).not.toContain('padding-inline-end: 52px')
  })

  it('keeps both pages scoped to the shared user workspace shell', () => {
    expect(paymentViewSource).toContain('class="passion-ui user-workspace purchase-page purchase"')
    expect(balanceTransferSource).toContain('class="passion-ui user-workspace balance-transfer-page"')
  })
})
