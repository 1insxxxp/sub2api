import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { h } from 'vue'

import type { DashboardStats } from '@/types'
import DashboardView from '../DashboardView.vue'

const { getSnapshotV2, getUserUsageTrend, getUserSpendingRanking, globalShowError, lineCapture } = vi.hoisted(() => ({
  getSnapshotV2: vi.fn(),
  getUserUsageTrend: vi.fn(),
  getUserSpendingRanking: vi.fn(),
  globalShowError: vi.fn(),
  lineCapture: { props: null as any }
}))

vi.mock('vue-chartjs', () => ({
  Line: {
    name: 'Line',
    props: ['data', 'options'],
    setup(props: any) {
      lineCapture.props = props
      return () => null
    }
  }
}))


vi.mock('@/api/admin', () => ({
  adminAPI: {
    dashboard: {
      getSnapshotV2,
      getUserUsageTrend,
      getUserSpendingRanking
    }
  }
}))

vi.mock('@/stores/app', () => ({
  useAppStore: () => ({ showError: globalShowError })
}))

vi.mock('vue-router', () => ({
  useRouter: () => ({
    push: vi.fn()
  })
}))

vi.mock('vue-i18n', async () => {
  const actual = await vi.importActual<typeof import('vue-i18n')>('vue-i18n')
  return {
    ...actual,
    useI18n: () => ({
      t: (key: string) => key
    })
  }
})

const formatLocalDate = (date: Date): string => {
  const year = date.getFullYear()
  const month = String(date.getMonth() + 1).padStart(2, '0')
  const day = String(date.getDate()).padStart(2, '0')
  return `${year}-${month}-${day}`
}

const createDashboardStats = (): DashboardStats => ({
  total_users: 0,
  today_new_users: 0,
  active_users: 0,
  hourly_active_users: 0,
  stats_updated_at: '',
  stats_stale: false,
  total_api_keys: 0,
  active_api_keys: 0,
  total_accounts: 0,
  normal_accounts: 0,
  error_accounts: 0,
  ratelimit_accounts: 0,
  overload_accounts: 0,
  total_requests: 0,
  total_input_tokens: 0,
  total_output_tokens: 0,
  total_cache_creation_tokens: 0,
  total_cache_read_tokens: 0,
  total_tokens: 0,
  total_cost: 0,
  total_actual_cost: 0,
  today_requests: 0,
  today_input_tokens: 0,
  today_output_tokens: 0,
  today_cache_creation_tokens: 0,
  today_cache_read_tokens: 0,
  today_tokens: 0,
  today_cost: 0,
  today_actual_cost: 0,
  average_duration_ms: 0,
  uptime: 0,
  rpm: 0,
  tpm: 0
})

const mountDashboard = () => mount(DashboardView, { global: { stubs: {
  AppLayout: { template: '<div><slot /></div>' }, Icon: true, DateRangePicker: true,
  ModelDistributionChart: true, TokenUsageTrend: true
} } })

describe('admin DashboardView', () => {
  afterEach(() => { vi.useRealTimers() })

  beforeEach(() => {
    setActivePinia(createPinia())

    getSnapshotV2.mockReset()
    getUserUsageTrend.mockReset()
    getUserSpendingRanking.mockReset()
    globalShowError.mockReset()
    lineCapture.props = null

    getSnapshotV2.mockResolvedValue({
      stats: createDashboardStats(),
      trend: [],
      models: []
    })
    getUserUsageTrend.mockResolvedValue({
      trend: [],
      start_date: '',
      end_date: '',
      granularity: 'hour'
    })
    getUserSpendingRanking.mockResolvedValue({
      ranking: [],
      total_actual_cost: 0,
      total_requests: 0,
      total_tokens: 0,
      start_date: '',
      end_date: ''
    })
  })

  it('recovers from an initial snapshot failure using the shared error state', async () => {
    getSnapshotV2.mockRejectedValueOnce(new Error('fixture'))
    const wrapper = mountDashboard()
    await flushPromises()
    expect(wrapper.findAll('.dashboard-metric')).toHaveLength(0)
    await wrapper.get('.p-error-state button').trigger('click')
    await flushPromises()
    expect(wrapper.findAll('.dashboard-metric')).toHaveLength(8)
    expect(wrapper.find('.p-error-state').exists()).toBe(false)
    wrapper.unmount()
  })

  it('keeps snapshot failures inside the page error state without a global toast', async () => {
    getSnapshotV2.mockRejectedValueOnce(new Error('fixture'))
    const wrapper = mountDashboard()
    await flushPromises()

    expect(wrapper.find('.p-error-state').exists()).toBe(true)
    expect(wrapper.text()).toContain('admin.dashboard.failedToLoad')
    expect(globalShowError).not.toHaveBeenCalled()
    wrapper.unmount()
  })

  it('retains metrics and shows a retryable stale-data notice after refresh failure', async () => {
    const wrapper = mountDashboard()
    await flushPromises()
    getSnapshotV2.mockRejectedValueOnce(new Error('fixture'))
    await wrapper.get('[data-test="dashboard-refresh"]').trigger('click')
    await flushPromises()
    expect(wrapper.findAll('.dashboard-metric')).toHaveLength(8)
    expect(wrapper.find('.p-alert').text()).toContain('admin.dashboard.previousData')
    wrapper.unmount()
  })

  it('retries a failed user trend and exposes the same values in an equivalent data table', async () => {
    getUserUsageTrend.mockRejectedValueOnce(new Error('fixture'))
    const wrapper = mountDashboard()
    await flushPromises()
    const section = wrapper.get('[data-test="dashboard-user-trend-surface"]')
    expect(section.find('.p-error-state').exists()).toBe(true)
    getUserUsageTrend.mockResolvedValueOnce({ trend: [{ date: '2026-12-21', user_id: 1, username: 'fixture-user', email: '', requests: 1, tokens: 1400, cost: 3, actual_cost: 2 }] })
    await section.get('.p-error-state button').trigger('click')
    await flushPromises()
    expect(section.find('.p-error-state').exists()).toBe(false)
    const details = section.get('details')
    ;(details.element as HTMLDetailsElement).open = true
    await details.trigger('toggle')
    expect(section.findAll('tbody tr')).toHaveLength(25)
    expect(section.get('thead').text()).toContain('fixture-user')
    expect(section.get('.p-table-scroll').attributes('tabindex')).toBe('0')
    expect(lineCapture.props.options.animation).toBe(false)
    wrapper.unmount()
  })

  it('switches metrics and ignores a stale tokens response', async () => {
    vi.useFakeTimers()
    vi.setSystemTime(new Date(2026, 0, 2, 1, 30))
    let resolveTokens!: (value: any) => void
    getUserUsageTrend.mockImplementationOnce(() => new Promise(resolve => { resolveTokens = resolve }))
    getUserUsageTrend.mockResolvedValueOnce({ trend: [{ date: '2026-01-01 12:00', user_id: 2, username: 'spender', email: '', requests: 1, tokens: 10, cost: 5, actual_cost: 5 }] })
    const wrapper = mount(DashboardView, {
      global: { stubs: {
        AppLayout: { template: '<div><slot /></div>' }, LoadingSpinner: true,
        Icon: true, DateRangePicker: true, Select: true, ModelDistributionChart: true,
        TokenUsageTrend: true
      } }
    })
    await flushPromises()
    expect(getUserUsageTrend).toHaveBeenCalledWith(expect.objectContaining({ metric: 'tokens', limit: 12 }), expect.any(Object))
    await wrapper.get('input[type=radio][value=actual_cost]').setValue(true)
    expect(getUserUsageTrend).toHaveBeenCalledWith(expect.objectContaining({ metric: 'actual_cost', limit: 12 }), expect.any(Object))
    await flushPromises()
    const chart = wrapper.findComponent({ name: 'Line' })
    expect(chart.props('data').datasets[0].data.reduce((sum: number, n: number) => sum + n, 0)).toBe(5)
    expect(chart.props('options').scales.y.ticks.callback(5)).toBe('$5.00')
    resolveTokens({ trend: [{ date: '2026-01-01 12:00', user_id: 1, username: 'tokens', email: '', requests: 1, tokens: 100, cost: 1, actual_cost: 1 }] })
    await flushPromises()
    expect(chart.props('data').datasets[0].data.reduce((sum: number, n: number) => sum + n, 0)).toBe(5)
  })

  it('uses the last 24 hours as the default dashboard range', async () => {
    vi.useFakeTimers()
    vi.setSystemTime(new Date(2026, 7, 5, 1, 30))

    mount(DashboardView, {
      global: {
        stubs: {
          AppLayout: { template: '<div><slot /></div>' },
          LoadingSpinner: true,
          Icon: true,
          DateRangePicker: true,
          Select: true,
          ModelDistributionChart: true,
          TokenUsageTrend: true,
          Line: true
        }
      }
    })

    await flushPromises()

    const now = new Date(2026, 7, 5, 1, 30)
    const yesterday = new Date(now.getTime() - 24 * 60 * 60 * 1000)
    const expectedRange = expect.objectContaining({
      start_date: formatLocalDate(yesterday),
      end_date: formatLocalDate(now),
      start_time: yesterday.toISOString(),
      end_time: now.toISOString(),
      granularity: 'hour'
    })

    expect(getSnapshotV2).toHaveBeenCalledTimes(1)
    expect(getSnapshotV2).toHaveBeenCalledWith(expectedRange, expect.any(Object))
    expect(getUserUsageTrend).toHaveBeenCalledWith(expectedRange, expect.any(Object))
    expect(getUserSpendingRanking).toHaveBeenCalledWith(expectedRange, expect.any(Object))

    vi.useRealTimers()
  })

  it('cancels pending dashboard queries on exit without starting a deferred ranking', async () => {
    let finishSnapshot!: (value: any) => void
    let finishTrend!: (value: any) => void
    getSnapshotV2.mockImplementationOnce(() => new Promise(resolve => { finishSnapshot = resolve }))
    getUserUsageTrend.mockImplementationOnce(() => new Promise(resolve => { finishTrend = resolve }))
    const wrapper = mount(DashboardView, { global: { stubs: {
      AppLayout: { template: '<div><slot /></div>' }, LoadingSpinner: true,
      Icon: true, DateRangePicker: true, Select: true, ModelDistributionChart: true,
      TokenUsageTrend: true
    } } })
    await flushPromises()
    const snapshotSignal = getSnapshotV2.mock.calls[0][1].signal as AbortSignal
    const trendSignal = getUserUsageTrend.mock.calls[0][1].signal as AbortSignal
    expect(snapshotSignal.aborted).toBe(false)
    wrapper.unmount()
    expect(snapshotSignal.aborted).toBe(true)
    expect(trendSignal.aborted).toBe(true)
    finishSnapshot({ stats: createDashboardStats(), trend: [], models: [] })
    finishTrend({ trend: [] })
    await flushPromises()
    expect(getUserSpendingRanking).not.toHaveBeenCalled()
  })

  it('renders flat shared metrics and dashboard controls without the redundant page hero', async () => {
    const wrapper = mount(DashboardView, {
      global: {
        stubs: {
          AppLayout: { template: '<div><slot /></div>' },
          LoadingSpinner: true,
          Icon: true,
          DateRangePicker: true,
          Select: true,
          ModelDistributionChart: true,
          TokenUsageTrend: true,
          Line: true
        }
      }
    })

    await flushPromises()

    expect(wrapper.findAll('.dashboard-metric')).toHaveLength(8)
    expect(wrapper.findAll('[data-test="dashboard-core-metrics"] .dashboard-metric')).toHaveLength(4)
    expect(wrapper.findAll('[data-test="dashboard-secondary-metrics"] .dashboard-metric')).toHaveLength(4)
    expect(wrapper.get('[data-test="dashboard-workbench-controls"]').findComponent({ name: 'DateRangePicker' }).exists()).toBe(true)
    expect(wrapper.get('[data-test="dashboard-refresh"]').attributes('title')).toBe('common.refresh')
    expect(wrapper.find('.admin-dashboard.passion-ui').exists()).toBe(true)
    expect(wrapper.getComponent({ name: 'TokenUsageTrend' }).props('detailed')).toBe(true)
    expect(wrapper.getComponent({ name: 'ModelDistributionChart' }).props('passion')).toBe(true)
    expect(wrapper.find('[data-test="admin-page-hero"]').exists()).toBe(false)
    expect(wrapper.find('.admin-page-hero').exists()).toBe(false)
    expect(wrapper.find('[data-test="dashboard-user-trend-surface"]').classes()).toContain('p-chart')
    expect(wrapper.text()).toContain('admin.dashboard.userUsageTrend')
    expect(wrapper.text()).not.toContain('admin.dashboard.recentUsage')
  })

  it('uses the shared auto-refresh menu and reloads at the selected interval', async () => {
    vi.useFakeTimers()
    localStorage.removeItem('admin-dashboard-auto-refresh')

    const wrapper = mount(DashboardView, {
      global: {
        stubs: {
          AppLayout: { template: '<div><slot /></div>' },
          LoadingSpinner: true,
          Icon: true,
          DateRangePicker: true,
          Select: true,
          ModelDistributionChart: true,
          TokenUsageTrend: true,
          Line: true
        }
      }
    })

    await flushPromises()
    const initialSnapshotCalls = getSnapshotV2.mock.calls.length
    const autoRefresh = wrapper.get('[data-test="dashboard-auto-refresh"]')
    const autoRefreshButton = autoRefresh.get('button')

    expect(autoRefreshButton.text()).toContain('common.autoRefresh.title')
    expect(autoRefreshButton.classes()).toContain('dashboard-auto-refresh-action')

    await autoRefreshButton.trigger('click')
    expect(autoRefresh.get('[data-test="auto-refresh-menu"]').exists()).toBe(true)
    expect(autoRefresh.get('[data-test="auto-refresh-menu"]').classes()).toContain('admin-action-menu')
    expect(autoRefresh.findAll('[data-test="auto-refresh-interval"]')).toHaveLength(4)
    expect(autoRefresh.findAll('[data-test="auto-refresh-interval"]')
      .map(option => option.attributes('data-interval')))
      .toEqual(['5', '10', '15', '30'])

    await autoRefresh.findAll('[data-test="auto-refresh-interval"]')[1].trigger('click')
    expect(JSON.parse(localStorage.getItem('admin-dashboard-auto-refresh')!).interval_seconds).toBe(10)
    await autoRefresh.get('[data-test="auto-refresh-toggle"]').trigger('click')
    expect(autoRefreshButton.text()).toContain('common.autoRefresh.countdown')
    await autoRefreshButton.trigger('click')

    await vi.advanceTimersByTimeAsync(9_000)
    expect(getSnapshotV2).toHaveBeenCalledTimes(initialSnapshotCalls)

    await vi.advanceTimersByTimeAsync(1_000)
    await flushPromises()
    expect(getSnapshotV2).toHaveBeenCalledTimes(initialSnapshotCalls + 1)

    await autoRefreshButton.trigger('click')
    await autoRefresh.get('[data-test="auto-refresh-toggle"]').trigger('click')
    await vi.advanceTimersByTimeAsync(10_000)
    expect(getSnapshotV2).toHaveBeenCalledTimes(initialSnapshotCalls + 1)

    wrapper.unmount()
    localStorage.removeItem('admin-dashboard-auto-refresh')
    vi.useRealTimers()
  })

  it('labels all cost layers directly and exposes responsive metric groups', async () => {
    const wrapper = mount(DashboardView, {
      global: {
        stubs: {
          AppLayout: { template: '<div><slot /></div>' },
          LoadingSpinner: true,
          Icon: true,
          DateRangePicker: true,
          Select: true,
          ModelDistributionChart: true,
          TokenUsageTrend: true,
          Line: true
        }
      }
    })

    await flushPromises()

    const metricGroups = wrapper.findAll('[data-test="dashboard-core-metrics"], [data-test="dashboard-secondary-metrics"]')
    expect(metricGroups).toHaveLength(2)
    metricGroups.forEach(group => expect(group.classes()).toContain('dashboard-metrics'))

    const cards = wrapper.findAll('.dashboard-metric')
    expect(cards).toHaveLength(8)
    cards.forEach(card => expect(card.find('.p-stat').exists()).toBe(true))
    for (const name of ['today-costs', 'total-costs']) {
      expect(wrapper.get('[data-test="' + name + '"]').findAll('dt').map(label => label.text())).toEqual([
        'admin.dashboard.actualCostLabel', 'admin.dashboard.accountCostLabel', 'admin.dashboard.standardCostLabel'
      ])
    }

    expect(wrapper.get('[data-test="dashboard-filter-row"]').find('.dashboard-date-controls').exists()).toBe(true)
    expect(wrapper.get('[data-test="dashboard-filter-row"]').find('[data-test="dashboard-chart-actions"]').exists()).toBe(true)
    expect(wrapper.get('[data-test="dashboard-chart-actions"]').find('[role=radiogroup]').exists()).toBe(true)
  })

  it('covers a rolling 24-hour range with both partial-hour boundary buckets', async () => {
    vi.useFakeTimers()
    vi.setSystemTime(new Date(2026, 7, 5, 1, 30))
    getUserUsageTrend.mockResolvedValue({
      trend: [
        { date: '2026-08-04 18:00', user_id: 1, username: 'admin', email: '', requests: 1, tokens: 6200, cost: 0, actual_cost: 0 },
        { date: '2026-08-04 19:00', user_id: 1, username: 'admin', email: '', requests: 1, tokens: 400, cost: 0, actual_cost: 0 }
      ],
      start_date: '2026-08-04',
      end_date: '2026-08-05',
      granularity: 'hour'
    })

    mount(DashboardView, {
      global: {
        stubs: {
          AppLayout: { template: '<div><slot /></div>' }, LoadingSpinner: true, Icon: true,
          DateRangePicker: true, Select: true, ModelDistributionChart: true, TokenUsageTrend: true,
        }
      }
    })
    await flushPromises()

    const chartData = lineCapture.props.data as any
    expect(chartData.labels).toHaveLength(25)
    expect(chartData.labels[0]).toBe('2026-08-04 01:00')
    expect(chartData.labels.at(-1)).toBe('2026-08-05 01:00')
    expect(chartData.datasets[0].data[17]).toBe(6200)
    expect(chartData.datasets[0].data[18]).toBe(400)
    expect(chartData.datasets[0].data[0]).toBe(0)
    vi.useRealTimers()
  })

  it('keeps 24 hourly buckets when today is selected', async () => {
    vi.useFakeTimers()
    vi.setSystemTime(new Date(2026, 7, 7, 1, 30))
    getUserUsageTrend.mockResolvedValue({
      trend: [
        { date: '2026-08-07 00:00', user_id: 1, username: 'admin', email: '', requests: 1, tokens: 6200, cost: 0, actual_cost: 0 },
        { date: '2026-08-07 01:00', user_id: 1, username: 'admin', email: '', requests: 1, tokens: 400, cost: 0, actual_cost: 0 }
      ],
      start_date: '2026-08-07',
      end_date: '2026-08-07',
      granularity: 'hour'
    })

    const wrapper = mount(DashboardView, {
      global: {
        stubs: {
          AppLayout: { template: '<div><slot /></div>' },
          LoadingSpinner: true,
          Icon: true,
          DateRangePicker: {
            emits: ['update:startDate', 'update:endDate', 'change'],
            setup(_, { emit }) {
              return () => h('button', {
                'data-test': 'choose-today',
                onClick: () => {
                  emit('update:startDate', '2026-08-07')
                  emit('update:endDate', '2026-08-07')
                  emit('change', {
                    startDate: '2026-08-07',
                    endDate: '2026-08-07',
                    preset: 'today'
                  })
                }
              }, 'today')
            }
          },
          Select: true,
          ModelDistributionChart: true,
          TokenUsageTrend: true
        }
      }
    })
    await flushPromises()

    await wrapper.get('[data-test="choose-today"]').trigger('click')
    await flushPromises()

    const chartData = lineCapture.props.data as any
    expect(chartData.labels).toHaveLength(24)
    expect(chartData.labels[0]).toBe('2026-08-06 02:00')
    expect(chartData.labels.at(-1)).toBe('2026-08-07 01:00')
    vi.useRealTimers()
  })
})
