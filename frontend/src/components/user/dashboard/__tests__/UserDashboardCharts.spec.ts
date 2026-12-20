import { mount } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'
import UserDashboardCharts from '../UserDashboardCharts.vue'

vi.mock('vue-i18n', async () => ({
  ...await vi.importActual<typeof import('vue-i18n')>('vue-i18n'),
  useI18n: () => ({ t: (key: string) => key }),
}))
vi.mock('vue-chartjs', () => ({
  Line: { template: '<div />' },
  Doughnut: { props: ['data'], template: '<div class="chart-data">{{ JSON.stringify(data) }}</div>' },
}))

describe('dashboard model distribution', () => {
  it('groups long-tail chart slices and preserves all models and exact costs in the table', () => {
    const models = Array.from({ length: 8 }, (_, i) => ({
      model: `long-model-${i}`, requests: i, input_tokens: i, output_tokens: 0,
      cache_creation_tokens: 0, cache_read_tokens: 0, total_tokens: i, actual_cost: i / 100, cost: i / 50,
    }))
    const wrapper = mount(UserDashboardCharts, {
      props: { models, loading: false, startDate: '2026-01-01', endDate: '2026-01-08', granularity: 'day', trend: [] },
      global: { stubs: { DateRangePicker: true } },
    })
    const data = JSON.parse(wrapper.get('.chart-data').text())
    expect(data.labels).toHaveLength(6)
    expect(data.labels.at(-1)).toBe('dashboard.otherModels')
    expect(data.datasets[0].data.reduce((sum: number, value: number) => sum + value, 0)).toBe(28)
    expect(wrapper.findAll('tbody tr')).toHaveLength(8)
    expect(wrapper.get('tbody').text()).toContain('$0.0700')
    expect(wrapper.get('tbody').text()).toContain('$0.1400')
    wrapper.unmount()
  })
})
