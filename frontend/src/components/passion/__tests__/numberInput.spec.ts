import { flushPromises, mount } from '@vue/test-utils'
import { h, nextTick, ref } from 'vue'
import { describe, expect, it } from 'vitest'
import { PNumberInput } from '../index'

function controlled(value: number | null = 1, props: Record<string, unknown> = {}) {
  const model = ref(value)
  const wrapper = mount({
    setup: () => () => h(PNumberInput, {
      ...props, modelValue: model.value,
      'onUpdate:modelValue': (next: number | null) => { model.value = next },
    }),
  }, { attachTo: document.body })
  return { wrapper, model, component: wrapper.getComponent(PNumberInput), input: wrapper.get('input') }
}

describe('PNumberInput', () => {
  it('distinguishes an empty value from zero and forwards attributes to the input', async () => {
    const { wrapper, input, model } = controlled(null, { id: 'quantity', name: 'quantity', label: 'Quantity', form: 'settings' })
    expect(input.element.value).toBe('')
    expect(input.attributes()).toMatchObject({ id: 'quantity', name: 'quantity', form: 'settings' })
    expect(wrapper.get('label[for="quantity"]').text()).toBe('Quantity')
    await input.setValue('0')
    expect(model.value).toBe(0)
    await input.setValue('')
    expect(model.value).toBeNull()
    expect(input.element.value).toBe('')
    wrapper.unmount()
  })

  it('keeps a decimal editing buffer and never converts incomplete syntax to zero', async () => {
    const { wrapper, input, component, model } = controlled(null)
    await input.setValue('-')
    expect(input.element.value).toBe('-')
    expect(model.value).toBeNull()
    await input.trigger('blur')
    expect(component.emitted('invalid')).toEqual([[{ input: '-', reason: 'syntax' }]])
    expect(input.attributes('aria-invalid')).toBe('true')
    await input.setValue('0.')
    expect(model.value).toBe(0)
    expect(input.element.value).toBe('0.')
    await input.setValue('0.125')
    expect(model.value).toBe(0.125)
    expect(input.element.value).toBe('0.125')
    wrapper.unmount()
  })

  it('reports explicit range and precision failures without clamping or rounding', async () => {
    const { wrapper, input, component, model } = controlled(1, { min: 0, max: 2, precision: 2 })
    await input.setValue('3')
    await input.trigger('blur')
    expect(model.value).toBe(1)
    expect(input.element.value).toBe('3')
    expect(component.emitted('invalid')?.[0]).toEqual([{ input: '3', reason: 'range' }])
    await input.setValue('1.234')
    await input.trigger('blur')
    expect(model.value).toBe(1)
    expect(input.element.value).toBe('1.234')
    expect(component.emitted('invalid')?.[1]).toEqual([{ input: '1.234', reason: 'precision' }])
    wrapper.unmount()
  })

  it('emits a committed change once for Enter followed by blur', async () => {
    const { wrapper, input, component } = controlled(1)
    await input.setValue('2')
    await input.trigger('keydown', { key: 'Enter' })
    await input.trigger('blur')
    expect(component.emitted('change')).toEqual([[2]])
    wrapper.unmount()
  })

  it('preserves parent control when a proposed value is rejected', async () => {
    const wrapper = mount(PNumberInput, { props: { modelValue: 4 } })
    await wrapper.get('input').setValue('5')
    await flushPromises()
    expect(wrapper.emitted('update:modelValue')).toEqual([[5]])
    expect(wrapper.get('input').element.value).toBe('4')
    wrapper.unmount()
  })

  it('resets invalid text when the parent replaces the model', async () => {
    const { wrapper, input, model } = controlled(1)
    await input.setValue('-')
    await input.trigger('blur')
    model.value = 7
    await flushPromises()
    expect(input.element.value).toBe('7')
    expect(input.attributes('aria-invalid')).not.toBe('true')
    wrapper.unmount()
  })

  it('waits for composition to finish and does not duplicate the final input', async () => {
    const { wrapper, input, component, model } = controlled(null)
    await input.trigger('compositionstart')
    await input.setValue('12')
    expect(model.value).toBeNull()
    await input.trigger('keydown', { key: 'Enter', isComposing: true })
    expect(component.emitted('change')).toBeUndefined()
    await input.trigger('compositionend')
    await input.trigger('input')
    expect(model.value).toBe(12)
    expect(component.emitted('update:modelValue')).toEqual([[12]])
    wrapper.unmount()
  })

  it('steps decimal numbers without floating-point noise and respects bounds', async () => {
    const { wrapper, input, component, model } = controlled(0.2, {
      controls: true, step: 0.1, min: 0.2, max: 0.3, decrementLabel: 'Decrease', incrementLabel: 'Increase',
    })
    const buttons = wrapper.findAll('button')
    expect(buttons[0].attributes('disabled')).toBeDefined()
    await buttons[1].trigger('click')
    expect(model.value).toBe(0.3)
    expect(input.element.value).toBe('0.3')
    expect(component.emitted('change')).toEqual([[0.3]])
    expect(buttons[1].attributes('disabled')).toBeDefined()
    await buttons[0].trigger('click')
    expect(model.value).toBe(0.2)
    wrapper.unmount()
  })

  it('only enables numeric arrow keys with explicit controls and never handles the wheel', async () => {
    const { wrapper, input, model } = controlled(1, { controls: true, step: 0.25, incrementLabel: 'Increase', decrementLabel: 'Decrease' })
    await input.trigger('keydown', { key: 'ArrowUp' })
    expect(model.value).toBe(1.25)
    await input.trigger('wheel', { deltaY: -100 })
    expect(model.value).toBe(1.25)
    wrapper.unmount()
    const plain = controlled(1)
    await plain.input.trigger('keydown', { key: 'ArrowUp' })
    expect(plain.model.value).toBe(1)
    expect(plain.input.attributes('role')).toBeUndefined()
    plain.wrapper.unmount()
  })

  it.each(['disabled', 'readonly'])('keeps %s inputs selectable as appropriate without changing values', async state => {
    const { wrapper, input, component, model } = controlled(2, { [state]: true, controls: true, incrementLabel: 'Increase', decrementLabel: 'Decrease' })
    expect(input.attributes(state)).toBeDefined()
    expect(wrapper.findAll('button').every(button => button.attributes('disabled') !== undefined)).toBe(true)
    await input.trigger('keydown', { key: 'ArrowUp' })
    await input.trigger('input')
    expect(model.value).toBe(2)
    expect(component.emitted('update:modelValue')).toBeUndefined()
    wrapper.unmount()
  })

  it('accepts explicit locale decimal notation without accepting group separators', async () => {
    const { wrapper, input, component, model } = controlled(1.5, { locale: 'de-DE' })
    expect(input.element.value).toBe('1,5')
    await input.setValue('2,75')
    expect(model.value).toBe(2.75)
    await input.setValue('1.234,5')
    await input.trigger('blur')
    expect(model.value).toBe(2.75)
    expect(component.emitted('invalid')?.[0]).toEqual([{ input: '1.234,5', reason: 'syntax' }])
    wrapper.unmount()
  })

  it('accepts scientific notation and keeps unconstrained small values', async () => {
    const { wrapper, input, model } = controlled(null)
    await input.setValue('-1.25e-7')
    expect(model.value).toBe(-1.25e-7)
    await input.setValue('Infinity')
    await input.trigger('blur')
    expect(model.value).toBe(-1.25e-7)
    wrapper.unmount()
  })

  it('checks the effective decimal precision of scientific notation', async () => {
    const { wrapper, input, model } = controlled(null, { precision: 0 })
    await input.setValue('100e-2')
    expect(model.value).toBe(1)
    await input.setValue('0e-99')
    expect(model.value).toBe(0)
    wrapper.unmount()
  })

  it('forwards changing field attributes while keeping layout classes on the wrapper', async () => {
    const autocomplete = ref('off')
    const wrapper = mount({ setup: () => () => h(PNumberInput, { modelValue: 1, autocomplete: autocomplete.value, class: 'layout-cell' }) })
    expect(wrapper.classes()).toContain('layout-cell')
    expect(wrapper.get('input').classes()).not.toContain('layout-cell')
    autocomplete.value = 'on'
    await nextTick()
    expect(wrapper.get('input').attributes('autocomplete')).toBe('on')
    wrapper.unmount()
  })

  it('disables invalid step configuration without corrupting the model', async () => {
    const { wrapper, input, model } = controlled(2, { step: 0, controls: true, incrementLabel: 'Increase', decrementLabel: 'Decrease' })
    expect(wrapper.findAll('button').every(button => button.attributes('disabled') !== undefined)).toBe(true)
    await input.trigger('keydown', { key: 'ArrowUp' })
    expect(model.value).toBe(2)
    wrapper.unmount()
  })

  it('does not offer a step smaller than the current numeric resolution', () => {
    const { wrapper } = controlled(1e20, { step: 0.1, controls: true, incrementLabel: 'Increase', decrementLabel: 'Decrease' })
    expect(wrapper.findAll('button').every(button => button.attributes('disabled') !== undefined)).toBe(true)
    wrapper.unmount()
  })

  it('blocks native form submission for invalid buffered numbers without replacing them', async () => {
    const { wrapper, input, component, model } = controlled(1, { min: 0 })
    await input.setValue('-2')
    expect(input.element.checkValidity()).toBe(false)
    expect(component.emitted('invalid')).toEqual([[{ input: '-2', reason: 'range' }]])
    expect(input.element.value).toBe('-2')
    expect(model.value).toBe(1)
    await input.setValue('2')
    expect(input.element.checkValidity()).toBe(true)
    wrapper.unmount()
  })

  it('reports buffer validity immediately for consumers with custom submit handlers', async () => {
    const { wrapper, input, component } = controlled(1, { min: 0 })
    expect(component.emitted('validityChange')).toEqual([[{ valid: true }]])
    await input.setValue('-')
    expect(component.emitted('validityChange')?.at(-1)).toEqual([{ valid: false, reason: 'syntax' }])
    await input.setValue('-2')
    expect(component.emitted('validityChange')?.at(-1)).toEqual([{ valid: false, reason: 'range' }])
    await input.setValue('1')
    expect(component.emitted('validityChange')?.at(-1)).toEqual([{ valid: true }])
    wrapper.unmount()
  })

  it('associates messages and supports focus, selection, sizing and slots', async () => {
    const wrapper = mount(PNumberInput, { attachTo: document.body, props: {
      modelValue: 12, id: 'limit', label: 'Limit', help: 'Optional maximum', error: 'Check the limit', size: 'compact',
    }, slots: { prefix: '>', suffix: 'tokens' } })
    const input = wrapper.get('input')
    const messageId = input.attributes('aria-describedby')
    expect(wrapper.get(`[id="${messageId}"]`).text()).toBe('Check the limit')
    expect(input.attributes('aria-invalid')).toBe('true')
    expect(wrapper.get('.p-input').attributes('data-size')).toBe('compact')
    wrapper.vm.focus()
    expect(document.activeElement).toBe(input.element)
    wrapper.vm.select()
    expect(input.element.selectionStart).toBe(0)
    expect(input.element.selectionEnd).toBe(2)
    expect(wrapper.text()).toContain('tokens')
    wrapper.unmount()
  })
})
