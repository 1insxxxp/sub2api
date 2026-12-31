import { flushPromises, mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import CheckinView from '../CheckinView.vue'
import { usePassionPreferences } from '@/composables/usePassionAppearance'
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

function checkinRecord(date: string, id: number, amount: number, previousDayUsage = 0): CheckinRecord {
  return {
    id,
    user_id: 7,
    checkin_date: date,
    streak_day: 3,
    base_reward_amount: amount,
    bonus_reward_amount: 0,
    previous_day_usage_amount: previousDayUsage,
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
    streak_enabled: true,
    current_streak: 2,
    lifetime_checkin_days: 5,
	lifetime_reward_amount: 42.5,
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
        PStat: {
          props: ['label', 'value', 'unit', 'formatValue'],
          template: '<dl class="p-stat"><dt>{{ label }}</dt><dd>{{ typeof value === \'number\' && formatValue ? formatValue(value) : value }} {{ unit }}</dd></dl>',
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
  it('keeps the standard check-in accents with a legacy palette and follows theme changes', async () => {
    const { palette } = usePassionPreferences()
    const saved = palette.value
    const root = document.documentElement
    const wasDark = root.classList.contains('dark')
    palette.value = 'graphite'
    root.classList.add('dark')
    const wrapper = mountCheckinView()
    try {
      await flushPromises()
      const page = wrapper.get('.checkin-page')
      expect(page.attributes('data-theme')).toBe('dark')
      expect(page.attributes('data-palette')).toBe('blue')
      root.classList.remove('dark')
      await flushPromises()
      expect(page.attributes('data-theme')).toBe('light')
      expect(palette.value).toBe('graphite')
    } finally {
      wrapper.unmount()
      root.classList.toggle('dark', wasDark)
      palette.value = saved
    }
  })

  it('renders the current month without a selected-day detail panel', async () => {
    const wrapper = mountCheckinView()
    await flushPromises()

    expect(wrapper.find('[data-test="app-layout"]').exists()).toBe(true)
    expect(wrapper.get('h1').text()).toBe('checkin.pageTitle')
    expect(wrapper.findAll('.checkin-calendar-day')).toHaveLength(30)
    expect(wrapper.findAll('.checkin-calendar-grid > *')).toHaveLength(7 * 6)
    expect(wrapper.findAll('.checkin-calendar-blank[aria-hidden="true"]')).toHaveLength(5)
    expect(wrapper.get('.checkin-stats').text()).not.toContain('checkin.monthCheckins')
    expect(wrapper.findAll('.checkin-stats .p-stat dd')[0].text()).toContain('$42.50')
    expect(wrapper.findAll('.checkin-stats .p-stat dd')[1].text()).toBe('2 checkin.dayUnit')
    expect(wrapper.findAll('.checkin-stats .p-stat dd')[2].text()).toBe('5 checkin.dayUnit')
    expect(wrapper.findAll('.checkin-stats .p-stat dd')[3].text()).toContain('$1.75')

    const rewards = wrapper.findAll('[data-test="checkin-day-reward"]')
    expect(rewards.map((item) => item.text())).toEqual(['$1.75'])

    const checkedDay = wrapper.findAll('.checkin-calendar-day').find((day) => day.find('.checkin-day-number').text() === '16')
    expect(checkedDay).toBeDefined()
    expect(checkedDay!.find('.checkin-day-check').exists()).toBe(false)
    const legend = wrapper.get('.checkin-calendar-legend')
    expect(legend.find('svg').exists()).toBe(false)
    expect(legend.get('.checkin-legend-checked').attributes('aria-hidden')).toBe('true')
    expect(legend.get('.checkin-legend-today').attributes('aria-hidden')).toBe('true')
    await checkedDay!.trigger('click')

    expect(checkedDay!.classes()).toEqual(expect.arrayContaining(['is-checked', 'is-selected']))
    expect(checkedDay!.get('.checkin-day-reward').text()).toBe('$1.75')
    expect(wrapper.get('[aria-current="date"] .checkin-day-number').text()).toBe('17')
    expect(wrapper.get('[aria-current="date"] .checkin-day-today-dot').exists()).toBe(true)
    expect(wrapper.find('.checkin-selection').exists()).toBe(false)
  })

  it('shows the actual reward beside every checked-in date in the visible month', async () => {
    getCheckinStatus.mockResolvedValue(status({
      recent_records: [
        checkinRecord('2026-06-10', 2, 0.1),
        checkinRecord('2026-06-16', 3, 1.75),
      ],
    }))
    const wrapper = mountCheckinView()
    await flushPromises()

    expect(wrapper.findAll('[data-test="checkin-day-reward"]').map((item) => item.text()))
      .toEqual(expect.arrayContaining(['$0.10', '$1.75']))
  })

  it('hides the upcoming streak reward prompt when streak rewards are disabled', async () => {
    getCheckinStatus.mockResolvedValue(status({
      streak_enabled: false,
      next_streak_rule: { day: 7, lottery_attempts: 1 },
    }))
    const wrapper = mountCheckinView()
    await flushPromises()

    expect(wrapper.find('.checkin-next-streak').exists()).toBe(false)
  })

  it('shows the consumption-based reward preview and hides the legacy daily request threshold', async () => {
    getCheckinStatus.mockResolvedValue(status({
      reward_mode: 'consumption_based',
      eligible: false,
      ineligible_reason: 'insufficient_previous_day_usage',
      previous_day_usage_amount: 0.09,
      estimated_base_reward_min: 0,
      estimated_base_reward_max: 0,
      estimated_usage_rebate: 0,
      min_daily_usage_count: 5,
      today_usage_count: 0,
      min_total_usage_usd: 25,
      total_usage_usd: 10,
      min_total_recharge_usd: 50,
      total_recharge_usd: 20,
    }))
    const wrapper = mountCheckinView()
    await flushPromises()

    expect(wrapper.find('[data-test="consumption-reward-preview"]').exists()).toBe(false)
    expect(wrapper.find('.checkin-status-note').exists()).toBe(false)
    expect(wrapper.text()).not.toContain('checkin.cardHint')
    expect(wrapper.find('[data-test="checkin-submit"]').exists()).toBe(false)
    expect(wrapper.find('.checkin-daily-criterion').exists()).toBe(false)
    const rules = wrapper.get('[data-test="consumption-reward-rules"]')
    expect(rules.find('.checkin-reward-rules h2 + table').exists()).toBe(true)
    expect(rules.text()).not.toContain('checkin.rewardRulesBasis')
    expect(rules.text()).toContain('checkin.rewardRuleUnderTenCents')
    expect(rules.text()).toContain('checkin.rewardRuleHundredPlus')
    expect(rules.text()).not.toContain('checkin.rewardRuleRequests')
    expect(rules.text()).not.toContain('checkin.rewardRuleNoDailyRequests')
    expect(rules.findAll('[data-test="checkin-rule-progress"] .checkin-rule-progress-item')).toHaveLength(2)
    expect(wrapper.findAll('progress')).toHaveLength(2)
    expect(rules.get('progress[aria-label="checkin.usageCriterion"]').attributes('value')).toBe('40')
    expect(rules.get('[aria-current="true"]').text()).toContain('checkin.rewardRuleUnderTenCents')
  })

  it.each([
    [0.1, 0.1, 0.1, '$0.10', 'TenCentsToFive'],
    [5, 0.1, 0.5, '$0.10–$0.50', 'FiveToFifty'],
    [50, 0.5, 1, '$0.50–$1.00', 'FiftyToHundred'],
    [100, 1, 5, '$1.00–$5.00', 'HundredPlus'],
  ] as const)('shows the server preview and current tier at spend %s', async (usage, min, max, preview, tier) => {
    getCheckinStatus.mockResolvedValue(status({
      reward_mode: 'consumption_based', previous_day_usage_amount: usage,
      estimated_base_reward_min: min, estimated_base_reward_max: max,
      estimated_usage_rebate: 0.01, min_total_usage_usd: 10, total_usage_usd: 32,
    }))
    const wrapper = mountCheckinView()
    await flushPromises()

    expect(wrapper.get('[data-test="checkin-overview-reward"]').text()).toBe(preview)
    expect(wrapper.find('[data-test="consumption-reward-preview"]').exists()).toBe(false)
    expect(wrapper.get('.checkin-rule-tiers [aria-current="true"]').text()).toContain(`checkin.rewardRule${tier}`)
    expect(wrapper.get('progress').attributes('value')).toBe('100')
    expect(wrapper.findAll('[data-test="checkin-submit"]')).toHaveLength(1)
  })

  it('updates the highlighted reward tier when selecting a checked-in date', async () => {
    getCheckinStatus.mockResolvedValue(status({
      reward_mode: 'consumption_based', previous_day_usage_amount: 8,
      recent_records: [
        checkinRecord('2026-06-15', 2, 0.1, 0.05),
        checkinRecord('2026-06-16', 3, 0.5, 60),
      ],
    }))
    const wrapper = mountCheckinView()
    await flushPromises()

    expect(wrapper.get('.checkin-rule-tiers [aria-current="true"]').text()).toContain('checkin.rewardRuleFiveToFifty')

    const day16 = wrapper.findAll('.checkin-calendar-day').find(day => day.find('.checkin-day-number').text() === '16')
    await day16!.trigger('click')
    expect(wrapper.get('.checkin-rule-tiers [aria-current="true"]').text()).toContain('checkin.rewardRuleFiftyToHundred')

    const day15 = wrapper.findAll('.checkin-calendar-day').find(day => day.find('.checkin-day-number').text() === '15')
    await day15!.trigger('click')
    expect(wrapper.get('.checkin-rule-tiers [aria-current="true"]').text()).toContain('checkin.rewardRuleUnderTenCents')
  })

  it('keeps legacy daily progress separate from the consumption rules', async () => {
    getCheckinStatus.mockResolvedValue(status({ reward_mode: 'legacy', min_daily_usage_count: 5, today_usage_count: 5 }))
    const wrapper = mountCheckinView()
    await flushPromises()

    expect(wrapper.get('.checkin-overview').text()).not.toContain('checkin.cardHint')
    expect(wrapper.text()).not.toContain('checkin.rewardRulesBasis')
    expect(wrapper.get('.checkin-daily-criterion progress').attributes('value')).toBe('100')
    expect(wrapper.find('[data-test="consumption-reward-preview"]').exists()).toBe(false)
  })

  it('shows actual credit even when the submission returned no recent history', async () => {
    getCheckinStatus.mockResolvedValue(status({
      reward_mode: 'consumption_based', checked_in: true, previous_day_usage_amount: 8,
      base_reward_amount: 0.3, usage_rebate_amount: 0.4, total_reward_amount: 0.7,
      recent_records: [], whitelist_exempt: true, min_total_usage_usd: 15,
    }))
    const wrapper = mountCheckinView()
    await flushPromises()

    expect(wrapper.get('[data-test="checkin-overview-reward"]').text()).toBe('$0.70')
    expect(wrapper.find('.checkin-selection').exists()).toBe(false)
    expect(wrapper.findAll('.checkin-stats .p-stat dd')[2].text()).toBe('5 checkin.dayUnit')
    expect(wrapper.find('progress').exists()).toBe(false)
    expect(wrapper.find('[data-test="checkin-submit"]').exists()).toBe(false)
  })

  it('navigates to a prior month only when it is inside the available history', async () => {
    getCheckinStatus.mockResolvedValue(status({ recent_records: [
      checkinRecord('2026-05-31', 1, 2.25), checkinRecord('2026-06-15', 2, 1), checkinRecord('2026-06-16', 3, 1.75),
    ] }))
    const wrapper = mountCheckinView()
    await flushPromises()

    const previousMonth = wrapper.get('[aria-label="checkin.previousMonth"]')
    expect(previousMonth.attributes('disabled')).toBeUndefined()
    await previousMonth.trigger('click')

    expect(wrapper.findAll('.checkin-calendar-day')).toHaveLength(31)
    expect(wrapper.get('.checkin-calendar-day.is-selected .checkin-day-number').text()).toBe('31')
    expect(wrapper.findAll('.checkin-stats .p-stat dd')[2].text()).toBe('5 checkin.dayUnit')
    expect(wrapper.findAll('.checkin-stats .p-stat dd')[3].text()).toContain('$2.25')
    const checkedDay = wrapper.findAll('.checkin-calendar-day').find((day) => day.find('.checkin-day-number').text() === '31')
    await checkedDay!.trigger('click')
    expect(wrapper.find('.checkin-selection').exists()).toBe(false)
    const today = wrapper.findAll('button').filter(button => button.text() === 'checkin.today')
    expect(today).toHaveLength(1)
    await today[0].trigger('click')
    expect(wrapper.get('.checkin-calendar-day.is-selected .checkin-day-number').text()).toBe('17')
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
    expect(wrapper.find('.checkin-selection').exists()).toBe(false)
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
