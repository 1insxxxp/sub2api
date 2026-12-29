import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount, type VueWrapper } from '@vue/test-utils'
import { reactive } from 'vue'
import { createI18n } from 'vue-i18n'
import { createMemoryHistory, createRouter } from 'vue-router'
import onsiteSupport from '@/i18n/locales/zh/onsiteSupport'
import FloatingSupport from '../FloatingSupport.vue'

const { actor, getStatus, claimTrial, chat, refreshUser } = vi.hoisted(() => ({
  actor: { user: { id: 5, role: 'user' }, token: 'session', supportBubbleDismissed: false },
  getStatus: vi.fn(), claimTrial: vi.fn(), chat: vi.fn(), refreshUser: vi.fn(),
}))
// Keep the dormant chat flow covered while its production entry points are off.
vi.mock('../onlineSupport', () => ({ onlineSupportEnabled: true }))
vi.mock('@/api/support', () => ({ getStatus, claimTrial, chat }))
vi.mock('@/stores/auth', () => ({ useAuthStore: () => {
  const state = reactive(actor)
  return {
    get user() { return state.user }, get token() { return state.token },
    get supportBubbleDismissed() { return state.supportBubbleDismissed },
    dismissSupportBubble() { state.supportBubbleDismissed = true }, refreshUser,
  }
} }))

const views: VueWrapper[] = []
const status = () => ({ enabled: true, amount: 15, ai_enabled: true, application: null })
async function render() {
  const router = createRouter({ history: createMemoryHistory(), routes: [
    { path: '/:pathMatch(.*)*', component: { template: '<main />' }, meta: { requiresAuth: true } },
  ] })
  await router.push('/dashboard')
  const view = mount(FloatingSupport, { attachTo: document.body,
    global: { stubs: { Transition: true }, plugins: [router, createI18n({ legacy: false, locale: 'zh', messages: { zh: { onsiteSupport } } })] } })
  views.push(view)
  return view
}
async function open(view: VueWrapper) {
  await view.get('[data-test="support-launcher"]').trigger('click')
  await flushPromises()
}
beforeEach(() => {
  vi.clearAllMocks()
  localStorage.clear()
  localStorage.setItem('auth_token', 'session')
  reactive(actor).user = { id: 5, role: 'user' }
  reactive(actor).token = 'session'
  reactive(actor).supportBubbleDismissed = false
  vi.stubGlobal('matchMedia', (media: string) => Object.assign(new EventTarget(), { media, matches: false }))
  Object.defineProperty(document, 'visibilityState', { configurable: true, value: 'visible' })
  getStatus.mockResolvedValue(status())
  refreshUser.mockResolvedValue({})
  chat.mockResolvedValue({ reply: 'Synthetic reply', mode: 'ai', suggest_claim: false })
})
afterEach(() => {
  views.splice(0).forEach(view => view.unmount())
  document.body.innerHTML = ''
  vi.restoreAllMocks()
  vi.useRealTimers()
  vi.unstubAllGlobals()
})

describe('support toolbar session and input regression', () => {
  it('keeps trial usable without presenting chat when AI is disabled', async () => {
    getStatus.mockResolvedValue({ ...status(), ai_enabled: false })
    const view = await render()
    await open(view)
    expect(view.find('[data-test="support-chat-form"]').exists()).toBe(false)
    expect(view.get('[data-test="trial-claim"]').exists()).toBe(true)
    expect(chat).not.toHaveBeenCalled()
  })

  it('sends Enter once and preserves Shift+Enter, modifier keys and IME composition', async () => {
    const view = await render()
    await open(view)
    const composer = view.get('[data-test="support-message"]')
    await composer.setValue('Synthetic question')
    for (const extra of [{ shiftKey: true }, { isComposing: true }, { ctrlKey: true }, { metaKey: true }]) {
      await composer.trigger('keydown', { key: 'Enter', ...extra })
    }
    expect(chat).not.toHaveBeenCalled()
    await composer.trigger('keydown', { key: 'Enter' })
    await flushPromises()
    expect(chat).toHaveBeenCalledTimes(1)
  })

  it('pauses pending status polling while minimized or the document is hidden', async () => {
    vi.useFakeTimers()
    getStatus.mockResolvedValue({ ...status(), application: { status: 'pending', amount: 15 } })
    const view = await render()
    await open(view)
    await view.get('[data-test="support-close"]').trigger('click')
    const minimizedCalls = getStatus.mock.calls.length
    await vi.advanceTimersByTimeAsync(45000)
    expect(getStatus).toHaveBeenCalledTimes(minimizedCalls)
    await open(view)
    Object.defineProperty(document, 'visibilityState', { configurable: true, value: 'hidden' })
    document.dispatchEvent(new Event('visibilitychange'))
    const hiddenCalls = getStatus.mock.calls.length
    await vi.advanceTimersByTimeAsync(45000)
    expect(getStatus).toHaveBeenCalledTimes(hiddenCalls)
  })

  it('preserves conversation during a same-account token refresh', async () => {
    const view = await render()
    await open(view)
    await view.get('[data-test="support-message"]').setValue('Private draft')
    localStorage.setItem('auth_token', 'refreshed')
    reactive(actor).token = 'refreshed'
    await flushPromises()
    expect(view.get('[data-test="support-message"]').element).toHaveProperty('value', 'Private draft')
  })

  it('aborts an outstanding reply when another tab changes the authenticated session', async () => {
    let resolveReply!: (value: unknown) => void
    chat.mockReturnValueOnce(new Promise(resolve => { resolveReply = resolve }))
    const view = await render()
    await open(view)
    await view.get('[data-test="support-message"]').setValue('Private question')
    await view.get('[data-test="support-chat-form"]').trigger('submit')
    const signal = chat.mock.calls[0][1] as AbortSignal
    localStorage.setItem('auth_token', 'other-user')
    window.dispatchEvent(new StorageEvent('storage', { key: 'auth_token', newValue: 'other-user' }))
    await flushPromises()
    expect(signal.aborted).toBe(true)
    resolveReply({ reply: 'Private response', mode: 'ai', suggest_claim: false })
    await flushPromises()
    expect(view.find('.support-window').exists()).toBe(false)
    expect(view.text()).not.toContain('Private response')
  })

  it('tracks visual viewport offset and keyboard height while retaining all controls', async () => {
    const visual = Object.assign(new EventTarget(), { width: 390, height: 844, offsetTop: 0, offsetLeft: 0 })
    vi.stubGlobal('visualViewport', visual)
    const view = await render()
    await open(view)
    expect(view.get('.support-window').classes()).not.toContain('support-window-compact')
    visual.height = 280
    visual.offsetTop = 30
    visual.dispatchEvent(new Event('resize'))
    await flushPromises()
    const root = view.get('.floating-support')
    expect(root.attributes('style')).toContain('--support-height: 280px')
    expect(root.attributes('style')).toContain('--support-top: 30px')
    expect(root.classes()).toContain('support-tools-short')
    expect(view.get('.support-window').classes()).toContain('support-window-compact')
    await view.get('[data-test="support-close"]').trigger('click')
    await flushPromises()
    expect(document.activeElement).toBe(view.get('[data-test="support-launcher"]').element)
  })

  it('suspends tools and status polling while a blocking announcement is visible', async () => {
    const view = await render()
    await view.setProps({ onboardingBlocked: true })
    await open(view)
    expect(view.get('.floating-support').attributes('inert')).toBeDefined()
    expect(view.find('.support-window').exists()).toBe(false)
    expect(getStatus).not.toHaveBeenCalled()
  })
})
