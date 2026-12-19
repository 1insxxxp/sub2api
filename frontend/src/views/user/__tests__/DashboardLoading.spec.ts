import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, shallowMount } from '@vue/test-utils'

const { refreshUser, getDashboardStats, getDashboardRecent } = vi.hoisted(() => ({
  refreshUser: vi.fn(),
  getDashboardStats: vi.fn(),
  getDashboardRecent: vi.fn(),
}))

vi.mock('@/stores/auth', () => ({
  useAuthStore: () => ({ user: { balance: 10 }, isSimpleMode: false, refreshUser }),
}))
vi.mock('@/api/usage', () => ({
  usageAPI: {
    getDashboardStats,
    getDashboardRecent,
    getDashboardTrend: vi.fn().mockResolvedValue({ trend: [] }),
    getDashboardModels: vi.fn().mockResolvedValue({ models: [] }),
    getDashboardActivity: vi.fn().mockResolvedValue({ days: [] }),
  },
}))
vi.mock('@/api/user', () => ({ getMyPlatformQuotas: vi.fn().mockResolvedValue({ platform_quotas: [] }) }))

import DashboardView from '../DashboardView.vue'

enableAutoUnmount(afterEach)

describe('user dashboard loading', () => {
  beforeEach(() => {
    refreshUser.mockReset().mockResolvedValue({})
    getDashboardStats.mockReset().mockResolvedValue({ total_requests: 1 })
    getDashboardRecent.mockReset().mockResolvedValue({ items: [] })
  })

  it('starts profile and statistics requests together and loads only five recent records', async () => {
    let finishProfile!: () => void
    refreshUser.mockReturnValue(new Promise<void>((resolve) => { finishProfile = resolve }))
    const wrapper = shallowMount(DashboardView, { global: { stubs: { AppLayout: { template: '<div><slot /></div>' } } } })

    expect(refreshUser).toHaveBeenCalledOnce()
    expect(getDashboardStats).toHaveBeenCalledOnce()
    expect(getDashboardRecent).toHaveBeenCalledWith(expect.objectContaining({
      start_date: expect.any(String), end_date: expect.any(String),
    }))
    expect(wrapper.findComponent({ name: 'UserDashboardStats' }).exists()).toBe(false)

    finishProfile()
    await flushPromises()
    expect(wrapper.findComponent({ name: 'UserDashboardStats' }).exists()).toBe(true)
  })

  it('does not show statistics if refreshing the user fails', async () => {
    refreshUser.mockRejectedValue(new Error('profile unavailable'))
    const log = vi.spyOn(console, 'error').mockImplementation(() => {})
    const wrapper = shallowMount(DashboardView, { global: { stubs: { AppLayout: { template: '<div><slot /></div>' } } } })
    await flushPromises()
    expect(wrapper.findComponent({ name: 'UserDashboardStats' }).exists()).toBe(false)
    log.mockRestore()
  })

  it('does not show statistics if the statistics request fails', async () => {
    getDashboardStats.mockRejectedValue(new Error('statistics unavailable'))
    const log = vi.spyOn(console, 'error').mockImplementation(() => {})
    const wrapper = shallowMount(DashboardView, { global: { stubs: { AppLayout: { template: '<div><slot /></div>' } } } })
    await flushPromises()
    expect(wrapper.findComponent({ name: 'UserDashboardStats' }).exists()).toBe(false)
    log.mockRestore()
  })
})
