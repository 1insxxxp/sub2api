import { beforeEach, describe, expect, it, vi } from 'vitest'
import { readFileSync } from 'node:fs'
import { dirname, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'
import { flushPromises, mount } from '@vue/test-utils'

import CheckinsView from '../CheckinsView.vue'

const currentDir = dirname(fileURLToPath(import.meta.url))
const checkinsViewPath = resolve(currentDir, '../CheckinsView.vue')

const {
  getConfig,
  updateConfig,
  getStats,
  listRecords,
  listBlacklist,
  addBlacklist,
  removeBlacklist,
  listUsers,
  showSuccess,
  showError,
} = vi.hoisted(() => ({
  getConfig: vi.fn(),
  updateConfig: vi.fn(),
  getStats: vi.fn(),
  listRecords: vi.fn(),
  listBlacklist: vi.fn(),
  addBlacklist: vi.fn(),
  removeBlacklist: vi.fn(),
  listUsers: vi.fn(),
  showSuccess: vi.fn(),
  showError: vi.fn(),
}))

vi.mock('@/api/admin', () => ({
  adminAPI: {
    checkins: {
      getConfig,
      updateConfig,
      getStats,
      listRecords,
      listBlacklist,
      addBlacklist,
      removeBlacklist,
    },
    users: {
      list: listUsers,
    },
  },
}))

vi.mock('@/stores/app', () => ({
  useAppStore: () => ({
    showSuccess,
    showError,
  }),
}))

vi.mock('@/components/admin/checkin/CheckinRiskPanel.vue', () => ({
  default: { template: '<section data-test="checkin-risk-stub" />' },
}))

vi.mock('vue-i18n', async () => {
  const actual = await vi.importActual<typeof import('vue-i18n')>('vue-i18n')
  return {
    ...actual,
    useI18n: () => ({
      t: (key: string, params?: Record<string, unknown>) => {
        if (key === 'admin.checkins.userId') return `User #${params?.id}`
        if (key === 'admin.checkins.rewardCampaignLabel') return `Reward campaign: ${params?.name}`
        return key
      },
    }),
  }
})

const DataTableStub = {
  props: ['columns', 'data'],
  template: `
    <table>
      <tbody>
        <tr v-for="row in data" :key="row.id">
          <td v-for="column in columns" :key="column.key">
            <slot :name="'cell-' + column.key" :row="row" :value="row[column.key]">
              {{ row[column.key] }}
            </slot>
          </td>
        </tr>
      </tbody>
    </table>
  `,
}

describe('Admin CheckinsView', () => {
  beforeEach(() => {
    getConfig.mockReset()
    updateConfig.mockReset()
    getStats.mockReset()
    listRecords.mockReset()
    listBlacklist.mockReset()
    addBlacklist.mockReset()
    removeBlacklist.mockReset()
    listUsers.mockReset()
    showSuccess.mockReset()
    showError.mockReset()

    const config = {
      enabled: true,
      min_total_usage_usd: 5,
      min_total_recharge_usd: 20,
      whitelist: ['alice@example.com'],
      streak_enabled: false,
      streak_rules: [],
      streak_reward_end_at: '2027-01-01T00:00:00+08:00',
    }
    getConfig.mockResolvedValue(config)
    updateConfig.mockImplementation(async (request) => ({ ...config, ...request }))

    getStats.mockResolvedValue({
      today_count: 3,
      today_reward_total: 9,
      seven_day_count: 12,
      seven_day_reward_total: 34,
      thirty_day_count: 40,
      thirty_day_reward_total: 120,
      active_blacklist_count: 1,
      current_checkin_day: '2026-06-05',
    })
    listRecords.mockResolvedValue({
      items: [
        {
          id: 1,
          user_id: 99,
          user_email: 'alice@example.com',
          username: 'alice',
          checkin_date: '2026-06-05',
          reward_amount: 3,
          base_reward_amount: 0.5,
          previous_day_usage_amount: 25,
          usage_rebate_amount: 2,
          bonus_reward_amount: 0.5,
          lottery_attempts_reward: 2,
          reward_cap_adjustment: 0,
          total_reward_amount: 3,
          balance_before: 10,
          balance_after: 13,
          created_at: '2026-06-05T01:00:00Z',
        },
      ],
      total: 1,
      page: 1,
      page_size: 20,
      pages: 1,
    })
    listBlacklist.mockResolvedValue({
      items: [
        {
          id: 8,
          user_id: 88,
          user_email: 'blocked@example.com',
          username: 'blocked',
          reason: 'manual review',
          created_by: 1,
          removed_by: null,
          removed_at: null,
          created_at: '2026-06-04T01:00:00Z',
          updated_at: '2026-06-04T01:00:00Z',
        },
      ],
      total: 1,
      page: 1,
      page_size: 20,
      pages: 1,
    })
    listUsers.mockResolvedValue({
      items: [
        {
          id: 99,
          email: 'alice@example.com',
          username: 'alice',
          role: 'user',
          balance: 10,
          concurrency: 1,
          status: 'active',
          allowed_groups: null,
          balance_notify_enabled: false,
          balance_notify_threshold: null,
          balance_notify_extra_emails: [],
          created_at: '2026-06-01T00:00:00Z',
          updated_at: '2026-06-01T00:00:00Z',
        },
      ],
      total: 1,
      page: 1,
      page_size: 8,
      pages: 1,
    })
    addBlacklist.mockResolvedValue({ id: 9, user_id: 99 })
  })

  it('renders check-in stats and lets an admin add a blacklist entry after user search', async () => {
    const wrapper = mount(CheckinsView, {
      global: {
        stubs: {
          AppLayout: { template: '<div><slot /></div>' },
          DataTable: DataTableStub,
          Pagination: true,
          Icon: true,
        },
      },
    })

    await flushPromises()

    expect(wrapper.text()).toContain('3')
    expect(wrapper.text()).toContain('$9.00')
    expect(wrapper.text()).toContain('alice@example.com')
    expect(wrapper.text()).toContain('blocked@example.com')

    await wrapper.get('[data-test="blacklist-user-search"]').setValue('alice')
    await wrapper.get('[data-test="search-blacklist-user"]').trigger('click')
    await flushPromises()
    await wrapper.get('[data-test="select-blacklist-user-99"]').trigger('click')
    await wrapper.get('[data-test="blacklist-reason"]').setValue('abuse')
    await wrapper.get('[data-test="add-blacklist"]').trigger('click')
    await flushPromises()

    expect(addBlacklist).toHaveBeenCalledWith({ user_id: 99, reason: 'abuse' })
    expect(showSuccess).toHaveBeenCalledWith('admin.checkins.blacklistAdded')
  })

  it('renders structured admin surfaces without the redundant page hero', async () => {
    const wrapper = mount(CheckinsView, {
      global: {
        stubs: {
          AppLayout: { template: '<div><slot /></div>' },
          DataTable: DataTableStub,
          Pagination: true,
          Icon: true,
        },
      },
    })

    await flushPromises()

    expect(wrapper.find('[data-test="admin-page-hero"]').exists()).toBe(false)
    expect(wrapper.find('.admin-page-hero').exists()).toBe(false)
    expect(wrapper.find('[data-test="checkins-action-toolbar"]').classes()).toContain('admin-toolbar-surface')
    expect(wrapper.find('[data-test="checkin-records-toolbar"] .p-query').exists()).toBe(true)
    expect(wrapper.find('[data-test="checkin-records-toolbar"] .p-field input[type="date"]').exists()).toBe(true)
    expect(wrapper.findAll('.checkins-stat-card').length).toBeGreaterThan(0)
    expect(wrapper.findAll('.admin-toolbar-surface').length).toBeGreaterThan(0)
    expect(wrapper.findAll('.admin-panel-header').length).toBeGreaterThan(0)
  })

  it('keeps streak removal in the unsaved form through shared icon controls', async () => {
    const config = await getConfig()
    getConfig.mockResolvedValueOnce({
      ...config,
      streak_enabled: true,
      streak_rules: [{ day: 7, lottery_attempts: 1 }, { day: 30, lottery_attempts: 3 }],
    })
    const wrapper = mount(CheckinsView, {
      global: {
        stubs: {
          AppLayout: { template: '<div><slot /></div>' },
          DataTable: DataTableStub,
          Pagination: true,
          Icon: true,
        },
      },
    })
    await flushPromises()

    expect(wrapper.findAll('[data-test="remove-streak-rule"]')).toHaveLength(2)
    await wrapper.findAll('[data-test="remove-streak-rule"]')[0].trigger('click')
    expect(wrapper.findAll('[data-test="remove-streak-rule"]')).toHaveLength(1)
    expect(updateConfig).not.toHaveBeenCalled()
    wrapper.unmount()
  })

  it('keeps check-in settings panels and picker rows on shared admin styles', () => {
    const source = readFileSync(checkinsViewPath, 'utf8')

    expect(source).toContain('admin-form-section')
    expect(source).toContain('admin-list-surface')
    expect(source).toContain('admin-list-row')

    expect(source).not.toContain('rounded-lg bg-gray-50')
    expect(source).not.toContain('hover:bg-gray-50 dark:border-dark-700 dark:hover:bg-dark-700')
    expect(source).not.toContain('border-gray-200 bg-gray-50')
  })

  it('loads and saves the cumulative recharge threshold', async () => {
    const wrapper = mount(CheckinsView, {
      global: {
        stubs: {
          AppLayout: { template: '<div><slot /></div>' },
          DataTable: DataTableStub,
          Pagination: true,
          Icon: true,
        },
      },
    })

    await flushPromises()

    const rechargeInput = wrapper.get('[data-test="min-total-recharge-usd"]')
    expect((rechargeInput.element as HTMLInputElement).value).toBe('20')
    await rechargeInput.setValue('25')
    await wrapper.get('[data-test="save-checkin-config"]').trigger('click')
    await flushPromises()

    expect(updateConfig).toHaveBeenCalledWith(expect.objectContaining({
      min_total_usage_usd: 5,
      min_total_recharge_usd: 25,
    }))
  })

  it('ignores retired settings and submits only the active check-in policy', async () => {
    getConfig.mockResolvedValueOnce({
      ...await getConfig(), reward_mode: 'legacy', scheduled_reward_mode: 'legacy',
      min_daily_usage_count: 5, tiers: [{ amount: 1, probability: 100 }],
    })
    const wrapper = mount(CheckinsView, {
      global: { stubs: { AppLayout: { template: '<div><slot /></div>' }, DataTable: DataTableStub, Pagination: true, Icon: true } },
    })
    await flushPromises()
    expect(wrapper.find('[data-test="checkin-reward-mode-settings"]').exists()).toBe(false)
    expect(wrapper.find('[data-test="remove-reward-tier"]').exists()).toBe(false)
    expect(wrapper.text()).not.toContain('admin.checkins.minDailyUsageCount')
    expect(wrapper.text()).toContain('checkin.rewardRuleRebateValue')
    await wrapper.get('[data-test="save-checkin-config"]').trigger('click')
    await flushPromises()
    expect(updateConfig).toHaveBeenCalledWith({
      enabled: true, min_total_usage_usd: 5, min_total_recharge_usd: 20,
      whitelist: ['alice@example.com'], streak_enabled: false, streak_rules: [],
      streak_reward_end_at: '2027-01-01T00:00:00+08:00',
    })
  })

  it('shows the default streak reward countdown and persists Beijing time', async () => {
    vi.useFakeTimers()
    vi.setSystemTime(new Date('2026-12-29T00:00:00+08:00'))
    getConfig.mockResolvedValueOnce({
      enabled: true,
      min_total_usage_usd: 0,
      min_total_recharge_usd: 0,
      whitelist: [],
      streak_enabled: true,
      streak_rules: [{ day: 7, lottery_attempts: 1 }],
      streak_reward_end_at: '2027-01-01T00:00:00+08:00',
    })
    try {
      const wrapper = mount(CheckinsView, {
        global: {
          stubs: {
            AppLayout: { template: '<div><slot /></div>' },
            DataTable: DataTableStub,
            Pagination: true,
            Icon: true,
          },
        },
      })

      await flushPromises()

      const endAtInput = wrapper.get('[data-test="streak-reward-end-at"]')
      expect((endAtInput.element as HTMLInputElement).value).toBe('2027-01-01T00:00')
      expect(wrapper.get('[data-test="streak-reward-countdown"]').text()).toContain('admin.checkins.streakRewardCountdown')

      await endAtInput.setValue('2027-01-02T12:30')
      await wrapper.get('[data-test="save-checkin-config"]').trigger('click')
      await flushPromises()

      expect(updateConfig).toHaveBeenCalledWith(expect.objectContaining({
        streak_reward_end_at: '2027-01-02T12:30:00+08:00',
      }))
      wrapper.unmount()
    } finally {
      vi.useRealTimers()
    }
  })

  it('loads and saves normalized check-in whitelist entries', async () => {
    const wrapper = mount(CheckinsView, {
      global: {
        stubs: {
          AppLayout: { template: '<div><slot /></div>' },
          DataTable: DataTableStub,
          Pagination: true,
          Icon: true,
        },
      },
    })

    await flushPromises()

    const whitelistInput = wrapper.get('[data-test="checkin-whitelist"]')
    expect((whitelistInput.element as HTMLTextAreaElement).value).toBe('alice@example.com')
    await whitelistInput.setValue(' Alice@example.com\n bob ')
    await wrapper.get('[data-test="save-checkin-config"]').trigger('click')
    await flushPromises()

    expect(updateConfig).toHaveBeenCalledWith(expect.objectContaining({
      whitelist: ['Alice@example.com', 'bob'],
    }))
  })

  it('rejects a negative cumulative recharge threshold', async () => {
    const wrapper = mount(CheckinsView, {
      global: {
        stubs: {
          AppLayout: { template: '<div><slot /></div>' },
          DataTable: DataTableStub,
          Pagination: true,
          Icon: true,
        },
      },
    })

    await flushPromises()
    await wrapper.get('[data-test="min-total-recharge-usd"]').setValue('-1')
    await wrapper.get('[data-test="save-checkin-config"]').trigger('click')

    expect(updateConfig).not.toHaveBeenCalled()
    expect(showError).toHaveBeenCalledWith('admin.checkins.invalidMinTotalRechargeUsd')
  })

  it('shows the stored campaign origin beside an admin reward breakdown without changing amounts', async () => {
    const longCampaignName = 'C'.repeat(120)
    expect(longCampaignName).toHaveLength(120)
    listRecords.mockResolvedValueOnce({
      items: [
        {
          id: 2,
          user_id: 99,
          user_email: 'alice@example.com',
          username: 'alice',
          checkin_date: '2026-08-15',
          reward_amount: 4.8,
          base_reward_amount: 0.8,
          previous_day_usage_amount: 50,
          usage_rebate_amount: 3,
          bonus_reward_amount: 1,
          reward_cap_adjustment: 0,
          total_reward_amount: 4.8,
          reward_campaign_id: 42,
          reward_campaign_name: `  ${longCampaignName}  `,
          balance_before: 10,
          balance_after: 14.8,
          created_at: '2026-08-15T01:00:00Z',
        },
      ],
      total: 1,
      page: 1,
      page_size: 20,
      pages: 1,
    })

    const wrapper = mount(CheckinsView, {
      global: {
        stubs: {
          AppLayout: { template: '<div><slot /></div>' },
          DataTable: DataTableStub,
          Pagination: true,
          Icon: true,
        },
      },
    })

    await flushPromises()
    document.body.appendChild(wrapper.element)

    const campaignChip = wrapper.get('[data-test="record-reward-campaign"]')
    campaignChip.element.parentElement?.setAttribute('style', 'width: 8rem')
    expect(campaignChip.text()).toBe(longCampaignName)
    expect(campaignChip.attributes('title')).toBe(`Reward campaign: ${longCampaignName}`)
    expect(campaignChip.attributes('aria-label')).toBe(`Reward campaign: ${longCampaignName}`)
    expect(campaignChip.attributes('tabindex')).toBe('0')
    expect(campaignChip.attributes('role')).toBe('note')
    expect(campaignChip.classes()).toContain('max-w-full')
    expect(campaignChip.classes()).toContain('whitespace-normal')
    expect(campaignChip.classes()).toContain('break-words')
    expect(campaignChip.classes()).toContain('[overflow-wrap:anywhere]')
    expect(campaignChip.classes()).not.toContain('truncate')
    expect(campaignChip.element).toBeInstanceOf(HTMLElement)
    if (campaignChip.element instanceof HTMLElement) campaignChip.element.focus()
    expect(document.activeElement).toBe(campaignChip.element)
    expect(wrapper.get('[data-test="record-base-reward"]').text()).toBe('$0.80')
    expect(wrapper.get('[data-test="record-usage-rebate"]').text()).toBe('$3.00')
    expect(wrapper.get('[data-test="record-streak-bonus"]').text()).toBe('$1.00')
    expect(wrapper.get('[data-test="record-total-reward"]').text()).toBe('$4.80')
    wrapper.unmount()
  })

  it('does not render an empty campaign chip for baseline admin records', async () => {
    const wrapper = mount(CheckinsView, {
      global: {
        stubs: {
          AppLayout: { template: '<div><slot /></div>' },
          DataTable: DataTableStub,
          Pagination: true,
          Icon: true,
        },
      },
    })

    await flushPromises()

    expect(wrapper.find('[data-test="record-reward-campaign"]').exists()).toBe(false)
  })

  it('configures streak rewards as integer lottery attempts', async () => {
    getConfig.mockResolvedValueOnce({
      enabled: true,
      min_total_usage_usd: 5,
      min_total_recharge_usd: 20,
      streak_enabled: true,
      streak_rules: [{ day: 7, lottery_attempts: 4 }],
    })

    const wrapper = mount(CheckinsView, {
      global: {
        stubs: {
          AppLayout: { template: '<div><slot /></div>' },
          DataTable: DataTableStub,
          Pagination: true,
          Icon: true,
        },
      },
    })

    await flushPromises()

    const amountInput = wrapper.get('[data-test="streak-lottery-attempts"]')
    expect((amountInput.element as HTMLInputElement).value).toBe('4')
    expect((amountInput.element as HTMLInputElement).step).toBe('1')

    await amountInput.setValue('5')
    await wrapper.get('[data-test="save-checkin-config"]').trigger('click')
    await flushPromises()

    expect(updateConfig).toHaveBeenCalledWith(expect.objectContaining({
      streak_rules: [{ day: 7, lottery_attempts: 5 }],
    }))
  })
})
