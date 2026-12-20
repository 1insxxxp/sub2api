import { mount } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'
import OAuthCallbackPanel from '../OAuthCallbackPanel.vue'

vi.mock('vue-i18n', async () => ({
  ...await vi.importActual<typeof import('vue-i18n')>('vue-i18n'),
  useI18n: () => ({ t: (key: string) => key }),
}))

const props = {
  provider: 'dingtalk' as const, providerName: 'DingTalk', busy: false, processing: false,
  suggestedDisplayName: 'A name', suggestedAvatarUrl: '', adoptionRequired: true,
  adoptDisplayName: true, adoptAvatar: false, invitation: '', email: '', password: '', totp: '',
  pendingEmail: '', maskedEmail: 'u***@example.invalid',
}
const global = { stubs: { RouterLink: true } }

describe('OAuth callback presentation', () => {
  it('keeps the chooser, profile preference and current step independent', async () => {
    const wrapper = mount(OAuthCallbackPanel, { global, props: { ...props, step: 'choice' } })
    await wrapper.get('input[type=checkbox]').setValue(false)
    expect(wrapper.emitted('update:adoptDisplayName')).toEqual([[false]])
    await wrapper.get('[data-testid=dingtalk-choice-bind-existing]').trigger('click')
    expect(wrapper.emitted('bind')).toEqual([[]])
    await wrapper.setProps({ step: 'totp' })
    expect(wrapper.find('input[type=email]').exists()).toBe(false)
    const code = wrapper.get('input[inputmode=numeric]')
    expect(code.attributes('autocomplete')).toBe('one-time-code')
    expect(wrapper.get('[data-testid=dingtalk-bind-login-totp-submit]').attributes('disabled')).toBeDefined()
    await wrapper.setProps({ totp: '001234' })
    await code.trigger('keyup.enter')
    expect(wrapper.emitted('verify')).toEqual([[]])
    wrapper.unmount()
  })

  it('keeps the invitation challenge mounted while busy and disables resubmission', async () => {
    const wrapper = mount(OAuthCallbackPanel, {
      global, props: { ...props, step: 'invitation', busy: true, invitation: 'demo' },
      slots: { challenge: '<div data-test="challenge" />' },
    })
    const challenge = wrapper.get('[data-test=challenge]').element
    expect(wrapper.get('button').attributes('disabled')).toBeDefined()
    await wrapper.setProps({ busy: false })
    expect(wrapper.get('[data-test=challenge]').element).toBe(challenge)
    await wrapper.get('button').trigger('click')
    expect(wrapper.emitted('invite')).toEqual([[]])
    wrapper.unmount()
  })
})
