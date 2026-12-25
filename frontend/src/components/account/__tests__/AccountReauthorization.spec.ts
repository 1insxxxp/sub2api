import { flushPromises, mount } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'
import AdminReAuth from '@/components/admin/account/ReAuthAccountModal.vue'
import ReAuth from '../ReAuthAccountModal.vue'
import type { Account } from '@/types'

vi.mock('@/stores/app', () => ({ useAppStore: () => ({ showError: vi.fn(), showSuccess: vi.fn() }) }))
vi.mock('@/api/admin', () => ({ adminAPI: {} }))
vi.mock('vue-i18n', async original => ({
  ...await original<typeof import('vue-i18n')>(), useI18n: () => ({ t: (key: string) => key }),
}))
vi.mock('@/composables/useClipboard', () => ({ useClipboard: () => ({ copied: false, copyToClipboard: vi.fn() }) }))

async function open(admin: boolean, platform: string, credentials = {}, type = 'oauth') {
  const account = { id: 19, name: 'Fixture <img src=x>', type, platform, credentials } as Account
  const view = mount(admin ? AdminReAuth : ReAuth, {
    props: { show: admin, account },
    global: { stubs: { BaseDialog: { template: '<div><slot/><slot name="footer"/></div>' } } },
  })
  if (!admin) await view.setProps({ show: true })
  await flushPromises()
  return view
}

for (const admin of [false, true]) {
  describe(admin ? 'Admin reauthorization' : 'Account reauthorization', () => {
    it('retains the existing Claude type, form selection and cancellation', async () => {
      const view = await open(admin, 'anthropic', {}, 'setup-token')
      expect(view.get('[data-testid="reauth-identity"]').text()).toContain('Fixture <img src=x>')
      expect(view.find('img').exists()).toBe(false)
      const type = view.get('[data-testid="reauth-method"]')
      expect(type.get('legend').text()).toBe('admin.accounts.oauth.authMethod')
      expect(type.get<HTMLInputElement>('input:checked').element.value).toBe('setup-token')
      await type.get('input[value="oauth"]').setValue(true)
      expect(view.getComponent({ name: 'OAuthAuthorizationFlow' }).props('addMethod')).toBe('oauth')
      expect(view.get('[data-testid="reauth-submit"]').attributes('disabled')).toBeDefined()
      await view.get('input[value="cookie"]').setValue(true)
      expect(view.find('[data-testid="reauth-submit"]').exists()).toBe(false)
      await view.get('[data-testid="reauth-cancel"]').trigger('click')
      expect(view.emitted('close')).toHaveLength(1)
      expect(view.emitted('reauthorized')).toBeUndefined()
      view.unmount()
    })

    it.each(['google_one', 'code_assist', 'ai_studio'])('shows read-only Gemini type %s', async oauth_type => {
      const view = await open(admin, 'gemini', { oauth_type })
      const info = view.get('[data-testid="reauth-gemini"]')
      expect(info.text()).toContain(oauth_type === 'google_one' ? 'Google One' : oauth_type === 'code_assist'
        ? 'admin.accounts.gemini.oauthType.builtInTitle' : 'admin.accounts.gemini.oauthType.customTitle')
      expect(info.find('input, button').exists()).toBe(false)
      expect(view.find('input[type="radio"]').exists()).toBe(false)
      expect(view.find('input:not([type="radio"])').exists()).toBe(oauth_type === 'code_assist')
      expect(view.get('[data-testid="reauth-submit"]').classes()).toContain('p-button')
      view.unmount()
    })
  })
}

it.each([true, false])('keeps the Grok method based on existing refresh capability %s', async has_refresh_token => {
  const view = await open(true, 'grok', { has_refresh_token })
  expect(view.get<HTMLInputElement>('input:checked').element.value).toBe(has_refresh_token ? 'refresh_token' : 'sso_cookie')
  expect(view.find('input[value="email_password"]').exists()).toBe(false)
  expect(view.find('[data-testid="reauth-submit"]').exists()).toBe(false)
  expect(view.get('[data-testid="oauth-credential-submit"]').text()).toBe('admin.accounts.oauth.completeAuth')
  expect(view.get('.oauth-credential-input p').text()).toBe('admin.accounts.oauth.reauthorizeCredential')
  await view.get('textarea').setValue('fixture-one\nfixture-two')
  expect(view.find('.oauth-credential-input .p-badge').exists()).toBe(false)
  expect(view.text()).not.toContain('admin.accounts.oauth.batchCreateAccounts')
  expect(view.get('[data-testid="reauth-cancel"]').classes()).toContain('p-button')
  view.unmount()
})
