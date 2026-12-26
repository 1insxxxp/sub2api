import { mount } from '@vue/test-utils'
import { defineComponent, h } from 'vue'
import { describe, expect, it, vi } from 'vitest'
import OllamaMonthlyCreditField from '../OllamaMonthlyCreditField.vue'
import ZhipuTeamFields from '../ZhipuTeamFields.vue'

vi.mock('vue-i18n', async importOriginal => ({
  ...await importOriginal<typeof import('vue-i18n')>(),
  useI18n: () => ({ t: (key: string) => key }),
}))

describe('OllamaMonthlyCreditField', () => {
  it('labels the existing native numeric field without changing its range or precision', () => {
    const wrapper = mount(OllamaMonthlyCreditField, { props: { modelValue: '12.3456' } })
    const input = wrapper.get<HTMLInputElement>('input')
    expect(input.element.value).toBe('12.3456')
    expect(input.attributes()).toMatchObject({ type: 'number', min: '0', step: 'any' })
    expect(input.attributes('max')).toBeUndefined()
    expect(wrapper.get(`label[for="${input.attributes('id')}"]`).text()).toBe('admin.accounts.ollamaCloud.accountMode.monthlyCreditUsd')
    expect(wrapper.findAll('button')).toHaveLength(0)
    wrapper.unmount()
  })

  it('preserves decimal and empty drafts and external updates', async () => {
    const wrapper = mount(OllamaMonthlyCreditField, { props: { modelValue: '60', inputTestId: 'edit-ollama-monthly-credit-usd' } })
    const input = wrapper.get<HTMLInputElement>('[data-testid="edit-ollama-monthly-credit-usd"]')
    await input.setValue('12.3456')
    expect(wrapper.emitted('update:modelValue')?.at(-1)).toEqual(['12.3456'])
    await wrapper.setProps({ modelValue: '12.3456' })
    await input.setValue('')
    expect(wrapper.emitted('update:modelValue')?.at(-1)).toEqual([''])
    await wrapper.setProps({ modelValue: '300' })
    expect(input.element.value).toBe('300')
    wrapper.unmount()
  })

  it('applies only the existing create presets without submitting the parent form', async () => {
    const submit = vi.fn()
    const wrapper = mount(defineComponent({
      render: () => h('form', { onSubmit: submit }, [h(OllamaMonthlyCreditField, { modelValue: '0', presets: true })]),
    }))
    for (const amount of [60, 300]) {
      const button = wrapper.get(`[data-testid="ollama-credit-preset-${amount}"]`)
      expect(button.attributes('type')).toBe('button')
      await button.trigger('click')
    }
    expect(wrapper.getComponent(OllamaMonthlyCreditField).emitted('update:modelValue')).toEqual([['60'], ['300']])
    expect(submit).not.toHaveBeenCalled()
    wrapper.unmount()
  })
})

describe('ZhipuTeamFields', () => {
  it('links the optional fields to their individual labels and shared visible guidance', () => {
    const wrapper = mount(ZhipuTeamFields, { props: { organization: '', project: '' } })
    for (const name of ['organization', 'project']) {
      const input = wrapper.get(`[data-testid="zhipu-${name}"]`)
      expect(wrapper.get(`label[for="${input.attributes('id')}"]`).text()).toBe(`admin.accounts.cnProviders.zhipuTeam.${name}`)
      expect(wrapper.get(`#${input.attributes('aria-describedby')}`).text()).toBe('admin.accounts.cnProviders.zhipuTeam.hint')
      expect(input.attributes('required')).toBeUndefined()
    }
    expect(wrapper.find('details').exists()).toBe(true)
    expect(wrapper.get('details').attributes('open')).toBeUndefined()
    expect(wrapper.get('summary').text()).toContain('admin.accounts.cnProviders.zhipuTeam.help.title')
    expect(wrapper.findAll('ol li')).toHaveLength(4)
    expect(wrapper.get('code').text()).toBe('admin.accounts.cnProviders.zhipuTeam.help.example')
    wrapper.unmount()
  })

  it('keeps raw organization and project drafts independent and allows clearing', async () => {
    const wrapper = mount(ZhipuTeamFields, { props: { organization: 'org-old', project: 'project-old' } })
    await wrapper.get('[data-testid="zhipu-organization"]').setValue('  org-new  ')
    expect(wrapper.emitted('update:organization')).toEqual([['  org-new  ']])
    expect(wrapper.emitted('update:project')).toBeUndefined()
    await wrapper.get('[data-testid="zhipu-project"]').setValue('')
    expect(wrapper.emitted('update:project')).toEqual([['']])
    await wrapper.setProps({ organization: 'external-org', project: 'external-project' })
    expect(wrapper.findAll<HTMLInputElement>('input').map(input => input.element.value)).toEqual(['external-org', 'external-project'])
    wrapper.unmount()
  })
})

it('gives coexisting provider editors unique labels, descriptions and section identities', () => {
  const wrapper = mount({ render: () => h('div', [1, 2].flatMap(() => [
    h(OllamaMonthlyCreditField, { modelValue: '60' }),
    h(ZhipuTeamFields, { organization: '', project: '' }),
  ])) })
  const ids = wrapper.findAll('[id]').map(node => node.attributes('id'))
  expect(new Set(ids).size).toBe(ids.length)
  wrapper.unmount()
})
