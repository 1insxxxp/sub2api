import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount, type VueWrapper } from '@vue/test-utils'
import { reactive } from 'vue'
import { createI18n } from 'vue-i18n'
import { createMemoryHistory, createRouter } from 'vue-router'
import onsiteSupport from '@/i18n/locales/zh/onsiteSupport'
import FloatingSupport from '../FloatingSupport.vue'
import source from '../FloatingSupport.vue?raw'
import shellSource from '@/styles/workspace-shell.css?raw'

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
async function render(path = '/dashboard') {
  const router = createRouter({ history: createMemoryHistory(), routes: [
    { path: '/:pathMatch(.*)*', component: { template: '<main />' }, meta: { requiresAuth: true } },
  ] })
  await router.push(path)
  const view = mount(FloatingSupport, { attachTo: document.body,
    global: { stubs: { Transition: true }, plugins: [router, createI18n({ legacy: false, locale: 'zh', messages: { zh: { onsiteSupport } } })] } })
  views.push(view)
  return { view, router }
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
  vi.useRealTimers()
  vi.unstubAllGlobals()
})

describe('fixed support tools', () => {
  it('anchors the compact rail close to the viewport edge and aligns the panel beside it', () => {
    expect(source).toContain('right: max(0px, env(safe-area-inset-right))')
    expect(source).toContain('right: max(58px, calc(env(safe-area-inset-right) + 54px))')
    expect(source).toContain('right: max(56px, calc(env(safe-area-inset-right) + 54px))')
  })

  it('keeps the fixed rail out of page layout sizing', () => {
    expect(source).toContain('position: fixed')
    expect(source).toContain("data-toolbar-collapsed='true'")
    expect(source).toContain('transform: translateX(calc(100% - 24px))')
    expect(shellSource).not.toContain(':has(.passion-support-tools) .app-shell-content')
    expect(shellSource).not.toContain('--key-dock-inset')
  })

  it('stays fixed, preserves the old position preference and performs no idle polling', async () => {
    vi.useFakeTimers()
    const saved = JSON.stringify({ x: .35, y: .62 })
    localStorage.setItem('onsite-support:position:v2', saved)
    const { view } = await render()
    expect(view.find('[role="toolbar"]').exists()).toBe(true)
    expect(view.find('.support-dock-track').exists()).toBe(false)
    await vi.advanceTimersByTimeAsync(60000)
    expect(getStatus).not.toHaveBeenCalled()
    expect(localStorage.getItem('onsite-support:position:v2')).toBe(saved)
  })

  it('loads lazily, focuses the composer and restores the original trigger on Escape', async () => {
    const { view } = await render()
    expect(getStatus).not.toHaveBeenCalled()
    const trigger = view.get('[data-test="support-launcher"]')
    await trigger.trigger('click')
    await flushPromises()
    const composer = view.get('[data-test="support-message"]')
    expect(document.activeElement).toBe(composer.element)
    await composer.trigger('keydown', { key: 'Escape' })
    await flushPromises()
    expect(view.get('.support-window').isVisible()).toBe(false)
    expect(document.activeElement).toBe(trigger.element)
  })

  it('keeps conversation and draft when switching tools, minimizing and navigating', async () => {
    const { view, router } = await render()
    await view.get('[data-test="support-launcher"]').trigger('click')
    await flushPromises()
    await view.get('[data-test="support-message"]').setValue('Question')
    await view.get('[data-test="support-chat-form"]').trigger('submit')
    await flushPromises()
    await view.get('[data-test="support-message"]').setValue('Unsent draft')
    await view.get('[data-test="support-trial-tool"]').trigger('click')
    expect(view.find('[data-test="support-chat-form"]').exists()).toBe(false)
    await view.get('[data-test="support-launcher"]').trigger('click')
    await flushPromises()
    expect(view.get('[data-test="support-message"]').element).toHaveProperty('value', 'Unsent draft')
    expect(view.text()).toContain('Synthetic reply')
    await view.get('[data-test="support-close"]').trigger('click')
    await router.push('/keys')
    await view.get('[data-test="support-launcher"]').trigger('click')
    await flushPromises()
    expect(view.get('[data-test="support-message"]').element).toHaveProperty('value', 'Unsent draft')
    expect(view.text()).toContain('Synthetic reply')
  })

  it('responds to tablet breakpoints until the user chooses a toolbar state', async () => {
    const query = Object.assign(new EventTarget(), { matches: false })
    vi.stubGlobal('matchMedia', (media: string) => media === '(max-width: 1199px)' ? query : new EventTarget())
    const { view, router } = await render()
    const toggle = () => view.get('[data-test="support-toolbar-toggle"]')
    const resize = async (compact: boolean) => {
      query.matches = compact
      query.dispatchEvent(new Event('change'))
      await flushPromises()
    }
    await resize(true)
    expect(toggle().attributes('aria-expanded')).toBe('false')
    await resize(false)
    expect(toggle().attributes('aria-expanded')).toBe('true')
    await router.push('/model-status')
    await flushPromises()
    expect(toggle().attributes('aria-expanded')).toBe('false')
    await toggle().trigger('click')
    await resize(true)
    expect(toggle().attributes('aria-expanded')).toBe('true')
  })

  it('defaults to a tucked rail on reading pages, then honors the explicit toolbar choice', async () => {
    const { view, router } = await render()
    const rail = () => view.get('[data-test="support-toolbar-toggle"]').attributes('aria-expanded')
    expect(rail()).toBe('true')
    await router.push('/usage')
    await flushPromises()
    expect(rail()).toBe('false')
    expect(view.find('.usage-dock').exists()).toBe(true)
    await router.push('/affiliate')
    await flushPromises()
    expect(rail()).toBe('false')
    expect(view.find('.affiliate-dock').exists()).toBe(true)
    await router.push('/keys')
    await flushPromises()
    expect(rail()).toBe('true')
    expect(view.find('.usage-dock').exists()).toBe(false)
    expect(view.find('.affiliate-dock').exists()).toBe(false)
    await router.push('/usage')
    await flushPromises()
    await view.get('[data-test="support-toolbar-toggle"]').trigger('click')
    await router.push('/keys')
    await router.push('/usage')
    await flushPromises()
    expect(rail()).toBe('true')
    await router.push('/affiliate')
    await flushPromises()
    expect(rail()).toBe('true')
  })

  it('persists collapse preference without dismissing the assistant', async () => {
    const { view } = await render()
    await view.get('[data-test="support-toolbar-toggle"]').trigger('click')
    expect(localStorage.getItem('onsite-support:toolbar-collapsed:v1:5')).toBe('true')
    expect(view.find('[data-test="support-trial-tool"]').exists()).toBe(false)
    expect(view.get('[role="toolbar"]').attributes('data-collapsed')).toBe('true')
    expect(actor.supportBubbleDismissed).toBe(false)
  })

  it('defaults to a compact toolbar on mobile and respects an explicit expanded preference', async () => {
    vi.stubGlobal('matchMedia', (media: string) => Object.assign(new EventTarget(), { media, matches: media.includes('max-width') }))
    const a = await render()
    expect(a.view.findAll('[role="toolbar"] button')).toHaveLength(1)
    localStorage.setItem('onsite-support:toolbar-collapsed:v1:5', 'false')
    const b = await render()
    expect(b.view.findAll('[role="toolbar"] button')).toHaveLength(5)
  })

  it('keeps collapse preferences separate by account and migrates the old shared value once', async () => {
    localStorage.setItem('onsite-support:toolbar-collapsed:v1', 'true')
    const { view } = await render()
    expect(view.get('[role="toolbar"]').attributes('data-collapsed')).toBe('true')
    expect(localStorage.getItem('onsite-support:toolbar-collapsed:v1:5')).toBe('true')
    expect(localStorage.getItem('onsite-support:toolbar-collapsed:v1')).toBeNull()

    localStorage.setItem('onsite-support:toolbar-collapsed:v1:6', 'false')
    reactive(actor).user = { id: 6, role: 'user' }
    await flushPromises()
    expect(view.get('[role="toolbar"]').attributes('data-collapsed')).toBe('false')
    expect(view.findAll('[role="toolbar"] button')).toHaveLength(5)
  })

  it('navigates to check-in and scrolls the current workspace to the top', async () => {
    const { view, router } = await render()
    await view.get('[data-test="support-checkin-tool"]').trigger('click')
    await flushPromises()
    expect(router.currentRoute.value.path).toBe('/checkin')
    const scrollTo = vi.spyOn(window, 'scrollTo').mockImplementation(() => {})
    await view.get('[data-test="support-top-tool"]').trigger('click')
    expect(scrollTo).toHaveBeenCalledWith({ top: 0, behavior: 'smooth' })
  })

  it('uses the existing login dismissal and consumes only the legacy support query', async () => {
    const { view, router } = await render('/keys?support=open&keep=1#models')
    await flushPromises()
    expect(view.get('.support-window').isVisible()).toBe(true)
    expect(router.currentRoute.value.query).toEqual({ keep: '1' })
    expect(router.currentRoute.value.hash).toBe('#models')
    await view.get('[data-test="support-dismiss-for-login"]').trigger('click')
    expect(actor.supportBubbleDismissed).toBe(true)
  })

  it('clears the previous user conversation when identity changes', async () => {
    const { view } = await render()
    await view.get('[data-test="support-launcher"]').trigger('click')
    await flushPromises()
    await view.get('[data-test="support-message"]').setValue('Private draft')
    reactive(actor).user = { id: 6, role: 'user' }
    await flushPromises()
    expect(view.find('.support-window').exists()).toBe(false)
    await view.get('[data-test="support-launcher"]').trigger('click')
    await flushPromises()
    expect(view.get('[data-test="support-message"]').element).toHaveProperty('value', '')
  })
})
