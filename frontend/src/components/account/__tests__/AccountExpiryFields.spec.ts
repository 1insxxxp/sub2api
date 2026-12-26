import { mount } from '@vue/test-utils'
import { defineComponent, h } from 'vue'
import { describe, expect, it, vi } from 'vitest'
import AccountExpiryFields from '../AccountExpiryFields.vue'

vi.mock('vue-i18n', async importOriginal => ({
  ...await importOriginal<typeof import('vue-i18n')>(),
  useI18n: () => ({ t: (key: string, params?: { timezone: string }) => params ? `${key} ${params.timezone}` : key }),
}))

describe('AccountExpiryFields', () => {
  it('links its native local datetime control with the field and browser timezone hint', () => {
    const wrapper = mount(AccountExpiryFields, { props: { modelValue: '2030-04-15T09:20', timezone: 'Asia/Shanghai' } })
    const input = wrapper.get<HTMLInputElement>('[data-testid="account-expiry-input"]')
    expect(input.element.value).toBe('2030-04-15T09:20')
    expect(input.attributes('type')).toBe('datetime-local')
    expect(input.attributes('min')).toBeUndefined()
    expect(input.attributes('max')).toBeUndefined()
    expect(wrapper.get(`label[for="${input.attributes('id')}"]`).text()).toBe('admin.accounts.expiresAt')
    expect(wrapper.get(`#${input.attributes('aria-describedby')}`).text()).toContain('Asia/Shanghai')
    wrapper.unmount()
  })

  it('preserves manual input, empty drafts and external updates without changing timezone', async () => {
    const wrapper = mount(AccountExpiryFields, { props: { modelValue: '', timezone: 'UTC' } })
    const input = wrapper.get<HTMLInputElement>('input')
    await input.setValue('2030-04-15T09:20')
    expect(wrapper.emitted('update:modelValue')?.at(-1)).toEqual(['2030-04-15T09:20'])
    await wrapper.setProps({ modelValue: '2030-04-15T09:20' })
    await input.setValue('')
    expect(wrapper.emitted('update:modelValue')?.at(-1)).toEqual([''])
    await wrapper.setProps({ modelValue: '2031-01-31T10:30' })
    expect(input.element.value).toBe('2031-01-31T10:30')
    wrapper.unmount()
  })

  it('delegates calendar presets to the parent without submitting or rewriting the date', async () => {
    const submit = vi.fn()
    const wrapper = mount(defineComponent({
      render: () => h('form', { onSubmit: submit }, [h(AccountExpiryFields, { modelValue: '', timezone: 'UTC' })]),
    }))
    const field = wrapper.getComponent(AccountExpiryFields)
    for (const name of ['month', 'year']) {
      const button = wrapper.get(`[data-testid="account-expiry-${name}"]`)
      expect(button.attributes('type')).toBe('button')
      await button.trigger('click')
    }
    expect(field.emitted('preset')).toEqual([[1], [12]])
    expect(field.emitted('update:modelValue')).toBeUndefined()
    expect(submit).not.toHaveBeenCalled()
    wrapper.unmount()
  })

  it('uses unique native field and hint identities when editors coexist', () => {
    const wrapper = mount({ render: () => h('div', [1, 2].map(() => h(AccountExpiryFields, { modelValue: '', timezone: 'UTC' }))) })
    const ids = wrapper.findAll('[id]').map(node => node.attributes('id'))
    expect(new Set(ids).size).toBe(ids.length)
    wrapper.unmount()
  })
})
