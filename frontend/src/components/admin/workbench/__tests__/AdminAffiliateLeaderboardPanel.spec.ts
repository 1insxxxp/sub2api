import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'

import AdminAffiliateLeaderboardPanel from '../AdminAffiliateLeaderboardPanel.vue'

const { getWorkbenchLeaderboard, showError } = vi.hoisted(() => ({
  getWorkbenchLeaderboard: vi.fn(),
  showError: vi.fn()
}))

vi.mock('@/api/admin/affiliates', () => ({
  affiliatesAPI: { getWorkbenchLeaderboard },
  default: { getWorkbenchLeaderboard }
}))

vi.mock('@/stores/app', () => ({
  useAppStore: () => ({ showError })
}))

vi.mock('vue-i18n', async () => {
  const actual = await vi.importActual<typeof import('vue-i18n')>('vue-i18n')
  return {
    ...actual,
    useI18n: () => ({ t: (key: string) => key })
  }
})

describe('AdminAffiliateLeaderboardPanel', () => {
  beforeEach(() => {
    getWorkbenchLeaderboard.mockReset()
    showError.mockReset()
    getWorkbenchLeaderboard.mockResolvedValue({
      items: [
        {
          inviter_id: 42,
          inviter_email: 'leader@example.com',
          inviter_username: 'leader',
          inviter_avatar_url: 'https://cdn.example.com/leader.png',
          invited_count: 31,
          qualified_invitee_count: 18,
          total_rebate: 12.34,
          last_invited_at: '2026-08-29T09:30:00Z'
        },
        {
          inviter_id: 7,
          inviter_email: 'runner-up@example.com',
          inviter_username: '',
          inviter_avatar_url: '',
          invited_count: 20,
          qualified_invitee_count: 9,
          total_rebate: 5,
          last_invited_at: null
        }
      ]
    })
  })

  it('renders a read-only top-20 leaderboard for desktop and mobile', async () => {
    const wrapper = mount(AdminAffiliateLeaderboardPanel)
    expect(wrapper.get('[role=status] .p-skeleton').exists()).toBe(true)
    await flushPromises()

    expect(getWorkbenchLeaderboard).toHaveBeenCalledTimes(1)
    expect(wrapper.get('table caption').text()).toBe('adminWorkbench.affiliateLeaderboard.title')
    const rows = wrapper.findAll('tbody tr')
    const cards = wrapper.findAll('article.p-record')
    for (const records of [rows, cards]) {
      expect(records).toHaveLength(2)
      expect(records[0].text()).toContain('leader@example.com')
      expect(records[0].text()).toContain('#42')
      expect(records[0].text()).toContain('31')
      expect(records[0].text()).toContain('18')
      expect(records[0].text()).toContain('$12.34')
      expect(records[0].get('time').attributes('datetime')).toBe('2026-08-29T09:30:00Z')
      expect(records[1].text()).toContain('runner-up@example.com')
      expect(records[1].text()).toContain('adminWorkbench.affiliateLeaderboard.noUsername')
      expect(records[1].get('.p-avatar').text()).toBe('R')
      expect(records[1].text().endsWith('-')).toBe(true)
    }
    expect(rows[0].get('td').text()).toBe('1')
    expect(cards[0].findAll('.p-record-summary dt')).toHaveLength(3)
    expect(wrapper.findAll('.p-avatar img')).toHaveLength(2)
    expect(wrapper.findAll('button')).toHaveLength(0)
    expect(wrapper.findAll('a')).toHaveLength(0)

    await rows[0].get('img').trigger('error')

    expect(wrapper.findAll('.p-avatar img')).toHaveLength(0)
    expect(rows[0].get('.p-avatar').text()).toBe('L')
    expect(cards[0].get('.p-avatar').text()).toBe('L')
  })

  it('retries a failed lookup without leaving the panel', async () => {
    getWorkbenchLeaderboard.mockRejectedValueOnce(new Error('Unavailable'))
    const wrapper = mount(AdminAffiliateLeaderboardPanel)
    await flushPromises()
    expect(wrapper.get('[role=alert]').text()).toContain('Unavailable')
    await wrapper.get('[role=alert] button').trigger('click')
    await flushPromises()
    expect(getWorkbenchLeaderboard).toHaveBeenCalledTimes(2)
    expect(wrapper.find('[role=alert]').exists()).toBe(false)
    expect(wrapper.findAll('tbody tr')).toHaveLength(2)
  })

  it('shows a passive empty state when no invite data exists', async () => {
    getWorkbenchLeaderboard.mockResolvedValue({ items: [] })

    const wrapper = mount(AdminAffiliateLeaderboardPanel)
    await flushPromises()

    expect(wrapper.get('[data-test="affiliate-leaderboard-empty"]').text()).toContain(
      'adminWorkbench.affiliateLeaderboard.empty'
    )
    expect(wrapper.findAll('button')).toHaveLength(0)
  })
})
