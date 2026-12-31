import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'
import { PSelect } from '..'

describe('PSelect option groups', () => {
  const options = [
    { value: 'global', label: 'Global', group: 'Common' },
    { value: 'us', label: 'United States', group: 'Common', disabled: true },
    { value: 'eu', label: 'Europe', group: 'Europe' },
    { value: 'asia', label: 'Asia', group: 'Asia Pacific' },
  ]

  it('names option groups while preserving the original option values and labels', () => {
    const wrapper = mount(PSelect, { props: { modelValue: 'global', options, label: 'Location' } })
    expect(wrapper.findAll('[role="group"]')).toHaveLength(3)
    for (const group of wrapper.findAll('[role="group"]')) {
      expect(wrapper.get(`#${group.attributes('aria-labelledby')}`).text()).toBeTruthy()
    }
    expect(wrapper.findAll('[role="option"]').map(option => option.text())).toEqual(options.map(option => option.label))
    expect(wrapper.findAll('.p-option-label').map(option => option.text())).toEqual(options.map(option => option.label))
    expect(wrapper.get('button').text()).toBe('Global')
    wrapper.unmount()
  })

  it('skips headings and disabled options during keyboard navigation across groups', async () => {
    const wrapper = mount(PSelect, { props: { modelValue: 'global', options, label: 'Location' } })
    expect(wrapper.findAll('[role="group"]')).toHaveLength(3)
    const trigger = wrapper.get('button')
    await trigger.trigger('keydown', { key: 'Enter' })
    await trigger.trigger('keydown', { key: 'ArrowDown' })
    expect(trigger.attributes('aria-activedescendant')).toBe(wrapper.findAll('[role="option"]')[2].attributes('id'))
    await trigger.trigger('keydown', { key: 'Enter' })
    expect(wrapper.emitted('update:modelValue')).toEqual([['eu']])
    wrapper.unmount()
  })
})
