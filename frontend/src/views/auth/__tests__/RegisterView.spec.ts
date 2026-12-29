import { flushPromises, mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import RegisterView from '@/views/auth/RegisterView.vue'

const {
  getPublicSettingsMock,
  getAffiliateReferralStatusMock,
  resolveAffiliateReferralMock,
  registerMock,
  sendVerifyCodeMock,
  routeQuery,
  showErrorMock,
  pushMock,
  verifyActionMock,
  appStoreMock
} = vi.hoisted(() => ({
  getPublicSettingsMock: vi.fn(),
  getAffiliateReferralStatusMock: vi.fn(),
  resolveAffiliateReferralMock: vi.fn(),
  registerMock: vi.fn(),
  sendVerifyCodeMock: vi.fn(),
  routeQuery: {} as Record<string, string | undefined>,
  showErrorMock: vi.fn(),
  pushMock: vi.fn(),
  verifyActionMock: vi.fn(),
  appStoreMock: {
    cachedPublicSettings: null as { promo_code_enabled?: boolean } | null,
    showError: (...args: unknown[]) => showErrorMock(...args),
    showSuccess: vi.fn(),
    showWarning: vi.fn()
  }
}))

const publicSettings = {
  registration_enabled: true,
  email_verify_enabled: false,
  promo_code_enabled: false,
  invitation_code_enabled: false,
  affiliate_enabled: true,
  turnstile_enabled: true,
  turnstile_site_key: 'site-key',
  site_name: 'Sub2API',
  registration_email_suffix_whitelist: [],
  registration_qq_numeric_only: false,
  linuxdo_oauth_enabled: false,
  wechat_oauth_enabled: false,
  oidc_oauth_enabled: false,
  github_oauth_enabled: false,
  google_oauth_enabled: false
}

vi.mock('vue-router', () => ({
  useRouter: () => ({ push: pushMock }),
  useRoute: () => ({ query: routeQuery })
}))

vi.mock('vue-i18n', () => ({
  createI18n: () => ({
    global: {
      t: (key: string) => key
    }
  }),
  useI18n: () => ({
    t: (key: string) =>
      key === 'auth.emailDomainRegistrationLimit'
        ? '该邮箱域名无法注册新账户。请使用主流邮箱注册；如需使用企业邮箱，请联系客服添加域名白名单。'
        : key,
    locale: { value: 'en' }
  })
}))

vi.mock('@/stores', () => ({
  useAuthStore: () => ({ register: (...args: unknown[]) => registerMock(...args) }),
  useAppStore: () => appStoreMock
}))

vi.mock('@/api/auth', async () => {
  const actual = await vi.importActual<typeof import('@/api/auth')>('@/api/auth')
  return {
    ...actual,
    sendVerifyCode: (...args: unknown[]) => sendVerifyCodeMock(...args),
    getPublicSettings: (...args: unknown[]) => getPublicSettingsMock(...args),
    getAffiliateReferralStatus: (...args: unknown[]) => getAffiliateReferralStatusMock(...args),
    resolveAffiliateReferral: (...args: unknown[]) => resolveAffiliateReferralMock(...args)
  }
})

function mountRegister(attachTo?: HTMLElement) {
  return mount(RegisterView, {
    attachTo,
    global: {
      stubs: {
        AuthLayout: { template: '<div><slot /><slot name="footer" /></div>' },
        Icon: true,
        TurnstileWidget: {
          template: '<div data-testid="turnstile-widget" />',
          methods: { verifyAction: verifyActionMock, reset: vi.fn() }
        },
        LoginAgreementPrompt: true,
        EmailOAuthButtons: true,
        LinuxDoOAuthSection: true,
        WechatOAuthSection: true,
        OidcOAuthSection: true,
        RouterLink: true,
        transition: false
      }
    }
  })
}

describe('RegisterView invitation layout', () => {
  beforeEach(() => {
    getPublicSettingsMock.mockReset()
    getAffiliateReferralStatusMock.mockReset()
    resolveAffiliateReferralMock.mockReset()
    registerMock.mockReset()
    sendVerifyCodeMock.mockReset()
    sendVerifyCodeMock.mockResolvedValue({ countdown: 60 })
    showErrorMock.mockReset()
    pushMock.mockReset()
    verifyActionMock.mockReset()
    appStoreMock.cachedPublicSettings = null
    verifyActionMock.mockResolvedValue({ token: 'ticket', randstr: 'randstr' })
    delete routeQuery.aff
    delete routeQuery.aff_code
    localStorage.clear()
    sessionStorage.clear()
    getPublicSettingsMock.mockResolvedValue(publicSettings)
    getAffiliateReferralStatusMock.mockResolvedValue({ locked: false })
    resolveAffiliateReferralMock.mockResolvedValue({ valid: true, locked: true })
    registerMock.mockResolvedValue({})
  })

  it('reveals a newly required captcha without clearing the registration form', async () => {
    getPublicSettingsMock.mockResolvedValueOnce({ ...publicSettings, turnstile_enabled: false })
    registerMock.mockRejectedValueOnce({ reason: 'REGISTRATION_CAPTCHA_REQUIRED', message: 'verification required' })
    const wrapper = mountRegister()
    await flushPromises()
    await wrapper.get('#email').setValue('risk@example.com')
    await wrapper.get('#password').setValue('secret-123')
    await wrapper.get('#confirmPassword').setValue('secret-123')
    await wrapper.get('form').trigger('submit.prevent')
    await flushPromises()
    expect(wrapper.get('[data-testid="turnstile-widget"]').exists()).toBe(true)
    expect((wrapper.get('#email').element as HTMLInputElement).value).toBe('risk@example.com')
    expect((wrapper.get('#password').element as HTMLInputElement).value).toBe('secret-123')
    expect(registerMock).toHaveBeenCalledTimes(1)
  })

  it('shows sign-in methods first and opens the email form on request', async () => {
    getPublicSettingsMock.mockResolvedValueOnce({ ...publicSettings, google_oauth_enabled: true })
    const wrapper = mountRegister(document.body)
    await flushPromises()

    expect(wrapper.get('#email').isVisible()).toBe(false)
    expect(wrapper.get('[data-testid="register-email-continue"]').isVisible()).toBe(true)
    await wrapper.get('[data-testid="register-email-continue"]').trigger('click')
    await flushPromises()
    expect(wrapper.get('#email').isVisible()).toBe(true)
    expect(document.activeElement).toBe(wrapper.get('#email').element)
    await wrapper.get('#email').setValue('draft@example.com')
    await wrapper.get('[data-testid="register-email-back"]').trigger('click')
    expect(wrapper.get('#email').isVisible()).toBe(false)
    await wrapper.get('[data-testid="register-email-continue"]').trigger('click')
    expect((wrapper.get('#email').element as HTMLInputElement).value).toBe('draft@example.com')
    wrapper.unmount()
  })

  it('opens email registration directly when it is the only method', async () => {
    const wrapper = mountRegister()
    await flushPromises()
    expect(wrapper.get('#email').isVisible()).toBe(true)
    expect(wrapper.find('[data-testid="register-email-continue"]').exists()).toBe(false)
  })

  it('shows the localized duplicate IP and browser reason', async () => {
    getPublicSettingsMock.mockResolvedValueOnce({ ...publicSettings, turnstile_enabled: false })
    registerMock.mockRejectedValueOnce({ reason: 'REGISTRATION_NOT_ALLOWED', message: 'source already used' })
    const wrapper = mountRegister()
    await flushPromises()
    await wrapper.get('#email').setValue('risk@example.com')
    await wrapper.get('#password').setValue('secret-123')
    await wrapper.get('#confirmPassword').setValue('secret-123')
    await wrapper.get('form').trigger('submit.prevent')
    await flushPromises()
    expect(wrapper.get('[role="alert"]').text()).toContain('auth.errors.REGISTRATION_NOT_ALLOWED')
    expect(showErrorMock).not.toHaveBeenCalled()
    wrapper.unmount()
  })

  it('does not flash the promo-code field before disabled settings finish loading', async () => {
    let resolveSettings!: (settings: typeof publicSettings) => void
    getPublicSettingsMock.mockReturnValueOnce(
      new Promise<typeof publicSettings>((resolve) => {
        resolveSettings = resolve
      })
    )

    const wrapper = mountRegister()

    expect(wrapper.find('#promo_code').exists()).toBe(false)

    resolveSettings(publicSettings)
    await flushPromises()

    expect(wrapper.find('#promo_code').exists()).toBe(false)
  })

  it('uses injected public settings to show an enabled promo-code field on first render', () => {
    appStoreMock.cachedPublicSettings = { promo_code_enabled: true }
    getPublicSettingsMock.mockReturnValueOnce(new Promise(() => {}))

    const wrapper = mountRegister()

    expect(wrapper.find('#promo_code').exists()).toBe(true)
  })

  it.each([
    ['', 'auth.confirmPasswordRequired'],
    ['different-password', 'auth.passwordsDoNotMatch']
  ])('blocks invalid confirmation %j before captcha and allows correction', async (confirmation, error) => {
    getPublicSettingsMock.mockResolvedValueOnce({
      ...publicSettings,
      turnstile_enabled: false,
      tencent_captcha_enabled: true,
      tencent_captcha_app_id: 'app-id'
    })
    const wrapper = mountRegister()
    await flushPromises()
    await wrapper.get('#email').setValue('user@example.com')
    await wrapper.get('#password').setValue('secret-123')
    await wrapper.get('#confirmPassword').setValue(confirmation)
    await wrapper.get('form').trigger('submit.prevent')
    await flushPromises()

    expect(showErrorMock).not.toHaveBeenCalled()
    expect(wrapper.get('#confirmPassword').attributes('aria-invalid')).toBe('true')
    expect(wrapper.get('#confirmPassword').attributes('aria-describedby')).toBe('confirmPassword-message')
    expect(wrapper.get('#confirmPassword-message').attributes('role')).toBe('alert')
    expect(wrapper.get('#confirmPassword-message').text()).toBe(error)
    expect(registerMock).not.toHaveBeenCalled()
    expect(verifyActionMock).not.toHaveBeenCalled()
    expect(pushMock).not.toHaveBeenCalled()
    expect(sessionStorage.getItem('register_data')).toBeNull()

    await wrapper.get('#confirmPassword').setValue('secret-123')
    await wrapper.get('form').trigger('submit.prevent')
    await flushPromises()

    expect(wrapper.get('#confirmPassword').attributes('aria-invalid')).toBe('false')
    expect(wrapper.find('#confirmPassword-message').exists()).toBe(false)
    expect(verifyActionMock).toHaveBeenCalledOnce()
    expect(registerMock).toHaveBeenCalledWith({
      email: 'user@example.com',
      password: 'secret-123',
      turnstile_token: undefined,
      tencent_captcha_ticket: 'ticket',
      tencent_captcha_randstr: 'randstr',
      promo_code: undefined,
      invitation_code: undefined
    })
    expect(pushMock).toHaveBeenCalledWith('/dashboard')
  })

  it('requires matching confirmation before storing registration fields and referral lock state', async () => {
    getPublicSettingsMock.mockResolvedValueOnce({
      ...publicSettings,
      turnstile_enabled: false,
      email_verify_enabled: true
    })
    const wrapper = mountRegister()
    await flushPromises()
    await wrapper.get('#email').setValue('user@example.com')
    await wrapper.get('#password').setValue('secret-123')
    await wrapper.get('#confirmPassword').setValue('different-password')
    await wrapper.get('form').trigger('submit.prevent')
    await flushPromises()

    expect(sessionStorage.getItem('register_data')).toBeNull()
    expect(pushMock).not.toHaveBeenCalled()

    await wrapper.get('#confirmPassword').setValue('secret-123')
    await wrapper.get('form').trigger('submit.prevent')
    await flushPromises()

    expect(JSON.parse(sessionStorage.getItem('register_data')!)).toEqual({
      email: 'user@example.com',
      password: 'secret-123',
      affiliate_referral_locked: false,
      verification_code_expires_at: expect.any(Number)
    })
    expect(pushMock).toHaveBeenCalledWith('/email-verify')
    expect(registerMock).not.toHaveBeenCalled()
  })

  it('hides a validated affiliate link and never submits or stores its raw code', async () => {
    routeQuery.aff = 'AFF123'
    localStorage.setItem('affiliate_referral_code', JSON.stringify({ code: 'OLD', expiresAt: Date.now() + 60_000 }))
    sessionStorage.setItem('oauth_aff_code', 'OLD')
    getPublicSettingsMock.mockResolvedValueOnce({ ...publicSettings, turnstile_enabled: false })

    const wrapper = mountRegister()
    await flushPromises()

    expect(resolveAffiliateReferralMock).toHaveBeenCalledWith('AFF123')
    expect(wrapper.find('[data-testid="affiliate-invitation-field"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="affiliate-referral-locked"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="affiliate-referral-resolving"]').exists()).toBe(false)
    expect(wrapper.text()).not.toContain('auth.affiliateReferralLocked')
    expect(wrapper.text()).not.toContain('auth.affiliateReferralResolving')
    expect(localStorage.getItem('affiliate_referral_code')).toBeNull()
    expect(sessionStorage.getItem('oauth_aff_code')).toBeNull()

    await wrapper.get('#email').setValue('locked@example.com')
    await wrapper.get('#password').setValue('secret-123')
    await wrapper.get('#confirmPassword').setValue('secret-123')
    await wrapper.get('form').trigger('submit.prevent')
    await flushPromises()

    expect(registerMock).toHaveBeenCalledWith(
      expect.not.objectContaining({ aff_code: expect.anything() })
    )
  })

  it('hands only the lock state to email verification', async () => {
    routeQuery.aff = 'AFF123'
    getPublicSettingsMock.mockResolvedValueOnce({
      ...publicSettings,
      email_verify_enabled: true,
      turnstile_enabled: false
    })

    const wrapper = mountRegister()
    await flushPromises()
    await wrapper.get('#email').setValue('verify@example.com')
    await wrapper.get('#password').setValue('secret-123')
    await wrapper.get('#confirmPassword').setValue('secret-123')
    await wrapper.get('form').trigger('submit.prevent')
    await flushPromises()

    expect(JSON.parse(sessionStorage.getItem('register_data') || '{}')).toEqual(
      expect.objectContaining({
        email: 'verify@example.com',
        affiliate_referral_locked: true
      })
    )
    expect(sessionStorage.getItem('register_data')).not.toContain('AFF123')
  })

  it('lets the last valid affiliate link replace the previous server lock', async () => {
    routeQuery.aff = 'FIRST123'
    const first = mountRegister()
    await flushPromises()
    first.unmount()

    routeQuery.aff = 'LATEST456'
    const latest = mountRegister()
    await flushPromises()

    expect(resolveAffiliateReferralMock).toHaveBeenNthCalledWith(1, 'FIRST123')
    expect(resolveAffiliateReferralMock).toHaveBeenNthCalledWith(2, 'LATEST456')
    expect(latest.find('[data-testid="affiliate-invitation-field"]').exists()).toBe(false)
  })

  it('keeps manual entry available when a link is invalid and no lock exists', async () => {
    routeQuery.aff_code = 'INVALID'
    resolveAffiliateReferralMock.mockRejectedValueOnce({ status: 400 })

    const wrapper = mountRegister()
    await flushPromises()

    expect(getAffiliateReferralStatusMock).toHaveBeenCalledTimes(1)
    expect(wrapper.get('[data-testid="affiliate-invitation-field"]').exists()).toBe(true)
    expect(wrapper.get('[data-testid="affiliate-referral-error"]').text()).toContain(
      'auth.affiliateReferralInvalid'
    )
  })

  it('does not let an invalid link replace an existing valid lock', async () => {
    routeQuery.aff = 'INVALID'
    resolveAffiliateReferralMock.mockRejectedValueOnce({ status: 400 })
    getAffiliateReferralStatusMock.mockResolvedValueOnce({ locked: true })

    const wrapper = mountRegister()
    await flushPromises()

    expect(wrapper.find('[data-testid="affiliate-invitation-field"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="affiliate-referral-locked"]').exists()).toBe(false)
    expect(wrapper.text()).not.toContain('auth.affiliateReferralLocked')
    expect(wrapper.find('[data-testid="affiliate-referral-error"]').exists()).toBe(false)
  })

  it('queries status on refresh and keeps an existing browser lock hidden', async () => {
    getAffiliateReferralStatusMock.mockResolvedValueOnce({ locked: true })

    const wrapper = mountRegister()
    await flushPromises()

    expect(resolveAffiliateReferralMock).not.toHaveBeenCalled()
    expect(getAffiliateReferralStatusMock).toHaveBeenCalledTimes(1)
    expect(wrapper.find('#affiliate_code').exists()).toBe(false)
  })

  it('preserves direct manual affiliate registration when no lock exists', async () => {
    getPublicSettingsMock.mockResolvedValueOnce({ ...publicSettings, turnstile_enabled: false })
    const wrapper = mountRegister()
    await flushPromises()

    await wrapper.get('#affiliate_code').setValue('MANUAL12')
    await wrapper.get('#email').setValue('manual@example.com')
    await wrapper.get('#password').setValue('secret-123')
    await wrapper.get('#confirmPassword').setValue('secret-123')
    await wrapper.get('form').trigger('submit.prevent')
    await flushPromises()

    expect(registerMock).toHaveBeenCalledWith(
      expect.objectContaining({ aff_code: 'MANUAL12' })
    )
  })

  it.each([404, 405])('falls back to the editable legacy flow on resolver %s', async (status) => {
    routeQuery.aff = 'LEGACY12'
    resolveAffiliateReferralMock.mockRejectedValueOnce({ status })
    getPublicSettingsMock.mockResolvedValueOnce({ ...publicSettings, turnstile_enabled: false })

    const wrapper = mountRegister()
    await flushPromises()

    expect((wrapper.get('#affiliate_code').element as HTMLInputElement).value).toBe('LEGACY12')
    expect(localStorage.getItem('affiliate_referral_code')).toContain('LEGACY12')
  })

  it('does not flash an editable field while lock status is resolving', async () => {
    let resolveStatus: ((value: { locked: boolean }) => void) | undefined
    getAffiliateReferralStatusMock.mockReturnValueOnce(
      new Promise((resolve) => {
        resolveStatus = resolve
      })
    )

    const wrapper = mountRegister()
    await flushPromises()

    expect(wrapper.find('#affiliate_code').exists()).toBe(false)
    expect(wrapper.find('[data-testid="affiliate-referral-resolving"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="affiliate-referral-locked"]').exists()).toBe(false)
    expect(wrapper.text()).not.toContain('auth.affiliateReferralResolving')
    expect(wrapper.text()).not.toContain('auth.affiliateReferralLocked')

    resolveStatus?.({ locked: false })
    await flushPromises()
    expect(wrapper.get('#affiliate_code').exists()).toBe(true)
  })

  it('keeps the optional affiliate invitation field before Turnstile', async () => {
    const wrapper = mountRegister()
    await flushPromises()

    const invitationField = wrapper.get('[data-testid="affiliate-invitation-field"]')
    const turnstile = wrapper.get('[data-testid="registration-turnstile"]')

    expect(invitationField.get('input').attributes('id')).toBe('affiliate_code')
    expect(invitationField.text()).toContain('common.optional')
    expect(
      invitationField.element.compareDocumentPosition(turnstile.element) &
        Node.DOCUMENT_POSITION_FOLLOWING
    ).toBeTruthy()
  })

  it('uses the mandatory invitation field without duplicating the affiliate field', async () => {
    getPublicSettingsMock.mockResolvedValueOnce({
      ...publicSettings,
      invitation_code_enabled: true
    })

    const wrapper = mountRegister()
    await flushPromises()

    expect(wrapper.find('[data-testid="affiliate-invitation-field"]').exists()).toBe(false)
    expect(wrapper.get('#invitation_code').exists()).toBe(true)
  })

  it('submits a non-whitelist email domain so the backend can enforce its registration quota', async () => {
    getPublicSettingsMock.mockResolvedValueOnce({
      ...publicSettings,
      turnstile_enabled: false,
      registration_email_suffix_whitelist: ['allowed.com'],
      registration_email_domain_quota_enabled: true
    })

    const wrapper = mountRegister()
    await flushPromises()
    await wrapper.get('#email').setValue('first@custom.example')
    await wrapper.get('#password').setValue('secret-123')
    await wrapper.get('#confirmPassword').setValue('secret-123')
    await wrapper.get('form').trigger('submit.prevent')
    await flushPromises()

    expect(registerMock).toHaveBeenCalledWith(
      expect.objectContaining({ email: 'first@custom.example' })
    )
    expect(showErrorMock).not.toHaveBeenCalled()
  })

  it('shows the localized registration domain quota message returned by the backend', async () => {
    getPublicSettingsMock.mockResolvedValueOnce({
      ...publicSettings,
      turnstile_enabled: false,
      registration_email_suffix_whitelist: ['allowed.com'],
      registration_email_domain_quota_enabled: true
    })
    registerMock.mockRejectedValueOnce({
      reason: 'EMAIL_DOMAIN_REGISTRATION_LIMIT',
      message: 'raw backend message'
    })

    const wrapper = mountRegister()
    await flushPromises()
    await wrapper.get('#email').setValue('second@custom.example')
    await wrapper.get('#password').setValue('secret-123')
    await wrapper.get('#confirmPassword').setValue('secret-123')
    await wrapper.get('form').trigger('submit.prevent')
    await flushPromises()

    expect(wrapper.get('[role="alert"]').text()).toContain('该邮箱域名无法注册新账户。')
    expect(showErrorMock).not.toHaveBeenCalled()
  })

  // 域名限量注册开关默认关闭：恢复 PR5423 之前的客户端白名单预检，非白名单域名不发起注册请求。
  it('rejects a non-whitelist email domain locally when the domain quota switch is disabled', async () => {
    getPublicSettingsMock.mockResolvedValueOnce({
      ...publicSettings,
      turnstile_enabled: false,
      registration_email_suffix_whitelist: ['allowed.com']
    })

    const wrapper = mountRegister()
    await flushPromises()
    await wrapper.get('#email').setValue('first@custom.example')
    await wrapper.get('#password').setValue('secret-123')
    await wrapper.get('#confirmPassword').setValue('secret-123')
    await wrapper.get('form').trigger('submit.prevent')
    await flushPromises()

    expect(registerMock).not.toHaveBeenCalled()
    expect(showErrorMock).not.toHaveBeenCalled()
    expect(wrapper.get('#email').attributes('aria-invalid')).toBe('true')
    expect(wrapper.get('#email-message').text()).toContain('auth.emailSuffixNotAllowed')
  })

  it('still submits whitelisted email domains when the domain quota switch is disabled', async () => {
    getPublicSettingsMock.mockResolvedValueOnce({
      ...publicSettings,
      turnstile_enabled: false,
      registration_email_suffix_whitelist: ['allowed.com']
    })

    const wrapper = mountRegister()
    await flushPromises()
    await wrapper.get('#email').setValue('user@allowed.com')
    await wrapper.get('#password').setValue('secret-123')
    await wrapper.get('#confirmPassword').setValue('secret-123')
    await wrapper.get('form').trigger('submit.prevent')
    await flushPromises()

    expect(registerMock).toHaveBeenCalledWith(
      expect.objectContaining({ email: 'user@allowed.com' })
    )
    expect(showErrorMock).not.toHaveBeenCalled()
  })

  it.each([
    'alias@qq.com', '123abc@QQ.COM', '123+tag@qq.com', '１２３@qq.com'
  ])('blocks non-numeric QQ address %s before sending mail or navigating', async (email) => {
    getPublicSettingsMock.mockResolvedValueOnce({
      ...publicSettings,
      turnstile_enabled: false,
      email_verify_enabled: true,
      registration_qq_numeric_only: true
    })

    const wrapper = mountRegister()
    await flushPromises()
    await wrapper.get('#email').setValue(email)
    await wrapper.get('#password').setValue('secret-123')
    await wrapper.get('#confirmPassword').setValue('secret-123')
    await wrapper.get('form').trigger('submit.prevent')
    await flushPromises()

    expect(wrapper.get('#email').attributes('aria-invalid')).toBe('true')
    expect(wrapper.get('#email-message').text()).toBe('auth.qqEmailNumericRequired')
    expect(showErrorMock).not.toHaveBeenCalled()
    expect(pushMock).not.toHaveBeenCalled()
    expect(registerMock).not.toHaveBeenCalled()
    expect(sendVerifyCodeMock).not.toHaveBeenCalled()
    expect(verifyActionMock).not.toHaveBeenCalled()
    expect(sessionStorage.getItem('register_data')).toBeNull()
  })

  it.each([
    ['EMAIL_EXISTS', 'auth.emailAlreadyRegistered'],
    ['QQ_EMAIL_NUMERIC_REQUIRED', 'auth.qqEmailNumericRequired']
  ])('blocks %s on continue even when public settings are stale', async (reason, message) => {
    getPublicSettingsMock.mockResolvedValueOnce({
      ...publicSettings, turnstile_enabled: false, email_verify_enabled: true
    })
    sendVerifyCodeMock.mockRejectedValueOnce({ reason, message: 'upstream English message' })
    const wrapper = mountRegister()
    await flushPromises()
    await wrapper.get('#email').setValue('123456789@qq.com')
    await wrapper.get('#password').setValue('secret-123')
    await wrapper.get('#confirmPassword').setValue('secret-123')
    await wrapper.get('form').trigger('submit.prevent')
    await flushPromises()
    expect(sendVerifyCodeMock).toHaveBeenCalledOnce()
    expect(wrapper.get('[role="alert"]').text()).toContain(message)
    expect(showErrorMock).not.toHaveBeenCalled()
    expect(pushMock).not.toHaveBeenCalled()
    expect(registerMock).not.toHaveBeenCalled()
    expect(sessionStorage.getItem('register_data')).toBeNull()
    wrapper.unmount()
  })

  it('waits for the verification request before continuing and does not store a used captcha proof', async () => {
    getPublicSettingsMock.mockResolvedValueOnce({
      ...publicSettings, turnstile_enabled: false, email_verify_enabled: true,
      tencent_captcha_enabled: true, tencent_captcha_app_id: 'app-id'
    })
    let resolveSend!: (response: { countdown: number }) => void
    sendVerifyCodeMock.mockReturnValueOnce(new Promise((resolve) => { resolveSend = resolve }))
    const wrapper = mountRegister()
    await flushPromises()
    await wrapper.get('#email').setValue('123456789@qq.com')
    await wrapper.get('#password').setValue('secret-123')
    await wrapper.get('#confirmPassword').setValue('secret-123')
    await wrapper.get('form').trigger('submit.prevent')
    await flushPromises()
    expect(sendVerifyCodeMock).toHaveBeenCalledWith(expect.objectContaining({
      email: '123456789@qq.com', tencent_captcha_ticket: 'ticket', tencent_captcha_randstr: 'randstr'
    }))
    expect(pushMock).not.toHaveBeenCalled()
    expect(sessionStorage.getItem('register_data')).toBeNull()
    resolveSend({ countdown: 60 })
    await flushPromises()
    expect(pushMock).toHaveBeenCalledWith('/email-verify')
    const draft = JSON.parse(sessionStorage.getItem('register_data')!)
    expect(draft.verification_code_expires_at).toBeGreaterThan(Date.now())
    expect(draft).not.toHaveProperty('turnstile_token')
    expect(draft).not.toHaveProperty('tencent_captcha_ticket')
    expect(draft).not.toHaveProperty('tencent_captcha_randstr')
    wrapper.unmount()
  })

  it('allows numeric QQ addresses to continue to email verification', async () => {
    getPublicSettingsMock.mockResolvedValueOnce({
      ...publicSettings,
      turnstile_enabled: false,
      email_verify_enabled: true,
      registration_qq_numeric_only: true
    })

    const wrapper = mountRegister()
    await flushPromises()
    await wrapper.get('#email').setValue('123456789@qq.com')
    await wrapper.get('#password').setValue('secret-123')
    await wrapper.get('#confirmPassword').setValue('secret-123')
    await wrapper.get('form').trigger('submit.prevent')
    await flushPromises()

    expect(pushMock).toHaveBeenCalledWith('/email-verify')
    expect(showErrorMock).not.toHaveBeenCalled()
  })
})
