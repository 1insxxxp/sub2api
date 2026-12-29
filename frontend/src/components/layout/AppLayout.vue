<template>
  <div
    class="admin-shell passion-workspace-shell min-h-screen overflow-x-clip"
    :class="{
      'passion-admin-shell': adminDesign,
      'passion-user-shell': !adminDesign,
      'admin-dashboard-shell': route.path === '/admin/dashboard',
    }"
  >
    <div
      :class="{
        'app-shell-image-studio': route.path === '/images',
      }"
    >
      <div v-if="route.path !== '/model-status'" class="app-shell-ambient-glow app-shell-ambient-glow-top pointer-events-none fixed inset-0 bg-[linear-gradient(180deg,rgba(59,130,246,0.08)_0%,rgba(248,250,252,0)_30rem)] dark:bg-[linear-gradient(180deg,rgba(37,99,235,0.18)_0%,rgba(2,6,23,0)_32rem)]"></div>
      <div v-if="route.path !== '/model-status'" class="app-shell-ambient-glow app-shell-ambient-glow-corner pointer-events-none fixed inset-0 bg-[radial-gradient(circle_at_top_right,rgba(14,165,233,0.08),transparent_24rem)] dark:bg-[radial-gradient(circle_at_top_right,rgba(96,165,250,0.14),transparent_26rem)]"></div>
      <div v-if="route.path !== '/model-status'" class="app-shell-ambient-glow app-shell-ambient-glow-side pointer-events-none fixed inset-y-0 right-0 hidden w-[34rem] bg-[radial-gradient(circle_at_center,rgba(37,99,235,0.05),transparent_72%)] lg:block dark:bg-[radial-gradient(circle_at_center,rgba(59,130,246,0.08),transparent_72%)]"></div>
      <!-- Sidebar -->
      <AppSidebar />

      <!-- Main Content Area -->
      <div
        class="app-shell-main relative min-h-screen min-w-0"
        :inert="mobileSidebarOpen || undefined"
        :class="{
          'app-shell-main-collapsed': sidebarCollapsed,
          'app-shell-main-image-studio': route.path === '/images',
        }"
      >
        <!-- Header -->
        <AppHeader />

        <!-- Main Content -->
        <main
          class="app-shell-content mobile-page-shell"
          :class="{ 'user-page-shell': !adminDesign }"
          data-workspace-page
          :data-workspace-route="String(route.name ?? route.path)"
        >
          <slot />
        </main>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import '@/styles/onboarding.css'
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useMediaQuery } from '@vueuse/core'
import { useRoute } from 'vue-router'
import { useAppStore } from '@/stores'
import { useAuthStore } from '@/stores/auth'
import { useOnboardingTour } from '@/composables/useOnboardingTour'
import { useOnboardingStore } from '@/stores/onboarding'
import { useWorkspaceDesignScope } from '@/composables/useWorkspaceDesignScope'
import AppSidebar from './AppSidebar.vue'
import AppHeader from './AppHeader.vue'

const appStore = useAppStore()
const authStore = useAuthStore()
const route = useRoute()
useWorkspaceDesignScope(ref(true))
const adminDesign = computed(() => route.path.startsWith('/admin/'))
const sidebarCollapsed = computed(() => appStore.sidebarCollapsed)
const isMobileViewport = useMediaQuery('(max-width: 1023px)')
const mobileSidebarOpen = computed(() => isMobileViewport.value && appStore.mobileOpen)
const isAdmin = computed(() => authStore.user?.role === 'admin')

watch(mobileSidebarOpen, (open) => {
  document.documentElement.classList.toggle('mobile-sidebar-open', open)
}, { immediate: true })

watch(isMobileViewport, (mobile) => {
  if (!mobile) appStore.setMobileOpen(false)
})

onBeforeUnmount(() => {
  document.documentElement.classList.remove('mobile-sidebar-open')
  appStore.setMobileOpen(false)
})

const { replayTour } = useOnboardingTour({
  storageKey: isAdmin.value ? 'admin_guide' : 'user_guide',
  autoStart: true
})

const onboardingStore = useOnboardingStore()

onMounted(() => {
  onboardingStore.setReplayCallback(replayTour)
})

defineExpose({ replayTour })
</script>

<style scoped>
/* Lock the root scroller without changing the sticky header's scroll container. */
:global(html.mobile-sidebar-open) {
  overflow: hidden;
  overscroll-behavior: none;
}

.app-shell-main {
  margin-left: 0;
  min-width: 0;
  overflow-x: clip;
  transition: margin-left 240ms ease-out;
}

.app-shell-main-image-studio {
  transition: none;
}

.app-shell-main-image-studio .app-shell-content {
  container: image-studio-workspace / inline-size;
  transition: none;
}

.app-shell-image-studio .sidebar,
.app-shell-image-studio .sidebar-header,
.app-shell-image-studio .sidebar-brand,
.app-shell-image-studio .sidebar-link,
.app-shell-image-studio .sidebar-label,
.app-shell-image-studio .sidebar-section-title-text {
  transition: none;
}

.app-shell-content {
  --app-content-padding-y: clamp(1rem, 0.7rem + 0.8vw, 2rem);
  --app-content-padding-x: clamp(0.875rem, 0.55rem + 1.05vw, 2rem);
  --app-content-padding-total-y: calc(
    var(--app-content-padding-y) + var(--app-content-padding-y)
  );

  box-sizing: border-box;
  position: relative;
  width: 100%;
  max-width: none;
  min-width: 0;
  overflow-x: clip;
  padding: var(--app-content-padding-y) var(--app-content-padding-x);
  transition: padding 200ms ease;
}

@media (min-width: 1024px) {
  .app-shell-main {
    margin-left: var(--p-size-sidebar-expanded, 16rem);
  }

  .app-shell-main-collapsed {
    margin-left: var(--p-size-sidebar-collapsed, 64px);
  }
}

@media (prefers-reduced-motion: reduce) {
  .app-shell-main {
    transition: none;
  }
}
</style>
