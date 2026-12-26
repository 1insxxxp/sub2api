import { mount } from '@vue/test-utils'
import { h } from 'vue'
import { describe, expect, it, vi } from 'vitest'
import BedrockCredentialFields from '../BedrockCredentialFields.vue'

vi.mock('vue-i18n', async importOriginal => ({
  ...await importOriginal<typeof import('vue-i18n')>(),
  useI18n: () => ({ t: (key: string) => key }),
}))

describe('BedrockCredentialFields', () => {
  it('keeps labels unique across forms and preserves all 23 grouped region values', () => {
    const wrapper = mount({ render: () => h('div', [false, true].map(apiKeyMode =>
      h(BedrockCredentialFields, { apiKeyMode, allowAuthChange: true, creating: true }))) })
    const ids = wrapper.findAll('[id]').map(node => node.attributes('id'))
    expect(new Set(ids).size).toBe(ids.length)
    for (const input of wrapper.findAll('input:not([type="radio"]):not([type="checkbox"]), [role="combobox"]')) {
      expect(wrapper.find(`label[for="${input.attributes('id')}"]`).exists()).toBe(true)
    }
    const expected = [
      'us-east-1', 'us-east-2', 'us-west-1', 'us-west-2', 'us-gov-east-1', 'us-gov-west-1',
      'eu-west-1', 'eu-west-2', 'eu-west-3', 'eu-central-1', 'eu-central-2', 'eu-south-1', 'eu-south-2', 'eu-north-1',
      'ap-northeast-1', 'ap-northeast-2', 'ap-northeast-3', 'ap-south-1', 'ap-south-2', 'ap-southeast-1', 'ap-southeast-2',
      'ca-central-1', 'sa-east-1',
    ]
    for (const picker of wrapper.findAll('[data-testid="bedrock-region"]').map(node => node.element.parentElement!)) {
      const groups = Array.from(picker.querySelectorAll('[role="group"]'))
      expect(groups.map(group => picker.querySelector(`#${group.getAttribute('aria-labelledby')}`)?.textContent))
        .toEqual(['US', 'Europe', 'Asia Pacific', 'Canada', 'South America'])
      expect(Array.from(picker.querySelectorAll('[role="option"]')).map(option => option.textContent?.trim().split(' ')[0]))
        .toEqual(expected)
    }
    wrapper.unmount()
  })

  it('emits raw drafts and keeps editing secrets optional, empty and masked', async () => {
    const wrapper = mount(BedrockCredentialFields, { props: { apiKeyMode: false } })
    expect(wrapper.find('[role="radiogroup"]').exists()).toBe(false)
    expect(wrapper.find('[role="combobox"]').exists()).toBe(false)
    for (const id of ['bedrock-access-key-id', 'bedrock-secret-access-key', 'bedrock-session-token']) {
      const input = wrapper.get<HTMLInputElement>(`[data-testid="${id}"]`)
      expect(input.element.value).toBe('')
      expect(input.element.required).toBe(false)
    }
    await wrapper.get('[data-testid="bedrock-access-key-id"]').setValue('  fixture-access  ')
    await wrapper.get('[data-testid="bedrock-secret-access-key"]').setValue('  fixture-secret  ')
    await wrapper.get('[data-testid="bedrock-session-token"]').setValue('  fixture-session  ')
    await wrapper.get('[data-testid="bedrock-region"]').setValue('  custom-region  ')
    expect(wrapper.emitted('update:accessKeyId')).toEqual([['  fixture-access  ']])
    expect(wrapper.emitted('update:secretAccessKey')).toEqual([['  fixture-secret  ']])
    expect(wrapper.emitted('update:sessionToken')).toEqual([['  fixture-session  ']])
    expect(wrapper.emitted('update:region')).toEqual([['  custom-region  ']])
    await wrapper.setProps({ apiKeyMode: true })
    const key = wrapper.get<HTMLInputElement>('[data-testid="bedrock-api-key"]')
    expect(key.element.value).toBe('')
    expect(key.element.type).toBe('password')
    expect(key.element.required).toBe(false)
    expect(key.attributes('autocomplete')).toBe('new-password')
    expect(key.attributes('data-1p-ignore')).toBeDefined()
    await key.setValue('  fixture-api-key  ')
    expect(wrapper.emitted('update:apiKey')).toEqual([['  fixture-api-key  ']])
    wrapper.unmount()
  })
})
