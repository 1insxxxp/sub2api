import { flushPromises, mount } from '@vue/test-utils'
import { h, ref } from 'vue'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import OAuthAuthorizationFlow from '../OAuthAuthorizationFlow.vue'
import type { AuthInputMethod } from '@/composables/useAccountOAuth'

const { copy, capabilities } = vi.hoisted(() => ({ copy: vi.fn(), capabilities: vi.fn() }))
vi.mock('@/composables/useClipboard', () => ({ useClipboard: () => ({ copied: ref(false), copyToClipboard: copy }) }))
vi.mock('@/api/admin', () => ({ adminAPI: { grok: { getCapabilities: capabilities } } }))
vi.mock('vue-i18n', async original => ({
  ...await original<typeof import('vue-i18n')>(),
  useI18n: () => ({ t: (key: string, values?: Record<string, unknown>) => values?.count ? `${key} ${values.count}` : key }),
}))

const allMethods = {
  showCookieOption: true, showRefreshTokenOption: true, showMobileRefreshTokenOption: true,
  showSessionTokenOption: true, showAccessTokenOption: true, showCodexSessionImportOption: true,
  showAgentIdentityOption: true, showCodexPatOption: true, showSsoOption: true, showEmailPasswordOption: true,
}
const wrappers: ReturnType<typeof mount>[] = []
function open(props: Record<string, unknown> = {}) {
  const wrapper = mount(OAuthAuthorizationFlow, { props: { addMethod: 'oauth', ...props }, attachTo: document.body })
  wrappers.push(wrapper)
  return wrapper
}
beforeEach(() => { vi.clearAllMocks(); capabilities.mockResolvedValue({ password_auth_enabled: true }) })
afterEach(() => { wrappers.splice(0).forEach(wrapper => wrapper.unmount()) })

describe('OAuthAuthorizationFlow', () => {
  it('uses one named public radio group while preserving every enabled method', async () => {
    const wrapper = open({ ...allMethods, platform: 'grok', methodLabel: 'Input method' })
    await flushPromises()
    const group = wrapper.get('[data-testid="oauth-input-method"]')
    expect(group.element.tagName).toBe('FIELDSET')
    expect(group.get('legend').text()).toBe('Input method')
    expect(group.findAll('input[type="radio"]').map(input => input.attributes('value'))).toEqual([
      'manual', 'cookie', 'refresh_token', 'sso_cookie', 'email_password', 'mobile_refresh_token',
      'session_token', 'access_token', 'codex_session', 'agent_identity', 'codex_pat',
    ])
    expect(group.findAll('input[tabindex="0"]')).toHaveLength(1)
    expect(wrapper.emitted('generate-url')).toBeUndefined()
  })

  it.each([
    ['refresh_token', 'validate-refresh-token', 'first\nsecond'],
    ['mobile_refresh_token', 'validate-mobile-refresh-token', 'first\nsecond'],
    ['sso_cookie', 'import-sso', 'first\nsecond'],
    ['email_password', 'authorize-password', ' first----secret\nsecond----secret '],
    ['codex_session', 'import-codex-session', 'first\nsecond'],
    ['agent_identity', 'import-codex-session', 'first\nsecond'],
    ['codex_pat', 'import-codex-pat', 'first\nsecond'],
    ['cookie', 'cookie-auth', ' first\nsecond '],
  ] as const)('keeps %s input labelled and its original payload semantics', async (method, event, expected) => {
    const wrapper = open({ initialInputMethod: method, platform: method === 'email_password' ? 'grok' : 'openai', ...allMethods })
    await flushPromises()
    const field = wrapper.get('.oauth-credential-input textarea')
    const id = field.attributes('id')
    expect(id).toBeTruthy()
    expect(wrapper.get(`label[for="${id}"]`).exists()).toBe(true)
    await field.setValue(method === 'email_password' ? expected : ' first\nsecond ')
    await wrapper.get('[data-testid="oauth-credential-submit"]').trigger('click')
    expect(wrapper.emitted(event)).toEqual([[expected]])
    expect(wrapper.emitted('exchange-code')).toBeUndefined()
    expect(wrapper.find('textarea').classes()).toContain('p-textarea')
  })

  it('preserves independent drafts and shared Codex session state when switching methods', async () => {
    const wrapper = open({ ...allMethods, platform: 'openai', initialInputMethod: 'refresh_token' })
    await wrapper.get('textarea').setValue(' refresh draft ')
    await wrapper.get('input[type="radio"][value="codex_session"]').setValue(true)
    await wrapper.get('textarea').setValue('{"synthetic":"draft"}')
    await wrapper.get('input[type="radio"][value="agent_identity"]').setValue(true)
    expect(wrapper.get('textarea').element.value).toBe('{"synthetic":"draft"}')
    await wrapper.get('input[type="radio"][value="refresh_token"]').setValue(true)
    expect(wrapper.get('textarea').element.value).toBe(' refresh draft ')
    expect(wrapper.emitted('update:inputMethod')?.map(args => args[0])).toEqual(['codex_session', 'agent_identity', 'refresh_token'])
    expect(wrapper.emitted('validate-refresh-token')).toBeUndefined()
  })

  it.each(['openai', 'gemini', 'antigravity', 'grok'] as const)('keeps %s callback code and state extraction', async platform => {
    const wrapper = open({ platform, showCookieOption: false })
    const code = wrapper.get('[data-testid="oauth-auth-code"]')
    await code.setValue('http://localhost/callback?code=fixture%2Bcode&state=fixture-state')
    expect(wrapper.vm.authCode).toBe('fixture+code')
    expect(wrapper.vm.oauthState).toBe('fixture-state')
    expect(wrapper.emitted('exchange-code')).toBeUndefined()
    await wrapper.setProps({ authUrl: 'https://example.invalid/authorize?state=fixture' })
    await wrapper.get('[data-testid="oauth-regenerate"]').trigger('click')
    expect(wrapper.vm.authCode).toBe('')
    expect(wrapper.emitted('generate-url')).toEqual([[]])
  })

  it('keeps generated URLs readonly, copyable and outside field labels', async () => {
    const url = 'https://example.invalid/authorize?state=fixture'
    const wrapper = open({ authUrl: url, platform: 'gemini', showCookieOption: false })
    const input = wrapper.get<HTMLInputElement>('[data-testid="oauth-auth-url"]')
    expect(input.attributes('readonly')).toBeDefined()
    expect(input.element.value).toBe(url)
    expect(wrapper.find('label button, label a').exists()).toBe(false)
    await wrapper.get('[data-testid="oauth-copy-url"]').trigger('click')
    expect(copy).toHaveBeenCalledWith(url, false)
    expect(wrapper.find('a[target="_blank"]').attributes('rel')).toContain('noreferrer')
  })

  it('disables credential submission while empty or busy and escapes error details', async () => {
    const wrapper = open({ initialInputMethod: 'codex_pat', error: '<img src=x>\nSafe text' })
    const submit = wrapper.get('[data-testid="oauth-credential-submit"]')
    expect(submit.attributes('disabled')).toBeDefined()
    expect(wrapper.get('[role="alert"]').text()).toContain('<img src=x>')
    expect(wrapper.find('img').exists()).toBe(false)
    await wrapper.get('textarea').setValue('fixture-only')
    await wrapper.setProps({ loading: true })
    expect(submit.attributes('disabled')).toBeDefined()
    expect(submit.attributes('aria-busy')).toBe('true')
    await submit.trigger('click')
    expect(wrapper.emitted('import-codex-pat')).toBeUndefined()
    expect(wrapper.get('textarea').element.value).toBe('fixture-only')
  })

  it('names the cookie help disclosure and links it to visible content', async () => {
    const wrapper = open({ initialInputMethod: 'cookie' })
    const button = wrapper.get('[data-testid="oauth-cookie-help"]')
    expect(button.attributes('aria-expanded')).toBe('false')
    expect(button.attributes('aria-label')).toBe('admin.accounts.oauth.howToGetSessionKey')
    await button.trigger('click')
    expect(button.attributes('aria-expanded')).toBe('true')
    expect(wrapper.get(`[id="${button.attributes('aria-controls')}"]`).isVisible()).toBe(true)
    expect(wrapper.get('textarea').element.value).toBe('')
  })

  it('uses unique field ids across simultaneous instances and links all help', () => {
    const wrapper = mount({ render: () => h('div', [h(OAuthAuthorizationFlow, { addMethod: 'oauth', platform: 'gemini' }), h(OAuthAuthorizationFlow, { addMethod: 'oauth', platform: 'gemini' })]) })
    wrappers.push(wrapper)
    const inputs = wrapper.findAll('input:not([type="radio"]), textarea')
    const ids = inputs.map(input => input.attributes('id'))
    expect(new Set(ids).size).toBe(inputs.length)
    for (const input of inputs) {
      expect(input.attributes('id')).toBeTruthy()
      expect(wrapper.find(`label[for="${input.attributes('id')}"]`).exists()).toBe(true)
      const describedBy = input.attributes('aria-describedby')
      if (describedBy) expect(wrapper.find(`[id="${describedBy}"]`).exists()).toBe(true)
    }
  })

  it('keeps capability gating, password prefill and exposed reset behavior', async () => {
    const wrapper = open({ ...allMethods, platform: 'grok', initialInputMethod: 'email_password', initialEmailPassword: 'example.invalid----' })
    await flushPromises()
    expect(wrapper.get('textarea').element.value).toBe('example.invalid----')
    await wrapper.get('textarea').setValue('operator----draft')
    await wrapper.setProps({ initialEmailPassword: 'other.invalid----' })
    expect(wrapper.get('textarea').element.value).toBe('operator----draft')
    capabilities.mockResolvedValue({ password_auth_enabled: false })
    await wrapper.setProps({ showEmailPasswordOption: false })
    expect(wrapper.vm.inputMethod).toBe('manual')
    wrapper.vm.reset()
    expect(wrapper.vm.emailPassword).toBe('')
    expect(wrapper.vm.inputMethod).toBe('email_password')
    await wrapper.setProps({ initialInputMethod: 'cookie' as AuthInputMethod })
    expect(wrapper.vm.inputMethod).toBe('cookie')
  })
})
