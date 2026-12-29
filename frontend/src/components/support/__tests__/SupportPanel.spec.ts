import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount, type VueWrapper } from '@vue/test-utils'
import { reactive } from 'vue'
import { createI18n } from 'vue-i18n'
import onsiteSupport from '@/i18n/locales/zh/onsiteSupport'
import SupportPanel from '../SupportPanel.vue'

const { getStatus, claimTrial, chat, refreshUser, actor } = vi.hoisted(() => ({
  getStatus: vi.fn(), claimTrial: vi.fn(), chat: vi.fn(), refreshUser: vi.fn(),
  actor: { user: { id: 5, role: 'user' }, token: 'session' },
}))
vi.mock('@/api/support', () => ({ getStatus, claimTrial, chat }))
vi.mock('@/stores/auth', () => ({ useAuthStore: () => {
  const state = reactive(actor)
  return {
    get user() { return state.user },
    get token() { return state.token },
    refreshUser,
  }
} }))
const application = (status = 'pending') => ({ id: 1, user_id: 5, email: '123456@qq.com', status, amount: 15, created_at: '2026-12-02T01:00:00Z', updated_at: '2026-12-02T01:00:00Z', review_reason: '', granted_at: null, legacy: false })
const status = () => ({ enabled: true, amount: 15, ai_enabled: true, application: null })
const views: VueWrapper[] = []
function render() {
  const view = mount(SupportPanel, { global: { plugins: [createI18n({ legacy: false, locale: 'zh', messages: { zh: { onsiteSupport } } })], stubs: { Icon: true } } })
  views.push(view)
  return view
}
beforeEach(() => {
  vi.resetAllMocks()
  localStorage.clear()
  localStorage.setItem('auth_token', 'session')
  reactive(actor).user = { id: 5, role: 'user' }
  reactive(actor).token = 'session'
  Object.defineProperty(document, 'visibilityState', { configurable: true, value: 'visible' })
  getStatus.mockResolvedValue(status())
  refreshUser.mockResolvedValue({})
})
afterEach(() => { views.splice(0).forEach(view => view.unmount()); vi.useRealTimers() })

describe('onsite trial support', () => {
  it('scrolls trial information and messages together while keeping the composer outside', async () => {
    const view = render()
    await flushPromises()
    const scrollArea = view.get('.support-scroll')
    expect(scrollArea.find('.trial-section').exists()).toBe(true)
    expect(scrollArea.find('[role="log"]').exists()).toBe(true)
    expect(scrollArea.find('[data-test="support-chat-form"]').exists()).toBe(false)
    expect(view.get('[data-test="support-chat-form"]').element.parentElement).toBe(view.element)
  })
  it('shows only the trial flow when AI is not configured', async () => {
    getStatus.mockResolvedValue({ ...status(), ai_enabled: false })
    claimTrial.mockResolvedValue({ ...status(), ai_enabled: false, application: application() })
    const view = render()
    await flushPromises()
    expect(view.find('[data-test="support-chat-form"]').exists()).toBe(false)
    expect(view.text()).not.toContain('有什么可以帮你')
    await view.get('[data-test="trial-claim"]').trigger('click')
    await flushPromises()
    expect(claimTrial).toHaveBeenCalledTimes(1)
    expect(view.text()).toContain('等待人工审核')
    expect(view.find('[data-test="support-chat-form"]').exists()).toBe(false)
  })
  it('keeps status retry available without a chat while loading fails', async () => {
    getStatus.mockRejectedValueOnce(new Error('offline')).mockResolvedValue({ ...status(), ai_enabled: false })
    const view = render()
    await flushPromises()
    expect(view.find('[data-test="support-chat-form"]').exists()).toBe(false)
    expect(view.text()).toContain('暂时无法获取试吃状态')
    await view.get('.support-retry').trigger('click')
    await flushPromises()
    expect(view.get('[data-test="trial-claim"]').attributes('disabled')).toBeUndefined()
  })
  it('waits for identity initialization and serializes explicit claims', async () => {
    let resolve!: (value: ReturnType<typeof status>) => void
    getStatus.mockReturnValueOnce(new Promise(yes => { resolve = yes }))
    const view = render()
    expect(view.get('[data-test="trial-claim"]').attributes('disabled')).toBeDefined()
    expect(claimTrial).not.toHaveBeenCalled()
    resolve(status()); await flushPromises()
    let finish!: (value: unknown) => void
    claimTrial.mockReturnValueOnce(new Promise(yes => { finish = yes }))
    await view.get('[data-test="trial-claim"]').trigger('click')
    await flushPromises()
    await view.get('[data-test="trial-claim"]').trigger('click')
    expect(getStatus).toHaveBeenCalledTimes(2)
    expect(claimTrial).toHaveBeenCalledTimes(1)
    finish({ ...status(), application: application() }); await flushPromises()
    expect(view.text()).toContain('等待人工审核')
    expect(view.find('[data-test="trial-claim"]').exists()).toBe(false)
  })
  it('retains previous status and amount when the campaign is disabled or changed', async () => {
    getStatus.mockResolvedValue({ ...status(), enabled: false, amount: 30, application: { ...application('rejected'), review_reason: '该账号已领取' } })
    const view = render(); await flushPromises()
    expect(view.get('[data-test="trial-amount"]').text()).toBe('$15.00')
    expect(view.text()).toContain('该账号已领取')
    expect(view.find('[data-test="trial-claim"]').exists()).toBe(false)
  })
  it('shows the trial result without application details and keeps refresh available', async () => {
    getStatus.mockResolvedValue({
      ...status(),
      application: { ...application('granted'), granted_at: '2026-12-02T01:00:00Z', legacy: true },
    })
    const view = render()
    await flushPromises()
    expect(view.get('[data-test="trial-amount"]').text()).toBe('$15.00')
    expect(view.text()).toContain('已到账')
    expect(view.find('details').exists()).toBe(false)
    expect(view.text()).not.toContain(onsiteSupport.applicationDetails)
    expect(view.text()).not.toContain(onsiteSupport.createdAt)
    expect(view.text()).not.toContain(onsiteSupport.grantedAt)
    expect(view.text()).not.toContain(onsiteSupport.legacy)
    await view.get(`button[aria-label="${onsiteSupport.refresh}"]`).trigger('click')
    await flushPromises()
    expect(getStatus).toHaveBeenCalledTimes(2)
  })
  it('refreshes the balance after an immediate grant', async () => {
    claimTrial.mockResolvedValue({ ...status(), application: application('granted') })
    const view = render()
    await flushPromises()
    await view.get('[data-test="trial-claim"]').trigger('click')
    await flushPromises()
    expect(view.text()).toContain('已到账')
    expect(refreshUser).toHaveBeenCalledTimes(1)
    expect(view.find('.trial-section .mascot').exists()).toBe(false)
    expect(view.get('.trial-state-granted').text()).toContain('已到账')
  })
  it('cancels a preclaim check when another browser window signs into a different account', async () => {
    const view = render()
    await flushPromises()
    let finish!: (value: ReturnType<typeof status>) => void
    getStatus.mockReturnValueOnce(new Promise(resolve => { finish = resolve }))
    await view.get('[data-test="trial-claim"]').trigger('click')
    const signal = getStatus.mock.calls[1][0] as AbortSignal
    localStorage.setItem('auth_token', 'other-account')
    window.dispatchEvent(new StorageEvent('storage', { key: 'auth_token', newValue: 'other-account' }))
    await flushPromises()
    finish(status())
    await flushPromises()
    expect(signal.aborted).toBe(true)
    expect(claimTrial).not.toHaveBeenCalled()
    expect(view.get('[data-test="trial-claim"]').attributes('disabled')).toBeDefined()
  })
  it('reconciles a claim whose response was lost without submitting again', async () => {
    getStatus.mockResolvedValueOnce(status())
      .mockResolvedValueOnce(status())
      .mockResolvedValueOnce({ ...status(), application: application() })
    claimTrial.mockRejectedValueOnce(new Error('network'))
    const view = render()
    await flushPromises()
    await view.get('[data-test="trial-claim"]').trigger('click')
    await flushPromises()
    expect(claimTrial).toHaveBeenCalledTimes(1)
    expect(getStatus).toHaveBeenCalledTimes(3)
    expect(view.text()).toContain('等待人工审核')
    expect(view.find('[role="alert"]').exists()).toBe(false)
    expect(view.find('[data-test="trial-claim"]').exists()).toBe(false)
  })
  it('discards status responses from an earlier login session', async () => {
    let resolveOld!: (value: unknown) => void
    getStatus.mockReturnValueOnce(new Promise(resolve => { resolveOld = resolve }))
    const view = render()
    const oldSignal = getStatus.mock.calls[0][0] as AbortSignal
    reactive(actor).user = { id: 6, role: 'user' }
    reactive(actor).token = 'new-session'
    localStorage.setItem('auth_token', 'new-session')
    await flushPromises()
    expect(oldSignal.aborted).toBe(true)
    expect(getStatus).toHaveBeenCalledTimes(2)
    resolveOld({ ...status(), application: application('granted') })
    await flushPromises()
    expect(view.find('[data-test="trial-claim"]').exists()).toBe(true)
    expect(view.text()).not.toContain('已到账')
    expect(refreshUser).not.toHaveBeenCalled()
  })
  it('clears the transcript and ignores an old chat reply when the session changes', async () => {
    let resolveReply!: (value: unknown) => void
    chat.mockReturnValueOnce(new Promise(resolve => { resolveReply = resolve }))
    const view = render()
    await flushPromises()
    await view.get('[data-test="support-message"]').setValue('旧账号的问题')
    await view.get('[data-test="support-chat-form"]').trigger('submit')
    const oldSignal = chat.mock.calls[0][1] as AbortSignal
    reactive(actor).user = { id: 6, role: 'user' }
    reactive(actor).token = 'new-session'
    localStorage.setItem('auth_token', 'new-session')
    await flushPromises()
    resolveReply({ reply: '旧账号的回答', mode: 'faq', suggest_claim: true })
    await flushPromises()
    expect(oldSignal.aborted).toBe(true)
    expect(view.text()).not.toContain('旧账号')
    expect(view.findAll('.chat-message')).toHaveLength(0)
    expect((view.get('[data-test="support-message"]').element as HTMLTextAreaElement).value).toBe('')
  })
  it('polls pending applications only while visible and refreshes the balance after a grant', async () => {
    vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout'] })
    getStatus.mockResolvedValueOnce({ ...status(), application: application() }).mockResolvedValue({ ...status(), application: application('granted') })
    const view = render(); await flushPromises()
    Object.defineProperty(document, 'visibilityState', { configurable: true, value: 'hidden' })
    document.dispatchEvent(new Event('visibilitychange'))
    await vi.advanceTimersByTimeAsync(60000)
    expect(getStatus).toHaveBeenCalledTimes(1)
    Object.defineProperty(document, 'visibilityState', { configurable: true, value: 'visible' })
    document.dispatchEvent(new Event('visibilitychange')); await flushPromises()
    expect(view.text()).toContain('已到账')
    expect(refreshUser).toHaveBeenCalledTimes(1)
    view.unmount(); views.pop()
    await vi.advanceTimersByTimeAsync(60000)
    expect(getStatus).toHaveBeenCalledTimes(2)
  })
  it('sends at most eight prior entries without granting through chat', async () => {
    chat.mockResolvedValue({ reply: '<b>请点击领取</b>', mode: 'faq', suggest_claim: true })
    const view = render(); await flushPromises()
    expect(view.text()).toContain('AI 客服')
    for (let i = 0; i < 6; i++) {
      await view.get('[data-test="support-message"]').setValue(`问题${i}`)
      await view.get('[data-test="support-chat-form"]').trigger('submit'); await flushPromises()
    }
    expect(chat.mock.calls[5][0].history).toHaveLength(8)
    expect(chat.mock.calls[0][0].history).toEqual([])
    expect(claimTrial).not.toHaveBeenCalled()
    expect(view.find('b').exists()).toBe(false)
    expect(view.text()).toContain('<b>请点击领取</b>')
  })
  it('claims only after the user explicitly clicks the chat suggestion', async () => {
    chat.mockResolvedValue({ reply: '可以领取试吃', mode: 'faq', suggest_claim: true })
    claimTrial.mockResolvedValue({ ...status(), application: application() })
    const view = render()
    await flushPromises()
    await view.get('[data-test="support-message"]').setValue('如何领取？')
    await view.get('[data-test="support-chat-form"]').trigger('submit')
    await flushPromises()
    expect(claimTrial).not.toHaveBeenCalled()
    const scrollArea = view.get('.support-scroll').element as HTMLElement
    scrollArea.scrollTop = 500
    await view.get('[data-test="chat-trial-claim"]').trigger('click')
    await flushPromises()
    expect(claimTrial).toHaveBeenCalledTimes(1)
    expect(view.text()).toContain('等待人工审核')
    expect(scrollArea.scrollTop).toBe(0)
  })
  it('reveals a failed claim and its retry action above a long conversation', async () => {
    chat.mockResolvedValue({ reply: '可以领取试吃', mode: 'faq', suggest_claim: true })
    claimTrial.mockRejectedValue(new Error('offline'))
    const view = render()
    await flushPromises()
    await view.get('[data-test="support-message"]').setValue('如何领取？')
    await view.get('[data-test="support-chat-form"]').trigger('submit')
    await flushPromises()
    const scrollArea = view.get('.support-scroll').element as HTMLElement
    scrollArea.scrollTop = 500
    await view.get('[data-test="chat-trial-claim"]').trigger('click')
    await flushPromises()
    expect(view.find('.support-retry').exists()).toBe(true)
    expect(scrollArea.scrollTop).toBe(0)
  })
})
