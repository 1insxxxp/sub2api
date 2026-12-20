import { mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import HomeView from '../HomeView.vue'

const { app, auth, copy } = vi.hoisted(() => ({
  app: {
    cachedPublicSettings: {} as Record<string, unknown>,
    siteName: 'Passion API', effectiveSiteLogo: '', publicSettingsLoaded: false,
    fetchPublicSettings: vi.fn(), setTheme: vi.fn()
  },
  auth: { isAuthenticated: false, isAdmin: false, checkAuth: vi.fn() },
  copy: vi.fn()
}))
vi.mock('@/stores', () => ({ useAppStore: () => app, useAuthStore: () => auth }))
vi.mock('@/stores/app', () => ({ useAppStore: () => app }))
vi.mock('@/composables/useClipboard', () => ({ useClipboard: () => ({ copyToClipboard: copy }) }))
vi.mock('vue-i18n', async importOriginal => ({
  ...await importOriginal<typeof import('vue-i18n')>(),
  useI18n: () => ({ t: (key: string) => key, locale: { value: 'en' } })
}))

function render(settings = {}) {
  app.cachedPublicSettings = settings
  return mount(HomeView, { global: { stubs: {
    RouterLink: { props: ['to'], template: '<a :href="to"><slot /></a>' },
    HomeAtmosphere: true,
    WechatServiceButton: { template: '<div id="wechat" />' }
  } } })
}

describe('Public home', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    auth.isAuthenticated = false
    auth.isAdmin = false
    app.effectiveSiteLogo = ''
  })

  it('keeps the configured identity, documentation, theme action and signed-out support', async () => {
    app.effectiveSiteLogo = '/mark.png'
    const page = render({ site_name: 'Custom', site_subtitle: 'Gateway', doc_url: 'https://docs.example.org', registration_enabled: true })
    expect(page.get('h1').text()).toBe('Custom')
    expect(page.get('.subtitle').text()).toBe('Gateway')
    expect(page.get('.brand img').attributes('src')).toBe('/mark.png')
    await page.get('.brand img').trigger('error')
    expect(page.get('.brand img').attributes('src')).toBe('/logo-passion-api-mark.png')
    expect(page.get('.cta a[target="_blank"]').attributes('href')).toBe('https://docs.example.org/')
    expect(page.get('.primary').attributes('href')).toBe('/login')
    expect(page.find('a[href="/register"]').exists()).toBe(true)
    expect(page.find('#wechat').exists()).toBe(true)
    expect(app.fetchPublicSettings).toHaveBeenCalledOnce()
    await page.get('[aria-label="home.switchToDark"]').trigger('click')
    expect(app.setTheme).toHaveBeenCalledWith(true)
  })

  it('hides unavailable signup and unsafe documentation links', () => {
    const page = render({ registration_enabled: false, doc_url: 'javascript:noop()' })
    expect(page.find('a[href="/register"]').exists()).toBe(false)
    expect(page.find('a[target="_blank"]').exists()).toBe(false)
    expect(page.get('.brand img').attributes('src')).toBe('/logo-passion-api-mark.png')
  })

  it.each([true, false])('keeps the signed-in destination and avoids duplicate support controls, admin=%s', isAdmin => {
    auth.isAuthenticated = true
    auth.isAdmin = isAdmin
    const page = render({ registration_enabled: true })
    expect(page.get('.primary').attributes('href')).toBe(isAdmin ? '/admin/dashboard' : '/dashboard')
    expect(page.find('a[href="/register"]').exists()).toBe(false)
    expect(page.find('#wechat').exists()).toBe(false)
  })

  it('uses labeled local samples and lets visitors compare metrics', async () => {
    const page = render()
    expect(page.get('#preview .p-badge').text()).toBe('home.entry.demo')
    const before = page.get('#preview strong').text()
    await page.get('#preview input[value="cost"]').setValue()
    expect(page.get('#preview strong').text()).not.toBe(before)
    expect(page.get('#preview strong').text()).toMatch(/^\$\d+\.\d{2}$/)
    expect(page.findAll('#preview li')).toHaveLength(14)
  })

  it.each(['', '/api', '/v1/'])('normalizes %s and copies the selected sample', async suffix => {
    const page = render({ api_base_url: `https://gateway.example.org${suffix}` })
    expect(page.get('pre').text()).toContain('https://gateway.example.org/v1/chat/completions')
    await page.get('#examples input[value="Python"]').setValue()
    expect(page.get('pre').text()).toContain('OpenAI(base_url="https://gateway.example.org/v1")')
    await page.get('[aria-label="home.entry.copyCode"]').trigger('click')
    expect(copy).toHaveBeenCalledWith(page.get('pre').text())
  })
})
