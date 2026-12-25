<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { PToast } from '@/components/passion'
import { usePassionAppearance } from '@/composables/usePassionAppearance'
import { useAppStore } from '@/stores/app'

const { t } = useI18n()
const app = useAppStore()
const appearance = usePassionAppearance()
</script>

<template>
  <Teleport to="body">
    <div class="passion-ui toast-viewport" v-bind="appearance">
      <TransitionGroup name="toast" tag="div" class="toast-stack">
        <PToast v-for="toast in app.toasts.slice(0, 3)" :id="toast.id" :key="toast.id" class="toast-panel"
          :tone="toast.type === 'error' ? 'danger' : toast.type" :title="toast.title" :message="toast.message"
          :duration="toast.duration ?? 0" :dismiss-label="t('common.close')" @dismiss="app.hideToast" />
      </TransitionGroup>
    </div>
  </Teleport>
</template>

<style scoped>
.toast-viewport {
  position: fixed;
  z-index: 9999;
  right: max(var(--p-space-16), env(safe-area-inset-right));
  bottom: max(var(--p-space-16), env(safe-area-inset-bottom));
  width: min(384px, calc(100vw - 32px));
  background: transparent;
  pointer-events: none;
}
.toast-stack { display: grid; grid-template-columns: minmax(0, 1fr); gap: var(--p-space-8); }
.toast-panel {
  pointer-events: auto;
}
.toast-panel :deep(.p-message) {
  max-height: calc((100dvh - 96px - env(safe-area-inset-top) - env(safe-area-inset-bottom)) / 3 - 26px);
  overflow-y: auto;
  overscroll-behavior: contain;
  scrollbar-width: thin;
}
@media (max-width: 639px) {
  .toast-viewport {
    left: max(var(--p-space-12), env(safe-area-inset-left));
    right: max(var(--p-space-12), env(safe-area-inset-right));
    width: auto;
    top: max(var(--p-space-12), env(safe-area-inset-top));
    bottom: auto;
  }
  :global(html.workspace-console-theme .toast-viewport) {
    top: calc(env(safe-area-inset-top) + var(--p-size-header) + var(--p-space-8));
  }
  .toast-panel { width: 100%; }
}
@media (prefers-reduced-motion: no-preference) {
  .toast-move { transition: transform var(--p-motion-control) var(--p-motion-easing); }
  .toast-leave-active { transition: opacity var(--p-motion-overlay-exit) var(--p-motion-easing); pointer-events: none; }
  .toast-leave-to { opacity: 0; }
}
</style>
