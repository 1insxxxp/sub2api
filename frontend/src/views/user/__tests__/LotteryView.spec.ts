import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'

import LotteryView from '../LotteryView.vue'
import './nativeDialog'

enableAutoUnmount(afterEach)

const { getState, history, draw, refreshUser, showError, showSuccess } = vi.hoisted(() => ({
  getState: vi.fn(),
  history: vi.fn(),
  draw: vi.fn(),
  refreshUser: vi.fn(),
  showError: vi.fn(),
  showSuccess: vi.fn(),
}))

vi.mock('@/api/lottery', () => ({
  lotteryAPI: { getState, history, draw },
  default: { getState, history, draw },
}))

vi.mock('vue-i18n', async () => {
  const actual = await vi.importActual<typeof import('vue-i18n')>('vue-i18n')
  return {
    ...actual,
    useI18n: () => ({
      locale: { value: 'en-US' },
      t: (key: string, params?: Record<string, unknown>) => {
        if (key === 'lottery.attemptBreakdown') return `${params?.reward} wallet attempts`
        return key
      },
    }),
  }
})

vi.mock('@/stores/app', () => ({
  useAppStore: () => ({ showError, showSuccess }),
}))

vi.mock('@/stores/auth', () => ({
  useAuthStore: () => ({ refreshUser }),
}))

describe('User LotteryView', () => {
  beforeEach(() => {
    getState.mockReset()
    history.mockReset()
    draw.mockReset()
    refreshUser.mockReset()
    getState.mockResolvedValue({
      activity: {
        id: 1,
        name: 'Check-in draw',
        description: '',
        status: 'active',
        attempt_mode: 'daily',
        attempt_limit: 0,
      },
      prizes: [],
      attempts_used: 0,
      activity_attempts_remaining: 0,
      reward_attempts_remaining: 3,
      attempts_remaining: 3,
    })
    history.mockResolvedValue({ items: [], total: 0, page: 1, page_size: 10, pages: 0 })
  })

  it('refreshes the account balance after a successful draw', async () => {
    getState.mockResolvedValueOnce({
      activity: {
        id: 1,
        name: 'Check-in draw',
        description: '',
        status: 'active',
        attempt_mode: 'daily',
        attempt_limit: 0,
      },
      prizes: [{
        id: 9,
        activity_id: 1,
        name: 'One dollar',
        description: '',
        type: 'balance',
        weight: 1,
        balance_amount: 1,
        enabled: true,
        sort_order: 0,
        available_item_count: 0,
      }],
      attempts_used: 0,
      activity_attempts_remaining: 0,
      reward_attempts_remaining: 1,
      attempts_remaining: 1,
    })
    draw.mockResolvedValueOnce({
      draw: {
        id: 1,
        prize_id: 9,
        prize_name: 'One dollar',
        prize_type: 'balance',
        balance_amount: 1,
        created_at: '2026-09-03T04:00:00Z',
      },
      attempts_used: 1,
      activity_attempts_remaining: 0,
      reward_attempts_remaining: 0,
      attempts_remaining: 0,
    })

    const wrapper = mount(LotteryView, {
      global: {
        stubs: {
          AppLayout: { template: '<div><slot /></div>' },
          Icon: true,
          LoadingSpinner: true,
          LotterySlotMachine: true,
        },
      },
    })

    await flushPromises()
    await wrapper.get('.lottery-draw-button').trigger('click')
    await flushPromises()

    expect(refreshUser).toHaveBeenCalledTimes(1)
  })

  it('shows wallet attempts from check-in or administrator grants', async () => {
    const wrapper = mount(LotteryView, {
      global: {
        stubs: {
          AppLayout: { template: '<div><slot /></div>' },
          Icon: true,
          LoadingSpinner: true,
          LotterySlotMachine: true,
        },
      },
    })

    await flushPromises()

    expect(wrapper.get('[data-test="lottery-attempt-breakdown"]').text()).toContain('3')
    expect(wrapper.get('[data-test="lottery-attempt-breakdown"]').text()).toContain('wallet attempts')
    expect(wrapper.text()).not.toContain('lottery.daily')
    expect(wrapper.text()).not.toContain('lottery.total')
    expect(wrapper.text()).toContain('3')
  })

  it('does not show prize weights in the user-facing prize details', async () => {
    getState.mockResolvedValueOnce({
      activity: {
        id: 1,
        name: 'Check-in draw',
        description: '',
        status: 'active',
        attempt_mode: 'daily',
        attempt_limit: 0,
      },
      prizes: [{
        id: 9,
        activity_id: 1,
        name: 'One dollar',
        description: 'A small reward',
        type: 'balance',
        weight: 9,
        balance_amount: 1,
        enabled: true,
        sort_order: 0,
        available_item_count: 0,
      }],
      attempts_used: 0,
      activity_attempts_remaining: 0,
      reward_attempts_remaining: 3,
      attempts_remaining: 3,
    })

    const wrapper = mount(LotteryView, {
      global: {
        stubs: {
          AppLayout: { template: '<div><slot /></div>' },
          Icon: true,
          LoadingSpinner: true,
          LotterySlotMachine: true,
        },
      },
    })

    await flushPromises()

    const card = wrapper.get('.lottery-prize-card')
    expect(wrapper.get('.lottery-prize-section')).toBeTruthy()
    expect(wrapper.get('.lottery-prize-grid')).toBeTruthy()
    expect(wrapper.get('.lottery-history-section')).toBeTruthy()
    expect(card.text()).toContain('A small reward')
    expect(card.text()).toContain('$1.00')
    expect(card.text()).not.toContain('lottery.weight')
  })
  it('retries a failed state request and does not leave an unhandled history rejection', async () => {
    getState.mockRejectedValueOnce(new Error('state unavailable'))
    const wrapper = mount(LotteryView, { global: { stubs: { AppLayout: { template: '<div><slot /></div>' }, LotterySlotMachine: true } } })
    await flushPromises()
    expect(wrapper.get('.p-error-state').text()).toContain('state unavailable')
    await wrapper.get('.p-error-state button').trigger('click')
    await flushPromises()
    expect(getState).toHaveBeenCalledTimes(2)
    expect(wrapper.find('.lottery-overview').exists()).toBe(true)
    history.mockRejectedValueOnce(new Error('history unavailable'))
    history.mockResolvedValueOnce({ items: [], total: 0, page: 1, page_size: 10, pages: 0 })
    await (wrapper.vm as any).changeHistoryPage(1)
    await flushPromises()
    expect(wrapper.get('.lottery-history-section .p-error-state').text()).toContain('history unavailable')
    await wrapper.get('.lottery-history-section .p-error-state button').trigger('click')
    await flushPromises()
    expect(wrapper.find('.lottery-history-section .p-error-state').exists()).toBe(false)
  })

  it('shows only the server result after the reels settle and prevents another draw', async () => {
    const prize = { id: 9, activity_id: 1, name: 'Fixture reward', description: '', type: 'product', weight: 1, enabled: true, sort_order: 0, available_item_count: 2 }
    getState.mockResolvedValueOnce({ activity: { id: 1, name: 'Fixture', status: 'active' }, prizes: [prize], attempts_used: 0, attempts_remaining: 1, reward_attempts_remaining: 1 })
    draw.mockResolvedValueOnce({ draw: { id: 7, prize_id: 9, prize_name: prize.name, prize_type: 'product', product_content: 'fixture-code', created_at: '2026-12-21T00:00:00Z' }, attempts_used: 1, attempts_remaining: 0 })
    refreshUser.mockRejectedValueOnce(new Error('balance refresh unavailable'))
    const logged = vi.spyOn(console, 'error').mockImplementation(() => {})
    const wrapper = mount(LotteryView, { global: { stubs: { AppLayout: { template: '<div><slot /></div>' }, LotterySlotMachine: true } } })
    await flushPromises()
    await wrapper.get('.lottery-draw-button').trigger('click')
    await flushPromises()
    expect(wrapper.find('dialog[open]').exists()).toBe(false)
    expect(wrapper.get('.lottery-draw-button').attributes('disabled')).toBeDefined()
    wrapper.getComponent({ name: 'LotterySlotMachine' }).vm.$emit('settled')
    await flushPromises()
    expect(wrapper.get('dialog[open]').text()).toContain('fixture-code')
    expect(wrapper.get('.lottery-overview').text()).toContain('0')
    await wrapper.get('.lottery-draw-button').trigger('click')
    expect(draw).toHaveBeenCalledTimes(1)
    await wrapper.get('dialog').trigger('cancel')
    expect(wrapper.find('dialog[open]').exists()).toBe(false)
    logged.mockRestore()
  })

})
