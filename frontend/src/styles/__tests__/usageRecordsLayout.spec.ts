import { readFileSync } from 'node:fs'
import { dirname, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'
import { describe, expect, it } from 'vitest'

const currentDir = dirname(fileURLToPath(import.meta.url))
const source = readFileSync(resolve(currentDir, '../usage-records.css'), 'utf8')
const view = readFileSync(resolve(currentDir, '../../views/user/UsageView.vue'), 'utf8')

describe('usage records responsive layout', () => {
  it('keeps the filter bar full-width and adapts its columns to the available space', () => {
    expect(view).toContain('<PFilterPanel layout="bar"')
    expect(source).toMatch(/\.usage-records-section\s*\{[^}]*grid-template-columns: minmax\(0, 1fr\)/)
    expect(source).toMatch(/\.usage-filter-grid\s*\{[^}]*grid-template-columns: minmax\(0, 1fr\)/)
    expect(view).toContain('usage-filter-primary')
    expect(view).toContain('usage-filter-secondary-start')
    expect(source).toContain('@container usage-filters (min-width: 700px)')
    expect(source).toContain('@container usage-filters (min-width: 920px)')
    expect(source).not.toContain('grid-template-columns: minmax(220px, 248px) minmax(0, 1fr);')
    expect(source).not.toContain('.usage-log-filters:not(.usage-log-filters-short) > :last-child { grid-column: 1 / -1; }')
  })

  it('keeps primary mobile filters full-width and arranges secondary filters in two columns', () => {
    expect(source).toMatch(/@media \(max-width: 767px\)\s*\{[^}]*\.usage-filter-grid\s*\{ grid-template-columns: repeat\(2, minmax\(0, 1fr\)\); \}[^}]*\.usage-filter-primary\s*\{ grid-column: 1 \/ -1; \}/)
    expect(source).not.toContain('.usage-log-filters-short .usage-filter-secondary-last { grid-column: 1 / -1; }')
    expect(source).toContain('border-block-start: 1px solid var(--p-color-border-subtle);')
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
    expect(source).toMatch(/\.usage-record-tabs-segmented > \.tab\s*\{[^}]*flex: 1 1 0;[^}]*white-space: normal/)
    expect(source).toContain('.admin-record-title [class~=\'text-xs\'] { font: inherit; }')
    expect(source).toContain('.admin-record-subtitle [class~=\'text-sm\'] { color: inherit; font: inherit; }')
    expect(source).toContain('white-space: normal;')
    expect(source).toContain('overflow-wrap: anywhere;')
    expect(source).toContain('.admin-table-empty { padding-block: 20px; }')
    expect(source).not.toContain('!important')
    expect(source).toContain('.workspace-records .admin-empty-state')
    expect(source).toContain('.admin-empty-cell > .admin-empty-state { padding: 0; }')
    expect(view).toContain('v-show="usageAnalyticsExpanded"')
  })

  it('separates record controls from the result surface', () => {
    expect(view).toContain('<template #leading>')
    expect(view).toContain(`<template v-if="activeTab !== 'emptyResponses'" #actions>`)
    expect(view).toContain('class="usage-claim-heading"')
    expect(source).toContain('@container usage-claims (min-width: 640px)')
    expect(view).toContain('class="usage-results-panel"')
    expect(view).toContain('class="usage-results-count" aria-live="polite"')
    expect(view).toContain('const activeResultsTotal = computed(() => {')
    expect(source).toContain('overscroll-behavior-inline: contain;')
    expect(source).toContain('.passion-usage-table > .overflow-auto { overflow: visible; }')
    expect(source).not.toContain('min-width: 960px;')
    expect(source).toContain('.passion-usage-table th { white-space: nowrap; }')
  })

  it('gives the mobile overview controls a responsive two-item row', () => {
    expect(source).toContain('.user-usage-workspace .usage-range-bar > :first-child { flex: 1 1 204px; }')
    expect(source).toContain('.user-usage-workspace .usage-chart-toggle { flex: 1 1 124px; justify-content: space-between; }')
    expect(source).not.toMatch(/\.usage-cache-detail dl\s*\{[^}]*display: none/)
    expect(source).toMatch(/\.workspace-stats \.passion-usage-stats\s*\{[^}]*repeat\(2,/)
    expect(source).not.toContain('.user-usage-workspace .usage-records-section { margin-inline-end: 24px; }')
    expect(source).not.toContain('.user-usage-workspace .usage-records-section { margin-inline-end: 52px; }')
  })
})
