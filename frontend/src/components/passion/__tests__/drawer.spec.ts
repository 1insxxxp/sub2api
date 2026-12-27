import { mount } from '@vue/test-utils'
import { defineComponent, h, ref } from 'vue'
import { describe, expect, it } from 'vitest'
import PDrawer from '../overlays/PDrawer.vue'

describe('PDrawer', () => {
  it('exposes modal dialog semantics and requests close from its named action', async () => {
    const wrapper = mount(PDrawer, {
      attachTo: document.body,
      props: { open: true, title: 'Account details', closeLabel: 'Close details' },
      slots: { default: '<p>Details</p>' },
    })

    expect(wrapper.attributes('role')).toBe('dialog')
    expect(wrapper.attributes('aria-modal')).toBe('true')
    expect(wrapper.get('h2').text()).toBe('Account details')
    await wrapper.get('button[aria-label="Close details"]').trigger('click')
    expect(wrapper.emitted('update:open')).toEqual([[false]])
    expect(wrapper.emitted('close')).toEqual([['trigger']])
    wrapper.unmount()
  })

  it('uses a named non-modal region and closes on Escape without trapping focus', async () => {
    const wrapper = mount(PDrawer, {
      props: { open: true, title: 'Quick details', closeLabel: 'Close details', modal: false },
      slots: { default: '<button type="button">Inspect</button>' },
    })

    expect(wrapper.attributes('role')).toBe('complementary')
    expect(wrapper.attributes('aria-labelledby')).toBe(wrapper.get('h2').attributes('id'))
    expect(wrapper.attributes('aria-modal')).toBeUndefined()
    await wrapper.trigger('keydown', { key: 'Escape' })
    expect(wrapper.emitted('update:open')).toEqual([[false]])
    expect(wrapper.emitted('close')).toEqual([['escape']])
    wrapper.unmount()
  })

  it('requests an outside close only for modal drawers', async () => {
    const wrapper = mount(PDrawer, {
      props: { open: true, title: 'Details', closeLabel: 'Close details' },
    })

    await wrapper.trigger('pointerdown', { button: 0, pointerId: 1 })
    await wrapper.trigger('pointerup', { button: 0, pointerId: 1 })
    expect(wrapper.emitted('close')).toEqual([['outside']])
    wrapper.unmount()
  })

  it('does not dismiss when a pointer gesture starts inside the drawer', async () => {
    const wrapper = mount(PDrawer, {
      props: { open: true, title: 'Details', closeLabel: 'Close details' },
      slots: { default: '<button type="button">Inspect</button>' },
    })

    await wrapper.get('.p-drawer-body').trigger('pointerdown', { button: 0, pointerId: 2 })
    await wrapper.trigger('pointerup', { button: 0, pointerId: 2 })
    expect(wrapper.emitted('close')).toBeUndefined()
    wrapper.unmount()
  })

  it('keeps slot state mounted while switching between modal and non-modal modes', async () => {
    const StatefulContent = defineComponent({
      setup() {
        const count = ref(0)
        return () => h('button', { type: 'button', onClick: () => count.value++ }, String(count.value))
      },
    })
    const wrapper = mount(PDrawer, {
      props: { open: true, title: 'Details', closeLabel: 'Close details' },
      slots: { default: () => h(StatefulContent) },
    })

    await wrapper.get('.p-drawer-body button').trigger('click')
    expect(wrapper.get('.p-drawer-body button').text()).toBe('1')
    await wrapper.setProps({ modal: false })
    expect(wrapper.get('.p-drawer-body button').text()).toBe('1')
    await wrapper.setProps({ modal: true })
    expect(wrapper.get('.p-drawer-body button').text()).toBe('1')
    wrapper.unmount()
  })

  it('keeps the component present while closed without rendering its slot content', () => {
    const wrapper = mount(PDrawer, {
      props: { open: false, title: 'Details', closeLabel: 'Close details' },
      slots: { default: '<p>Private detail</p>' },
    })

    expect(wrapper.exists()).toBe(true)
    expect(wrapper.find('.p-drawer-body').exists()).toBe(false)
    wrapper.unmount()
  })
})
