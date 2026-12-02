<script setup lang="ts">
import { computed, nextTick, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import Icon from '@/components/icons/Icon.vue'
import { useAuthStore } from '@/stores/auth'
import { useVisibleViewport } from '@/composables/useVisibleViewport'
import SupportPanel from './SupportPanel.vue'
import SupportYolk from './SupportYolk.vue'
import { useSupportDock } from './useSupportDock'
import '@/styles/workspace-tokens.css'

const { t } = useI18n()
const auth = useAuthStore()
const route = useRoute()
const router = useRouter()
const open = ref(false)
const activated = ref(false)
const launcher = ref<HTMLButtonElement>()
const windowElement = ref<HTMLElement>()
const panel = ref<InstanceType<typeof SupportPanel>>()
const track = ref<HTMLElement>()
const { dock, drag, style: dockStyle, start, move, finish, isActivation } = useSupportDock(track)
const viewport = useVisibleViewport()
const viewportStyle = computed(() => ({
  '--support-viewport-height': `${viewport.value.height}px`,
  '--support-viewport-width': `${viewport.value.width}px`,
  '--support-viewport-left': `${viewport.value.left}px`,
  '--support-viewport-top': `${viewport.value.top}px`,
}))
function toggle(event: MouseEvent) {
  if (isActivation(event)) open.value = !open.value
}
function onEscape(event: KeyboardEvent) {
  if (event.isComposing) return
  event.stopPropagation()
  open.value = false
}

watch(open, async (value) => {
  if (value) {
    activated.value = true
    await nextTick()
    if (open.value) {
      windowElement.value?.focus({ preventScroll: true })
      panel.value?.focusComposer()
    }
  } else {
    await nextTick()
    launcher.value?.focus({ preventScroll: true })
  }
})

watch(() => auth.user?.id, () => {
  open.value = false
  activated.value = false
})

watch(() => route.query.support, (value) => {
  if (value !== 'open') return
  open.value = true
  const query = { ...route.query }
  delete query.support
  void router.replace({ path: route.path, query, hash: route.hash })
}, { immediate: true })

</script>

<template>
  <aside
    class="floating-support user-workspace"
    :aria-label="t('onsiteSupport.title')"
    :style="[viewportStyle, dockStyle]"
    :data-side="dock.side"
    :class="{ 'support-open': open, 'support-dragging': drag, 'support-narrow': viewport.width < 640 }"
  >
    <Transition name="support-window">
      <section
        v-if="activated"
        v-show="open"
        id="onsite-support-window"
        ref="windowElement"
        role="dialog"
        aria-labelledby="onsite-support-title"
        :inert="!open"
        tabindex="-1"
        class="support-window"
        :class="{ 'support-window-compact': viewport.height < 480 }"
        @keydown.esc="onEscape"
      >
        <header class="support-window-heading">
          <div class="support-window-title">
            <Icon name="chat" size="md" class="support-window-icon" />
            <h2 id="onsite-support-title">{{ t('onsiteSupport.title') }}</h2>
          </div>
          <button
            data-test="support-close"
            type="button"
            class="support-close"
            :title="t('onsiteSupport.minimize')"
            :aria-label="t('onsiteSupport.minimize')"
            @click="open = false"
          >
            <Icon name="chevronDown" size="md" />
          </button>
        </header>
        <SupportPanel ref="panel" :active="open" :compact="viewport.height < 480" />
      </section>
    </Transition>
    <div ref="track" class="support-dock-track">
      <button
        ref="launcher"
        data-test="support-launcher"
        type="button"
        class="support-launcher"
        :title="t(open ? 'onsiteSupport.minimize' : 'onsiteSupport.title')"
        :aria-label="t(open ? 'onsiteSupport.minimize' : 'onsiteSupport.title')"
        :aria-expanded="open"
        :aria-controls="activated ? 'onsite-support-window' : undefined"
        :tabindex="open && viewport.height < 480 ? -1 : 0"
        aria-haspopup="dialog"
        @pointerdown="!open && start($event)"
        @pointermove="move"
        @pointerup="finish"
        @pointercancel="finish"
        @lostpointercapture="finish"
        @click="toggle"
      >
        <Icon v-if="open" name="x" size="md" />
        <SupportYolk v-else />
      </button>
    </div>
  </aside>
</template>

<style scoped>
.floating-support {
  --dock-size: 52px;
  --edge-left: env(safe-area-inset-left, 0px);
  --edge-right: env(safe-area-inset-right, 0px);
  --edge-top: max(8px, env(safe-area-inset-top));
  --edge-bottom: max(8px, env(safe-area-inset-bottom));
  --panel-height: min(37rem, calc(100% - 1rem));
  position: fixed;
  left: calc(var(--support-viewport-left) + var(--edge-left));
  top: calc(var(--support-viewport-top) + var(--edge-top));
  width: calc(var(--support-viewport-width) - var(--edge-left) - var(--edge-right));
  height: calc(var(--support-viewport-height) - var(--edge-top) - var(--edge-bottom));
  z-index: 50;
  pointer-events: none;
  color: var(--workspace-ink);
}
.support-dock-track { position: absolute; inset: 0 var(--dock-size) var(--dock-size) 0; pointer-events: none; }
.support-launcher {
  position: absolute;
  left: var(--support-dock-x);
  top: var(--support-dock-y);
  width: var(--dock-size);
  height: var(--dock-size);
  display: grid;
  place-items: center;
  border-radius: 50%;
  background: transparent;
  touch-action: none;
  user-select: none;
  -webkit-touch-callout: none;
  pointer-events: auto;
  cursor: grab;
  transition: left 240ms cubic-bezier(.2,.8,.2,1), top 200ms ease-out;
}
.support-launcher > :deep(*) { pointer-events: none; }
.support-launcher :deep(.egg) { transition: transform 160ms ease-out; }
@media (hover: hover) {
  .support-launcher:hover :deep(.egg) { transform: translateY(-2px) rotate(-5deg); }
}
.support-dragging .support-launcher { cursor: grabbing; transition: none; }
.support-dragging .support-launcher :deep(.egg) { transform: rotate(6deg) scale(1.04); }
.support-open .support-launcher { cursor: pointer; color: var(--workspace-ink); }
.support-open .support-launcher::before {
  content: '';
  position: absolute;
  inset: 7px;
  z-index: -1;
  border-radius: 50%;
  border: 1px solid var(--workspace-rule);
  background: var(--workspace-solid);
  box-shadow: var(--workspace-shadow);
}
.support-launcher { isolation: isolate; }
.support-launcher:focus-visible, .support-close:focus-visible { outline: 2px solid var(--workspace-focus); outline-offset: 3px; }
.support-launcher:focus-visible { outline-offset: -3px; }
.support-window {
  position: absolute;
  right: calc(var(--dock-size) + 6px);
  top: clamp(0px, calc(var(--support-dock-y) - var(--panel-height) / 2), calc(100% - var(--panel-height)));
  pointer-events: auto;
  display: flex;
  flex-direction: column;
  width: min(24rem, calc(100% - var(--dock-size) - 14px));
  height: var(--panel-height);
  overflow: hidden;
  border: 1px solid var(--workspace-rule);
  border-radius: 8px;
  background: linear-gradient(140deg, var(--workspace-highlight), transparent 65%), var(--workspace-solid);
  box-shadow: var(--workspace-shadow), 0 12px 40px rgb(15 23 42 / 14%);
  outline: none;
  transform-origin: bottom right;
}
.floating-support[data-side="left"] .support-window { left: calc(var(--dock-size) + 6px); right: auto; }
.support-window-heading { display: flex; flex-shrink: 0; align-items: center; justify-content: space-between; min-height: 3.5rem; gap: 0.75rem; padding: 0.375rem 0.5rem 0.375rem 1rem; border-bottom: 1px solid var(--workspace-divider); }
.support-window-title { display: flex; align-items: center; gap: 0.625rem; min-width: 0; }
.support-window-title h2 { font-size: 0.9375rem; font-weight: 600; overflow-wrap: anywhere; }
.support-window-icon { color: rgb(var(--brand-rgb)); flex-shrink: 0; }
.support-close { display: flex; align-items: center; justify-content: center; width: 2.75rem; height: 2.75rem; flex-shrink: 0; border-radius: 6px; color: var(--workspace-muted); }
.support-close:hover { color: var(--workspace-ink); background: var(--workspace-hover); }
.support-window-enter-active, .support-window-leave-active { transition: opacity 140ms ease, transform 140ms ease; }
.support-window-enter-from, .support-window-leave-to { opacity: 0; transform: translateY(6px); }
.support-narrow.support-open .support-launcher { top: 100%; }
.floating-support.support-narrow .support-window {
  inset: auto 8px calc(var(--dock-size) + 4px);
  width: auto;
  height: min(37rem, calc(100% - var(--dock-size) - 4px));
}
.floating-support .support-window.support-window-compact { top: 0; bottom: auto; height: 100%; z-index: 1; }
.floating-support:has(.support-window-compact:not([inert])) .support-launcher { visibility: hidden; }
@media (prefers-reduced-motion: reduce) {
  .support-launcher, .support-launcher :deep(.egg), .support-window-enter-active, .support-window-leave-active { transition: none; }
}
</style>
