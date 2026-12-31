import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import OpsDashboardHeader from '../OpsDashboardHeader.vue'
import { opsAPI, type OpsDashboardOverview, type OpsRealtimeTrafficSummaryResponse } from '@/api/admin/ops'

vi.mock('@/api', () => ({ adminAPI: { groups: { getAll: vi.fn().mockResolvedValue([]) } } }))
vi.mock('@/api/admin/ops', () => ({ opsAPI: { getRealtimeTrafficSummary: vi.fn().mockResolvedValue({ enabled: true, summary: null }) } }))
vi.mock('@/stores', () => ({ useAdminSettingsStore: () => ({ opsRealtimeMonitoringEnabled: true, setOpsRealtimeMonitoringEnabledLocal: vi.fn() }) }))
vi.mock('vue-i18n', async () => ({
  ...await vi.importActual<typeof import('vue-i18n')>('vue-i18n'),
  useI18n: () => ({ t: (key: string, params?: Record<string, unknown>) => params ? `${key}:${JSON.stringify(params)}` : key })
}))

const overview = { tps: { avg: 242.7 } } as OpsDashboardOverview
beforeEach(() => {
  vi.mocked(opsAPI.getRealtimeTrafficSummary).mockReset().mockResolvedValue({ enabled: true, summary: null })
})
function mountHeader(value = overview) {
  return mount(OpsDashboardHeader, {
    props: { overview: value, platform: '', groupId: null, timeRange: '1h', queryMode: 'auto', loading: false, lastUpdated: null },
    global: { stubs: { PDialog: true } }
  })
}

describe('OpsDashboardHeader status readings', () => {
  it('shows an idle 100 health score as healthy while keeping missing SLA and TTFT neutral', async () => {
    const wrapper = mountHeader({ ...overview, health_score: 100, request_count_sla: 0, sla: 0, error_rate: 0, ttft: { p95_ms: 0 } })
    await flushPromises()
    expect(wrapper.get('.ops-health-gauge').attributes('data-tone')).toBe('success')
    expect(wrapper.get('.ops-health-label').text()).toContain('admin.ops.healthyStatus')
    expect(wrapper.get('.ops-sla .ops-value').attributes('data-tone')).toBe('neutral')
    expect(wrapper.get('.ops-ttft .ops-value').attributes('data-tone')).toBe('neutral')
    expect(wrapper.get('.ops-ttft dd').attributes('data-tone')).toBe('success')
    expect(wrapper.get('.ops-ttft dd').text()).toBe('0 ms')
    expect(wrapper.findAll('.ops-ttft dd')[1].text()).toBe('—')
    expect(wrapper.get('.ops-request-errors .ops-value').attributes('data-tone')).toBe('success')
    expect(wrapper.get('.ops-request-errors .ops-value').text()).toContain('0.00%')
    expect(wrapper.findAll('.ops-resources progress')).toHaveLength(0)
    wrapper.unmount()
  })

  it('uses configured thresholds and distinguishes a failed pool from a healthy low load', async () => {
    const wrapper = mountHeader({
      ...overview, health_score: 53, request_count_sla: 100, sla: 0.98, error_rate: 0.025,
      upstream_error_rate: 0.02, ttft: { p99_ms: 3000, p95_ms: 2400 },
      system_metrics: {
        id: 1, created_at: '', window_minutes: 1, cpu_usage_percent: 0, memory_usage_percent: 95,
        db_ok: false, db_conn_active: 1, db_conn_idle: 0, db_max_open_conns: 10,
        redis_ok: true, redis_conn_total: 7, redis_pool_size: 10
      }
    })
    await wrapper.setProps({ thresholds: { sla_percent_min: 99, ttft_p99_ms_max: 3000,
      request_error_rate_percent_max: 3, upstream_error_rate_percent_max: 2 } })
    expect(wrapper.get('.ops-health-gauge').attributes('data-tone')).toBe('danger')
    expect(wrapper.get('.ops-health-gauge').attributes('aria-valuenow')).toBe('53')
    expect(wrapper.get('.ops-sla .ops-value').attributes('data-tone')).toBe('danger')
    expect(wrapper.get('.ops-request-errors .ops-value').attributes('data-tone')).toBe('warning')
    expect(wrapper.get('.ops-upstream-errors .ops-value').attributes('data-tone')).toBe('danger')
    expect(wrapper.get('.ops-ttft .ops-value').attributes('data-tone')).toBe('danger')
    expect(wrapper.get('.ops-ttft dd').attributes('data-tone')).toBe('warning')
    expect(wrapper.findAll('.ops-resources strong').map(item => item.attributes('data-tone')))
      .toEqual(['success', 'danger', 'danger', 'warning', 'neutral', 'neutral'])
    expect(wrapper.findAll('.ops-resources progress').map(item => item.attributes('value'))).toEqual(['0', '95', '70'])
    wrapper.unmount()
  })
})

describe('OpsDashboardHeader output TPS', () => {

  it('shows per-request P50, slower-tail percentiles and sample count separately from traffic TPS', async () => {
    const wrapper = mountHeader({ ...overview, output_tps: { p5: 2.35, p10: 3.7, p50: 55, avg: 277.75, sample_count: 4 } })
    await flushPromises()
    const card = wrapper.get('[data-testid="output-tps-card"]')
    expect(card.get('[data-testid="output-tps-p50"]').text()).toBe('55.0')
    expect(card.get('[data-testid="output-tps-p5"]').text()).toBe('2.4')
    expect(card.get('[data-testid="output-tps-p10"]').text()).toBe('3.7')
    expect(card.get('[data-testid="output-tps-avg"]').text()).toBe('277.8')
    expect(card.get('[data-testid="output-tps-samples"]').text()).toContain('4')
    expect(card.text()).toContain('tok/s (P50)')
    expect(card.text()).not.toContain('242.7')
    await wrapper.setProps({ fullscreen: true, overview: { ...overview, output_tps: { p5: 0.01, p10: 0.02, p50: 0.04, avg: 0.05, sample_count: 1 } } })
    expect(card.get('[data-testid="output-tps-p50"]').text()).toBe('0.0')
    expect(card.get('[data-testid="output-tps-samples"]').text()).toContain('1')
    wrapper.unmount()
  })

  it.each([undefined, null, { p5: null, p10: null, p50: null, avg: null, sample_count: 0 }])('shows missing output TPS as unavailable, not zero: %s', async (output_tps) => {
    const wrapper = mountHeader({ ...overview, output_tps })
    await flushPromises()
    for (const metric of ['p5', 'p10', 'p50', 'avg']) {
      expect(wrapper.get(`[data-testid="output-tps-${metric}"]`).text()).toBe('—')
    }
    expect(wrapper.get('[data-testid="output-tps-samples"]').text()).toContain(output_tps == null ? '—' : '0')
    wrapper.unmount()
  })

})

function traffic(value: number): OpsRealtimeTrafficSummaryResponse {
  return { enabled: true, summary: {
    window: '1min', start_time: '', end_time: '', platform: '', group_id: null,
    qps: { current: value, peak: value, avg: value }, tps: { current: value, peak: value, avg: value }
  } }
}

describe('OpsDashboardHeader refresh and navigation', () => {
  it('does not request realtime traffic twice on mount and keeps missing values unavailable', async () => {
    const wrapper = mountHeader()
    await flushPromises()
    expect(opsAPI.getRealtimeTrafficSummary).toHaveBeenCalledTimes(1)
    expect(wrapper.findAll('.ops-live-metrics dd').map(item => item.text())).toEqual(['-', '-'])
    wrapper.unmount()
  })

  it('ignores delayed realtime responses after changing the group', async () => {
    let resolveFirst!: (response: OpsRealtimeTrafficSummaryResponse) => void
    vi.mocked(opsAPI.getRealtimeTrafficSummary)
      .mockImplementationOnce(() => new Promise(resolve => { resolveFirst = resolve }))
      .mockResolvedValueOnce(traffic(8))
    const wrapper = mountHeader()
    await wrapper.setProps({ groupId: 42 })
    await flushPromises()
    expect(wrapper.findAll('.ops-live-metrics dd').map(item => item.text())).toEqual(['8.0', '8.0'])
    resolveFirst(traffic(2))
    await flushPromises()
    expect(wrapper.findAll('.ops-live-metrics dd').map(item => item.text())).toEqual(['8.0', '8.0'])
    wrapper.unmount()
  })

  it('preserves available traffic on refresh failure and retries without refreshing the entire page', async () => {
    vi.mocked(opsAPI.getRealtimeTrafficSummary)
      .mockResolvedValueOnce(traffic(4))
      .mockRejectedValueOnce(new Error('offline'))
      .mockResolvedValueOnce(traffic(7))
    const wrapper = mountHeader()
    await flushPromises()
    await wrapper.get('button[aria-label="common.refresh"]').trigger('click')
    await flushPromises()
    expect(wrapper.get('.ops-traffic .p-alert').text()).toContain('admin.ops.trafficLoadFailed')
    expect(wrapper.findAll('.ops-live-metrics dd').map(item => item.text())).toEqual(['4.0', '4.0'])
    await wrapper.get('.ops-traffic .p-alert button').trigger('click')
    await flushPromises()
    expect(wrapper.find('.ops-traffic .p-alert').exists()).toBe(false)
    expect(wrapper.findAll('.ops-live-metrics dd').map(item => item.text())).toEqual(['7.0', '7.0'])
    expect(wrapper.emitted('refresh')).toHaveLength(1)
    wrapper.unmount()
  })

  it('exposes the same settings, alert and fullscreen actions', async () => {
    const wrapper = mountHeader()
    await wrapper.get('button[aria-label="admin.ops.settings.title"]').trigger('click')
    await wrapper.get('button[aria-label="admin.ops.alertRules.title"]').trigger('click')
    await wrapper.get('button[aria-label="admin.ops.fullscreen.enter"]').trigger('click')
    expect(wrapper.emitted('openSettings')).toHaveLength(1)
    expect(wrapper.emitted('openAlertRules')).toHaveLength(1)
    expect(wrapper.emitted('enterFullscreen')).toHaveLength(1)
    await wrapper.setProps({ fullscreen: true })
    await wrapper.get('button[aria-label="admin.ops.fullscreen.exit"]').trigger('click')
    expect(wrapper.emitted('exitFullscreen')).toHaveLength(1)
    wrapper.unmount()
  })
})
