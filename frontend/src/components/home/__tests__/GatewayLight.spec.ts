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

  it('keeps touch-only devices on the static light field', () => {
    setupCanvas.mockReturnValue(vi.fn())
    mockMedia(false, false)
    const add = vi.spyOn(window, 'addEventListener')
    const page = mount(GatewayLight, { props: { dark: true } })
    expect(add.mock.calls.some(([name]) => name === 'pointermove')).toBe(false)
    page.unmount()
  })
})
