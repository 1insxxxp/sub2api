import { mount } from '@vue/test-utils'
import { defineComponent, h, ref } from 'vue'
import { describe, expect, it, vi } from 'vitest'
import AccountTempUnschedulableRules from '../AccountTempUnschedulableRules.vue'
import type { TempUnschedRuleForm } from '../AccountTempUnschedulableRules.types'
import { createStableObjectKeyResolver } from '@/utils/stableObjectKey'

vi.mock('vue-i18n', async importOriginal => ({
  ...await importOriginal<typeof import('vue-i18n')>(),
  useI18n: () => ({ t: (key: string, values?: Record<string, unknown>) => `${key}${values?.index ? ` ${values.index}` : ''}` }),
}))

function rule(errorCode = 429): TempUnschedRuleForm {
  return { error_code: errorCode, duration_minutes: 30, keywords: 'rate limit, overloaded', description: 'Draft', scope: 'model' }
}

function mountRules(rules = [rule()]) {
  const state = ref(rules)
  const enabled = ref(true)
  const key = createStableObjectKeyResolver<TempUnschedRuleForm>('rule')
  const wrapper = mount(defineComponent({ setup: () => () => h(AccountTempUnschedulableRules, {
    rules: state.value, 'onUpdate:rules': value => { state.value = value },
    enabled: enabled.value, 'onUpdate:enabled': value => { enabled.value = value },
    ruleKey: key, presets: [{ label: 'Overload', rule: rule(529) }],
    onAdd: (preset?: TempUnschedRuleForm) => { state.value.push({ ...(preset || rule()) }) },
    onMove: (index: number, direction: number) => {
      const target = index + direction
      ;[state.value[index], state.value[target]] = [state.value[target], state.value[index]]
    },
    onRemove: index => { state.value.splice(index, 1) },
  }) }))
  return { wrapper, state, enabled }
}

describe('AccountTempUnschedulableRules', () => {
  it('links all fields and descriptions without nested bordered cards', () => {
    const { wrapper } = mountRules()
    for (const input of wrapper.findAll('input')) {
      const id = input.attributes('id')
      expect(wrapper.find(`label[for="${id}"]`).exists() || input.element.closest('label')).toBeTruthy()
      for (const describedBy of (input.attributes('aria-describedby') || '').split(' ').filter(Boolean)) {
        expect(wrapper.find(`[id="${describedBy}"]`).exists()).toBe(true)
      }
    }
    expect(wrapper.find('.p-settings .p-settings').exists()).toBe(false)
    expect(wrapper.findAll('[data-testid="temp-unsched-rule"]')).toHaveLength(1)
    wrapper.unmount()
  })

  it('edits numeric, raw text and scope fields without changing their contract', async () => {
    const { wrapper, state } = mountRules()
    await wrapper.get('[data-testid="temp-unsched-error-code"]').setValue('503')
    await wrapper.get('[data-testid="temp-unsched-duration"]').setValue('45')
    await wrapper.get('[data-testid="temp-unsched-keywords"]').setValue(' unavailable; busy, ')
    await wrapper.get('[data-testid="temp-unsched-description"]').setValue('  draft  ')
    await wrapper.get('input[value="account"]').setValue(true)
    expect(state.value[0]).toEqual({ error_code: 503, duration_minutes: 45, keywords: ' unavailable; busy, ', description: '  draft  ', scope: 'account' })
    wrapper.unmount()
  })

  it('keeps invalid drafts visible and invalid instead of replacing saved values', async () => {
    const { wrapper, state } = mountRules()
    const input = wrapper.get('[data-testid="temp-unsched-error-code"]')
    await input.setValue('600')
    expect(state.value[0].error_code).toBe(429)
    expect((input.element as HTMLInputElement).value).toBe('600')
    expect((input.element as HTMLInputElement).checkValidity()).toBe(false)
    await input.setValue('')
    expect(state.value[0].error_code).toBeNull()
    wrapper.unmount()
  })

  it('keeps rule drafts when the section is switched off and restored', async () => {
    const { wrapper, state } = mountRules()
    const original = structuredClone(state.value.map(item => ({ ...item })))
    await wrapper.get('[role="switch"]').trigger('click')
    expect(wrapper.find('[data-testid="temp-unsched-rule"]').exists()).toBe(false)
    expect(state.value).toEqual(original)
    await wrapper.get('[role="switch"]').trigger('click')
    expect((wrapper.get('[data-testid="temp-unsched-keywords"]').element as HTMLInputElement).value).toBe(original[0].keywords)
    wrapper.unmount()
  })

  it('uses native radio keyboard behavior and unique group names', async () => {
    const { wrapper, state } = mountRules([rule(), rule(503)])
    const radios = wrapper.findAll('input[type="radio"]')
    expect(radios[0].attributes('name')).not.toBe(radios[2].attributes('name'))
    expect(radios.map(input => input.attributes('tabindex'))).toEqual(['0', '-1', '0', '-1'])
    await radios[0].trigger('keydown', { key: 'ArrowRight' })
    expect(state.value.map(item => item.scope)).toEqual(['account', 'model'])
    wrapper.unmount()
  })

  it('retains field identity and values through reordering and removal', async () => {
    const { wrapper, state } = mountRules([rule(), rule(503)])
    const secondId = wrapper.findAll('[data-testid="temp-unsched-keywords"]')[1].attributes('id')
    expect(wrapper.findAll('[data-testid="temp-unsched-move-up"]')[0].attributes('disabled')).toBeDefined()
    expect(wrapper.findAll('[data-testid="temp-unsched-move-down"]')[1].attributes('disabled')).toBeDefined()
    await wrapper.findAll('[data-testid="temp-unsched-move-up"]')[1].trigger('click')
    expect(state.value.map(item => item.error_code)).toEqual([503, 429])
    expect(wrapper.findAll('[data-testid="temp-unsched-keywords"]')[0].attributes('id')).toBe(secondId)
    await wrapper.findAll('[data-testid="temp-unsched-remove"]')[1].trigger('click')
    expect(state.value.map(item => item.error_code)).toEqual([503])
    expect(wrapper.get('[data-testid="temp-unsched-keywords"]').attributes('id')).toBe(secondId)
    wrapper.unmount()
  })

  it('adds cloned presets and empty rows through the parent handlers', async () => {
    const { wrapper, state } = mountRules([])
    await wrapper.findAll('button').find(button => button.text() === 'Overload')!.trigger('click')
    await wrapper.get('[data-testid="temp-unsched-add"]').trigger('click')
    expect(state.value.map(item => item.error_code)).toEqual([529, 429])
    expect(wrapper.findAll('[data-testid="temp-unsched-remove"]').every(button => !!button.attributes('aria-label'))).toBe(true)
    expect(wrapper.findAll('button').every(button => button.attributes('type') === 'button')).toBe(true)
    wrapper.unmount()
  })
})
