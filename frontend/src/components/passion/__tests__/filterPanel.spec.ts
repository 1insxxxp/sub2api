import { afterEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { PFilterPanel } from '..'

function installMatchMedia(initialMatches: boolean) {
  let matches = initialMatches
  const listeners = new Set<(event: MediaQueryListEvent) => void>()
  const query = {
    get matches() { return matches },
    media: '(min-width: 1024px)',
    addEventListener: (_type: string, listener: (event: MediaQueryListEvent) => void) => listeners.add(listener),
    removeEventListener: (_type: string, listener: (event: MediaQueryListEvent) => void) => listeners.delete(listener),
  } as unknown as MediaQueryList
  vi.stubGlobal('matchMedia', vi.fn(() => query))
  return (next: boolean) => {
    matches = next
    listeners.forEach(listener => listener({ matches: next } as MediaQueryListEvent))
  }
}

afterEach(() => vi.unstubAllGlobals())

describe('PFilterPanel', () => {
  it('keeps tab and action slots in the bar without a redundant toggle on unfiltered tabs', () => {
    installMatchMedia(true)
    const view = mount(PFilterPanel, {
      props: { label: 'Filters', layout: 'bar' },
      slots: { leading: 'Records', actions: 'Refresh' },
    })
    expect(view.attributes('data-layout')).toBe('bar')
    expect(view.get('.p-filter-panel-leading').text()).toBe('Records')
    expect(view.get('.p-filter-panel-actions').text()).toBe('Refresh')
    expect(view.find('.p-filter-panel-toggle').exists()).toBe(false)
    view.unmount()
  })

  it('opens by default on desktop and follows breakpoint changes', async () => {
    const setDesktop = installMatchMedia(true)
    const view = mount(PFilterPanel, { props: { label: 'Filters' }, slots: { default: '<input />' } })
    await flushPromises()
    expect(view.get('button').attributes('aria-expanded')).toBe('true')
    expect(view.get('input').isVisible()).toBe(true)

    setDesktop(false)
    await flushPromises()
    expect(view.get('button').attributes('aria-expanded')).toBe('false')
    expect((view.get('.p-filter-panel-content').element as HTMLElement).style.display).toBe('none')
    view.unmount()
  })

  it('restores focus to the trigger when a breakpoint hides a focused filter', async () => {
    const setDesktop = installMatchMedia(true)
    const view = mount(PFilterPanel, {
      attachTo: document.body,
      props: { label: 'Filters', layout: 'bar' },
      slots: { default: '<input aria-label="Model" />' },
    })
    await flushPromises()
    const input = view.get('input').element as HTMLInputElement
    input.focus()
    expect(document.activeElement).toBe(input)

    setDesktop(false)
    await flushPromises()
    expect(document.activeElement).toBe(view.get('button').element)
    expect(view.get('section').attributes('aria-label')).toBe('Filters')
    expect(view.get('button').attributes('aria-controls')).toBe(view.get('.p-filter-panel-content').attributes('id'))
    expect(view.get('button').attributes('aria-expanded')).toBe('false')
    view.unmount()
  })

  it('lets the user open mobile filters and exposes the active count', async () => {
    installMatchMedia(false)
    const view = mount(PFilterPanel, { props: { label: 'Filters', activeCount: 2 }, slots: { default: '<input />' } })
    await flushPromises()
    expect(view.get('.p-filter-panel-count').text()).toBe('2')
    await view.get('button').trigger('click')
    expect(view.get('button').attributes('aria-expanded')).toBe('true')
    expect(view.get('input').isVisible()).toBe(true)
    view.unmount()
  })
})
