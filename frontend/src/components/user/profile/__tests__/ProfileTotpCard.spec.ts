import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import ProfileTotpCard from '../ProfileTotpCard.vue'

const getStatus = vi.hoisted(() => vi.fn())
vi.mock('@/api', () => ({ totpAPI: { getStatus } }))
vi.mock('@/stores/app', () => ({ useAppStore: () => ({ showError: vi.fn(), showSuccess: vi.fn() }) }))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))
enableAutoUnmount(afterEach)
beforeEach(() => vi.resetAllMocks())

describe('ProfileTotpCard', () => {
  it('shows retry instead of an enable action when status is unknown', async () => {
    getStatus.mockRejectedValueOnce(new Error('Unavailable'))
    const wrapper = mount(ProfileTotpCard)
    await flushPromises()
    expect(wrapper.find('.p-error-state').exists()).toBe(true)
    expect(wrapper.text()).not.toContain('profile.totp.notEnabled')
    getStatus.mockResolvedValue({ feature_enabled: true, enabled: true, enabled_at: 1797000000 })
    await wrapper.get('.p-error-state button').trigger('click')
    await flushPromises()
    expect(wrapper.get('.p-status').text()).toBe('profile.totp.enabled')
    expect(wrapper.text()).toContain('profile.totp.disable')
  })

  it('does not allow setup when the feature is disabled globally', async () => {
    getStatus.mockResolvedValue({ feature_enabled: false, enabled: false })
    const wrapper = mount(ProfileTotpCard)
    await flushPromises()
    expect(wrapper.text()).toContain('profile.totp.featureDisabled')
    expect(wrapper.find('button').exists()).toBe(false)
  })
})
