import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount, type VueWrapper } from '@vue/test-utils'
import { reactive } from 'vue'
import { createI18n } from 'vue-i18n'
import onsiteSupport from '@/i18n/locales/zh/onsiteSupport'
import onsiteSupportEn from '@/i18n/locales/en/onsiteSupport'
import checkinRisk from '@/i18n/locales/zh/admin/checkinRisk'
import checkinRiskEn from '@/i18n/locales/en/admin/checkinRisk'
import TrialManagementPanel from '../TrialManagementPanel.vue'

const { listTrials, getTrial, reviewTrial, getTrialPolicy, saveTrialPolicy, previewTrialPolicy, applyTrialPolicy, actor } = vi.hoisted(() => ({
  listTrials: vi.fn(), getTrial: vi.fn(), reviewTrial: vi.fn(),
  getTrialPolicy: vi.fn(), saveTrialPolicy: vi.fn(), previewTrialPolicy: vi.fn(), applyTrialPolicy: vi.fn(),
  actor: { user: { id: 1, role: 'sub_admin' }, token: 'session' },
}))
vi.mock('@/api/admin/trials', () => ({ listTrials, getTrial, reviewTrial, getTrialPolicy, saveTrialPolicy, previewTrialPolicy, applyTrialPolicy }))
vi.mock('@/stores/auth', () => ({ useAuthStore: () => reactive(actor) }))
const application = () => ({ id: 9, user_id: 5, email: '123456@qq.com', status: 'pending', amount: 15, created_at: '2026-12-02T01:00:00Z', updated_at: '2026-12-02T01:00:00Z', reviewed_at: null, reviewed_by: null, review_reason: '', granted_at: null, legacy: false, risk_reasons: ['browser', 'numeric_qq_required'], related_accounts: [{ user_id: 6, email: '654321@qq.com', reasons: ['ip'], trial_status: 'granted', granted_at: '2026-12-01T01:00:00Z' }] })
const views: VueWrapper[] = []
function render(locale: 'zh' | 'en' = 'zh') {
  const view = mount(TrialManagementPanel, { attachTo: document.body, global: { plugins: [createI18n({ legacy: false, locale, messages: {
    zh: { onsiteSupport, admin: { checkinRisk }, common: { cancel: '取消', confirm: '确认', filter: '筛选', clear: '清除' } },
    en: { onsiteSupport: onsiteSupportEn, admin: { checkinRisk: checkinRiskEn }, common: { cancel: 'Cancel', confirm: 'Confirm', filter: 'Filter', clear: 'Clear' } },
  } })], stubs: { Icon: true, Pagination: true, transition: true } } })
  views.push(view)
  return view
}
async function detail(view: VueWrapper) { await flushPromises(); await view.get('[data-test="trial-detail-9"]').trigger('click'); await flushPromises() }
beforeEach(() => {
  vi.resetAllMocks(); reactive(actor).user = { id: 1, role: 'sub_admin' }
  HTMLDialogElement.prototype.showModal = function () { this.open = true }
  HTMLDialogElement.prototype.close = function () { this.open = false }
  Object.defineProperty(document, 'visibilityState', { configurable: true, value: 'visible' })
  listTrials.mockResolvedValue({ items: [application()], total: 1, pending_count: 3, page: 1, page_size: 20 })
  getTrial.mockResolvedValue(application())
  reviewTrial.mockImplementation(async (_id, body) => ({ ...application(), status: body.decision === 'approve' ? 'granted' : 'rejected', review_reason: body.reason }))
})
afterEach(() => { views.splice(0).forEach(view => view.unmount()); document.body.innerHTML = ''; vi.useRealTimers() })

describe('trial review panel', () => {
  it('saves future rules separately from previewing and applying existing applications', async () => {
    reactive(actor).user.role = 'admin'
    getTrialPolicy.mockResolvedValue({ causes: ['browser_missing'], rules: {} })
    saveTrialPolicy.mockResolvedValue({ causes: ['browser_missing'], rules: { browser_missing: 'approve' } })
    previewTrialPolicy.mockResolvedValue({ approve: 2, reject: 0, amount: 30, manual: 1, token: 'preview' })
    const view = render()
    const click = async (label: string) => {
      const button = Array.from(document.querySelectorAll('button')).find(el => el.textContent?.trim() === label)
      expect(button, label).toBeDefined()
      button!.click()
      await flushPromises()
    }
    await flushPromises()
    await click('自动审批设置')
    await view.get('[role="radiogroup"][aria-label="浏览器身份缺失"] input[value="approve"]').setValue()
    await flushPromises()
    await click('保存')
    expect(saveTrialPolicy).toHaveBeenCalledWith({ browser_missing: 'approve' }, expect.anything())
    expect(applyTrialPolicy).not.toHaveBeenCalled()
    await click('预览待审核申请')
    expect(document.body.textContent).toContain('$30.00')
    expect(applyTrialPolicy).not.toHaveBeenCalled()
    await click('确认应用到待审核申请')
    expect(applyTrialPolicy).toHaveBeenCalledWith('preview', expect.anything())
    expect(view.emitted('pending-count')).toBeDefined()
  })
  it('locks manual rules and invalidates a preview after changing a cause', async () => {
    reactive(actor).user.role = 'admin'
    const locked = ['browser', 'registration_ip_24h', 'registration_burst', 'usage_ip_association'] as const
    getTrialPolicy.mockResolvedValue({ causes: [...locked, 'browser_missing'], rules: {} })
    previewTrialPolicy.mockResolvedValue({ approve: 1, reject: 0, amount: 15, manual: 1, token: 'old' })
    const view = render(); await flushPromises()
    await view.get('[data-test="trial-policy"]').trigger('click'); await flushPromises()
    for (const cause of locked) {
      const group = view.get(`[role="radiogroup"][aria-label="${onsiteSupport.risk[cause]}"]`)
      expect(group.findAll('input:disabled')).toHaveLength(2)
      expect(group.get('input:checked').attributes('value')).toBe('manual')
    }
    await view.get('[data-test="trial-preview"]').trigger('click'); await flushPromises()
    expect(view.find('[data-test="trial-apply"]').exists()).toBe(true)
    await view.get('[role="radiogroup"][aria-label="浏览器身份缺失"] input[value="reject"]').setValue()
    expect(view.find('[data-test="trial-apply"]').exists()).toBe(false)
    expect(view.find('[data-test="trial-preview"]').exists()).toBe(false)
    expect(applyTrialPolicy).not.toHaveBeenCalled()
  })
  it('keeps a single modal through confirmation and Escape, without submitting', async () => {
    const view = render(); await detail(view)
    expect(view.find('[data-test="trial-policy"]').exists()).toBe(false)
    await view.get('[data-test="trial-reject"]').trigger('click')
    expect(view.findAll('dialog[open]')).toHaveLength(1)
    expect(view.get('dialog[open]').text()).toContain(application().email)
    await view.get('dialog[open]').trigger('cancel')
    expect(view.get('dialog[open]').text()).toContain('相同浏览器')
    await view.get('dialog[open]').trigger('cancel')
    expect(view.find('dialog[open]').exists()).toBe(false)
    expect(reviewTrial).not.toHaveBeenCalled()
  })
  it('uses the saved rules and propagates the original check-in evidence', async () => {
    getTrial.mockResolvedValueOnce({
      ...application(),
      risk_evidence: {
        version: 1, captured_at: '2026-12-02T01:00:00Z',
        rules: [{
          code: 'checkin_review', review_date: '2026-11-26', review_status: 'rejected',
          review_trigger_reason: 'association_ip_invitation', related_user_id: 42,
          related_email: 'original-peer@qq.com', related_status: 'checkin_awarded', related_date: '2026-11-26',
          indicator_count: 3, threshold: 3,
          items: [{ kind: 'ip', value: '8.8.4.4' }, { kind: 'ip', value: '9.9.9.9' }, { kind: 'invited_user' }],
        }, {
          code: 'numeric_qq_required', items: [{ kind: 'email', value: 'unverified@example.com' }],
        }],
      },
    })
    const view = render()
    await detail(view)
    const text = document.body.textContent
    for (const value of ['签到风控待复核', '2026-11-26', '已拒绝', 'original-peer@qq.com', 'ID 42', '8.8.4.4', '9.9.9.9', 'unverified@example.com']) {
      expect(text).toContain(value)
    }
    expect(text).toContain(checkinRisk.reviewReasons.association_ip_invitation)
    expect(document.querySelectorAll('[data-test="risk-evidence-rule"]')).toHaveLength(2)
    expect(document.querySelectorAll('[data-test="risk-evidence-item"]')).toHaveLength(4)
    expect(text).not.toContain('654321@qq.com')
    expect(text).not.toContain('该历史记录未保存逐项证据')
  })
  it.each([undefined, null])('explains missing legacy evidence (%s) and preserves related accounts', async risk_evidence => {
    getTrial.mockResolvedValueOnce({ ...application(), risk_evidence })
    const view = render()
    await detail(view)
    expect(document.body.textContent).toContain('该历史记录未保存逐项证据')
    expect(document.body.textContent).toContain('相同浏览器')
    expect(document.body.textContent).toContain('654321@qq.com')
  })
  it('keeps an empty saved snapshot authoritative over legacy related data', async () => {
    getTrial.mockResolvedValueOnce({
      ...application(), risk_evidence: { version: 1, captured_at: '2026-12-02T01:00:00Z', rules: [] },
    })
    const view = render()
    await detail(view)
    expect(document.body.textContent).toContain(onsiteSupport.admin.noRisk)
    expect(document.body.textContent).not.toContain('654321@qq.com')
    expect(document.body.textContent).not.toContain(checkinRisk.details.legacyMissing)
  })
  it.each([undefined, null])('shows the normal no-risk state for historical applications (%s)', async risk_evidence => {
    getTrial.mockResolvedValueOnce({ ...application(), risk_evidence, risk_reasons: [], related_accounts: [] })
    const view = render()
    await detail(view)
    expect(document.body.textContent).toContain(onsiteSupport.admin.noRisk)
    expect(document.body.textContent).not.toContain(checkinRisk.details.legacyMissing)
  })
  it('renders backend evidence strings as escaped text', async () => {
    const unsafe = '<img src=x onerror="alert(1)">'
    getTrial.mockResolvedValueOnce({
      ...application(), risk_evidence: {
        version: 1, captured_at: '2026-12-02T01:00:00Z', rules: [{
          code: 'association_ip', related_email: unsafe, related_status: unsafe, related_date: unsafe,
          items: [{ kind: 'ip', value: unsafe }, { kind: 'common_inviter', user_id: 8, email: unsafe }],
        }],
      },
    })
    const view = render()
    await detail(view)
    expect(document.body.textContent).toContain(unsafe)
    expect(document.querySelector('[data-test="risk-evidence"] img')).toBeNull()
  })
  it('shows evidence with human labels', async () => {
    const view = render(); await detail(view)
    expect(view.emitted('pending-count')?.[0]).toEqual([3])
    expect(document.body.textContent).toContain('相同浏览器')
    expect(document.body.textContent).toContain('需要验证数字 QQ 邮箱')
    expect(document.body.textContent).toContain('654321@qq.com')
    expect(view.find('[data-test="trial-settings"]').exists()).toBe(false)
  })
  it.each(['admin', 'sub_admin'])('keeps trial configuration in system settings for %s', async role => {
    reactive(actor).user.role = role
    const view = render()
    await flushPromises()
    expect(view.find('[data-test="trial-settings"]').exists()).toBe(false)
    expect(view.findComponent({ name: 'TrialConfigDialog' }).exists()).toBe(false)
    expect(listTrials).toHaveBeenCalledTimes(1)
  })
  it.each(['zh', 'en'] as const)('shows all known association threshold combinations in %s', async locale => {
    const codes = [
      'association_browser',
      'association_ip',
      'association_invitation',
      'association_browser_ip',
      'association_browser_invitation',
      'association_ip_invitation',
      'association_browser_ip_invitation',
    ] as const
    getTrial.mockResolvedValueOnce({
      ...application(),
      risk_reasons: [...codes, 'private-unknown-evidence'],
      related_accounts: [{ ...application().related_accounts[0], reasons: [...codes] }],
    })
    const view = render(locale)
    await detail(view)
    const labels = locale === 'zh' ? onsiteSupport.risk : onsiteSupportEn.risk
    for (const code of codes) {
      expect(document.body.textContent).toContain(labels[code])
      expect(document.body.textContent).not.toContain(code)
    }
    expect(document.body.textContent).toContain(labels.other)
    expect(document.body.textContent).not.toContain('private-unknown-evidence')
  })
  it('requires an explicit approval confirmation', async () => {
    const view = render(); await detail(view)
    const approve = document.querySelector<HTMLButtonElement>('[data-test="trial-approve"]')!
    approve.click(); await flushPromises()
    expect(reviewTrial).not.toHaveBeenCalled()
    document.querySelector<HTMLButtonElement>('[data-test="trial-review-confirm"]')!.click(); await flushPromises()
    expect(reviewTrial).toHaveBeenCalledWith(9, { decision: 'approve', reason: '' }, expect.anything())
    expect(document.body.textContent).toContain('已到账')
  })
  it('accepts an optional custom rejection reason', async () => {
    const view = render(); await detail(view)
    document.querySelector<HTMLButtonElement>('[data-test="trial-reject"]')!.click(); await flushPromises()
    const confirm = document.querySelector<HTMLButtonElement>('[data-test="trial-review-confirm"]')!
    expect(confirm.disabled).toBe(false)
    const reason = document.querySelector<HTMLTextAreaElement>('[data-test="trial-review-reason"]')!
    reason.value = '已经领取过试吃'
    reason.dispatchEvent(new Event('input', { bubbles: true })); await flushPromises()
    confirm.click(); await flushPromises()
    expect(reviewTrial).toHaveBeenCalledWith(9, { decision: 'reject', reason: '已经领取过试吃' }, expect.anything())
  })
  it('opens the recent grants list and filters by grant date', async () => {
    vi.useFakeTimers()
    vi.setSystemTime(new Date('2026-12-08T18:30:00Z'))
    const view = render()
    await flushPromises()
    await view.get('input[value="receipts"]').setValue()
    expect(listTrials).toHaveBeenLastCalledWith(expect.objectContaining({ status: 'granted', receipts: true, from: '2026-12-09', to: '2026-12-09' }), expect.anything())
    expect(view.find('[data-test="trial-from"]').exists()).toBe(true)
    expect(view.find('[data-test="trial-to"]').exists()).toBe(true)
  })
  it('searches all historical receipts and returns to today when cleared', async () => {
    vi.useFakeTimers()
    vi.setSystemTime(new Date('2026-12-08T18:30:00Z'))
    const view = render()
    await flushPromises()
    await view.get('input[value="receipts"]').setValue()
    await view.get('[data-test="trial-search"]').setValue('123456@qq.com')
    await vi.advanceTimersByTimeAsync(300)
    expect(listTrials).toHaveBeenLastCalledWith(expect.objectContaining({ receipts: true, q: '123456@qq.com', from: undefined, to: undefined }), expect.anything())
    await view.get('[data-test="trial-search"]').setValue('')
    await vi.advanceTimersByTimeAsync(300)
    expect(listTrials).toHaveBeenLastCalledWith(expect.objectContaining({ receipts: true, q: undefined, from: '2026-12-09', to: '2026-12-09' }), expect.anything())
    vi.setSystemTime(new Date('2026-12-09T18:30:00Z'))
    await view.get('[aria-label="刷新"]').trigger('click')
    expect(listTrials).toHaveBeenLastCalledWith(expect.objectContaining({ from: '2026-12-10', to: '2026-12-10' }), expect.anything())
  })
  it('submits a rejection without typing a reason', async () => {
    const view = render(); await detail(view)
    document.querySelector<HTMLButtonElement>('[data-test="trial-reject"]')!.click(); await flushPromises()
    document.querySelector<HTMLButtonElement>('[data-test="trial-review-confirm"]')!.click(); await flushPromises()
    expect(reviewTrial).toHaveBeenCalledWith(9, { decision: 'reject', reason: '' }, expect.anything())
  })
  it('does not refresh automatically with time or visibility changes', async () => {
    vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout'] })
    const view = render(); await flushPromises()
    await vi.advanceTimersByTimeAsync(60000); expect(listTrials).toHaveBeenCalledTimes(1)
    await view.get('input[value="receipts"]').setValue(); await flushPromises()
    await vi.advanceTimersByTimeAsync(60000); expect(listTrials).toHaveBeenCalledTimes(2)
    Object.defineProperty(document, 'visibilityState', { configurable: true, value: 'hidden' }); document.dispatchEvent(new Event('visibilitychange'))
    await vi.advanceTimersByTimeAsync(60000); expect(listTrials).toHaveBeenCalledTimes(2)
    Object.defineProperty(document, 'visibilityState', { configurable: true, value: 'visible' }); document.dispatchEvent(new Event('visibilitychange')); await flushPromises()
    expect(listTrials).toHaveBeenCalledTimes(2)
    view.unmount(); views.pop(); await vi.advanceTimersByTimeAsync(60000)
    expect(listTrials).toHaveBeenCalledTimes(2)
  })
  it('filters by identity, status and dates and discards an older response', async () => {
    vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout'] })
    let resolveOld!: (value: unknown) => void
    listTrials.mockReturnValueOnce(new Promise(resolve => { resolveOld = resolve }))
    const view = render()
    await view.get('[data-test="trial-search"]').setValue('123456@qq.com')
    await vi.advanceTimersByTimeAsync(300)
    await view.get('[data-test="trial-status-filter"]').trigger('click')
    await view.get('[role="listbox"] [role="option"]:last-child').trigger('click')
    await view.get('[data-test="trial-from"]').setValue('2026-12-01')
    await view.get('[data-test="trial-to"]').setValue('2026-12-02')
    await flushPromises()
    expect(listTrials).toHaveBeenLastCalledWith({ status: 'all', q: '123456@qq.com', from: '2026-12-01', to: '2026-12-02', page: 1, page_size: 20 }, expect.anything())
    resolveOld({ items: [{ ...application(), email: 'stale@example.test' }], total: 1, pending_count: 20 })
    await flushPromises()
    expect(view.text()).not.toContain('stale@example.test')
    const requestCount = listTrials.mock.calls.length
    await view.get('[data-test="trial-to"]').setValue('2026-11-30')
    await flushPromises()
    expect(view.text()).toContain('结束日期不能早于开始日期')
    expect(listTrials).toHaveBeenCalledTimes(requestCount)
  })
  it('serializes review and reconciles a lost response', async () => {
    const view = render(); await detail(view)
    let rejectReview!: (value: unknown) => void
    reviewTrial.mockReturnValueOnce(new Promise((_resolve, reject) => { rejectReview = reject }))
    document.querySelector<HTMLButtonElement>('[data-test="trial-approve"]')!.click(); await flushPromises()
    const confirm = document.querySelector<HTMLButtonElement>('[data-test="trial-review-confirm"]')!
    confirm.click(); confirm.click(); await flushPromises()
    expect(reviewTrial).toHaveBeenCalledTimes(1)
    getTrial.mockResolvedValueOnce({ ...application(), status: 'granted' })
    rejectReview(new Error('network'))
    await flushPromises()
    expect(document.body.textContent).toContain('已到账')
    expect(document.querySelector('[data-test="trial-review-confirm"]')).toBeNull()
  })
  it('clears evidence and revokes access on a forbidden response', async () => {
    const view = render(); await detail(view)
    getTrial.mockRejectedValueOnce({ status: 403, message: 'private evidence' })
    const retry = Array.from(document.querySelectorAll('button')).find(button => button.textContent === '重试')
    expect(retry).toBeUndefined()
    await view.get('dialog[open] [aria-label="关闭"]').trigger('click'); await flushPromises()
    await view.get('[data-test="trial-detail-9"]').trigger('click'); await flushPromises()
    expect(view.emitted('access-denied')).toHaveLength(1)
    expect(document.body.textContent).not.toContain('654321@qq.com')
    expect(document.body.textContent).not.toContain('private evidence')
  })
})
