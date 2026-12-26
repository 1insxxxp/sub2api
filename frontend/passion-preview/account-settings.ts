import { createApp } from 'vue'
import { createPinia } from 'pinia'
import { apiClient } from '../src/api/client'
import i18n, { initI18n, loadAdminLocaleMessages, setLocale } from '../src/i18n'
import AccountSettingsPreview from './AccountSettingsPreview.vue'
import '../src/style.css'
import '../src/styles/admin-workspace.css'
import '../src/styles/admin-passion.css'
import '../src/styles/workspace-shell.css'

// Every request in this isolated preview is synthetic, including account saves.
apiClient.defaults.adapter = async config => {
  let data: unknown = {}
  if (config.url?.includes('tls-fingerprint')) data = [{ id: 7, name: 'Browser profile' }]
  if (config.url?.includes('web-search')) data = { enabled: false, providers: [] }
  if (config.url?.includes('mixed-channel')) data = { has_risk: false }
  if (config.url?.includes('settings')) data = { ops_monitoring_enabled: false, account_quota_notify_enabled: true }
  if (config.method !== 'get') {
    const output = document.querySelector('[data-testid="preview-saved-payload"]')
    if (output) output.textContent = String(config.data ?? '')
  }
  return { config, status: 200, statusText: 'OK', headers: {}, data: { code: 0, data } }
}
const params = new URLSearchParams(location.search)
localStorage.setItem('sub2api_locale', params.get('locale') === 'en' ? 'en' : 'zh')
document.documentElement.classList.toggle('dark', params.get('theme') === 'dark')
localStorage.setItem('theme', params.get('theme') === 'dark' ? 'dark' : 'light')
document.documentElement.classList.add('admin-console-theme')
const app = createApp(AccountSettingsPreview).use(createPinia())
await initI18n()
await setLocale(params.get('locale') === 'en' ? 'en' : 'zh')
await loadAdminLocaleMessages()
app.use(i18n).mount('#app')
