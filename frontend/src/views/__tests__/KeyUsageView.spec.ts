import { describe, expect, it, beforeEach, afterEach, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { nextTick } from 'vue'

import KeyUsageView from '../KeyUsageView.vue'
import { PProgress, PTable, PRecordCard } from '@/components/passion'

const { showInfo, showSuccess, showError, fetchPublicSettings } = vi.hoisted(() => ({
  showInfo: vi.fn(),
  showSuccess: vi.fn(),
  showError: vi.fn(),
  fetchPublicSettings: vi.fn(),
}))

const messages: Record<string, string> = {
  'keyUsage.title': 'API Key Usage',
  'keyUsage.subtitle': 'Usage status',
  'keyUsage.placeholder': 'sk-test',
  'keyUsage.query': 'Query',
  'keyUsage.querying': 'Querying...',
  'keyUsage.privacyNote': 'Privacy note',
  'keyUsage.emptyTitle': 'Enter an API key to view usage',
  'keyUsage.emptyDescription': 'Quota status, token statistics, and model details will appear here after the query.',
  'keyUsage.dateRange': 'Date Range:',
  'keyUsage.dateRangeToday': 'Today',
  'keyUsage.dateRange7d': '7 Days',
  'keyUsage.dateRange30d': '30 Days',
  'keyUsage.dateRange90d': '90 Days',
  'keyUsage.dateRangeCustom': 'Custom',
  'keyUsage.apply': 'Apply',
  'keyUsage.used': 'Used',
  'keyUsage.detailInfo': 'Detail Information',
  'keyUsage.tokenStats': 'Token Statistics',
  'keyUsage.dailyDetail': 'Daily Detail',
  'keyUsage.date': 'Date',
  'keyUsage.requests': 'Requests',
  'keyUsage.inputTokens': 'Input Tokens',
  'keyUsage.outputTokens': 'Output Tokens',
  'keyUsage.cacheReadTokens': 'Cache Read',
  'keyUsage.cacheWriteTokens': 'Cache Write',
  'keyUsage.cost': 'Cost',
  'keyUsage.quotaMode': 'Key Quota Mode',
  'keyUsage.walletBalance': 'Wallet Balance',
  'keyUsage.totalQuota': 'Total Quota',
  'keyUsage.limit5h': '5-Hour Limit',
  'keyUsage.limitDaily': 'Daily Limit',
  'keyUsage.limit7d': '7-Day Limit',
  'keyUsage.limitWeekly': 'Weekly Limit',
  'keyUsage.limitMonthly': 'Monthly Limit',
  'keyUsage.remainingQuota': 'Remaining Quota',
  'keyUsage.usedQuota': 'Used Quota',
  'keyUsage.subscriptionType': 'Subscription Type',
  'keyUsage.billingType': 'Billing Type',
  'keyUsage.todayRequests': 'Today Requests',
  'keyUsage.todayInputTokens': 'Today Input',
  'keyUsage.todayOutputTokens': 'Today Output',
  'keyUsage.todayTokens': 'Today Tokens',
  'keyUsage.todayCacheCreation': 'Today Cache Creation',
  'keyUsage.todayCacheRead': 'Today Cache Read',
  'keyUsage.todayCost': 'Today Cost',
  'keyUsage.rpmTpm': 'RPM / TPM',
  'keyUsage.totalRequests': 'Total Requests',
  'keyUsage.totalInputTokens': 'Total Input',
  'keyUsage.totalOutputTokens': 'Total Output',
  'keyUsage.totalTokensLabel': 'Total Tokens',
  'keyUsage.totalCacheCreation': 'Total Cache Creation',
  'keyUsage.totalCacheRead': 'Total Cache Read',
  'keyUsage.totalCost': 'Total Cost',
  'keyUsage.avgDuration': 'Avg Duration',
  'keyUsage.querySuccess': 'Query successful',
  'keyUsage.queryFailed': 'Query failed',
  'keyUsage.queryFailedRetry': 'Query failed, please try again later',
  'home.viewDocs': 'Docs',
  'home.switchToLight': 'Light',
  'home.switchToDark': 'Dark',
  'home.footer.allRightsReserved': 'All rights reserved.',
}

vi.mock('vue-i18n', async () => {
  const actual = await vi.importActual<typeof import('vue-i18n')>('vue-i18n')
  return {
    ...actual,
    useI18n: () => ({
      t: (key: string) => messages[key] ?? key,
      locale: { value: 'en' },
    }),
  }
})

const appStoreState = vi.hoisted(() => ({
  cachedPublicSettings: null as Record<string, unknown> | null,
}))

vi.mock('@/stores', () => ({
  useAppStore: () => ({
    get cachedPublicSettings() {
      return appStoreState.cachedPublicSettings
    },
    siteName: 'Sub2API',
    siteLogo: '',
    effectiveSiteLogo: '',
    docUrl: '',
    publicSettingsLoaded: true,
    fetchPublicSettings,
    syncThemeFromDocument: vi.fn(),
    setTheme: vi.fn(),
    showInfo,
    showSuccess,
    showError,
  }),
}))

describe('KeyUsageView daily detail', () => {
  function renderView() {
    return mount(KeyUsageView, {
      global: { stubs: { RouterLink: { template: '<a><slot /></a>' }, PublicPreferences: true, Icon: true } },
    })
  }

  beforeEach(() => {
    showInfo.mockReset()
    showSuccess.mockReset()
    showError.mockReset()
    fetchPublicSettings.mockReset()
    localStorage.clear()

    Object.defineProperty(window, 'matchMedia', {
      configurable: true,
      value: vi.fn().mockReturnValue({ matches: false }),
    })
    vi.stubGlobal('requestAnimationFrame', (cb: FrameRequestCallback) => window.setTimeout(() => cb(0), 0))
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue({
      ok: true,
      json: async () => ({
        mode: 'quota_limited',
        isValid: true,
        status: 'active',
        quota: {
          limit: 10,
          used: 1,
          remaining: 9,
          unit: 'USD',
        },
        usage: {
          today: {
            requests: 1,
            input_tokens: 10,
            output_tokens: 20,
            cache_creation_tokens: 0,
            cache_read_tokens: 0,
            total_tokens: 30,
            actual_cost: 0.01,
          },
          total: {
            requests: 12,
            input_tokens: 100,
            output_tokens: 200,
            cache_creation_tokens: 10,
            cache_read_tokens: 30,
            total_tokens: 340,
            actual_cost: 0.12,
          },
          rpm: 0,
          tpm: 0,
        },
        daily_usage: [
          {
            date: '2026-05-19',
            requests: 12,
            input_tokens: 100,
            output_tokens: 200,
            cache_read_tokens: 30,
            cache_write_tokens: 10,
            total_tokens: 340,
            cost: 0.15,
            actual_cost: 0.12,
          },
        ],
      }),
    }))
  })

  afterEach(() => {
    vi.useRealTimers()
    vi.unstubAllGlobals()
  })

  it('keeps the global dark theme even when the device prefers light', () => {
    document.documentElement.classList.add('dark')
    const wrapper = renderView()
    try {
      expect(document.documentElement.classList.contains('dark')).toBe(true)
    } finally {
      wrapper.unmount()
      document.documentElement.classList.remove('dark')
    }
  })

  it('shows a neutral empty state before the first key query', () => {
    const wrapper = renderView()

    expect(wrapper.get('[data-test="key-usage-empty"]').text()).toContain('Enter an API key to view usage')
    expect(wrapper.find('.key-results').exists()).toBe(false)
  })

  it.each([
    { phase: 'before the first frame', elapsed: 0 },
    { phase: 'during the start delay', elapsed: 16 },
    { phase: 'during the animation', elapsed: 250 },
    { phase: 'after completion', elapsed: 1200 },
  ])('animates quota usage and stops scheduling frames on unmount $phase', async ({ elapsed }) => {
    vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout', 'performance'] })
    const requestFrame = vi.fn((cb: FrameRequestCallback) => setTimeout(() => cb(performance.now()), 16))
    vi.stubGlobal('requestAnimationFrame', requestFrame)
    const wrapper = mount(KeyUsageView, {
      global: {
        stubs: {
          RouterLink: { template: '<a><slot /></a>' },
          LocaleSwitcher: true,
          Icon: true,
        },
      },
    })

    await wrapper.find('input').setValue('sk-test-key')
    await wrapper.find('input').trigger('keydown.enter')
    await flushPromises()
    vi.advanceTimersByTime(elapsed)
    await nextTick()
    const percentage = wrapper.text().match(/(\d+)%/)?.[1]
    wrapper.unmount()

    if (elapsed === 250) {
      expect(Number(percentage)).toBeGreaterThan(0)
      expect(Number(percentage)).toBeLessThan(10)
    } else {
      expect(percentage).toBe(elapsed === 1200 ? '10' : '0')
    }
    expect(requestFrame).toHaveBeenCalled()
    requestFrame.mockClear()
    vi.advanceTimersByTime(1200)
    expect(requestFrame).not.toHaveBeenCalled()
  })

  it('renders daily usage detail rows after a successful query', async () => {
    const wrapper = mount(KeyUsageView, {
      global: {
        stubs: {
          RouterLink: { template: '<a><slot /></a>' },
          LocaleSwitcher: true,
          Icon: true,
        },
      },
    })

    await wrapper.find('input').setValue('sk-test-key')
    await wrapper.find('input').trigger('keydown.enter')
    await flushPromises()
    await nextTick()

    const fetchMock = vi.mocked(fetch)
    expect(fetchMock).toHaveBeenCalledWith(
      expect.stringContaining('/v1/usage?'),
      expect.objectContaining({
        headers: { Authorization: 'Bearer sk-test-key' },
      })
    )
    expect(String(fetchMock.mock.calls[0][0])).toContain('days=30')

    const text = wrapper.text()
    expect(text).toContain('Daily Detail')
    expect(text).toContain('Date')
    expect(text).toContain('Cache Read')
    expect(text).toContain('Cache Write')
    expect(text).toContain('2026-05-19')
    expect(text).toContain('12')
    expect(text).toContain('100')
    expect(text).toContain('200')
    expect(text).toContain('30')
    expect(text).toContain('10')
    expect(text).toContain('$0.12')

    wrapper.unmount()
  })

  it('queries the current local calendar date near midnight', async () => {
    vi.useFakeTimers()
    vi.setSystemTime(new Date(2026, 6, 13, 0, 30))

    const wrapper = mount(KeyUsageView, {
      global: {
        stubs: {
          RouterLink: { template: '<a><slot /></a>' },
          LocaleSwitcher: true,
          Icon: true,
        },
      },
    })

    await wrapper.find('input').setValue('sk-test-key')
    await wrapper.find('input').trigger('keydown.enter')
    await flushPromises()

    const requestUrl = String(vi.mocked(fetch).mock.calls[0][0])
    expect(requestUrl).toContain('start_date=2026-07-13')
    expect(requestUrl).toContain('end_date=2026-07-13')

    wrapper.unmount()
  })

  it('uses a labeled masked input, validates empty values, and never puts the key into a URL', async () => {
    const wrapper = renderView()
    const key = wrapper.get('#usage-api-key')
    expect(key.attributes('type')).toBe('password')
    expect(key.attributes('autocomplete')).toBe('off')
    expect(wrapper.get('label[for="usage-api-key"]').text()).toContain('keyUsage.keyLabel')
    await wrapper.get('button[aria-controls="usage-api-key"]').trigger('click')
    expect(key.attributes('type')).toBe('text')
    await key.trigger('keydown.enter')
    expect(key.attributes('aria-invalid')).toBe('true')
    expect(fetch).not.toHaveBeenCalled()
    await key.setValue('  fixture-key  ')
    await key.trigger('keydown.enter')
    await flushPromises()
    const [url, init] = vi.mocked(fetch).mock.calls[0]
    expect(String(url)).not.toContain('fixture-key')
    expect(init?.headers).toEqual({ Authorization: 'Bearer fixture-key' })
    expect(JSON.stringify(localStorage)).not.toContain('fixture-key')
    await key.setValue('another-key')
    expect(wrapper.find('.key-results').exists()).toBe(false)
    wrapper.unmount()
  })

  it('separates daily write and model creation tokens, and prefers an explicit zero actual cost', async () => {
    vi.mocked(fetch).mockResolvedValueOnce({ ok: true, json: async () => ({
      mode: 'unrestricted', balance: 0, remaining: 0,
      usage: { average_duration_ms: 0, rpm: 0, tpm: 0 },
      daily_usage: [{ date: '2026-12-20', cache_write_tokens: 123, cache_read_tokens: 456, cost: 2.5, actual_cost: 0 }],
      model_stats: [{ model: 'fixture-model', cache_creation_tokens: 789, cache_read_tokens: 321, cost: 1.5, actual_cost: null }],
    }) } as Response)
    const wrapper = renderView()
    await wrapper.get('#usage-api-key').setValue('fixture-key')
    await wrapper.get('#usage-api-key').trigger('keydown.enter')
    await flushPromises()
    const tables = wrapper.findAllComponents(PTable)
    const cards = wrapper.findAllComponents(PRecordCard)
    expect(tables).toHaveLength(2)
    expect(cards).toHaveLength(2)
    for (const records of [tables, cards]) {
      expect(records[0].text()).toContain('123')
      expect(records[0].text()).toContain('456')
      expect(records[0].text()).toContain('$0.00')
      expect(records[0].text()).not.toContain('$2.50')
      expect(records[1].text()).toContain('789')
      expect(records[1].text()).toContain('321')
      expect(records[1].text()).toContain('$1.50')
    }
    expect(wrapper.get('.key-stats').text()).toContain('0 ms')
    expect(wrapper.get('.key-stats').text()).toContain('0 / 0')
    expect(wrapper.findComponent(PProgress).exists()).toBe(false)
    wrapper.unmount()
  })

  it('preserves daily days when selecting a separate custom model range', async () => {
    const wrapper = renderView()
    await wrapper.get('#usage-api-key').setValue('fixture-key')
    await wrapper.get('#usage-api-key').trigger('keydown.enter')
    await flushPromises()
    await wrapper.findAll('[data-test="usage-days"] input')[2].setValue(true)
    await flushPromises()
    expect(String(vi.mocked(fetch).mock.calls[1][0])).toContain('days=90')
    await wrapper.findAll('[data-test="usage-range"] input')[3].setValue(true)
    expect(fetch).toHaveBeenCalledTimes(2)
    await wrapper.get('[data-test="usage-start"]').setValue('2026-12-01')
    await wrapper.get('[data-test="usage-end"]').setValue('2026-12-15')
    await wrapper.get('.key-custom-range').trigger('submit')
    await flushPromises()
    const url = new URL(String(vi.mocked(fetch).mock.calls[2][0]))
    expect(url.searchParams.get('days')).toBe('90')
    expect(url.searchParams.get('start_date')).toBe('2026-12-01')
    expect(url.searchParams.get('end_date')).toBe('2026-12-15')
    expect(url.searchParams.get('timezone')).toBeTruthy()
    wrapper.unmount()
  })

  it('renders final quota values without requesting animation frames for reduced motion', async () => {
    vi.mocked(window.matchMedia).mockImplementation(query => ({ matches: query.includes('reduced-motion') }) as MediaQueryList)
    const raf = vi.fn()
    vi.stubGlobal('requestAnimationFrame', raf)
    const wrapper = renderView()
    await wrapper.get('#usage-api-key').setValue('fixture-key')
    await wrapper.get('#usage-api-key').trigger('keydown.enter')
    await flushPromises()
    expect(wrapper.get('.key-quota-caption').text()).toContain('10%')
    expect(wrapper.getComponent(PProgress).props('value')).toBe(10)
    expect(raf).not.toHaveBeenCalled()
    wrapper.unmount()
  })

  it('does not show a previous key after a query failure and masks a reflected input on retry', async () => {
    const wrapper = renderView()
    await wrapper.get('#usage-api-key').setValue('first-key')
    await wrapper.get('#usage-api-key').trigger('keydown.enter')
    await flushPromises()
    vi.mocked(fetch).mockResolvedValueOnce({ ok: false, json: async () => ({ error: { message: 'Rejected second-key' } }) } as Response)
    await wrapper.get('#usage-api-key').setValue('second-key')
    await wrapper.get('#usage-api-key').trigger('keydown.enter')
    await flushPromises()
    expect(wrapper.find('.key-results').exists()).toBe(false)
    expect(wrapper.get('.p-error-state').text()).toContain('Rejected ***')
    await wrapper.get('.p-error-state button').trigger('click')
    await flushPromises()
    expect(wrapper.find('.p-error-state').exists()).toBe(false)
    expect(wrapper.find('.key-results').exists()).toBe(true)
    wrapper.unmount()
  })

  it('retains a previous successful result with a warning on refresh failure', async () => {
    const wrapper = renderView()
    await wrapper.get('#usage-api-key').setValue('fixture-key')
    await wrapper.get('#usage-api-key').trigger('keydown.enter')
    await flushPromises()
    vi.mocked(fetch).mockRejectedValueOnce(new Error('offline'))
    await wrapper.findAll('[data-test="usage-days"] input')[0].setValue(true)
    await flushPromises()
    expect(wrapper.get('.p-alert').text()).toContain('offline')
    expect(wrapper.get('.key-results').text()).toContain('2026-05-19')
    await wrapper.get('.p-alert button').trigger('click')
    await flushPromises()
    expect(wrapper.find('.p-alert').exists()).toBe(false)
    wrapper.unmount()
  })

  it('aborts pending queries on unmount and ignores late successes', async () => {
    let resolve!: (res: Response) => void
    vi.mocked(fetch).mockReturnValueOnce(new Promise<Response>(done => { resolve = done }))
    const wrapper = renderView()
    await wrapper.get('#usage-api-key').setValue('fixture-key')
    await wrapper.get('#usage-api-key').trigger('keydown.enter')
    await wrapper.get('#usage-api-key').trigger('keydown.enter')
    expect(fetch).toHaveBeenCalledTimes(1)
    const signal = vi.mocked(fetch).mock.calls[0][1]?.signal
    wrapper.unmount()
    expect(signal?.aborted).toBe(true)
    resolve({ ok: true, json: async () => ({ balance: 1 }) } as Response)
    await flushPromises()
    expect(showSuccess).not.toHaveBeenCalled()
  })

  it('preserves subscription limits and expiry, including an over-limit window', async () => {
    vi.mocked(fetch).mockResolvedValueOnce({ ok: true, json: async () => ({
      mode: 'unrestricted', planName: 'Fixture subscription', remaining: 0,
      subscription: { daily_limit_usd: 5, daily_usage_usd: 6, weekly_limit_usd: 20, weekly_usage_usd: 5,
        monthly_limit_usd: 0, monthly_usage_usd: 5, expires_at: '2026-12-31T12:00:00Z' },
    }) } as Response)
    const wrapper = renderView()
    await wrapper.get('#usage-api-key').setValue('fixture-key')
    await wrapper.get('#usage-api-key').trigger('keydown.enter')
    await flushPromises()
    expect(wrapper.get('#key-status').text()).toBe('Fixture subscription')
    expect(wrapper.findAllComponents(PProgress).map(item => item.props('value'))).toEqual([100, 25])
    expect(wrapper.get('.key-quota-grid').text()).toContain('$6.00 / $5.00')
    expect(wrapper.get('.key-details').text()).toContain('2026')
    wrapper.unmount()
  })
})

describe('KeyUsageView subscription feature flag', () => {
  beforeEach(() => {
    localStorage.clear()
    Object.defineProperty(window, 'matchMedia', {
      configurable: true,
      value: vi.fn().mockReturnValue({ matches: false }),
    })
    vi.stubGlobal('requestAnimationFrame', (cb: FrameRequestCallback) => window.setTimeout(() => cb(0), 0))
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue({
      ok: true,
      json: async () => ({
        mode: 'wallet',
        isValid: true,
        status: 'active',
        balance: 5.5,
        usage: {
          today: { requests: 0, input_tokens: 0, output_tokens: 0, cache_creation_tokens: 0, cache_read_tokens: 0, total_tokens: 0, actual_cost: 0 },
          total: { requests: 0, input_tokens: 0, output_tokens: 0, cache_creation_tokens: 0, cache_read_tokens: 0, total_tokens: 0, actual_cost: 0 },
          rpm: 0,
          tpm: 0,
        },
        daily_usage: [],
      }),
    }))
  })

  afterEach(() => {
    appStoreState.cachedPublicSettings = null
    vi.unstubAllGlobals()
  })

  async function mountAndQuery() {
    const wrapper = mount(KeyUsageView, {
      global: {
        stubs: {
          RouterLink: { template: '<a><slot /></a>' },
          LocaleSwitcher: true,
          Icon: true,
        },
      },
    })
    await wrapper.find('input').setValue('sk-test-key')
    await wrapper.find('input').trigger('keydown.enter')
    await flushPromises()
    await nextTick()
    return wrapper
  }

  it('labels the wallet row "Subscription Type" while subscriptions are enabled', async () => {
    const wrapper = await mountAndQuery()

    expect(wrapper.text()).toContain('Subscription Type')
    expect(wrapper.text()).toContain('Wallet Balance')
    wrapper.unmount()
  })

  it('drops the "Subscription" wording from the wallet row when subscriptions are disabled', async () => {
    appStoreState.cachedPublicSettings = { subscription_enabled: false }
    const wrapper = await mountAndQuery()

    expect(wrapper.text()).toContain('Billing Type')
    expect(wrapper.text()).not.toContain('Subscription Type')
    expect(wrapper.text()).toContain('Wallet Balance')
    wrapper.unmount()
  })
})
