import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'

import UsageView from '../UsageView.vue'
import Select, { type SelectOption } from '@/components/common/Select.vue'
import DateRangePicker from '@/components/common/DateRangePicker.vue'
import UsageTable from '@/components/admin/usage/UsageTable.vue'
import { PCombobox, PSelect } from '@/components/passion'

const {
  query,
  getStats,
  getDashboardModels,
  getDashboardSnapshotV2,
  listMyErrorRequests,
  listRecentEmptyResponses,
  submitEmptyResponseClaim,
  list,
  getAvailable,
  showError,
  showWarning,
  showSuccess,
  showInfo,
} = vi.hoisted(() => ({
  query: vi.fn(),
  getStats: vi.fn(),
  getDashboardModels: vi.fn(),
  getDashboardSnapshotV2: vi.fn(),
  listMyErrorRequests: vi.fn(),
  listRecentEmptyResponses: vi.fn(),
  submitEmptyResponseClaim: vi.fn(),
  list: vi.fn(),
  getAvailable: vi.fn(),
  showError: vi.fn(),
  showWarning: vi.fn(),
  showSuccess: vi.fn(),
  showInfo: vi.fn(),
}))

const routeState = vi.hoisted(() => ({
  query: {} as Record<string, string | string[]>,
}))

const messages: Record<string, string> = {
  'usage.tokensUnreported': 'Not reported',
  'usage.tokensEstimated': 'Estimated',
  'usage.billedTokens': 'Billed Tokens',
  'usage.billedInputTokens': 'Billed Input Tokens',
  'usage.billedOutputTokens': 'Billed Output Tokens',
  'usage.tokensSourceUnknown': 'Unknown source',
  'usage.billingPendingReview': 'Pending review',
  'usage.billingSettled': 'Settled',
  'usage.tokensSourceUpstream': 'Upstream report',
  'usage.inputTokensSource': 'Input usage source',
  'usage.outputTokensSource': 'Output usage source',
  'admin.dashboard.timeRange': 'Time range',
  'admin.dashboard.granularity': 'Granularity',
  'admin.dashboard.day': 'Day',
  'admin.dashboard.hour': 'Hour',
  'admin.users.columnSettings': 'Columns',
  'admin.usage.group': 'Group',
  'admin.usage.billingType': 'Billing type',
  'admin.usage.billingMode': 'Billing mode',
  'admin.usage.allTypes': 'All types',
  'admin.usage.allBillingTypes': 'All billing types',
  'admin.usage.billingTypeBalance': 'Balance',
  'admin.usage.billingTypeSubscription': 'Subscription',
  'admin.usage.allBillingModes': 'All billing modes',
  'admin.usage.billingModeToken': 'Token',
  'admin.usage.billingModePerRequest': 'Per request',
  'admin.usage.billingModeImage': 'Image',
  'admin.usage.allGroups': 'All groups',
  'admin.usage.allModels': 'All models',
  'usage.allApiKeys': 'All API Keys',
  'usage.errors.allKeys': 'All API Keys',
  'usage.tabs.usage': 'Usage records',
  'usage.tabs.errors': 'Error records',
  'usage.analytics.title': 'Analytics',
  'usage.analytics.expand': 'Show analytics',
  'usage.analytics.collapse': 'Hide analytics',
  'usage.apiKeyFilter': 'API Key',
  'usage.model': 'Model',
  'usage.type': 'Type',
  'usage.ws': 'WS',
  'usage.stream': 'Stream',
  'usage.sync': 'Sync',
  'usage.compactionFilter': 'Request Kind',
  'usage.allCompactionTypes': 'All Requests',
  'usage.compactionOnly': 'Compaction Only',
  'usage.exporting': 'Exporting',
  'usage.exportCsv': 'Export CSV',
  'usage.failedToLoad': 'Failed to load',
  'usage.noDataToExport': 'No data',
  'usage.preparingExport': 'Preparing export',
  'usage.exportSuccess': 'Export success',
  'usage.exportFailed': 'Export failed',
  'usage.exportRateLimited': 'Rate limited',
  'common.refresh': 'Refresh',
  'common.reset': 'Reset',
}

vi.mock('@/api', () => ({
  usageAPI: {
    query,
    getStats,
    getDashboardModels,
    getDashboardSnapshotV2,
    listMyErrorRequests,
    listRecentEmptyResponses,
    submitEmptyResponseClaim,
  },
  keysAPI: {
    list,
  },
  userGroupsAPI: {
    getAvailable,
  },
}))

const appStoreState = vi.hoisted(() => ({
  cachedPublicSettings: { allow_user_view_error_requests: true } as Record<string, unknown>,
}))

vi.mock('@/stores/app', () => ({
  useAppStore: () => ({
    showError, showWarning, showSuccess, showInfo,
    get cachedPublicSettings() {
      return appStoreState.cachedPublicSettings
    },
  }),
}))

vi.mock('vue-router', () => ({
  useRoute: () => routeState,
}))

vi.mock('vue-i18n', async () => {
  const actual = await vi.importActual<typeof import('vue-i18n')>('vue-i18n')
  return {
    ...actual,
    useI18n: () => ({
      t: (key: string) => messages[key] ?? key,
      te: (key: string) => key in messages,
    }),
  }
})

const simpleStub = { template: '<div><slot /></div>' }
const chartStub = { template: '<div />' }

const usageLog = {
  id: 1,
  request_id: 'req-user-export',
  actual_cost: 0.092883,
  total_cost: 0.092883,
  rate_multiplier: 1,
  service_tier: 'priority',
  input_cost: 0.020285,
  output_cost: 0.00303,
  cache_creation_cost: 0.000001,
  cache_read_cost: 0.069568,
  input_tokens: 4057,
  output_tokens: 101,
  cache_creation_tokens: 4,
  cache_read_tokens: 278272,
  cache_creation_5m_tokens: 0,
  cache_creation_1h_tokens: 0,
  image_count: 0,
  image_size: null,
  first_token_ms: 12,
  duration_ms: 345,
  created_at: '2026-03-08T00:00:00Z',
  model: 'gpt-5.4',
  reasoning_effort: null,
  ip_address: '203.0.113.10',
  api_key: { name: 'demo-key' },
  billing_mode: 'token',
  request_type: 'sync',
  stream: false,
  native_compaction_v2: false,
}

function mountUsageView() {
  return mount(UsageView, {
    global: {
      stubs: {
        AppLayout: simpleStub,
        Pagination: true,
        Select: true,
        DateRangePicker: true,
        Icon: true,
        UsageStatsCards: { name: 'UsageStatsCards', props: ['stats'], template: '<div />' },
        UsageTable: { ...chartStub, props: ['columns', 'showUsageDiagnostics', 'showBilledTokens', 'showIpGeoBatch'] },
        UserErrorRequestsTable: { name: 'UserErrorRequestsTable', props: ['rows', 'total', 'loading'], template: '<div />' },
        ModelDistributionChart: chartStub,
        GroupDistributionChart: chartStub,
        EndpointDistributionChart: chartStub,
        TokenUsageTrend: chartStub,
      },
    },
  })
}

async function mountWithAnalytics() {
  const wrapper = mountUsageView()
  await wrapper.get('.usage-chart-toggle').trigger('click')
  await flushPromises()
  return wrapper
}

describe('user UsageView', () => {
  beforeEach(() => {
    localStorage.removeItem('user-usage-analytics-expanded')
    submitEmptyResponseClaim.mockReset()
    routeState.query = {}
    query.mockReset()
    getStats.mockReset()
    getDashboardModels.mockReset()
    getDashboardSnapshotV2.mockReset()
    listMyErrorRequests.mockReset()
    listRecentEmptyResponses.mockReset()
    list.mockReset()
    getAvailable.mockReset()
    showError.mockReset()
    showWarning.mockReset()
    showSuccess.mockReset()
    showInfo.mockReset()

    query.mockResolvedValue({ items: [usageLog], total: 1, pages: 1 })
    getStats.mockResolvedValue({
      total_requests: 1,
      total_input_tokens: 10,
      total_output_tokens: 20,
      total_cache_tokens: 0,
      total_tokens: 30,
      total_cost: 0.1,
      total_actual_cost: 0.08,
      average_duration_ms: 12,
      endpoints: [],
      upstream_endpoints: [],
      endpoint_paths: [],
    })
    getDashboardModels.mockResolvedValue({
      models: [{ model: 'gpt-5.4', requests: 1, input_tokens: 10, output_tokens: 20, cache_creation_tokens: 0, cache_read_tokens: 0, total_tokens: 30, cost: 0.1, actual_cost: 0.08 }],
      start_date: '2026-03-08',
      end_date: '2026-03-08',
    })
    getDashboardSnapshotV2.mockResolvedValue({
      generated_at: '2026-03-08T00:00:00Z',
      start_date: '2026-03-08',
      end_date: '2026-03-08',
      granularity: 'hour',
      trend: [],
      groups: [],
    })
    listMyErrorRequests.mockResolvedValue({ items: [], total: 0, page: 1, page_size: 20, pages: 0 })
    listRecentEmptyResponses.mockResolvedValue({ items: [], total: 0, page: 1, page_size: 20, pages: 0 })
    list.mockResolvedValue({ items: [{ id: 1, name: 'demo-key' }], total: 1, page: 1, page_size: 100, pages: 1 })
    getAvailable.mockResolvedValue([{ id: 1, name: 'default' }])
  })

  it('groups tabs, filters and record actions in one bar outside the collapsible fields', async () => {
    const wrapper = mountUsageView()
    await flushPromises()
    const bar = wrapper.get('.usage-record-filter-panel[data-layout="bar"]')
    const header = bar.get('.p-filter-panel-header')
    expect(header.get('[data-testid="usage-record-tabs"]').findAll('button')).toHaveLength(3)
    const actions = header.get('.p-filter-panel-actions')
    expect(actions.get('[aria-label="Reset"]')).toBeTruthy()
    expect(actions.get('[aria-label="Export CSV"]')).toBeTruthy()
    expect(actions.get('[data-testid="usage-column-settings"]')).toBeTruthy()
    expect(actions.get('[aria-label="Refresh"]')).toBeTruthy()
    expect(bar.get('.p-filter-panel-content .usage-log-filters')).toBeTruthy()
    expect(bar.find('.usage-records-surface').exists()).toBe(false)
    expect(wrapper.get('.usage-records-surface')).toBeTruthy()
    wrapper.unmount()
  })

  it('keeps only navigation and refresh on the unfiltered tab and restores filters on return', async () => {
    const wrapper = mountUsageView()
    await flushPromises()
    const bar = wrapper.get('.usage-record-filter-panel')
    const toggle = bar.get('.p-filter-panel-toggle')
    await toggle.trigger('click')
    const expanded = toggle.attributes('aria-expanded')
    await wrapper.get('[data-testid="empty-response-tab"]').trigger('click')
    await flushPromises()
    expect(bar.find('.p-filter-panel-toggle').exists()).toBe(false)
    expect(bar.find('.p-filter-panel-content').exists()).toBe(false)
    expect(bar.find('.p-filter-panel-actions').exists()).toBe(false)
    expect(wrapper.get('.usage-claim-heading [aria-label="Refresh"]')).toBeTruthy()
    await bar.get('[data-testid="usage-record-tabs"] button').trigger('click')
    expect(bar.get('.p-filter-panel-toggle').attributes('aria-expanded')).toBe(expanded)
    expect(bar.get('.usage-log-filters')).toBeTruthy()
    wrapper.unmount()
  })

  it('shares model options with analytics and loads collapsed statistics only on demand', async () => {
    const wrapper = mountUsageView()
    await flushPromises()
    expect(query).toHaveBeenCalledTimes(1)
    expect(getStats).not.toHaveBeenCalled()
    expect(getDashboardModels).not.toHaveBeenCalled()
    expect(getDashboardSnapshotV2).not.toHaveBeenCalled()
    const model = wrapper.findAllComponents(PCombobox)[0]
    model.vm.$emit('update:open', true)
    await flushPromises()
    expect(getDashboardModels).toHaveBeenCalledTimes(1)
    expect(getStats).not.toHaveBeenCalled()
    const toggle = wrapper.get('.usage-chart-toggle')
    for (let i = 0; i < 3; i++) await toggle.trigger('click')
    await flushPromises()
    expect(getDashboardModels).toHaveBeenCalledTimes(1)
    expect(getStats).toHaveBeenCalledTimes(1)
    expect(getDashboardSnapshotV2).toHaveBeenCalledTimes(1)
    wrapper.unmount()
  })

  it('reuses pending and empty lists, resets errors once and refreshes only recent empty responses', async () => {
    const wrapper = await mountWithAnalytics()
    const [logs, errors, empty] = wrapper.findAll('[data-testid="usage-record-tabs"] button')
    let resolveFirst!: (result: unknown) => void
    listMyErrorRequests.mockReturnValueOnce(new Promise(resolve => { resolveFirst = resolve }))
    await errors.trigger('click')
    await logs.trigger('click')
    await errors.trigger('click')
    expect(listMyErrorRequests).toHaveBeenCalledTimes(1)
    resolveFirst({ items: [], total: 0 })
    await flushPromises()
    await empty.trigger('click')
    await flushPromises()
    await errors.trigger('click')
    expect(listMyErrorRequests).toHaveBeenCalledTimes(1)
    await wrapper.get('[aria-label="Reset"]').trigger('click')
    await flushPromises()
    expect(listMyErrorRequests).toHaveBeenCalledTimes(2)
    expect(query).toHaveBeenCalledTimes(1)
    await empty.trigger('click')
    expect(listRecentEmptyResponses).toHaveBeenCalledTimes(1)
    getStats.mockClear()
    getDashboardModels.mockClear()
    getDashboardSnapshotV2.mockClear()
    await wrapper.get('[aria-label="Refresh"]').trigger('click')
    await flushPromises()
    expect(listRecentEmptyResponses).toHaveBeenCalledTimes(2)
    expect(listMyErrorRequests).toHaveBeenCalledTimes(2)
    expect(query).toHaveBeenCalledTimes(1)
    expect(getStats).not.toHaveBeenCalled()
    expect(getDashboardModels).not.toHaveBeenCalled()
    expect(getDashboardSnapshotV2).not.toHaveBeenCalled()
    await logs.trigger('click')
    expect(query).toHaveBeenCalledTimes(2)
    wrapper.unmount()
  })

  it('honors Retry-After across tabs and waits for an explicit retry', async () => {
    vi.useFakeTimers({ toFake: ['Date', 'setInterval', 'clearInterval'] })
    query.mockRejectedValueOnce({ status: 429, code: 'RATE_LIMITED', retry_after_seconds: 2 })
    const wrapper = mountUsageView()
    try {
      await flushPromises()
      expect(wrapper.text()).toContain('usage.retryAfter')
      expect(wrapper.get('[aria-label="Refresh"]').attributes('disabled')).toBeDefined()
      await wrapper.get('[data-testid="empty-response-tab"]').trigger('click')
      await wrapper.get('.usage-chart-toggle').trigger('click')
      expect(getStats).not.toHaveBeenCalled()
      await vi.advanceTimersByTimeAsync(2000)
      expect(listRecentEmptyResponses).not.toHaveBeenCalled()
      await wrapper.get('.usage-records-section .p-error-state button').trigger('click')
      await flushPromises()
      expect(listRecentEmptyResponses).toHaveBeenCalledTimes(1)
      expect(query).toHaveBeenCalledTimes(1)
    } finally {
      wrapper.unmount()
      vi.useRealTimers()
    }
  })

  it('uses shared Passion selectors for standard usage filters', async () => {
    const wrapper = mountUsageView()
    await flushPromises()

    expect(wrapper.findAllComponents(Select)).toHaveLength(0)
    expect(wrapper.findAllComponents(PSelect).length).toBeGreaterThanOrEqual(5)
    expect(wrapper.findAllComponents(PCombobox)).toHaveLength(2)
    await wrapper.get('[data-testid="usage-record-tabs"] button:nth-child(2)').trigger('click')
    await flushPromises()
    expect(wrapper.findAllComponents(Select)).toHaveLength(0)
    expect(wrapper.findAllComponents(PCombobox)).toHaveLength(1)
    expect(wrapper.findAllComponents(PCombobox).some(select => select.props('allowCustom') && select.props('clearable'))).toBe(true)
    wrapper.unmount()
  })

  it('shows capped server quotes on mobile and desktop without input tiers or refund fallbacks', async () => {
    const quoted = {
      usage_log_id: 42, model: 'claude-opus-4-6', api_key_name: 'cc-key', group_name: 'cc',
      inbound_endpoint: '/v1/messages', actual_cost: 12.5, input_tokens: 1234,
      output_tokens: 0, cache_tokens: 278766, total_tokens: 280000, refunded_amount: 0,
      status: 'claimable', reason_code: 'pure_empty', created_at: '2026-10-17T00:00:00Z',
      estimated_refund: 5,
    }
    listRecentEmptyResponses.mockResolvedValue({
      items: [quoted, { ...quoted, usage_log_id: 43, estimated_refund: undefined },
        { ...quoted, usage_log_id: 44, estimated_refund: 0 },
        { ...quoted, usage_log_id: 45, status: 'compensated', estimated_refund: 8.75, refunded_amount: 8.75 }],
      total: 4, page: 1, page_size: 20, pages: 1,
    })
    const wrapper = mountUsageView()
    await flushPromises()
    await wrapper.get('[data-testid="empty-response-tab"]').trigger('click')
    await flushPromises()

    const mobile = wrapper.get('[data-testid="empty-response-mobile-card-42"]')
    expect(mobile.text()).toContain('$5.000000')
    expect(mobile.text()).not.toContain('usage.emptyResponse.compensationRate')
    expect(mobile.text()).not.toContain('usage.emptyResponse.compensationInputTokens')
    expect(wrapper.get('[data-testid="empty-response-table"]').text()).toContain('$5.000000')
    expect(wrapper.get('.usage-claim-rules').findAll('dd')).toHaveLength(4)
    expect(wrapper.get('.usage-claim-rules').text()).toContain('usage.emptyResponse.bulk.capValue')
    expect(wrapper.get('[data-testid="claim-empty-response-mobile-42"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="claim-empty-response-mobile-43"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="claim-empty-response-mobile-44"]').exists()).toBe(false)
    expect(wrapper.get('[data-testid="empty-response-mobile-card-45"]').text()).toContain('$8.750000')
    expect(wrapper.get('[data-testid="empty-response-table"]').text()).toContain('$8.750000')
  })

  it.each([
    [{ status: 429, code: 'RATE_LIMITED', retry_after_seconds: 2 }, 'usage.retryAfter', true],
    [{ status: 429, reason: 'EMPTY_RESPONSE_CLAIM_DAILY_LIMIT_EXCEEDED' }, 'usage.emptyResponse.dailyLimitReached', false],
  ] as const)('does not confuse throttling with the daily quota: %o', async (failure, message, limited) => {
    listRecentEmptyResponses.mockResolvedValue({
      items: [{ usage_log_id: 42, status: 'claimable', estimated_refund: 1, created_at: usageLog.created_at }],
      total: 1, page: 1, page_size: 20,
    })
    submitEmptyResponseClaim.mockRejectedValueOnce(failure)
    const wrapper = mountUsageView()
    await wrapper.get('[data-testid="empty-response-tab"]').trigger('click')
    await flushPromises()
    const claim = '[data-testid="claim-empty-response-mobile-42"]'
    expect(wrapper.text()).not.toContain('reasonCode.undefined')
    await wrapper.get(claim).trigger('click')
    await flushPromises()
    expect(submitEmptyResponseClaim).toHaveBeenCalledTimes(1)
    expect(showWarning).toHaveBeenCalledWith(message)
    expect(wrapper.find(claim).exists()).toBe(limited)
    if (limited) expect(wrapper.get(claim).attributes('disabled')).toBeDefined()
    wrapper.unmount()
  })

  it('invalidates the summary when the key changes and recovers on refresh', async () => {
    const wrapper = await mountWithAnalytics()
    const cards = () => wrapper.findComponent({ name: 'UsageStatsCards' })
    expect(cards().props('stats').total_actual_cost).toBe(0.08)

    let rejectStats!: (error: Error) => void
    getStats.mockReturnValueOnce(new Promise((_, reject) => { rejectStats = reject }))
    const select = wrapper.findAllComponents(PSelect).find((item) =>
      item.props('options').some((option: SelectOption) => option.label === 'All API Keys')
    )!
    select.vm.$emit('update:modelValue', 1)
    await flushPromises()
    expect(cards().exists()).toBe(false)

    rejectStats(new Error('timeout'))
    await flushPromises()
    expect(wrapper.text()).toContain('usage.statsUnavailable')
    getStats.mockResolvedValueOnce({ total_actual_cost: 0 })
    await wrapper.get('button[aria-label="Refresh"]').trigger('click')
    await flushPromises()
    expect(cards().props('stats').total_actual_cost).toBe(0)
    wrapper.unmount()
  })

  it('only accepts the current error page response and loading state', async () => {
    const wrapper = mountUsageView()
    await flushPromises()
    let resolveFirst!: (result: unknown) => void
    let rejectSecond!: (error: Error) => void
    let resolveLatest!: (result: unknown) => void
    listMyErrorRequests
      .mockReturnValueOnce(new Promise((resolve) => { resolveFirst = resolve }))
      .mockReturnValueOnce(new Promise((_, reject) => { rejectSecond = reject }))
      .mockReturnValueOnce(new Promise((resolve) => { resolveLatest = resolve }))
    await wrapper.findAll('button').find((button) => button.text() === 'Error records')!.trigger('click')
    const table = wrapper.getComponent({ name: 'UserErrorRequestsTable' })
    table.vm.$emit('update:page', 2)
    table.vm.$emit('update:page', 3)
    rejectSecond(new Error('obsolete request'))
    await flushPromises()
    expect(table.props('loading')).toBe(true)
    expect(showError).not.toHaveBeenCalled()

    resolveLatest({ items: [{ id: 3 }], total: 55 })
    await flushPromises()
    resolveFirst({ items: [{ id: 1 }], total: 10 })
    await flushPromises()
    expect(table.props()).toMatchObject({ rows: [{ id: 3 }], total: 55, loading: false })
    wrapper.unmount()
  })

  it('retries failed records in isolation and keeps the selected summary', async () => {
    query.mockRejectedValueOnce(new Error('Unavailable'))
    const wrapper = await mountWithAnalytics()
    const retry = wrapper.get('.usage-records-section .p-error-state button')
    expect(wrapper.get('.usage-records-section').text()).toContain('Failed to load')
    await retry.trigger('click')
    await flushPromises()
    expect(query).toHaveBeenCalledTimes(2)
    expect(getStats).toHaveBeenCalledTimes(1)
    expect(wrapper.find('.usage-records-section .p-error-state').exists()).toBe(false)
    wrapper.unmount()
  })

  it('loads logs, stats, model stats, and snapshot after expanding analytics', async () => {
    const wrapper = await mountWithAnalytics()

	expect(wrapper.get('[data-testid="usage-stats-grid"]')).toBeTruthy()
	expect(wrapper.findComponent(UsageTable).props('showUsageDiagnostics')).toBe(false)
	expect(wrapper.findComponent(UsageTable).props('showBilledTokens')).toBe(true)
    expect(wrapper.getComponent(UsageTable).props('showIpGeoBatch')).toBe(false)
	expect(wrapper.findComponent(UsageTable).props('columns')).toContainEqual(expect.objectContaining({ key: 'tokens', label: 'Billed Tokens' }))
	expect(wrapper.findComponent(UsageTable).props('columns').map((column: { key: string }) => column.key)).toContain('latency')
    expect(query).toHaveBeenCalled()
    expect(getStats).toHaveBeenCalled()
    expect(getDashboardModels).toHaveBeenCalled()
    expect(getDashboardSnapshotV2).toHaveBeenCalledWith(expect.objectContaining({
      include_trend: true,
      include_model_stats: false,
      include_group_stats: true,
    }))
    expect(list).toHaveBeenCalledTimes(1)
    expect(list).toHaveBeenCalledWith(1, 100)
    expect(getAvailable).toHaveBeenCalled()
  })

  it('starts collapsed on every visit, even with a legacy saved expansion', async () => {
    localStorage.setItem('user-usage-analytics-expanded', '1')
    const wrapper = mountUsageView()
    await flushPromises()

    const panel = wrapper.get('[data-testid="usage-analytics-panel"]')
    const toggle = panel.get('.usage-chart-toggle')
    const content = panel.get<HTMLElement>('#usage-analytics-content')
    expect(toggle.attributes('aria-controls')).toBe(content.attributes('id'))
    expect(content.find('[data-testid="usage-stats-grid"]').exists()).toBe(false)
    expect(content.element.style.display).toBe('none')
    expect(panel.get('.usage-range-bar').isVisible()).toBe(true)
    expect(wrapper.get('.usage-records-section').isVisible()).toBe(true)
    expect(toggle.attributes('aria-expanded')).toBe('false')
    expect(panel.classes()).not.toContain('usage-analytics-expanded')
    expect(getStats).not.toHaveBeenCalled()
    expect(getDashboardModels).not.toHaveBeenCalled()
    expect(getDashboardSnapshotV2).not.toHaveBeenCalled()

    await toggle.trigger('click')
    await flushPromises()
    expect(content.find('[data-testid="usage-stats-grid"]').exists()).toBe(true)
    expect(toggle.attributes('aria-expanded')).toBe('true')
    expect(panel.classes()).toContain('usage-analytics-expanded')
    expect(content.element.style.display).not.toBe('none')
    await toggle.trigger('click')
    expect(content.element.style.display).toBe('none')
    await toggle.trigger('click')
    expect(toggle.attributes('aria-expanded')).toBe('true')

    wrapper.unmount()

    const restoredWrapper = mountUsageView()
    await flushPromises()
    const restoredToggle = restoredWrapper.get('.usage-chart-toggle')
    const restoredContent = restoredWrapper.get<HTMLElement>('#usage-analytics-content')
    expect(restoredToggle.attributes('aria-expanded')).toBe('false')
    expect(restoredContent.element.style.display).toBe('none')
    expect(getStats).toHaveBeenCalledTimes(1)
    expect(getDashboardSnapshotV2).toHaveBeenCalledTimes(1)
    restoredWrapper.unmount()
    localStorage.removeItem('user-usage-analytics-expanded')
  })

  it('shows a compact analytics empty state when the selected period has no usage', async () => {
    localStorage.removeItem('user-usage-analytics-expanded')
    getStats.mockResolvedValue({
      // The summary endpoint can still have totals while the chart buckets
      // are empty for the selected range. The page should keep the analytics
      // area compact in that case.
      total_requests: 8,
      total_input_tokens: 240,
      total_output_tokens: 160,
      total_cache_tokens: 80,
      total_tokens: 400,
      total_cost: 0.08,
      total_actual_cost: 0.04,
      average_duration_ms: 0,
      endpoints: [],
      upstream_endpoints: [],
      endpoint_paths: [],
    })
    getDashboardModels.mockResolvedValue({ models: [] })
    getDashboardSnapshotV2.mockResolvedValue({ trend: [], groups: [] })

    const wrapper = mountUsageView()
    await flushPromises()
    await wrapper.get('.usage-chart-toggle').trigger('click')
    await flushPromises()

    expect(wrapper.get('.usage-analytics-empty').text()).toContain('common.noData')
    expect(wrapper.find('.usage-chart-granularity').exists()).toBe(false)
    wrapper.unmount()
    localStorage.removeItem('user-usage-analytics-expanded')
  })

  it('uses one unified segmented surface for all usage record tabs', async () => {
    const wrapper = mountUsageView()
    await flushPromises()

    const tabs = wrapper.get('[data-testid="usage-record-tabs"]')
    expect(tabs.classes()).toContain('usage-record-tabs-segmented')
    expect(tabs.findAll('button.tab')).toHaveLength(3)
    expect(tabs.findAll('button[aria-pressed="true"]')).toHaveLength(1)

    await tabs.findAll('button.tab')[1].trigger('click')
    expect(tabs.find('button[aria-pressed="true"]').text()).toContain('Error records')

    await tabs.findAll('button.tab')[2].trigger('click')
    expect(tabs.findAll('button[aria-pressed="true"]')).toHaveLength(1)
  })

  it('uses the date range from a dashboard day link', async () => {
    routeState.query = {
      start_date: '2026-07-19',
      end_date: '2026-07-19',
    }

    mountUsageView()
    await flushPromises()

    expect(query).toHaveBeenCalledWith(
      expect.objectContaining({
        start_date: '2026-07-19',
        end_date: '2026-07-19',
      }),
      expect.anything(),
    )
  })

  it('includes API keys after the first page in both record filters and queries by the selected key', async () => {
    const firstPageKeys = Array.from({ length: 100 }, (_, index) => ({
      id: index + 1,
      name: `key-${index + 1}`,
    }))
    const laterKey = { id: 101, name: 'key-from-second-page' }
    list
      .mockResolvedValueOnce({ items: firstPageKeys, total: 101, page: 1, page_size: 100, pages: 2 })
      .mockResolvedValueOnce({ items: [laterKey], total: 101, page: 2, page_size: 100, pages: 2 })

    const wrapper = mountUsageView()
    await flushPromises()

    expect(list.mock.calls).toEqual([[1, 100], [2, 100]])
    const usageKeySelect = wrapper.findAllComponents(PSelect).find((select) =>
      select.props('options').some((option: SelectOption) => option.label === 'All API Keys')
    )!
    expect(usageKeySelect.props('options')).toHaveLength(102)
    expect(usageKeySelect.props('options')).toContainEqual({ value: laterKey.id, label: laterKey.name })

    query.mockClear()
    usageKeySelect.vm.$emit('update:modelValue', laterKey.id)
    await flushPromises()

    expect(query).toHaveBeenCalledWith(
      expect.objectContaining({ api_key_id: laterKey.id, page: 1 }),
      expect.anything()
    )

    await wrapper.findAll('button').find((button) => button.text() === 'Error records')!.trigger('click')
    await flushPromises()

    const errorKeySelect = wrapper.findAllComponents(PSelect).find((select) =>
      select.props('options').some((option: SelectOption) => option.label === 'All API Keys')
    )!
    expect(errorKeySelect.props('options')).toHaveLength(102)
    expect(errorKeySelect.props('options')).toContainEqual({ value: laterKey.id, label: laterKey.name })

    listMyErrorRequests.mockClear()
    errorKeySelect.vm.$emit('update:modelValue', laterKey.id)
    await flushPromises()

    expect(listMyErrorRequests).toHaveBeenCalledWith(
      expect.objectContaining({ api_key_id: laterKey.id, page: 1 })
    )
    expect(list).toHaveBeenCalledTimes(2)
    wrapper.unmount()
  })

  it('does not request another API key page when the user has no keys', async () => {
    list.mockResolvedValue({ items: [], total: 0, page: 1, page_size: 100, pages: 0 })

    const wrapper = mountUsageView()
    await flushPromises()

    expect(list.mock.calls).toEqual([[1, 100]])
    const keySelect = wrapper.findAllComponents(PSelect).find((select) =>
      select.props('options').some((option: SelectOption) => option.label === 'All API Keys')
    )!
    expect(keySelect.props('options')).toHaveLength(1)
    expect(keySelect.props('options')[0]).toMatchObject({ label: 'All API Keys' })
    expect(getAvailable).toHaveBeenCalled()
    wrapper.unmount()
  })

  it('stops loading API keys when a later page is empty despite an outdated page count', async () => {
    const firstPageKeys = Array.from({ length: 100 }, (_, index) => ({
      id: index + 1,
      name: `key-${index + 1}`,
    }))
    list
      .mockResolvedValueOnce({ items: firstPageKeys, total: 201, page: 1, page_size: 100, pages: 3 })
      .mockResolvedValueOnce({ items: [], total: 201, page: 2, page_size: 100, pages: 3 })

    const wrapper = mountUsageView()
    await flushPromises()

    expect(list.mock.calls).toEqual([[1, 100], [2, 100]])
    const keySelect = wrapper.findAllComponents(PSelect).find((select) =>
      select.props('options').some((option: SelectOption) => option.label === 'All API Keys')
    )!
    expect(keySelect.props('options')).toHaveLength(101)
    expect(keySelect.props('options')).toContainEqual({ value: 100, label: 'key-100' })
    wrapper.unmount()
  })

  it('propagates and resets the native compaction filter across page requests', async () => {
    const wrapper = await mountWithAnalytics()

    expect((wrapper.vm as any).compactionOptions).toEqual([
      { value: null, label: 'All Requests' },
      { value: true, label: 'Compaction Only' },
    ])

    query.mockClear()
    getStats.mockClear()
    getDashboardModels.mockClear()
    getDashboardSnapshotV2.mockClear()

    const compactionSelect = wrapper.findAllComponents(PSelect).find(select =>
      select.props('options').some((option: SelectOption) => option.label === 'Compaction Only')
    )!
    const onlyCompaction = compactionSelect.props('options').find((option: SelectOption) => option.label === 'Compaction Only')!
    compactionSelect.vm.$emit('update:modelValue', onlyCompaction.value)
    await flushPromises()

    expect(query).toHaveBeenCalledWith(
      expect.objectContaining({ native_compaction_v2: true }),
      expect.anything()
    )
    expect(getStats).toHaveBeenCalledWith(expect.objectContaining({ native_compaction_v2: true }))
    expect(getDashboardModels).toHaveBeenCalledWith(expect.objectContaining({ native_compaction_v2: true }))
    expect(getDashboardSnapshotV2).toHaveBeenCalledWith(expect.objectContaining({ native_compaction_v2: true }))

    query.mockClear()
    getStats.mockClear()
    getDashboardModels.mockClear()
    getDashboardSnapshotV2.mockClear()

    const allRequests = compactionSelect.props('options').find((option: SelectOption) => option.label === 'All Requests')!
    compactionSelect.vm.$emit('update:modelValue', allRequests.value)
    await flushPromises()

    expect((wrapper.vm as any).filters.native_compaction_v2).toBeNull()
    expect(query).toHaveBeenCalledWith(
      expect.objectContaining({ native_compaction_v2: null }),
      expect.anything()
    )
    expect(getStats).toHaveBeenCalledWith(expect.objectContaining({ native_compaction_v2: null }))
    expect(getDashboardModels).toHaveBeenCalledWith(expect.objectContaining({ native_compaction_v2: null }))
    expect(getDashboardSnapshotV2).toHaveBeenCalledWith(expect.objectContaining({ native_compaction_v2: null }))
  })

  it('exports csv with current filters and without admin-only fields', async () => {
    const wrapper = mountUsageView()
    await flushPromises()
    ;(wrapper.vm as any).filters.native_compaction_v2 = true

    let exportedBlob: Blob | null = null
    let csvContent = ''
    const OriginalBlob = globalThis.Blob
    vi.stubGlobal('Blob', vi.fn((parts: BlobPart[], options?: BlobPropertyBag) => {
      csvContent = parts.map((part) => String(part)).join('')
      return new OriginalBlob(parts, options)
    }))
    const originalCreateObjectURL = window.URL.createObjectURL
    const originalRevokeObjectURL = window.URL.revokeObjectURL
    window.URL.createObjectURL = vi.fn((blob: Blob | MediaSource) => {
      exportedBlob = blob as Blob
      return 'blob:usage-export'
    }) as typeof window.URL.createObjectURL
    window.URL.revokeObjectURL = vi.fn(() => {}) as typeof window.URL.revokeObjectURL
    const clickSpy = vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(() => {})

    await (wrapper.vm as any).exportToCSV()

    expect(exportedBlob).not.toBeNull()
    expect(query).toHaveBeenCalledWith(expect.objectContaining({
      page_size: 1000,
      sort_by: 'created_at',
      sort_order: 'desc',
      native_compaction_v2: true,
    }))
    expect(clickSpy).toHaveBeenCalled()
    expect(showSuccess).toHaveBeenCalled()
    expect(csvContent.startsWith('\uFEFF')).toBe(true)
    expect(csvContent.slice(1)).toBe([
      'Time,API Key Name,Model,Reasoning Effort,Inbound Endpoint,IP Address,Type,Billing Mode,Billed Input Tokens,Billed Output Tokens,Cache Read Tokens,Cache Creation Tokens,Rate Multiplier,Billed Cost,Original Cost,First Token (ms),Duration (ms),Billing Status,Compensated Cost,Net Charge,Request Status',
      '2026-03-08T00:00:00Z,demo-key,gpt-5.4,-,,203.0.113.10,Sync,Token,4057,101,278272,4,1,0.09288300,0.09288300,12,345,Settled,0.00000000,0.09288300,unknown',
    ].join('\n'))
    expect(csvContent).toContain('IP Address')
    expect(csvContent).toContain('203.0.113.10')
    expect(csvContent).toContain('Billed Cost')
    expect(csvContent).toContain('Original Cost')
    expect(csvContent).not.toContain('Upstream Endpoint')
    expect(csvContent).not.toContain('account_cost')
    expect(csvContent).not.toContain('account_rate_multiplier')

    window.URL.createObjectURL = originalCreateObjectURL
    window.URL.revokeObjectURL = originalRevokeObjectURL
    vi.unstubAllGlobals()
    clickSpy.mockRestore()
  })

  it('exports settled billed quantities independently of measurement provenance and keeps pending quantities blank', async () => {
    query.mockResolvedValue({ items: [
      { ...usageLog, input_tokens: 0, input_tokens_source: 'unreported', output_tokens: 5071, output_tokens_source: 'estimated' },
      { ...usageLog, id: 2, input_tokens: 0, input_tokens_source: 'upstream', output_tokens_source: 'upstream' },
      { ...usageLog, id: -42, billing_status: 'pending_review', billing_pending_reason: 'upstream_usage_missing', input_tokens: 0, output_tokens: 0, input_tokens_source: 'unreported', output_tokens_source: 'unreported', actual_cost: 0, total_cost: 0 },
      { ...usageLog, id: 4, request_status: 'interrupted', input_tokens: 0, output_tokens: 0, input_tokens_source: 'unknown', output_tokens_source: 'unknown', input_tokens_known: false, output_tokens_known: false, actual_cost: 6, compensated_cost: 2.75, net_actual_cost: 3.25 },
      { ...usageLog, id: 5, input_tokens: 136, output_tokens: 71, input_tokens_source: 'unreported', output_tokens_source: 'unknown', input_tokens_known: false, output_tokens_known: false },
    ], total: 5, pages: 1 })
    const wrapper = mountUsageView()
    await flushPromises()
    let csvContent = ''
    const OriginalBlob = globalThis.Blob
    vi.stubGlobal('Blob', vi.fn((parts: BlobPart[], options?: BlobPropertyBag) => {
      csvContent = parts.map(String).join('')
      return new OriginalBlob(parts, options)
    }))
    const originalCreateObjectURL = window.URL.createObjectURL
    const originalRevokeObjectURL = window.URL.revokeObjectURL
    window.URL.createObjectURL = vi.fn(() => 'blob:usage-export')
    window.URL.revokeObjectURL = vi.fn()
    const clickSpy = vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(() => {})
    try {
      await (wrapper.vm as any).exportToCSV()
      const [headers, missing, measured, pending, interrupted, partial] = csvContent.slice(1).split('\n').map(line => line.split(','))
      const inputIndex = headers.indexOf('Billed Input Tokens')
      const outputIndex = headers.indexOf('Billed Output Tokens')
      expect(inputIndex).toBeGreaterThan(-1)
      expect(outputIndex).toBeGreaterThan(-1)
      expect(missing[inputIndex]).toBe('0')
      expect(measured[inputIndex]).toBe('0')
      expect(missing[outputIndex]).toBe('5071')
      expect(headers).not.toContain('Input Usage Source')
      expect(headers).not.toContain('Output Usage Source')
      expect(csvContent).not.toContain('Estimated')
      expect(csvContent).not.toContain('Upstream report')
      expect(pending[inputIndex]).toBe('')
      expect(pending[outputIndex]).toBe('')
      expect(pending[headers.indexOf('Billing Status')]).toBe('Pending review')
      expect(pending[headers.indexOf('Billed Cost')]).toBe('Pending review')
      expect(pending[headers.indexOf('Original Cost')]).toBe('Pending review')
      expect(interrupted[inputIndex]).toBe('0')
      expect(interrupted[outputIndex]).toBe('0')
      expect(partial[inputIndex]).toBe('136')
      expect(partial[outputIndex]).toBe('71')
      expect(interrupted[headers.indexOf('Compensated Cost')]).toBe('2.75000000')
      expect(interrupted[headers.indexOf('Net Charge')]).toBe('3.25000000')
      expect(interrupted[headers.indexOf('Request Status')]).toBe('interrupted')
    } finally {
      window.URL.createObjectURL = originalCreateObjectURL
      window.URL.revokeObjectURL = originalRevokeObjectURL
      vi.unstubAllGlobals()
      clickSpy.mockRestore()
      wrapper.unmount()
    }
  })

  it('keeps formula-injection protection for dangerous exported values', async () => {
    query.mockResolvedValue({
      items: [{ ...usageLog, api_key: { name: '-1+1' } }],
      total: 1,
      pages: 1,
    })
    const wrapper = mountUsageView()
    await flushPromises()

    let csvContent = ''
    const OriginalBlob = globalThis.Blob
    vi.stubGlobal('Blob', vi.fn((parts: BlobPart[], options?: BlobPropertyBag) => {
      csvContent = parts.map((part) => String(part)).join('')
      return new OriginalBlob(parts, options)
    }))
    const originalCreateObjectURL = window.URL.createObjectURL
    const originalRevokeObjectURL = window.URL.revokeObjectURL
    window.URL.createObjectURL = vi.fn(() => 'blob:usage-export') as typeof window.URL.createObjectURL
    window.URL.revokeObjectURL = vi.fn(() => {}) as typeof window.URL.revokeObjectURL
    const clickSpy = vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(() => {})

    await (wrapper.vm as any).exportToCSV()

    expect(csvContent).toContain(',"\'-1+1",gpt-5.4,-,')
    expect(showSuccess).toHaveBeenCalled()

    window.URL.createObjectURL = originalCreateObjectURL
    window.URL.revokeObjectURL = originalRevokeObjectURL
    vi.unstubAllGlobals()
    clickSpy.mockRestore()
    wrapper.unmount()
  })

  it('keeps the initial filters, sort, and filename while exporting multiple pages', async () => {
    const pageResponse = { items: [usageLog], total: 1001, pages: 2 }
    query.mockResolvedValue(pageResponse)
    const wrapper = mountUsageView()
    await flushPromises()

    const datePicker = wrapper.findComponent(DateRangePicker)
    datePicker.vm.$emit('change', { startDate: '2026-03-01', endDate: '2026-03-08', preset: null })
    await flushPromises()

    let resolveFirstPage!: (value: typeof pageResponse) => void
    const firstPage = new Promise<typeof pageResponse>((resolve) => { resolveFirstPage = resolve })
    query.mockClear()
    query.mockImplementation((params, options) =>
      !options && params.page === 1 ? firstPage : Promise.resolve(pageResponse)
    )
    const originalCreateObjectURL = window.URL.createObjectURL
    const originalRevokeObjectURL = window.URL.revokeObjectURL
    window.URL.createObjectURL = vi.fn(() => 'blob:usage-export')
    window.URL.revokeObjectURL = vi.fn()
    let filename = ''
    const clickSpy = vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(function () {
      filename = this.download
    })

    try {
      await wrapper.findAll('button').find((button) => button.text() === 'Export CSV')!.trigger('click')
      const initialParams = { ...query.mock.calls[0][0] }
      expect(initialParams).toMatchObject({
        page: 1, page_size: 1000, start_date: '2026-03-01', end_date: '2026-03-08',
        sort_by: 'created_at', sort_order: 'desc',
      })

      const keySelect = wrapper.findAllComponents(PSelect).find((select) =>
        select.props('options').some((option: SelectOption) => option.label === 'All API Keys')
      )!
      keySelect.vm.$emit('update:modelValue', 1)
      datePicker.vm.$emit('change', { startDate: '2026-04-01', endDate: '2026-04-08', preset: null })
      wrapper.findComponent(UsageTable).vm.$emit('sort', 'actual_cost', 'asc')
      await flushPromises()
      expect(query).toHaveBeenCalledWith(expect.objectContaining({
        api_key_id: 1, start_date: '2026-04-01', end_date: '2026-04-08',
        sort_by: 'actual_cost', sort_order: 'asc',
      }), expect.anything())

      resolveFirstPage(pageResponse)
      await flushPromises()

      const exportCalls = query.mock.calls.filter((call) => call.length === 1)
      expect.soft(exportCalls).toEqual([[initialParams], [{ ...initialParams, page: 2 }]])
      expect.soft(filename).toBe('usage_2026-03-01_to_2026-03-08.csv')
      expect(showSuccess).toHaveBeenCalledWith('Export success')
      expect(showError).not.toHaveBeenCalled()
    } finally {
      window.URL.createObjectURL = originalCreateObjectURL
      window.URL.revokeObjectURL = originalRevokeObjectURL
      clickSpy.mockRestore()
      wrapper.unmount()
    }
  })

  it('waits for Retry-After and retries the same page when export is rate limited', async () => {
    const wrapper = mountUsageView()
    await flushPromises()
    query.mockClear()
    query.mockRejectedValueOnce({ status: 429, code: 'RATE_LIMITED', retry_after_seconds: 2 })
    const originalCreateObjectURL = window.URL.createObjectURL
    const originalRevokeObjectURL = window.URL.revokeObjectURL
    window.URL.createObjectURL = vi.fn(() => 'blob:usage-export') as typeof window.URL.createObjectURL
    window.URL.revokeObjectURL = vi.fn(() => {}) as typeof window.URL.revokeObjectURL
    const clickSpy = vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(() => {})
    vi.useFakeTimers()

    try {
      const exporting = (wrapper.vm as any).exportToCSV()
      await vi.advanceTimersByTimeAsync(1999)
      expect(query).toHaveBeenCalledTimes(1)
      expect(showInfo).toHaveBeenCalledWith('Rate limited')

      await vi.advanceTimersByTimeAsync(1)
      await exporting
      expect(query).toHaveBeenCalledTimes(2)
      expect(query.mock.calls[1]).toEqual(query.mock.calls[0])
      expect(clickSpy).toHaveBeenCalled()
      expect(showSuccess).toHaveBeenCalledWith('Export success')
      expect(showError).not.toHaveBeenCalled()
    } finally {
      vi.useRealTimers()
      window.URL.createObjectURL = originalCreateObjectURL
      window.URL.revokeObjectURL = originalRevokeObjectURL
      clickSpy.mockRestore()
      wrapper.unmount()
    }
  })

  it('fails the export after repeated rate limiting', async () => {
    const wrapper = mountUsageView()
    await flushPromises()
    query.mockClear()
    query.mockRejectedValue({ status: 429, code: 'RATE_LIMITED', retry_after_seconds: 1 })
    const clickSpy = vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(() => {})
    vi.spyOn(console, 'error').mockImplementation(() => {})
    vi.useFakeTimers()

    try {
      const exporting = (wrapper.vm as any).exportToCSV()
      await vi.advanceTimersByTimeAsync(3000)
      await exporting
      expect(query).toHaveBeenCalledTimes(4)
      expect(clickSpy).not.toHaveBeenCalled()
      expect(showError).toHaveBeenCalledWith('Export failed')
      expect((wrapper.vm as any).exporting).toBe(false)
    } finally {
      vi.useRealTimers()
      vi.mocked(console.error).mockRestore()
      clickSpy.mockRestore()
      wrapper.unmount()
    }
  })

  it('exports historical image rows with image billing mode derived from image_count', async () => {
    query.mockResolvedValue({
      items: [
        {
          ...usageLog,
          request_id: 'req-user-export-legacy-image',
          actual_cost: 0.2,
          total_cost: 0.2,
          input_cost: 0,
          output_cost: 0,
          cache_creation_cost: 0,
          cache_read_cost: 0,
          input_tokens: 0,
          output_tokens: 0,
          cache_creation_tokens: 0,
          cache_read_tokens: 0,
          image_count: 1,
          model: 'gpt-image-2',
          billing_mode: null,
          ip_address: null,
        },
      ],
      total: 1,
      pages: 1,
    })

    const wrapper = mountUsageView()
    await flushPromises()

    let csvContent = ''
    const OriginalBlob = globalThis.Blob
    vi.stubGlobal('Blob', vi.fn((parts: BlobPart[], options?: BlobPropertyBag) => {
      csvContent = parts.map((part) => String(part)).join('')
      return new OriginalBlob(parts, options)
    }))
    const originalCreateObjectURL = window.URL.createObjectURL
    const originalRevokeObjectURL = window.URL.revokeObjectURL
    window.URL.createObjectURL = vi.fn(() => 'blob:usage-export') as typeof window.URL.createObjectURL
    window.URL.revokeObjectURL = vi.fn(() => {}) as typeof window.URL.revokeObjectURL
    const clickSpy = vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(() => {})

    await (wrapper.vm as any).exportToCSV()

    expect(csvContent).toContain('Billing Mode')
    expect(csvContent).toContain('Image')
    expect(csvContent).not.toContain(',Token,0,0,0,0,')

    window.URL.createObjectURL = originalCreateObjectURL
    window.URL.revokeObjectURL = originalRevokeObjectURL
    vi.unstubAllGlobals()
    clickSpy.mockRestore()
  })
  it('keeps connection cancellations out of user error filters while retaining HTTP 200 stream failures', async () => {
    const wrapper = mountUsageView()
    await flushPromises()
    const vm = wrapper.vm as any
    expect(vm.errorCategoryOptions.some((option: { value: unknown }) => option.value === 'client_cancel')).toBe(false)
    expect(vm.errorStatusOptions.some((option: { value: unknown }) => option.value === 200)).toBe(true)
    wrapper.unmount()
  })
})

describe('UsageView subscription feature flag', () => {
  afterEach(() => {
    appStoreState.cachedPublicSettings = { allow_user_view_error_requests: true }
  })

  function billingTypeSelect(wrapper: ReturnType<typeof mountUsageView>) {
    return wrapper.findAllComponents(PSelect).find((select) =>
      select.props('options').some((option: SelectOption) => option.label === 'Subscription')
    )
  }

  it('offers the balance / subscription billing-type filter by default', async () => {
    const wrapper = mountUsageView()
    await flushPromises()

    expect(billingTypeSelect(wrapper)).toBeDefined()
    expect(wrapper.text()).toContain('Billing type')
    wrapper.unmount()
  })

  it('hides the billing-type filter entirely when subscriptions are disabled', async () => {
    appStoreState.cachedPublicSettings = { allow_user_view_error_requests: true, subscription_enabled: false }

    const wrapper = mountUsageView()
    await flushPromises()

    expect(billingTypeSelect(wrapper)).toBeUndefined()
    expect(wrapper.text()).not.toContain('Billing type')
    wrapper.unmount()
  })


})
