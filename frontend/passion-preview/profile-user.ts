import { createApp } from 'vue'
import { createPinia } from 'pinia'
import { createMemoryHistory, createRouter } from 'vue-router'
import { apiClient } from '../src/api/client'
import i18n, { initI18n, setLocale } from '../src/i18n'
import { useAuthStore } from '../src/stores/auth'
import { useAppStore } from '../src/stores/app'
import ProfileView from '../src/views/user/ProfileView.vue'
import type { User } from '../src/types'
import '../src/style.css'
import '../src/styles/workspace-shell.css'
import '../src/styles/user-workspace.css'

// Include integration-only compatibility sheets when present in the checkout.
import.meta.glob('../src/styles/workspace-components.css', { eager: true })
import.meta.glob('../src/styles/user-page-shell.css', { eager: true })

const params = new URLSearchParams(location.search)
const dark = params.get('theme') === 'dark'
const locale = params.get('locale') === 'en' ? 'en' : 'zh'
document.documentElement.classList.toggle('dark', dark)
localStorage.setItem('theme', dark ? 'dark' : 'light')
localStorage.setItem('sub2api_locale', locale)
localStorage.setItem('user_guide_19_user_v4_interactive', 'true')
const user: User = {
  id: 19, username: 'Demo', email: 'demo@example.invalid', role: 'user', balance: 12, concurrency: 1,
  status: 'active', allowed_groups: null, balance_notify_enabled: false,
  balance_notify_threshold: null, balance_notify_extra_emails: [],
  created_at: '2026-12-01T00:00:00Z', updated_at: '2026-12-01T00:00:00Z',
}
const settings = {
  site_name: 'PassionAPI', registration_enabled: true, custom_endpoints: [],
  passkey_enabled: false, account_deletion_enabled: true,
  balance_low_notify_enabled: true, balance_low_notify_threshold: 5,
}

// Preview reads stay synthetic. Every write is rejected without forwarding.
apiClient.defaults.adapter = async config => {
  if (config.method !== 'get') throw new Error('Writes are disabled in this synthetic preview')
  const path = config.url ?? ''
  let data: unknown = []
  if (path === '/auth/me' || path === '/user/profile') data = user
  else if (path.includes('settings/public')) data = settings
  else if (path === '/user/totp/status') data = { feature_enabled: false, enabled: false }
  else if (path.includes('access')) data = { enabled: false, available: false }
  return { config, status: 200, statusText: 'OK', headers: {}, data: { code: 0, data } }
}

const pinia = createPinia()
const router = createRouter({ history: createMemoryHistory(), routes: [{ path: '/settings', name: 'Settings', component: ProfileView }] })
const app = createApp(ProfileView).use(pinia)
const auth = useAuthStore(pinia)
auth.user = user
auth.token = 'synthetic-preview-only'
const appStore = useAppStore(pinia)
appStore.syncThemeFromDocument()
await appStore.fetchPublicSettings(true)
await initI18n()
await setLocale(locale)
app.use(i18n).use(router)
await router.push('/settings')
await router.isReady()
app.mount('#app')
