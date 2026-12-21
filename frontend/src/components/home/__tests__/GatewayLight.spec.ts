import { mount } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'
import GatewayLight from '../GatewayLight.vue'

const setupCanvas = vi.hoisted(() => vi.fn())
vi.mock('../gatewayLight', () => ({ createGatewayLight: setupCanvas }))

describe('GatewayLight', () => {
  it('renders a static monochrome mark until its canvas is ready', () => {
    setupCanvas.mockReturnValue(undefined)
    const page = mount(GatewayLight, { props: { dark: true } })
    expect(page.find('canvas').exists()).toBe(true)
    expect(page.find('svg path').exists()).toBe(true)
    page.unmount()
  })

  it('honors the reduced-motion preference and releases pointer listeners on unmount', () => {
    setupCanvas.mockReturnValue(vi.fn())
    const matchMedia = vi.spyOn(window, 'matchMedia').mockImplementation(query => ({
      matches: query.includes('prefers-reduced-motion'),
      media: query,
      onchange: null,
      addListener: vi.fn(),
      removeListener: vi.fn(),
      addEventListener: vi.fn(),
      removeEventListener: vi.fn(),
      dispatchEvent: vi.fn(),
    }))
    const add = vi.spyOn(window, 'addEventListener')
    const remove = vi.spyOn(window, 'removeEventListener')
    const page = mount(GatewayLight, { props: { dark: false } })
    expect(matchMedia).toHaveBeenCalledTimes(2)
    expect(add.mock.calls.some(([name]) => name === 'pointermove')).toBe(false)
    page.unmount()
    expect(remove.mock.calls.some(([name]) => name === 'pointermove')).toBe(true)
    matchMedia.mockRestore()
  })

  it('keeps touch-only devices on the static light field', () => {
    setupCanvas.mockReturnValue(vi.fn())
    const matchMedia = vi.spyOn(window, 'matchMedia').mockImplementation(query => ({
      matches: false,
      media: query,
      onchange: null,
      addListener: vi.fn(),
      removeListener: vi.fn(),
      addEventListener: vi.fn(),
      removeEventListener: vi.fn(),
      dispatchEvent: vi.fn(),
    }))
    const add = vi.spyOn(window, 'addEventListener')
    const page = mount(GatewayLight, { props: { dark: true } })
    expect(add.mock.calls.some(([name]) => name === 'pointermove')).toBe(false)
    page.unmount()
    matchMedia.mockRestore()
  })
})
