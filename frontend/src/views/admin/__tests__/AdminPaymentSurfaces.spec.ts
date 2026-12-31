import { readFileSync } from 'node:fs'
import { dirname, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'

import { describe, expect, it } from 'vitest'

const currentDir = dirname(fileURLToPath(import.meta.url))

const paymentSurfaceFiles = [
  '../SubscriptionsView.vue',
  '../orders/PlanEditDialog.vue',
  '../orders/AdminOrdersView.vue',
  '../affiliates/AdminAffiliateRecordsTable.vue',
] as const

describe('admin payment and subscription surfaces', () => {
  it('uses shared date, refresh, error and loading controls in the payment overview', () => {
    const source = readFileSync(resolve(currentDir, '../orders/AdminPaymentDashboardView.vue'), 'utf8')
    for (const tag of ['PSegmentedControl', 'PIconButton', 'PErrorState', 'PSkeleton']) {
      expect(source).toContain('<' + tag)
    }
    expect(source).not.toContain('admin-choice-card')
  })

  it('keeps the payment overview on the shared Passion shell and separated breakdown layout', () => {
    const source = readFileSync(resolve(currentDir, '../orders/AdminPaymentDashboardView.vue'), 'utf8')
    expect(source).toContain('class="passion-ui payment-overview"')
    expect(source).toContain('usePassionAppearance')
    expect(source).toContain('data-test="payment-dashboard-breakdown"')
    expect(source).toContain('class="payment-breakdown-section"')
    expect(source).toContain('<PEmptyState v-if=')
    expect(source).toContain('aria-labelledby="payment-methods-title"')
    expect(source).toContain('aria-labelledby="payment-top-users-title"')
    expect(source).not.toContain('margin-inline-end: 52px')
    expect(source).not.toContain('margin-inline-end: 24px')
  })

  it.each(paymentSurfaceFiles)('%s keeps dense payment forms on shared admin surfaces', (relativeFile) => {
    const source = readFileSync(resolve(currentDir, relativeFile), 'utf8')

    if (relativeFile === '../SubscriptionsView.vue') {
      expect(source).toContain('<PDialog')
      expect(source).toContain('<PSelect')
      expect(source).toContain('<PBadge')
    } else {
      expect(source).toMatch(/admin-form-section|admin-surface|admin-list-row|admin-choice-card|plan-editor/)
    }
    expect(source).not.toContain('rounded-lg bg-gray-50 p-4')
    expect(source).not.toContain('rounded-lg border border-gray-200 bg-gray-50 p-3')
    expect(source).not.toContain('hover:bg-gray-100 dark:text-gray-400')
    expect(source).not.toContain('rounded-lg border border-gray-100 bg-gray-50')
    expect(source).not.toContain('hover:bg-gray-50 dark:hover:bg-dark-700')
  })
})
