<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watchEffect } from 'vue'
import { useI18n } from 'vue-i18n'
import { onClickOutside, useDocumentVisibility, useMediaQuery, useWindowScroll } from '@vueuse/core'
import { useAuthStore, useAppStore } from '@/stores'
import { usePassionAppearance } from '@/composables/usePassionAppearance'
import { PBadge, PIcon, PIconButton } from '@/components/passion'
import PublicPreferences from '@/components/layout/PublicPreferences.vue'
import PublicLogo from '@/components/layout/PublicLogo.vue'
import ModelIcon from '@/components/common/ModelIcon.vue'
import GatewayLight from '@/components/home/GatewayLight.vue'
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
const capabilities = computed(() => [
  { id: 'models', label: siteSubtitle.value, detail: t('home.entry.modelsDetail') },
  { id: 'protocols', label: t('home.entry.protocols'), detail: t('home.entry.protocolsDetail') },
  { id: 'metering', label: t('home.entry.metering'), detail: t('home.entry.meteringDetail') },
])
const activeCapability = ref<string | null>(null)
function showCapability(id: string, event: PointerEvent) {
  if (event.pointerType !== 'touch') activeCapability.value = id
}
function focusCapability(id: string, event: FocusEvent) {
  if ((event.target as HTMLElement).matches(':focus-visible')) activeCapability.value = id
}
function hideCapability(id: string, event: PointerEvent | FocusEvent) {
  if ('pointerType' in event && event.pointerType === 'touch') return
  if (activeCapability.value === id) activeCapability.value = null
}
const { y } = useWindowScroll()
const open = ref(false)
const stacked = useMediaQuery('(max-width: 960px)')
const motion = useMediaQuery('(prefers-reduced-motion: no-preference)')
const visibility = useDocumentVisibility()
const caption = ref(0)
watchEffect((cleanup) => {
  if (!stacked.value || !motion.value || compact.value || homeContent.value) {
    caption.value = 0
    return
  }
  if (visibility.value !== 'visible' || activeCapability.value || open.value || y.value > window.innerHeight) return
  const timer = window.setInterval(() => {
    caption.value = (caption.value + 1) % capabilities.value.length
  }, 3800)
  cleanup(() => window.clearInterval(timer))
})
type LandingDropdown = 'products' | 'resources'
const activeDropdown = ref<LandingDropdown | null>(null)
const dropdownPinned = ref(false)
const activeDropdownElement = ref<HTMLElement | null>(null)
const activeDropdownTrigger = ref<HTMLButtonElement | null>(null)
const nav = ref<HTMLElement>()
const trigger = ref<InstanceType<typeof PIconButton>>()
onClickOutside(nav, () => {
  open.value = false
  closeDropdown()
})
function openDropdown(menu: LandingDropdown, element: HTMLElement, pinned = false) {
  if (activeDropdown.value === menu && dropdownPinned.value && !pinned) return
  activeDropdown.value = menu
  dropdownPinned.value = pinned
  activeDropdownElement.value = element
  activeDropdownTrigger.value = element.querySelector('button')
}
function toggleDropdown(menu: LandingDropdown, event: MouseEvent) {
  if (activeDropdown.value === menu && dropdownPinned.value) {
    closeDropdown()
    return
  }
  openDropdown(menu, (event.currentTarget as HTMLElement).parentElement!, true)
}
function handleDropdownPointerEnter(menu: LandingDropdown, event: PointerEvent) {
  if (event.pointerType === 'touch') return
  openDropdown(menu, event.currentTarget as HTMLElement)
}
function handleDropdownPointerLeave(event: PointerEvent) {
  const element = event.currentTarget as HTMLElement
  if (dropdownPinned.value || element.contains(document.activeElement)) return
  if (activeDropdownElement.value === element) closeDropdown()
}
function closeDropdown(restoreFocus = false) {
  const previousTrigger = activeDropdownTrigger.value
  activeDropdown.value = null
  dropdownPinned.value = false
  activeDropdownElement.value = null
  activeDropdownTrigger.value = null
  if (restoreFocus) previousTrigger?.focus()
}
function closeMenu() {
  if (activeDropdown.value) {
    closeDropdown(true)
    return
  }
  if (!open.value) return
  open.value = false
  trigger.value?.$el.focus()
}
function handleFocusOut(event: FocusEvent) {
  const nextTarget = event.relatedTarget as Node | null
  if (!nav.value?.contains(nextTarget)) {
    open.value = false
    closeDropdown()
    return
  }
  if (activeDropdownElement.value && nextTarget && !activeDropdownElement.value.contains(nextTarget)) {
    closeDropdown()
  }
}
function closeLinkMenu(event: MouseEvent) {
  if ((event.target as Element).closest('a')) {
    open.value = false
    closeDropdown()
  }
}
function handleGlobalKeydown(event: KeyboardEvent) {
  if (event.key !== 'Escape') return
  activeCapability.value = null
  if (!activeDropdown.value && !open.value) return
  event.preventDefault()
  closeMenu()
}
onMounted(() => {
  auth.checkAuth()
  if (!app.publicSettingsLoaded) app.fetchPublicSettings()
  window.addEventListener('keydown', handleGlobalKeydown)
})
onBeforeUnmount(() => window.removeEventListener('keydown', handleGlobalKeydown))
</script>

<template>
  <div v-if="homeContent" class="min-h-screen">
    <iframe v-if="/^https?:\/\//.test(homeContent)" :src="homeContent" :title="siteName" class="h-screen w-full border-0" allowfullscreen />
    <!-- Preserve the site administrator's full-page HTML override. -->
    <div v-else v-html="homeContent" />
  </div>
  <div v-else v-bind="appearance" class="passion-ui public-home" :class="{ compact }" :data-testid="compact ? 'compact-home' : 'default-home'">
    <header :class="{ scrolled: y > 0, expanded: open }">
      <nav ref="nav" class="limit" :aria-label="t('home.entry.menu')" @focusout="handleFocusOut">
        <a href="#start" class="brand" :aria-label="siteName" @click="open = false"><PublicLogo marketing width="24" height="24" /></a>
        <PIconButton ref="trigger" class="nav-trigger" :icon="open ? 'x' : 'menu'" :label="t(open ? 'common.close' : 'home.entry.menu')"
          :aria-expanded="open" aria-controls="home-links" @click="closeDropdown(); open = !open" />
        <div id="home-links" class="links" :class="{ open }" @click="closeLinkMenu">
          <div
            v-if="!compact || showPlaza"
            class="nav-dropdown"
            :class="{ 'is-open': activeDropdown === 'products' }"
            data-menu="products"
            @pointerenter="handleDropdownPointerEnter('products', $event)"
            @pointerleave="handleDropdownPointerLeave"
          >
            <button
              type="button"
              class="nav-dropdown-trigger"
              :aria-expanded="activeDropdown === 'products'"
              aria-controls="home-products-menu"
              @click="toggleDropdown('products', $event)"
            >
              {{ t('home.entry.products') }}
              <PIcon name="chevronDown" size="small" class="nav-chevron" />
            </button>
            <div id="home-products-menu" class="nav-dropdown-panel" :hidden="activeDropdown !== 'products'">
              <a v-if="!compact" href="#preview">{{ t('home.entry.preview') }} <PIcon name="arrowRight" size="small" class="nav-item-arrow" /></a>
              <RouterLink v-if="showPlaza" to="/model-plaza">{{ t('nav.modelPlaza') }} <PIcon name="arrowRight" size="small" class="nav-item-arrow" /></RouterLink>
            </div>
          </div>
          <div
            class="nav-dropdown"
            :class="{ 'is-open': activeDropdown === 'resources' }"
            data-menu="resources"
            @pointerenter="handleDropdownPointerEnter('resources', $event)"
            @pointerleave="handleDropdownPointerLeave"
          >
            <button
              type="button"
              class="nav-dropdown-trigger"
              :aria-expanded="activeDropdown === 'resources'"
              aria-controls="home-resources-menu"
              @click="toggleDropdown('resources', $event)"
            >
              {{ t('home.entry.resources') }}
              <PIcon name="chevronDown" size="small" class="nav-chevron" />
            </button>
            <div id="home-resources-menu" class="nav-dropdown-panel" :hidden="activeDropdown !== 'resources'">
              <a v-if="!compact" href="#examples">{{ t('home.entry.examples') }} <PIcon name="arrowRight" size="small" class="nav-item-arrow" /></a>
              <RouterLink to="/model-status">{{ t('nav.modelStatus') }} <PIcon name="arrowRight" size="small" class="nav-item-arrow" /></RouterLink>
              <a v-if="docUrl" :href="docUrl" target="_blank" rel="noopener noreferrer">
                {{ t('home.docs') }} <PIcon name="externalLink" size="small" class="nav-item-arrow" />
              </a>
            </div>
          </div>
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
          <PublicLogo v-if="compact" marketing width="60" height="60" />
          <GatewayLight
            v-else
            class="hero-mark"
            :dark="appearance['data-theme'] === 'dark'"
            :palette="appearance['data-palette']"
            :label="t('home.entry.gatewayMark')"
          />
          <h1 id="home-title"><bdi>{{ siteName }}</bdi><span v-if="!compact">{{ t('home.entry.gateway') }}</span></h1>
          <p v-if="compact" class="subtitle">{{ siteSubtitle }}</p>
          <ul v-else class="capabilities" :class="{ exploring: activeCapability }">
            <li v-for="(item, index) in capabilities" :key="item.id" :class="{ current: caption === index }">
              <button
                type="button"
                :aria-expanded="activeCapability === item.id"
                :aria-controls="`home-${item.id}-detail`"
                :aria-label="item.label"
                @pointerenter="showCapability(item.id, $event)"
                @pointerleave="hideCapability(item.id, $event)"
                @click="activeCapability = activeCapability === item.id ? null : item.id"
                @focus="focusCapability(item.id, $event)"
                @blur="hideCapability(item.id, $event)"
              >
                <span :class="{ subtitle: item.id === 'models' }">{{ item.label }}</span>
                <span class="capability-reveal" :id="`home-${item.id}-detail`" :aria-hidden="activeCapability !== item.id">
                  <span :data-prefix="item.label">{{ item.detail }}</span>
                </span>
              </button>
            </li>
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
        <div class="families-viewport">
          <div class="families-track">
            <ul class="families" :aria-label="t('home.entry.families')">
              <li v-for="name in families" :key="name" :class="name.toLowerCase()">
                <ModelIcon :model="name === 'OpenAI' ? 'gpt' : name" size="26px" aria-hidden="true" />{{ name }}
              </li>
            </ul>
            <ul class="families families-clone" aria-hidden="true">
              <li v-for="name in families" :key="`clone-${name}`" :class="name.toLowerCase()">
                <ModelIcon :model="name === 'OpenAI' ? 'gpt' : name" size="26px" aria-hidden="true" />{{ name }}
              </li>
            </ul>
          </div>
        </div>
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
        <a class="signature" href="#start"><PublicLogo marketing width="24" height="24" />{{ siteName }}</a>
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
@font-face {
  font-family: 'Passion Geist';
  src: url('../assets/fonts/geist/geist-latin-wght-normal.woff2') format('woff2');
  font-weight: 100 900;
  font-display: swap;
}
.public-home {
  --p-font-sans: 'Passion Geist', 'PingFang SC', 'Microsoft YaHei', sans-serif;
  --paper: color-mix(in srgb, var(--p-color-surface) 98%, black);
  --ink: color-mix(in srgb, var(--p-color-text) 65%, black);
  --control: var(--p-color-surface);
  --rule: color-mix(in srgb, var(--p-color-border-subtle) 72%, var(--p-color-surface));
  --gutter: var(--p-space-24);
  --rail: 108px;
  font-family: var(--p-font-sans);
  font-variant-numeric: normal;
  min-height: 100svh;
  display: flex;
  flex-direction: column;
  overflow-x: clip;
  background: var(--paper);
  color: var(--ink);
}
.public-home[data-theme="dark"] {
  --paper: black;
  --ink: var(--p-color-text);
  --control: color-mix(in srgb, var(--p-color-surface) 40%, black);
  --rule: color-mix(in srgb, var(--ink) 17%, black);
}
.limit { width: min(1400px, 100% - 2 * var(--gutter)); margin-inline: auto; }
header { position: sticky; top: 0; z-index: var(--p-layer-navigation); background: var(--paper); }
header.scrolled { box-shadow: 0 1px var(--rule); }
nav, a, .actions, .links, .cta, .announcement span, .families, .families li, .colophon { display: flex; align-items: center; }
nav { min-height: var(--p-space-64); gap: var(--p-space-16); }
a { min-height: var(--p-target); width: fit-content; gap: var(--p-space-6); }
.brand img, .signature img { max-width: 88px; width: auto; height: 32px; object-fit: contain; }
.brand { flex-shrink: 0; padding-inline: 10px; margin-inline: -10px; min-height: 44px; }
.nav-trigger { display: none; }
.links { flex: 1; color: var(--p-color-text-secondary); }
.nav-dropdown { display: flex; align-items: center; min-height: var(--p-space-64); }
.brand :deep(.gateway-mark) { width: 21px; height: 21px; }
.nav-dropdown-trigger {
  display: flex;
  align-items: center;
  gap: var(--p-space-6);
  min-height: var(--p-target);
  padding: 0 var(--p-space-12);
  border: 0;
  background: transparent;
  color: inherit;
  font: inherit;
  cursor: pointer;
  transition: color 150ms ease;
}
.nav-dropdown-trigger:hover, .nav-dropdown.is-open .nav-dropdown-trigger { color: var(--ink); }
.nav-chevron { width: 12px; height: 12px; transition: transform 170ms ease; }
.nav-dropdown.is-open .nav-chevron { transform: rotate(180deg); }
.nav-dropdown-panel {
  position: absolute;
  inset: 100% 0 auto;
  z-index: var(--p-layer-popover);
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(180px, 250px));
  gap: var(--p-space-16);
  padding: var(--p-space-16) max(var(--gutter), (100% - 1400px) / 2) var(--p-space-24);
  border-bottom: 1px solid var(--rule);
  background: var(--paper);
}
.nav-dropdown-panel[hidden] { display: none; }
.nav-dropdown-panel > a {
  display: flex;
  width: 100%;
  min-height: var(--p-target);
  justify-content: flex-start;
  font-size: 1.25rem;
  font-weight: 400;
  border-radius: var(--p-radius-control);
  color: var(--ink);
  text-decoration: none;
  transition: background-color 140ms ease, color 140ms ease;
}
.nav-dropdown-panel > a:hover, .nav-dropdown-panel > a:focus-visible {
  color: var(--p-color-text-secondary);
  text-decoration: none;
}
.nav-item-arrow { opacity: 0; transform: translateX(-3px); transition: opacity 140ms ease, transform 140ms ease; }
.nav-dropdown-panel > a:hover .nav-item-arrow, .nav-dropdown-panel > a:focus-visible .nav-item-arrow { opacity: .7; transform: translateX(0); }
footer a:hover { color: var(--ink); text-decoration: underline; text-underline-offset: 4px; }
.actions { margin-inline-start: auto; gap: var(--p-space-12); color: var(--ink); }
.actions a, .actions :deep(.support.p-button), .read, .cta a {
  margin: 0;
  padding-inline: var(--p-space-12);
  border-radius: var(--p-radius-control);
  min-height: max(32px, var(--p-target));
  border: 1px solid var(--rule);
  background: var(--control);
  justify-content: center;
  font-weight: 500;
}
.actions .signup, .cta .primary { background: var(--ink); color: var(--paper); border-color: transparent; }
.actions a:hover, .actions :deep(.support.p-button:hover), .announcement:hover .read, .cta a:hover { background: var(--p-color-surface-muted); }
.actions .signup:hover, .cta .primary:hover { background: color-mix(in srgb, var(--ink) 85%, var(--paper)); }
main { scroll-margin-top: var(--p-space-64); }
.entry-hero {
  display: grid;
  position: relative;
  min-height: calc(100svh - var(--p-space-64) - var(--rail));
}
.announcement {
  position: absolute;
  top: var(--p-space-16);
  justify-self: center;
  z-index: 1;
  gap: var(--p-space-8);
  flex-wrap: wrap;
  justify-content: center;
  line-height: 1.5;
}
.announcement span { gap: var(--p-space-8); }
.announcement .p-badge { border-radius: var(--p-radius-round); padding: 3px 10px; flex: none; }
.announcement .read { border-radius: var(--p-radius-round); gap: var(--p-space-4); }
.capabilities, .families { list-style: none; padding: 0; margin: 0; }
.hero-content {
  display: grid;
  isolation: isolate;
  grid-template-columns: minmax(0, 1fr) auto minmax(0, 1fr);
  column-gap: var(--p-space-24);
  grid-template-areas: 'title mark list' 'buttons mark list';
  align-content: center;
  align-items: center;
  padding-block: 80px;
}
h1 { grid-area: title; max-width: 444px; font-size: 4rem; line-height: 1; font-weight: 400; overflow-wrap: anywhere; }
h1 span { display: block; }
.hero-mark { grid-area: mark; width: 192px; z-index: -1; transform: translateY(-8px); }
.capabilities {
  grid-area: list;
  justify-self: end;
  width: min(100%, 364px);
  padding: 28px var(--p-space-8);
  font: var(--p-type-body-large);
}
.capabilities button {
  display: grid;
  align-items: start;
  width: 100%;
  padding-block: .25em;
  text-align: start;
  font: inherit;
  color: inherit;
  white-space: pre-line;
  overflow-wrap: anywhere;
}
.capabilities button > span { grid-area: 1 / 1; }
.capability-reveal {
  display: grid;
  grid-template-rows: 0fr;
  color: var(--p-color-text-secondary);
  opacity: 0;
}
.capability-reveal > span { overflow: hidden; }
/* Reserve precisely the label's inline space, including wrapped translations. */
.capability-reveal > span::before { content: attr(data-prefix) ' '; visibility: hidden; }
.capabilities .capability-reveal[aria-hidden="false"] { grid-template-rows: 1fr; opacity: 1; }
.capabilities.exploring button[aria-expanded="false"] { color: var(--p-color-text-secondary); }
.capabilities button:focus-visible { outline: 2px solid var(--p-color-brand); outline-offset: 2px; }
.subtitle { white-space: pre-line; }
.cta { grid-area: buttons; gap: var(--p-space-12); margin-top: var(--p-space-32); flex-wrap: wrap; }
.cta a { min-height: max(40px, var(--p-target)); padding-inline: var(--p-space-12); border-radius: var(--p-radius-round); font-size: 1rem; line-height: 1.5; }
.public-home:not(.compact) .cta a { min-width: 124px; }
.public-home:not(.compact) .cta a + a { min-width: 130px; }
.families-viewport { position: relative; min-width: 0; overflow: hidden; }
.families-track { min-width: 0; }
.families { min-height: var(--rail); padding-bottom: var(--p-space-16); justify-content: space-between; gap: var(--p-space-40); }
.families-clone { display: none; }
.families li { flex: none; gap: var(--p-space-6); font-size: 1.375rem; line-height: 1.25; font-weight: 600; }
.families :deep(path) { fill: currentColor; }
.families :deep(svg) { filter: grayscale(1); opacity: .82; }
.families .claude { font: 600 1.625rem/1 Georgia, serif; }
.families .gemini { font-weight: 500; }
.families .deepseek { text-transform: lowercase; }
.showcase { display: grid; grid-template-columns: minmax(0, 2.75fr) minmax(0, 1fr); gap: var(--p-space-48) 10%; align-items: center; margin-block: clamp(144px, 23svh, 250px); scroll-margin-top: 96px; }
#examples { grid-template-columns: minmax(0, 1fr) minmax(0, 2.75fr); }
.showcase :deep(h2:first-child) { grid-column: 1/-1; font-size: 3.5rem; line-height: 1; font-weight: 450; white-space: pre-line; text-wrap: balance; }
.showcase :deep(.detail p) { margin-bottom: var(--p-space-32); font-size: 1.5rem; line-height: 1.333; text-wrap: pretty; }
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
@media (min-width: 961px) and (max-width: 999px) {
  .hero-content { column-gap: var(--p-space-16); }
}
@media (min-width: 961px) and (max-height: 739px) {
  .public-home:not(.compact) .entry-hero { margin-top: var(--p-space-64); }
  .announcement { top: calc(-1 * var(--p-space-48)); }
}
@media (min-width: 880px) {
  header:has(.nav-dropdown.is-open) ~ :is(main, footer) { opacity: .5; }
}
@media (max-width: 1199px) {
  .actions { gap: var(--p-space-8); }
  .showcase, #examples { column-gap: 6%; }
}
@media (max-width: 879px) {
  header.expanded, .links.open { background: var(--control); }
  .nav-trigger { display: inline-flex; margin-inline: auto -10px; }
  .public-home .nav-trigger.p-button:is(:hover, :active, [aria-expanded]) { color: var(--ink); border-color: transparent; background: transparent; }
  .nav-chevron { width: 20px; height: 20px; }
  .nav-trigger :deep(.p-icon) { --p-icon: var(--p-space-24); }
  .links { display: none; }
  .links.open {
    display: flex;
    flex-direction: column;
    align-items: stretch;
    position: absolute;
    inset: 100% 0 auto;
    height: calc(100dvh - var(--p-space-64));
    overflow-y: auto;
    overscroll-behavior: contain;
    padding: var(--p-space-24) var(--gutter) max(var(--p-space-24), env(safe-area-inset-bottom));
  }
  .nav-dropdown { display: block; min-height: auto; }
  .nav-dropdown-trigger { width: 100%; min-height: 44px; justify-content: space-between; padding: 0; font-size: 1.375rem; }
  .nav-dropdown-panel { background: transparent; position: static; grid-template-columns: 1fr; padding: 0 0 var(--p-space-12); gap: 0; border: 0; }
  .nav-dropdown-panel > a { min-height: 44px; font-size: 1.125rem; }
  .nav-item-arrow { opacity: .55; transform: none; }
  .actions { display: grid; gap: var(--p-space-12); margin: 0; grid-template-columns: 1fr; padding-top: var(--p-space-24); }
  .actions a, .actions :deep(.support.p-button) { width: 100%; font-size: 1rem; }
}
@media (max-width: 960px) {
  .entry-hero { grid-template-rows: auto 1fr; }
  .announcement { position: static; margin-top: var(--p-space-8); min-height: 32px; }
  .announcement .read { min-height: 32px; }
  .hero-content {
    display: flex;
    flex-direction: column;
    justify-content: center;
    text-align: center;
    padding-block: var(--p-space-64) 78px;
  }
  .hero-mark { width: 274px; margin-bottom: 108px; transform: none; }
  h1 { max-width: 100%; font-size: 3rem; line-height: 1.166667; }
  h1 span { display: inline; margin-inline-start: .25em; }
  .capabilities {
    display: grid;
    width: 100%;
    padding: 0;
    margin-top: var(--p-space-8);
    color: var(--p-color-text-secondary);
    font-family: var(--p-font-mono);
  }
  .capabilities li { grid-area: 1 / 1; align-self: center; min-width: 0; }
  .capabilities li:not(.current) { visibility: hidden; }
  .capabilities button { min-height: 44px; align-content: center; text-align: center; }
  .capabilities .capability-reveal { font-family: var(--p-font-sans); }
  .capabilities button > span { grid-area: auto; }
  .capability-reveal > span::before { content: none; }
  .cta { justify-content: center; margin-top: var(--p-space-16); }
  .cta a { max-width: 100%; overflow-wrap: anywhere; }
  .showcase, #examples { grid-template-columns: minmax(0, 1fr); gap: var(--p-space-32); margin-block: 120px; }
  .showcase :deep(h2:first-child) { font-size: 2.75rem; }
  .showcase :deep(.detail p) { font-size: 1.125rem; margin-bottom: var(--p-space-12); }
  .directory { grid-template-columns: 1fr 1fr; }
  .families-viewport { margin-inline: calc(-1 * var(--gutter)); }
  .families-track {
    display: flex;
    width: max-content;
    gap: var(--p-space-48);
    animation: home-family-marquee 30s linear infinite;
  }
  .families-track:focus-within, .families-viewport:active .families-track { animation-play-state: paused; }
  @media (hover: hover) {
    .families-track:hover { animation-play-state: paused; }
  }
  .families { padding-bottom: 0; width: max-content; min-height: var(--rail); justify-content: flex-start; gap: var(--p-space-48); }
  .families-clone { display: flex; }
  .families li { font-size: 1.125rem; }
  .families .claude { font-size: 1.375rem; }
}
@media (max-width: 759px) {
  .hero-content { padding-bottom: 65px; }
  .hero-mark { width: 168px; margin-bottom: 50px; }
  h1 span { display: block; margin-inline-start: 0; }
  .showcase, #examples { gap: var(--p-space-24); margin-block: 96px; }
  .showcase :deep(h2:first-child) { font-size: 2rem; }
  .directory { gap: var(--p-space-24); padding-block: var(--p-space-32); }
  .signature { grid-column: 1/-1; }
}
@media (max-width: 519px) {
  .announcement { margin-top: 0; flex-direction: column; }
  .announcement > span:first-child { min-height: var(--p-space-24); }
  .cta { width: 100%; }
  .capabilities { font-size: .9375rem; }
}
@media (max-width: 400px) {
  .cta a { width: 100%; }
}
@media (max-width: 359px) {
  h1 { font-size: 2.75rem; }
  .capabilities { font-size: .875rem; }
  .showcase :deep(h2:first-child) { font-size: 1.75rem; }
}
@media (prefers-reduced-motion: no-preference) {
  .public-home, header, a, .read { transition: background-color var(--p-motion-theme), color var(--p-motion-theme); }
  main, footer { transition: opacity 180ms ease; }
  .nav-dropdown-panel, .links.open { animation: home-menu-in 180ms ease-out; }
  .brand:has(svg) { position: relative; }
  .brand:has(svg)::after {
    content: '>_';
    position: absolute;
    inset: 50% auto auto 50%;
    transform: translate(-50%, -50%) scale(.7);
    opacity: 0;
    font: 700 1rem/1 var(--p-font-mono);
    transition: opacity 140ms, transform 180ms;
  }
  .brand :deep(.gateway-mark) { transition: opacity 120ms, transform 180ms; }
  .brand:is(:hover, :focus-visible, :active) :deep(.gateway-mark) { opacity: 0; transform: rotate(-12deg) scale(.7); }
  .brand:is(:hover, :focus-visible, :active)::after { opacity: 1; transform: translate(-50%, -50%); animation: home-brand-in 480ms ease-out; }
  .capabilities button { transition: color var(--p-motion-theme); }
  .capability-reveal {
    transition: grid-template-rows var(--p-motion-theme) var(--p-motion-easing), opacity var(--p-motion-control);
  }
}
@media (pointer: coarse) {
  .capabilities button { min-height: 44px; align-content: center; }
}
@media (prefers-reduced-motion: reduce) {
  .nav-chevron, .nav-item-arrow { transition: none; }
  .families-viewport { overflow-x: auto; }
  .families-track { animation: none; }
  .families-clone { display: none; }
}
@media (max-width: 960px) and (prefers-reduced-motion: no-preference) {
  .capabilities li.current button > span:first-child { animation: home-caption 380ms steps(8, end); }
}
@keyframes home-caption {
  from { clip-path: inset(0 100% 0 0); opacity: .4; }
  to { clip-path: inset(0); opacity: 1; }
}
@keyframes home-menu-in {
  from { opacity: 0; transform: translateY(-4px); }
}
@keyframes home-brand-in {
  0% { transform: translate(-50%, -30%) scale(.72); }
  55% { transform: translate(-50%, -58%) scale(1.08); }
}
@keyframes home-family-marquee {
  to { transform: translate3d(calc(-50% - var(--p-space-24)), 0, 0); }
}
</style>
