<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { onClickOutside } from '@vueuse/core'
import { useAuthStore, useAppStore } from '@/stores'
import { usePassionAppearance } from '@/composables/usePassionAppearance'
import { PIcon, PIconButton } from '@/components/passion'
import PublicPreferences from '@/components/layout/PublicPreferences.vue'
import PublicLogo from '@/components/layout/PublicLogo.vue'
import HomeAtmosphere from '@/components/home/HomeAtmosphere.vue'
import UsagePreview from '@/components/home/UsagePreview.vue'
import IntegrationExample from '@/components/home/IntegrationExample.vue'
import WechatServiceButton from '@/components/common/WechatServiceButton.vue'
import { sanitizeUrl } from '@/utils/url'
import { FeatureFlags, isFeatureFlagEnabled } from '@/utils/featureFlags'

const { t } = useI18n()
const auth = useAuthStore()
const app = useAppStore()
const appearance = usePassionAppearance()
const settings = computed(() => app.cachedPublicSettings)
const siteName = computed(() => settings.value?.site_name || app.siteName || 'Passion API')
const siteSubtitle = computed(() => {
  const subtitle = settings.value?.site_subtitle?.trim()
  return subtitle && subtitle !== 'Subscription to API Conversion Platform' ? subtitle : t('home.heroSubtitle')
})
const docUrl = computed(() => sanitizeUrl(settings.value?.doc_url || app.docUrl || ''))
const homeContent = computed(() => settings.value?.home_content?.trim() || '')
const compact = computed(() => settings.value?.compact_home_enabled === true)
const endpoint = computed(() => {
  const base = (settings.value?.api_base_url || app.apiBaseUrl || window.location.origin).trim().replace(/\/+$/, '')
  return base.endsWith('/v1') ? base : `${base.replace(/\/api$/, '')}/v1`
})
const showPlaza = computed(() => isFeatureFlagEnabled(FeatureFlags.modelPlaza) &&
  (auth.isAuthenticated || !settings.value?.model_plaza_require_auth))
const registration = computed(() => settings.value?.registration_enabled && !settings.value.backend_mode_enabled)
const destination = computed(() => auth.isAuthenticated ? (auth.isAdmin ? '/admin/dashboard' : '/dashboard') : '/login')
const open = ref(false)
const nav = ref<HTMLElement>()
const trigger = ref<InstanceType<typeof PIconButton>>()
onClickOutside(nav, () => { open.value = false })
function closeMenu() {
  if (!open.value) return
  open.value = false
  trigger.value?.$el.focus()
}
function handleFocusOut(event: FocusEvent) {
  if (!nav.value?.contains(event.relatedTarget as Node | null)) open.value = false
}
function closeLinkMenu(event: MouseEvent) {
  if ((event.target as Element).closest('a')) open.value = false
}
onMounted(() => {
  auth.checkAuth()
  if (!app.publicSettingsLoaded) app.fetchPublicSettings()
})
</script>

<template>
  <div v-if="homeContent" class="min-h-screen">
    <iframe v-if="/^https?:\/\//.test(homeContent)" :src="homeContent" :title="siteName" class="h-screen w-full border-0" allowfullscreen />
    <!-- Preserve the site administrator's full-page HTML override. -->
    <div v-else v-html="homeContent" />
  </div>
  <div v-else v-bind="appearance" class="passion-ui public-home" :class="{ compact }" :data-testid="compact ? 'compact-home' : 'default-home'">
    <header>
      <nav ref="nav" class="limit" :aria-label="t('home.entry.menu')" @keydown.esc="closeMenu" @focusout="handleFocusOut">
        <a href="#start" class="brand"><PublicLogo width="28" height="28" /><span>{{ siteName }}</span></a>
        <div class="actions">
          <PublicPreferences />
          <RouterLink class="account" :to="destination">{{ auth.isAuthenticated ? t('home.dashboard') : t('home.login') }}</RouterLink>
          <RouterLink v-if="registration && !auth.isAuthenticated" to="/register" class="signup">{{ t('auth.signUp') }}</RouterLink>
          <PIconButton ref="trigger" class="nav-trigger" :icon="open ? 'x' : 'menu'" :label="t(open ? 'common.close' : 'home.entry.menu')"
            :aria-expanded="open" aria-controls="home-links" @click="open = !open" />
        </div>
        <div id="home-links" class="links" :class="{ open }" @click="closeLinkMenu">
          <a v-if="!compact" href="#preview">{{ t('home.entry.preview') }}</a>
          <a v-if="!compact" href="#examples">{{ t('home.entry.examples') }}</a>
          <RouterLink v-if="showPlaza" to="/model-plaza">{{ t('nav.modelPlaza') }}</RouterLink>
          <RouterLink to="/model-status">{{ t('nav.modelStatus') }}</RouterLink>
          <a v-if="docUrl" :href="docUrl" target="_blank" rel="noopener noreferrer">{{ t('home.docs') }} <PIcon name="externalLink" size="small" /></a>
          <WechatServiceButton v-if="!auth.isAuthenticated" />
          <RouterLink v-if="registration && !auth.isAuthenticated" class="mobile-signup" to="/register">{{ t('auth.signUp') }}</RouterLink>
        </div>
      </nav>
    </header>
    <main id="start">
      <section class="entry-hero">
        <HomeAtmosphere v-if="!compact" :dark="appearance['data-theme'] === 'dark'" />
        <div class="limit hero-content">
          <PublicLogo v-if="compact" width="60" height="60" />
          <h1>{{ siteName }}</h1>
          <p class="subtitle">{{ siteSubtitle }}</p>
          <p v-if="!compact" class="intro">{{ t('home.entry.intro') }}</p>
          <div class="cta">
            <RouterLink class="primary" :to="destination">
              {{ auth.isAuthenticated ? t('home.goToDashboard') : compact ? t('home.login') : t('home.hero.primaryCta') }}
              <PIcon name="arrowRight" size="small" />
            </RouterLink>
            <a v-if="!compact && docUrl" :href="docUrl" target="_blank" rel="noopener noreferrer">{{ t('home.viewDocs') }} <PIcon name="externalLink" size="small" /></a>
            <a v-else-if="!compact" href="#examples">{{ t('home.entry.examples') }} <PIcon name="arrowDown" size="small" /></a>
          </div>
        </div>
      </section>
      <div v-if="!compact" class="limit">
        <UsagePreview />
        <IntegrationExample :endpoint="endpoint" />
      </div>
    </main>
    <footer><div class="limit">&copy; {{ new Date().getFullYear() }} {{ siteName }}
      <a v-if="docUrl" :href="docUrl" target="_blank" rel="noopener noreferrer">{{ t('home.docs') }}</a>
    </div></footer>
  </div>
</template>

<style scoped>
.public-home { position: relative; min-height: 100svh; display: flex; flex-direction: column; }
.public-home:not(.compact) header { position: absolute; inset: 0 0 auto; }
.limit { width: min(1120px, 100% - 2 * var(--p-gutter)); margin-inline: auto; }
header { border-bottom: 1px solid var(--p-color-border-subtle); position: relative; z-index: var(--p-layer-navigation); }
nav, .brand, .actions, .links, .cta, footer > div, a { display: flex; align-items: center; }
nav { min-height: 68px; gap: var(--p-space-32); }
a { min-height: var(--p-target); gap: var(--p-space-6); font-weight: 500; border-radius: var(--p-radius-small); }
.brand { min-width: 0; gap: var(--p-space-8); font-weight: 650; font-size: 1.125rem; }
.brand img { object-fit: contain; width: auto; max-width: 84px; height: 28px; }
.brand span { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.links { gap: var(--p-space-24); color: var(--p-color-text-secondary); }
.links a:hover, footer a:hover, .cta a:not(.primary):hover, .account:hover { color: var(--p-color-brand); }
.actions { gap: var(--p-space-12); margin-inline-start: auto; order: 1; }
.actions .nav-trigger, .links .mobile-signup { display: none; }
.signup, .primary { padding: 0 var(--p-space-16); border-radius: var(--p-radius-control); }
.signup { background: var(--p-color-text); color: var(--p-color-surface); min-height: max(34px, var(--p-target)); }
.signup:hover { background: var(--p-color-text-secondary); }
.entry-hero { position: relative; }
.public-home:not(.compact) .entry-hero { min-height: calc(100svh - 48px); display: grid; align-items: center; }
.public-home:not(.compact) .hero-content { padding-block: 132px 112px; }
.public-home[data-theme="dark"] .entry-hero { color: var(--p-color-text); }
.hero-content { position: relative; z-index: 1; padding-block: clamp(72px, 11svh, 132px) clamp(84px, 12svh, 144px); }
h1 { font-size: 4.75rem; line-height: 1.06; font-weight: 650; max-width: 70%; }
.subtitle { font-size: 2rem; font-weight: 500; line-height: 1.4; max-width: 60%; text-wrap: balance; margin-top: var(--p-space-16); white-space: pre-line; }
.intro { margin-top: var(--p-space-12); max-width: min(48%, 440px); font: var(--p-type-body-large); line-height: 1.75; color: var(--p-color-text-secondary); text-wrap: pretty; }
.cta { gap: var(--p-space-24); margin-top: var(--p-space-32); flex-wrap: wrap; }
.primary { background: var(--p-color-primary); color: var(--p-color-on-primary); min-height: 44px; gap: var(--p-space-12); padding-inline: var(--p-space-20); }
.primary:hover { background: var(--p-color-primary-hover); }
footer { border-top: 1px solid var(--p-color-border-subtle); color: var(--p-color-text-secondary); font: var(--p-type-label); }
footer > div { min-height: 76px; justify-content: space-between; gap: var(--p-space-16); padding-block-end: env(safe-area-inset-bottom); }
.compact main { margin-block: auto; }
.compact .hero-content { text-align: center; display: grid; justify-items: center; }
.compact h1 { font-size: 2.25rem; margin-top: var(--p-space-20); }
.compact .subtitle { font: var(--p-type-body-large); }
@media (max-width: 1023px) {
  nav { gap: var(--p-space-8); min-height: 60px; }
  .actions { order: 0; gap: var(--p-space-4); }
  .account { min-width: 44px; justify-content: center; white-space: nowrap; }
  .actions .nav-trigger, .links .mobile-signup { display: inline-flex; }
  .signup, .links { display: none; }
  .links.open { display: grid; position: absolute; top: 100%; right: var(--p-gutter); gap: 0; padding: 4px; background: var(--p-color-surface-raised); border: 1px solid var(--p-color-border-subtle); border-radius: var(--p-radius-surface); box-shadow: var(--p-color-shadow-popover); }
  .links a { min-width: 164px; padding-inline: var(--p-space-12); }
  h1 { font-size: 3.75rem; }
  .subtitle { font-size: 1.625rem; }
}
@media (max-width: 759px) {
  .brand { font-size: 1rem; gap: var(--p-space-4); }
  .brand img { max-width: 30px; }
  .hero-content { padding-block: 56px 112px; }
  h1 { font-size: 2.875rem; }
  .subtitle { font-size: 1.375rem; }
  h1, .intro, .subtitle { max-width: 100%; }
  .cta { margin-top: var(--p-space-24); gap: var(--p-space-16); }
}
@media (max-width: 360px) {
  .brand img { display: none; }
  .actions { gap: 0; }
  h1 { font-size: 2.375rem; }
}
@media (prefers-reduced-motion: no-preference) {
  .public-home, a { transition: background-color var(--p-motion-theme), color var(--p-motion-theme); }
  .hero-content { animation: reveal var(--p-motion-illustration) var(--p-motion-easing); }
  @keyframes reveal { from { opacity: 0; transform: translateY(var(--p-motion-max-translate)); } }
}
</style>
