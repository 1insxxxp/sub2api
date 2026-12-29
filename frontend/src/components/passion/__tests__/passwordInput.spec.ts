import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'
import PPasswordInput from '../controls/PPasswordInput.vue'

describe('PPasswordInput', () => {
  it('uses a password input and exposes an accessible visibility toggle', async () => {
    const wrapper = mount(PPasswordInput, {
      props: {
        modelValue: 'secret',
        showLabel: 'Show password',
        hideLabel: 'Hide password',
        controls: 'password'
      }
    })

    expect(wrapper.get('input').attributes('type')).toBe('password')
    expect(wrapper.get('button').attributes('aria-label')).toBe('Show password')
    expect(wrapper.get('button').attributes('aria-controls')).toBe('password')

    await wrapper.get('button').trigger('click')

    expect(wrapper.emitted('update:revealed')).toEqual([[true]])
    await wrapper.setProps({ revealed: true })
    expect(wrapper.get('input').attributes('type')).toBe('text')
    expect(wrapper.get('button').attributes('aria-label')).toBe('Hide password')
  })

  it('keeps the input value untouched and forwards validation attributes', async () => {
    const wrapper = mount(PPasswordInput, {
      props: {
        modelValue: '  value  ',
        showLabel: 'Show password',
        hideLabel: 'Hide password',
        controls: 'password',
        'aria-invalid': 'true',
        'aria-describedby': 'password-error'
      }
    })

    expect(wrapper.get('input').element.value).toBe('  value  ')
    expect(wrapper.get('input').attributes('aria-invalid')).toBe('true')
    expect(wrapper.get('input').attributes('aria-describedby')).toBe('password-error')
    await wrapper.get('input').setValue('next')
    expect(wrapper.emitted('update:modelValue')).toEqual([['next']])
  })
})
