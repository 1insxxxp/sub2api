import { flushPromises, mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import CheckinView from '../CheckinView.vue'
import type { CheckinRecord, CheckinStatus } from '@/api/checkin'

const { getCheckinStatus, submitCheckin, showError, showSuccess, refreshUser, state } = vi.hoisted(() => {
  const refreshUser = vi.fn()
  return {
    getCheckinStatus: vi.fn(),
    submitCheckin: vi.fn(),
    showError: vi.fn(),
    showSuccess: vi.fn(),
    refreshUser,
    state: { auth: { user: { balance: 10 }, refreshUser } },
  }
})

vi.mock('@/api/checkin', () => ({ getCheckinStatus, submitCheckin }))
vi.mock('@/components/layout/AppLayout.vue', () => ({
  default: { template: '<div data-test="app-layout"><slot /></div>' },
}))
vi.mock('@/stores', () => ({
  useAppStore: () => ({ showError, showSuccess }),
  useAuthStore: () => state.auth,
}))
vi.mock('vue-i18n', () => ({
  useI18n: () => ({ t: (key: string) => key, locale: { value: 'en' } }),
}))

function checkinRecord(date: string, id: number, amount: number): CheckinRecord {
  return {
    id,
    user_id: 7,
    checkin_date: date,
    streak_day: 3,
    base_reward_amount: amount,
    bonus_reward_amount: 0,
    previous_day_usage_amount: 0,
    usage_rebate_amount: 0,
    reward_cap_adjustment: 0,
    total_reward_amount: amount,
    reward_amount: amount,
    balance_before: 10,
    balance_after: 10 + amount,
    created_at: `${date}T12:00:00Z`,
  }
}

function status(overrides: Partial<CheckinStatus> = {}): CheckinStatus {
  return {
    enabled: true,
    eligible: true,
    blacklisted: false,
    checked_in: false,
    checkin_date: '2026-06-17',
    current_streak: 2,
    lifetime_checkin_days: 5,
    min_total_usage_usd: 0,
    total_usage_usd: 0,
    min_total_recharge_usd: 0,
    total_recharge_usd: 0,
    recent_records: [
      checkinRecord('2026-05-31', 1, 2.25),
      checkinRecord('2026-06-16', 2, 1.75),
    ],
    ...overrides,
  }
}

function mountCheckinView() {
  return mount(CheckinView, {
    global: {
      stubs: {
        Icon: { template: '<span />' },
        AppLayout: { template: '<div data-test="app-layout"><slot /></div>' },
        PPageHeader: {
          props: ['title', 'description'],
          template: '<header><h1>{{ title }}</h1><slot name="actions" /></header>',
        },
        PButton: {
          props: ['disabled', 'loading'],
          template: '<button :disabled="disabled || loading" @click="$emit(\'click\')"><slot name="leading" /><slot /></button>',
        },
        PStat: {
          props: ['label', 'value', 'unit'],
          template: '<dl class="p-stat"><dt>{{ label }}</dt><dd>{{ value }} {{ unit }}</dd></dl>',
        },
      },
    },
  })
}

beforeEach(() => {
  vi.clearAllMocks()
  state.auth.user = { balance: 10 }
  getCheckinStatus.mockResolvedValue(status())
})

describe('CheckinView calendar', () => {
  it('renders the current month and opens reward details for a checked-in day', async () => {
    const wrapper = mountCheckinView()
    await flushPromises()

    expect(wrapper.find('[data-test="app-layout"]').exists()).toBe(true)
    expect(wrapper.get('h1').text()).toBe('checkin.pageTitle')
    expect(wrapper.findAll('.checkin-calendar-day')).toHaveLength(30)
    expect(wrapper.get('.checkin-stats').text()).toContain('checkin.monthCheckins')

    const checkedDay = wrapper.findAll('.checkin-calendar-day').find((day) => day.text().trim() === '16')
    expect(checkedDay).toBeDefined()
    await checkedDay!.trigger('click')

    expect(wrapper.get('.checkin-selected-reward strong').text()).toBe('$1.75')
    expect(wrapper.get('.checkin-record-details').text()).toContain('checkin.streakDay')
  })

  it('navigates to a prior month only when it is inside the available history', async () => {
    const wrapper = mountCheckinView()
    await flushPromises()

    const previousMonth = wrapper.get('[aria-label="checkin.previousMonth"]')
    expect(previousMonth.attributes('disabled')).toBeUndefined()
    await previousMonth.trigger('click')

    expect(wrapper.findAll('.checkin-calendar-day')).toHaveLength(31)
    const checkedDay = wrapper.findAll('.checkin-calendar-day').find((day) => day.text().trim() === '31')
    await checkedDay!.trigger('click')
    expect(wrapper.get('.checkin-selected-reward strong').text()).toBe('$2.25')
  })

  it('submits today’s check-in and refreshes the user balance', async () => {
    const result = {
      ...status({
      checked_in: true,
      total_reward_amount: 3,
      reward_amount: 3,
      recent_records: [checkinRecord('2026-06-17', 3, 3)],
      }),
      balance_after: 13,
    }
    submitCheckin.mockResolvedValue(result)
    const wrapper = mountCheckinView()
    await flushPromises()

    await wrapper.get('[data-test="checkin-submit"]').trigger('click')
    await flushPromises()

    expect(submitCheckin).toHaveBeenCalledOnce()
    expect(refreshUser).toHaveBeenCalledOnce()
    expect(showSuccess).toHaveBeenCalledWith('checkin.success')
    expect(state.auth.user.balance).toBe(13)
    expect(wrapper.get('.checkin-selected-reward strong').text()).toBe('$3.00')
    expect(wrapper.find('[data-test="checkin-submit"]').exists()).toBe(false)
  })

  it('shows a retry action if the status request fails', async () => {
    getCheckinStatus.mockRejectedValueOnce(new Error('offline'))
    const wrapper = mountCheckinView()
    await flushPromises()

    expect(wrapper.get('[role="alert"]').text()).toContain('checkin.statusUnavailable')
    expect(wrapper.get('[role="alert"] button').text()).toBe('common.retry')
  })
})
