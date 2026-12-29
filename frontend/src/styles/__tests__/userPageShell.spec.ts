import { readFileSync } from 'node:fs'
import { dirname, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'
import { describe, expect, it } from 'vitest'

const currentDir = dirname(fileURLToPath(import.meta.url))
const adapterSource = readFileSync(resolve(currentDir, '../user-page-shell.css'), 'utf8')
const layoutSource = readFileSync(resolve(currentDir, '../../components/layout/AppLayout.vue'), 'utf8')
const appSource = readFileSync(resolve(currentDir, '../../App.vue'), 'utf8')
const usageStyle = readFileSync(resolve(currentDir, '../usage-records.css'), 'utf8')
const usageView = readFileSync(resolve(currentDir, '../../views/user/UsageView.vue'), 'utf8')

describe('user page shell adapter', () => {
  it('scopes the compatibility surface to user routes', () => {
    expect(layoutSource).toContain(":class=\"{ 'user-page-shell': !adminDesign }\"")
    expect(adapterSource).toContain('.passion-user-shell .user-page-shell')
    expect(adapterSource).not.toContain('.passion-admin-shell .user-page-shell')
  })

  it('uses the shared Passion surface and input tokens', () => {
    expect(adapterSource).toContain('var(--p-color-surface)')
    expect(adapterSource).toContain('var(--p-color-border-subtle)')
    expect(adapterSource).toContain('var(--p-color-border-control)')
    expect(adapterSource).toContain('--user-page-surface: var(--p-color-surface)')
    expect(adapterSource).toContain('max-width: var(--p-layout-content-max)')
    expect(adapterSource).toContain('box-shadow: none;')
    expect(adapterSource).not.toContain('p-color-input-focus-ring')
    expect(adapterSource).toContain('var(--p-radius-surface)')
  })

  it('keeps mobile page actions on the page-heading baseline', () => {
    expect(adapterSource).toContain('.passion-user-shell .user-page-shell :is(.p-page-header, .user-page-section-heading)')
    expect(adapterSource).toContain('width: auto;')
    expect(adapterSource).toContain('flex: 0 0 auto;')
  })

  it('takes over legacy neutral utilities without rewriting semantic state colors', () => {
    expect(adapterSource).toContain("[class~='bg-gray-50']")
    expect(adapterSource).toContain("[class~='dark:bg-dark-800']")
    expect(adapterSource).toContain("[class~='border-gray-200']")
    expect(adapterSource).toContain("[class~='shadow-sm']")
    expect(adapterSource).toContain('var(--p-color-surface-muted)')
    expect(adapterSource).not.toContain("[class~='bg-emerald-50']")
    expect(adapterSource).not.toContain("[class~='bg-amber-50']")
  })

  it('normalizes old table shells inside user pages', () => {
    expect(adapterSource).toContain('.usage-analytics')
    expect(adapterSource).toContain('.plaza-pricing-table')
    expect(adapterSource).toContain('.table tbody tr:hover')
  })

  it('keeps legacy select focus and selected options neutral', () => {
    expect(adapterSource).toContain('.select-trigger-open')
    expect(adapterSource).toContain('border-color: var(--p-color-input-focus)')
    expect(adapterSource).toContain('box-shadow: none;')
    expect(adapterSource).toContain('.select-dropdown-portal .select-option-selected')
    expect(adapterSource).toContain('color: var(--p-color-text);')
  })

  it('is loaded by the application shell', () => {
    expect(appSource).toContain("import '@/styles/user-page-shell.css'")
  })

  it('gives compensation records explicit token surfaces without important overrides', () => {
    expect(usageStyle).not.toContain('!important')
    expect(usageStyle).toContain('.usage-claim-card')
    expect(usageStyle).toContain('.usage-claim-metric')
    expect(usageStyle).toContain('.usage-claim-status')
    expect(usageView).toContain('usage-claim-card')
    expect(usageView).toContain('usage-claim-metric')
    expect(usageView).toContain('usage-claim-table')
  })

  it('normalizes secondary account routes after entering from the sidebar', () => {
    expect(adapterSource).toContain('.channel-workspace')
    expect(adapterSource).toContain('.channel-status-v1-page')
    expect(adapterSource).toContain('.status-content-embedded')
    expect(adapterSource).toContain('.status-heading:not(.sr-only)')
    expect(adapterSource).toContain('> .status-content-embedded')
    expect(adapterSource).toContain('.status-toolbar-shell')
    expect(adapterSource).toContain('.mcp-page')
    expect(adapterSource).toContain('.batch-workspace')
    expect(adapterSource).toContain('.user-orders')
    expect(adapterSource).toContain('.user-usage-workspace')
    expect(adapterSource).toContain('.custom-page-layout')
    expect(adapterSource).toContain('var(--p-color-active)')
    expect(adapterSource).toContain('var(--p-size-touch-target)')
  })
})
