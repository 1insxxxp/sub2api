import { mount } from '@vue/test-utils'
import { nextTick } from 'vue'
import { afterEach, describe, expect, it, vi } from 'vitest'
import GatewayLight from '../GatewayLight.vue'

const setupCanvas = vi.hoisted(() => vi.fn())
vi.mock('../gatewayLight', () => ({ createGatewayLight: setupCanvas }))

function mockMedia(hover: boolean, reduced: boolean) {
  const media = window.matchMedia
  return vi.spyOn(window, 'matchMedia').mockImplementation(query => ({
    ...media(query),
    matches: query.includes('prefers-reduced-motion') ? reduced : hover,
  }))
}

describe('GatewayLight', () => {
  afterEach(() => {
    vi.restoreAllMocks()
    vi.unstubAllGlobals()
  })

  it('renders a static monochrome mark until its canvas is ready', () => {
    setupCanvas.mockReturnValue(undefined)
    const page = mount(GatewayLight, { props: { dark: true } })
    expect(page.get('button').attributes('aria-label')).toBe('Toggle multicolor lighting on the Passion API mark')
    expect(page.get('button').attributes('disabled')).toBeDefined()
    expect(page.find('canvas').exists()).toBe(true)
    expect(page.find('svg path').exists()).toBe(true)
    page.unmount()
  })

  it.each(['blue', 'coral', 'teal', 'graphite'] as const)('toggles persistent lighting across theme changes with %s', async palette => {
    const draw = vi.fn()
    setupCanvas.mockReturnValue(draw)
    const page = mount(GatewayLight, { props: { dark: false, palette } })
    await nextTick()
    const button = page.get('button')
    expect(button.attributes('aria-pressed')).toBe('false')
    await button.trigger('click')
    expect(button.attributes('aria-pressed')).toBe('true')
    await page.setProps({ dark: true })
    expect(draw).toHaveBeenLastCalledWith(true, expect.any(Number), expect.any(Number), 1, palette)
    expect(button.attributes('aria-pressed')).toBe('true')
    await button.trigger('click')
    expect(button.attributes('aria-pressed')).toBe('false')
    page.unmount()
  })

  it('reverses a transition on the next click and stops rendering when off screen', async () => {
    mockMedia(true, false)
    const draw = vi.fn()
    setupCanvas.mockReturnValue(draw)
    let visibility!: (entries: { isIntersecting: boolean }[]) => void
    vi.stubGlobal('IntersectionObserver', class {
      constructor(callback: typeof visibility) { visibility = callback }
      observe() {}
      disconnect() {}
    })
    const frames = vi.spyOn(window, 'requestAnimationFrame').mockReturnValue(7)
    const cancel = vi.spyOn(window, 'cancelAnimationFrame')
    const page = mount(GatewayLight, { props: { dark: true } })
    await nextTick()
    visibility([{ isIntersecting: true }])
    const button = page.get('button')
    await button.trigger('click')
    frames.mock.calls[0][0](16)
    const first = draw.mock.lastCall![3]
    expect(first).toBeGreaterThan(0)
    expect(first).toBeLessThan(1)
    await button.trigger('click')
    frames.mock.calls[1][0](32)
    expect(draw.mock.lastCall![3]).toBeLessThan(first)
    await button.trigger('click')
    visibility([{ isIntersecting: false }])
    expect(cancel).toHaveBeenCalledWith(7)
    expect(draw.mock.lastCall![3]).toBe(1)
    expect(button.attributes('aria-pressed')).toBe('true')
    page.unmount()
  })

  it('switches directly to the final spectrum without animation under reduced motion', async () => {
    const draw = vi.fn()
    setupCanvas.mockReturnValue(draw)
    const matchMedia = mockMedia(true, true)
    const add = vi.spyOn(window, 'addEventListener')
    const remove = vi.spyOn(window, 'removeEventListener')
    const frame = vi.spyOn(window, 'requestAnimationFrame')
    const page = mount(GatewayLight, { props: { dark: false } })
    await nextTick()
    expect(matchMedia).toHaveBeenCalledTimes(2)
    expect(add.mock.calls.some(([name]) => name === 'pointermove')).toBe(false)
    await page.get('button').trigger('click')
    expect(draw).toHaveBeenLastCalledWith(false, expect.any(Number), expect.any(Number), 1, 'blue')
    await page.setProps({ palette: 'teal' })
    expect(draw).toHaveBeenLastCalledWith(false, expect.any(Number), expect.any(Number), 1, 'teal')
    await page.get('button').trigger('click')
    expect(draw).toHaveBeenLastCalledWith(false, expect.any(Number), expect.any(Number), 0, 'teal')
    expect(frame).not.toHaveBeenCalled()
    page.unmount()
    expect(remove.mock.calls.some(([name]) => name === 'pointermove')).toBe(true)
  })

  it.each([false, true])('animates both toggle directions without tracking touch, dark=%s', async dark => {
    const draw = vi.fn()
    setupCanvas.mockReturnValue(draw)
    mockMedia(false, false)
    vi.stubGlobal('IntersectionObserver', undefined)
    const frames = vi.spyOn(window, 'requestAnimationFrame').mockReturnValue(7)
    const add = vi.spyOn(window, 'addEventListener')
    const page = mount(GatewayLight, { props: { dark } })
    await nextTick()
    expect(add.mock.calls.some(([name]) => name === 'pointermove')).toBe(false)
    const sample = (time: number) => {
      frames.mock.lastCall![0](time)
      return draw.mock.lastCall![3] as number
    }
    await page.get('button').trigger('click')
    sample(16)
    const early = sample(136)
    const halfway = sample(356)
    expect(early).toBeGreaterThan(0)
    expect(early).toBeLessThan(.4)
    expect(halfway).toBeGreaterThan(early)
    expect(halfway).toBeLessThan(.85)
    expect(sample(916)).toBe(1)
    expect(frames).toHaveBeenCalledTimes(4)

    await page.get('button').trigger('click')
    sample(1000)
    const fading = sample(1200)
    expect(fading).toBeGreaterThan(.2)
    expect(fading).toBeLessThan(.9)
    expect(sample(1900)).toBe(0)
    expect(frames).toHaveBeenCalledTimes(7)
    page.unmount()
  })

  it('keeps the resting spectrum shimmer small after the pointer stops', async () => {
    mockMedia(true, false)
    const draw = vi.fn()
    setupCanvas.mockReturnValue(draw)
    vi.stubGlobal('IntersectionObserver', undefined)
    const frames = vi.spyOn(window, 'requestAnimationFrame').mockReturnValue(7)
    const page = mount(GatewayLight, { props: { dark: true } })
    const button = page.get('button')
    vi.spyOn(button.element, 'getBoundingClientRect').mockReturnValue({
      x: 0, y: 0, width: 100, height: 100, top: 0, right: 100, bottom: 100, left: 0,
      toJSON: () => ({}),
    })
    await nextTick()

    window.dispatchEvent(Object.assign(new Event('pointermove'), {
      pointerType: 'mouse', clientX: 55, clientY: 50,
    }))
    await button.trigger('click')
    frames.mock.lastCall![0](16)
    frames.mock.lastCall![0](800)
    const settled = draw.mock.lastCall!
    frames.mock.lastCall![0](4800)
    const resting = draw.mock.lastCall!

    expect(Math.abs((resting[1] as number) - (settled[1] as number))).toBeLessThan(20)
    expect(Math.abs((resting[2] as number) - (settled[2] as number))).toBeLessThan(20)
    page.unmount()
  })
})
