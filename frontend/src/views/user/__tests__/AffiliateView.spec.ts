import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import AffiliateView from '../AffiliateView.vue'
import { formatDateTime } from '@/utils/format'

const { copyToClipboard, getAffiliateDetail, transferAffiliateQuota, refreshUser } = vi.hoisted(() => ({
  copyToClipboard: vi.fn(),
  getAffiliateDetail: vi.fn(),
  transferAffiliateQuota: vi.fn(),
  refreshUser: vi.fn(),
}))

vi.mock('@/api/user', () => ({
  default: {
    getAffiliateDetail,
    transferAffiliateQuota,
  },
}))

vi.mock('@/stores/app', () => ({
  useAppStore: () => ({
    showError: vi.fn(),
    showSuccess: vi.fn(),
  }),
}))

vi.mock('@/stores/auth', () => ({
  useAuthStore: () => ({
    refreshUser,
  }),
}))

vi.mock('@/composables/useClipboard', () => ({
  useClipboard: () => ({ copyToClipboard }),
}))

vi.mock('vue-i18n', async (importOriginal) => {
  const actual = await importOriginal<typeof import('vue-i18n')>()
  return {
    ...actual,
    useI18n: () => ({
      t: (key: string) => key,
    }),
  }
})

describe('AffiliateView', () => {
  const affiliateCode = 'affiliate-code-that-is-long-enough-to-overflow-a-mobile-viewport'
  afterEach(() => {
    vi.useRealTimers()
    vi.unstubAllGlobals()
  })

  beforeEach(() => {
    vi.clearAllMocks()
    copyToClipboard.mockResolvedValue(true)
    getAffiliateDetail.mockResolvedValue({
      user_id: 1,
      aff_code: affiliateCode,
      inviter_id: null,
      aff_count: 0,
      aff_quota: 0,
      aff_frozen_quota: 0,
      aff_history_quota: 0,
      effective_rebate_rate_percent: 10,
      invitees: [],
    })
  })

  it('explains a negative rebate balance and prevents transfers until it is repaid', async () => {
    getAffiliateDetail.mockResolvedValue({
      user_id: 1, aff_code: affiliateCode, inviter_id: null, aff_count: 0,
      aff_quota: -7, aff_frozen_quota: 0, aff_history_quota: 10,
      effective_rebate_rate_percent: 10, invitees: [],
    })
    const wrapper = mount(AffiliateView, {
      global: { stubs: { AppLayout: { template: '<main><slot /></main>' }, Icon: true } },
    })
    await flushPromises()

    expect(wrapper.get('[data-stat="available"]').text()).toContain('-')
    expect(wrapper.text()).toContain('affiliate.transfer.negative')
    expect(wrapper.text()).not.toContain('affiliate.transfer.empty')
    const transfer = wrapper.findAll('button').find((button) => button.text() === 'affiliate.transfer.button')
    expect(transfer?.attributes('disabled')).toBeDefined()
  })

  it('groups available quota with its transfer action and keeps one invitation link action', async () => {
    const wrapper = mount(AffiliateView, {
      global: { stubs: { AppLayout: { template: '<main><slot /></main>' } } },
    })
    await flushPromises()

    expect(wrapper.findAll('h1')).toHaveLength(1)
    expect(wrapper.get('h1').text()).toBe('affiliate.title')
    expect(wrapper.get('[data-stat="available"] [data-test="affiliate-transfer"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="affiliate-mobile-cta"]').exists()).toBe(false)
    expect(wrapper.findAll('button[aria-label="affiliate.copyLink"]')).toHaveLength(1)
    expect(wrapper.get('[role="tab"][aria-selected="true"]').attributes('data-value')).toBe('invitees')
    wrapper.unmount()
  })

  it('switches records and policy without requesting data or performing a transfer', async () => {
    const wrapper = mount(AffiliateView, {
      global: { stubs: { AppLayout: { template: '<main><slot /></main>' } } },
    })
    await flushPromises()
    const records = wrapper.get('[data-testid="affiliate-invitees"]')
    const policy = wrapper.get('[data-testid="affiliate-rebate-policy"]')
    expect(records.attributes('hidden')).toBeUndefined()
    expect(policy.attributes('hidden')).toBeDefined()

    await wrapper.get('[role="tab"][data-value="policy"]').trigger('click')
    expect(records.attributes('hidden')).toBeDefined()
    expect(policy.attributes('hidden')).toBeUndefined()
    expect(getAffiliateDetail).toHaveBeenCalledTimes(1)
    expect(transferAffiliateQuota).not.toHaveBeenCalled()
    wrapper.unmount()
  })

  it('hides legacy private invitee names and financial values while preserving masked email, qualification and own quota', async () => {
    const joinedAt = '2026-07-12T00:00:00Z'
    getAffiliateDetail.mockResolvedValue({
      user_id: 1,
      aff_code: affiliateCode,
      inviter_id: null,
      aff_count: 1,
      aff_quota: 8.76,
      aff_frozen_quota: 0,
      aff_history_quota: 12.34,
      effective_rebate_rate_percent: 10,
      qualification_amount: 50,
      invitees: [{
        user_id: 2,
        email: 'inv***@example.com',
        username: 'Private Customer synthetic-owner@example.test',
        created_at: joinedAt,
        qualified: true,
        qualified_at: joinedAt,
        qualifying_payment_amount: 123.45,
        total_rebate: 67.89,
      }],
    })
    const wrapper = mount(AffiliateView, {
      global: { stubs: { AppLayout: { template: '<main><slot /></main>' }, Icon: true } },
    })
    await flushPromises()

    for (const selector of ['invitees-desktop', 'invitees-mobile']) {
      const list = wrapper.get(`[data-testid="${selector}"]`)
      expect(list.text()).toContain('inv***@example.com')
      expect(list.text()).not.toContain('Private Customer')
      expect(list.text()).not.toContain('synthetic-owner@example.test')
      expect(list.text()).not.toContain('affiliate.invitees.columns.username')
      expect(list.text()).toContain('affiliate.invitees.qualified')
      expect(list.text()).toContain(formatDateTime(joinedAt))
      expect(list.text()).not.toContain('$123.45')
      expect(list.text()).not.toContain('$67.89')
      expect(list.text()).not.toContain('affiliate.invitees.columns.paymentProgress')
      expect(list.text()).not.toContain('affiliate.invitees.columns.rebate')
    }
    expect(wrapper.get('[data-stat="available"]').text()).toContain('$8.76')
    expect(wrapper.get('[data-stat="history"]').text()).toContain('$12.34')
    const transfer = wrapper.findAll('button').find((button) => button.text() === 'affiliate.transfer.button')
    expect(transfer?.attributes('disabled')).toBeUndefined()
  })

  it('retains long values and gives copy tools distinct accessible names', async () => {
    const writeText = vi.fn().mockResolvedValue(undefined)
    vi.stubGlobal('navigator', { clipboard: { writeText } })
    const wrapper = mount(AffiliateView, {
      global: {
        stubs: {
          AppLayout: { template: '<main><slot /></main>' },
          Icon: true,
        },
      },
    })

    await flushPromises()

    const values = wrapper.findAll('code')
    expect(values).toHaveLength(2)
    expect(values[0].text()).toBe(affiliateCode)
    expect(values[1].text()).toContain(`/register?aff=${affiliateCode}`)
    const copyButtons = ['affiliate.copyCode', 'affiliate.copyLink'].map(label => wrapper.get(`button[aria-label="${label}"]`))
    expect(wrapper.get('button[aria-label="affiliate.campaign.copyPitch"]')).toBeTruthy()

    await copyButtons[0].trigger('click')
    await copyButtons[1].trigger('click')
    await flushPromises()

    expect(writeText).toHaveBeenCalledWith(affiliateCode)
    expect(copyToClipboard).toHaveBeenCalledWith(
      `${window.location.origin}/register?aff=${encodeURIComponent(affiliateCode)}`,
      'affiliate.linkCopied',
    )
  })

  it('retries reads, never replays transfers and blocks stale transfers while reloading', async () => {
    const available = { aff_code: 'TEST', aff_quota: 12, invitees: [], tiers: [] }
    getAffiliateDetail.mockRejectedValueOnce(new Error('offline')).mockResolvedValueOnce(available)
      .mockRejectedValueOnce(new Error('reload failed')).mockResolvedValueOnce({ ...available, aff_quota: 0 })
    transferAffiliateQuota.mockResolvedValue({ transferred_quota: 12 })
    refreshUser.mockResolvedValue(undefined)
    const wrapper = mount(AffiliateView, { global: { stubs: { AppLayout: { template: '<main><slot /></main>' } } } })
    await flushPromises()
    await wrapper.get('.p-error-state button').trigger('click')
    await flushPromises()
    const transfer = wrapper.get('[data-test="affiliate-transfer"]')
    await Promise.all([transfer.trigger('click'), transfer.trigger('click')])
    await flushPromises()
    expect(refreshUser).toHaveBeenCalledTimes(1)
    expect(transfer.attributes('disabled')).toBeDefined()
    expect(wrapper.get('[data-stat="available"]').text()).toContain('$12.00')
    await wrapper.get('.p-alert button').trigger('click')
    await flushPromises()
    expect(wrapper.get('[data-stat="available"]').text()).toContain('$0.00')
    expect(transfer.attributes('disabled')).toBeDefined()
    expect(transferAffiliateQuota).toHaveBeenCalledTimes(1)
    wrapper.unmount()
  })
})
