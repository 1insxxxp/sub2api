import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'
import PInput from '../controls/PInput.vue'

describe('PInput native value compatibility', () => {
  it('keeps text unchanged and forwards field attributes to the native control', async () => {
    const wrapper = mount(PInput, { props: { modelValue: '' }, attrs: { id: 'text-fixture', 'aria-describedby': 'fixture-help', type: 'text' } })
    const input = wrapper.get('input')
    await input.setValue('  Raw Draft  ')
    expect(wrapper.emitted('update:modelValue')).toEqual([['  Raw Draft  ']])
    expect(input.attributes('id')).toBe('text-fixture')
    expect(input.attributes('aria-describedby')).toBe('fixture-help')
    wrapper.unmount()
  })

  it('preserves native numeric values, empty drafts and browser validation', async () => {
    const wrapper = mount(PInput, { props: { modelValue: '1' }, attrs: { type: 'number', min: 0, step: 0.001 } })
    const input = wrapper.get<HTMLInputElement>('input')
    await input.setValue('0.12345')
    expect(wrapper.emitted('update:modelValue')).toEqual([[0.12345]])
    expect(input.element.validity.stepMismatch).toBe(true)
    await input.setValue('')
    expect(wrapper.emitted('update:modelValue')?.at(-1)).toEqual([''])
    wrapper.unmount()
  })
})
