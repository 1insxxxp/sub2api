import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import SubscriptionsView from '../SubscriptionsView.vue'

const { load, push } = vi.hoisted(() => ({ load: vi.fn(), push: vi.fn() }))
vi.mock('@/api/subscriptions', () => ({ default: { getMySubscriptions: load } }))
vi.mock('vue-router', () => ({ useRouter: () => ({ push }) }))
vi.mock('@/stores/app', () => ({ useAppStore: () => ({ cachedPublicSettings: { server_utc_offset: '+08:00' } }) }))
vi.mock('vue-i18n', async () => ({
  ...await vi.importActual<typeof import('vue-i18n')>('vue-i18n'),
  useI18n: () => ({ t: (key: string, params?: { time: string }) => params?.time ? `${key} ${params.time}` : key }),
}))

const now = new Date('2026-12-21T09:00:00Z')
const group = {
  name: 'Long group name '.repeat(8), description: 'Fixture description', platform: 'openai', rate_multiplier: 0.5,
  peak_rate_enabled: true, peak_start: '14:00', peak_end: '18:00', peak_rate_multiplier: 2,
  daily_limit_usd: 10, weekly_limit_usd: 100, monthly_limit_usd: 500,
}
const subscription = {
  id: 1, group_id: 42, group, status: 'active', starts_at: now.toISOString(), expires_at: '2026-12-25T09:00:00Z',
  daily_usage_usd: 12.01, weekly_usage_usd: 70, monthly_usage_usd: 72,
  daily_window_start: now.toISOString(), weekly_window_start: now.toISOString(), monthly_window_start: now.toISOString(),
}
const wrappers: ReturnType<typeof mount>[] = []
function render() {
  const wrapper = mount(SubscriptionsView, { global: { stubs: { AppLayout: { template: '<main><slot /></main>' } } } })
  wrappers.push(wrapper)
  return wrapper
}
beforeEach(() => {
  vi.useFakeTimers({ toFake: ['Date'] })
  vi.setSystemTime(now)
  load.mockResolvedValue([subscription])
})
afterEach(() => {
  wrappers.splice(0).forEach(wrapper => wrapper.unmount())
  vi.useRealTimers()
  vi.resetAllMocks()
})

describe('SubscriptionsView records', () => {
  it('shows the name, description, rate, server timezone and renewal target', async () => {
    const wrapper = render()
    await flushPromises()
    expect(wrapper.get('h2').text()).toBe(group.name.trim())
    expect(wrapper.text()).toContain(group.description)
    expect(wrapper.text()).toContain('×0.5')
    expect(wrapper.text()).toContain('14:00-18:00 ×2 (UTC+08:00)')
    expect(wrapper.get('time').attributes('data-tone')).toBe('warning')
    await wrapper.get('button').trigger('click')
    expect(push).toHaveBeenCalledWith({ path: '/purchase', query: { tab: 'subscription', group: '42' } })
  })

  it('caps the visual fill but retains actual dollar amounts and 24/168/720 hour windows', async () => {
    const wrapper = render()
    await flushPromises()
    const bars = wrapper.findAll('progress')
    expect(bars.map(bar => bar.attributes('data-tone'))).toEqual(['danger', 'warning', 'success'])
    expect(bars[0].attributes('value')).toBe('100')
    expect(bars[0].attributes('aria-valuetext')).toBe('$12.01 / $10.00')
    expect(wrapper.findAll('.subscription-quota p').map(node => node.text())).toEqual(
      [1, 7, 30].map(days => `userSubscriptions.resetIn ${days}d 0h`))
  })

  it('keeps subscription metadata separate from the three quota measures', async () => {
    const wrapper = render()
    await flushPromises()
    expect(wrapper.find('.subscription-summary').exists()).toBe(true)
    expect(wrapper.find('.subscription-meta').text()).toContain(group.description)
    expect(wrapper.find('.subscription-meta').text()).toContain('×0.5')
    expect(wrapper.findAll('.subscription-quotas .subscription-quota')).toHaveLength(3)
    expect(wrapper.find('.subscription-quotas').text()).toContain('userSubscriptions.daily')
    expect(wrapper.find('.subscription-quotas').text()).toContain('userSubscriptions.weekly')
    expect(wrapper.find('.subscription-quotas').text()).toContain('userSubscriptions.monthly')
  })

  it('uses expiration instead of a reset for one-time daily allowances', async () => {
    load.mockResolvedValueOnce([{ ...subscription, expires_at: '2026-12-21T11:30:00Z', weekly_window_start: null }])
    const wrapper = render()
    await flushPromises()
    expect(wrapper.text()).toContain('userSubscriptions.quotaEndsIn 2h 30m')
    expect(wrapper.get('time').attributes('data-tone')).toBe('danger')
    expect(wrapper.findAll('.subscription-quota p')).toHaveLength(2)
  })

  it.each(['expired', 'suspended', 'revoked'])('does not offer renewal for %s subscriptions', async status => {
    load.mockResolvedValueOnce([{ ...subscription, group: undefined, status, expires_at: null }])
    const wrapper = render()
    await flushPromises()
    expect(wrapper.get('h2').text()).toBe('Group #42')
    expect(wrapper.text()).toContain(`userSubscriptions.status.${status}`)
    expect(wrapper.text()).toContain('userSubscriptions.noExpiration')
    expect(wrapper.text()).toContain('userSubscriptions.unlimitedDesc')
    expect(wrapper.find('progress').exists()).toBe(false)
    expect(wrapper.find('button').exists()).toBe(false)
  })

  it('separates loading, retryable errors and an empty list', async () => {
    load.mockRejectedValueOnce(new Error('offline')).mockResolvedValueOnce([])
    const wrapper = render()
    expect(wrapper.find('.p-skeleton').exists()).toBe(true)
    await flushPromises()
    expect(wrapper.get('[role=alert]').text()).toContain('userSubscriptions.failedToLoad')
    expect(wrapper.find('.p-empty').exists()).toBe(false)
    await wrapper.get('button').trigger('click')
    await flushPromises()
    expect(wrapper.get('.p-empty').text()).toContain('userSubscriptions.noActiveSubscriptions')
    expect(load).toHaveBeenCalledTimes(2)
  })
})
