import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import CommissionTrendScene from '../CommissionTrendScene.vue'
import type { TrendFocusLabel } from '../commissionTrendScene'

const scene = vi.hoisted(() => ({
  resize: vi.fn(),
  update: vi.fn(),
  setFocus: vi.fn(),
  pick: vi.fn(() => '2026-12-01'),
  setActive: vi.fn(),
  dispose: vi.fn()
}))
const createScene = vi.hoisted(() => vi.fn((_canvas: HTMLCanvasElement, _labels: unknown, _focus: (label: TrendFocusLabel | null) => void) => scene))
vi.mock('../commissionTrendScene', () => ({ createCommissionTrendScene: createScene }))

const resizeDisconnect = vi.fn()
const visibilityDisconnect = vi.fn()
let intersection: IntersectionObserverCallback
let wrapper: ReturnType<typeof mount> | undefined
const props = {
  points: [{ date: '2026-12-01', value: 25 }],
  dark: false,
  metric: 'commission' as const,
  reducedMotion: false,
  selectedDate: '2026-12-01'
}

beforeEach(() => {
  vi.clearAllMocks()
  vi.stubGlobal('ResizeObserver', class {
    observe() {}
    disconnect = resizeDisconnect
  })
  vi.stubGlobal('IntersectionObserver', class {
    constructor(callback: IntersectionObserverCallback) { intersection = callback }
    observe() {}
    disconnect = visibilityDisconnect
  })
})

afterEach(() => {
  wrapper?.unmount()
  wrapper = undefined
  vi.unstubAllGlobals()
})

describe('CommissionTrendScene component', () => {
  it('shows the date and an amount rounded to cents next to the focused column', async () => {
    wrapper = mount(CommissionTrendScene, { props })
    await flushPromises()
    const focus = createScene.mock.lastCall?.[2]
    expect(focus).toBeTypeOf('function')
    for (const [value, amount] of [[12345.67891, '$12,345.68'], [-1.236, '-$1.24'], [0, '$0.00']] as const) {
      focus!({ date: '2026-12-01', value, x: 92, y: 8 })
      await flushPromises()
      const label = wrapper.get('[data-test="commission-column-readout"]')
      expect(label.get('time').text()).toBe('2026-12-01')
      expect(label.get('strong').text()).toBe(amount)
    }
    focus!(null)
    await flushPromises()
    expect(wrapper.find('[data-test="commission-column-readout"]').exists()).toBe(false)
  })

  it('updates the scene, pauses outside the viewport and disposes resources', async () => {
    wrapper = mount(CommissionTrendScene, { props })
    await flushPromises()
    expect(scene.update).toHaveBeenCalledWith(props)
    await wrapper.setProps({ dark: true, reducedMotion: true })
    expect(scene.update).toHaveBeenLastCalledWith({ ...props, dark: true, reducedMotion: true })
    await wrapper.setProps({ selectedDate: '2026-12-02' })
    expect(scene.setFocus).toHaveBeenLastCalledWith('2026-12-02')
    intersection([{ isIntersecting: false }] as IntersectionObserverEntry[], {} as IntersectionObserver)
    expect(scene.setActive).toHaveBeenLastCalledWith(false)
    wrapper.unmount()
    wrapper = undefined
    expect(scene.dispose).toHaveBeenCalledOnce()
    expect(resizeDisconnect).toHaveBeenCalledOnce()
    expect(visibilityDisconnect).toHaveBeenCalledOnce()
  })

  it('supports pointer inspection and taps while leaving touch scrolling alone', async () => {
    wrapper = mount(CommissionTrendScene, { props })
    await flushPromises()
    const canvas = wrapper.get('canvas')
    await canvas.trigger('pointermove', { pointerType: 'touch', clientX: 20, clientY: 30 })
    expect(scene.pick).not.toHaveBeenCalled()
    await canvas.trigger('pointermove', { pointerType: 'mouse', clientX: 20, clientY: 30 })
    expect(wrapper.emitted('inspect')).toEqual([['2026-12-01']])
    await canvas.trigger('pointerleave')
    expect(wrapper.emitted('inspect')?.at(-1)).toEqual([null])
    await canvas.trigger('click', { clientX: 20, clientY: 30 })
    expect(wrapper.emitted('select')).toEqual([['2026-12-01']])
  })

  it('reports context loss once and releases the scene on unmount', async () => {
    wrapper = mount(CommissionTrendScene, { props })
    await flushPromises()
    await wrapper.get('canvas').trigger('webglcontextlost')
    await wrapper.get('canvas').trigger('webglcontextlost')
    expect(wrapper.emitted('unavailable')).toHaveLength(1)
  })

  it('does not create a WebGL context after unmount during the lazy import', async () => {
    wrapper = mount(CommissionTrendScene, { props })
    wrapper.unmount()
    wrapper = undefined
    await flushPromises()
    expect(createScene).not.toHaveBeenCalled()
  })

  it('falls back when the renderer cannot initialize', async () => {
    createScene.mockImplementationOnce(() => { throw new Error('WebGL unavailable') })
    wrapper = mount(CommissionTrendScene, { props })
    await flushPromises()
    expect(wrapper.emitted('unavailable')).toHaveLength(1)
  })
})
