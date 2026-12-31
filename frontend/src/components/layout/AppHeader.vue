<template>
  <header class="app-header-shell theme-crisp sticky top-0 z-50">
    <div class="app-header-ambient" aria-hidden="true"></div>
    <div class="app-header-toolbar">
      <div class="app-header-title-group">
        <button
          type="button"
          data-test="header-sidebar-toggle"
          class="app-header-icon-button"
          :aria-label="sidebarToggleLabel"
          aria-controls="app-sidebar"
          :aria-expanded="isMobileViewport ? appStore.mobileOpen : !appStore.sidebarCollapsed"
          @click="toggleNavigation"
        >
          <Icon :name="sidebarToggleIcon" size="md" />
        </button>

        <div class="app-header-page-title min-w-0">
          <h1 class="truncate text-base font-bold text-slate-950 dark:text-white">{{ pageTitle }}</h1>
          <p v-if="pageDescription" class="mt-0.5 max-w-xl truncate text-xs text-slate-500 dark:text-dark-400">
            {{ pageDescription }}
          </p>
        </div>
      </div>

      <div class="app-header-actions">
        <template v-if="user">
          <HeaderBalance :amount="user.balance" />
          <span class="app-header-divider" aria-hidden="true"></span>
        </template>
        <div data-test="header-locale-switcher">
          <PublicPreferences :show-theme="false" />
        </div>
        <PIconButton
          data-test="header-theme-toggle"
          class="app-header-icon-button"
          :icon="appStore.isDarkTheme ? 'sun' : 'moon'"
          :label="t(appStore.isDarkTheme ? 'home.switchToLight' : 'home.switchToDark')"
          :tooltip="false"
          @click="appStore.setTheme(!appStore.isDarkTheme)"
        />
        <AnnouncementBell v-if="user" />
      </div>
    </div>
  </header>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useMediaQuery } from '@vueuse/core'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useAppStore, useAuthStore } from '@/stores'
import { useAdminSettingsStore } from '@/stores/adminSettings'
import { PIconButton } from '@/components/passion'
import AnnouncementBell from '@/components/common/AnnouncementBell.vue'
import PublicPreferences from './PublicPreferences.vue'
import HeaderBalance from './HeaderBalance.vue'
import Icon from '@/components/icons/Icon.vue'
import { resolveRouteMetaKeys } from '@/router/title'
import { resolveSiteBillingMode } from '@/utils/siteBillingMode'

const route = useRoute()
const { t } = useI18n()
const appStore = useAppStore()
const authStore = useAuthStore()
const adminSettingsStore = useAdminSettingsStore()
const isMobileViewport = useMediaQuery('(max-width: 1023px)')

const user = computed(() => authStore.user)
const sidebarToggleLabel = computed(() => {
  if (isMobileViewport.value) return t('common.toggleMenu')
  return t(appStore.sidebarCollapsed ? 'common.expand' : 'common.collapse')
})
const sidebarToggleIcon = computed(() => {
  if (isMobileViewport.value) return appStore.mobileOpen ? 'x' : 'menu'
  return appStore.sidebarCollapsed ? 'panelLeftOpen' : 'panelLeftClose'
})

const routeMetaKeys = computed(() => resolveRouteMetaKeys(route, {
  billingMode: resolveSiteBillingMode(appStore.cachedPublicSettings),
}))

const pageTitle = computed(() => {
  if (route.name === 'CustomPage') {
    const id = route.params.id as string
    const publicItems = appStore.cachedPublicSettings?.custom_menu_items ?? []
    const menuItem = publicItems.find((item) => item.id === id)
      ?? (authStore.isAdmin ? adminSettingsStore.customMenuItems.find((item) => item.id === id) : undefined)
    if (menuItem?.label) return menuItem.label
  }
  const titleKey = routeMetaKeys.value.titleKey
  return titleKey ? t(titleKey) : (route.meta.title as string) || ''
})

const pageDescription = computed(() => {
  const descriptionKey = routeMetaKeys.value.descriptionKey
  return descriptionKey ? t(descriptionKey) : (route.meta.description as string) || ''
})

function toggleNavigation() {
  if (isMobileViewport.value) {
    appStore.toggleMobileSidebar()
    return
  }
  appStore.toggleSidebar()
}
</script>

<style scoped>
.app-header-shell {
  --header-rule: rgb(148 163 184 / 18%);
  border-bottom: 1px solid rgb(var(--brand-rgb) / 14%);
  background:
    linear-gradient(110deg, rgb(var(--brand-rgb) / 8%), rgb(var(--brand-rgb) / 3%) 44%, transparent 78%),
    rgb(255 255 255 / 92%);
  box-shadow: inset 0 1px 0 rgb(255 255 255 / 90%), 0 2px 8px rgb(15 23 42 / 2%);
}

.dark .app-header-shell {
  --header-rule: rgb(255 255 255 / 9%);
  border-bottom-color: rgb(147 197 253 / 14%);
  background:
    linear-gradient(110deg, rgb(96 165 250 / 8%), rgb(96 165 250 / 3%) 44%, transparent 78%),
    rgb(31 34 39 / 96%);
  box-shadow: inset 0 1px 0 rgb(255 255 255 / 3%), 0 2px 8px rgb(0 0 0 / 6%);
}

.app-header-ambient {
  position: absolute;
  inset: 0;
  z-index: -1;
  overflow: hidden;
  pointer-events: none;
}

.app-header-ambient::before {
  position: absolute;
  inset: 0 -40%;
  background: linear-gradient(108deg, transparent 15%, rgb(var(--brand-rgb) / 6%) 35%, rgb(255 255 255 / 35%) 50%, rgb(var(--brand-rgb) / 6%) 65%, transparent 85%);
  content: '';
  animation: header-ambient-drift 12s ease-in-out infinite alternate;
}

.dark .app-header-ambient::before {
  background: linear-gradient(108deg, transparent 15%, rgb(96 165 250 / 5%) 35%, rgb(191 219 254 / 4%) 50%, rgb(96 165 250 / 5%) 65%, transparent 85%);
}

.app-header-toolbar {
  position: relative;
  display: flex;
  min-height: 3.75rem;
  align-items: center;
  justify-content: space-between;
  gap: 1rem;
  padding: 0.5rem 1rem;
}

.app-header-title-group,
.app-header-actions {
  display: flex;
  min-width: 0;
  align-items: center;
}

.app-header-title-group { gap: 0.75rem; }
.app-header-actions { flex: 0 0 auto; gap: 0.5rem; }

.app-header-icon-button {
  display: inline-flex;
  width: 2.5rem;
  height: 2.5rem;
  flex: 0 0 auto;
  align-items: center;
  justify-content: center;
  border: 1px solid transparent;
  border-radius: 0.625rem;
  color: rgb(71 85 105);
  transition: background-color 150ms ease, color 150ms ease, border-color 150ms ease;
}

.app-header-icon-button:hover,
.app-header-icon-button:focus-visible {
  border-color: rgb(var(--brand-rgb) / 14%);
  background: rgb(var(--brand-rgb) / 7%);
  color: var(--brand-700);
  outline: none;
}

.dark .app-header-icon-button { color: rgb(203 213 225); }
.dark .app-header-icon-button:hover,
.dark .app-header-icon-button:focus-visible {
  border-color: rgb(96 165 250 / 18%);
  background: rgb(96 165 250 / 10%);
  color: rgb(191 219 254);
}

@keyframes header-ambient-drift {
  from { transform: translateX(-3%); opacity: 0.45; }
  to { transform: translateX(3%); opacity: 0.8; }
}

@media (max-width: 639px) {
  .app-header-toolbar { min-height: 3.5rem; gap: 0.25rem; padding-inline: 0.625rem; }
  .app-header-title-group { gap: 0.375rem; }
  .app-header-actions { gap: 0.125rem; }
  .app-header-page-title p { display: none; }
  .app-header-page-title h1 { font-size: 0.9375rem; }
  .app-header-icon-button { width: 2.5rem; height: 2.5rem; }
}

@media (prefers-reduced-motion: reduce) {
  .app-header-ambient::before { animation: none; }
  .app-header-icon-button { transition: none; }
}

:global(html.model-status-mobile-header-hidden .app-header-shell) {
  opacity: 0;
  pointer-events: none;
  transform: translateY(-100%);
  visibility: hidden;
}

@media (max-width: 767px) {
  :global(.app-header-shell) {
    max-height: 6rem;
    overflow: visible;
    transition: opacity 180ms ease, transform 180ms ease, visibility 180ms ease;
  }
}
</style>
