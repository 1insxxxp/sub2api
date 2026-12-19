import { createI18n } from 'vue-i18n'
import { mergeMessages } from './locales/mergeMessages'

type LocaleCode = 'en' | 'zh'

type LocaleMessages = Record<string, any>

const LOCALE_KEY = 'sub2api_locale'
const DEFAULT_LOCALE: LocaleCode = 'en'

const localeLoaders: Record<LocaleCode, () => Promise<{ default: LocaleMessages }>> = {
  en: () => import('./locales/en/core'),
  zh: () => import('./locales/zh/core')
}

const adminLocaleLoaders = {
  en: () => Promise.all([import('./locales/en/admin'), import('./locales/en/restored')]),
  zh: () => Promise.all([import('./locales/zh/admin'), import('./locales/zh/restored')]),
}

function isLocaleCode(value: string): value is LocaleCode {
  return value === 'en' || value === 'zh'
}

function getDefaultLocale(): LocaleCode {
  const saved = localStorage.getItem(LOCALE_KEY)
  if (saved && isLocaleCode(saved)) {
    return saved
  }

  const browserLang = navigator.language.toLowerCase()
  if (browserLang.startsWith('zh')) {
    return 'zh'
  }

  return DEFAULT_LOCALE
}

export const i18n = createI18n({
  legacy: false,
  locale: getDefaultLocale(),
  fallbackLocale: DEFAULT_LOCALE,
  messages: {},
  // 禁用 HTML 消息警告 - 引导步骤使用富文本内容（driver.js 支持 HTML）
  // 这些内容是内部定义的，不存在 XSS 风险
  warnHtmlMessage: false
})

const loadedLocales = new Set<LocaleCode>()
const localeRequests = new Map<LocaleCode, Promise<void>>()
const loadedAdminLocales = new Set<LocaleCode>()
const adminLocaleRequests = new Map<LocaleCode, Promise<void>>()

export async function loadLocaleMessages(locale: LocaleCode): Promise<void> {
  if (loadedLocales.has(locale)) {
    return
  }

  const pending = localeRequests.get(locale)
  if (pending) return pending
  const request = (async () => {
    const module = await localeLoaders[locale]()
    i18n.global.setLocaleMessage(locale, module.default)
    loadedLocales.add(locale)
  })()
  localeRequests.set(locale, request)
  try {
    await request
  } finally {
    localeRequests.delete(locale)
  }
}

export async function loadAdminLocaleMessages(locale: LocaleCode = getLocale()): Promise<void> {
  if (loadedAdminLocales.has(locale)) return
  const pending = adminLocaleRequests.get(locale)
  if (pending) return pending
  const request = (async () => {
    const [admin, restored] = await adminLocaleLoaders[locale]()
    await loadLocaleMessages(locale)
    i18n.global.mergeLocaleMessage(locale, { admin: mergeMessages(admin.default, restored.default.admin) })
    loadedAdminLocales.add(locale)
  })()
  adminLocaleRequests.set(locale, request)
  try {
    await request
  } finally {
    adminLocaleRequests.delete(locale)
  }
}

export async function initI18n(): Promise<void> {
  const current = getLocale()
  await loadLocaleMessages(current)
  document.documentElement.setAttribute('lang', current)
}

export async function setLocale(locale: string): Promise<void> {
  if (!isLocaleCode(locale)) {
    return
  }

  await loadLocaleMessages(locale)
  if (loadedAdminLocales.size > 0 || adminLocaleRequests.size > 0) {
    await loadAdminLocaleMessages(locale)
  }
  i18n.global.locale.value = locale
  localStorage.setItem(LOCALE_KEY, locale)
  document.documentElement.setAttribute('lang', locale)

  // 同步更新浏览器页签标题，使其跟随语言切换
  const { resolveRouteDocumentTitle } = await import('@/router/title')
  const { default: router } = await import('@/router')
  const { useAppStore } = await import('@/stores/app')
  const { useAuthStore } = await import('@/stores/auth')
  const { useAdminSettingsStore } = await import('@/stores/adminSettings')
  const route = router.currentRoute.value
  const appStore = useAppStore()
  const authStore = useAuthStore()
  const adminSettingsStore = useAdminSettingsStore()
  const customMenuItems = [
    ...(appStore.cachedPublicSettings?.custom_menu_items ?? []),
    ...(authStore.isAdmin ? adminSettingsStore.customMenuItems : []),
  ]
  document.title = resolveRouteDocumentTitle(route, appStore.siteName, customMenuItems)
}

export function getLocale(): LocaleCode {
  const current = i18n.global.locale.value
  return isLocaleCode(current) ? current : DEFAULT_LOCALE
}

export const availableLocales = [
  { code: 'en', name: 'English', flag: '🇺🇸' },
  { code: 'zh', name: '中文', flag: '🇨🇳' }
] as const

export default i18n
