<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, ref, watch } from 'vue'
import { useElementSize } from '@vueuse/core'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import Icon from '@/components/icons/Icon.vue'
import { useAuthStore } from '@/stores/auth'
import { useVisibleViewport } from '@/composables/useVisibleViewport'
import { getStatus, type SupportStatus } from '@/api/support'
import SupportPanel from './SupportPanel.vue'
import SupportYolk from './SupportYolk.vue'
import TrialWelcomeDialog from './TrialWelcomeDialog.vue'
import { useSupportDock } from './useSupportDock'
import { useTrialOnboarding } from './useTrialOnboarding'
import '@/styles/workspace-tokens.css'

const props = defineProps<{ onboardingBlocked?: boolean }>()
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
const hovered = ref(false)
const keyboardFocused = ref(false)
const hintFocused = ref(false)
const roamingBlocked = ref(!!props.onboardingBlocked)
const pressed = ref(false)
const pressSequence = ref(0)
const reactions = ['tilt', 'wave', 'wink', 'nod'] as const
const reaction = computed(() => reactions[pressSequence.value % reactions.length])
const paused = computed(() => open.value || hovered.value || keyboardFocused.value)
const { dock, drag, grabbing, visible, motion, style: dockStyle, start, move, finish, isActivation, wake } = useSupportDock(track, launcher, paused, roamingBlocked)
const { show: welcomeVisible, status: welcomeStatus, acceptStatus: acceptWelcomeStatus, dismiss: dismissWelcome } = useTrialOnboarding(
  computed(() => !!props.onboardingBlocked || open.value), visible,
)
watch([welcomeVisible, () => !!props.onboardingBlocked, hintFocused], (blocked) => {
  roamingBlocked.value = blocked.some(Boolean)
}, { immediate: true })
const tucked = computed(() => motion.value === 'resting' && !paused.value && !grabbing.value)
const trialStatus = ref<SupportStatus | null>(null)
const hintVisible = ref(false)
const hintReady = computed(() => tucked.value && visible.value && !!auth.user?.id && !welcomeVisible.value)
const hintText = computed(() => {
  if (trialStatus.value?.application?.status === 'pending') return t(trialStatus.value.ai_enabled ? 'onsiteSupport.idlePending' : 'onsiteSupport.status.pending')
  if (trialStatus.value?.enabled && !trialStatus.value.application) return t('onsiteSupport.idleTrial')
  return t('onsiteSupport.idleHelp')
})
let hintTimer: ReturnType<typeof setTimeout> | undefined
let pressTimer: ReturnType<typeof setTimeout> | undefined
let hintController: AbortController | undefined
let statusUpdatedAt = 0
let disposed = false
const viewport = useVisibleViewport()
const compact = computed(() => viewport.value.height < 480 || (
  viewport.value.width < 800 && !!trialStatus.value?.ai_enabled &&
  (viewport.value.height - 68) * Math.max(dock.value.height, 1 - dock.value.height) - 12 < 360
))
const trackSize = useElementSize(track)
const windowSize = useElementSize(windowElement, undefined, { box: 'border-box' })
const bubbleStyle = computed(() => {
  const launcherTop = trackSize.height.value * dock.value.height
  const launcherLeft = trackSize.width.value * Number(dockStyle.value['--support-dock-ratio-x'])
  const top = Math.max(0, Math.min(launcherTop + 26 - windowSize.height.value / 2, trackSize.height.value + 52 - windowSize.height.value))
  const left = Math.max(8, Math.min(launcherLeft + 26 - windowSize.width.value / 2, trackSize.width.value + 44 - windowSize.width.value))
  return {
    '--bubble-top': `${top}px`,
    '--bubble-tail-top': `${launcherTop + 26 - top}px`,
    '--bubble-left': `${left}px`,
    '--bubble-tail-left': `${launcherLeft + 26 - left}px`,
  }
})
const viewportStyle = computed(() => ({
  '--support-viewport-height': `${viewport.value.height}px`,
  '--support-viewport-width': `${viewport.value.width}px`,
  '--support-viewport-left': `${viewport.value.left}px`,
  '--support-viewport-top': `${viewport.value.top}px`,
}))
function press() {
  clearTimeout(pressTimer)
  pressed.value = true
  pressSequence.value++
  pressTimer = setTimeout(() => { pressed.value = false }, 900)
  wake()
}
function onPointerDown(event: PointerEvent) {
  start(event)
  if (grabbing.value) {
    clearTimeout(pressTimer)
    pressed.value = false
  }
}
function toggle(event: MouseEvent) {
  if (!isActivation(event)) return
  press()
  open.value = !open.value
}
function openFromHint() {
  press()
  open.value = true
}
function stopHints() {
  clearTimeout(hintTimer)
  hintFocused.value = false
  hintController?.abort()
  hintController = undefined
  hintVisible.value = false
}
function hideHint() {
  hintVisible.value = false
  hintTimer = setTimeout(() => { void showHint() }, 25000)
}
function onHintFocus() {
  hintFocused.value = true
  clearTimeout(hintTimer)
}
function onHintBlur() {
  hintFocused.value = false
  if (hintVisible.value) hintTimer = setTimeout(hideHint, 7000)
}
async function showHint() {
  if (!trialStatus.value || Date.now() - statusUpdatedAt >= 60000) {
    const controller = new AbortController()
    hintController = controller
    try {
      const status = await getStatus(controller.signal)
      if (controller.signal.aborted || hintController !== controller) return
      acceptStatus(status)
    } catch {
      if (controller.signal.aborted || hintController !== controller) return
      trialStatus.value = null
    }
    hintController = undefined
  }
  if (disposed || !hintReady.value) return
  if (trialStatus.value && !trialStatus.value.ai_enabled && (trialStatus.value.application?.status !== 'pending' && (!trialStatus.value.enabled || trialStatus.value.application))) {
    hideHint()
    return
  }
  hintVisible.value = true
  hintTimer = setTimeout(hideHint, 7000)
}
function acceptStatus(status: SupportStatus) {
  acceptWelcomeStatus(status)
  const shouldFocus = status.ai_enabled && !trialStatus.value?.ai_enabled && open.value
  trialStatus.value = status
  statusUpdatedAt = Date.now()
  if (shouldFocus) {
    void nextTick().then(() => nextTick()).then(() => {
      if (open.value && document.activeElement === windowElement.value) panel.value?.focusComposer()
    })
  }
}
watch([hintReady, () => auth.user?.id], ([ready]) => {
  stopHints()
  if (ready) hintTimer = setTimeout(() => { void showHint() }, 600)
})
function onPointerEnter(event: PointerEvent) {
  if (event.pointerType !== 'touch') hovered.value = true
}
function onLauncherFocus(event: FocusEvent) {
  keyboardFocused.value = (event.currentTarget as HTMLElement).matches(':focus-visible')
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
    wake()
    await nextTick()
    launcher.value?.focus({ preventScroll: true })
  }
})

watch(() => auth.user?.id, () => {
  stopHints()
  trialStatus.value = null
  keyboardFocused.value = false
  hovered.value = false
  open.value = false
  activated.value = false
  wake()
})

watch(() => route.query.support, (value) => {
  if (value !== 'open') return
  open.value = true
  const query = { ...route.query }
  delete query.support
  void router.replace({ path: route.path, query, hash: route.hash })
}, { immediate: true })

onBeforeUnmount(() => {
  disposed = true
  stopHints()
  clearTimeout(pressTimer)
})
</script>

<template>
  <aside
    class="floating-support user-workspace"
    :aria-label="t('onsiteSupport.title')"
    :style="[viewportStyle, dockStyle, bubbleStyle]"
    :inert="welcomeVisible"
    :data-side="dock.side"
    :data-motion="motion"
    :data-tucked="tucked"
    :data-panel-below="dock.height < 0.5"
    :class="{ 'support-open': open, 'support-dragging': drag, 'support-narrow': viewport.width < 800 }"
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
        :class="{ 'support-window-compact': compact, 'support-window-trial-only': !trialStatus?.ai_enabled }"
        @keydown.esc="onEscape"
      >
        <div class="support-window-body">
          <header class="support-window-heading">
            <h2 id="onsite-support-title">{{ t('onsiteSupport.greeting') }}</h2>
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
          <SupportPanel ref="panel" :active="open" :compact="compact" @status="acceptStatus" />
        </div>
      </section>
    </Transition>
    <div class="support-dock-viewport">
      <div ref="track" class="support-dock-track">
        <Transition name="support-hint">
          <button
            v-if="hintVisible"
            data-test="support-hint"
            type="button"
            class="support-hint"
            @focus="onHintFocus"
            @blur="onHintBlur"
            @click="openFromHint"
          >{{ hintText }}</button>
        </Transition>
        <button
          ref="launcher"
          data-test="support-launcher"
          type="button"
          class="support-launcher"
          :class="{ 'support-pressed': pressed }"
          :title="t(open ? 'onsiteSupport.minimize' : 'onsiteSupport.title')"
          :aria-label="t(open ? 'onsiteSupport.minimize' : 'onsiteSupport.title')"
          :aria-expanded="open"
          :aria-controls="activated ? 'onsite-support-window' : undefined"
          :tabindex="open && compact ? -1 : 0"
          aria-haspopup="dialog"
          @pointerenter="onPointerEnter"
          @pointerleave="hovered = false"
          @keydown="keyboardFocused = true"
          @focus="onLauncherFocus"
          @blur="keyboardFocused = false"
          @pointerdown="onPointerDown"
          @pointermove="move"
          @pointerup="finish"
          @pointercancel="finish"
          @lostpointercapture="finish"
          @click="toggle"
        >
          <SupportYolk
            :key="pressSequence"
            :motion="motion"
            :side="dock.side"
            :pressed="pressed"
            :held="grabbing && !drag"
            :reaction="reaction"
            :attentive="(hovered || keyboardFocused) && !grabbing"
          />
        </button>
      </div>
    </div>
    <TrialWelcomeDialog
      v-if="welcomeStatus"
      :key="auth.user?.id"
      :show="welcomeVisible"
      :status="welcomeStatus"
      @status="acceptStatus"
      @close="dismissWelcome"
    />
  </aside>
</template>

<style scoped>
.floating-support {
  --dock-size: 52px;
  --peek-size: 18px;
  --edge-left: max(4px, env(safe-area-inset-left));
  --edge-right: max(4px, env(safe-area-inset-right));
  --edge-top: max(8px, env(safe-area-inset-top));
  --edge-bottom: max(8px, env(safe-area-inset-bottom));
  --panel-height: min(32rem, calc(100% - 1rem));
  --launcher-left: calc((100% - var(--dock-size)) * var(--support-dock-ratio-x));
  --launcher-top: calc((100% - var(--dock-size)) * var(--support-dock-ratio-y));
  --tuck-shift: calc(var(--dock-size) - var(--peek-size) + var(--edge-right));
  position: fixed;
  left: calc(var(--support-viewport-left) + var(--edge-left));
  top: calc(var(--support-viewport-top) + var(--edge-top));
  width: calc(var(--support-viewport-width) - var(--edge-left) - var(--edge-right));
  height: calc(var(--support-viewport-height) - var(--edge-top) - var(--edge-bottom));
  z-index: 50;
  pointer-events: none;
  color: var(--workspace-ink);
}
.floating-support[data-side="left"] { --tuck-shift: calc(var(--peek-size) - var(--dock-size) - var(--edge-left)); }
.support-dock-viewport {
  position: absolute;
  inset: calc(0px - var(--edge-top)) calc(0px - var(--edge-right)) calc(0px - var(--edge-bottom)) calc(0px - var(--edge-left));
  overflow: clip;
  pointer-events: none;
}
.support-dock-track { position: absolute; inset: var(--edge-top) calc(var(--dock-size) + var(--edge-right)) calc(var(--dock-size) + var(--edge-bottom)) var(--edge-left); pointer-events: none; }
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
  transition: transform 320ms cubic-bezier(.2,.7,.2,1);
}
.support-launcher::before { content: ''; position: absolute; inset: 0 calc(0px - var(--edge-right)) 0 calc(0px - var(--edge-left)); }
.support-launcher > :deep(*) { pointer-events: none; }
.floating-support[data-motion="returning"] .support-launcher { transition: left 900ms cubic-bezier(.4,0,.2,1), transform 320ms cubic-bezier(.2,.7,.2,1); }
.floating-support[data-tucked="true"] .support-launcher { transform: translateX(var(--tuck-shift)); }
.floating-support[data-motion="walking"] .support-launcher { animation: support-walk 9s ease-in-out; will-change: translate; }
@keyframes support-walk {
  0%, 12%, 88%, 100% { translate: 0 0; }
  45%, 55% { translate: var(--support-walk-x) var(--support-walk-y); }
}
.support-dragging .support-launcher { cursor: grabbing; transition: none; }
.support-dragging .support-launcher :deep(.egg) { transform: rotate(3deg) scale(1.02); }
.support-open .support-launcher { cursor: pointer; }
.support-launcher { isolation: isolate; }
.support-launcher:focus-visible, .support-close:focus-visible, .support-hint:focus-visible { outline: 2px solid var(--workspace-focus); outline-offset: 3px; }
.support-launcher:focus-visible { outline-offset: -3px; }
.support-hint {
  position: absolute;
  right: calc(var(--peek-size) + 10px - var(--dock-size) - var(--edge-right));
  top: clamp(0px, var(--support-dock-y), calc(100% - 4px));
  max-width: min(15rem, calc(100% - 16px));
  min-height: 44px;
  padding: 10px 14px;
  border: 1px solid #ead6a3;
  border-radius: 8px;
  background: #fffaf0;
  box-shadow: var(--workspace-shadow);
  color: var(--workspace-ink);
  font-size: 0.8125rem;
  line-height: 1.5;
  text-align: left;
  overflow-wrap: anywhere;
  pointer-events: auto;
  cursor: pointer;
}
.support-hint::after { content: ''; position: absolute; top: 16px; right: -4px; width: 6px; height: 6px; border-top: 1px solid #ead6a3; border-right: 1px solid #ead6a3; background: #fffaf0; transform: rotate(45deg); }
.floating-support[data-side="left"] .support-hint { left: calc(var(--peek-size) + 10px - var(--edge-left)); right: auto; }
.floating-support[data-side="left"] .support-hint::after { right: auto; left: -4px; transform: rotate(225deg); }
.dark .support-hint, .dark .support-hint::after { border-color: #655435; background: #302c23; }
.support-hint-enter-active, .support-hint-leave-active { transition: opacity 160ms ease, transform 160ms ease; }
.support-hint-enter-from, .support-hint-leave-to { opacity: 0; transform: translateY(4px); }
.support-window {
  position: absolute;
  right: calc(100% - var(--launcher-left) + 12px);
  top: var(--bubble-top);
  pointer-events: auto;
  display: flex;
  flex-direction: column;
  width: min(22rem, calc(var(--launcher-left) - 12px));
  height: var(--panel-height);
  border: 1px solid var(--workspace-rule);
  border-radius: 8px;
  background: var(--workspace-solid);
  box-shadow: var(--workspace-shadow), 0 8px 28px rgb(15 23 42 / 12%);
  outline: none;
  transform-origin: bottom right;
}
.support-window::before {
  content: '';
  position: absolute;
  right: -6px;
  top: clamp(18px, calc(var(--bubble-tail-top) - 6px), calc(100% - 30px));
  width: 12px;
  height: 12px;
  border-top: 1px solid var(--workspace-rule);
  border-right: 1px solid var(--workspace-rule);
  background: var(--workspace-solid);
  transform: rotate(45deg);
}
.support-window-body { display: flex; flex: 1; flex-direction: column; min-height: 0; overflow: hidden; border-radius: inherit; }
.support-window.support-window-trial-only {
  --panel-height: min(15rem, calc(100% - 1rem));
  height: auto;
  max-height: var(--panel-height);
}
.floating-support[data-side="left"] .support-window { left: calc(var(--launcher-left) + var(--dock-size) + 12px); right: auto; width: min(22rem, calc(100% - var(--launcher-left) - var(--dock-size) - 12px)); }
.floating-support[data-side="left"] .support-window::before { left: -6px; right: auto; transform: rotate(225deg); }
.support-window-heading {
  display: flex;
  flex-shrink: 0;
  align-items: center;
  justify-content: space-between;
  min-height: 3.25rem;
  gap: 0.75rem;
  padding: 0.25rem 0.375rem 0.25rem 1rem;
  border-bottom: 1px solid var(--workspace-divider);
  background: var(--workspace-solid);
}
.support-window-heading h2 { font-size: 0.875rem; font-weight: 600; overflow-wrap: anywhere; }
.support-close { display: flex; align-items: center; justify-content: center; width: 2.75rem; height: 2.75rem; flex-shrink: 0; border-radius: 6px; color: var(--workspace-muted); }
.support-close:hover { color: var(--workspace-ink); background: var(--workspace-hover); }
.support-close:focus-visible { outline: 2px solid #b98017; outline-offset: -2px; }
.support-window-enter-active, .support-window-leave-active { transition: opacity 140ms ease, transform 140ms ease; }
.support-window-enter-from, .support-window-leave-to { opacity: 0; transform: translateY(6px); }
.floating-support.support-narrow .support-window {
  inset: auto auto calc(100% - var(--launcher-top) + 12px) var(--bubble-left);
  width: min(22rem, calc(100% - 16px));
  height: min(32rem, calc(var(--launcher-top) - 12px));
}
.floating-support.support-narrow .support-window::before { top: auto; bottom: -6px; left: clamp(18px, calc(var(--bubble-tail-left) - 6px), calc(100% - 30px)); right: auto; transform: rotate(135deg); }
.floating-support.support-narrow[data-panel-below="true"] .support-window { top: calc(var(--launcher-top) + var(--dock-size) + 12px); bottom: auto; height: min(32rem, calc(100% - var(--launcher-top) - var(--dock-size) - 12px)); }
.floating-support.support-narrow[data-panel-below="true"] .support-window::before { top: -6px; bottom: auto; transform: rotate(315deg); }
.floating-support.support-narrow .support-window.support-window-compact, .floating-support .support-window.support-window-compact { inset: 0 auto auto var(--bubble-left); width: min(22rem, calc(100% - 16px)); height: 100%; z-index: 1; }
.floating-support .support-window.support-window-compact::before { display: none; }
.floating-support.support-narrow .support-window.support-window-trial-only, .floating-support .support-window.support-window-trial-only { height: auto; }
.floating-support.support-narrow .support-window.support-window-trial-only { max-height: min(15rem, calc(var(--launcher-top) - 12px)); }
.floating-support.support-narrow[data-panel-below="true"] .support-window.support-window-trial-only { max-height: min(15rem, calc(100% - var(--launcher-top) - var(--dock-size) - 12px)); }
.floating-support.support-narrow .support-window.support-window-compact.support-window-trial-only { max-height: 100%; }
.floating-support:has(.support-window-compact:not([inert])) .support-launcher { visibility: hidden; }
@media (prefers-reduced-motion: reduce) {
  .floating-support .support-launcher, .floating-support[data-motion="returning"] .support-launcher, .support-launcher :deep(.egg), .support-window-enter-active, .support-window-leave-active, .support-hint-enter-active, .support-hint-leave-active { transition: none; }
}
</style>
