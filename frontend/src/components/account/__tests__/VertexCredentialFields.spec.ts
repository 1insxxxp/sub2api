import { mount } from '@vue/test-utils'
import { h } from 'vue'
import { describe, expect, it, vi } from 'vitest'
import VertexCredentialFields from '../VertexCredentialFields.vue'
import { VERTEX_LOCATION_OPTIONS } from '@/constants/account'

vi.mock('vue-i18n', async importOriginal => ({
  ...await importOriginal<typeof import('vue-i18n')>(),
  useI18n: () => ({ t: (key: string) => key }),
}))

describe('VertexCredentialFields', () => {
  it('keeps labels and grouped region IDs independent across coexisting forms', () => {
    const wrapper = mount({ render: () => h('div', [false, true].map(apiKeyMode =>
      h(VertexCredentialFields, { apiKeyMode, allowAuthChange: true, creating: true, projectId: 'fixture' }))) })
    const ids = wrapper.findAll('[id]').map(node => node.attributes('id'))
    expect(new Set(ids).size).toBe(ids.length)
    for (const input of wrapper.findAll('input:not([type="radio"]), [role="combobox"]')) {
      expect(wrapper.find(`label[for="${input.attributes('id')}"]`).exists()).toBe(true)
    }
    const pickers = wrapper.findAll('[data-testid="vertex-location"]')
    for (const picker of pickers) {
      expect(picker.findAll('[role="group"]').map(group => picker.get(`#${group.attributes('aria-labelledby')}`).text()))
        .toEqual(VERTEX_LOCATION_OPTIONS.map(group => group.label))
      expect(picker.findAll('[role="option"]').map(option => option.text()))
        .toEqual(VERTEX_LOCATION_OPTIONS.flatMap(group => group.options.map(option => option.label)))
    }
    wrapper.unmount()
  })

  it('emits raw editable drafts, hides the region for an empty express project and keeps edit secrets optional', async () => {
    const wrapper = mount(VertexCredentialFields, { props: { apiKeyMode: true } })
    const key = wrapper.get<HTMLInputElement>('[data-testid="edit-vertex-api-key-input"]')
    expect(key.element.value).toBe('')
    expect(key.attributes('required')).toBeUndefined()
    expect(wrapper.find('[data-testid="vertex-location"]').exists()).toBe(false)
    await key.setValue('  synthetic-secret  ')
    await wrapper.get('[data-testid="edit-vertex-api-key-project-id-input"]').setValue('  fixture-project  ')
    expect(wrapper.emitted('update:apiKey')).toEqual([['  synthetic-secret  ']])
    expect(wrapper.emitted('update:projectId')).toEqual([['  fixture-project  ']])
    await wrapper.setProps({ apiKeyMode: false, projectId: 'existing-project' })
    expect(wrapper.find('input[type="password"]').exists()).toBe(false)
    expect(wrapper.get('[data-testid="vertex-project-id"] input').attributes('readonly')).toBeDefined()
    expect(wrapper.find('[role="radiogroup"]').exists()).toBe(false)
    wrapper.unmount()
  })
})
