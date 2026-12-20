import { describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'

import TokenUsageTrend from '../TokenUsageTrend.vue'

const messages: Record<string, string> = {
  'admin.dashboard.tokenUsageTrend': 'Token Usage Trend',
  'admin.dashboard.noDataAvailable': 'No data available',
}

vi.mock('vue-i18n', async () => {
  const actual = await vi.importActual<typeof import('vue-i18n')>('vue-i18n')
  return {
    ...actual,
    useI18n: () => ({
      t: (key: string) => messages[key] ?? key,
    }),
  }
})

vi.mock('vue-chartjs', () => ({
  Line: {
    props: ['data', 'options'],
    template: '<div class="chart-data">{{ JSON.stringify(data) }}</div>',
  },
}))

describe('TokenUsageTrend', () => {
  it('keeps exact accessible values and costs in detailed mode and pages through all points', async () => {
    const wrapper = mount(TokenUsageTrend, {
      props: { detailed: true, trendData: Array.from({ length: 40 }, (_, i) => ({
        date: `2026-${String(Math.floor(i / 28) + 1).padStart(2, '0')}-${String(i % 28 + 1).padStart(2, '0')}`,
        requests: i + 1, input_tokens: 200, output_tokens: 50, cache_creation_tokens: 300,
        cache_read_tokens: 500, total_tokens: 1050, cost: 0.02, actual_cost: 0.01,
      })) },
    })
    const data = JSON.parse(wrapper.get('.chart-data').text())
    expect(data.datasets[0].tension).toBe(0)
    expect(data.datasets[0].fill).toBe(false)
    const details = wrapper.get('details').element as HTMLDetailsElement
    details.open = true
    await wrapper.get('details').trigger('toggle')
    expect(wrapper.findAll('tbody tr')).toHaveLength(31)
    expect(wrapper.get('tbody').text()).toContain('$0.0100')
    expect(wrapper.get('tbody').text()).toContain('$0.0200')
    expect(wrapper.get('tbody').text()).toContain('50.0%')
    await wrapper.findAll('.trend-pages button')[1].trigger('click')
    expect(wrapper.findAll('tbody tr')).toHaveLength(9)
    await wrapper.setProps({ trendData: [wrapper.props('trendData')[0]] })
    expect(wrapper.findAll('tbody tr')).toHaveLength(1)
    wrapper.unmount()
  })

  it('uses a gap for missing hourly points in detailed mode while preserving explicit zero', () => {
    vi.useFakeTimers()
    vi.setSystemTime(new Date(2026, 7, 5, 1, 30))
    const wrapper = mount(TokenUsageTrend, { props: { detailed: true, latestHours: 2, trendData: [{
      date: '2026-08-05 01:00', requests: 0, input_tokens: 0, output_tokens: 0,
      cache_creation_tokens: 0, cache_read_tokens: 0, total_tokens: 0, cost: 0, actual_cost: 0,
    }] } })
    const data = JSON.parse(wrapper.get('.chart-data').text())
    expect(data.datasets[0].data).toEqual([null, 0])
    wrapper.unmount()
    vi.useRealTimers()
  })

  it('fills the latest 24 hourly buckets when requested', () => {
    vi.useFakeTimers()
    vi.setSystemTime(new Date(2026, 7, 5, 1, 30))
    const wrapper = mount(TokenUsageTrend, {
      props: {
        latestHours: 24,
        trendData: [
          { date: '2026-08-04 18:00', requests: 1, input_tokens: 6200, output_tokens: 10, cache_creation_tokens: 0, cache_read_tokens: 0, cost: 0, actual_cost: 0 },
          { date: '2026-08-04 19:00', requests: 1, input_tokens: 400, output_tokens: 5, cache_creation_tokens: 0, cache_read_tokens: 0, cost: 0, actual_cost: 0 },
        ],
      },
      global: { stubs: { LoadingSpinner: true } },
    })

    const chartData = JSON.parse(wrapper.find('.chart-data').text())
    expect(chartData.labels).toHaveLength(24)
    expect(chartData.labels[0]).toBe('2026-08-04 02:00')
    expect(chartData.labels.at(-1)).toBe('2026-08-05 01:00')
    expect(chartData.datasets.find((ds: any) => ds.label === 'Input').data[0]).toBe(0)
    expect(chartData.datasets.find((ds: any) => ds.label === 'Input').data[16]).toBe(6200)
    vi.useRealTimers()
  })

  it('calculates cache hit rate against all prompt tokens', () => {
    const wrapper = mount(TokenUsageTrend, {
      props: {
        trendData: [
          {
            date: '2026-05-08',
            requests: 1,
            input_tokens: 500,
            output_tokens: 100,
            cache_creation_tokens: 0,
            cache_read_tokens: 1500,
            cost: 0.01,
            actual_cost: 0.005,
          },
        ],
      },
      global: {
        stubs: {
          LoadingSpinner: true,
        },
      },
    })

    const chartData = JSON.parse(wrapper.find('.chart-data').text())
    const hitRateDataset = chartData.datasets.find(
      (ds: any) => ds.label === 'Cache Hit Rate'
    )
    // Hit rate = 1500 / (500 + 1500 + 0) * 100 = 75%
    expect(hitRateDataset.data[0]).toBe(75)
  })

  it('returns 0 hit rate when all prompt tokens are zero', () => {
    const wrapper = mount(TokenUsageTrend, {
      props: {
        trendData: [
          {
            date: '2026-05-08',
            requests: 0,
            input_tokens: 0,
            output_tokens: 0,
            cache_creation_tokens: 0,
            cache_read_tokens: 0,
            cost: 0,
            actual_cost: 0,
          },
        ],
      },
      global: {
        stubs: {
          LoadingSpinner: true,
        },
      },
    })

    const chartData = JSON.parse(wrapper.find('.chart-data').text())
    const hitRateDataset = chartData.datasets.find(
      (ds: any) => ds.label === 'Cache Hit Rate'
    )
    expect(hitRateDataset.data[0]).toBe(0)
  })

  it('includes cache_creation_tokens in denominator for Anthropic models', () => {
    const wrapper = mount(TokenUsageTrend, {
      props: {
        trendData: [
          {
            date: '2026-05-08',
            requests: 1,
            input_tokens: 200,
            output_tokens: 50,
            cache_creation_tokens: 300,
            cache_read_tokens: 500,
            cost: 0.02,
            actual_cost: 0.01,
          },
        ],
      },
      global: {
        stubs: {
          LoadingSpinner: true,
        },
      },
    })

    const chartData = JSON.parse(wrapper.find('.chart-data').text())
    const hitRateDataset = chartData.datasets.find(
      (ds: any) => ds.label === 'Cache Hit Rate'
    )
    // Hit rate = 500 / (200 + 500 + 300) * 100 = 50%
    expect(hitRateDataset.data[0]).toBe(50)
  })
})
