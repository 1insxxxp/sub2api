import { mount } from '@vue/test-utils'
import { h } from 'vue'
import { describe, expect, it, vi } from 'vitest'
import AntigravityCredentialFields from '../AntigravityCredentialFields.vue'

vi.mock('vue-i18n', async importOriginal => ({
  ...await importOriginal<typeof import('vue-i18n')>(),
  useI18n: () => ({ t: (key: string) => key }),
}))

describe('AntigravityCredentialFields', () => {
  it('keeps coexisting field labels, descriptions and radio groups independent', () => {
    const wrapper = mount({ render: () => h('div', ['oauth', 'upstream', 'upstream'].map(accountType =>
      h(AntigravityCredentialFields, { accountType: accountType as 'oauth' | 'upstream', allowTypeChange: true, showProbe: true }))) })
    const ids = wrapper.findAll('[id]').map(node => node.attributes('id'))
    expect(new Set(ids).size).toBe(ids.length)
    const groupNames = wrapper.findAll('fieldset').map(fieldset => fieldset.get('input').attributes('name'))
    expect(new Set(groupNames).size).toBe(3)
    for (const input of wrapper.findAll('input:not([type="radio"])')) {
      expect(wrapper.find(`label[for="${input.attributes('id')}"]`).exists()).toBe(true)
      expect(wrapper.find(`#${input.attributes('aria-describedby')}`).exists()).toBe(true)
    }
    wrapper.unmount()
  })

  it('emits raw credential drafts and never submits when choosing another account type', async () => {
    const submit = vi.fn()
    const wrapper = mount({ render: () => h('form', { onSubmit: submit }, [
      h(AntigravityCredentialFields, { accountType: 'upstream', allowTypeChange: true, baseUrl: '', apiKey: '' }),
    ]) })
    const fields = wrapper.getComponent(AntigravityCredentialFields)
    await fields.get('[data-testid="antigravity-upstream-base-url"]').setValue('  https://relay.invalid  ')
    await fields.get('[data-testid="antigravity-upstream-api-key"]').setValue('  secret  ')
    expect(fields.emitted('update:baseUrl')).toEqual([['  https://relay.invalid  ']])
    expect(fields.emitted('update:apiKey')).toEqual([['  secret  ']])
    await fields.get('input[value="upstream"]').trigger('keydown', { key: 'ArrowLeft' })
    expect(fields.emitted('update:accountType')).toEqual([['oauth']])
    expect(submit).not.toHaveBeenCalled()
    expect(fields.find('[data-testid="upstream-billing-auto-probe-antigravity"]').exists()).toBe(false)
    wrapper.unmount()
  })
})
