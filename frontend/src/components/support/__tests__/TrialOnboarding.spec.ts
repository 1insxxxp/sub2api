import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { DOMWrapper, flushPromises, mount, type VueWrapper } from '@vue/test-utils'
import { reactive } from 'vue'
import { createI18n } from 'vue-i18n'
import { createMemoryHistory, createRouter } from 'vue-router'
import onsiteSupport from '@/i18n/locales/zh/onsiteSupport'
import FloatingSupport from '../FloatingSupport.vue'

const { getStatus, claimTrial, chat, refreshUser, actor } = vi.hoisted(() => ({
  getStatus: vi.fn(), claimTrial: vi.fn(), chat: vi.fn(), refreshUser: vi.fn(),
  actor: { user: { id: 5, role: 'user', created_at: '2026-12-02T00:00:00Z' }, token: 'session' },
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

const status = () => ({ enabled: true, amount: 15, ai_enabled: true, application: null })
const tokenFor = (userId: number, revision = 1) => `header.${btoa(JSON.stringify({ user_id: userId, revision }))}.signature`
const application = (state = 'pending') => ({
  id: 1, user_id: 5, email: '123456@qq.com', status: state, amount: 15,
  created_at: '2026-12-03T00:00:00Z', updated_at: '2026-12-03T00:00:00Z',
  review_reason: '', granted_at: null, legacy: false,
})
const views: VueWrapper[] = []
async function render(path = '/dashboard', onboardingBlocked = false) {
  const router = createRouter({
    history: createMemoryHistory(),
    routes: ['/dashboard', '/keys', '/login'].map(path => ({
      path, meta: { requiresAuth: path !== '/login' }, component: { template: '<main />' },
    })),
  })
  await router.push(path)
  const view = mount(FloatingSupport, {
    props: { onboardingBlocked },
    attachTo: document.body,
    global: {
      plugins: [router, createI18n({ legacy: false, locale: 'zh', messages: { zh: { onsiteSupport } } })],
      stubs: { Icon: true, Transition: false },
    },
  })
  views.push(view)
  return { view, router }
}
const welcome = () => document.querySelector('[data-test="trial-welcome"]')
const welcomeView = () => new DOMWrapper(welcome() as HTMLElement)
async function settle() {
  await vi.advanceTimersByTimeAsync(1000)
  await flushPromises()
}

beforeEach(() => {
  vi.resetAllMocks()
  vi.useFakeTimers({ toFake: ['Date', 'setTimeout', 'clearTimeout', 'requestAnimationFrame', 'cancelAnimationFrame'] })
  vi.setSystemTime(new Date('2026-12-03T00:00:00Z'))
  localStorage.clear()
  sessionStorage.clear()
  localStorage.setItem('auth_token', 'session')
  reactive(actor).token = 'session'
  reactive(actor).user = { id: 5, role: 'user', created_at: '2026-12-02T00:00:00Z' }
  Object.defineProperty(document, 'visibilityState', { configurable: true, value: 'visible' })
  getStatus.mockResolvedValue(status())
  refreshUser.mockResolvedValue({})
})
afterEach(() => {
  views.splice(0).forEach(view => view.unmount())
  document.body.innerHTML = ''
  vi.restoreAllMocks()
  vi.unstubAllGlobals()
  vi.unstubAllEnvs()
  vi.useRealTimers()
})

describe('local administrator trial welcome preview', () => {
  beforeEach(() => {
    vi.stubEnv('DEV', true)
    reactive(actor).user = { id: 5, role: 'admin', created_at: '2026-01-01T00:00:00Z' }
  })

  it('opens the welcome on explicit request without claiming or consuming the normal welcome marker', async () => {
    localStorage.setItem('onsite-support:trial-welcome:v1:5', '1')
    await render('/dashboard?trial_welcome=preview')
    await settle()
    expect(welcome()).not.toBeNull()
    expect(welcomeView().get('[data-test="trial-claim"]').exists()).toBe(true)
    expect(localStorage.getItem('onsite-support:trial-welcome:v1:5')).toBe('1')
    expect(claimTrial).not.toHaveBeenCalled()
    expect(chat).not.toHaveBeenCalled()
  })

  it('can be previewed again after reloading and leaves the seen marker untouched', async () => {
    const { view, router } = await render('/dashboard?trial_welcome=preview')
    await settle()
    expect(welcome()).not.toBeNull()
    await welcomeView().get('[data-test="trial-later"]').trigger('click')
    await router.push('/keys?trial_welcome=preview')
    await settle()
    expect(welcome()).toBeNull()
    view.unmount()
    await render('/dashboard?trial_welcome=preview')
    await settle()
    expect(welcome()).not.toBeNull()
    expect(localStorage.getItem('onsite-support:trial-welcome:v1:5')).toBeNull()
  })

  it.each(['pending', 'granted', 'rejected', 'disabled'])('previews the real %s state without resetting the application', async (state) => {
    getStatus.mockResolvedValue({ ...status(), enabled: state !== 'disabled', application: state === 'disabled' ? null : application(state) })
    await render('/dashboard?trial_welcome=preview')
    await settle()
    expect(welcome()).not.toBeNull()
    expect(welcomeView().find('[data-test="trial-claim"]').exists()).toBe(false)
    expect(welcomeView().get('[data-test="trial-later"]').text()).toBe(state === 'granted' ? '开始使用' : '知道了')
    expect(claimTrial).not.toHaveBeenCalled()
  })

  it('keeps a preview open when another tab consumes the normal welcome marker', async () => {
    await render('/dashboard?trial_welcome=preview')
    await settle()
    window.dispatchEvent(new StorageEvent('storage', { key: 'onsite-support:trial-welcome:v1:5', newValue: '1' }))
    await settle()
    expect(welcome()).not.toBeNull()
  })

  it('disables preview in a production build', async () => {
    vi.stubEnv('DEV', false)
    await render('/dashboard?trial_welcome=preview')
    await settle()
    expect(welcome()).toBeNull()
    expect(getStatus).not.toHaveBeenCalled()
  })

  it.each(['user', 'sub_admin'])('does not give an ineligible %s preview access', async (role) => {
    reactive(actor).user.role = role
    await render('/dashboard?trial_welcome=preview')
    await settle()
    expect(welcome()).toBeNull()
    expect(getStatus).not.toHaveBeenCalled()
  })

  it('keeps the normal welcome marker effective for ordinary new users', async () => {
    reactive(actor).user = { id: 5, role: 'user', created_at: '2026-12-02T00:00:00Z' }
    localStorage.setItem('onsite-support:trial-welcome:v1:5', '1')
    await render('/dashboard?trial_welcome=preview')
    await settle()
    expect(welcome()).toBeNull()
    expect(getStatus).not.toHaveBeenCalled()
  })

  it('waits for announcements and discards an outstanding preview after its parameter is removed', async () => {
    let finish!: (value: ReturnType<typeof status>) => void
    getStatus.mockReturnValueOnce(new Promise(resolve => { finish = resolve }))
    const { view, router } = await render('/dashboard?trial_welcome=preview', true)
    await settle()
    expect(getStatus).not.toHaveBeenCalled()
    await view.setProps({ onboardingBlocked: false })
    await settle()
    const signal = getStatus.mock.calls[0][0] as AbortSignal
    await router.push('/dashboard')
    await flushPromises()
    expect(signal.aborted).toBe(true)
    finish(status())
    await settle()
    expect(welcome()).toBeNull()
    expect(claimTrial).not.toHaveBeenCalled()
  })

  it('closes the preview when another account replaces the session', async () => {
    await render('/dashboard?trial_welcome=preview')
    await settle()
    expect(welcome()).not.toBeNull()
    localStorage.setItem('auth_token', 'another-account')
    window.dispatchEvent(new StorageEvent('storage', { key: 'auth_token', newValue: 'another-account' }))
    await settle()
    expect(welcome()).toBeNull()
    expect(claimTrial).not.toHaveBeenCalled()
  })
})

describe('new-user trial onboarding', () => {
  it('automatically offers the configured trial without claiming or opening chat', async () => {
    getStatus.mockResolvedValue({ ...status(), amount: 25 })
    await render()
    await settle()
    expect(welcome()).not.toBeNull()
    expect(welcomeView().text()).toContain('$25.00')
    expect(welcomeView().find('[data-test="support-chat-form"]').exists()).toBe(false)
    expect(welcomeView().get('[data-test="trial-later"]').text()).toBe('稍后领取')
    expect(claimTrial).not.toHaveBeenCalled()
    expect(chat).not.toHaveBeenCalled()
  })

  it('lets the user keep the mascot docked after disabling the welcome motion', async () => {
    const { view } = await render()
    await settle()
    expect(welcome()).not.toBeNull()

    await welcomeView().get('[data-test="trial-disable-roaming"]').trigger('click')
    await settle()

    expect(sessionStorage.getItem('onsite-support:roaming-disabled:v1:5')).toBe('1')
    expect(welcome()).toBeNull()
    expect(view.attributes('style')).toContain('--support-dock-x: 100%')
    expect(view.attributes('style')).toContain('--support-dock-y: 100%')
    await vi.advanceTimersByTimeAsync(90000)
    expect(view.attributes('data-motion')).not.toBe('walking')

    await view.get('[data-test="support-launcher"]').trigger('click')
    expect(view.get('[data-test="support-launcher"]').attributes('aria-expanded')).toBe('true')

    view.unmount()
    const restored = (await render()).view
    await settle()
    expect(welcome()).toBeNull()
    expect(restored.attributes('style')).toContain('--support-dock-x: 100%')
    expect(restored.attributes('style')).toContain('--support-dock-y: 100%')
  })

  it.each([
    ['older user', 'user', '2026-11-25T00:00:00Z'],
    ['administrator', 'admin', '2026-12-02T00:00:00Z'],
    ['sub-administrator', 'sub_admin', '2026-12-02T00:00:00Z'],
    ['missing date', 'user', ''],
    ['invalid date', 'user', 'invalid'],
    ['future date', 'user', '2026-12-04T00:00:00Z'],
    ['seven-day boundary', 'user', '2026-11-26T00:00:00Z'],
  ])('does not prompt an ineligible %s', async (_, role, created_at) => {
    reactive(actor).user = { id: 5, role, created_at }
    await render()
    await settle()
    expect(welcome()).toBeNull()
    expect(getStatus).not.toHaveBeenCalled()
  })

  it.each(['pending', 'granted', 'rejected', 'disabled'])('does not prompt when trial state is %s', async (state) => {
    getStatus.mockResolvedValue({ ...status(), enabled: state !== 'disabled', application: state === 'disabled' ? null : application(state) })
    await render()
    await settle()
    expect(welcome()).toBeNull()
    expect(claimTrial).not.toHaveBeenCalled()
  })

  it('includes a registration just inside the seven-day window', async () => {
    reactive(actor).user.created_at = '2026-11-26T00:00:01Z'
    await render()
    await settle()
    expect(welcome()).not.toBeNull()
  })

  it('keeps the guide and explicit claim usable after the same account refreshes in another window', async () => {
    reactive(actor).token = tokenFor(5)
    localStorage.setItem('auth_token', actor.token)
    claimTrial.mockResolvedValue({ ...status(), application: application('granted') })
    await render()
    await settle()
    const refreshed = tokenFor(5, 2)
    localStorage.setItem('auth_token', refreshed)
    window.dispatchEvent(new StorageEvent('storage', { key: 'auth_token', newValue: refreshed }))
    await flushPromises()
    expect(welcome()).not.toBeNull()
    await welcomeView().get('[data-test="trial-claim"]').trigger('click')
    await flushPromises()
    expect(claimTrial).toHaveBeenCalledTimes(1)
    expect(welcomeView().text()).toContain('已到账')
  })

  it('keeps a pending eligibility request valid after a same-account token refresh', async () => {
    reactive(actor).token = tokenFor(5)
    localStorage.setItem('auth_token', actor.token)
    let finish!: (value: ReturnType<typeof status>) => void
    getStatus.mockReturnValueOnce(new Promise(resolve => { finish = resolve }))
    await render()
    await settle()
    const refreshed = tokenFor(5, 2)
    localStorage.setItem('auth_token', refreshed)
    window.dispatchEvent(new StorageEvent('storage', { key: 'auth_token', newValue: refreshed }))
    finish(status())
    await flushPromises()
    expect(welcome()).not.toBeNull()
  })

  it('closes the guide when a JWT belongs to a different account', async () => {
    reactive(actor).token = tokenFor(5)
    localStorage.setItem('auth_token', actor.token)
    await render()
    await settle()
    const otherAccount = tokenFor(6)
    localStorage.setItem('auth_token', otherAccount)
    window.dispatchEvent(new StorageEvent('storage', { key: 'auth_token', newValue: otherAccount }))
    await flushPromises()
    expect(welcome()).toBeNull()
    expect(claimTrial).not.toHaveBeenCalled()
  })

  it('remembers dismissal across remounts and keeps the launcher usable', async () => {
    const { view } = await render()
    await settle()
    await welcomeView().get('[data-test="trial-later"]').trigger('click')
    await settle()
    expect(welcome()).toBeNull()
    await view.get('[data-test="support-launcher"]').trigger('click')
    await flushPromises()
    expect(view.find('[data-test="trial-claim"]').exists()).toBe(true)
    view.unmount()
    await render()
    await settle()
    expect(welcome()).toBeNull()
  })

  it('isolates the once-per-browser marker by account', async () => {
    await render()
    await settle()
    await welcomeView().get('[data-test="trial-later"]').trigger('click')
    reactive(actor).user = { ...actor.user, id: 6 }
    await settle()
    expect(welcome()).not.toBeNull()
    expect(claimTrial).not.toHaveBeenCalled()
  })

  it('keeps the current session usable when browser storage is unavailable', async () => {
    vi.spyOn(Storage.prototype, 'getItem').mockImplementation(() => { throw new Error('blocked') })
    vi.spyOn(Storage.prototype, 'setItem').mockImplementation(() => { throw new Error('blocked') })
    const { router } = await render()
    await settle()
    expect(welcome()).not.toBeNull()
    await welcomeView().get('[data-test="trial-later"]').trigger('click')
    await router.push('/keys')
    await settle()
    expect(welcome()).toBeNull()
    reactive(actor).user = { ...actor.user, id: 6 }
    await settle()
    expect(welcome()).not.toBeNull()
    reactive(actor).user = { ...actor.user, id: 5 }
    await settle()
    expect(welcome()).toBeNull()
  })

  it('waits while the support window has been opened manually', async () => {
    const { view } = await render()
    await view.get('[data-test="support-launcher"]').trigger('click')
    await settle()
    expect(welcome()).toBeNull()
    expect(view.get('[data-test="support-launcher"]').attributes('aria-expanded')).toBe('true')
    await view.get('[data-test="support-close"]').trigger('click')
    await settle()
    expect(welcome()).not.toBeNull()
  })

  it('waits for a protected, visible page and for announcements to close', async () => {
    const { view, router } = await render('/login', true)
    await settle()
    expect(getStatus).not.toHaveBeenCalled()
    await router.push('/dashboard')
    await settle()
    expect(getStatus).not.toHaveBeenCalled()
    Object.defineProperty(document, 'visibilityState', { configurable: true, value: 'hidden' })
    document.dispatchEvent(new Event('visibilitychange'))
    await view.setProps({ onboardingBlocked: false })
    await settle()
    expect(getStatus).not.toHaveBeenCalled()
    Object.defineProperty(document, 'visibilityState', { configurable: true, value: 'visible' })
    document.dispatchEvent(new Event('visibilitychange'))
    await settle()
    expect(welcome()).not.toBeNull()
    await view.setProps({ onboardingBlocked: true })
    await settle()
    expect(welcome()).toBeNull()
    await view.setProps({ onboardingBlocked: false })
    await settle()
    expect(welcome()).not.toBeNull()
  })

  it('ignores the previous account status response after an account switch', async () => {
    let resolveOld!: (value: ReturnType<typeof status>) => void
    getStatus.mockReturnValueOnce(new Promise(resolve => { resolveOld = resolve }))
    const { view } = await render()
    await settle()
    const oldSignal = getStatus.mock.calls[0][0] as AbortSignal
    reactive(actor).user = { id: 6, role: 'user', created_at: '2026-11-01T00:00:00Z' }
    await flushPromises()
    expect(oldSignal.aborted).toBe(true)
    resolveOld(status())
    await settle()
    expect(welcome()).toBeNull()
    expect(view.find('[data-test="trial-claim"]').exists()).toBe(false)
  })

  it('discards eligibility after another window changes the authenticated session', async () => {
    let finish!: (value: ReturnType<typeof status>) => void
    getStatus.mockReturnValueOnce(new Promise(resolve => { finish = resolve }))
    await render()
    await settle()
    localStorage.setItem('auth_token', 'another-account')
    window.dispatchEvent(new StorageEvent('storage', { key: 'auth_token', newValue: 'another-account' }))
    finish(status())
    await settle()
    expect(welcome()).toBeNull()
    expect(localStorage.getItem('onsite-support:trial-welcome:v1:5')).toBeNull()
    expect(claimTrial).not.toHaveBeenCalled()
  })

  it('closes the guide and blocks claims after a cross-window account change', async () => {
    await render()
    await settle()
    localStorage.setItem('auth_token', 'another-account')
    window.dispatchEvent(new StorageEvent('storage', { key: 'auth_token', newValue: 'another-account' }))
    await flushPromises()
    expect(welcome()).toBeNull()
    expect(claimTrial).not.toHaveBeenCalled()
  })

  it('refreshes balance when a paused pending application is granted', async () => {
    claimTrial.mockResolvedValue({ ...status(), application: application('pending') })
    const { view } = await render()
    await settle()
    await welcomeView().get('[data-test="trial-claim"]').trigger('click')
    await flushPromises()
    expect(welcomeView().text()).toContain('等待人工审核')
    await view.setProps({ onboardingBlocked: true })
    getStatus.mockResolvedValue({ ...status(), application: application('granted') })
    await view.setProps({ onboardingBlocked: false })
    await flushPromises()
    expect(welcomeView().text()).toContain('已到账')
    expect(refreshUser).toHaveBeenCalledTimes(1)
  })

  it('retains keyboard focus when claiming replaces the focused button', async () => {
    claimTrial.mockResolvedValue({ ...status(), application: application('pending') })
    await render()
    await settle()
    const claim = welcomeView().get('[data-test="trial-claim"]')
    ;(claim.element as HTMLButtonElement).focus()
    await claim.trigger('click')
    await flushPromises()
    expect(welcome()?.contains(document.activeElement)).toBe(true)
    document.body.focus()
    const tab = new KeyboardEvent('keydown', { key: 'Tab', bubbles: true, cancelable: true })
    document.dispatchEvent(tab)
    expect(tab.defaultPrevented).toBe(true)
    expect(welcome()?.contains(document.activeElement)).toBe(true)
  })

  it('retries a failed eligibility request on navigation without marking it seen', async () => {
    getStatus.mockRejectedValueOnce(new Error('offline'))
    const { router } = await render()
    await settle()
    expect(welcome()).toBeNull()
    await router.push('/keys')
    await settle()
    expect(welcome()).not.toBeNull()
  })

  it('cancels the eligibility request when unmounted and discards late responses', async () => {
    let finish!: (value: ReturnType<typeof status>) => void
    getStatus.mockReturnValueOnce(new Promise(resolve => { finish = resolve }))
    const { view } = await render()
    await settle()
    const signal = getStatus.mock.calls[0][0] as AbortSignal
    view.unmount()
    expect(signal.aborted).toBe(true)
    finish(status())
    await settle()
    expect(welcome()).toBeNull()
    expect(localStorage.getItem('onsite-support:trial-welcome:v1:5')).toBeNull()
  })

  it('does not consume the welcome marker when another tab displays it first', async () => {
    let finish!: (value: ReturnType<typeof status>) => void
    getStatus.mockReturnValueOnce(new Promise(resolve => { finish = resolve }))
    await render()
    await settle()
    const signal = getStatus.mock.calls[0][0] as AbortSignal
    const key = 'onsite-support:trial-welcome:v1:5'
    localStorage.setItem(key, '1')
    window.dispatchEvent(new StorageEvent('storage', { key, newValue: '1' }))
    finish(status())
    await settle()
    expect(signal.aborted).toBe(true)
    expect(welcome()).toBeNull()
  })

  it('serializes simultaneous welcome presentations with a browser lock', async () => {
    const locks = new Set<string>()
    const waiting: Array<() => void> = []
    const request = vi.fn((key: string, _options: unknown, callback: (lock: object | null) => void) => {
      const available = !locks.has(key)
      if (available) locks.add(key)
      return new Promise<void>(resolve => waiting.push(() => {
        try {
          callback(available ? {} : null)
        } finally {
          if (available) locks.delete(key)
          resolve()
        }
      }))
    })
    vi.stubGlobal('navigator', { locks: { request } })
    await render()
    await render()
    await settle()
    expect(request).toHaveBeenCalledTimes(2)
    waiting.forEach(release => release())
    await flushPromises()
    expect(document.querySelectorAll('[data-test="trial-welcome"]')).toHaveLength(1)
    expect(localStorage.getItem('onsite-support:trial-welcome:v1:5')).toBe('1')
  })

  it('closes a duplicate welcome when another window marks it seen', async () => {
    await render()
    await settle()
    window.dispatchEvent(new StorageEvent('storage', { key: 'onsite-support:trial-welcome:v1:5', newValue: '1' }))
    await settle()
    expect(welcome()).toBeNull()
    expect(claimTrial).not.toHaveBeenCalled()
  })

  it('shows a Chinese retry message if an explicit claim fails', async () => {
    claimTrial.mockRejectedValue(new Error('upstream error'))
    await render()
    await settle()
    await welcomeView().get('[data-test="trial-claim"]').trigger('click')
    await flushPromises()
    expect(welcomeView().get('[role="alert"]').text()).toContain('领取暂未完成')
    expect(welcomeView().get('[data-test="trial-claim"]').attributes('disabled')).toBeUndefined()
    expect(welcomeView().text()).not.toContain('upstream error')
    claimTrial.mockResolvedValue({ ...status(), application: application('pending') })
    await welcomeView().get('[data-test="trial-claim"]').trigger('click')
    await flushPromises()
    expect(welcomeView().text()).toContain('等待人工审核')
  })

  it.each(['pending', 'granted'])('keeps the %s result visible after an explicit claim', async (state) => {
    claimTrial.mockResolvedValue({ ...status(), application: application(state) })
    await render()
    await settle()
    await welcomeView().get('[data-test="trial-claim"]').trigger('click')
    await flushPromises()
    expect(claimTrial).toHaveBeenCalledTimes(1)
    expect(welcomeView().text()).toContain(state === 'granted' ? '已到账' : '等待人工审核')
    expect(welcomeView().find('[data-test="trial-claim"]').exists()).toBe(false)
    expect(welcomeView().get('[data-test="trial-later"]').text()).toBe(state === 'granted' ? '开始使用' : '知道了')
    expect(refreshUser).toHaveBeenCalledTimes(state === 'granted' ? 1 : 0)
  })

  it('traps keyboard focus and lets Escape postpone the trial', async () => {
    await render()
    await settle()
    const dialog = welcomeView()
    const later = dialog.get('[data-test="trial-later"]')
    ;(later.element as HTMLButtonElement).focus()
    await later.trigger('keydown', { key: 'Tab' })
    expect(document.activeElement).toBe(dialog.get('[data-test="trial-claim"]').element)
    await dialog.get('[data-test="trial-claim"]').trigger('keydown', { key: 'Tab', shiftKey: true })
    expect(document.activeElement).toBe(later.element)
    document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }))
    await settle()
    expect(welcome()).toBeNull()
    expect(claimTrial).not.toHaveBeenCalled()
  })
})
