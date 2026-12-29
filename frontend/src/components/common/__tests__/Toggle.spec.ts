import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'

import Toggle from '../Toggle.vue'

describe('Toggle', () => {
  it('uses the Passion switch while preserving the legacy v-model contract', async () => {
    const wrapper = mount(Toggle, {
      props: { modelValue: false },
    })
    const switchControl = wrapper.get('[role="switch"]')

    expect(switchControl.classes()).toContain('p-switch')
    expect(switchControl.attributes('aria-checked')).toBe('false')
    expect(switchControl.attributes('aria-label')).toBe('Toggle')

    await switchControl.trigger('click')

    expect(wrapper.emitted('update:modelValue')).toEqual([[true]])
  })

  it('forwards accessibility and state attributes to the public control', () => {
    const wrapper = mount(Toggle, {
      props: { modelValue: true },
      attrs: { 'aria-label': 'Enable feature', 'data-test': 'feature-toggle' },
    })

    const switchControl = wrapper.get('[data-test="feature-toggle"]')
    expect(switchControl.attributes('aria-label')).toBe('Enable feature')
    expect(switchControl.attributes('aria-checked')).toBe('true')
  })
})
