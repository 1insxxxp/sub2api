<script setup lang="ts">
import { computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores'
import { usePassionAppearance } from '@/composables/usePassionAppearance'
import PublicLogo from './PublicLogo.vue'
import PublicPreferences from './PublicPreferences.vue'
import '@/styles/public-brand.css'

const { t } = useI18n()
const app = useAppStore()
const props = defineProps<{ appearance?: 'default' | 'login' | 'register' | 'verify'; title?: string; description?: string }>()
const isEntry = computed(() => props.appearance === 'login' || props.appearance === 'register')
const hasHeaderBrand = computed(() => isEntry.value || props.appearance === 'verify')
const theme = usePassionAppearance()
const siteName = computed(() => app.cachedPublicSettings?.site_name || app.siteName || 'Passion API')
onMounted(() => { if (!app.publicSettingsLoaded) app.fetchPublicSettings() })
</script>

<template>
  <div class="passion-ui auth-shell" :class="[{ 'public-entry': hasHeaderBrand }, `auth-shell--${appearance || 'default'}`]" v-bind="theme">
    <header>
      <RouterLink v-if="hasHeaderBrand" class="entry-brand" to="/home" :aria-label="t('home.entry.back')" :title="siteName">
        <PublicLogo width="24" height="24" />
        <span v-if="appearance === 'register'">{{ siteName }}</span>
      </RouterLink>
      <div v-if="hasHeaderBrand" class="entry-header-actions">
        <PublicPreferences />
        <slot name="header-action" />
      </div>
      <PublicPreferences v-else-if="!hasHeaderBrand" />
    </header>
    <main>
      <RouterLink v-if="!hasHeaderBrand" class="auth-logo" to="/home" :aria-label="t('home.entry.back')" :title="siteName">
        <PublicLogo width="44" height="44" />
      </RouterLink>
      <h1 v-if="title" :class="{ 'has-description': description }">{{ title }}</h1>
      <h1 v-else-if="appearance === 'login' || appearance === 'register'">
        {{ t(`home.entry.${appearance === 'register' ? 'registerHeading' : 'login'}`, { site: siteName }) }}
      </h1>
      <h1 v-else>{{ siteName }}</h1>
      <p v-if="description" class="auth-description">{{ description }}</p>
      <slot />
      <footer v-if="$slots.footer"><slot name="footer" /></footer>
    </main>
    <div v-if="$slots.legal" :class="isEntry ? 'entry-bottom' : 'auth-legal'"><slot name="legal" /></div>
  </div>
</template>

<style scoped>
.auth-shell {
  min-height: 100vh;
  min-height: 100svh;
  display: flex;
  flex-direction: column;
  padding: env(safe-area-inset-top) var(--p-gutter) calc(68px + env(safe-area-inset-bottom));
}
header { display: flex; justify-content: flex-end; align-items: center; min-height: 68px; }
main { width: min(100%, 356px); margin: auto; padding-block: var(--p-space-24); }
.auth-logo { display: block; width: fit-content; margin: auto; border-radius: var(--p-radius-control); }
.auth-logo img { width: auto; height: 44px; max-width: 160px; object-fit: contain; }
h1 { margin: var(--p-space-16) auto var(--p-space-32); text-align: center; font: var(--p-type-page); text-wrap: balance; overflow-wrap: anywhere; }
main :deep(.waiting) { display: flex; gap: var(--p-space-8); align-items: center; justify-content: center; color: var(--p-color-text-secondary); }
h1.has-description { margin-bottom: var(--p-space-8); }
.auth-description { color: var(--p-color-text-secondary); text-align: center; margin-bottom: var(--p-space-24); font: var(--p-type-body); overflow-wrap: anywhere; }
main :deep(.entry-link) { display: inline-flex; gap: var(--p-space-8); align-items: center; justify-content: center; min-height: var(--p-size-touch-target); color: var(--p-color-brand); }
footer { margin-top: var(--p-space-24); text-align: center; color: var(--p-color-text-secondary); }
footer :deep(a), main :deep(.forgot-link) {
  color: var(--p-color-brand);
  display: inline-flex;
  align-items: center;
  min-height: var(--p-target);
  font-weight: 500;
  margin-inline-start: var(--p-space-4);
}
main :deep(a:hover) { text-decoration: underline; text-underline-offset: 3px; }
main :deep(.entry-form), main :deep(.entry-providers) { display: grid; grid-template-columns: minmax(0, 1fr); gap: var(--p-space-16); }
.auth-shell:not(.public-entry) main :deep(.entry-form .p-input) { min-height: 44px; border-color: color-mix(in srgb, var(--p-color-border-control) 60%, var(--p-color-surface)); }
.auth-shell:not(.public-entry) main :deep(.entry-form .p-input:has([aria-invalid='true'])) { border-color: var(--p-color-danger); }
main :deep(.p-input:has(.p-icon-button)) { padding-inline-end: 0; }
main :deep(.p-input .p-icon-button) { margin-block: -1px; color: var(--p-color-text-secondary); }
main :deep(.entry-submit) { min-height: 44px; font: var(--p-type-body); font-weight: 600; }
main :deep(.entry-providers) { gap: var(--p-space-12); margin-top: var(--p-space-20); }
main :deep(.entry-providers > p) { display: flex; gap: var(--p-space-12); align-items: center; font: var(--p-type-caption); color: var(--p-color-text-secondary); }
main :deep(.entry-providers > p)::before, main :deep(.entry-providers > p)::after { content: ''; height: 1px; flex: 1; background: var(--p-color-border-subtle); }
main :deep(.entry-providers button) {
  min-height: 44px;
  border: 1px solid var(--p-color-border-control);
  border-radius: var(--p-radius-control);
  color: var(--p-color-text);
  background: var(--p-color-surface);
  box-shadow: none;
}
main :deep(.entry-providers button:enabled:hover) { background: var(--p-color-hover); }
@media (prefers-reduced-motion: no-preference) {
  main { animation: enter var(--p-motion-overlay-enter) var(--p-motion-easing); }
  @keyframes enter { from { opacity: 0; transform: translateY(var(--p-motion-max-translate)); } }
}
.public-entry { padding: env(safe-area-inset-top) 24px max(16px, env(safe-area-inset-bottom)); }
.public-entry > header { min-height: 64px; justify-content: space-between; gap: 16px; }
.entry-brand { display: inline-flex; align-items: center; gap: 5px; min-height: 44px; min-width: 44px; color: var(--public-ink); }
.entry-brand :deep(.gateway-mark) { width: 24px; height: 24px; flex: none; }
.entry-brand :deep(img) { width: auto; height: 28px; max-width: 96px; object-fit: contain; }
.entry-brand span { max-width: 300px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; font-size: 25px; font-weight: 600; line-height: 32px; }
.public-entry header :deep(.entry-switch) { display: inline-flex; align-items: center; justify-content: center; flex: none; min-height: 32px; border: 1px solid var(--p-color-border-control); border-radius: 6px; padding: 0 12px; font-size: 14px; line-height: 20px; }
.public-entry header :deep(.entry-switch:hover) { background: var(--p-color-hover); }
.public-entry main { padding: 0; margin: 0 auto; }
.public-entry h1 { margin: 0 0 24px; font-size: 32px; line-height: 40px; font-weight: 600; white-space: pre-line; letter-spacing: 0; }
.auth-shell--login main { width: min(100%, 320px); }
.auth-shell--login { display: grid; grid-template-rows: auto minmax(auto, 1fr) auto; row-gap: 32px; }
.auth-shell--login > main { align-self: center; }
.auth-shell--login > .entry-bottom { margin-top: 0; padding-top: 16px; }
.auth-shell--verify { display: grid; grid-template-rows: auto minmax(auto, 1fr) auto; row-gap: 0; }
.auth-shell--verify > header { min-height: 64px; justify-content: space-between; }
.auth-shell--verify > main { align-self: center; width: min(100%, 328px); margin: 0 auto; padding: 24px 0; }
.auth-shell--verify h1 { margin: 0 0 24px; font-size: 32px; line-height: 40px; font-weight: 600; }
.auth-shell--verify .auth-legal { margin-top: 0; padding-top: 16px; text-align: center; color: var(--p-color-text-secondary); font-size: 12px; line-height: 20px; }
.auth-shell--verify .auth-legal :deep(nav) { display: flex; flex-wrap: wrap; justify-content: center; gap: 16px; }
.auth-shell--verify .auth-legal :deep(a) { display: inline-flex; align-items: center; min-height: 32px; color: inherit; }
.auth-shell--verify .auth-legal :deep(a:hover) { color: var(--public-ink); }
.auth-shell--register main { width: min(100%, 552px); margin-top: 72px; padding: 64px 79px 24px; border: 1px solid var(--public-rule); border-radius: 8px; background: var(--public-control); }
.auth-shell--register h1 { margin-bottom: 32px; }
.public-entry main :deep(.entry-form), .public-entry main :deep(.entry-providers) { gap: 16px; }
.public-entry main :deep(.entry-providers) { margin: 16px 0 0; }
.public-entry main :deep(.entry-divider) { height: 1px; background: var(--public-rule); }
.public-entry main :deep(.entry-provider-stack) { display: grid; gap: 16px; }
.public-entry main :deep(.entry-input > label) { position: absolute; width: 1px; height: 1px; overflow: hidden; clip-path: inset(50%); white-space: nowrap; }
.public-entry main :deep(.entry-input) { gap: 0; }
.public-entry main :deep(.entry-input:has(.p-help)) { gap: 6px; }
.public-entry main :deep(.p-input), .public-entry main :deep(.entry-submit), .public-entry main :deep(.entry-providers button) { min-height: 40px; border-radius: 8px; font-size: 16px; line-height: 24px; font-weight: 500; }
.public-entry main :deep(.p-input) {
  box-sizing: border-box;
  min-height: 40px;
  padding-inline: 12px;
  border: 0;
  border-radius: 8px;
  outline: none;
  background: var(--public-input-surface);
  color: var(--public-input-text);
  box-shadow: var(--public-input-shadow);
  transition: box-shadow 150ms cubic-bezier(.4, 0, .2, 1);
}
.public-entry main :deep(.p-input input) {
  box-sizing: border-box;
  min-height: 40px;
  color: var(--public-input-text);
  font-size: 16px;
  font-weight: 400;
  line-height: 24px;
}
.public-entry main :deep(.entry-form .p-input input:autofill),
.public-entry main :deep(.entry-form .p-input input:-webkit-autofill) {
  background-color: var(--public-input-surface);
  -webkit-box-shadow: 0 0 0 1000px var(--public-input-surface) inset;
  box-shadow: 0 0 0 1000px var(--public-input-surface) inset;
  -webkit-text-fill-color: var(--public-input-text);
  caret-color: var(--public-input-text);
}
.auth-shell.public-entry main :deep(.p-input::before) { content: none; }
.auth-shell.public-entry main :deep(.p-input) { background-clip: border-box; }
.public-entry main :deep(.p-input input::placeholder) { color: var(--public-input-placeholder); opacity: 1; }
.public-entry main :deep(.p-input .p-icon-button) { min-height: 40px; }
.public-entry main :deep(.p-input:hover:not(:focus-within):not(:has(input:disabled)):not(:has([aria-invalid='true']))) { box-shadow: var(--public-input-shadow-hover); }
.public-entry main :deep(.p-input:focus-within) {
  outline: none;
  box-shadow: var(--public-input-shadow-focus);
}
.public-entry main :deep(.p-input:has([aria-invalid='true'])) { box-shadow: 0 0 0 1px var(--p-color-danger); }
.public-entry main :deep(.p-input:has([aria-invalid='true']):focus-within) {
  box-shadow: 0 0 0 1px var(--p-color-danger), 0 0 0 4px var(--public-input-focus-ring);
}
.public-entry main :deep(.entry-providers button) { width: 100%; height: auto; padding-block: 4px; background: var(--public-control); overflow-wrap: anywhere; white-space: normal; }
.public-entry main :deep(.entry-providers .entry-text-button) { background: transparent; border: 0; font-weight: 400; }
.public-entry main :deep(.entry-providers button span) { font-weight: 500; }
.public-entry main :deep(.entry-text-button) { display: flex; align-items: center; justify-content: center; gap: 6px; min-height: 40px; width: 100%; font-size: 16px; line-height: 24px; }
.public-entry main :deep(.entry-text-button:hover) { color: var(--p-color-brand); }
.public-entry main :deep(.entry-email-link) { margin-top: 16px; color: var(--p-color-brand); }
.auth-shell--register main :deep(.entry-submit) { width: 100%; margin-top: 16px; }
.public-entry main :deep(.entry-agreement) { margin-top: 20px; font-size: 13px; }
.public-entry main :deep(.entry-email-back) { margin-top: 16px; }
.public-entry main :deep(.entry-form .forgot-link) { margin-top: -8px; font-size: 14px; line-height: 20px; }
.public-entry footer { margin-top: 32px; font-size: 16px; line-height: 24px; }
.auth-shell--register footer { font-size: 14px; }
.entry-bottom { display: flex; flex-wrap: wrap; align-items: center; justify-content: center; gap: 12px; margin-top: auto; padding-top: 48px; font-size: 12px; line-height: 20px; color: var(--p-color-text-secondary); }
.entry-bottom :deep(nav) { display: flex; flex-wrap: wrap; align-items: center; justify-content: center; gap: 12px; }
.entry-header-actions { display: flex; align-items: center; justify-content: flex-end; flex: none; gap: 8px; }
.entry-header-actions :deep(.public-preferences .p-button) { min-height: 36px; min-width: 36px; border: 0; }
@media (max-width: 639px) {
  .public-entry { padding-inline: 16px; }
  .public-entry > header { padding-inline-start: 8px; }
  .entry-brand span { max-width: 180px; font-size: 23px; line-height: 28px; }
  .auth-shell--login { display: grid; grid-template-rows: auto minmax(auto, 1fr) auto; row-gap: 0; }
  .auth-shell--login main { align-self: center; margin: 0 auto; }
  .auth-shell--login > .entry-bottom { margin-top: 0; }
  .auth-shell--verify > main { align-self: center; margin: 0 auto; padding-block: 24px; }
  .auth-shell--verify h1 { font-size: 28px; line-height: 36px; }
  .auth-shell--register main { margin-top: 40px; padding: 40px 15px 16px; }
  .auth-shell--register h1 { font-size: 24px; line-height: 32px; }
}
@media (max-width: 359px) {
  /* Keep the mobile header intentional instead of truncating the wordmark. */
  .entry-brand span { display: none; }
}
@media (max-width: 1023px), (pointer: coarse) {
  .public-entry header :deep(.entry-switch) { position: relative; }
  .public-entry header :deep(.entry-switch::after) { content: ''; position: absolute; inset: -7px 0; }
  .entry-bottom :deep(nav a) { display: inline-flex; align-items: center; min-height: 44px; }
  .public-entry main :deep(.p-input), .public-entry main :deep(.entry-submit), .public-entry main :deep(.entry-providers button), .public-entry main :deep(.entry-text-button) { min-height: 44px; }
  .public-entry main :deep(.p-input input), .public-entry main :deep(.p-input .p-icon-button) { min-height: 44px; }
  .entry-header-actions :deep(.public-preferences .p-button) { min-height: 44px; min-width: 44px; }
}
@media (prefers-reduced-motion: reduce) {
  .public-entry main :deep(.p-input) { transition: none; }
}
@media (forced-colors: active) {
  .public-entry main :deep(.p-input) { border: 1px solid CanvasText; box-shadow: none; }
  .public-entry main :deep(.p-input:focus-within) { outline: 2px solid Highlight; outline-offset: 2px; }
  .public-entry main :deep(.p-input:has([aria-invalid='true'])) { border-color: Mark; }
}
@media (prefers-reduced-motion: no-preference) {
  .public-entry main { animation: none; }
}
</style>
