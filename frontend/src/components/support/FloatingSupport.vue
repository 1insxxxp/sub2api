<script setup lang="ts">
import { computed, nextTick, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import Icon from '@/components/icons/Icon.vue'
import { useAuthStore } from '@/stores/auth'
import { useVisibleViewport } from '@/composables/useVisibleViewport'
import SupportPanel from './SupportPanel.vue'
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
const viewport = useVisibleViewport()
const viewportStyle = computed(() => ({
  '--support-viewport-height': `${viewport.value.height}px`,
  '--support-viewport-width': `${viewport.value.width}px`,
  '--support-viewport-right': `${Math.max(0, window.innerWidth - viewport.value.left - viewport.value.width)}px`,
  '--support-keyboard-inset': `${Math.max(0, window.innerHeight - viewport.value.top - viewport.value.height)}px`,
}))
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
    :style="viewportStyle"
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
      @click="open = !open"
    >
      <Icon :name="open ? 'x' : 'chat'" size="lg" />
    </button>
  </aside>
</template>

<style scoped>
.floating-support {
  position: fixed;
  right: calc(max(1.5rem, env(safe-area-inset-right)) + var(--support-viewport-right, 0px));
  bottom: calc(1.5rem + env(safe-area-inset-bottom) + var(--support-keyboard-inset, 0px));
  z-index: 50;
  display: block;
  width: 3.5rem;
  height: 3.5rem;
  color: var(--workspace-ink);
}
.support-launcher {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 3.5rem;
  height: 3.5rem;
  border: 1px solid rgb(255 255 255 / 24%);
  border-radius: 50%;
  background: rgb(var(--brand-rgb));
  color: #fff;
  box-shadow: inset 0 1px 0 rgb(255 255 255 / 20%), 0 4px 16px rgb(15 23 42 / 18%);
  transition: background-color 140ms ease, box-shadow 140ms ease;
}
.support-launcher:hover { background: rgb(var(--brand-rgb) / 90%); box-shadow: inset 0 1px 0 rgb(255 255 255 / 20%), 0 6px 20px rgb(15 23 42 / 22%); }
.support-launcher:focus-visible, .support-close:focus-visible { outline: 2px solid var(--workspace-focus); outline-offset: 3px; }
.support-window {
  position: absolute;
  right: 0;
  bottom: 4.25rem;
  display: flex;
  flex-direction: column;
  width: min(24rem, calc(var(--support-viewport-width, 100vw) - 3rem));
  height: min(37rem, calc(var(--support-viewport-height, 100dvh) - 7.5rem - env(safe-area-inset-top) - env(safe-area-inset-bottom)));
  overflow: hidden;
  border: 1px solid var(--workspace-rule);
  border-radius: 8px;
  background: linear-gradient(140deg, var(--workspace-highlight), transparent 65%), var(--workspace-solid);
  box-shadow: var(--workspace-shadow), 0 12px 40px rgb(15 23 42 / 14%);
  outline: none;
  transform-origin: bottom right;
}
.support-window-heading { display: flex; flex-shrink: 0; align-items: center; justify-content: space-between; min-height: 3.5rem; gap: 0.75rem; padding: 0.375rem 0.5rem 0.375rem 1rem; border-bottom: 1px solid var(--workspace-divider); }
.support-window-title { display: flex; align-items: center; gap: 0.625rem; min-width: 0; }
.support-window-title h2 { font-size: 0.9375rem; font-weight: 600; overflow-wrap: anywhere; }
.support-window-icon { color: rgb(var(--brand-rgb)); flex-shrink: 0; }
.support-close { display: flex; align-items: center; justify-content: center; width: 2.75rem; height: 2.75rem; flex-shrink: 0; border-radius: 6px; color: var(--workspace-muted); }
.support-close:hover { color: var(--workspace-ink); background: var(--workspace-hover); }
.support-window-enter-active, .support-window-leave-active { transition: opacity 140ms ease, transform 140ms ease; }
.support-window-enter-from, .support-window-leave-to { opacity: 0; transform: translateY(6px); }
@media (max-width: 639px) {
  .floating-support { right: calc(max(1rem, env(safe-area-inset-right)) + var(--support-viewport-right, 0px)); bottom: calc(1rem + env(safe-area-inset-bottom) + var(--support-keyboard-inset, 0px)); }
  .support-window { width: calc(var(--support-viewport-width, 100vw) - 2rem - env(safe-area-inset-right) - env(safe-area-inset-left)); height: min(37rem, calc(var(--support-viewport-height, 100dvh) - 7rem - env(safe-area-inset-top) - env(safe-area-inset-bottom))); }
}
.support-window-compact { bottom: 0; height: calc(var(--support-viewport-height, 100dvh) - 2rem - env(safe-area-inset-top) - env(safe-area-inset-bottom)); }
@media (prefers-reduced-motion: reduce) {
  .support-launcher, .support-window-enter-active, .support-window-leave-active { transition: none; }
}
</style>
