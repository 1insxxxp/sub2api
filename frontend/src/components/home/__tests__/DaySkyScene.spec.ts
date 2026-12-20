import { mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import DaySkyScene from '../DaySkyScene.vue'

const state = vi.hoisted(() => ({
  fail: false,
  reduced: false,
  render: vi.fn(),
  resources: [] as { dispose: ReturnType<typeof vi.fn> }[],
  disconnect: vi.fn(),
  frames: new Map<number, FrameRequestCallback>(),
  next: 0,
}))

vi.mock('three', () => {
  class Resource {
    dispose = vi.fn()
    constructor() { state.resources.push(this) }
  }
  return {
    Data3DTexture: Resource,
    PlaneGeometry: Resource,
    ShaderMaterial: class extends Resource {
      uniforms: unknown
      constructor(options: { uniforms: unknown }) { super(); this.uniforms = options.uniforms }
    },
    WebGLRenderer: class extends Resource {
      constructor() { super(); if (state.fail) throw new Error('WebGL unavailable') }
      setSize = vi.fn()
      render = state.render
      forceContextLoss = vi.fn()
    },
    Scene: class { add = vi.fn() },
    OrthographicCamera: class {},
    Mesh: class {},
    Vector2: class { set = vi.fn(); lerp = vi.fn() },
    LinearFilter: 1, MirroredRepeatWrapping: 1, RedFormat: 1, SRGBColorSpace: 1, UnsignedByteType: 1,
  }
})

const pages: ReturnType<typeof mount>[] = []
function render(paused = false) {
  const page = mount(DaySkyScene, { props: { paused }, attachTo: document.body })
  pages.push(page)
  return page
}

beforeEach(() => {
  state.fail = state.reduced = false
  state.frames.clear()
  state.resources.length = 0
  state.render.mockClear()
  state.disconnect.mockClear()
  vi.stubGlobal('matchMedia', () => ({ matches: state.reduced }))
  vi.stubGlobal('ResizeObserver', class { observe = vi.fn(); disconnect = state.disconnect })
  vi.stubGlobal('requestAnimationFrame', (callback: FrameRequestCallback) => {
    state.frames.set(++state.next, callback)
    return state.next
  })
  vi.stubGlobal('cancelAnimationFrame', (id: number) => state.frames.delete(id))
  vi.spyOn(HTMLElement.prototype, 'getBoundingClientRect').mockReturnValue({ width: 1200, height: 800 } as DOMRect)
})

afterEach(() => {
  pages.splice(0).forEach(page => page.unmount())
  vi.restoreAllMocks()
  vi.unstubAllGlobals()
})

describe('Day sky lifecycle', () => {
  it('renders a static initial frame while paused and cancels rendering on pause', async () => {
    const page = render(true)
    await page.vm.$nextTick()
    expect(page.classes()).toContain('is-ready')
    expect(state.render).toHaveBeenCalledOnce()
    expect(state.frames.size).toBe(0)
    await page.setProps({ paused: false })
    expect(state.frames.size).toBe(1)
    await page.setProps({ paused: true })
    expect(state.frames.size).toBe(0)
  })

  it('reveals the static fallback and stops drawing after context loss', async () => {
    const page = render()
    await page.vm.$nextTick()
    const event = new Event('webglcontextlost', { cancelable: true })
    page.element.dispatchEvent(event)
    await page.vm.$nextTick()
    expect(event.defaultPrevented).toBe(true)
    expect(page.classes()).not.toContain('is-ready')
    expect(state.frames.size).toBe(0)
    await page.setProps({ paused: true })
    await page.setProps({ paused: false })
    expect(state.frames.size).toBe(0)
  })

  it.each([true, false])('redraws after GPU recovery while preserving paused=%s', async paused => {
    const page = render(paused)
    page.element.dispatchEvent(new Event('webglcontextlost', { cancelable: true }))
    await page.vm.$nextTick()
    expect(page.classes()).not.toContain('is-ready')
    page.element.dispatchEvent(new Event('webglcontextrestored'))
    await page.vm.$nextTick()
    expect(state.render).toHaveBeenCalledTimes(2)
    expect(page.classes()).toContain('is-ready')
    expect(state.frames.size).toBe(paused ? 0 : 1)
    const canvas = page.element
    page.unmount()
    pages.pop()
    canvas.dispatchEvent(new Event('webglcontextrestored'))
    expect(state.render).toHaveBeenCalledTimes(2)
    expect(state.frames.size).toBe(0)
  })

  it('limits submissions to 30fps and preserves fractional frame time', () => {
    render()
    for (let index = 0; index <= 60; index++) {
      const [id, callback] = [...state.frames.entries()][0]
      state.frames.delete(id)
      callback(1000 + index * 1000 / 60)
    }
    expect(state.render.mock.calls.length).toBeGreaterThanOrEqual(30)
    expect(state.render.mock.calls.length).toBeLessThanOrEqual(31)
  })

  it('disposes the renderer, noise texture, geometry, material and resize observer', () => {
    const page = render()
    const resources = [...state.resources]
    expect(resources).toHaveLength(4)
    page.unmount()
    pages.pop()
    resources.forEach(resource => expect(resource.dispose).toHaveBeenCalledOnce())
    expect(state.disconnect).toHaveBeenCalledOnce()
    expect(state.frames.size).toBe(0)
  })

  it('leaves the fallback visible when WebGL cannot initialize', () => {
    state.fail = true
    const page = render()
    expect(page.classes()).not.toContain('is-ready')
    expect(state.render).not.toHaveBeenCalled()
    expect(state.frames.size).toBe(0)
  })

  it('does not allocate a renderer for reduced motion', () => {
    state.reduced = true
    render()
    expect(state.resources).toHaveLength(0)
    expect(state.frames.size).toBe(0)
  })
})
