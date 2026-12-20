<script setup lang="ts">
import { computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores'
import { usePassionAppearance } from '@/composables/usePassionAppearance'
import PublicLogo from './PublicLogo.vue'
import PublicPreferences from './PublicPreferences.vue'

const { t } = useI18n()
const app = useAppStore()
defineProps<{ appearance?: 'default' | 'login' | 'register'; title?: string; description?: string }>()
const theme = usePassionAppearance()
const siteName = computed(() => app.cachedPublicSettings?.site_name || app.siteName || 'Passion API')
onMounted(() => { if (!app.publicSettingsLoaded) app.fetchPublicSettings() })
</script>

<template>
  <div class="passion-ui auth-shell" v-bind="theme">
    <header><PublicPreferences /></header>
    <main>
      <RouterLink class="auth-logo" to="/home" :aria-label="t('home.entry.back')" :title="siteName">
        <PublicLogo width="44" height="44" />
      </RouterLink>
      <h1 v-if="title" :class="{ 'has-description': description }">{{ title }}</h1>
      <h1 v-else-if="appearance === 'login' || appearance === 'register'">
        {{ t(`home.entry.${appearance}`, { site: siteName }) }}
      </h1>
      <h1 v-else>{{ siteName }}</h1>
      <p v-if="description" class="auth-description">{{ description }}</p>
      <slot />
      <footer v-if="$slots.footer"><slot name="footer" /></footer>
    </main>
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
main :deep(.entry-form .p-input) { min-height: 44px; border-color: color-mix(in srgb, var(--p-color-border-control) 60%, var(--p-color-surface)); }
main :deep(.entry-form .p-input:has([aria-invalid='true'])) { border-color: var(--p-color-danger); }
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
</style>
