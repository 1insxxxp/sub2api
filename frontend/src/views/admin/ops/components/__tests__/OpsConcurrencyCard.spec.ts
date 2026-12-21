import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import OpsConcurrencyCard from '../OpsConcurrencyCard.vue'
import { opsAPI, type OpsConcurrencyStatsResponse } from '@/api/admin/ops'

vi.mock('@/api/admin/ops', () => ({ opsAPI: {
  getConcurrencyStats: vi.fn(), getAccountAvailabilityStats: vi.fn(), getUserConcurrencyStats: vi.fn()
} }))
vi.mock('vue-i18n', async () => ({
  ...await vi.importActual<typeof import('vue-i18n')>('vue-i18n'),
  useI18n: () => ({ t: (key: string) => key })
}))

const use = { platform: 'gemini', current_in_use: 8, max_capacity: 10, load_percentage: 80, waiting_in_queue: 2 }
const available = { platform: 'gemini', total_accounts: 5, available_count: 3, rate_limit_count: 1, error_count: 1 }
const concurrency: OpsConcurrencyStatsResponse = {
  enabled: true, platform: { gemini: use },
  group: { 12: { ...use, group_id: 12, group_name: 'Example group' } },
  account: { 6: { ...use, account_id: 6, account_name: 'Example account', group_id: 12, group_name: 'Example group' } }
}

beforeEach(() => {
  vi.mocked(opsAPI.getConcurrencyStats).mockReset().mockResolvedValue(concurrency)
  vi.mocked(opsAPI.getAccountAvailabilityStats).mockReset().mockResolvedValue({
    enabled: true, platform: { gemini: available },
    group: { 12: { ...available, group_id: 12, group_name: 'Example group' } },
    account: { 6: { platform: 'gemini', account_id: 6, account_name: 'Example account', group_id: 12,
      group_name: 'Example group', status: 'active', is_available: false, is_rate_limited: true,
      rate_limit_remaining_sec: 90, is_overloaded: false, has_error: false } }
  })
  vi.mocked(opsAPI.getUserConcurrencyStats).mockReset().mockResolvedValue({ enabled: true,
    user: { 3: { user_id: 3, user_email: 'fixture@example.invalid', username: 'Example user', ...use } }
  })
})

describe('OpsConcurrencyCard', () => {
  it('keeps platform, group, account and user dimensions with load, availability and queue readings', async () => {
    const wrapper = mount(OpsConcurrencyCard, { props: { refreshToken: 0 } })
    await flushPromises()
    expect(wrapper.get('h3').text()).toBe('GEMINI')
    expect(wrapper.get('article').text()).toContain('3 / 5 (60%)')
    expect(wrapper.get('article').text()).toContain('80%')
    await wrapper.setProps({ platformFilter: 'gemini' })
    await flushPromises()
    expect(wrapper.get('h3').text()).toBe('Example group')
    await wrapper.setProps({ groupIdFilter: 12 })
    await flushPromises()
    expect(opsAPI.getConcurrencyStats).toHaveBeenLastCalledWith('gemini', 12)
    expect(wrapper.get('h3').text()).toBe('Example account')
    expect(wrapper.get('article').text()).toContain('accountAvailability.rateLimited 1m')
    await wrapper.get('[role="switch"]').trigger('click')
    await flushPromises()
    expect(wrapper.get('h3').text()).toBe('Example user')
    expect(wrapper.text()).toContain('fixture@example.invalid')
    expect(wrapper.get('article').text()).toContain('8 / 10')
    wrapper.unmount()
  })

  it('clears the old dimension immediately and ignores responses for a previous filter', async () => {
    let finish!: (value: OpsConcurrencyStatsResponse) => void
    const wrapper = mount(OpsConcurrencyCard, { props: { refreshToken: 0 } })
    await flushPromises()
    vi.mocked(opsAPI.getConcurrencyStats).mockImplementationOnce(() => new Promise(resolve => { finish = resolve }))
    await wrapper.setProps({ platformFilter: 'gemini' })
    expect(wrapper.find('article').exists()).toBe(false)
    await wrapper.setProps({ groupIdFilter: 12 })
    await flushPromises()
    expect(wrapper.get('h3').text()).toBe('Example account')
    finish({ enabled: true, platform: {}, group: {}, account: {} })
    await flushPromises()
    expect(wrapper.get('h3').text()).toBe('Example account')
    wrapper.unmount()
  })

  it('preserves current readings after a refresh failure and exposes retry', async () => {
    const wrapper = mount(OpsConcurrencyCard, { props: { refreshToken: 0 } })
    await flushPromises()
    vi.mocked(opsAPI.getConcurrencyStats).mockRejectedValueOnce(new Error('offline'))
    await wrapper.setProps({ refreshToken: 1 })
    await flushPromises()
    expect(wrapper.get('h3').text()).toBe('GEMINI')
    expect(wrapper.get('.p-alert').text()).toContain('concurrency.loadFailed')
    await wrapper.get('.p-alert button').trigger('click')
    await flushPromises()
    expect(wrapper.find('.p-alert').exists()).toBe(false)
    wrapper.unmount()
  })

  it('shows disabled monitoring for both account and user responses', async () => {
    vi.mocked(opsAPI.getConcurrencyStats).mockResolvedValueOnce({ ...concurrency, enabled: false })
    vi.mocked(opsAPI.getUserConcurrencyStats).mockResolvedValueOnce({ enabled: false, user: {} })
    const wrapper = mount(OpsConcurrencyCard, { props: { refreshToken: 0 } })
    await flushPromises()
    expect(wrapper.text()).toContain('concurrency.disabledHint')
    await wrapper.get('[role="switch"]').trigger('click')
    await flushPromises()
    expect(wrapper.text()).toContain('concurrency.disabledHint')
    expect(wrapper.find('.ops-concurrency-list').exists()).toBe(false)
    wrapper.unmount()
  })
})
