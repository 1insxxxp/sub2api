import { afterEach, describe, expect, it } from 'vitest'
import { flushPromises, mount, type VueWrapper } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import onsiteSupport from '@/i18n/locales/zh/onsiteSupport'
import SupportToolbar from '../SupportToolbar.vue'
import source from '../SupportToolbar.vue?raw'

const views: VueWrapper[] = []
afterEach(() => views.splice(0).forEach(view => view.unmount()))
function render(collapsed = false) {
  const view = mount(SupportToolbar, {
    attachTo: document.body,
    props: { collapsed, activeTool: null },
    global: { plugins: [createI18n({ legacy: false, locale: 'zh', messages: { zh: { onsiteSupport } } })] },
  })
  views.push(view)
  return view
}

describe('SupportToolbar', () => {
  it('offers labeled support, trial, check-in, top and collapse actions', async () => {
    const view = render()
    expect(view.get('[role="toolbar"]').attributes('aria-orientation')).toBe('vertical')
    expect(view.findAll('button')).toHaveLength(5)
    expect(view.findAll('button').every(button => !!button.attributes('aria-label'))).toBe(true)
    expect(view.find('[data-test="support-launcher"] .support-toolbar-avatar').exists()).toBe(false)
    expect(source).toContain("icon: 'chat'")
    expect(source).toContain('--support-tool-size: 44px;')
    expect(source).toContain('width: 46px;')
    expect(source).not.toContain("import SupportYolk from './SupportYolk.vue'")
    await view.get('[data-test="support-trial-tool"]').trigger('click')
    expect(view.emitted('select')?.[0]?.[0]).toBe('trial')
    await view.get('[data-test="support-checkin-tool"]').trigger('click')
    await view.get('[data-test="support-top-tool"]').trigger('click')
    expect(view.emitted('select')?.slice(1).map(event => event[0])).toEqual(['checkin', 'top'])
  })

  it('uses one Tab stop and supports wrapping arrow, Home and End navigation', async () => {
    const view = render()
    const buttons = view.findAll('button')
    buttons[0].element.focus()
    await buttons[0].trigger('keydown', { key: 'ArrowUp' })
    expect(document.activeElement).toBe(buttons[4].element)
    await buttons[4].trigger('keydown', { key: 'Home' })
    expect(document.activeElement).toBe(buttons[0].element)
    await buttons[0].trigger('keydown', { key: 'ArrowDown' })
    expect(document.activeElement).toBe(buttons[1].element)
    await buttons[1].trigger('keydown', { key: 'End' })
    expect(document.activeElement).toBe(buttons[4].element)
    expect(view.findAll('button[tabindex="0"]')).toHaveLength(1)
    await buttons[4].trigger('keydown', { key: 'ArrowDown', isComposing: true })
    expect(document.activeElement).toBe(buttons[4].element)
  })

  it('reduces to an edge expand handle when collapsed', async () => {
    const view = render()
    await view.get('[data-test="support-toolbar-toggle"]').trigger('click')
    expect(view.emitted('update:collapsed')).toEqual([[true]])
    await view.setProps({ collapsed: true })
    expect(view.findAll('button')).toHaveLength(1)
    expect(view.get('[data-test="support-toolbar-toggle"]').attributes('aria-expanded')).toBe('false')
    expect(view.get('[data-test="support-toolbar-toggle"]').attributes('tabindex')).toBe('0')
    expect(view.get('[data-test="support-toolbar-toggle"]').attributes('aria-label')).toBeTruthy()
    expect(view.find('[data-test="support-launcher"]').exists()).toBe(false)
    await view.get('[data-test="support-toolbar-toggle"]').trigger('click')
    expect(view.emitted('update:collapsed')?.[1]).toEqual([false])
  })

  it('exposes the selected tool and support dialog association', async () => {
    const view = render()
    await view.setProps({ activeTool: 'trial', controls: 'support-window' })
    expect(view.get('[data-test="support-trial-tool"]').attributes('aria-expanded')).toBe('true')
    expect(view.get('[data-test="support-trial-tool"]').attributes('aria-controls')).toBe('support-window')
    expect(view.get('[data-test="support-launcher"]').attributes('aria-expanded')).toBe('false')
  })

  it('keeps a reachable Tab stop when another tab collapses the focused tool', async () => {
    const view = render()
    view.get('[data-test="support-trial-tool"]').element.focus()
    await flushPromises()
    await view.setProps({ collapsed: true })
    await flushPromises()
    expect(view.findAll('button[tabindex="0"]')).toHaveLength(1)
    expect(document.activeElement).toBe(view.get('[data-test="support-toolbar-toggle"]').element)
  })

  it('falls back to the expand handle when the requested tool is hidden', async () => {
    const view = render(true)
    view.vm.focusTool('trial')
    await flushPromises()
    expect(document.activeElement).toBe(view.get('[data-test="support-toolbar-toggle"]').element)
    expect(view.findAll('button[tabindex="0"]')).toHaveLength(1)
  })

  it('keeps a 44px touch target in the narrow rail', () => {
    expect(source).toContain('width: var(--support-tool-size); height: var(--support-tool-size);')
    expect(source).toContain('--support-tool-size: 44px;')
    expect(source).toContain('width: 46px;')
  })
})
