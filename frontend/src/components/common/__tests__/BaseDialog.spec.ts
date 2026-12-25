import { afterEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, mount } from '@vue/test-utils'
import { nextTick, ref } from 'vue'
import { adminAppearanceKey } from '@/composables/useAdminAppearance'

import BaseDialog from '../BaseDialog.vue'

enableAutoUnmount(afterEach)

vi.mock('vue-i18n', () => ({
  useI18n: () => ({ t: (key: string) => key })
}))

describe('BaseDialog', () => {
  it('sizes the overlay to the visible viewport and focuses without scrolling', async () => {
    const viewport = Object.assign(new EventTarget(), {
      width: 390, height: 500, offsetTop: 120, offsetLeft: 0,
    })
    vi.stubGlobal('visualViewport', viewport)
    const focus = vi.spyOn(HTMLElement.prototype, 'focus')
    const wrapper = mount(BaseDialog, {
      props: { show: true, title: 'Test', appearance: 'neutral' },
      global: { stubs: { teleport: true } },
    })
    await nextTick()
    const overlay = wrapper.get('[role="dialog"]').element as HTMLElement
    expect(overlay.style.top).toBe('120px')
    expect(overlay.style.height).toBe('500px')
    expect(focus).toHaveBeenCalledWith({ preventScroll: true })
    viewport.height = 400
    viewport.dispatchEvent(new Event('resize'))
    await nextTick()
    expect(overlay.style.height).toBe('400px')
    wrapper.unmount()
    focus.mockRestore()
    vi.unstubAllGlobals()
  })

  it('inherits admin appearance reactively while respecting an explicit appearance', async () => {
    const adminAppearance = ref(false)
    const wrapper = mount(BaseDialog, {
      props: { show: true, title: 'Settings' },
      global: { provide: { [adminAppearanceKey as symbol]: adminAppearance }, stubs: { teleport: true } },
    })
    expect(wrapper.get('[role="dialog"]').classes()).not.toContain('modal-neutral')
    adminAppearance.value = true
    await nextTick()
    expect(wrapper.get('[role="dialog"]').classes()).toContain('modal-neutral')
    await wrapper.setProps({ appearance: 'default' })
    expect(wrapper.get('[role="dialog"]').classes()).not.toContain('modal-neutral')
    await wrapper.setProps({ appearance: undefined })
    adminAppearance.value = false
    await nextTick()
    expect(wrapper.get('[role="dialog"]').classes()).not.toContain('modal-neutral')
  })

  afterEach(() => {
    document.body.innerHTML = ''
    document.body.classList.remove('modal-open')
  })

  it('uses the shared form frame around legacy body and footer slots', () => {
    const wrapper = mount(BaseDialog, {
      props: {
        show: true,
        title: 'Channel Settings',
      },
      slots: {
        default: '<div data-test="dialog-body-content">body</div>',
        footer: '<button data-test="dialog-footer-action">save</button>',
      },
      global: {
        stubs: {
          Icon: true,
          teleport: true,
          transition: false,
        },
      },
    })

    expect(wrapper.get('[role="dialog"]').exists()).toBe(true)
    expect(wrapper.get('.modal-overlay').classes()).toContain('p-form-dialog')
    expect(wrapper.get('.modal-content').classes()).toContain('p-form-panel')
    expect(wrapper.get('.modal-content').attributes('data-width')).toBe('normal')
    expect(wrapper.get('.modal-header button').classes()).toContain('p-icon-button')
    expect(wrapper.get('.modal-footer').classes()).toContain('admin-dialog-footer')
    expect(wrapper.get('[data-test="dialog-body-content"]').text()).toBe('body')
    expect(wrapper.get('[data-test="dialog-footer-action"]').text()).toBe('save')
  })

  it('cycles Tab within the top form, skipping hidden and disabled actions', async () => {
    const wrapper = mount(BaseDialog, {
      props: { show: true, title: 'Form' },
      slots: { default: '<input autofocus /><button hidden>Hidden</button>', footer: '<button>Save</button><button disabled>Busy</button>' }
    })
    await nextTick()
    const panel = document.querySelector<HTMLElement>('.modal-content')!
    const first = panel.querySelector('button')!
    const last = panel.querySelector<HTMLButtonElement>('.modal-footer button')!
    expect(document.activeElement).toBe(panel.querySelector('input'))
    for (const node of panel.querySelectorAll('button,input')) {
      vi.spyOn(node, 'getClientRects').mockReturnValue({ length: 1 } as DOMRectList)
    }
    last.focus()
    last.dispatchEvent(new KeyboardEvent('keydown', { key: 'Tab', bubbles: true, cancelable: true }))
    expect(document.activeElement).toBe(first)
    first.dispatchEvent(new KeyboardEvent('keydown', { key: 'Tab', shiftKey: true, bubbles: true, cancelable: true }))
    expect(document.activeElement).toBe(last)
    wrapper.unmount()
  })

  it('leaves Escape to an open native child and to IME composition', () => {
    const wrapper = mount(BaseDialog, { props: { show: true, title: 'Form' }, slots: { default: '<dialog open><button>Child</button></dialog>' } })
    document.querySelector('dialog button')!.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }))
    document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', isComposing: true }))
    expect(wrapper.emitted('close')).toBeUndefined()
  })

  it('keeps neutral body scroll and footer actions stable on narrow screens', () => {
    const wrapper = mount(BaseDialog, {
      props: { show: true, title: 'Narrow dialog', appearance: 'neutral' },
      slots: {
        default: '<div data-test="dialog-body-content">long body</div>',
        footer: '<button data-test="dialog-footer-action">save</button>',
      },
      global: { stubs: { Icon: true, teleport: true, transition: false } },
    })

    expect(wrapper.get('.modal-neutral .modal-body').classes()).toContain('modal-neutral-body')
    expect(wrapper.get('.modal-neutral .modal-footer').classes()).toContain('modal-neutral-footer')
    expect(wrapper.get('.modal-neutral .modal-body').classes()).toContain('modal-body-scroll')
    expect(wrapper.get('.modal-neutral .modal-footer').classes()).toContain('modal-footer-wrap')
  })

  it('keeps scrolling locked until the final visible dialog closes', async () => {
    const history = mount(BaseDialog, { props: { show: true, title: 'History', zIndex: 60 } })
    const balance = mount(BaseDialog, { props: { show: true, title: 'Deposit', zIndex: 70 } })
    const hidden = mount(BaseDialog, { props: { show: false, title: 'Other' } })
    await nextTick()
    expect(document.body.classList.contains('modal-open')).toBe(true)
    hidden.unmount()
    expect(document.body.classList.contains('modal-open')).toBe(true)
    await balance.setProps({ show: false })
    expect(document.body.classList.contains('modal-open')).toBe(true)
    await history.setProps({ show: false })
    expect(document.body.classList.contains('modal-open')).toBe(false)
  })

  it('only closes the topmost dialog on Escape regardless of mounting order', async () => {
    const balance = mount(BaseDialog, { props: { show: false, title: 'Deposit', zIndex: 70 } })
    const history = mount(BaseDialog, { props: { show: true, title: 'History', zIndex: 60 } })
    await balance.setProps({ show: true })
    document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape' }))
    expect(balance.emitted('close')).toHaveLength(1)
    expect(history.emitted('close')).toBeUndefined()
    await balance.setProps({ show: false })
    document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape' }))
    expect(history.emitted('close')).toHaveLength(1)
  })

  it('resets body scroll position when reopened', async () => {
    const wrapper = mount(BaseDialog, {
      attachTo: document.body,
      props: { show: false, title: 'Details' },
      slots: { default: '<div style="height: 2000px">content</div>' },
      global: { stubs: { Icon: true } }
    })

    await wrapper.setProps({ show: true })
    await nextTick()
    const body = document.body.querySelector<HTMLElement>('.modal-body')
    expect(body).not.toBeNull()
    body!.scrollTop = 480

    await wrapper.setProps({ show: false })
    await wrapper.setProps({ show: true })
    await nextTick()

    expect(document.body.querySelector<HTMLElement>('.modal-body')?.scrollTop).toBe(0)
    wrapper.unmount()
  })
})
