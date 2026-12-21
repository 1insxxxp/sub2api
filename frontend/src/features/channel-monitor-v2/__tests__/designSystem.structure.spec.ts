/**
 * Both monitor surfaces use Passion controls and preserve monitor behavior.
 */
import { readFileSync } from 'node:fs'
import { resolve } from 'node:path'
import { describe, expect, it } from 'vitest'

const root = resolve(__dirname, '../../..')

function read(rel: string) {
  return readFileSync(resolve(root, rel), 'utf8')
}

describe('channel-monitor-v2 design system structure', () => {
  it('user ChannelStatus V2 shell uses public controls and semantic sections', () => {
    // Route wrapper may switch V1/V2; design chrome lives on the V2 implementation.
    const src = read('views/user/ChannelStatusV2View.vue')
    expect(src).toContain('PSegmentedControl')
    expect(src).toContain('PIconButton')
    expect(src).toContain('PBadge')
    expect(src).toContain('PSelect')
    expect(src).toContain('monitor-health.css')
    // Compact single-row toolbar
    expect(src).toContain('monitor-toolbar')
    expect(src).toContain('clearFilters')
    expect(src).toContain('healthModeOptions')
    expect(src).toContain("'cache'")
    expect(src).toContain("t('channelMonitorV2.ranges.15m')")
    expect(src).toContain("['15m', '90m', '24h', '7d', '30d']")
    expect(src).not.toContain('rounded-3xl')
    expect(src).toContain('var(--p-color-text)')
    // Overview-first KPI strip before primary viz
    expect(src.indexOf('summaryAria')).toBeLessThan(src.indexOf('MonitorTrendChart'))
    // No page-level fixed min-width that forces viewport horizontal scroll
    expect(src).not.toMatch(/min-width:\s*980px/)
    expect(src).not.toMatch(/min-w-\[980px\]/)
    // Dense tables scroll internally
    expect(src).toMatch(/max-h-\[min\(52vh/)
    expect(src).toContain('overflow-auto')
    // Trend view toggle (pulse matrix / line chart) + default platform/group dimension
    expect(src).toContain("trendView")
    expect(src).toContain("'platform_group'")
    expect(src).toContain('MonitorTrendChart')
  })

  it('RelayPulseMatrix uses semantic sections, bounded scrolling and instant tooltips', () => {
    const src = read('features/channel-monitor-v2/RelayPulseMatrix.vue')
    expect(src).toContain('class="monitor-matrix-card passion-monitor"')
    expect(src).toContain('PBadge')
    expect(src).toContain('PIconButton')
    expect(src).toContain('matrix-scroll')
    expect(src).toMatch(/max-h-\[min\(42vh/)
    expect(src).toContain('overflow-auto')
    expect(src).toContain('pulse-tooltip')
    expect(src).toContain('dimension-label')
    expect(src).toContain('mobile-pulse-axis')
    expect(src).toContain('pulse-track-shell')
    expect(src).toContain('overflow-wrap: anywhere')
    expect(src).toContain('grid-column: 1 / -1')
    expect(src).not.toContain('rounded-3xl')
    expect(src).toContain('@scroll.capture="hideTooltip"')
    expect(src).toContain('@pointerup="onTouchCell($event, slot)"')
    expect(src).toContain('var(--p-layer-popover)')
    expect(src).not.toContain('modal-overlay')
    expect(src).not.toContain('modal-content')
  })

  it('MetricCell exposes health state through semantic styling', () => {
    const src = read('features/channel-monitor-v2/MetricCell.vue')
    expect(src).toContain('monitor-metric')
    expect(src).toContain(':data-state=')
    expect(src).toContain('var(--p-color-danger)')
  })

  it('MonitorTrendChart uses reactive chart colors and public feedback controls', () => {
    const src = read('features/channel-monitor-v2/MonitorTrendChart.vue')
    expect(src).toContain('class="monitor-chart"')
    expect(src).toContain('usePassionColors')
    expect(src).toContain('PEmptyState')
    expect(src).toContain('PSkeleton')
    expect(src).toContain('min-height: 360px')
  })

  it('FilterMultiSelect uses owned native popover and public checkbox controls', () => {
    const src = read('features/channel-monitor-v2/FilterMultiSelect.vue')
    expect(src).toContain('popover="manual"')
    expect(src).toContain('PCheckbox')
    expect(src).toContain('var(--p-layer-popover)')
    expect(src).not.toContain('100000020')
  })

  it('uses shared controls and flat sections for monitor settings', () => {
    const src = read('features/channel-monitor-v2/MonitorSettingsPanel.vue')
    expect(src).toContain('<PButton')
    expect(src).toContain('<PSwitch')
    expect(src).toContain('<PSegmentedControl')
    expect(src).toContain('monitor-settings-section')
    expect(src).not.toContain('!rounded-3xl')
    expect(src).toMatch(/max-h-\[min\(40vh/)
  })

  it('admin ChannelMonitorView V2 tab chrome uses project tabs', () => {
    const src = read('views/admin/ChannelMonitorView.vue')
    expect(src).toContain('admin-monitor-header')
    expect(src).toContain('role="tablist"')
    expect(src).toContain('class="tabs')
    expect(src).toContain('tab-active')
    expect(src).toContain('MonitorSettingsPanel')
  })
})
