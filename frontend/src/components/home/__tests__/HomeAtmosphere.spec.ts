import { mount, flushPromises } from '@vue/test-utils'
import { nextTick, ref } from 'vue'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import HomeAtmosphere from '../HomeAtmosphere.vue'

const state = vi.hoisted(() => ({
  intersect: undefined as undefined | ((entries: { isIntersecting: boolean }[]) => void),
  resize: undefined as undefined | (() => void),
}))
const visibility = ref('visible')
const motion = ref('no-preference')
vi.mock('@vueuse/core', () => ({
  useDocumentVisibility: () => visibility,
  usePreferredReducedMotion: () => motion,
  useResizeObserver: (_target: unknown, callback: typeof state.resize) => { state.resize = callback },
  useIntersectionObserver: (_target: unknown, callback: typeof state.intersect) => { state.intersect = callback }
}))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))
vi.mock('../DaySkyScene.vue', () => ({ __esModule: true, default: { name: 'DaySkyTest', props: ['paused', 'resume'], emits: ['ready', 'unavailable', 'suspend'], template: '<canvas class="day-test" :data-paused="paused" />' } }))
vi.mock('../RelayScene.vue', () => ({ __esModule: true, default: { props: ['paused'], template: '<canvas class="night-test" :data-paused="paused" />' } }))

const pages: ReturnType<typeof mount>[] = []
const SceneTransition = { name: 'SceneTransition', props: ['name', 'duration', 'persisted'], emits: ['after-leave'], template: '<slot />' }
function render(dark = false) {
  const page = mount(HomeAtmosphere, { props: { dark }, global: { stubs: { transition: SceneTransition } } })
  pages.push(page)
  return page
}

afterEach(() => {
  pages.splice(0).forEach(page => page.unmount())
  visibility.value = 'visible'
  motion.value = 'no-preference'
  vi.restoreAllMocks()
  Reflect.deleteProperty(HTMLElement.prototype, 'animate')
})

beforeEach(() => {
  Object.defineProperty(HTMLElement.prototype, 'animate', {
    configurable: true,
    value: vi.fn(() => ({ play: vi.fn(), pause: vi.fn(), cancel: vi.fn() })),
  })
})

describe('Home atmosphere', () => {
  it('drifts each cloud on its own continuous path and pauses it with the scene', async () => {
    const animation = { play: vi.fn(), pause: vi.fn(), cancel: vi.fn() } as unknown as Animation
    const animate = vi.spyOn(HTMLElement.prototype, 'animate').mockReturnValue(animation)
    const page = render()
    const cloudCalls = animate.mock.calls.filter(([frames]) => Array.isArray(frames) && frames.length === 181)

    expect(cloudCalls).toHaveLength(2)
    expect(cloudCalls.map(([, timing]) => (timing as KeyframeAnimationOptions).duration)).toEqual([108_000, 154_000])
    expect(cloudCalls[0][0]).not.toEqual(cloudCalls[1][0])

    await page.setProps({ dark: true })
    expect(animation.pause).toHaveBeenCalledTimes(2)
    page.unmount()
    pages.pop()
    expect(animation.cancel).toHaveBeenCalledTimes(2)
  })

  it('fades and retires the static cloud fallback after the procedural sky is ready', async () => {
    const animation = { play: vi.fn(), pause: vi.fn(), cancel: vi.fn() } as unknown as Animation
    vi.spyOn(HTMLElement.prototype, 'animate').mockReturnValue(animation)
    const page = render()
    await flushPromises()

    page.findComponent({ name: 'DaySkyTest' }).vm.$emit('ready')
    await nextTick()

    expect(page.get('.day').classes()).toContain('is-rendered')
    expect(animation.cancel).toHaveBeenCalledTimes(2)

    page.findComponent({ name: 'DaySkyTest' }).vm.$emit('unavailable')
    await nextTick()
    expect(page.get('.day').classes()).not.toContain('is-rendered')
    expect(HTMLElement.prototype.animate).toHaveBeenCalledTimes(4)
  })

  it('updates independent paths in place on resize and disposes them on reduced motion and exit', async () => {
    const page = render()
    const layer = page.get('.flock').element
    const bounds = vi.spyOn(layer, 'getBoundingClientRect').mockReturnValue(new DOMRect(0, 0, 1440, 912))
    const tracks = page.findAll('.flock span').map(({ element }) => {
      const track = { play: vi.fn(), pause: vi.fn(), cancel: vi.fn(), effect: { setKeyframes: vi.fn() } }
      const animate = vi.fn((_frames: Keyframe[]) => track)
      Object.defineProperty(element, 'animate', { value: animate })
      return { track, animate }
    })
    Object.defineProperty(layer, 'animate', { value: vi.fn() })
    state.resize?.()
    expect(new Set(tracks.map(({ animate }) => animate.mock.calls[0][0][30].transform)).size).toBe(5)
    await page.setProps({ dark: true })
    bounds.mockReturnValue(new DOMRect(0, 0, 390, 802))
    state.resize?.()
    for (const { track, animate } of tracks) {
      expect(track.pause).toHaveBeenCalledOnce()
      expect(animate).toHaveBeenCalledOnce()
      expect(track.effect.setKeyframes).toHaveBeenCalledOnce()
      expect(track.effect.setKeyframes.mock.calls[0][0]).not.toEqual(animate.mock.calls[0][0])
    }
    await page.setProps({ dark: false })
    expect(tracks[0].track.play).toHaveBeenCalledOnce()
    motion.value = 'reduce'
    await nextTick()
    expect(tracks.every(({ track }) => track.cancel.mock.calls.length === 1)).toBe(true)
    motion.value = 'no-preference'
    await nextTick()
    page.unmount()
    pages.pop()
    expect(tracks.every(({ track }) => track.cancel.mock.calls.length === 2)).toBe(true)
  })

  it('freezes the outgoing canvas until the crossfade ends, then releases its resources', async () => {
    const page = render()
    await flushPromises()
    expect(page.findAll('.cloud')).toHaveLength(2)
    const birds = page.findAll('.flock span')
    expect(birds).toHaveLength(5)
    for (const bird of birds) {
      expect(bird.findAll('.wing .tip')).toHaveLength(2)
    }
    expect(page.find('.day-test').exists()).toBe(true)
    expect(page.find('.night-test').exists()).toBe(false)
    await page.setProps({ dark: true })
    await flushPromises()
    expect(page.find('.day-test').exists()).toBe(true)
    expect(page.get('.day-test').attributes('data-paused')).toBe('true')
    expect(page.get('.night-test').attributes('data-paused')).toBe('false')
    page.findAllComponents(SceneTransition)[1].vm.$emit('after-leave')
    await nextTick()
    expect(page.find('.day-test').exists()).toBe(false)
    expect(page.find('.night-test').exists()).toBe(true)
    await page.setProps({ dark: false })
    await flushPromises()
    expect(page.find('.day-test').exists()).toBe(true)
    expect(page.get('.night-test').attributes('data-paused')).toBe('true')
    page.findAllComponents(SceneTransition)[0].vm.$emit('after-leave')
    await nextTick()
    expect(page.find('.night-test').exists()).toBe(false)
  })

  it('ignores an obsolete exit event after a rapid theme reversal and preserves the day frame', async () => {
    const page = render()
    await flushPromises()
    const scene = page.findComponent({ name: 'DaySkyTest' })
    const canvas = page.get('.day-test').element
    await page.setProps({ dark: true })
    await page.setProps({ dark: false })
    page.findAllComponents(SceneTransition)[1].vm.$emit('after-leave')
    await nextTick()
    expect(page.get('.day-test').element).toBe(canvas)
    expect(page.get('.day-test').attributes('data-paused')).toBe('false')
    // The last displayed frame is supplied to the next day renderer after a completed exit.
    scene.vm.$emit('suspend', { time: 12.4, x: 0.2, y: -0.1 })
    await page.setProps({ dark: true })
    page.findAllComponents(SceneTransition)[1].vm.$emit('after-leave')
    await nextTick()
    await page.setProps({ dark: false })
    await flushPromises()
    expect(page.findComponent({ name: 'DaySkyTest' }).props('resume')).toEqual({ time: 12.4, x: 0.2, y: -0.1 })
  })

  it('starts in the night without allocating a day renderer', async () => {
    const page = render(true)
    await flushPromises()
    expect(page.find('.day-test').exists()).toBe(false)
    expect(page.find('.night-test').exists()).toBe(true)
  })

  it('keeps the same flock during theme switches and rests it at night', async () => {
    const page = render()
    await flushPromises()
    const flock = page.get('.flock').element
    await page.setProps({ dark: true })
    await flushPromises()
    expect(page.get('.flock').element).toBe(flock)
    expect(page.get('.bird-layer').classes()).toContain('is-night')
    await page.setProps({ dark: false })
    expect(page.get('.flock').element).toBe(flock)
    expect(page.get('.bird-layer').classes()).not.toContain('is-night')
  })

  it('pauses both scene rendering and wings and resumes through a labeled button', async () => {
    const page = render()
    await flushPromises()
    await page.get('button').trigger('click')
    expect(page.get('button').attributes('aria-pressed')).toBe('true')
    expect(page.get('button').attributes('aria-label')).toBe('home.entry.resumeAnimation')
    expect(page.classes()).toContain('is-paused')
    expect(page.get('.day-test').attributes('data-paused')).toBe('true')
    await page.setProps({ dark: true })
    await flushPromises()
    expect(page.get('.night-test').attributes('data-paused')).toBe('true')
    await page.get('button').trigger('click')
    expect(page.attributes('data-running')).toBe('true')
  })

  it('stops when hidden or offscreen and respects live reduced-motion preferences', async () => {
    const page = render()
    await flushPromises()
    visibility.value = 'hidden'
    await nextTick()
    expect(page.attributes('data-running')).toBe('false')
    visibility.value = 'visible'
    state.intersect?.([{ isIntersecting: false }])
    await nextTick()
    expect(page.attributes('data-running')).toBe('false')
    state.intersect?.([{ isIntersecting: true }])
    await nextTick()
    expect(page.attributes('data-running')).toBe('true')
    motion.value = 'reduce'
    await nextTick()
    expect(page.find('.day-test').exists()).toBe(false)
    expect(page.find('button').exists()).toBe(false)
    expect(page.findAll('.cloud')).toHaveLength(2)
    expect(page.attributes('data-running')).toBe('false')
    motion.value = 'no-preference'
    await flushPromises()
    expect(page.find('.day-test').exists()).toBe(true)
  })
})
