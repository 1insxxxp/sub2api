import { readFileSync } from 'node:fs'
import { dirname, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'
import { describe, expect, it } from 'vitest'

const currentDir = dirname(fileURLToPath(import.meta.url))
const source = readFileSync(resolve(currentDir, '../usage-records.css'), 'utf8')
const view = readFileSync(resolve(currentDir, '../../views/user/UsageView.vue'), 'utf8')

describe('usage records responsive layout', () => {
  it('keeps tablet filters full-width and reserves the rail for wide desktop', () => {
    expect(view).toContain('<PFilterPanel layout="rail"')
    expect(source).toMatch(/\.usage-records-section\s*\{[^}]*grid-template-columns: minmax\(0, 1fr\)/)
    expect(source).toContain('@media (max-width: 1439px)')
    expect(source).toContain('grid-template-columns: minmax(220px, 248px) minmax(0, 1fr);')
    expect(source).toContain('grid-template-columns: repeat(auto-fit, minmax(min(100%, 12rem), 1fr));')
  })

  it('keeps expanded analytics compact when there is no usage data', () => {
    expect(view).toContain('v-if="usageAnalyticsEmpty"')
    expect(view).toContain('data-testid="usage-analytics-empty"')
    expect(view).toContain('const usageAnalyticsEmpty = computed(() => {')
    expect(view).toContain('const hasChartData = Boolean(')
    expect(view).toContain('Summary metrics can exist even when the chart endpoints return no')
    expect(source).toContain('.user-usage-workspace .usage-analytics-empty')
    expect(source).toContain('min-height: 88px;')
    expect(source).toContain('min-height: 72px;')
    expect(source).toContain('.user-usage-workspace .workspace-records .admin-table-empty-cell { padding-block: 28px; }')
  })

  it('keeps mobile controls readable and empty states compact', () => {
    expect(source).toContain('white-space: normal;')
    expect(source).toContain('overflow-wrap: anywhere;')
    expect(source).toContain('.admin-table-empty { padding-block: 20px; }')
    expect(source).not.toContain('!important')
    expect(source).toContain('.workspace-records .admin-empty-state')
    expect(source).toContain('.admin-empty-cell > .admin-empty-state { padding: 0; }')
    expect(view).toContain('v-show="usageAnalyticsExpanded"')
  })

  it('separates record controls from the result surface', () => {
    expect(view).toContain('class="usage-records-controls"')
    expect(view).toContain('class="usage-results-panel"')
    expect(view).toContain('class="usage-results-heading"')
    expect(view).toContain('const activeResultsTotal = computed(() => {')
    expect(source).toContain('overscroll-behavior-inline: contain;')
    expect(source).toContain('.passion-usage-table > .overflow-auto { overflow: visible; }')
    expect(source).not.toContain('min-width: 960px;')
    expect(source).toContain('.passion-usage-table th { white-space: nowrap; }')
  })

  it('gives the mobile overview controls a responsive two-item row', () => {
    expect(source).toContain('.user-usage-workspace .usage-range-bar > :first-child { flex: 1 1 204px; }')
    expect(source).toContain('.user-usage-workspace .usage-chart-toggle { flex: 1 1 124px; justify-content: space-between; }')
    expect(source).toContain('.usage-results-heading { display: flex; min-width: 0; align-items: baseline; gap: 10px; }')
    expect(source).toContain('.user-usage-workspace .usage-records-section { margin-inline-end: 24px; }')
    expect(source).toContain('.user-usage-workspace .usage-records-section { margin-inline-end: 52px; }')
  })
})
