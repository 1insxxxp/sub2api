import { flushPromises, mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import CheckinRiskPanel from '../CheckinRiskPanel.vue'
import Select from '@/components/common/Select.vue'
import Pagination from '@/components/common/Pagination.vue'

const { reviews, decide, associations, config, saveConfig, whitelist, changeWhitelist, identityGroups, changeIdentityGroup, showError } = vi.hoisted(() => ({
  reviews: vi.fn(), decide: vi.fn(), associations: vi.fn(), config: vi.fn(),
  saveConfig: vi.fn(), whitelist: vi.fn(), changeWhitelist: vi.fn(),
  identityGroups: vi.fn(), changeIdentityGroup: vi.fn(), showError: vi.fn(),
}))
vi.mock('@/api/admin/checkinRisk', () => ({ riskReasons: ['browser', 'invitation'], checkinRisk: { reviews, decide, associations, config, saveConfig, whitelist, changeWhitelist, identityGroups, changeIdentityGroup } }))
vi.mock('vue-i18n', async () => ({
  ...await vi.importActual<typeof import('vue-i18n')>('vue-i18n'),
  useI18n: () => ({ t: (key: string) => key }),
}))
vi.mock('@/stores/app', () => ({ useAppStore: () => ({ showError, showSuccess: vi.fn() }) }))

const review = { user_id: 987654, user_email: 'review@example.com', owner_email: 'first@example.com', browser_hash: 'private-browser', checkin_date: '2026-11-26', status: 'pending', has_reward_snapshot: true, created_at: '2026-11-26T00:00:00Z' }
const association = {
  user_email: 'a@example.com', related_email: 'b@example.com', inviter_email: '',
  first_seen_at: '2026-11-24T08:00:00Z', last_seen_at: '2026-11-26T08:00:00Z',
  high_risk: false, reasons: ['invitation'], status: 'none',
  checkin_count: 1, related_checkin_count: 2, reward_amount: 1, related_reward_amount: 2,
}
const page = (items: unknown[]) => ({ items, total: items.length, page: 1, page_size: 20, pages: 1 })
const settings = { checkin_mode: 'observe', registration_mode: 'observe', association_threshold: 2, association_require_browser: true, window_minutes: 5, challenge_count: 3, cooldown_count: 6, cooldown_minutes: 15 }
const mountPanel = () => mount(CheckinRiskPanel, { global: { stubs: {
  DataTable: { props: ['columns', 'data'], template: '<table><tr v-for="row in data"><td v-for="col in columns"><slot :name="\'cell-\'+col.key" :row="row" :value="row[col.key]">{{row[col.key]}}</slot></td></tr></table>' },
  Pagination: true, Icon: true, Teleport: true, BaseDialog: { props: ['show'], template: '<div v-if="show"><slot/><slot name="footer"/></div>' },
} } })

describe('check-in risk management', () => {
  beforeEach(() => {
    vi.resetAllMocks()
    reviews.mockResolvedValue(page([review]))
    config.mockResolvedValue(settings)
    associations.mockResolvedValue(page([]))
    whitelist.mockResolvedValue(page([]))
    identityGroups.mockResolvedValue(page([]))
  })
  it('shows both emails, requires a reason and submits the selected review identity', async () => {
    const wrapper = mountPanel()
    await wrapper.get('[data-test="risk-open"]').trigger('click')
    await flushPromises()
    expect(wrapper.text()).toContain(review.user_email)
    expect(wrapper.text()).toContain(review.owner_email)
    expect(wrapper.text()).not.toContain(String(review.user_id))
    expect(wrapper.text()).not.toContain(review.browser_hash)
    await wrapper.get('[data-test="approve-review"]').trigger('click')
    expect(wrapper.get('[data-test="confirm-risk-action"]').attributes('disabled')).toBeDefined()
    await wrapper.get('[data-test="risk-action-reason"]').setValue('Shared family computer')
    await wrapper.get('[data-test="risk-action-form"]').trigger('submit')
    await flushPromises()
    expect(decide).toHaveBeenCalledWith({ user_id: review.user_id, browser_hash: review.browser_hash, checkin_date: review.checkin_date, decision: 'approved', reason: 'Shared family computer' })
    expect(reviews).toHaveBeenCalledTimes(2)
  })
  it('shows observed records without a decision action', async () => {
    reviews.mockResolvedValue(page([{ ...review, status: 'observed', has_reward_snapshot: false }]))
    const wrapper = mountPanel()
    await wrapper.get('[data-test="risk-open"]').trigger('click')
    await flushPromises()
    expect(wrapper.find('[data-test="approve-review"]').exists()).toBe(false)
  })
  it('approves and reconsiders past days with a saved reward snapshot', async () => {
    reviews.mockResolvedValue(page([
      { ...review, trigger_reason: 'confirmed_identity' },
      { ...review, user_id: 2, status: 'rejected' },
    ]))
    const wrapper = mountPanel()
    await wrapper.get('[data-test="risk-open"]').trigger('click')
    await flushPromises()
    expect(wrapper.text()).toContain('admin.checkinRisk.reviewReasons.confirmed_identity')
    await wrapper.get('[data-test="approve-review"]').trigger('click')
    expect(wrapper.text()).toContain('admin.checkinRisk.approvalRewardHint')
    await wrapper.get('[data-test="risk-action-reason"]').setValue('Verified appeal')
    await wrapper.get('[data-test="risk-action-form"]').trigger('submit')
    await flushPromises()
    await wrapper.get('[data-test="appeal-review"]').trigger('click')
    await wrapper.get('[data-test="risk-action-reason"]').setValue('Reconsidered')
    await wrapper.get('[data-test="risk-action-form"]').trigger('submit')
    await flushPromises()
    expect(decide).toHaveBeenLastCalledWith(expect.objectContaining({ user_id: 2, checkin_date: review.checkin_date, decision: 'approved' }))
  })
  it('allows reward approval after an incorrect identity association is removed', async () => {
    reviews.mockResolvedValue(page([{ ...review, status: 'observed' }]))
    const wrapper = mountPanel()
    await wrapper.get('[data-test="risk-open"]').trigger('click')
    await flushPromises()
    await wrapper.get('[data-test="appeal-review"]').trigger('click')
    await wrapper.get('[data-test="risk-action-reason"]').setValue('Incorrect association removed')
    await wrapper.get('[data-test="risk-action-form"]').trigger('submit')
    await flushPromises()
    expect(decide).toHaveBeenCalledWith(expect.objectContaining({ user_id: review.user_id, decision: 'approved' }))
  })
  it('keeps old pending records without a reward snapshot rejectable only', async () => {
    reviews.mockResolvedValue(page([{ ...review, has_reward_snapshot: false }]))
    const wrapper = mountPanel()
    await wrapper.get('[data-test="risk-open"]').trigger('click')
    await flushPromises()
    expect(wrapper.find('[data-test="approve-review"]').exists()).toBe(false)
    expect(wrapper.find('[data-test="reject-review"]').exists()).toBe(true)
    expect(wrapper.text()).toContain('admin.checkinRisk.legacyExpiredHint')
  })
  it('explains retry for a legacy approval today and prevents submission after Beijing midnight', async () => {
    vi.useFakeTimers({ toFake: ['Date'] })
    try {
      vi.setSystemTime(new Date('2026-11-26T15:59:00Z'))
      reviews.mockResolvedValue(page([{ ...review, has_reward_snapshot: false }]))
      const wrapper = mountPanel()
      await wrapper.get('[data-test="risk-open"]').trigger('click')
      await flushPromises()
      await wrapper.get('[data-test="approve-review"]').trigger('click')
      expect(wrapper.text()).toContain('admin.checkinRisk.approvalRetryHint')
      await wrapper.get('[data-test="risk-action-reason"]').setValue('Verified')
      vi.setSystemTime(new Date('2026-11-26T16:01:00Z'))
      await wrapper.get('[data-test="risk-action-form"]').trigger('submit')
      await flushPromises()
      expect(decide).not.toHaveBeenCalled()
      expect(showError).toHaveBeenCalledWith('admin.checkinRisk.appealExpired')
    } finally {
      vi.useRealTimers()
    }
  })
  it('permanently exempts a reviewed independent user through the existing allowlist', async () => {
    const wrapper = mountPanel()
    await wrapper.get('[data-test="risk-open"]').trigger('click')
    await flushPromises()
    await wrapper.get('[data-test="confirm-independent"]').trigger('click')
    expect((wrapper.get('input[type=email]').element as HTMLInputElement).value).toBe(review.user_email)
    await wrapper.get('[data-test="risk-action-reason"]').setValue('Independent user verified')
    await wrapper.get('[data-test="risk-action-form"]').trigger('submit')
    await flushPromises()
    expect(changeWhitelist).toHaveBeenCalledWith({ email: review.user_email, enabled: true, reason: 'Independent user verified' })
    expect(decide).not.toHaveBeenCalled()
  })
  it('lists, searches and removes confirmed identity group members with a reason', async () => {
    identityGroups.mockResolvedValue(page([{ user_id: 1, email: 'a@example.com', group_id: 12, reason: 'Verified', created_at: '2026-11-26T00:00:00Z' }]))
    const wrapper = mountPanel()
    await wrapper.get('[data-test="risk-open"]').trigger('click')
    await wrapper.get('[data-test="risk-identityGroups"]').trigger('click')
    await flushPromises()
    expect(wrapper.text()).toContain('12')
    expect(wrapper.text()).toContain('a@example.com')
    expect(wrapper.findAllComponents(Select)).toHaveLength(0)
    await wrapper.get('input[type=search]').setValue('a@example.com')
    await wrapper.get('form').trigger('submit')
    await flushPromises()
    expect(identityGroups).toHaveBeenLastCalledWith({ page: 1, page_size: 20, search: 'a@example.com' })
    await wrapper.get('[data-test="remove-identity"]').trigger('click')
    await wrapper.get('[data-test="risk-action-reason"]').setValue('Incorrect grouping')
    await wrapper.get('[data-test="risk-action-form"]').trigger('submit')
    await flushPromises()
    expect(changeIdentityGroup).toHaveBeenCalledWith({ email: 'a@example.com', enabled: false, reason: 'Incorrect grouping' })
  })
  it('adds a confirmed pair from the group tab with both emails required', async () => {
    const wrapper = mountPanel()
    await wrapper.get('[data-test="risk-open"]').trigger('click')
    await wrapper.get('[data-test="risk-identityGroups"]').trigger('click')
    await flushPromises()
    await wrapper.get('[data-test="add-identity"]').trigger('click')
    const emails = wrapper.findAll('input[type=email]')
    expect(emails).toHaveLength(2)
    await emails[0].setValue('a@example.com')
    await wrapper.get('[data-test="risk-action-reason"]').setValue('Same person verified')
    expect(wrapper.get('[data-test="confirm-risk-action"]').attributes('disabled')).toBeDefined()
    await emails[1].setValue('b@example.com')
    await wrapper.get('[data-test="risk-action-form"]').trigger('submit')
    await flushPromises()
    expect(changeIdentityGroup).toHaveBeenCalledWith({ email: 'a@example.com', related_email: 'b@example.com', enabled: true, reason: 'Same person verified' })
  })
  it('keeps the identity-group draft available after a failed save and rejects a duplicate email pair', async () => {
    changeIdentityGroup.mockRejectedValueOnce(new Error('Save unavailable'))
    const wrapper = mountPanel()
    await wrapper.get('[data-test="risk-open"]').trigger('click')
    await wrapper.get('[data-test="risk-identityGroups"]').trigger('click')
    await flushPromises()
    await wrapper.get('[data-test="add-identity"]').trigger('click')
    const emails = wrapper.findAll('input[type=email]')
    await emails[0].setValue('a@example.com')
    await emails[1].setValue('A@example.com')
    await wrapper.get('[data-test="risk-action-reason"]').setValue('Verified')
    await wrapper.get('[data-test="risk-action-form"]').trigger('submit')
    expect(changeIdentityGroup).not.toHaveBeenCalled()
    await emails[1].setValue('b@example.com')
    await wrapper.get('[data-test="risk-action-form"]').trigger('submit')
    await flushPromises()
    expect(wrapper.find('[data-test="risk-action-form"]').exists()).toBe(true)
    expect(showError).toHaveBeenCalled()
    expect(wrapper.get('[data-test="confirm-risk-action"]').attributes('disabled')).toBeUndefined()
    await wrapper.get('[data-test="risk-action-form"]').trigger('submit')
    await flushPromises()
    expect(changeIdentityGroup).toHaveBeenCalledTimes(2)
    expect(wrapper.find('[data-test="risk-action-form"]').exists()).toBe(false)
  })
  it('paginates identity groups and returns to the last page after removing its last member', async () => {
    const member = { user_id: 1, email: 'a@example.com', group_id: 12, reason: 'Verified', created_at: '2026-11-26T00:00:00Z' }
    identityGroups.mockResolvedValue({ ...page([member]), total: 21, pages: 2 })
    const wrapper = mountPanel()
    await wrapper.get('[data-test="risk-open"]').trigger('click')
    await wrapper.get('[data-test="risk-identityGroups"]').trigger('click')
    await flushPromises()
    wrapper.getComponent(Pagination).vm.$emit('update:page', 2)
    await flushPromises()
    expect(identityGroups).toHaveBeenLastCalledWith({ page: 2, page_size: 20, search: undefined })
    identityGroups.mockResolvedValueOnce({ ...page([]), total: 20 }).mockResolvedValueOnce({ ...page([member]), total: 20 })
    await wrapper.get('[data-test="remove-identity"]').trigger('click')
    await wrapper.get('[data-test="risk-action-reason"]').setValue('Incorrect group')
    await wrapper.get('[data-test="risk-action-form"]').trigger('submit')
    await flushPromises()
    expect(identityGroups).toHaveBeenLastCalledWith({ page: 1, page_size: 20, search: undefined })
    wrapper.getComponent(Pagination).vm.$emit('update:page-size', 50)
    await flushPromises()
    expect(identityGroups).toHaveBeenLastCalledWith({ page: 1, page_size: 50, search: undefined })
  })
  it('prefills a linked pair for same-person confirmation and allows either independent account', async () => {
    associations.mockResolvedValue(page([association]))
    const wrapper = mountPanel()
    await wrapper.get('[data-test="risk-open"]').trigger('click')
    await wrapper.get('[data-test="risk-associations"]').trigger('click')
    await flushPromises()
    await wrapper.get('[data-test="confirm-identity"]').trigger('click')
    expect(wrapper.findAll('input[type=email]').map(input => (input.element as HTMLInputElement).value)).toEqual(['a@example.com', 'b@example.com'])
    await wrapper.get('[data-test="risk-action-reason"]').setValue('Same person verified')
    await wrapper.get('[data-test="risk-action-form"]').trigger('submit')
    await flushPromises()
    expect(changeIdentityGroup).toHaveBeenCalledWith({ email: 'a@example.com', related_email: 'b@example.com', enabled: true, reason: 'Same person verified' })
    await wrapper.get('[data-test="confirm-independent"]').trigger('click')
    const account = wrapper.findAllComponents(Select).find(component => component.props('ariaLabel') === 'admin.checkinRisk.independentAccount')!
    expect(account.props('options')).toEqual([{ value: 'a@example.com', label: 'a@example.com' }, { value: 'b@example.com', label: 'b@example.com' }])
    account.vm.$emit('update:modelValue', 'b@example.com')
    await wrapper.get('[data-test="risk-action-reason"]').setValue('Independent person verified')
    await wrapper.get('[data-test="risk-action-form"]').trigger('submit')
    await flushPromises()
    expect(changeWhitelist).toHaveBeenCalledWith({ email: 'b@example.com', enabled: true, reason: 'Independent person verified' })
  })
  it('offers a legacy appeal only for today in Beijing', async () => {
    vi.useFakeTimers({ toFake: ['Date'] })
    try {
      vi.setSystemTime(new Date('2026-11-25T16:05:00Z'))
      reviews.mockResolvedValue(page([
        { ...review, has_reward_snapshot: false, status: 'rejected' },
        { ...review, has_reward_snapshot: false, checkin_date: '2026-11-25', status: 'rejected' },
        { ...review, status: 'approved' },
        { ...review, status: 'observed', has_reward_snapshot: false },
      ]))
      const wrapper = mountPanel()
      await wrapper.get('[data-test="risk-open"]').trigger('click')
      await flushPromises()
      expect(wrapper.findAll('[data-test="appeal-review"]')).toHaveLength(1)
      await wrapper.get('[data-test="appeal-review"]').trigger('click')
      expect(wrapper.get('[data-test="confirm-risk-action"]').attributes('disabled')).toBeDefined()
      await wrapper.get('[data-test="risk-action-reason"]').setValue('Shared device verified')
      await wrapper.get('[data-test="risk-action-form"]').trigger('submit')
      await flushPromises()
      expect(decide).toHaveBeenCalledWith({ user_id: review.user_id, browser_hash: review.browser_hash, checkin_date: '2026-11-26', decision: 'approved', reason: 'Shared device verified' })
    } finally {
      vi.useRealTimers()
    }
  })
  it('shows the matched emails and signals and filters both ends of the date range', async () => {
    associations.mockResolvedValue(page([{
      user_email: 'a@example.com', related_email: 'b@example.com', inviter_email: 'a@example.com',
      first_seen_at: '2026-11-24T08:00:00Z', last_seen_at: '2026-11-26T08:00:00Z',
      high_risk: true, reasons: ['browser', 'invitation'], status: 'pending',
      checkin_count: 1, related_checkin_count: 2, reward_amount: 1.25, related_reward_amount: 2.5,
    }]))
    const wrapper = mountPanel()
    await wrapper.get('[data-test="risk-open"]').trigger('click')
    await wrapper.get('[data-test="risk-associations"]').trigger('click')
    await flushPromises()
    expect(wrapper.text()).toContain('a@example.com')
    expect(wrapper.text()).toContain('b@example.com')
    expect(wrapper.text()).toContain('admin.checkinRisk.highRisk')
    expect(wrapper.text()).toContain('admin.checkinRisk.signals.invitation')
    expect(associations).toHaveBeenLastCalledWith(expect.objectContaining({ scope: 'relevant' }))
    expect(associations).toHaveBeenLastCalledWith(expect.objectContaining({ high_risk: undefined }))
    await wrapper.get('[data-test="risk-high-only"]').setValue(true)
    expect(wrapper.find('select').exists()).toBe(false)
    const scope = wrapper.getComponent('[data-test="risk-scope"]')
    await scope.get('button').trigger('click')
    await scope.findAll('[role="option"]')[1].trigger('click')
    expect(scope.props('modelValue')).toBe('all')
    const status = wrapper.findAllComponents(Select).find(component => component.props('ariaLabel') === 'admin.checkinRisk.status')!
    status.vm.$emit('update:modelValue', 'pending')
    const signal = wrapper.findAllComponents(Select).find(component => component.props('ariaLabel') === 'admin.checkinRisk.signal')!
    signal.vm.$emit('update:modelValue', 'browser')
    const filters = wrapper.get('form')
    await filters.get('input[type=search]').setValue('a@example.com')
    await filters.findAll('input[type=date]')[0].setValue('2026-11-22')
    await filters.findAll('input[type=date]')[1].setValue('2026-11-26')
    await filters.trigger('submit')
    expect(associations).toHaveBeenLastCalledWith(expect.objectContaining({
      search: 'a@example.com', start_date: '2026-11-22', end_date: '2026-11-26', page: 1, scope: 'all', status: 'pending', reason: 'browser', high_risk: true,
    }))
    await wrapper.findAll('[data-test="risk-focus-email"]')[1].trigger('click')
    await flushPromises()
    expect(associations).toHaveBeenLastCalledWith(expect.objectContaining({ focus_email: 'b@example.com', search: undefined, page: 1, high_risk: true }))
    await wrapper.get('[data-test="risk-clear-focus"]').trigger('click')
    expect(associations).toHaveBeenLastCalledWith(expect.objectContaining({ focus_email: undefined }))
    await wrapper.get('[data-test="risk-high-only"]').setValue(false)
    await filters.trigger('submit')
    expect(associations).toHaveBeenLastCalledWith(expect.objectContaining({ high_risk: undefined, page: 1 }))
  })
  it('records a reason and the chosen email when removing an allowlist entry', async () => {
    whitelist.mockResolvedValue(page([{ email: 'family@example.com', reason: 'verified', created_at: '2026-11-26T08:00:00Z' }]))
    const wrapper = mountPanel()
    await wrapper.get('[data-test="risk-open"]').trigger('click')
    await wrapper.get('[data-test="risk-whitelist"]').trigger('click')
    await flushPromises()
    await wrapper.get('td button').trigger('click')
    await wrapper.get('[data-test="risk-action-reason"]').setValue('Expired exception')
    await wrapper.get('[data-test="risk-action-form"]').trigger('submit')
    await flushPromises()
    expect(changeWhitelist).toHaveBeenCalledWith({ enabled: false, email: 'family@example.com', reason: 'Expired exception' })
    expect(whitelist).toHaveBeenCalledTimes(2)
  })
  it('sends only editable settings and retains the other mode when enabling check-in enforcement', async () => {
    config.mockResolvedValue({ ...settings, registration_hits_today: { challenge: 8, cooldown: 1 } })
    saveConfig.mockResolvedValue({ ...settings, checkin_mode: 'enforce' })
    const wrapper = mountPanel()
    await wrapper.get('[data-test="risk-open"]').trigger('click')
    await wrapper.get('[data-test="risk-settings"]').trigger('click')
    await flushPromises()
    expect(wrapper.find('select').exists()).toBe(false)
    const mode = wrapper.findAllComponents(Select).find(component => component.props('ariaLabel') === 'admin.checkinRisk.checkin_mode')!
    mode.vm.$emit('update:modelValue', 'enforce')
    await wrapper.get('[data-test="risk-settings-form"]').trigger('submit')
    await flushPromises()
    expect(saveConfig).toHaveBeenCalledWith({ ...settings, checkin_mode: 'enforce' })
  })
  it('offers strict review for check-in only and saves it without changing registration', async () => {
    config.mockResolvedValue(settings)
    saveConfig.mockResolvedValue({ ...settings, checkin_mode: 'strict' })
    const wrapper = mountPanel()
    await wrapper.get('[data-test="risk-open"]').trigger('click')
    await wrapper.get('[data-test="risk-settings"]').trigger('click')
    await flushPromises()
    const modes = wrapper.findAllComponents(Select)
    const checkin = modes.find(component => component.props('ariaLabel') === 'admin.checkinRisk.checkin_mode')!
    const registration = modes.find(component => component.props('ariaLabel') === 'admin.checkinRisk.registration_mode')!
    expect(checkin.props('options')).toContainEqual({ value: 'strict', label: 'admin.checkinRisk.strict' })
    expect(registration.props('options')).not.toContainEqual(expect.objectContaining({ value: 'strict' }))
    checkin.vm.$emit('update:modelValue', 'strict')
    await wrapper.get('[data-test="risk-settings-form"]').trigger('submit')
    await flushPromises()
    expect(saveConfig).toHaveBeenCalledWith({ ...settings, checkin_mode: 'strict' })
  })
})
