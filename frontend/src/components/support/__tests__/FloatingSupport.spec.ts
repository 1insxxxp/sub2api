import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount, type VueWrapper } from '@vue/test-utils'
import { reactive } from 'vue'
import { createI18n } from 'vue-i18n'
import { createMemoryHistory, createRouter } from 'vue-router'
import onsiteSupport from '@/i18n/locales/zh/onsiteSupport'
import FloatingSupport from '../FloatingSupport.vue'
import SupportYolk from '../SupportYolk.vue'

const { getStatus, claimTrial, chat, refreshUser, actor } = vi.hoisted(() => ({
  getStatus: vi.fn(), claimTrial: vi.fn(), chat: vi.fn(), refreshUser: vi.fn(),
  actor: { user: { id: 5, role: 'user' }, token: 'session', supportBubbleDismissed: false },
}))
vi.mock('@/api/support', () => ({ getStatus, claimTrial, chat }))
vi.mock('@/stores/auth', () => ({ useAuthStore: () => {
  const state = reactive(actor)
  return {
    get user() { return state.user },
    get token() { return state.token },
    get supportBubbleDismissed() { return state.supportBubbleDismissed },
    dismissSupportBubble() {
      state.supportBubbleDismissed = true
      localStorage.setItem('onsite-support:dismissed-for-login', '1')
    },
    refreshUser,
  }
} }))

const status = () => ({ enabled: true, amount: 15, ai_enabled: true, application: null })
const views: VueWrapper[] = []
async function render(path = '/dashboard') {
  const router = createRouter({
    history: createMemoryHistory(),
    routes: ['/dashboard', '/admin/dashboard', '/admin/workbench', '/admin/prompt-audit', '/keys', '/custom/:id', '/orders', '/purchase', '/batch-image', '/images', '/docs/batch-image', '/redeem', '/balance-transfer', '/model-status', '/model-plaza', '/payment/:view'].map(path => ({ path, component: { template: '<main />' } })),
  })
  await router.push(path)
  const view = mount(FloatingSupport, {
    attachTo: document.body,
    global: {
      plugins: [router, createI18n({ legacy: false, locale: 'zh', messages: { zh: { onsiteSupport } } })],
      stubs: { Icon: true, Transition: false },
    },
  })
  views.push(view)
  return { view, router }
}

beforeEach(() => {
  vi.resetAllMocks()
  vi.stubGlobal('matchMedia', (query: string) => Object.assign(new EventTarget(), {
    media: query, matches: query !== '(prefers-reduced-motion: reduce)',
  }))
  localStorage.clear()
  localStorage.setItem('auth_token', 'session')
  reactive(actor).user = { id: 5, role: 'user' }
  reactive(actor).token = 'session'
  reactive(actor).supportBubbleDismissed = false
  Object.defineProperty(document, 'visibilityState', { configurable: true, value: 'visible' })
  getStatus.mockResolvedValue(status())
  refreshUser.mockResolvedValue({})
  chat.mockResolvedValue({ reply: '可以在密钥页面创建 API 密钥。', mode: 'ai', suggest_claim: false })
})
afterEach(() => {
  views.splice(0).forEach(view => view.unmount())
  document.body.innerHTML = ''
  vi.useRealTimers()
  vi.unstubAllGlobals()
})

describe('floating support', () => {
  it.each(['/custom/guide', '/admin/dashboard', '/admin/workbench', '/admin/prompt-audit', '/orders', '/purchase', '/batch-image', '/images', '/docs/batch-image', '/redeem', '/balance-transfer', '/model-status', '/model-plaza', '/payment/qrcode', '/payment/result'])('parks on %s and restores position without changing the saved preference', async path => {
    const saved = JSON.stringify({ x: .35, y: .62 })
    localStorage.setItem('onsite-support:position:v2', saved)
    const { view, router } = await render(path)
    const dock = view.get('.floating-support').element as HTMLElement
    expect(dock.style.getPropertyValue('--support-dock-x')).toBe('100%')
    expect(dock.style.getPropertyValue('--support-dock-y')).toBe('100%')
    expect(dock.dataset.tucked).toBe('true')
    await router.push('/keys')
    await flushPromises()
    expect(dock.style.getPropertyValue('--support-dock-x')).toBe('35%')
    expect(dock.style.getPropertyValue('--support-dock-y')).toBe('62%')
    expect(localStorage.getItem('onsite-support:position:v2')).toBe(saved)
  })

  it('renders the classic yolk face with two eyes inside the accessible launcher', async () => {
    const { view } = await render()
    const button = view.get('[data-test="support-launcher"]')
    expect(button.attributes('aria-label')).toBeTruthy()
    expect(button.get('.mascot').attributes('aria-hidden')).toBe('true')
    expect(button.findAll('.face > i')).toHaveLength(2)
    expect(button.find('.cheek').exists()).toBe(false)
  })

  it('uses the trial-only window and hint when AI is not configured', async () => {
    vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout', 'requestAnimationFrame', 'cancelAnimationFrame'] })
    getStatus.mockResolvedValue({ ...status(), ai_enabled: false })
    const { view } = await render()
    await vi.advanceTimersByTimeAsync(8000)
    expect(view.get('[data-test="support-hint"]').text()).toBe('点我领取试吃')
    await view.get('[data-test="support-hint"]').trigger('click')
    await flushPromises()
    expect(view.get('.support-window').classes()).toContain('support-window-trial-only')
    expect(view.find('[data-test="support-chat-form"]').exists()).toBe(false)
    expect(view.get('#onsite-support-title').text()).toBe('蛋黄欢迎你')
    expect(view.get('.trial-label').text()).toBe('新人试吃')
  })

  it('does not offer chat after a trial has been granted when AI is not configured', async () => {
    vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout', 'requestAnimationFrame', 'cancelAnimationFrame'] })
    getStatus.mockResolvedValue({ ...status(), ai_enabled: false, application: { status: 'granted' } })
    const { view } = await render()
    await vi.advanceTimersByTimeAsync(8000)
    expect(view.find('[data-test="support-hint"]').exists()).toBe(false)
  })
  async function dockFixture() {
    const { view } = await render()
    const area = view.get('.support-dock-track')
    const button = view.get('[data-test="support-launcher"]')
    vi.spyOn(area.element, 'getBoundingClientRect').mockReturnValue(new DOMRect(10, 10, 300, 600))
    vi.spyOn(button.element, 'getBoundingClientRect').mockReturnValue(new DOMRect(310, 490, 52, 52))
    const pointer = (type: string, x: number, y: number) => button.trigger(type, {
      pointerId: 7, button: 0, isPrimary: true, clientX: x, clientY: y,
    })
    const click = async (detail = 1) => {
      button.element.dispatchEvent(new MouseEvent('click', { detail, bubbles: true }))
      await flushPromises()
    }
    return { view, button, pointer, click }
  }

  it('prevents native link dragging only when the launcher accepts a mouse grab', async () => {
    const { button } = await dockFixture()
    const press = (mouseButton: number) => {
      const event = Object.assign(new MouseEvent('pointerdown', {
        bubbles: true, cancelable: true, button: mouseButton, clientX: 320, clientY: 500,
      }), { pointerId: 1, pointerType: 'mouse', isPrimary: true })
      button.element.dispatchEvent(event)
      return event.defaultPrevented
    }
    expect(press(2)).toBe(false)
    expect(press(0)).toBe(true)
  })

  it('continues a stationary grab outside the launcher when pointer capture is unavailable', async () => {
    const { view, button, pointer, click } = await dockFixture()
    Object.defineProperty(button.element, 'setPointerCapture', { value: undefined })
    await pointer('pointerdown', 320, 500)
    const outside = (type: string, id = 7) => document.body.dispatchEvent(
      Object.assign(new MouseEvent(type, { bubbles: true, clientX: 170, clientY: 260 }), { pointerId: id }),
    )
    outside('pointermove', 8)
    await flushPromises()
    expect(view.classes()).not.toContain('support-dragging')
    outside('pointermove')
    await flushPromises()
    expect(view.classes()).toContain('support-dragging')
    outside('pointerup')
    await click()
    expect(JSON.parse(localStorage.getItem('onsite-support:position:v2')!)).toEqual({ x: .5, y: .4 })
    expect(button.attributes('aria-expanded')).toBe('false')
  })

  it('accepts the next grab after the window loses focus during a press', async () => {
    const { button, pointer } = await dockFixture()
    await pointer('pointerdown', 320, 500)
    window.dispatchEvent(new Event('blur'))
    await flushPromises()
    expect(button.get('.mascot').classes()).not.toContain('mascot-held')
    await pointer('pointerdown', 320, 500)
    await pointer('pointerup', 170, 260)
    expect(JSON.parse(localStorage.getItem('onsite-support:position:v2')!)).toEqual({ x: .5, y: .4 })
  })

  async function awaitWalk(view: VueWrapper) {
    for (let i = 0; i < 320 && view.attributes('data-motion') !== 'walking'; i++) {
      await vi.advanceTimersByTimeAsync(100)
    }
    expect(view.attributes('data-motion')).toBe('walking')
  }

  it('squishes while held and restarts the gentle bounce on every click', async () => {
    vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout', 'requestAnimationFrame', 'cancelAnimationFrame'] })
    const { view, button, pointer, click } = await dockFixture()
    await pointer('pointerdown', 320, 500)
    expect(button.get('.mascot').classes()).toContain('mascot-held')
    expect(button.attributes('aria-expanded')).toBe('false')
    await pointer('pointerup', 320, 500)
    await click()
    expect(button.get('.mascot').classes()).not.toContain('mascot-held')
    expect(button.get('.mascot').classes()).toContain('mascot-pressed')
    expect(button.attributes('aria-expanded')).toBe('true')
    const entrance = button.get('.support-entrance').element
    const firstMascot = button.get('.mascot').element
    await vi.advanceTimersByTimeAsync(600)
    expect(button.classes()).toContain('support-pressed')
    await pointer('pointerdown', 320, 500)
    expect(button.get('.mascot').classes()).toContain('mascot-held')
    expect(button.classes()).not.toContain('support-pressed')
    await pointer('pointerup', 320, 500)
    await click()
    expect(button.get('.mascot').element).not.toBe(firstMascot)
    expect(button.get('.support-entrance').element).toBe(entrance)
    await vi.advanceTimersByTimeAsync(899)
    expect(button.classes()).toContain('support-pressed')
    await vi.advanceTimersByTimeAsync(1)
    expect(button.classes()).not.toContain('support-pressed')
    expect(view.get('[data-test="support-launcher"]').attributes('aria-expanded')).toBe('false')
  })

  it('cycles through a wave, wink, nod and tilt on successive activations', async () => {
    vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout', 'requestAnimationFrame', 'cancelAnimationFrame'] })
    const { button, click } = await dockFixture()
    const reactions = ['wave', 'wink', 'nod', 'tilt', 'wave']
    for (const reaction of reactions) {
      await click()
      expect(button.get('.mascot-pressed').classes()).toContain(`mascot-${reaction}`)
      await vi.advanceTimersByTimeAsync(900)
      expect(button.find('.mascot-pressed').exists()).toBe(false)
    }
  })

  it('acknowledges pointer hover and keyboard focus without a sticky touch reaction', async () => {
    const { button } = await dockFixture()
    await button.trigger('pointerenter', { pointerType: 'touch' })
    expect(button.get('.mascot').classes()).not.toContain('mascot-attentive')
    await button.trigger('pointerenter', { pointerType: 'mouse' })
    expect(button.get('.mascot').classes()).toContain('mascot-attentive')
    await button.trigger('pointerleave')
    expect(button.get('.mascot').classes()).not.toContain('mascot-attentive')
    const element = button.element as HTMLButtonElement
    element.focus()
    await flushPromises()
    expect(button.get('.mascot').classes()).toContain('mascot-attentive')
    element.blur()
    await flushPromises()
    expect(button.get('.mascot').classes()).not.toContain('mascot-attentive')
  })

  it('changes from a squish to a directional drag pose and releases without opening the panel', async () => {
    const { view, button, pointer, click } = await dockFixture()
    const mascot = button.get('.mascot')
    await pointer('pointerdown', 320, 500)
    expect(mascot.classes()).toContain('mascot-held')
    await pointer('pointermove', 317, 500)
    expect(mascot.classes()).toContain('mascot-held')
    expect(mascot.classes()).not.toContain('mascot-dragging')
    await pointer('pointercancel', 320, 500)
    expect(mascot.classes()).not.toContain('mascot-held')
    expect(button.classes()).not.toContain('support-pressed')

    const dragTilt = () => parseFloat((view.element as HTMLElement).style.getPropertyValue('--support-drag-tilt'))
    await pointer('pointerdown', 320, 500)
    await pointer('pointermove', 120, 260)
    expect(mascot.classes()).not.toContain('mascot-held')
    expect(mascot.classes()).toContain('mascot-dragging')
    expect(dragTilt()).toBeLessThan(0)
    await pointer('pointermove', 180, 260)
    expect(dragTilt()).toBeGreaterThan(0)
    await pointer('pointerup', 180, 260)
    expect(mascot.classes()).not.toContain('mascot-dragging')
    await click()
    expect(button.classes()).not.toContain('support-pressed')
    expect(button.attributes('aria-expanded')).toBe('false')

    await pointer('pointerdown', 320, 500)
    await pointer('pointermove', 120, 260)
    expect(mascot.classes()).toContain('mascot-dragging')
    await pointer('lostpointercapture', 120, 260)
    expect(mascot.classes()).toContain('mascot-dragging')
    document.body.dispatchEvent(Object.assign(
      new MouseEvent('pointerup', { bubbles: true, clientX: 170, clientY: 260 }), { pointerId: 7 },
    ))
    await flushPromises()
    expect(mascot.classes()).not.toContain('mascot-dragging')
    expect(JSON.parse(localStorage.getItem('onsite-support:position:v2')!)).toEqual({ x: .5, y: .4 })
  })

  it('bounces on keyboard activation and clears its reaction timer on unmount', async () => {
    vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout', 'requestAnimationFrame', 'cancelAnimationFrame'] })
    const { view, button, click } = await dockFixture()
    await click(0)
    expect(button.get('.mascot').classes()).toContain('mascot-pressed')
    await vi.advanceTimersByTimeAsync(800)
    expect(button.classes()).toContain('support-pressed')
    view.unmount()
    expect(vi.getTimerCount()).toBe(0)
  })

  it('rests where dropped and preserves the manually saved position', async () => {
    vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout', 'requestAnimationFrame', 'cancelAnimationFrame'] })
    const { view, button, pointer } = await dockFixture()
    expect(view.attributes('data-side')).toBe('right')
    await pointer('pointerdown', 320, 500)
    await pointer('pointermove', 120, 260)
    await pointer('pointerup', 120, 260)
    button.element.dispatchEvent(new MouseEvent('click', { detail: 1, bubbles: true }))
    await flushPromises()
    expect(view.attributes('data-side')).toBe('left')
    expect(button.attributes('aria-expanded')).toBe('false')
    expect(view.attributes('style')).toContain('--support-dock-x: 33.33333333333333%')
    const restored = (await render()).view
    expect(restored.attributes('data-side')).toBe('left')
    expect(restored.attributes('style')).toContain('--support-dock-x: 33.33333333333333%')
    await vi.advanceTimersByTimeAsync(3999)
    expect(view.attributes('data-motion')).toBe('free')
    await vi.advanceTimersByTimeAsync(1)
    expect(view.attributes('data-motion')).toBe('resting')
    expect(view.attributes('style')).toContain('--support-dock-x: 33.33333333333333%')
    await pointer('pointerdown', 320, 500)
    await pointer('pointermove', 450, 900)
    await pointer('pointerup', 450, 900)
    expect(view.attributes('data-side')).toBe('right')
    expect(view.attributes('style')).toContain('--support-dock-y: 100%')
  })

  it.each([0, 1])('walks across the track from edge %s and continues from its new resting place', async (x) => {
    vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout', 'requestAnimationFrame', 'cancelAnimationFrame'] })
    localStorage.setItem('onsite-support:position:v2', JSON.stringify({ x, y: 0 }))
    const random = vi.spyOn(Math, 'random').mockReturnValue(.82)
    const { view, button } = await dockFixture()
    const saved = localStorage.getItem('onsite-support:position:v2')
    await awaitWalk(view)
    expect(button.get('.mascot').classes()).toContain('mascot-walking')
    expect(button.attributes('aria-expanded')).toBe('false')
    const element = view.element as HTMLElement
    const walkX = parseFloat(element.style.getPropertyValue('--support-walk-x'))
    const walkY = parseFloat(element.style.getPropertyValue('--support-walk-y'))
    expect(Math.sign(walkX)).toBe(x === 0 ? 1 : -1)
    expect(walkY).toBeGreaterThan(300)
    await vi.advanceTimersByTimeAsync(parseFloat(element.style.getPropertyValue('--support-walk-ms')))
    expect(view.attributes('data-motion')).toBe('resting')
    expect(view.attributes('data-tucked')).toBe('false')
    const point = () => ['x', 'y'].map(axis => Number(element.style.getPropertyValue('--support-dock-ratio-' + axis)))
    expect(point()[0]).toBeCloseTo(x + walkX / 300)
    expect(point()[1]).toBeCloseTo(walkY / 600)
    random.mockReturnValue(.24)
    const start = point()
    await awaitWalk(view)
    expect(point()).toEqual(start)
    expect(Math.hypot(parseFloat(element.style.getPropertyValue('--support-walk-x')), parseFloat(element.style.getPropertyValue('--support-walk-y')))).toBeGreaterThan(10)
    expect(localStorage.getItem('onsite-support:position:v2')).toBe(saved)
    random.mockRestore()
  })

  it('stops a walk at the rendered position when approached or activated', async () => {
    vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout', 'requestAnimationFrame', 'cancelAnimationFrame'] })
    const { view, button, click } = await dockFixture()
    await awaitWalk(view)
    expect(view.attributes('data-motion')).toBe('walking')
    vi.mocked(button.element.getBoundingClientRect).mockReturnValue(new DOMRect(220, 430, 52, 52))
    await button.trigger('pointerenter', { pointerType: 'mouse' })
    expect(view.attributes('data-motion')).toBe('free')
    expect(view.attributes('style')).toContain('--support-dock-x: 70%')
    expect(view.attributes('style')).toContain('--support-dock-y: 70%')
    await vi.advanceTimersByTimeAsync(40000)
    expect(view.attributes('data-motion')).toBe('free')
    await button.trigger('pointerleave')
    await awaitWalk(view)
    expect(view.attributes('data-motion')).toBe('walking')
    await click()
    expect(view.attributes('data-motion')).toBe('free')
    expect(button.attributes('aria-expanded')).toBe('true')
    await vi.advanceTimersByTimeAsync(40000)
    expect(view.attributes('data-motion')).toBe('free')
  })

  it('plays different finite gestures between walks and cancels them on hover', async () => {
    vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout', 'requestAnimationFrame', 'cancelAnimationFrame'] })
    const random = vi.spyOn(Math, 'random').mockReturnValue(.5)
    const { view, button } = await dockFixture()
    const pose = () => button.getComponent(SupportYolk).props().ambient
    async function awaitPose() {
      for (let i = 0; i < 160 && !pose(); i++) await vi.advanceTimersByTimeAsync(100)
      expect(pose()).toBeTruthy()
      return pose()
    }
    const first = await awaitPose()
    await vi.advanceTimersByTimeAsync(2400)
    expect(pose()).toBeUndefined()
    await awaitWalk(view)
    await vi.advanceTimersByTimeAsync(parseFloat((view.element as HTMLElement).style.getPropertyValue('--support-walk-ms')))
    expect(await awaitPose()).not.toBe(first)
    await button.trigger('pointerenter', { pointerType: 'mouse' })
    expect(pose()).toBeUndefined()
    await vi.advanceTimersByTimeAsync(45000)
    expect(pose()).toBeUndefined()
    expect(view.attributes('data-motion')).not.toBe('walking')
    random.mockRestore()
  })

  it('keeps the launcher at its visible rocket position when the mouse approaches to drag', async () => {
    vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout', 'requestAnimationFrame', 'cancelAnimationFrame'] })
    const { view, button, pointer, click } = await dockFixture()
    await vi.advanceTimersByTimeAsync(5000)
    expect(button.getComponent(SupportYolk).props().ambient).toBe('launch')
    vi.mocked(button.element.getBoundingClientRect).mockReturnValue(new DOMRect(190, 430, 52, 52))
    await button.trigger('pointerenter', { pointerType: 'mouse' })
    expect(view.attributes('style')).toContain('--support-dock-x: 60%')
    expect(view.attributes('style')).toContain('--support-dock-y: 70%')
    await pointer('pointerdown', 216, 456)
    await pointer('pointermove', 186, 396)
    await pointer('pointerup', 186, 396)
    await click()
    expect(JSON.parse(localStorage.getItem('onsite-support:position:v2')!)).toEqual({ x: .5, y: .6 })
    expect(button.attributes('aria-expanded')).toBe('false')
  })

  it('shows the rocket on the first quiet pause even when the random roll would skip a gesture', async () => {
    vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout', 'requestAnimationFrame', 'cancelAnimationFrame'] })
    const random = vi.spyOn(Math, 'random').mockReturnValue(.99)
    try {
      const { button } = await dockFixture()
      await vi.advanceTimersByTimeAsync(7000)
      expect(button.getComponent(SupportYolk).props().ambient).toBe('launch')
      await button.trigger('pointerenter', { pointerType: 'mouse' })
      expect(button.getComponent(SupportYolk).props().ambient).toBeUndefined()
    } finally {
      random.mockRestore()
    }
  })

  it.each([
    ['sing', .46],
    ['dance', .54],
    ['play', .625],
    ['shades', .71],
    ['celebrate', .79],
    ['doze', .875],
    ['fried-rice', .96],
  ] as const)('randomly plays %s and stops it as soon as the mascot is approached', async (gesture, choice) => {
    vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout', 'requestAnimationFrame', 'cancelAnimationFrame'] })
    const random = vi.spyOn(Math, 'random').mockReturnValue(.5)
    try {
      const { button } = await dockFixture()
      await vi.advanceTimersByTimeAsync(7000)
      await button.trigger('pointerenter', { pointerType: 'mouse' })
      const randomValues = [0, .5, .99, choice]
      random.mockImplementation(() => randomValues.shift() ?? .5)
      await button.trigger('pointerleave')
      await vi.advanceTimersByTimeAsync(2500)
      expect(button.getComponent(SupportYolk).props().ambient).toBe(gesture)
      await button.trigger('pointerenter', { pointerType: 'mouse' })
      expect(button.getComponent(SupportYolk).props().ambient).toBeUndefined()
    } finally {
      random.mockRestore()
    }
  })

  it.each([0, 1])('preserves the independent edge reveal when a walk is interrupted at edge %s', async (x) => {
    vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout', 'requestAnimationFrame', 'cancelAnimationFrame'] })
    localStorage.setItem('onsite-support:position:v2', JSON.stringify({ x, y: 0 }))
    const { view, button } = await dockFixture()
    await awaitWalk(view)
    const tuckX = x === 0 ? -20 : 20
    vi.mocked(button.element.getBoundingClientRect).mockReturnValue(new DOMRect(10 + 300 * x + tuckX, 10, 52, 52))
    const computedStyle = window.getComputedStyle.bind(window)
    const styleSpy = vi.spyOn(window, 'getComputedStyle').mockImplementation((element) => {
      const style = computedStyle(element)
      if (element === button.element) Object.defineProperty(style, 'transform', { value: `matrix(1, 0, 0, 1, ${tuckX}, 0)` })
      return style
    })
    vi.stubGlobal('DOMMatrixReadOnly', class { m41 = tuckX; m42 = 0 })
    await button.trigger('pointerenter', { pointerType: 'mouse' })
    styleSpy.mockRestore()
    expect(view.attributes('data-motion')).toBe('free')
    expect(view.attributes('style')).toContain(`--support-dock-x: ${100 * x}%`)
  })

  it.each([
    { x: 0, hovered: false },
    { x: 1, hovered: false },
    { x: 0, hovered: true },
    { x: 1, hovered: true },
  ])('anchors a drag after the edge reveal at edge $x with hover $hovered', async ({ x, hovered }) => {
    vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout', 'requestAnimationFrame', 'cancelAnimationFrame'] })
    localStorage.setItem('onsite-support:position:v2', JSON.stringify({ x, y: 0.5 }))
    const { view, button, pointer } = await dockFixture()
    await awaitWalk(view)
    const tuckX = x === 0 ? -20 : 20
    const anchorX = 10 + 300 * x
    vi.mocked(button.element.getBoundingClientRect).mockReturnValue(new DOMRect(anchorX + tuckX, 310, 52, 52))
    const computedStyle = window.getComputedStyle.bind(window)
    const styleSpy = vi.spyOn(window, 'getComputedStyle').mockImplementation((element) => {
      const style = computedStyle(element)
      if (element === button.element) Object.defineProperty(style, 'transform', { value: `matrix(1, 0, 0, 1, ${tuckX}, 0)` })
      return style
    })
    vi.stubGlobal('DOMMatrixReadOnly', class { m41 = tuckX; m42 = 0 })
    const pointerX = anchorX + tuckX + 26
    if (hovered) {
      await button.trigger('pointerenter', { pointerType: 'mouse' })
      expect(view.attributes('data-motion')).toBe('free')
    }
    await pointer('pointerdown', pointerX, 336)
    styleSpy.mockRestore()
    await vi.advanceTimersByTimeAsync(400)
    const distance = x === 0 ? 30 : -30
    await pointer('pointermove', pointerX + distance, 336)
    await pointer('pointerup', pointerX + distance, 336)
    const point = JSON.parse(localStorage.getItem('onsite-support:position:v2')!)
    expect(point.x).toBeCloseTo(x + distance / 300)
    expect(point.y).toBe(0.5)
    expect(view.attributes('data-motion')).toBe('free')
  })

  it('anchors dragging during a walk and clears all timers on unmount', async () => {
    vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout', 'requestAnimationFrame', 'cancelAnimationFrame'] })
    const { view, button, pointer, click } = await dockFixture()
    await awaitWalk(view)
    vi.mocked(button.element.getBoundingClientRect).mockReturnValue(new DOMRect(220, 430, 52, 52))
    await pointer('pointerdown', 230, 440)
    expect(view.attributes('data-motion')).toBe('free')
    await pointer('pointermove', 200, 410)
    await pointer('pointerup', 200, 410)
    expect(view.attributes('style')).toContain('--support-dock-x: 60%')
    expect(view.attributes('style')).toContain('--support-dock-y: 65%')
    await click()
    expect(button.attributes('aria-expanded')).toBe('false')
    view.unmount()
    await vi.advanceTimersByTimeAsync(1000)
    expect(vi.getTimerCount()).toBe(0)
  })

  it('pauses autonomous walks for a focused hint and onboarding', async () => {
    vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout', 'requestAnimationFrame', 'cancelAnimationFrame'] })
    const { view } = await dockFixture()
    await vi.advanceTimersByTimeAsync(8000)
    const hint = view.get('[data-test="support-hint"]')
    const hintButton = hint.element as HTMLButtonElement
    hintButton.focus()
    await flushPromises()
    await vi.advanceTimersByTimeAsync(40000)
    expect(view.attributes('data-motion')).toBe('resting')
    expect(view.find('[data-test="support-hint"]').exists()).toBe(true)
    hintButton.blur()
    await view.setProps({ onboardingBlocked: true })
    await vi.advanceTimersByTimeAsync(40000)
    expect(view.attributes('data-motion')).toBe('resting')
    await view.setProps({ onboardingBlocked: false })
    await awaitWalk(view)
    expect(view.attributes('data-motion')).toBe('walking')
  })

  it.each(['hidden', 'resize', 'reduced-motion'])('interrupts a walk on %s and respects reduced motion', async (reason) => {
    vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout', 'requestAnimationFrame', 'cancelAnimationFrame'] })
    const preference = Object.assign(new EventTarget(), { matches: false })
    vi.stubGlobal('matchMedia', () => preference)
    const { view, button } = await dockFixture()
    await awaitWalk(view)
    expect(view.attributes('data-motion')).toBe('walking')
    vi.mocked(button.element.getBoundingClientRect).mockReturnValue(new DOMRect(220, 430, 52, 52))
    if (reason === 'hidden') {
      Object.defineProperty(document, 'visibilityState', { configurable: true, value: 'hidden' })
      document.dispatchEvent(new Event('visibilitychange'))
    } else if (reason === 'resize') {
      window.dispatchEvent(new Event('resize'))
    } else {
      preference.matches = true
      preference.dispatchEvent(new Event('change'))
    }
    await flushPromises()
    expect(view.attributes('data-motion')).toBe('free')
    expect(view.attributes('style')).toContain('--support-dock-x: 70%')
    await view.setProps({ onboardingBlocked: true })
    await vi.advanceTimersByTimeAsync(40000)
    expect(view.attributes('data-motion')).not.toBe('walking')
  })

  it('keeps autonomous walking off when reduced motion is already enabled', async () => {
    vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout', 'requestAnimationFrame', 'cancelAnimationFrame'] })
    vi.stubGlobal('matchMedia', () => Object.assign(new EventTarget(), { matches: true }))
    const { view, button } = await dockFixture()
    await vi.advanceTimersByTimeAsync(90000)
    expect(view.attributes('data-motion')).toBe('resting')
    expect(button.getComponent(SupportYolk).props().ambient).toBeUndefined()
  })

  it('tucks at rest and reveals itself while the launcher is hovered or keyboard focused', async () => {
    vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout', 'requestAnimationFrame', 'cancelAnimationFrame'] })
    localStorage.setItem('onsite-support:position:v2', JSON.stringify({ x: 1, y: 0.8 }))
    const { view, button } = await dockFixture()
    expect(view.attributes('data-tucked')).toBe('false')
    const random = vi.spyOn(Math, 'random').mockReturnValueOnce(.5) // Keep the first walk after the idle check.
    try {
      await vi.advanceTimersByTimeAsync(9400)
    } finally {
      random.mockRestore()
    }
    expect(view.attributes('data-tucked')).toBe('true')
    expect(view.find('[data-test="support-hint"]').exists()).toBe(true)
    await button.trigger('pointerenter', { pointerType: 'mouse' })
    expect(view.attributes('data-tucked')).toBe('false')
    await vi.advanceTimersByTimeAsync(8000)
    expect(view.find('[data-test="support-hint"]').exists()).toBe(false)
    await button.trigger('pointerleave')
    expect(view.attributes('data-tucked')).toBe('true')
    const element = button.element as HTMLButtonElement
    element.focus()
    await flushPromises()
    expect(view.attributes('data-tucked')).toBe('false')
    element.blur()
    await flushPromises()
    expect(view.attributes('data-tucked')).toBe('true')
    await vi.advanceTimersByTimeAsync(600)
    expect(view.find('[data-test="support-hint"]').exists()).toBe(true)
  })

  it.each([
    { side: 'right', x: 1, left: 348, down: 354, moved: 334, expected: '93.33333333333333%' },
    { side: 'left', x: 0, left: -28, down: 16, moved: 36, expected: '6.666666666666667%' },
  ])('anchors dragging to the visible edge when grabbing a tucked $side launcher', async ({ x, left, down, moved, expected }) => {
    vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout', 'requestAnimationFrame', 'cancelAnimationFrame'] })
    localStorage.setItem('onsite-support:position:v2', JSON.stringify({ x, y: 0.8 }))
    const { view, button, pointer } = await dockFixture()
    await vi.advanceTimersByTimeAsync(6900)
    vi.mocked(button.element.getBoundingClientRect).mockReturnValue(new DOMRect(left, 490, 52, 52))
    await pointer('pointerdown', down, 500)
    expect(view.attributes('data-motion')).toBe('free')
    await pointer('pointermove', moved, 500)
    expect(view.attributes('style')).toContain(`--support-dock-x: ${expected}`)
    await pointer('pointerup', moved, 500)
    button.element.dispatchEvent(new MouseEvent('click', { detail: 1, bubbles: true }))
    await flushPromises()
    expect(button.attributes('aria-expanded')).toBe('false')
  })

  it('only invites unclaimed users to claim and updates the bubble after a successful claim', async () => {
    vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout', 'requestAnimationFrame', 'cancelAnimationFrame'] })
    const { view } = await render()
    await vi.advanceTimersByTimeAsync(8000)
    await flushPromises()
    expect(view.get('[data-test="support-hint"]').text()).toBe('点我领取试吃')
    await view.get('[data-test="support-hint"]').trigger('click')
    await flushPromises()
    await vi.advanceTimersByTimeAsync(200)
    expect(view.find('[data-test="support-hint"]').exists()).toBe(false)
    expect(view.get('[data-test="support-launcher"]').classes()).toContain('support-pressed')
    claimTrial.mockResolvedValue({ ...status(), application: {
      id: 9, user_id: 5, status: 'granted', amount: 15, review_reason: '', legacy: false,
      created_at: '2026-12-03T01:00:00Z', granted_at: '2026-12-03T01:00:00Z',
    } })
    await view.get('[data-test="trial-claim"]').trigger('click')
    await flushPromises()
    await view.get('[data-test="support-close"]').trigger('click')
    const launcher = view.get('[data-test="support-launcher"]').element as HTMLButtonElement
    launcher.blur()
    await flushPromises()
    await vi.advanceTimersByTimeAsync(8000)
    expect(view.get('[data-test="support-hint"]').text()).toBe('有问题点我')
  })

  it('keeps unknown trial status generic and cleans up idle work when hidden or unmounted', async () => {
    vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout', 'requestAnimationFrame', 'cancelAnimationFrame'] })
    getStatus.mockRejectedValue(new Error('offline'))
    const { view } = await render()
    await vi.advanceTimersByTimeAsync(8000)
    expect(view.get('[data-test="support-hint"]').text()).toBe('有问题点我')
    Object.defineProperty(document, 'visibilityState', { configurable: true, value: 'hidden' })
    document.dispatchEvent(new Event('visibilitychange'))
    await flushPromises()
    await vi.advanceTimersByTimeAsync(200)
    expect(view.find('[data-test="support-hint"]').exists()).toBe(false)
    const calls = getStatus.mock.calls.length
    await vi.advanceTimersByTimeAsync(90000)
    expect(getStatus).toHaveBeenCalledTimes(calls)
    view.unmount()
    expect(vi.getTimerCount()).toBe(0)
  })

  it.each([
    ['pending', '试吃审核中，有问题点我'],
    ['granted', '有问题点我'],
    ['rejected', '有问题点我'],
  ])('shows the appropriate idle hint for a %s application', async (state, text) => {
    vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout', 'requestAnimationFrame', 'cancelAnimationFrame'] })
    getStatus.mockResolvedValue({ ...status(), application: {
      id: 1, user_id: 5, status: state, amount: 15, legacy: state === 'granted',
    } })
    const { view } = await render()
    await vi.advanceTimersByTimeAsync(8000)
    expect(view.get('[data-test="support-hint"]').text()).toBe(text)
    expect(claimTrial).not.toHaveBeenCalled()
  })

  it('spaces idle hints apart and keeps disabled trials generic', async () => {
    vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout', 'requestAnimationFrame', 'cancelAnimationFrame'] })
    getStatus.mockResolvedValue({ ...status(), enabled: false })
    const { view } = await render()
    await vi.advanceTimersByTimeAsync(8000)
    expect(view.get('[data-test="support-hint"]').text()).toBe('有问题点我')
    await vi.advanceTimersByTimeAsync(7000)
    expect(view.find('[data-test="support-hint"]').exists()).toBe(false)
    await vi.advanceTimersByTimeAsync(25000)
    expect(view.get('[data-test="support-hint"]').text()).toBe('有问题点我')
    expect(getStatus).toHaveBeenCalledTimes(1)
  })

  it('does not restart the hint cooldown when a short walk ends', async () => {
    vi.useFakeTimers({ toFake: ['Date', 'setTimeout', 'clearTimeout', 'requestAnimationFrame', 'cancelAnimationFrame'] })
    const random = vi.spyOn(Math, 'random').mockReturnValue(.1)
    const { view } = await dockFixture()
    await vi.advanceTimersByTimeAsync(7000)
    expect(view.find('[data-test="support-hint"]').exists()).toBe(true)
    await awaitWalk(view)
    await vi.advanceTimersByTimeAsync(parseFloat((view.element as HTMLElement).style.getPropertyValue('--support-walk-ms')) + 1000)
    expect(view.attributes('data-motion')).toBe('resting')
    expect(view.find('[data-test="support-hint"]').exists()).toBe(false)
    random.mockRestore()
  })

  it('aborts and discards an idle status request when the user changes', async () => {
    vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout', 'requestAnimationFrame', 'cancelAnimationFrame'] })
    let resolveStatus!: (value: unknown) => void
    getStatus.mockReturnValueOnce(new Promise(resolve => { resolveStatus = resolve }))
    const { view } = await render()
    await vi.advanceTimersByTimeAsync(8000)
    const signal = getStatus.mock.calls[0][0] as AbortSignal
    reactive(actor).user = { id: 6, role: 'user' }
    await flushPromises()
    expect(signal.aborted).toBe(true)
    resolveStatus(status())
    getStatus.mockResolvedValue({ ...status(), enabled: false })
    await vi.advanceTimersByTimeAsync(8000)
    expect(view.get('[data-test="support-hint"]').text()).toBe('有问题点我')
  })

  it('refreshes idle status so approval elsewhere changes the next hint', async () => {
    vi.useFakeTimers({ toFake: ['Date', 'setTimeout', 'clearTimeout', 'requestAnimationFrame', 'cancelAnimationFrame'] })
    getStatus.mockResolvedValue({ ...status(), application: { status: 'pending' } })
    const { view } = await render()
    await vi.advanceTimersByTimeAsync(8000)
    expect(view.get('[data-test="support-hint"]').text()).toBe('试吃审核中，有问题点我')
    getStatus.mockResolvedValue({ ...status(), application: { status: 'granted' } })
    await vi.advanceTimersByTimeAsync(64000)
    expect(view.get('[data-test="support-hint"]').text()).toBe('有问题点我')
    expect(getStatus).toHaveBeenCalledTimes(2)
  })

  it('pauses idle return when the launcher receives keyboard focus', async () => {
    vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout', 'requestAnimationFrame', 'cancelAnimationFrame'] })
    const { view } = await render()
    const button = view.get('[data-test="support-launcher"]')
    const element = button.element as HTMLButtonElement
    element.focus()
    await flushPromises()
    await vi.advanceTimersByTimeAsync(10000)
    expect(view.attributes('data-motion')).toBe('free')
    element.blur()
    await flushPromises()
    await vi.advanceTimersByTimeAsync(6900)
    expect(view.attributes('data-motion')).toBe('resting')
  })

  it('keeps the hint available while it has keyboard focus', async () => {
    vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout', 'requestAnimationFrame', 'cancelAnimationFrame'] })
    const { view } = await render()
    await vi.advanceTimersByTimeAsync(8000)
    const hint = view.get('[data-test="support-hint"]')
    const element = hint.element as HTMLButtonElement
    element.focus()
    await vi.advanceTimersByTimeAsync(12000)
    expect(view.find('[data-test="support-hint"]').exists()).toBe(true)
    element.blur()
    await vi.advanceTimersByTimeAsync(8000)
    expect(view.find('[data-test="support-hint"]').exists()).toBe(false)
  })

  it('waits while hovered and lets a user grab it again while resting', async () => {
    vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout', 'requestAnimationFrame', 'cancelAnimationFrame'] })
    const { view, button, pointer } = await dockFixture()
    await button.trigger('pointerenter', { pointerType: 'mouse' })
    await vi.advanceTimersByTimeAsync(10000)
    expect(view.attributes('data-motion')).toBe('free')
    await button.trigger('pointerleave')
    await vi.advanceTimersByTimeAsync(6100)
    expect(view.attributes('data-motion')).toBe('resting')
    vi.mocked(button.element.getBoundingClientRect).mockReturnValue(new DOMRect(160, 250, 52, 52))
    await pointer('pointerdown', 170, 260)
    expect(view.attributes('data-motion')).toBe('free')
    expect(view.attributes('style')).toContain('--support-dock-x: 50%')
    await vi.advanceTimersByTimeAsync(1000)
    expect(view.attributes('data-motion')).toBe('free')
    await pointer('pointerup', 170, 260)
    await vi.advanceTimersByTimeAsync(6900)
    expect(view.attributes('data-motion')).toBe('resting')
  })

  it('restores the previous dock after pointer cancellation and allows an ordinary tap', async () => {
    const { view, button, pointer } = await dockFixture()
    const original = view.attributes('style')
    await pointer('pointerdown', 320, 500)
    await pointer('pointermove', 80, 120)
    expect(view.attributes('style')).not.toBe(original)
    await pointer('pointercancel', 80, 120)
    expect(view.attributes('style')).toBe(original)
    await pointer('pointerdown', 320, 500)
    await pointer('pointermove', 322, 501)
    await pointer('pointerup', 322, 501)
    button.element.dispatchEvent(new MouseEvent('click', { detail: 1, bubbles: true }))
    await flushPromises()
    expect(button.attributes('aria-expanded')).toBe('true')
  })

  it('loads on first open and focuses the composer', async () => {
    const { view } = await render()
    expect(getStatus).not.toHaveBeenCalled()
    expect(view.find('[role="dialog"]').exists()).toBe(false)
    await view.get('[data-test="support-launcher"]').trigger('click')
    await flushPromises()
    const dialog = view.get('[role="dialog"]')
    expect(view.get('[data-test="support-launcher"]').attributes('aria-controls')).toBe(dialog.attributes('id'))
    expect(view.get('[data-test="support-launcher"]').attributes('aria-expanded')).toBe('true')
    expect(getStatus).toHaveBeenCalledTimes(1)
    expect(document.activeElement).toBe(view.get('[data-test="support-message"]').element)
    expect(view.text()).toContain('AI 客服')
  })

  it('retains chat and draft across minimizing and route navigation', async () => {
    const { view, router } = await render()
    await view.get('[data-test="support-launcher"]').trigger('click')
    await flushPromises()
    await view.get('[data-test="support-message"]').setValue('如何创建密钥？')
    await view.get('[data-test="support-chat-form"]').trigger('submit')
    await flushPromises()
    await view.get('[data-test="support-message"]').setValue('下一个问题')
    await view.get('[data-test="support-close"]').trigger('click')
    await router.push('/keys')
    await view.get('[data-test="support-launcher"]').trigger('click')
    await flushPromises()
    expect(view.text()).toContain('可以在密钥页面创建 API 密钥。')
    expect((view.get('[data-test="support-message"]').element as HTMLTextAreaElement).value).toBe('下一个问题')
    expect(chat).toHaveBeenCalledTimes(1)
    expect(claimTrial).not.toHaveBeenCalled()
  })

  it('closes with Escape and returns focus to the launcher', async () => {
    const { view } = await render()
    await view.get('[data-test="support-launcher"]').trigger('click')
    await flushPromises()
    await view.get('[data-test="support-message"]').trigger('keydown', { key: 'Escape' })
    await flushPromises()
    expect(view.get('[data-test="support-launcher"]').attributes('aria-expanded')).toBe('false')
    expect(document.activeElement).toBe(view.get('[data-test="support-launcher"]').element)
  })

  it('preserves an open conversation when the access token is refreshed', async () => {
    const { view } = await render()
    await view.get('[data-test="support-launcher"]').trigger('click')
    await flushPromises()
    await view.get('[data-test="support-message"]').setValue('继续聊')
    localStorage.setItem('auth_token', 'refreshed-access-token')
    reactive(actor).token = 'refreshed-access-token'
    await flushPromises()
    expect(view.get('[data-test="support-launcher"]').attributes('aria-expanded')).toBe('true')
    expect((view.get('[data-test="support-message"]').element as HTMLTextAreaElement).value).toBe('继续聊')
    expect(getStatus).toHaveBeenCalledTimes(1)
  })

  it('keeps a dismissed mascot settled at the bottom-right while allowing deliberate activation', async () => {
    vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout', 'requestAnimationFrame', 'cancelAnimationFrame'] })
    const { view, router } = await render()
    const launcher = view.get('[data-test="support-launcher"]')
    const launcherElement = launcher.element as HTMLButtonElement
    await launcher.trigger('click')
    await flushPromises()
    await vi.advanceTimersByTimeAsync(200)
    await view.get('[data-test="support-dismiss-for-login"]').trigger('click')
    await flushPromises()
    await vi.advanceTimersByTimeAsync(200)
    expect(view.get('.support-window').isVisible()).toBe(false)
    expect(document.activeElement).toBe(launcherElement)
    expect(view.attributes('data-dismissed')).toBe('true')
    expect(view.attributes('data-motion')).toBe('resting')
    expect(view.attributes('style')).toContain('--support-dock-x: 100%')
    expect(view.attributes('style')).toContain('--support-dock-y: 100%')
    expect(launcher.getComponent(SupportYolk).classes()).toContain('mascot-dismissed')

    await vi.advanceTimersByTimeAsync(90000)
    expect(view.attributes('data-motion')).toBe('resting')
    expect(view.find('[data-test="support-hint"]').exists()).toBe(false)

    view.unmount()
    reactive(actor).supportBubbleDismissed = localStorage.getItem('onsite-support:dismissed-for-login') === '1'
    const refreshed = await render('/dashboard')
    const refreshedLauncher = refreshed.view.get('[data-test="support-launcher"]')
    expect(refreshed.view.attributes('data-dismissed')).toBe('true')
    expect(refreshed.view.attributes('style')).toContain('--support-dock-x: 100%')
    expect(refreshed.view.attributes('style')).toContain('--support-dock-y: 100%')

    await router.push('/keys')
    await flushPromises()
    await refreshedLauncher.trigger('click')
    await flushPromises()
    expect(refreshedLauncher.attributes('aria-expanded')).toBe('true')
    expect(refreshed.view.get('.support-window').isVisible()).toBe(true)

    ;(refreshedLauncher.element as HTMLButtonElement).blur()
    await vi.advanceTimersByTimeAsync(8000)
    expect(refreshed.view.find('[data-test="support-hint"]').exists()).toBe(false)
  })

  it('suspends pending-application polling while minimized and refreshes on reopening', async () => {
    vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout'] })
    getStatus.mockResolvedValue({ ...status(), application: {
      id: 1, user_id: 5, status: 'pending', amount: 15, review_reason: '',
      created_at: '2026-12-02T01:00:00Z', granted_at: null,
    } })
    const { view } = await render()
    await view.get('[data-test="support-launcher"]').trigger('click')
    await flushPromises()
    await vi.advanceTimersByTimeAsync(15000)
    expect(getStatus).toHaveBeenCalledTimes(2)
    await view.get('[data-test="support-close"]').trigger('click')
    const launcher = view.get('[data-test="support-launcher"]').element as HTMLButtonElement
    launcher.blur()
    await flushPromises()
    await vi.advanceTimersByTimeAsync(60000)
    expect(getStatus).toHaveBeenCalledTimes(2)
    await view.get('[data-test="support-launcher"]').trigger('click')
    await flushPromises()
    expect(getStatus).toHaveBeenCalledTimes(3)
  })

  it('discards the previous session and its in-flight reply', async () => {
    let resolveReply!: (value: unknown) => void
    chat.mockReturnValueOnce(new Promise(resolve => { resolveReply = resolve }))
    const { view } = await render()
    await view.get('[data-test="support-launcher"]').trigger('click')
    await flushPromises()
    await view.get('[data-test="support-message"]').setValue('旧账号的问题')
    await view.get('[data-test="support-chat-form"]').trigger('submit')
    const oldSignal = chat.mock.calls[0][1] as AbortSignal
    reactive(actor).user = { id: 6, role: 'user' }
    reactive(actor).token = 'new-session'
    localStorage.setItem('auth_token', 'new-session')
    await flushPromises()
    resolveReply({ reply: '旧账号的回答', mode: 'ai', suggest_claim: false })
    await flushPromises()
    expect(oldSignal.aborted).toBe(true)
    expect(view.get('[data-test="support-launcher"]').attributes('aria-expanded')).toBe('false')
    await view.get('[data-test="support-launcher"]').trigger('click')
    await flushPromises()
    expect(view.text()).not.toContain('旧账号')
    expect(view.findAll('.chat-message')).toHaveLength(0)
  })

  it('opens from a legacy support link and consumes only its query flag', async () => {
    const { view, router } = await render('/dashboard?support=open&filter=active#summary')
    await flushPromises()
    expect(view.get('[data-test="support-launcher"]').attributes('aria-expanded')).toBe('true')
    expect(router.currentRoute.value.fullPath).toBe('/dashboard?filter=active#summary')
  })

  it('keeps the conversation inside the speech bubble clipping surface', async () => {
    const { view } = await render()
    await view.get('[data-test="support-launcher"]').trigger('click')
    await flushPromises()
    const body = view.get('[role="dialog"] > .support-window-body')
    expect(body.find('#onsite-support-title').exists()).toBe(true)
    expect(body.find('[data-test="support-chat-form"]').exists()).toBe(true)
    await body.get('[data-test="support-message"]').setValue('怎样创建密钥？')
    await body.get('[data-test="support-chat-form"]').trigger('submit')
    await flushPromises()
    expect(body.findAll('.chat-message')).toHaveLength(2)
    expect(body.text()).toContain('可以在密钥页面创建 API 密钥。')
  })

  it('sends on Enter while preserving Shift+Enter and IME composition', async () => {
    const { view } = await render()
    await view.get('[data-test="support-launcher"]').trigger('click')
    await flushPromises()
    const composer = view.get('[data-test="support-message"]')
    await composer.setValue('测试问题')
    await composer.trigger('keydown', { key: 'Enter', shiftKey: true })
    await composer.trigger('keydown', { key: 'Enter', isComposing: true })
    expect(chat).not.toHaveBeenCalled()
    await composer.trigger('keydown', { key: 'Enter' })
    await flushPromises()
    expect(chat).toHaveBeenCalledTimes(1)
  })

  it('keeps a centered small-screen conversation attached to its accessible mascot', async () => {
    const visual = Object.assign(new EventTarget(), {
      width: 320, height: 568, offsetTop: 0, offsetLeft: 0,
    })
    vi.stubGlobal('visualViewport', visual)
    localStorage.setItem('onsite-support:position:v2', JSON.stringify({ x: 0.5, y: 0.5 }))
    const { view } = await render()
    await view.get('[data-test="support-launcher"]').trigger('click')
    await flushPromises()
    expect(view.get('[role="dialog"]').classes()).toContain('support-window-compact')
    expect(view.attributes('data-bubble-placement')).toBe('top')
    expect(view.attributes('style')).toContain('--bubble-width: 272px')
    expect(view.get('[data-test="support-launcher"]').attributes('tabindex')).toBe('0')
    visual.height = 844
    visual.dispatchEvent(new Event('resize'))
    await flushPromises()
    expect(view.get('[role="dialog"]').classes()).not.toContain('support-window-compact')
    expect(view.get('[data-test="support-launcher"]').attributes('tabindex')).toBe('0')
  })

  it('adapts the open window when the keyboard reduces the visible viewport', async () => {
    const visual = Object.assign(new EventTarget(), {
      width: 390, height: 844, offsetTop: 0, offsetLeft: 0,
    })
    vi.stubGlobal('visualViewport', visual)
    const { view } = await render()
    await view.get('[data-test="support-launcher"]').trigger('click')
    await flushPromises()
    expect(view.get('[role="dialog"]').classes()).not.toContain('support-window-compact')
    expect(view.get('[data-test="support-launcher"]').attributes('tabindex')).toBe('0')
    visual.height = 300
    visual.dispatchEvent(new Event('resize'))
    await flushPromises()
    expect(view.get('[role="dialog"]').classes()).toContain('support-window-compact')
    expect(view.attributes('style')).toContain('--support-viewport-height: 300px')
    expect(view.get('[data-test="support-launcher"]').attributes('tabindex')).toBe('0')
    await view.get('[data-test="support-close"]').trigger('click')
    await flushPromises()
    expect(view.get('[data-test="support-launcher"]').attributes('tabindex')).toBe('0')
    expect(document.activeElement).toBe(view.get('[data-test="support-launcher"]').element)
  })

  it('makes room for a centered bubble above the keyboard and restores the saved dock on close', async () => {
    vi.stubGlobal('visualViewport', Object.assign(new EventTarget(), {
      width: 390, height: 300, offsetTop: 0, offsetLeft: 0,
    }))
    const savedPosition = JSON.stringify({ x: 0.5, y: 0.5 })
    localStorage.setItem('onsite-support:position:v2', savedPosition)
    const { view } = await render()
    await view.get('[data-test="support-launcher"]').trigger('click')
    await flushPromises()
    expect(view.attributes('data-bubble-placement')).toBe('top')
    expect(view.attributes('style')).toContain('--bubble-launcher-top: 232px')
    expect(view.attributes('style')).toContain('--bubble-max-height: 220px')
    expect(localStorage.getItem('onsite-support:position:v2')).toBe(savedPosition)
    await view.get('[data-test="support-close"]').trigger('click')
    await flushPromises()
    expect(view.attributes('style')).toContain('--bubble-launcher-top: 116px')
    expect(localStorage.getItem('onsite-support:position:v2')).toBe(savedPosition)
  })

  it('follows a vertical drag while a centered keyboard bubble is open', async () => {
    vi.stubGlobal('visualViewport', Object.assign(new EventTarget(), {
      width: 390, height: 300, offsetTop: 0, offsetLeft: 0,
    }))
    localStorage.setItem('onsite-support:position:v2', JSON.stringify({ x: 0.5, y: 0.5 }))
    const { view } = await render()
    const button = view.get('[data-test="support-launcher"]')
    await button.trigger('click')
    await flushPromises()
    vi.spyOn(view.get('.support-dock-track').element, 'getBoundingClientRect').mockReturnValue(new DOMRect(4, 8, 330, 232))
    vi.spyOn(button.element, 'getBoundingClientRect').mockReturnValue(new DOMRect(169, 240, 52, 52))
    await button.trigger('pointerdown', { pointerId: 7, button: 0, isPrimary: true, clientX: 195, clientY: 266 })
    await button.trigger('pointermove', { pointerId: 7, clientX: 195, clientY: 236 })
    expect(view.attributes('style')).toContain('--bubble-launcher-top: 202px')
    await button.trigger('pointercancel', { pointerId: 7 })
    expect(view.attributes('style')).toContain('--bubble-launcher-top: 232px')
  })
})
