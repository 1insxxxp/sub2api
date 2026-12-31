import { mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { nextTick } from 'vue'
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

  it('keeps the configured identity and documentation without a homepage support button', async () => {
    app.effectiveSiteLogo = '/mark.png'
    const page = render({ site_name: 'Custom', site_subtitle: 'Gateway', doc_url: 'https://docs.example.org', registration_enabled: true })
    expect(page.get('h1').text()).toContain('Custom')
    expect(page.get('.subtitle').text()).toBe('Gateway')
    expect(page.get('.brand .gateway-mark').exists()).toBe(true)
    expect(page.get('.cta a[target="_blank"]').attributes('href')).toBe('https://docs.example.org/')
    expect(page.get('.primary').attributes('href')).toBe('/login')
    expect(page.find('a[href="/register"]').exists()).toBe(true)
    expect(page.find('#wechat').exists()).toBe(false)
    expect(app.fetchPublicSettings).toHaveBeenCalledOnce()
    await page.get('[aria-label="home.switchToDark"]').trigger('click')
    expect(app.setTheme).toHaveBeenCalledWith(true)
  })

  it('presents the site identity and model families with working in-page destinations, without the sky', () => {
    const page = render()
    expect(page.get('h1').text()).toBe('Passion API')
    expect(page.findAll('.capabilities li')).toHaveLength(3)
    expect(page.get('.hero-mark').element.tagName).toBe('BUTTON')
    expect(page.get('.hero-mark').attributes('aria-label')).toBe('home.entry.gatewayMark')
    expect(page.get('.brand .gateway-mark path').attributes('d')).toBe(page.get('.signature .gateway-mark path').attributes('d'))
    expect(page.find('.brand .pixel-yolk, .signature .pixel-yolk').exists()).toBe(false)
    expect(page.findAll('.families:not(.families-clone) li')).toHaveLength(6)
    expect(page.findAll('.families-clone li')).toHaveLength(6)
    expect(page.findAll('canvas')).toHaveLength(1)
    expect(page.get('.hero-mark canvas').exists()).toBe(true)
    expect(page.find('.announcement').exists()).toBe(false)
    for (const link of page.findAll('a[href^="#"]')) {
      expect(page.find(link.attributes('href')!).exists()).toBe(true)
    }
  })

  it('reveals only the hovered capability and dismisses it on leave or Escape', async () => {
    const page = render()
    const [first, second] = page.findAll('.capabilities button')
    expect(first.attributes('aria-expanded')).toBe('false')
    await first.trigger('pointerenter', { pointerType: 'mouse' })
    expect(first.attributes('aria-expanded')).toBe('true')
    await second.trigger('pointerenter', { pointerType: 'mouse' })
    expect(first.attributes('aria-expanded')).toBe('false')
    expect(page.get(`#${second.attributes('aria-controls')}`).attributes('aria-hidden')).toBe('false')
    await first.trigger('pointerleave', { pointerType: 'mouse' })
    expect(second.attributes('aria-expanded')).toBe('true')
    await second.trigger('pointerleave', { pointerType: 'mouse' })
    expect(second.attributes('aria-expanded')).toBe('false')
    await second.trigger('click')
    expect(second.attributes('aria-expanded')).toBe('true')
    window.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape' }))
    await nextTick()
    expect(second.attributes('aria-expanded')).toBe('false')
    page.unmount()
  })

  it('keeps the mobile caption on schedule during small scrolls and pauses for the menu', async () => {
    vi.useFakeTimers()
    const media = window.matchMedia
    const matchMedia = vi.spyOn(window, 'matchMedia').mockImplementation(query => ({
      ...media(query), matches: query === '(max-width: 960px)' || query === '(prefers-reduced-motion: no-preference)'
    }))
    const page = render()
    const caption = () => page.get('.capabilities .current button').attributes('aria-label')
    try {
      await vi.advanceTimersByTimeAsync(2000)
      vi.stubGlobal('scrollY', 10)
      window.dispatchEvent(new Event('scroll'))
      await vi.advanceTimersByTimeAsync(1800)
      expect(caption()).toBe('home.entry.protocols')
      await page.get('.nav-trigger').trigger('click')
      await vi.advanceTimersByTimeAsync(3800)
      expect(caption()).toBe('home.entry.protocols')
      await page.get('.nav-trigger').trigger('click')
      await vi.advanceTimersByTimeAsync(3800)
      expect(caption()).toBe('home.entry.metering')
    } finally {
      page.unmount()
      matchMedia.mockRestore()
      vi.unstubAllGlobals()
      vi.useRealTimers()
    }
  })

  it('keeps touch expansion under tap control and respects a custom subtitle', async () => {
    const page = render({ site_subtitle: 'Custom subtitle' })
    const row = page.get('.capabilities button')
    expect(row.get('.subtitle').text()).toBe('Custom subtitle')
    await row.trigger('pointerenter', { pointerType: 'touch' })
    expect(row.attributes('aria-expanded')).toBe('false')
    await row.trigger('click')
    await row.trigger('pointerleave', { pointerType: 'touch' })
    expect(row.attributes('aria-expanded')).toBe('true')
    await row.trigger('click')
    expect(row.attributes('aria-expanded')).toBe('false')
    page.unmount()
  })

  it('groups existing destinations into hoverable, keyboard-operable product and resource menus', async () => {
    const page = render({ doc_url: 'https://docs.example.org' })
    const products = page.get('[data-menu="products"]')
    const productsTrigger = products.get('button')
    expect(productsTrigger.attributes('aria-expanded')).toBe('false')
    expect(products.find('#home-products-menu').attributes('hidden')).toBeDefined()

    await products.trigger('pointerenter', { pointerType: 'mouse' })
    expect(productsTrigger.attributes('aria-expanded')).toBe('true')
    expect(products.find('#home-products-menu a[href="#preview"]').exists()).toBe(true)
    expect(productsTrigger.get('.nav-chevron').classes()).toContain('nav-chevron')

    const resources = page.get('[data-menu="resources"]')
    await resources.get('button').trigger('click')
    expect(productsTrigger.attributes('aria-expanded')).toBe('false')
    expect(resources.get('button').attributes('aria-expanded')).toBe('true')
    expect(resources.find('#home-resources-menu a[href="#examples"]').exists()).toBe(true)
    expect(resources.find('#home-resources-menu a[href="/model-status"]').exists()).toBe(true)
    expect(resources.find('#home-resources-menu a[target="_blank"]').exists()).toBe(true)

    window.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape' }))
    await nextTick()
    expect(resources.get('button').attributes('aria-expanded')).toBe('false')
  })

  it('keeps the first click open when pointer hover fires before the click', async () => {
    const page = render()
    const products = page.get('[data-menu="products"]')
    const productsTrigger = products.get('button')
    await products.trigger('pointerenter', { pointerType: 'mouse' })
    await productsTrigger.trigger('click')
    expect(productsTrigger.attributes('aria-expanded')).toBe('true')
    await productsTrigger.trigger('click')
    expect(productsTrigger.attributes('aria-expanded')).toBe('false')
  })

  it('keeps a compact entry free of promotional content and links to absent sections', () => {
    const page = render({ compact_home_enabled: true, registration_enabled: true, backend_mode_enabled: true })
    expect(page.find('.hero-mark, .announcement, .families, #preview, #examples, a[href="/register"]').exists()).toBe(false)
    expect(page.find('a[href="#examples"], a[href="#preview"]').exists()).toBe(false)
  })

  it('announces configured identity while keeping the fixed monochrome brand mark', () => {
    app.effectiveSiteLogo = '/brand-light.svg'
    const page = render({ site_name: 'Gateway', site_subtitle: 'Custom subtitle', home_content: '' })
    expect(page.get('.brand').attributes('aria-label')).toBe('Gateway')
    expect(page.get('.brand .gateway-mark').exists()).toBe(true)
    expect(page.find('.announcement').exists()).toBe(false)
    expect(page.find('.custom-home').exists()).toBe(false)
  })

  it('hides unavailable signup and unsafe documentation links', () => {
    const page = render({ registration_enabled: false, doc_url: 'javascript:noop()' })
    expect(page.find('a[href="/register"]').exists()).toBe(false)
    expect(page.find('a[target="_blank"]').exists()).toBe(false)
    expect(page.get('.brand .gateway-mark').exists()).toBe(true)
  })

  it.each([true, false])('keeps the signed-in destination without a homepage support button, admin=%s', isAdmin => {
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
    await page.get('[aria-label="home.entry.copyUrl"]').trigger('click')
    expect(copy).toHaveBeenCalledWith('https://gateway.example.org/v1')
    expect(page.get('pre').text()).toContain('https://gateway.example.org/v1/chat/completions')
    await page.get('#examples input[value="Python"]').setValue()
    expect(page.get('pre').text()).toContain('OpenAI(base_url="https://gateway.example.org/v1")')
    await page.get('[aria-label="home.entry.copyCode"]').trigger('click')
    expect(copy).toHaveBeenCalledWith(page.get('pre').text())
  })
})
