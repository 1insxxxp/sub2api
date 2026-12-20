import { flushPromises, mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import ForgotPasswordView from '../ForgotPasswordView.vue'
import ResetPasswordView from '../ResetPasswordView.vue'

const { query, resetPassword, forgotPassword } = vi.hoisted(() => ({
  query: { email: 'fixture@example.invalid', token: 'fixture-reset-token' },
  resetPassword: vi.fn(), forgotPassword: vi.fn(),
}))
vi.mock('vue-router', () => ({ useRoute: () => ({ query }) }))
vi.mock('vue-i18n', async () => ({
  ...await vi.importActual<typeof import('vue-i18n')>('vue-i18n'), useI18n: () => ({ t: (key: string) => key }),
}))
vi.mock('@/api/auth', () => ({ getPublicSettings: vi.fn().mockResolvedValue({}), resetPassword, forgotPassword }))

const global = { stubs: { AuthLayout: { template: '<div><slot /><slot name="footer" /></div>' }, RouterLink: { template: '<a><slot /></a>' } } }

describe('recovery forms', () => {
  beforeEach(() => {
    resetPassword.mockReset().mockResolvedValue({})
    forgotPassword.mockReset().mockResolvedValue({})
    query.email = 'fixture@example.invalid'
    query.token = 'fixture-reset-token'
  })

  it('associates forgot-password errors with the email input and preserves its value after failure', async () => {
    const wrapper = mount(ForgotPasswordView, { global })
    await flushPromises()
    await wrapper.get('form').trigger('submit')
    expect(wrapper.get('#email').attributes('aria-invalid')).toBe('true')
    expect(wrapper.get('#email-message').text()).toBe('auth.emailRequired')
    await wrapper.get('#email').setValue('fixture@example.invalid')
    forgotPassword.mockRejectedValueOnce({ response: { data: { detail: 'fixture service unavailable' } } })
    await wrapper.get('form').trigger('submit')
    await flushPromises()
    expect(wrapper.get('.p-alert[role="alert"]').text()).toContain('fixture service unavailable')
    expect(wrapper.get('#email').element).toHaveProperty('value', 'fixture@example.invalid')
    expect(wrapper.get('button[type="submit"]').attributes('disabled')).toBeUndefined()
    wrapper.unmount()
  })

  it('keeps reset fields labeled, validates matching passwords and sends the original reset parameters', async () => {
    const wrapper = mount(ResetPasswordView, { global })
    await flushPromises()
    await wrapper.get('#password').setValue('fixture-password')
    await wrapper.get('#confirmPassword').setValue('different')
    await wrapper.get('form').trigger('submit')
    expect(wrapper.get('#confirmPassword-message').text()).toContain('auth.passwordsDoNotMatch')
    expect(resetPassword).not.toHaveBeenCalled()
    await wrapper.get('button[aria-controls="password"]').trigger('click')
    expect(wrapper.get('#password').attributes('type')).toBe('text')
    expect(wrapper.get('button[aria-controls="password"]').attributes('aria-pressed')).toBe('true')
    await wrapper.get('#confirmPassword').setValue('fixture-password')
    await wrapper.get('form').trigger('submit')
    await flushPromises()
    expect(resetPassword).toHaveBeenCalledWith({ email: query.email, token: query.token, new_password: 'fixture-password' })
    expect(wrapper.find('form').exists()).toBe(false)
    expect(wrapper.text()).toContain('auth.passwordResetSuccess')
    wrapper.unmount()
  })

  it('offers a new link and does not expose the form for missing reset parameters', async () => {
    query.token = ''
    const wrapper = mount(ResetPasswordView, { global })
    await flushPromises()
    expect(wrapper.find('form').exists()).toBe(false)
    expect(wrapper.text()).toContain('auth.requestNewResetLink')
    expect(resetPassword).not.toHaveBeenCalled()
    wrapper.unmount()
  })
})
