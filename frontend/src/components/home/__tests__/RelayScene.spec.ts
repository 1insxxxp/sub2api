import { mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import RelayScene from '../RelayScene.vue'

const { create, handle } = vi.hoisted(() => ({
  create: vi.fn(),
  handle: { setDark: vi.fn(), setPaused: vi.fn(), dispose: vi.fn() }
}))
vi.mock('../relayScene', () => ({ createRelayScene: create }))

describe('Relay scene lifecycle', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    create.mockReturnValue(handle)
  })

  it('applies the initial pause before the renderer can start', () => {
    const page = mount(RelayScene, { props: { dark: true, paused: true } })
    expect(create).toHaveBeenCalledWith(expect.any(HTMLElement), expect.any(HTMLCanvasElement), { dark: true, paused: true })
    page.unmount()
    expect(handle.dispose).toHaveBeenCalledOnce()
  })

  it('forwards subsequent theme and pause changes', async () => {
    const page = mount(RelayScene, { props: { dark: true, paused: false } })
    await page.setProps({ dark: false, paused: true })
    expect(handle.setDark).toHaveBeenCalledWith(false)
    expect(handle.setPaused).toHaveBeenCalledWith(true)
    await page.setProps({ paused: false })
    expect(handle.setPaused).toHaveBeenLastCalledWith(false)
    page.unmount()
  })

  it('keeps a static fallback if WebGL initialization fails', () => {
    const warning = vi.spyOn(console, 'warn').mockImplementation(() => {})
    create.mockImplementationOnce(() => { throw new Error('WebGL unavailable') })
    const page = mount(RelayScene, { props: { dark: true } })
    expect(page.classes()).toContain('relay-scene-unavailable')
    page.unmount()
    expect(handle.dispose).not.toHaveBeenCalled()
    warning.mockRestore()
  })
})
