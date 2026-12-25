import { mount } from '@vue/test-utils'
import { h } from 'vue'
import { describe, expect, it, vi } from 'vitest'
import AccountBasicFields from '../AccountBasicFields.vue'

vi.mock('vue-i18n', async importOriginal => ({
  ...await importOriginal<typeof import('vue-i18n')>(),
  useI18n: () => ({ t: (key: string) => key }),
}))

const props = { name: 'Account', notes: 'Notes', nameLabel: 'Name', nameTour: 'account-name' }

describe('AccountBasicFields', () => {
  it('labels the native name and notes controls with stable unique ids', () => {
    const wrapper = mount({ setup: () => () => h('div', [h(AccountBasicFields, props), h(AccountBasicFields, props)]) })
    const controls = wrapper.findAll('input, textarea')
    const ids = controls.map(control => control.attributes('id'))
    expect(new Set(ids).size).toBe(4)
    for (const id of ids) expect(wrapper.find(`label[for="${id}"]`).exists()).toBe(true)
    expect(wrapper.get('[data-tour="account-name"]').element.tagName).toBe('INPUT')
    wrapper.unmount()
  })

  it('preserves independent string models and escapes note content', async () => {
    const wrapper = mount(AccountBasicFields, { props })
    await wrapper.get('input').setValue('Renamed')
    await wrapper.get('textarea').setValue('<img src=x>\nsecond line')
    expect(wrapper.emitted('update:name')).toEqual([['Renamed']])
    expect(wrapper.emitted('update:notes')).toEqual([['<img src=x>\nsecond line']])
    expect(wrapper.find('img').exists()).toBe(false)
    wrapper.unmount()
  })

  it('preserves optional Grok names and associates sync help', async () => {
    const wrapper = mount(AccountBasicFields, { props: { ...props, nameHint: 'Synced' } })
    const name = wrapper.get('input')
    expect(name.attributes('required')).toBeDefined()
    const hint = name.attributes('aria-describedby')
    expect(wrapper.get(`[id="${hint}"]`).text()).toBe('Synced')
    await wrapper.setProps({ nameRequired: false, nameHint: undefined })
    expect(name.attributes('required')).toBeUndefined()
    expect(name.attributes('aria-describedby')).toBeUndefined()
    wrapper.unmount()
  })

  it('keeps the sync action outside the name label and input', () => {
    const wrapper = mount(AccountBasicFields, { props, slots: { 'name-action': '<button type="button">Sync group</button>' } })
    expect(wrapper.find('label button').exists()).toBe(false)
    expect(wrapper.get('button').attributes('type')).toBe('button')
    expect(wrapper.get('input').element.value).toBe('Account')
    wrapper.unmount()
  })
})
