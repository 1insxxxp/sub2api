import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import en from '../locales/en'
import zh from '../locales/zh'
import { collectPublicAdminReferences } from './publicLocaleKeys'

vi.mock('@/router', () => ({ default: { currentRoute: { value: { name: 'Home', params: {}, meta: {}, path: '/' } } } }))
vi.mock('@/router/title', () => ({ resolveRouteDocumentTitle: () => 'Passion' }))
vi.mock('@/stores/app', () => ({ useAppStore: () => ({ siteName: 'Passion', cachedPublicSettings: null }) }))
vi.mock('@/stores/auth', () => ({ useAuthStore: () => ({ isAdmin: false }) }))
vi.mock('@/stores/adminSettings', () => ({ useAdminSettingsStore: () => ({ customMenuItems: [] }) }))

function leaves(messages: Record<string, unknown>, prefix = ''): Array<[string, unknown]> {
  return Object.entries(messages).flatMap(([key, value]) => {
    const name = prefix ? prefix + '.' + key : key
    return value && typeof value === 'object' && !Array.isArray(value)
      ? leaves(value as Record<string, unknown>, name) : [[name, value]]
  })
}

describe('locale loading', () => {
  const sourceFiles = import.meta.glob('../../**/*.{ts,vue}', {
    query: '?raw', import: 'default', eager: true,
  }) as Record<string, string>
  const publicAdminReferences = collectPublicAdminReferences(Object.fromEntries(
    Object.entries(sourceFiles).filter(([path]) => !path.includes('/__tests__/') && !/\.(spec|test)\.ts$/.test(path)),
  ))

  beforeEach(() => {
    vi.resetModules()
    localStorage.clear()
    localStorage.setItem('sub2api_locale', 'zh')
  })

  afterEach(() => {
    vi.doUnmock('../locales/zh/admin')
  })

  it.each([['zh', zh], ['en', en]] as const)('starts %s with public translations and defers administrative messages', async (locale, canonicalMessages) => {
    localStorage.setItem('sub2api_locale', locale)
    const api = await import('../index')
    await api.initI18n()
    const actual = api.i18n.global.getLocaleMessage(locale)
    for (const [key, value] of Object.entries(canonicalMessages)) {
      if (key !== 'admin') expect(actual[key]).toEqual(value)
    }
    const canonical = new Map(leaves(canonicalMessages))
    for (const [key, value] of leaves(actual)) {
      expect(value, key).toEqual(canonical.get(key))
    }
    expect(api.i18n.global.te('admin.accounts.title', locale)).toBe(false)
    expect(document.documentElement.lang).toBe(locale)
  })

  it.each(['zh', 'en'] as const)('retains shared administrative keys used by public components in %s', async (locale) => {
    const api = await import('../index')
    await api.loadLocaleMessages(locale)
    const available = leaves(api.i18n.global.getLocaleMessage(locale)).map(([key]) => key)
    expect(publicAdminReferences).toContain('admin.usage.group')
    expect(publicAdminReferences).toContain('admin.users.roles.')
    const missing = publicAdminReferences.filter((key) => !available.some((leaf) => leaf === key || leaf.startsWith(key)))
    expect(missing).toEqual([])
  })

  it('loads complete admin translations before navigation and preserves all public values', async () => {
    const api = await import('../index')
    await api.initI18n()
    await Promise.all([api.loadAdminLocaleMessages(), api.loadAdminLocaleMessages()])
    for (const [key, value] of leaves(zh)) {
      expect(api.i18n.global.tm(key), key).toEqual(value)
    }
    await api.setLocale('en')
    for (const [key, value] of leaves(en)) {
      expect(api.i18n.global.tm(key), key).toEqual(value)
    }
    expect(localStorage.getItem('sub2api_locale')).toBe('en')
    await api.setLocale('zh')
    expect(api.i18n.global.t('admin.accounts.title')).toBe(zh.admin.accounts.title)
  })

  it('keeps the public language switch free of admin translations', async () => {
    const api = await import('../index')
    await api.initI18n()
    await api.setLocale('en')
    expect(api.i18n.global.te('admin.accounts.title', 'en')).toBe(false)
    for (const [key, value] of Object.entries(en)) {
      if (key !== 'admin') expect(api.i18n.global.getLocaleMessage('en')[key]).toEqual(value)
    }
  })

  it('loads the destination administrative locale while the first navigation is still loading', async () => {
    let finish!: () => void
    let started = false
    const pending = new Promise<void>((resolve) => { finish = resolve })
    vi.doMock('../locales/zh/admin', async () => {
      started = true
      await pending
      return { default: zh.admin }
    })
    const api = await import('../index')
    await api.initI18n()
    const navigation = api.loadAdminLocaleMessages('zh')
    try {
      await vi.waitFor(() => expect(started).toBe(true))
      await api.setLocale('en')
      expect(api.i18n.global.t('admin.accounts.title')).toBe(en.admin.accounts.title)
    } finally {
      finish()
      await navigation
    }
    expect(api.getLocale()).toBe('en')
  })
})
