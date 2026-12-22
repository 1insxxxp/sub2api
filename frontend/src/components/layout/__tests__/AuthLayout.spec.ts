import { mount } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'
import AuthLayout from '@/components/layout/AuthLayout.vue'

vi.mock('vue-i18n', async (importOriginal) => ({
  ...await importOriginal<typeof import('vue-i18n')>(),
  useI18n: () => ({ t: (key: string, args?: { site: string }) => args ? `${key} ${args.site}` : key })
}))
const global = { stubs: {
  PublicPreferences: { template: '<div class="public-preferences" />' },
  RouterLink: { template: '<a><slot /></a>' }
} }

const appStore = {
  siteName: 'PassionAPI',
  siteLogo: '',
  cachedPublicSettings: {
    site_subtitle: 'Unified AI API gateway',
  },
  publicSettingsLoaded: true,
  fetchPublicSettings: vi.fn(),
}

vi.mock('@/stores', () => ({
  useAppStore: () => appStore,
}))

describe('AuthLayout', () => {
  it('accepts one purpose heading and introduction for recovery pages', () => {
    const wrapper = mount(AuthLayout, { global, props: { title: 'Reset password', description: 'Use your registered email.' } })
    expect(wrapper.findAll('h1')).toHaveLength(1)
    expect(wrapper.get('h1').text()).toBe('Reset password')
    expect(wrapper.text()).toContain('Use your registered email.')
    wrapper.unmount()
  })
  it.each(['login', 'register'] as const)('has one branded heading for %s and a home link', appearance => {
    const wrapper = mount(AuthLayout, { global, props: { appearance } })
    expect(wrapper.get('h1').text()).toBe(`home.entry.${appearance === 'register' ? 'registerHeading' : 'login'} PassionAPI`)
    expect(wrapper.get('a').attributes('to')).toBe('/home')
    expect(wrapper.find('.entry-brand .gateway-mark').exists()).toBe(true)
    expect(wrapper.find('.auth-card').exists()).toBe(false)
    wrapper.unmount()
  })

  it.each(['login', 'register'] as const)('keeps theme and language controls in the top-right header for %s', appearance => {
    const wrapper = mount(AuthLayout, { global, props: { appearance }, slots: {
      'header-action': '<a class="entry-switch">Switch entry</a>',
      legal: '<nav>Legal links</nav>'
    } })

    expect(wrapper.get('header .entry-header-actions .public-preferences').exists()).toBe(true)
    expect(wrapper.get('header .entry-header-actions .entry-switch').exists()).toBe(true)
    expect(wrapper.get('.entry-bottom nav').exists()).toBe(true)
    expect(wrapper.find('.entry-bottom .public-preferences').exists()).toBe(false)
    wrapper.unmount()
  })

  it('preserves default content and footer slots for other auth views', () => {
    const wrapper = mount(AuthLayout, {
      global,
      slots: {
        default: '<form data-test="auth-form">Form content</form>',
        footer: '<a href="/login">Footer link</a>',
      },
    })

    expect(wrapper.find('.auth-shell').exists()).toBe(true)
    expect(wrapper.classes()).toContain('passion-ui')
    expect(wrapper.find('[data-test="auth-form"]').exists()).toBe(true)
    expect(wrapper.text()).toContain('Footer link')
    expect(wrapper.text()).toContain('PassionAPI')
  })
})
