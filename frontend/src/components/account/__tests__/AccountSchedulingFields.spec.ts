import { mount } from '@vue/test-utils'
import { defineComponent, h, reactive } from 'vue'
import { describe, expect, it, vi } from 'vitest'
import AccountSchedulingFields from '../AccountSchedulingFields.vue'

vi.mock('vue-i18n', async importOriginal => ({
  ...await importOriginal<typeof import('vue-i18n')>(),
  useI18n: () => ({ t: (key: string) => key }),
}))

describe('AccountSchedulingFields', () => {
  const props = { concurrency: 10, loadFactor: null, priority: 1, rateMultiplier: 1 }

  it('uses labelled public fields with linked hints and the existing tour anchor', () => {
    const wrapper = mount(AccountSchedulingFields, { props })
    expect(wrapper.findAll('.p-input')).toHaveLength(4)
    for (const input of wrapper.findAll('input')) {
      expect(wrapper.find(`label[for="${input.attributes('id')}"]`).exists()).toBe(true)
      if (input.attributes('aria-describedby')) {
        expect(wrapper.find(`#${input.attributes('aria-describedby')}`).exists()).toBe(true)
      }
    }
    expect(wrapper.get('[data-tour="account-form-priority"]').attributes('type')).toBe('number')
    expect(wrapper.get('[data-testid="account-load-factor"]').attributes('placeholder')).toBe('10')
    wrapper.unmount()
  })

  it('keeps create concurrency clamped immediately, including empty and negative input', async () => {
    const wrapper = mount(AccountSchedulingFields, { props: { ...props, mode: 'create' } })
    const input = wrapper.get('[data-testid="account-concurrency"]')
    await input.setValue('')
    await input.setValue('-3')
    await input.setValue('12')
    expect(wrapper.emitted('update:concurrency')).toEqual([[1], [12]])
    wrapper.unmount()
  })

  it('keeps edit concurrency empty while typing and delegates blur normalization', async () => {
    const wrapper = mount(AccountSchedulingFields, { props: { ...props, mode: 'edit' } })
    const input = wrapper.get('[data-testid="account-concurrency"]')
    await input.setValue('')
    expect(wrapper.emitted('update:concurrency')).toEqual([['']])
    await input.trigger('blur')
    expect(wrapper.emitted('normalize-concurrency')).toHaveLength(1)
    wrapper.unmount()
  })

  it('keeps displayed create normalization in sync when the parent value is unchanged', async () => {
    const wrapper = mount(defineComponent({
      components: { AccountSchedulingFields },
      setup: () => ({ form: reactive({ concurrency: 1, loadFactor: null, priority: 1, rateMultiplier: 1 }) }),
      template: '<AccountSchedulingFields v-model:concurrency="form.concurrency" v-model:load-factor="form.loadFactor" v-model:priority="form.priority" v-model:rate-multiplier="form.rateMultiplier" />',
    }))
    const concurrency = wrapper.get<HTMLInputElement>('[data-testid="account-concurrency"]')
    const factor = wrapper.get<HTMLInputElement>('[data-testid="account-load-factor"]')
    await concurrency.setValue('0')
    expect(concurrency.element.value).toBe('1')
    await factor.setValue('-2')
    expect(factor.element.value).toBe('')
    wrapper.unmount()
  })

  it('preserves optional load factor normalization and numeric decimals', async () => {
    const wrapper = mount(AccountSchedulingFields, { props })
    const factor = wrapper.get('[data-testid="account-load-factor"]')
    for (const value of ['', '0', '-2', '2.5']) await factor.setValue(value)
    expect(wrapper.emitted('update:loadFactor')).toEqual([[2.5]])
    await wrapper.setProps({ loadFactor: 2.5 })
    await factor.setValue('')
    expect(wrapper.emitted('update:loadFactor')?.at(-1)).toEqual([null])
    await wrapper.get('[data-testid="account-priority"]').setValue('7')
    await wrapper.get('[data-testid="account-rate-multiplier"]').setValue('0.12345')
    expect(wrapper.emitted('update:priority')).toEqual([[7]])
    expect(wrapper.emitted('update:rateMultiplier')).toEqual([[0.12345]])
    wrapper.unmount()
  })

  it('preserves native range and step validation without rounding stored values', () => {
    const wrapper = mount(AccountSchedulingFields, { props: { ...props, rateMultiplier: 0.12345 } })
    const multiplier = wrapper.get<HTMLInputElement>('[data-testid="account-rate-multiplier"]')
    expect(multiplier.element.value).toBe('0.12345')
    expect(multiplier.attributes('min')).toBe('0')
    expect(multiplier.attributes('step')).toBe('0.001')
    expect(multiplier.element.validity.stepMismatch).toBe(true)
    wrapper.unmount()
  })

  it('keeps managed billing disabled and renders its parent-owned action', () => {
    const wrapper = mount(AccountSchedulingFields, {
      props: { ...props, rateManaged: true },
      slots: { 'rate-action': '<button type="button">Sync rate</button>' },
    })
    expect(wrapper.get('[data-testid="account-rate-multiplier"]').attributes('disabled')).toBeDefined()
    expect(wrapper.text()).toContain('admin.accounts.upstreamBilling.syncRateManagedHint')
    expect(wrapper.get('button').text()).toBe('Sync rate')
    wrapper.unmount()
  })

  it('only shows token bounds for edit and retains empty and zero values', async () => {
    const wrapper = mount(AccountSchedulingFields, { props: { ...props, mode: 'edit', minInputTokens: 0, maxInputTokens: 200000 } })
    const min = wrapper.get('[data-testid="account-min-input"]')
    const max = wrapper.get('[data-testid="account-max-input"]')
    expect(max.attributes('max')).toBe('10000000')
    await min.setValue('1500')
    await max.setValue('')
    expect(wrapper.emitted('update:minInputTokens')).toEqual([[1500]])
    expect(wrapper.emitted('update:maxInputTokens')).toEqual([['']])
    await min.setValue('0')
    expect(wrapper.emitted('update:minInputTokens')?.at(-1)).toEqual([0])
    await wrapper.setProps({ mode: 'create' })
    expect(wrapper.find('[data-testid="account-min-input"]').exists()).toBe(false)
    wrapper.unmount()
  })

  it('assigns distinct field and hint ids to repeated editors', () => {
    const wrapper = mount({ render: () => h('div', [h(AccountSchedulingFields, props), h(AccountSchedulingFields, props)]) })
    const ids = wrapper.findAll('[id]').map(node => node.attributes('id'))
    expect(new Set(ids).size).toBe(ids.length)
    wrapper.unmount()
  })
})
