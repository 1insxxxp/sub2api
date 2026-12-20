import { mount } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { defineComponent, ref } from 'vue'
import { PFlowPath, PMotionButton, POrbit, PTypewriter, useMotionState } from '../motion'

afterEach(() => { vi.restoreAllMocks(); vi.unstubAllGlobals() })

describe('Passion motion', () => {
  it('exposes selectable keyboard-native orbit nodes and pauses while focused', async () => {
    const orbit = mount(POrbit, { props: { label: 'Explore', selected: 'a', items: [{ id: 'a', label: 'Alpha', short: 'A' }, { id: 'b', label: 'Beta', short: 'B' }] } })
    expect(orbit.attributes('role')).toBe('group')
    expect(orbit.get('[aria-label="Alpha"]').attributes('aria-pressed')).toBe('true')
    await orbit.get('[aria-label="Beta"]').trigger('focusin')
    expect(orbit.attributes('data-moving')).toBe('false')
    await orbit.get('[aria-label="Beta"]').trigger('click')
    expect(orbit.emitted('select')?.[0]).toEqual(['b'])
    await orbit.setProps({ running: false })
    expect(orbit.attributes('data-moving')).toBe('false')
  })
  it('keeps text readable and flow decorative when stopped', () => {
    const text = mount(PTypewriter, { props: { text: 'Ready', running: false } })
    expect(text.attributes('aria-label')).toBe('Ready')
    expect(text.attributes('data-running')).toBe('false')
    const path = mount(PFlowPath, { props: { running: false } })
    expect(path.attributes('aria-hidden')).toBe('true')
    expect(path.attributes('data-running')).toBe('false')
  })
  it('preserves native disabled button behavior', async () => {
    const button = mount(PMotionButton, { props: { disabled: true }, slots: { default: 'Action' } })
    await button.trigger('click')
    expect(button.emitted('click')).toBeUndefined()
    expect(button.attributes('disabled')).toBeDefined()
  })
  it('combines preference, visibility and manual pause and releases observers', async () => {
    let notify: IntersectionObserverCallback | undefined
    const disconnect = vi.fn()
    const remove = vi.fn()
    const media = { matches: false, addEventListener: vi.fn(), removeEventListener: remove }
    vi.stubGlobal('matchMedia', vi.fn(() => media))
    vi.stubGlobal('IntersectionObserver', class {
      constructor(callback: IntersectionObserverCallback) { notify = callback }
      observe() {}
      disconnect() { disconnect() }
    })
    const component = defineComponent({
      setup() { const target = ref<HTMLElement>(); return { target, ...useMotionState(target) } },
      template: '<div ref="target" :data-running="running" />'
    })
    const wrapper = mount(component)
    expect(wrapper.attributes('data-running')).toBe('true')
    notify?.([{ isIntersecting: false } as IntersectionObserverEntry], {} as IntersectionObserver)
    await wrapper.vm.$nextTick()
    expect(wrapper.attributes('data-running')).toBe('false')
    wrapper.unmount()
    expect(disconnect).toHaveBeenCalledOnce()
    expect(remove).toHaveBeenCalledWith('change', expect.any(Function))
  })
})
