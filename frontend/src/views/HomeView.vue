<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { onClickOutside, useWindowScroll } from '@vueuse/core'
import { useAuthStore, useAppStore } from '@/stores'
import { usePassionAppearance } from '@/composables/usePassionAppearance'
import { PBadge, PIcon, PIconButton } from '@/components/passion'
import PublicPreferences from '@/components/layout/PublicPreferences.vue'
import PublicLogo from '@/components/layout/PublicLogo.vue'
import ModelIcon from '@/components/common/ModelIcon.vue'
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
const accountLabel = computed(() => auth.isAuthenticated ? t('home.dashboard') : t('home.login'))
const canRegister = computed(() => registration.value && !auth.isAuthenticated)
const families = ['OpenAI', 'Claude', 'Gemini', 'DeepSeek', 'Qwen', 'Grok']
const { y } = useWindowScroll()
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
    <header :class="{ scrolled: y > 0 }">
      <nav ref="nav" class="limit" :aria-label="t('home.entry.menu')" @keydown.esc="closeMenu" @focusout="handleFocusOut">
        <a href="#start" class="brand" :aria-label="siteName" @click="open = false"><PublicLogo width="32" height="32" /></a>
        <PIconButton ref="trigger" class="nav-trigger" :icon="open ? 'x' : 'menu'" :label="t(open ? 'common.close' : 'home.entry.menu')"
          :aria-expanded="open" aria-controls="home-links" @click="open = !open" />
        <div id="home-links" class="links" :class="{ open }" @click="closeLinkMenu">
          <a v-if="!compact" href="#preview">{{ t('home.entry.preview') }}</a>
          <a v-if="!compact" href="#examples">{{ t('home.entry.examples') }}</a>
          <RouterLink v-if="showPlaza" to="/model-plaza">{{ t('nav.modelPlaza') }}</RouterLink>
          <RouterLink to="/model-status">{{ t('nav.modelStatus') }}</RouterLink>
          <a v-if="docUrl" :href="docUrl" target="_blank" rel="noopener noreferrer">{{ t('home.docs') }} <PIcon name="externalLink" size="small" /></a>
          <div class="actions">
            <PublicPreferences />
            <WechatServiceButton v-if="!auth.isAuthenticated" />
            <RouterLink class="account" :to="destination">{{ accountLabel }}</RouterLink>
            <RouterLink v-if="canRegister" to="/register" class="signup">{{ t('auth.signUp') }}</RouterLink>
          </div>
        </div>
      </nav>
    </header>
    <main id="start" class="limit">
      <section class="entry-hero" aria-labelledby="home-title">
        <a v-if="!compact" class="announcement" href="#examples">
          <span><PBadge tone="brand">{{ t('home.entry.guide') }}</PBadge> {{ t('home.entry.announcement') }}</span>
          <span class="read">{{ t('home.entry.read') }} <PIcon name="chevronRight" size="small" /></span>
        </a>
        <div class="hero-content">
          <PublicLogo v-if="compact" width="60" height="60" />
          <div v-else class="hero-mark" aria-hidden="true">
            <img src="/logo-passion-api-mark.png" width="256" height="256" alt="" fetchpriority="high" />
          </div>
          <h1 id="home-title"><bdi>{{ siteName }}</bdi><span v-if="!compact">{{ t('home.entry.gateway') }}</span></h1>
          <p v-if="compact" class="subtitle">{{ siteSubtitle }}</p>
          <ul v-else class="capabilities">
            <li class="subtitle">{{ siteSubtitle }}</li>
            <li>{{ t('home.entry.protocols') }}</li>
            <li>{{ t('home.entry.metering') }}</li>
          </ul>
          <div class="cta">
            <RouterLink class="primary" :to="destination">
              {{ auth.isAuthenticated ? t('home.goToDashboard') : compact ? t('home.login') : t('home.hero.primaryCta') }}
            </RouterLink>
            <a v-if="!compact && docUrl" :href="docUrl" target="_blank" rel="noopener noreferrer">{{ t('home.viewDocs') }}</a>
            <a v-else-if="!compact" href="#examples">{{ t('home.entry.examples') }}</a>
          </div>
        </div>
      </section>
      <template v-if="!compact">
        <ul class="families" :aria-label="t('home.entry.families')">
          <li v-for="name in families" :key="name" :class="name.toLowerCase()">
            <ModelIcon :model="name === 'OpenAI' ? 'gpt' : name" size="26px" aria-hidden="true" />{{ name }}
          </li>
        </ul>
        <section id="preview" class="showcase" aria-labelledby="usage-heading">
          <h2 id="usage-heading">{{ t('home.entry.usageTitle') }}</h2>
          <UsagePreview />
          <div class="detail">
            <p>{{ t('home.entry.usageDetail') }}</p>
            <RouterLink :to="auth.isAuthenticated ? '/usage' : '/login'">{{ t('home.entry.usageLink') }} <PIcon name="arrowRight" size="small" /></RouterLink>
          </div>
        </section>
        <IntegrationExample class="showcase" :endpoint="endpoint" />
      </template>
    </main>
    <footer class="limit">
      <div v-if="!compact" class="directory">
        <a class="signature" href="#start"><PublicLogo width="32" height="32" />{{ siteName }}</a>
        <div>
          <h2>{{ t('home.entry.platform') }}</h2>
          <RouterLink v-if="showPlaza" to="/model-plaza">{{ t('nav.modelPlaza') }}</RouterLink>
          <RouterLink to="/model-status">{{ t('nav.modelStatus') }}</RouterLink>
          <a href="#preview">{{ t('home.entry.preview') }}</a>
        </div>
        <div>
          <h2>{{ t('home.entry.resources') }}</h2>
          <a href="#examples">{{ t('home.entry.examples') }}</a>
          <a v-if="docUrl" :href="docUrl" target="_blank" rel="noopener noreferrer">{{ t('home.docs') }}</a>
        </div>
        <div>
          <h2>{{ t('home.entry.account') }}</h2>
          <RouterLink :to="destination">{{ accountLabel }}</RouterLink>
          <RouterLink v-if="canRegister" to="/register">{{ t('auth.signUp') }}</RouterLink>
        </div>
      </div>
      <div class="colophon">
        <span>&copy; {{ new Date().getFullYear() }} {{ siteName }}</span>
        <a v-if="compact && docUrl" :href="docUrl" target="_blank" rel="noopener noreferrer">{{ t('home.docs') }}</a>
        <a href="#start" :aria-label="t('home.entry.backToTop')" :title="t('home.entry.backToTop')"><PIcon name="arrowUp" /></a>
      </div>
    </footer>
  </div>
</template>

<style scoped>
.public-home {
  --paper: color-mix(in srgb, var(--p-color-canvas) 70%, var(--p-color-surface));
  --ink: color-mix(in srgb, var(--p-color-text) 70%, black);
  --rule: color-mix(in srgb, var(--p-color-border-subtle) 72%, var(--p-color-surface));
  --gutter: var(--p-space-24);
  --rail: 124px;
  min-height: 100svh;
  display: flex;
  flex-direction: column;
  background: var(--paper);
  color: var(--ink);
}
.public-home[data-theme="dark"] {
  --paper: color-mix(in srgb, var(--p-color-canvas) 18%, black);
  --ink: var(--p-color-text);
}
.limit { width: min(1600px, 100% - 2 * var(--gutter)); margin-inline: auto; }
header { position: sticky; top: 0; z-index: var(--p-layer-navigation); background: var(--paper); }
header.scrolled { box-shadow: 0 1px var(--rule); }
nav, a, .actions, .links, .cta, .announcement span, .families, .families li, .colophon { display: flex; align-items: center; }
nav { min-height: var(--p-space-64); gap: var(--p-space-24); }
a { min-height: var(--p-target); width: fit-content; gap: var(--p-space-6); }
.brand img, .signature img { max-width: 88px; width: auto; height: 32px; object-fit: contain; }
.brand { flex-shrink: 0; }
.nav-trigger { display: none; }
.links { flex: 1; gap: var(--p-space-24); color: var(--p-color-text-secondary); }
.links > a:hover, footer a:hover { color: var(--ink); text-decoration: underline; text-underline-offset: 4px; }
.actions { margin-inline-start: auto; gap: var(--p-space-12); color: var(--ink); }
.actions a, .actions :deep(.support.p-button), .read, .cta a {
  margin: 0;
  padding-inline: var(--p-space-12);
  border-radius: var(--p-radius-control);
  min-height: max(34px, var(--p-target));
  border: 1px solid var(--rule);
  background: var(--p-color-surface);
  justify-content: center;
  font-weight: 500;
}
.actions .signup, .cta .primary { background: var(--ink); color: var(--paper); border-color: transparent; }
.actions a:hover, .actions :deep(.support.p-button:hover), .announcement:hover .read, .cta a:hover { background: var(--p-color-surface-muted); }
.actions .signup:hover, .cta .primary:hover { background: color-mix(in srgb, var(--ink) 85%, var(--paper)); }
main { scroll-margin-top: var(--p-space-64); }
.entry-hero {
  display: grid;
  grid-template-rows: auto 1fr;
  min-height: calc(100svh - var(--p-space-64) - var(--rail));
}
.announcement { margin: var(--p-space-16) auto 0; gap: var(--p-space-8); flex-wrap: wrap; justify-content: center; }
.announcement span { gap: var(--p-space-8); }
.announcement .p-badge { border-radius: var(--p-radius-round); padding: 3px 10px; flex: none; }
.announcement .read { border-radius: var(--p-radius-round); gap: var(--p-space-4); }
.capabilities, .families { list-style: none; padding: 0; margin: 0; }
.hero-content {
  display: grid;
  grid-template-columns: minmax(0, 1fr) auto minmax(0, 1fr);
  grid-template-areas: 'title mark list' 'buttons mark list';
  align-content: center;
  align-items: center;
  padding-block: var(--p-space-40) var(--p-space-64);
}
h1 { grid-area: title; font-size: 3.875rem; line-height: 1.08; font-weight: 500; }
h1 span { display: block; }
.hero-mark {
  grid-area: mark;
  position: relative;
  isolation: isolate;
  width: 256px;
  aspect-ratio: 1;
  display: grid;
  align-content: center;
  filter: drop-shadow(0 6px 5px color-mix(in srgb, var(--ink) 25%, transparent)) drop-shadow(0 12px 18px color-mix(in srgb, var(--ink) 13%, transparent));
}
.hero-mark::before {
  content: '';
  position: absolute;
  z-index: 0;
  inset: 18%;
  border-radius: 50%;
  pointer-events: none;
}
.hero-mark img { position: relative; z-index: 1; display: block; width: 100%; height: auto; filter: brightness(0); transform: translateX(-4%); }
.public-home[data-theme="dark"] .hero-mark { filter: none; }
.public-home[data-theme="dark"] .hero-mark::before {
  box-shadow:
    0 0 56px 40px color-mix(in srgb, var(--p-color-text) 11%, transparent),
    0 0 112px 72px color-mix(in srgb, var(--p-color-text) 5%, transparent);
}
.public-home[data-theme="dark"] .hero-mark img { filter: brightness(0); }
.capabilities { grid-area: list; justify-self: end; width: min(100%, 356px); font: var(--p-type-body-large); line-height: 2; }
.subtitle { white-space: pre-line; }
.cta { grid-area: buttons; gap: var(--p-space-12); margin-top: var(--p-space-32); flex-wrap: wrap; }
.cta a { min-height: max(40px, var(--p-target)); padding-inline: var(--p-space-20); border-radius: var(--p-radius-round); font-size: 1rem; }
.families { min-height: var(--rail); justify-content: space-between; gap: var(--p-space-40); overflow-x: auto; scrollbar-width: none; }
.families li { flex: none; gap: var(--p-space-6); font-size: 1.375rem; line-height: 1.25; font-weight: 600; }
.families :deep(path) { fill: currentColor; }
.families :deep(svg) { filter: grayscale(1); opacity: .82; }
.families .claude { font: 600 1.625rem/1 Georgia, serif; }
.families .gemini { font-weight: 500; }
.families .deepseek { text-transform: lowercase; }
.showcase { display: grid; grid-template-columns: minmax(0, 2.75fr) minmax(0, 1fr); gap: var(--p-space-48) 10%; align-items: center; margin-block: clamp(144px, 23svh, 250px); scroll-margin-top: 96px; }
#examples { grid-template-columns: minmax(0, 1fr) minmax(0, 2.75fr); }
.showcase :deep(h2:first-child) { grid-column: 1/-1; font-size: 3.25rem; line-height: 1.15; font-weight: 500; white-space: pre-line; text-wrap: balance; }
.showcase :deep(.detail p) { margin-bottom: var(--p-space-32); font-size: 1.375rem; line-height: 1.5; text-wrap: pretty; }
.detail a:hover { color: var(--p-color-brand); }
footer { color: var(--p-color-text-secondary); border-top: 1px solid var(--rule); }
.directory { display: grid; grid-template-columns: 2fr repeat(3, 1fr); align-items: start; gap: var(--p-space-32); padding-block: var(--p-space-64); }
.directory h2, .signature { font: var(--p-type-body); font-weight: 600; color: var(--ink); margin-bottom: var(--p-space-12); }
.signature { font-size: 1.125rem; }
.colophon { justify-content: space-between; gap: var(--p-space-12); min-height: 88px; padding-block-end: env(safe-area-inset-bottom); }
.colophon a { flex: none; min-width: var(--p-target); justify-content: center; }
.compact main { margin-block: auto; }
.compact .entry-hero { display: block; min-height: auto; }
.compact .hero-content { display: flex; flex-direction: column; text-align: center; }
.compact h1 { font-size: 2.25rem; margin-block: var(--p-space-20) var(--p-space-12); }
.compact .subtitle { font: var(--p-type-body-large); }
@media (max-width: 1199px) {
  h1 { font-size: 3.375rem; }
  .capabilities { width: min(100%, 294px); }
  .hero-mark { width: 216px; }
  .links { gap: var(--p-space-16); }
  .actions { gap: var(--p-space-8); }
  .showcase, #examples { column-gap: 6%; }
}
@media (max-width: 1023px) {
  .nav-trigger { display: inline-flex; margin-inline-start: auto; }
  .links { display: none; }
  .links.open {
    display: grid; gap: 0; position: absolute; inset: 100% var(--gutter) auto auto;
    max-width: calc(100% - 2 * var(--gutter)); width: 320px; max-height: calc(100dvh - 80px); overflow-y: auto;
    padding: var(--p-space-12); background: var(--p-color-surface-raised);
    border: 1px solid var(--rule); border-radius: var(--p-radius-surface); box-shadow: var(--p-color-shadow-popover);
  }
  .links > a { width: 100%; padding-inline: var(--p-space-12); color: var(--ink); }
  .actions { display: grid; width: 100%; grid-template-columns: 1fr 1fr; padding-top: var(--p-space-12); border-top: 1px solid var(--rule); }
  .actions a { width: 100%; }
  h1 { font-size: 2.75rem; }
  .hero-mark { width: 184px; }
  .capabilities { font-size: 0.875rem; width: min(100%, 248px); }
  .cta { gap: var(--p-space-8); }
  .cta a { padding-inline: var(--p-space-16); font-size: 0.875rem; }
  .showcase, #examples { grid-template-columns: minmax(0, 1fr); gap: var(--p-space-32); margin-block: 120px; }
  .showcase :deep(h2:first-child) { font-size: 2.75rem; }
  .showcase :deep(.detail p) { font-size: 1.125rem; margin-bottom: var(--p-space-12); }
  .directory { grid-template-columns: 1fr 1fr; }
}
@media (max-width: 759px) {
  .public-home { --rail: 104px; }
  .announcement { margin-top: 0; flex-direction: column; }
  .hero-content { display: flex; flex-direction: column; justify-content: center; text-align: center; padding-block: var(--p-space-32) var(--p-space-48); }
  .hero-mark { width: 216px; height: auto; margin-bottom: var(--p-space-20); }
  h1 { font-size: 2.875rem; line-height: 1.18; }
  .capabilities { width: 100%; color: var(--p-color-text-secondary); font-size: 1rem; margin-top: var(--p-space-16); line-height: 1.5; }
  .capabilities li:not(.subtitle) { display: none; }
  .cta { width: min(420px, 100%); flex-direction: column; gap: var(--p-space-12); margin-top: var(--p-space-24); }
  .cta a { width: 100%; font-size: 1rem; }
  .families { margin-inline: calc(-1 * var(--gutter)); padding-inline: var(--gutter); gap: var(--p-space-48); }
  .families li { font-size: 1.125rem; }
  .families .claude { font-size: 1.375rem; }
  .showcase, #examples { gap: var(--p-space-24); margin-block: 96px; }
  .showcase :deep(h2:first-child) { font-size: 2rem; }
  .directory { gap: var(--p-space-24); padding-block: var(--p-space-32); }
  .signature { grid-column: 1/-1; }
}
@media (max-width: 359px), (max-width: 759px) and (max-height: 740px) {
  .public-home { --gutter: var(--p-space-16); --rail: 72px; }
  .hero-content { padding-block: var(--p-space-12) var(--p-space-24); }
  .hero-mark { width: 140px; margin-bottom: var(--p-space-8); }
  h1 { font-size: 2.25rem; }
  .capabilities { margin-top: var(--p-space-8); font-size: 0.875rem; }
  .cta { margin-top: var(--p-space-16); gap: var(--p-space-8); }
  .showcase :deep(h2:first-child) { font-size: 1.75rem; }
}
@media (prefers-reduced-motion: no-preference) {
  .public-home, header, a, .read { transition: background-color var(--p-motion-theme), color var(--p-motion-theme); }
  .hero-mark { animation: settle 760ms var(--p-motion-easing); transition: transform var(--p-motion-illustration) var(--p-motion-easing); }
  @keyframes settle { from { opacity: 0; transform: translateY(12px) scale(.9); } }
  @media (hover: hover) {
    .hero-mark:hover { transform: translateY(-6px); }
  }
}
</style>
