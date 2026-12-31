import { createApp } from 'vue'
import { createPinia } from 'pinia'
import { createMemoryHistory, createRouter } from 'vue-router'
import { apiClient } from '../src/api/client'
import i18n, { initI18n, setLocale } from '../src/i18n'
import { useAuthStore } from '../src/stores/auth'
import { useAppStore } from '../src/stores/app'
import AffiliateView from '../src/views/user/AffiliateView.vue'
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
const settings = { site_name: 'PassionAPI', affiliate_enabled: true, registration_enabled: true, custom_endpoints: [] }
const detail = {
  user_id: 19, aff_code: 'PASSION26', aff_count: 20, qualified_invitee_count: 12,
  aff_history_quota: 116.5, aff_quota: 34.56, aff_frozen_quota: 5, qualification_amount: 50,
  automatic_level: 'silver', effective_rebate_rate_percent: 13.5, has_custom_rebate_rate: true,
  next_level_invitee_threshold: 30, remaining_qualified_invitees: 18,
  rebate_freeze_hours: 24, rebate_duration_days: 90, rebate_per_invitee_cap: 200,
  tiers: [
    { level: 'standard', min_qualified_invitees: 0, rate_percent: 5 },
    { level: 'bronze', min_qualified_invitees: 3, rate_percent: 8 },
    { level: 'silver', min_qualified_invitees: 10, rate_percent: 12 },
    { level: 'gold', min_qualified_invitees: 30, rate_percent: 15 },
  ],
  invitees: [
    { user_id: 2, email: 'inv***@example.invalid', qualified: true, created_at: '2026-12-21T01:00:00Z' },
    { user_id: 3, email: `abc***@${'long-domain-'.repeat(4)}example.invalid`, qualified: false, created_at: '2026-12-21T01:00:00Z' },
  ],
}

// This entry never forwards application requests to the local backend or an upstream.
apiClient.defaults.adapter = async config => {
  const path = config.url ?? ''
  let data: unknown = []
  if (config.method === 'get') {
    if (path === '/user/aff') data = detail
    else if (path === '/auth/me') data = user
    else if (path.includes('settings/public')) data = settings
    else if (path.includes('access')) data = { enabled: false, available: false }
  } else if (path === '/user/aff/transfer') {
    const amount = detail.aff_quota
    user.balance += amount
    detail.aff_quota = 0
    data = { transferred_quota: amount, balance: user.balance }
  } else throw new Error('Unsupported synthetic preview request')
  return { config, status: 200, statusText: 'OK', headers: {}, data: { code: 0, data } }
}

const pinia = createPinia()
const router = createRouter({ history: createMemoryHistory(), routes: [{ path: '/affiliate', name: 'Affiliate', component: AffiliateView }] })
const app = createApp(AffiliateView).use(pinia)
const auth = useAuthStore(pinia)
auth.user = user
auth.token = 'synthetic-preview-only'
const appStore = useAppStore(pinia)
appStore.syncThemeFromDocument()
await appStore.fetchPublicSettings()
await initI18n()
await setLocale(locale)
app.use(i18n).use(router)
await router.push('/affiliate')
await router.isReady()
app.mount('#app')
