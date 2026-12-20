<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { usePassionAppearance } from '@/composables/usePassionAppearance'
import { useAppStore } from '@/stores/app'
import { useAuthStore } from '@/stores/auth'
import PublicLogo from '@/components/layout/PublicLogo.vue'
import PublicPreferences from '@/components/layout/PublicPreferences.vue'

withDefaults(defineProps<{ loginRedirect?: string }>(), { loginRedirect: '/model-plaza' })
const { t } = useI18n()
const app = useAppStore()
const auth = useAuthStore()
const appearance = usePassionAppearance()
const siteName = computed(() => app.cachedPublicSettings?.site_name || app.siteName || 'Passion API')
</script>

<template>
  <header v-bind="appearance" class="passion-ui plaza-nav-bar">
    <nav>
      <RouterLink class="site" to="/home">
        <PublicLogo width="28" height="28" />
        <span>{{ siteName }}</span>
      </RouterLink>
      <PublicPreferences />
      <RouterLink v-if="auth.isAuthenticated" class="nav-link" :to="auth.isAdmin ? '/admin/dashboard' : '/dashboard'">
        {{ t('modelPlaza.nav.backToDashboard') }}
      </RouterLink>
      <RouterLink v-else class="nav-link" :to="{ path: '/login', query: { redirect: loginRedirect } }">
        {{ t('modelPlaza.nav.login') }}
      </RouterLink>
    </nav>
  </header>
</template>

<style scoped>
.plaza-nav-bar { border-bottom: 1px solid var(--p-color-border-subtle); }
nav, .site, .nav-link { display: flex; align-items: center; gap: var(--p-space-8); }
nav {
  min-height: var(--p-size-header);
  max-width: var(--p-layout-content-max);
  margin: 0 auto;
  padding: var(--p-space-4) var(--p-gutter);
}
.site { min-width: 0; margin-right: auto; font: var(--p-type-section); }
.site img, .nav-link { flex: none; }
.site span { white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
.nav-link { min-height: var(--p-target); font: var(--p-type-label); color: var(--p-color-primary); }
.nav-link:hover { text-decoration: underline; }
@media (max-width: 379px) {
  .site span { position: absolute; width: 1px; height: 1px; clip-path: inset(50%); }
}
</style>
