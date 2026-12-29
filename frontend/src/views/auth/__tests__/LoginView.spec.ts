import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import LoginView from '@/views/auth/LoginView.vue'

const { getPublicSettingsMock, loginMock, isTotp2FARequiredMock, pushMock, showSuccessMock } = vi.hoisted(() => ({
  getPublicSettingsMock: vi.fn(),
  loginMock: vi.fn(),
  isTotp2FARequiredMock: vi.fn(),
  pushMock: vi.fn(),
  showSuccessMock: vi.fn()
}))

const publicSettings = {
  registration_enabled: true,
  turnstile_enabled: false,
  turnstile_site_key: '',
  tencent_captcha_enabled: false,
  tencent_captcha_app_id: '',
  aliyun_captcha_enabled: false,
  aliyun_captcha_scene_id: '',
  aliyun_captcha_prefix: '',
  linuxdo_oauth_enabled: false,
  dingtalk_oauth_enabled: false,
  wechat_oauth_enabled: false,
  backend_mode_enabled: false,
  oidc_oauth_enabled: false,
  oidc_oauth_provider_name: 'OIDC',
  github_oauth_enabled: false,
  google_oauth_enabled: false,
  password_reset_enabled: false,
  passkey_enabled: false,
  login_agreement_enabled: false,
  login_agreement_documents: []
}

vi.mock('vue-router', () => ({
  useRouter: () => ({
    push: pushMock,
    currentRoute: { value: { query: {} } }
  })
}))

vi.mock('vue-i18n', () => ({
  createI18n: () => ({
    global: {
      t: (key: string) => key
    }
  }),
  useI18n: () => ({
    t: (key: string) => key
  })
}))

vi.mock('@/stores', () => ({
  useAuthStore: () => ({
    login: loginMock,
    loginWithPasskey: vi.fn(),
    login2FA: vi.fn()
  }),
  useAppStore: () => ({
    showError: vi.fn(),
    showSuccess: showSuccessMock,
    showWarning: vi.fn()
  })
}))

vi.mock('@/api/auth', () => ({
  buildOAuthLoginStartURL: vi.fn(),
  getPublicSettings: (...args: unknown[]) => getPublicSettingsMock(...args),
  isTotp2FARequired: isTotp2FARequiredMock,
  isWeChatWebOAuthEnabled: vi.fn(() => false),
  startOAuthLogin: vi.fn()
}))

const mounted: ReturnType<typeof mount>[] = []

function mountLogin(attachTo?: HTMLElement) {
  const wrapper = mount(LoginView, {
    attachTo,
    global: {
      stubs: {
        AuthLayout: { template: '<div><slot /><slot name="footer" /></div>' },
        DingTalkOAuthSection: true,
        EmailOAuthButtons: true,
        Icon: true,
        LinuxDoOAuthSection: true,
        LoginAgreementPrompt: true,
        OidcOAuthSection: true,
        RouterLink: { template: '<a><slot /></a>' },
        TotpLoginModal: true,
        TurnstileWidget: { name: 'TurnstileWidget', emits: ['verify'], template: '<div />' },
        WechatOAuthSection: true,
        transition: false
      }
    }
  })
  mounted.push(wrapper)
  return wrapper
}

describe('LoginView registration entry', () => {
  beforeEach(() => {
    getPublicSettingsMock.mockReset()
    pushMock.mockReset()
    showSuccessMock.mockReset()
    loginMock.mockReset().mockResolvedValue({})
    isTotp2FARequiredMock.mockReset().mockReturnValue(false)
    localStorage.clear()
    getPublicSettingsMock.mockResolvedValue(publicSettings)
  })

  afterEach(() => {
    mounted.splice(0).forEach(wrapper => wrapper.unmount())
  })

  it('shows the registration entry when registration is enabled', async () => {
    const wrapper = mountLogin()
    await flushPromises()

    expect(wrapper.text()).toContain('auth.signUp')
  })

  it('reveals only the current password and preserves autofill and reset access', async () => {
    getPublicSettingsMock.mockResolvedValueOnce({ ...publicSettings, password_reset_enabled: true })
    const wrapper = mountLogin()
    await flushPromises()
    expect(wrapper.get('#email').attributes('autocomplete')).toBe('email')
    const password = wrapper.get('#password')
    expect(password.attributes('autocomplete')).toBe('current-password')
    const toggle = wrapper.get('button[aria-controls="password"]')
    expect(toggle.attributes('type')).toBe('button')
    await toggle.trigger('click')
    expect(password.attributes('type')).toBe('text')
    expect(toggle.attributes('aria-pressed')).toBe('true')
    expect(wrapper.find('a[to="/forgot-password"]').exists()).toBe(true)
  })

  it('shows email, password and the normal sign-in button together immediately', async () => {
    const wrapper = mountLogin(document.body)
    await flushPromises()

    expect(wrapper.get('#email').isVisible()).toBe(true)
    expect(wrapper.get('#password').isVisible()).toBe(true)
    expect(wrapper.get('#password').attributes('required')).toBeDefined()
    expect(wrapper.find('[data-testid="email-login-continue"]').exists()).toBe(false)
    expect(wrapper.get('button[type="submit"]').text()).toBe('auth.signIn')
    expect(wrapper.get('#password').attributes('autocomplete')).toBe('current-password')
  })

  it('submits both credentials on the first form submission', async () => {
    const wrapper = mountLogin()
    await flushPromises()
    await wrapper.get('#email').setValue('person@example.com')
    await wrapper.get('#password').setValue('fixture-password')
    await wrapper.get('form').trigger('submit')
    await flushPromises()

    expect(loginMock).toHaveBeenCalledOnce()
    expect(loginMock).toHaveBeenCalledWith(expect.objectContaining({
      email: 'person@example.com', password: 'fixture-password'
    }))
    expect(pushMock).toHaveBeenCalledWith('/dashboard')
  })

  it('does not show a success toast after login', async () => {
    const wrapper = mountLogin()
    await flushPromises()
    await wrapper.get('#email').setValue('person@example.com')
    await wrapper.get('#password').setValue('fixture-password')
    await wrapper.get('form').trigger('submit')
    await flushPromises()

    expect(showSuccessMock).not.toHaveBeenCalled()
  })

  it('keeps sign-in disabled until the configured Turnstile challenge is verified', async () => {
    getPublicSettingsMock.mockResolvedValueOnce({
      ...publicSettings, turnstile_enabled: true, turnstile_site_key: 'fixture-site-key'
    })
    const wrapper = mountLogin()
    await flushPromises()
    expect(wrapper.get('button[type="submit"]').attributes('disabled')).toBeDefined()
    wrapper.findComponent({ name: 'TurnstileWidget' }).vm.$emit('verify', 'fixture-proof')
    await flushPromises()
    expect(wrapper.get('button[type="submit"]').attributes('disabled')).toBeUndefined()
  })

  it('retains the second-factor step after the first credential submission', async () => {
    loginMock.mockResolvedValueOnce({ temp_token: 'fixture-temp', user_email_masked: 'p***@example.com' })
    isTotp2FARequiredMock.mockReturnValueOnce(true)
    const wrapper = mountLogin()
    await flushPromises()
    await wrapper.get('#email').setValue('person@example.com')
    await wrapper.get('#password').setValue('fixture-password')
    await wrapper.get('form').trigger('submit')
    await flushPromises()

    expect(loginMock).toHaveBeenCalledOnce()
    expect(wrapper.findComponent({ name: 'TotpLoginModal' }).exists()).toBe(true)
    expect(pushMock).not.toHaveBeenCalled()
  })

  it('prevents duplicate credential submissions while sign-in is pending', async () => {
    let resolveLogin!: (value: object) => void
    loginMock.mockReturnValueOnce(new Promise(resolve => { resolveLogin = resolve }))
    const wrapper = mountLogin()
    await flushPromises()
    await wrapper.get('#email').setValue('person@example.com')
    await wrapper.get('#password').setValue('fixture-password')
    await wrapper.get('form').trigger('submit')
    await flushPromises()
    await wrapper.get('form').trigger('submit')
    await flushPromises()

    expect(loginMock).toHaveBeenCalledOnce()
    expect(wrapper.get('button[type="submit"]').attributes('disabled')).toBeDefined()
    resolveLogin({})
    await flushPromises()
  })

  it('hides the registration entry when registration is disabled', async () => {
    getPublicSettingsMock.mockResolvedValueOnce({
      ...publicSettings,
      registration_enabled: false
    })

    const wrapper = mountLogin()
    await flushPromises()

    expect(wrapper.text()).not.toContain('auth.signUp')
  })
})
