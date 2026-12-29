import { describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import ConfirmDialog from '../ConfirmDialog.vue'

vi.mock('vue-i18n', async importOriginal => {
  const actual = await importOriginal<typeof import('vue-i18n')>()
  return { ...actual, useI18n: () => ({ t: (key: string) => key }) }
})

function mountDialog() {
  const wrapper = mount(ConfirmDialog, {
    attachTo: document.body,
    props: { show: false, title: 'Delete item', message: 'This cannot be undone.', danger: true },
    slots: { default: '<p>Item: fixture</p>' }
  })
  const dialog = wrapper.get('dialog')
  const element = dialog.element as HTMLDialogElement
  element.showModal = () => { element.open = true }
  element.close = () => { element.open = false }
  return { wrapper, dialog }
}

describe('common ConfirmDialog Passion adapter', () => {
  it('keeps the legacy props and events while showing the Passion danger dialog', async () => {
    const { wrapper, dialog } = mountDialog()
    await wrapper.setProps({ show: true })

    expect(dialog.classes()).toContain('passion-ui')
    expect(dialog.attributes('data-theme')).toBe('light')
    expect(dialog.attributes('data-palette')).toBe('blue')
    expect(dialog.get('h2').text()).toBe('Delete item')
    expect(dialog.get('p').text()).toBe('This cannot be undone.')
    expect(dialog.attributes('aria-describedby')).toBe(dialog.get('.p-dialog-description').attributes('id'))
    expect(dialog.text()).toContain('Item: fixture')
    expect(document.activeElement).toBe(dialog.get('[data-confirm-cancel]').element)
    expect(dialog.get('[data-variant="danger"]').text()).toBe('common.confirm')

    await dialog.get('[data-variant="danger"]').trigger('click')
    expect(wrapper.emitted('confirm')).toHaveLength(1)
    expect(wrapper.emitted('cancel')).toBeUndefined()
    expect(dialog.element.open).toBe(true)

    wrapper.unmount()
  })

  it('emits cancel once for explicit cancel, Escape, and backdrop dismissal', async () => {
    const { wrapper, dialog } = mountDialog()
    await wrapper.setProps({ show: true })

    await dialog.get('[data-confirm-cancel]').trigger('click')
    expect(wrapper.emitted('cancel')).toHaveLength(1)

    await dialog.trigger('cancel')
    expect(wrapper.emitted('cancel')).toHaveLength(2)

    await dialog.trigger('click')
    expect(wrapper.emitted('cancel')).toHaveLength(3)
    wrapper.unmount()
  })

  it('keeps the dialog controlled and maps the neutral tone and localized labels', async () => {
    const wrapper = mount(ConfirmDialog, {
      attachTo: document.body,
      props: { show: false, title: 'Export data', message: 'Create an export?' }
    })
    const dialog = wrapper.get('dialog')
    const element = dialog.element as HTMLDialogElement
    element.showModal = () => { element.open = true }
    element.close = () => { element.open = false }
    await wrapper.setProps({ show: true })

    expect(dialog.attributes('aria-describedby')).toBe(dialog.get('.p-dialog-description').attributes('id'))
    expect(dialog.get('[data-variant="primary"]').text()).toBe('common.confirm')
    expect(dialog.get('[data-confirm-cancel]').text()).toBe('common.cancel')
    expect(dialog.get('button[aria-label="common.close"]').exists()).toBe(true)
    await dialog.get('[data-confirm-cancel]').trigger('click')
    expect(wrapper.emitted('cancel')).toHaveLength(1)
    expect(element.open).toBe(true)
    await wrapper.setProps({ show: false })
    expect(element.open).toBe(false)
    wrapper.unmount()
  })
})
