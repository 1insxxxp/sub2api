import { flushPromises, mount } from '@vue/test-utils'
import { h, nextTick, ref } from 'vue'
import { afterEach, describe, expect, it } from 'vitest'
import { PRadioGroup, type RadioOption } from '../index'

const options: RadioOption[] = [
  { value: '', label: 'Upstream', description: 'Keep the provider default' },
  { value: '5m', label: 'Five minutes', disabled: true },
  { value: '1h', label: 'One hour' },
]
const mounted: ReturnType<typeof mount>[] = []
afterEach(() => { mounted.splice(0).forEach(wrapper => wrapper.unmount()) })

function controlled(value: string | number | null = null, extra: Record<string, unknown> = {}) {
  const model = ref(value)
  const config = ref(extra)
  const wrapper = mount({
    setup: () => () => h(PRadioGroup, {
      label: 'Cache duration', options, ...config.value, modelValue: model.value,
      'onUpdate:modelValue': (next: string | number) => { model.value = next },
    }),
  }, { attachTo: document.body })
  mounted.push(wrapper)
  return { wrapper, model, config }
}

describe('PRadioGroup', () => {
  it('preserves null and gives only the first enabled choice a tab stop', () => {
    const { wrapper, model } = controlled()
    expect(model.value).toBeNull()
    expect(wrapper.findAll('input:checked')).toHaveLength(0)
    expect(wrapper.findAll('input').map(input => input.attributes('tabindex'))).toEqual(['0', '-1', '-1'])
    const ids = wrapper.findAll('input').map(input => input.attributes('name'))
    expect(new Set(ids).size).toBe(1)
    expect(ids[0]).toBeTruthy()
    expect(wrapper.get('legend').text()).toBe('Cache duration')
  })

  it('loops through enabled choices with arrows and selects with Space', async () => {
    const { wrapper, model } = controlled('')
    const radios = wrapper.findAll('input')
    await radios[0].trigger('keydown', { key: 'ArrowRight' })
    expect(model.value).toBe('1h')
    expect(document.activeElement).toBe(radios[2].element)
    await radios[2].trigger('keydown', { key: 'ArrowDown' })
    expect(model.value).toBe('')
    await radios[0].trigger('keydown', { key: 'ArrowLeft' })
    expect(model.value).toBe('1h')
    await radios[0].trigger('keydown', { key: ' ' })
    expect(model.value).toBe('')
  })

  it('does not coerce string and numeric choices or empty string', async () => {
    const { wrapper, model } = controlled(null, { options: [
      { value: 1, label: 'Number' }, { value: '1', label: 'String' }, { value: '', label: 'Empty' },
    ] })
    const radios = wrapper.findAll('input')
    await radios[0].setValue(true)
    expect(model.value).toBe(1)
    await radios[1].setValue(true)
    expect(model.value).toBe('1')
    await radios[2].setValue(true)
    expect(model.value).toBe('')
    expect(wrapper.findAll('input:checked')).toHaveLength(1)
  })

  it('restores native checked state when the parent rejects a change', async () => {
    const wrapper = mount(PRadioGroup, { props: { label: 'Cache', options, modelValue: '' } })
    mounted.push(wrapper)
    await wrapper.findAll('input')[2].setValue(true)
    await flushPromises()
    expect(wrapper.emitted('update:modelValue')).toEqual([['1h']])
    expect(wrapper.findAll<HTMLInputElement>('input').map(input => input.element.checked)).toEqual([true, false, false])
  })

  it('associates help, error and option descriptions with native controls', async () => {
    const { wrapper, config } = controlled(null, { id: 'cache', name: 'ttl', help: 'Help', required: true, 'aria-describedby': 'external' })
    const radio = wrapper.get('input')
    expect(wrapper.get('fieldset').attributes('aria-describedby')).toBe('cache-message external')
    expect(radio.attributes('aria-describedby')).toContain('cache-option-0-description')
    expect(radio.attributes('name')).toBe('ttl')
    expect(radio.attributes('required')).toBeDefined()
    config.value = { ...config.value, error: 'Choose a duration' }
    await nextTick()
    expect(wrapper.get('[role="alert"]').text()).toBe('Choose a duration')
    expect(wrapper.get('fieldset').attributes('aria-invalid')).toBe('true')
    expect(wrapper.get('input').attributes('aria-invalid')).toBe('true')
  })

  it('supports a fully disabled group and skips every disabled choice', async () => {
    const { wrapper, model } = controlled('', { disabled: true })
    const radios = wrapper.findAll('input')
    expect(radios.every(input => input.attributes('disabled') !== undefined)).toBe(true)
    expect(radios.every(input => input.attributes('tabindex') === '-1')).toBe(true)
    await radios[0].trigger('keydown', { key: 'ArrowRight' })
    expect(model.value).toBe('')
  })

  it('renders readonly values as static text without disabled radios', () => {
    const { wrapper } = controlled('', { readonly: true })
    expect(wrapper.find('input').exists()).toBe(false)
    expect(wrapper.get('.p-radio-readonly').text()).toContain('Upstream')
    expect(wrapper.get('.p-radio-readonly').text()).toContain('Keep the provider default')
    expect(wrapper.text()).not.toContain('One hour')
  })

  it('isolates groups, focuses the selected or first enabled item and responds to option changes', async () => {
    const siblings = mount({ setup: () => () => h('div', [
      h(PRadioGroup, { label: 'First', options, modelValue: null }),
      h(PRadioGroup, { label: 'Second', options, modelValue: null }),
    ]) })
    mounted.push(siblings)
    const groups = siblings.findAll('fieldset')
    expect(groups[0].get('input').attributes('name')).not.toBe(groups[1].get('input').attributes('name'))
    const a = controlled('1h')
    const component = a.wrapper.getComponent(PRadioGroup)
    component.vm.focus()
    expect(document.activeElement).toBe(a.wrapper.findAll('input')[2].element)
    a.config.value = { options: [{ value: '1h', label: 'Disabled', disabled: true }, { value: 'other', label: 'Other' }] }
    await nextTick()
    component.vm.focus()
    expect(document.activeElement).toBe(a.wrapper.findAll('input')[1].element)
    expect(a.model.value).toBe('1h')
  })

  it('leaves empty and entirely disabled option lists without a tab stop', async () => {
    const { wrapper, model, config } = controlled(null, { options: [] })
    expect(wrapper.find('input').exists()).toBe(false)
    wrapper.getComponent(PRadioGroup).vm.focus()
    config.value = { options: [{ value: 'a', label: 'Unavailable', disabled: true }] }
    await nextTick()
    expect(wrapper.get('input').attributes('tabindex')).toBe('-1')
    await wrapper.get('input').trigger('keydown', { key: 'ArrowDown' })
    expect(model.value).toBeNull()
  })

  it('renders escaped labels and a checked custom option slot', () => {
    const wrapper = mount(PRadioGroup, {
      props: { label: 'Cache', options: [{ value: 'a', label: '<img src=x>' }], modelValue: 'a' },
      slots: { option: ({ option, checked }) => h('strong', `${option.label} ${checked}`) },
    })
    mounted.push(wrapper)
    expect(wrapper.get('strong').text()).toBe('<img src=x> true')
    expect(wrapper.find('img').exists()).toBe(false)
  })
})
