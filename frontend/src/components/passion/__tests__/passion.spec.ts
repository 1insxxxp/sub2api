import { mount } from '@vue/test-utils'
import { defineComponent, h } from 'vue'
import { describe, expect, it, vi } from 'vitest'
import { PButton, PCheckbox, PConfirmDialog, PDialog, PFormField, PIconButton, PInput, PListToolbar, PSelect, PStat, PSwitch } from '..'

describe('Passion UI preview contracts', () => {
  it('keeps the command accessible and blocks repeat clicks while busy', async () => {
    const wrapper = mount(PButton, { props: { loading: true }, slots: { default: 'Save' } })
    expect(wrapper.attributes('type')).toBe('button')
    expect(wrapper.attributes('aria-busy')).toBe('true')
    expect(wrapper.text()).toBe('Save')
    await wrapper.trigger('click')
    expect(wrapper.emitted('click')).toBeUndefined()
    await wrapper.setProps({ loading: false })
    await wrapper.trigger('click')
    expect(wrapper.emitted('click')).toHaveLength(1)
  })

  it('forwards icon tool events and labels only the control', async () => {
    const wrapper = mount(PIconButton, { props: { icon: 'refresh', label: 'Refresh' } })
    expect(wrapper.attributes('aria-label')).toBe('Refresh')
    expect(wrapper.get('svg').attributes('aria-hidden')).toBe('true')
    await wrapper.trigger('click')
    expect(wrapper.emitted('click')).toHaveLength(1)
  })

  it('associates labels and inline errors without duplicate ids or trimming input', async () => {
    const wrapper = mount(defineComponent({
      components: { PFormField, PInput },
      data: () => ({ value: '' }),
      template: `<PFormField v-for="i of 2" :key="i" label="Account" error="Required" v-slot="field">
        <PInput v-model="value" :id="field.controlId" :aria-describedby="field.describedBy" :aria-invalid="field.invalid" />
      </PFormField>`
    }))
    const [first, second] = wrapper.findAll('input')
    expect(first.attributes('id')).not.toBe(second.attributes('id'))
    expect(wrapper.get('label').attributes('for')).toBe(first.attributes('id'))
    expect(wrapper.get('[role=alert]').attributes('id')).toBe(first.attributes('aria-describedby'))
    expect(first.attributes('aria-invalid')).toBe('true')
    await first.setValue('  0  ')
    expect(second.element.value).toBe('  0  ')
  })

  it('focuses the input from its padding without stealing focus from a suffix control', async () => {
    const wrapper = mount(PInput, {
      props: { modelValue: '' },
      slots: { suffix: '<button type="button">Show</button>' },
      attachTo: document.body
    })
    const focus = vi.spyOn(wrapper.get('input').element, 'focus')
    await wrapper.trigger('click')
    expect(focus).toHaveBeenCalledOnce()
    focus.mockClear()
    await wrapper.get('button').trigger('click')
    expect(focus).not.toHaveBeenCalled()
    wrapper.unmount()
  })

  it('skips disabled options, keeps numeric zero and closes without changing on Escape', async () => {
    const wrapper = mount(PSelect, { props: {
      modelValue: null, label: 'Group', options: [
        { value: 1, label: 'First' }, { value: 2, label: 'Hidden', disabled: true }, { value: 0, label: 'Zero' }
      ]
    } })
    const trigger = wrapper.get('button')
    await trigger.trigger('keydown', { key: 'Enter' })
    expect(trigger.attributes('aria-expanded')).toBe('true')
    await trigger.trigger('keydown', { key: 'ArrowDown' })
    expect(trigger.attributes('aria-activedescendant')).toBe(wrapper.findAll('[role=option]')[2].attributes('id'))
    await trigger.trigger('keydown', { key: 'Enter' })
    expect(wrapper.emitted('update:modelValue')).toEqual([[0]])
    await trigger.trigger('click')
    await trigger.trigger('keydown', { key: 'Escape' })
    expect(trigger.attributes('aria-expanded')).toBe('false')
    expect(wrapper.emitted('update:modelValue')).toHaveLength(1)
    wrapper.unmount()
  })

  it('passes option state into custom select rows without replacing selection semantics', async () => {
    const wrapper = mount(PSelect, { props: {
      modelValue: 'second', label: 'Group', options: [
        { value: 'first', label: 'First' }, { value: 'second', label: 'Second' }
      ]
    }, slots: {
      option: ({ option, selected, active }: { option: { label: string }; selected: boolean; active: boolean }) =>
        h('span', { class: 'custom-option', 'data-selected': selected, 'data-active': active }, option.label)
    } })

    const rows = wrapper.findAll('[role=option]')
    expect(rows[1].get('.custom-option').text()).toBe('Second')
    expect(rows[1].get('.custom-option').attributes('data-selected')).toBe('true')
    expect(rows[1].attributes('aria-selected')).toBe('true')
    expect(rows[1].get('svg')).toBeTruthy()
    await rows[0].trigger('click')
    expect(wrapper.emitted('update:modelValue')).toEqual([['first']])
  })

  it('distinguishes an unknown value from zero', async () => {
    const wrapper = mount(PStat, { props: { label: 'Cost', value: 0, unit: 'USD' } })
    expect(wrapper.get('dd').text()).toBe('0USD')
    await wrapper.setProps({ value: null })
    expect(wrapper.get('dd').text()).toBe('-')
  })

  it('names compact row switches without displaying a second copy of the row title', async () => {
    const toggle = mount(PSwitch, { props: { label: 'Enable capacity rule', hideLabel: true, modelValue: false } })
    expect(toggle.attributes('aria-label')).toBe('Enable capacity rule')
    expect(toggle.text()).toBe('')
    await toggle.trigger('click')
    expect(toggle.emitted('update:modelValue')).toEqual([[true]])
    await toggle.setProps({ hideLabel: false })
    expect(toggle.text()).toBe('Enable capacity rule')
    expect(toggle.attributes('aria-label')).toBeUndefined()
  })

  it('keeps boolean choices distinct from partial selection and saving', async () => {
    const box = mount(PCheckbox, { props: { label: 'Page', indeterminate: true, modelValue: false } })
    expect(box.get('input').element.indeterminate).toBe(true)
    const toggle = mount(PSwitch, { props: { label: 'Alert', loading: true, modelValue: true } })
    await toggle.trigger('click')
    expect(toggle.emitted('update:modelValue')).toBeUndefined()
    expect(toggle.attributes('aria-checked')).toBe('true')
  })

  it('preserves filter contents when collapsed and reports the active count', async () => {
    const wrapper = mount(PListToolbar, { props: { filterLabel: 'Filters', activeFilters: 2 }, slots: { filters: '<input />' } })
    const trigger = wrapper.get('button')
    expect(trigger.text()).toContain('2')
    expect(trigger.attributes('aria-label')).toBe('Filters')
    expect(trigger.attributes('title')).toBe('Filters')
    await trigger.trigger('click')
    expect(wrapper.emitted('update:filtersOpen')).toEqual([[true]])
    await wrapper.get('input').setValue('value')
    await trigger.trigger('click')
    expect(wrapper.get('input').element.value).toBe('value')
  })

  it('requests dismissal once and respects the controlled closing policy', async () => {
    const wrapper = mount(PDialog, { props: { title: 'Details', closeLabel: 'Close', open: false, dismissible: false } })
    const element = wrapper.element as HTMLDialogElement
    element.showModal = () => { element.open = true }
    element.close = () => { element.open = false }
    await wrapper.setProps({ open: true })
    await wrapper.trigger('cancel')
    expect(wrapper.emitted('update:open')).toBeUndefined()
    await wrapper.setProps({ dismissible: true })
    await wrapper.trigger('cancel')
    expect(wrapper.emitted('update:open')).toEqual([[false]])
    expect(wrapper.emitted('close')).toEqual([['escape']])
    expect(element.open).toBe(true)
    await wrapper.setProps({ open: false })
    expect(element.open).toBe(false)
  })

  it('keeps confirmation controlled, focuses cancel for danger, and blocks cancel while saving', async () => {
    const wrapper = mount(PConfirmDialog, {
      attachTo: document.body,
      props: {
        open: false, title: 'Delete account', message: 'This action cannot be undone.',
        confirmLabel: 'Delete account', cancelLabel: 'Cancel', closeLabel: 'Close confirmation', tone: 'danger'
      },
      slots: { details: '<p>Account: demo@example.invalid</p>' }
    })
    const element = wrapper.get('dialog').element as HTMLDialogElement
    element.showModal = () => { element.open = true }
    element.close = () => { element.open = false }
    await wrapper.setProps({ open: true })
    const cancel = wrapper.get('[data-confirm-cancel]')
    expect(wrapper.get('dialog').attributes('aria-describedby')).toBe(wrapper.get('.p-dialog-description').attributes('id'))
    expect(wrapper.get('.p-dialog-description').text()).toBe('This action cannot be undone.')
    expect(document.activeElement).toBe(cancel.element)
    expect(wrapper.text()).toContain('demo@example.invalid')

    await wrapper.get('[data-variant="danger"]').trigger('click')
    expect(wrapper.emitted('confirm')).toHaveLength(1)
    expect(wrapper.emitted('update:open')).toBeUndefined()

    await wrapper.setProps({ loading: true })
    await cancel.trigger('click')
    expect(wrapper.emitted('cancel')).toBeUndefined()
    expect(wrapper.get('[data-variant="danger"]').attributes('aria-busy')).toBe('true')
    wrapper.unmount()
  })

  it('routes Escape to close without running the confirm action', async () => {
    const wrapper = mount(PConfirmDialog, {
      attachTo: document.body,
      props: { open: false, title: 'Confirm', message: 'Continue?', confirmLabel: 'Continue', cancelLabel: 'Cancel', closeLabel: 'Close' }
    })
    const element = wrapper.get('dialog').element as HTMLDialogElement
    element.showModal = () => { element.open = true }
    element.close = () => { element.open = false }
    await wrapper.setProps({ open: true })
    await wrapper.get('dialog').trigger('cancel')
    expect(wrapper.emitted('update:open')).toEqual([[false]])
    expect(wrapper.emitted('close')).toEqual([['escape']])
    expect(wrapper.emitted('confirm')).toBeUndefined()
    wrapper.unmount()
  })

  it('associates an optional dialog description with its native dialog', async () => {
    const wrapper = mount(PDialog, {
      attachTo: document.body,
      props: { open: false, title: 'Delete item', description: 'This action cannot be undone.', closeLabel: 'Close' }
    })
    const element = wrapper.get('dialog').element as HTMLDialogElement
    element.showModal = () => { element.open = true }
    element.close = () => { element.open = false }
    await wrapper.setProps({ open: true })

    const description = wrapper.get('.p-dialog-description')
    expect(description.text()).toBe('This action cannot be undone.')
    expect(wrapper.get('dialog').attributes('aria-describedby')).toBe(description.attributes('id'))

    wrapper.unmount()
  })

  it('cycles modal focus while excluding disabled and hidden actions', async () => {
    const wrapper = mount(PDialog, {
      props: { title: 'Details', closeLabel: 'Close', open: false }, attachTo: document.body,
      slots: { default: '<button disabled>Disabled</button><button hidden>Hidden</button><button id="last-action">Last</button>' }
    })
    const element = wrapper.element as HTMLDialogElement
    element.showModal = () => { element.open = true }
    element.close = () => { element.open = false }
    await wrapper.setProps({ open: true })
    for (const button of element.querySelectorAll('button')) {
      vi.spyOn(button, 'getClientRects').mockReturnValue({ length: 1 } as DOMRectList)
    }
    const first = wrapper.get<HTMLButtonElement>('button').element
    const last = wrapper.get<HTMLButtonElement>('#last-action').element
    last.focus()
    await wrapper.trigger('keydown', { key: 'Tab' })
    expect(document.activeElement).toBe(first)
    await wrapper.trigger('keydown', { key: 'Tab', shiftKey: true })
    expect(document.activeElement).toBe(last)
    wrapper.get<HTMLElement>('h2').element.focus()
    await wrapper.trigger('keydown', { key: 'Tab', shiftKey: true })
    expect(document.activeElement).toBe(last)
    wrapper.unmount()
  })
})
