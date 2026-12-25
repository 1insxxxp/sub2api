import { mount } from '@vue/test-utils'
import { defineComponent, nextTick, ref, type Component } from 'vue'
import { describe, expect, it } from 'vitest'
import { PTabs } from '..'

const items = [
  { value: 'first', label: 'First', count: 0 },
  { value: 'disabled', label: 'Disabled', disabled: true },
  { value: 'last', label: 'Last' },
]

function mountTabs(extra = {}, slots = {}) {
  return mount(PTabs, { props: { modelValue: 'first', items, label: 'Settings', ...extra },
    slots: { panel: '<input :aria-label="params.value" />', ...slots }, attachTo: document.body })
}

describe('PTabs', () => {
  it('moves just the tablist between a sidebar and the page without remounting a draft', async () => {
    const target = document.createElement('aside')
    document.body.append(target)
    const wrapper = mountTabs()
    const field = wrapper.get<HTMLInputElement>('input')
    await field.setValue('unsaved')
    const list = wrapper.get('[role=tablist]').element
    await wrapper.setProps({ listTarget: target, orientation: 'vertical' })
    expect(target.querySelector('[role=tablist]')).toBe(list)
    expect(wrapper.find('[role=tablist]').exists()).toBe(false)
    const selected = target.querySelector<HTMLButtonElement>('[aria-selected=true]')!
    expect(selected.getAttribute('aria-controls')).toBe(wrapper.get('[role=tabpanel]').attributes('id'))
    await wrapper.setProps({ listTarget: null, orientation: 'horizontal' })
    expect(wrapper.get('[role=tablist]').element).toBe(list)
    expect(wrapper.get('input').element).toBe(field.element)
    expect(field.element.value).toBe('unsaved')
    wrapper.unmount()
    target.remove()
  })

  it('uses up/down in a vertical rail and keeps the active tab when returning to a strip', async () => {
    const wrapper = mountTabs({ orientation: 'vertical', activation: 'automatic' })
    const tabs = wrapper.findAll<HTMLButtonElement>('[role=tab]')
    expect(wrapper.get('[role=tablist]').attributes('aria-orientation')).toBe('vertical')
    tabs[0].element.focus()
    await tabs[0].trigger('keydown', { key: 'ArrowRight' })
    expect(document.activeElement).toBe(tabs[0].element)
    await tabs[0].trigger('keydown', { key: 'ArrowDown' })
    expect(document.activeElement).toBe(tabs[2].element)
    expect(wrapper.emitted('update:modelValue')).toEqual([['last']])
    await wrapper.setProps({ modelValue: 'last', orientation: 'horizontal' })
    expect(wrapper.get('[role=tablist]').attributes('aria-orientation')).toBe('horizontal')
    expect(document.activeElement).toBe(tabs[2].element)
    await tabs[2].trigger('keydown', { key: 'ArrowUp' })
    expect(document.activeElement).toBe(tabs[2].element)
    wrapper.unmount()
  })

  it('associates externally grouped panels while preserving the shared form and independent actions', async () => {
    const wrapper = mountTabs({ items: [items[0], items[2]] }, {
      panels: `<template #panels="{ panelAttrs }">
        <form><section v-bind="panelAttrs('first')"><input /></section></form>
        <section v-bind="panelAttrs('last')"><button type="button">Action</button></section>
      </template>`,
    })
    const input = wrapper.get('form input')
    await input.setValue('unsaved')
    await wrapper.setProps({ modelValue: 'last' })
    expect(wrapper.get('form section').attributes('hidden')).toBeDefined()
    const panel = wrapper.get('section:not([hidden])')
    expect(panel.attributes('id')).toBe(wrapper.get('[aria-selected=true]').attributes('aria-controls'))
    expect(panel.get('button').element.closest('form')).toBeNull()
    await wrapper.setProps({ modelValue: 'first' })
    expect(wrapper.get<HTMLInputElement>('form input').element.value).toBe('unsaved')
    wrapper.unmount()
  })

  it('pairs each tab and panel and retains an explicit zero count', () => {
    const wrapper = mountTabs()
    const tab = wrapper.get('[role=tab][aria-selected=true]')
    const panel = wrapper.get('[role=tabpanel]')
    expect(panel.attributes('id')).toBe(tab.attributes('aria-controls'))
    expect(panel.attributes('aria-labelledby')).toBe(tab.attributes('id'))
    expect(wrapper.findAll('[role=tabpanel]')).toHaveLength(1)
    expect(wrapper.get('.p-tab-count').text()).toBe('0')
    expect(wrapper.findAll('[tabindex="0"][role=tab]')).toHaveLength(1)
    wrapper.unmount()
  })

  it('announces a localized badge description instead of repeating the count', () => {
    const wrapper = mountTabs({ items: [{ ...items[0], countLabel: '0 pending reviews' }] })
    expect(wrapper.get('.p-tab-count').attributes('aria-hidden')).toBe('true')
    expect(wrapper.get('[role=tab] .p-visually-hidden').text()).toBe('0 pending reviews')
    wrapper.unmount()
  })

  it('moves focus without activating until Enter, skips disabled tabs and wraps', async () => {
    const wrapper = mountTabs()
    const tabs = wrapper.findAll<HTMLButtonElement>('[role=tab]')
    tabs[0].element.focus()
    await tabs[0].trigger('keydown', { key: 'ArrowRight' })
    expect(document.activeElement).toBe(tabs[2].element)
    expect(wrapper.emitted('update:modelValue')).toBeUndefined()
    await tabs[2].trigger('keydown', { key: 'Enter' })
    expect(wrapper.emitted('update:modelValue')).toEqual([['last']])
    await tabs[2].trigger('keydown', { key: 'ArrowRight' })
    expect(document.activeElement).toBe(tabs[0].element)
    await tabs[0].trigger('keydown', { key: 'End' })
    expect(document.activeElement).toBe(tabs[2].element)
    await tabs[2].trigger('keydown', { key: 'Home' })
    expect(document.activeElement).toBe(tabs[0].element)
    wrapper.unmount()
  })

  it('places a shared toolbar outside the tablist and before all panels', () => {
    const wrapper = mountTabs({}, { toolbar: '<button data-test="shared-filter">Filter</button>' })
    const toolbar = wrapper.get('[data-test=shared-filter]')
    expect(toolbar.element.closest('[role=tablist]')).toBeNull()
    expect(toolbar.element.closest('[role=tabpanel]')).toBeNull()
    expect(Boolean(toolbar.element.compareDocumentPosition(wrapper.get('[role=tabpanel]').element) & Node.DOCUMENT_POSITION_FOLLOWING)).toBe(true)
    wrapper.unmount()
  })

  it('only activates enabled targets and does not repeat selection', async () => {
    const wrapper = mountTabs()
    await wrapper.findAll('[role=tab]')[0].trigger('click')
    await wrapper.findAll('[role=tab]')[1].trigger('click')
    expect(wrapper.emitted('update:modelValue')).toBeUndefined()
    await wrapper.findAll('[role=tab]')[2].trigger('click')
    expect(wrapper.emitted('update:modelValue')).toEqual([['last']])
    wrapper.unmount()
  })

  it('activates on arrows only in automatic mode', async () => {
    const wrapper = mountTabs({ activation: 'automatic' })
    wrapper.findAll<HTMLButtonElement>('[role=tab]')[0].element.focus()
    await wrapper.findAll('[role=tab]')[0].trigger('keydown', { key: 'ArrowRight' })
    expect(wrapper.emitted('update:modelValue')).toEqual([['last']])
    wrapper.unmount()
  })

  it('keeps visited drafts and hides inactive panels', async () => {
    const wrapper = mount(defineComponent({ components: { PTabs: PTabs as unknown as Component }, setup: () => ({ value: ref('first'), items }),
      template: '<PTabs v-model="value" :items="items" label="Settings"><template #panel="tab"><input :aria-label="tab.value" /></template></PTabs>' }), { attachTo: document.body })
    await wrapper.get('input').setValue('unsaved')
    await wrapper.findAll('[role=tab]')[2].trigger('click')
    expect(wrapper.findAll('[role=tabpanel]')).toHaveLength(2)
    expect(wrapper.get('input[aria-label=first]').element.closest('section')?.hidden).toBe(true)
    await wrapper.findAll('[role=tab]')[0].trigger('click')
    expect((wrapper.get('input[aria-label=first]').element as HTMLInputElement).value).toBe('unsaved')
    wrapper.unmount()
  })

  it('honors eager mounting, and unmounts inactive content when keepAlive is false', async () => {
    const wrapper = mountTabs({ lazy: false })
    expect(wrapper.findAll('[role=tabpanel]')).toHaveLength(3)
    await wrapper.setProps({ keepAlive: false })
    expect(wrapper.findAll('[role=tabpanel]')).toHaveLength(1)
    await wrapper.setProps({ modelValue: 'last' })
    expect(wrapper.get('input').attributes('aria-label')).toBe('last')
    wrapper.unmount()
  })

  it('does not substitute an invalid value and removes panels when permission removes a tab', async () => {
    const wrapper = mountTabs()
    await wrapper.setProps({ items: items.slice(1) })
    expect(wrapper.attributes('data-invalid')).toBe('true')
    expect(wrapper.findAll('[role=tabpanel]')).toHaveLength(0)
    expect(wrapper.emitted('update:modelValue')).toBeUndefined()
    expect(wrapper.get('[role=tab]:not(:disabled)').attributes('tabindex')).toBe('0')
    wrapper.unmount()
  })

  it('keeps ids independent and supports numeric values without coercion', async () => {
    const first = mountTabs()
    const second = mountTabs({ modelValue: 0, items: [{ value: 0, label: 'Zero' }, { value: 1, label: 'One' }] })
    expect(first.get('[role=tab]').attributes('id')).not.toBe(second.get('[role=tab]').attributes('id'))
    await second.findAll('[role=tab]')[1].trigger('click')
    expect(second.emitted('update:modelValue')).toEqual([[1]])
    first.unmount(); second.unmount()
  })

  it('exposes focusTab without changing the selected panel', async () => {
    const wrapper = mountTabs()
    wrapper.vm.focusTab('last')
    await nextTick()
    expect(document.activeElement).toBe(wrapper.findAll('[role=tab]')[2].element)
    expect(wrapper.emitted('update:modelValue')).toBeUndefined()
    wrapper.unmount()
  })

  it('reverses arrow movement for RTL without reversing Home and End', async () => {
    const wrapper = mountTabs()
    const list = wrapper.get<HTMLElement>('[role=tablist]')
    list.element.style.direction = 'rtl'
    wrapper.findAll<HTMLButtonElement>('[role=tab]')[0].element.focus()
    await wrapper.findAll('[role=tab]')[0].trigger('keydown', { key: 'ArrowRight' })
    expect(document.activeElement).toBe(wrapper.findAll('[role=tab]')[2].element)
    await wrapper.findAll('[role=tab]')[2].trigger('keydown', { key: 'Home' })
    expect(document.activeElement).toBe(wrapper.findAll('[role=tab]')[0].element)
    wrapper.unmount()
  })

  it('does not reset the roving focus when a badge updates', async () => {
    const wrapper = mountTabs()
    wrapper.findAll<HTMLButtonElement>('[role=tab]')[0].element.focus()
    await wrapper.findAll('[role=tab]')[0].trigger('keydown', { key: 'End' })
    await wrapper.setProps({ items: items.map(item => ({ ...item, count: 3 })) })
    expect(document.activeElement).toBe(wrapper.findAll('[role=tab]')[2].element)
    expect(wrapper.findAll('[role=tab]')[2].attributes('tabindex')).toBe('0')
    expect(wrapper.findAll('[role=tab]')[0].attributes('aria-selected')).toBe('true')
    wrapper.unmount()
  })
})
