import { mount, flushPromises } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'
import { createI18n } from 'vue-i18n'
import FilterMultiSelect from '../FilterMultiSelect.vue'

const options = [{ value: 'a', label: 'Alpha', count: 15 }, { value: 'b', label: 'Beta', count: 20 }]
const global = () => ({ plugins: [createI18n({ legacy: false, locale: 'en', messages: { en: {
  common: { close: 'Close' }, channelMonitorV2: { filters: { labelValue: '{label} {value}', selectedCount: '{count} selected', empty: 'Empty' } },
} } })] })

describe('monitor dimension multiselect', () => {
  it('keeps controlled selections, counts and all shortcut without closing on a choice', async () => {
    const wrapper = mount(FilterMultiSelect, { global: global(), props: { label: 'Models', allLabel: 'All', options, modelValue: ['b'] } })
    await wrapper.get('.filter-trigger').trigger('click')
    await flushPromises()
    expect(wrapper.get('.filter-trigger').attributes('aria-expanded')).toBe('true')
    expect(wrapper.get('.filter-dropdown').attributes('role')).toBe('group')
    expect(wrapper.text()).toContain('20')
    await wrapper.findAll('input')[0].setValue(true)
    expect(wrapper.emitted('update:modelValue')?.at(-1)).toEqual([['b', 'a']])
    expect(wrapper.get('.filter-trigger').attributes('aria-expanded')).toBe('true')
    await wrapper.get('.filter-all').trigger('click')
    expect(wrapper.emitted('update:modelValue')?.at(-1)).toEqual([[]])
    wrapper.unmount()
  })

  it('restores focus on Escape and closes when focus leaves', async () => {
    const wrapper = mount(FilterMultiSelect, { global: global(), attachTo: document.body, props: { label: 'Models', allLabel: 'All', options, modelValue: [] } })
    await wrapper.get('.filter-trigger').trigger('keydown', { key: 'ArrowDown' })
    await flushPromises()
    await wrapper.get('.filter-dropdown').trigger('keydown', { key: 'Escape' })
    expect(wrapper.get('.filter-trigger').attributes('aria-expanded')).toBe('false')
    expect(document.activeElement).toBe(wrapper.get('.filter-trigger').element)
    await wrapper.get('.filter-trigger').trigger('click')
    await flushPromises()
    document.body.dispatchEvent(new Event('focusin', { bubbles: true }))
    await flushPromises()
    expect(wrapper.get('.filter-trigger').attributes('aria-expanded')).toBe('false')
    wrapper.unmount()
  })
})
