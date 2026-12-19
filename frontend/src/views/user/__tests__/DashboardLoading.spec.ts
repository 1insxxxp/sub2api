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

    await flushPromises()
    expect(wrapper.findComponent({ name: 'UserDashboardActivityHeatmap' }).props('loading')).toBe(false)
    expect(wrapper.findComponent({ name: 'UserDashboardCharts' }).props('loading')).toBe(false)
    expect(wrapper.findComponent({ name: 'UserDashboardRecentUsage' }).props('loading')).toBe(false)
    expect(wrapper.findComponent({ name: 'UserDashboardQuickActions' }).exists()).toBe(true)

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
    expect(wrapper.findComponent({ name: 'UserDashboardRecentUsage' }).exists()).toBe(true)
    expect(wrapper.findComponent({ name: 'UserDashboardCharts' }).exists()).toBe(true)
    log.mockRestore()
  })

  it('does not show statistics if the statistics request fails', async () => {
    getDashboardStats.mockRejectedValue(new Error('statistics unavailable'))
    const log = vi.spyOn(console, 'error').mockImplementation(() => {})
    const wrapper = shallowMount(DashboardView, { global: { stubs: { AppLayout: { template: '<div><slot /></div>' } } } })
    await flushPromises()
    expect(wrapper.findComponent({ name: 'UserDashboardStats' }).exists()).toBe(false)
    expect(wrapper.findComponent({ name: 'UserDashboardRecentUsage' }).exists()).toBe(true)
    expect(wrapper.findComponent({ name: 'UserDashboardCharts' }).exists()).toBe(true)
    log.mockRestore()
  })

  it('shows independently loaded panels while the lifetime statistics are still pending', async () => {
    let finishStats!: (stats: { total_requests: number }) => void
    getDashboardStats.mockReturnValue(new Promise((resolve) => { finishStats = resolve }))
    const wrapper = shallowMount(DashboardView, { global: { stubs: { AppLayout: { template: '<div><slot /></div>' } } } })

    await flushPromises()
    expect(wrapper.findComponent({ name: 'UserDashboardStats' }).exists()).toBe(false)
    expect(wrapper.findComponent({ name: 'UserDashboardActivityHeatmap' }).props('loading')).toBe(false)
    expect(wrapper.findComponent({ name: 'UserDashboardCharts' }).props('loading')).toBe(false)
    expect(wrapper.findComponent({ name: 'UserDashboardRecentUsage' }).props('loading')).toBe(false)

    finishStats({ total_requests: 12 })
    await flushPromises()
    expect(wrapper.findComponent({ name: 'UserDashboardStats' }).props('stats')).toEqual({ total_requests: 12 })
  })

  it('keeps the other panels mounted while refreshing statistics', async () => {
    const wrapper = shallowMount(DashboardView, { global: { stubs: { AppLayout: { template: '<div><slot /></div>' } } } })
    await flushPromises()
    const charts = wrapper.findComponent({ name: 'UserDashboardCharts' })
    const recent = wrapper.findComponent({ name: 'UserDashboardRecentUsage' })
    let finishStats!: (stats: { total_requests: number }) => void
    getDashboardStats.mockReturnValue(new Promise((resolve) => { finishStats = resolve }))

    charts.vm.$emit('refresh')
    await flushPromises()
    expect(wrapper.findComponent({ name: 'UserDashboardCharts' }).vm).toBe(charts.vm)
    expect(wrapper.findComponent({ name: 'UserDashboardRecentUsage' }).vm).toBe(recent.vm)
    expect(getDashboardRecent).toHaveBeenCalledTimes(2)

    finishStats({ total_requests: 2 })
    await flushPromises()
  })
})
