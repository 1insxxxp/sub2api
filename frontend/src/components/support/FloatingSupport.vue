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
import { isSupportSessionCurrent } from './supportSession'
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
const parkSupport = computed(() => route.path.startsWith('/custom/') || [
  '/orders', '/purchase', '/batch-image', '/images', '/docs/batch-image', '/admin/dashboard',
  '/admin/workbench', '/admin/prompt-audit', '/admin/risk-control', '/admin/settings', '/admin/ops',
  '/lottery', '/affiliate', '/admin/lottery', '/admin/plugins', '/admin/orders', '/admin/orders/dashboard',
  '/admin/orders/plans', '/redeem', '/balance-transfer', '/model-status', '/model-plaza', '/available-channels',
  '/custom-groups', '/monitor',
].includes(route.path) || route.path.startsWith('/payment/'))
const roamingBlocked = ref(!!props.onboardingBlocked || auth.supportBubbleDismissed)
const pressed = ref(false)
const pressSequence = ref(0)
const reactions = ['tilt', 'wave', 'wink', 'nod'] as const
const reaction = computed(() => reactions[pressSequence.value % reactions.length])
const paused = computed(() => open.value || hovered.value || keyboardFocused.value)
const { dock, drag, grabbing, visible, motion, ambient, style: dockStyle, start, isActivation, wake, dockToBottomRight, parkForReading } = useSupportDock(track, launcher, paused, roamingBlocked)
const { show: welcomeVisible, status: welcomeStatus, acceptStatus: acceptWelcomeStatus, dismiss: dismissWelcome } = useTrialOnboarding(
  computed(() => !!props.onboardingBlocked || open.value), visible,
)
watch([welcomeVisible, () => !!props.onboardingBlocked, hintFocused, () => auth.supportBubbleDismissed, parkSupport], (blocked) => {
  roamingBlocked.value = blocked.some(Boolean)
}, { immediate: true })
let restoreDock: (() => void) | undefined
watch(parkSupport, reading => {
  if (reading) restoreDock = parkForReading()
  else {
    restoreDock?.()
    restoreDock = undefined
  }
}, { immediate: true })
if (auth.supportBubbleDismissed) dockToBottomRight()
const resting = computed(() => motion.value === 'resting' && !paused.value && !grabbing.value)
const tucked = computed(() => resting.value && dock.value.atEdge && !ambient.value)
const trialStatus = ref<SupportStatus | null>(null)
const hintVisible = ref(false)
const hintReady = computed(() => resting.value && visible.value && !!auth.user?.id && !auth.supportBubbleDismissed && !welcomeVisible.value && !props.onboardingBlocked && !parkSupport.value)
const launcherControlsDialog = computed(() => open.value || !auth.supportBubbleDismissed)
const launcherLabel = computed(() => {
  if (!launcherControlsDialog.value) return t('onsiteSupport.mascot')
  return t(open.value ? 'onsiteSupport.minimize' : 'onsiteSupport.title')
})
const hintText = computed(() => {
  if (trialStatus.value?.application?.status === 'pending') return t(trialStatus.value.ai_enabled ? 'onsiteSupport.idlePending' : 'onsiteSupport.status.pending')
  if (trialStatus.value?.enabled && !trialStatus.value.application) return t('onsiteSupport.idleTrial')
  return t('onsiteSupport.idleHelp')
})
let hintTimer: ReturnType<typeof setTimeout> | undefined
let pressTimer: ReturnType<typeof setTimeout> | undefined
let hintController: AbortController | undefined
let statusUpdatedAt = 0
let nextHintAt = 0
let disposed = false
const viewport = useVisibleViewport()
const trackSize = useElementSize(track)
const windowSize = useElementSize(windowElement, undefined, { box: 'border-box' })
const bubbleLayout = computed(() => {
  const trackWidth = trackSize.width.value || Math.max(0, viewport.value.width - 60)
  const trackHeight = trackSize.height.value || Math.max(0, viewport.value.height - 68)
  const areaWidth = trackWidth + 52
  const areaHeight = trackHeight + 52
  const savedLauncherTop = trackHeight * dock.value.height
  const launcherLeft = trackWidth * Number(dockStyle.value['--support-dock-ratio-x'])
  const width = Math.min(304, Math.max(0, areaWidth - 40))
  const leftRoom = launcherLeft - 12
  const rightRoom = areaWidth - launcherLeft - 64
  const beside = Math.max(leftRoom, rightRoom) >= width
  const placement = beside ? (leftRoom >= rightRoom ? 'left' : 'right') : (dock.value.height >= 0.5 ? 'top' : 'bottom')
  // Keep a usable conversation above the keyboard without changing the saved dock position.
  const launcherTop = beside || !open.value || drag.value ? savedLauncherTop : placement === 'top'
    ? Math.max(savedLauncherTop, Math.min(trackHeight, 240))
    : Math.min(savedLauncherTop, Math.max(0, trackHeight - 240))
  const maxHeight = Math.min(400, beside ? areaHeight - 16 : placement === 'top' ? launcherTop - 12 : areaHeight - launcherTop - 64)
  const height = Math.min(windowSize.height.value, maxHeight)
  const top = beside
    ? Math.max(8, Math.min(launcherTop + 26 - height / 2, areaHeight - height - 8))
    : placement === 'top' ? launcherTop - height - 12 : launcherTop + 64
  const left = beside
    ? placement === 'left' ? launcherLeft - width - 12 : launcherLeft + 64
    : Math.max(20, Math.min(launcherLeft + 26 - width / 2, areaWidth - width - 20))
  return { placement, width, maxHeight, top, left, launcherTop, tailTop: launcherTop + 26 - top, tailLeft: launcherLeft + 26 - left }
})
const compact = computed(() => bubbleLayout.value.maxHeight < 300)
const bubbleStyle = computed(() => {
  const bubble = bubbleLayout.value
  return {
    '--bubble-top': `${bubble.top}px`,
    '--bubble-left': `${bubble.left}px`,
    '--bubble-width': `${bubble.width}px`,
    '--bubble-max-height': `${bubble.maxHeight}px`,
    '--bubble-tail-top': `${bubble.tailTop}px`,
    '--bubble-tail-left': `${bubble.tailLeft}px`,
    '--bubble-launcher-top': `${bubble.launcherTop}px`,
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
function dismissForLogin() {
  if (isSupportSessionCurrent(auth.token)) auth.dismissSupportBubble()
  open.value = false
}
function openFromHint() {
  if (auth.supportBubbleDismissed) return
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
  nextHintAt = Date.now() + 25000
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
  if (motion.value === 'walking' && hintVisible.value) nextHintAt = Date.now() + 25000
  if (paused.value) nextHintAt = 0
  stopHints()
  if (ready) hintTimer = setTimeout(() => { void showHint() }, Math.max(600, nextHintAt - Date.now()))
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

watch(() => auth.supportBubbleDismissed, (dismissed) => {
  if (dismissed) {
    open.value = false
    stopHints()
    dockToBottomRight()
  } else {
    wake()
  }
})

watch(() => auth.user?.id, () => {
  stopHints()
  nextHintAt = 0
  trialStatus.value = null
  keyboardFocused.value = false
  hovered.value = false
  open.value = false
  activated.value = false
  if (auth.supportBubbleDismissed) dockToBottomRight()
  else wake()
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
    :data-hint-above="dock.height >= 0.5"
    :data-motion="motion"
    :data-dismissed="auth.supportBubbleDismissed ? 'true' : undefined"
    :data-tucked="tucked"
    :data-bubble-placement="bubbleLayout.placement"
    :class="{ 'support-open': open, 'support-dragging': drag }"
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
              v-if="!auth.supportBubbleDismissed"
              data-test="support-dismiss-for-login"
              type="button"
              class="support-dismiss-for-login"
              @click="dismissForLogin"
            >{{ t('onsiteSupport.dismissForLogin') }}</button>
            <button
              data-test="support-close"
              type="button"
              class="support-close"
              :title="t('onsiteSupport.minimize')"
              :aria-label="t('onsiteSupport.minimize')"
              @click="open = false"
            >
              <Icon name="x" size="sm" />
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
          :data-launch="ambient === 'launch' ? (dock.height < 0.16 ? 'down' : 'up') : undefined"
          :title="launcherLabel"
          :aria-label="launcherLabel"
          :aria-expanded="open"
          :aria-controls="activated ? 'onsite-support-window' : undefined"
          :tabindex="0"
          aria-haspopup="dialog"
          @pointerenter="onPointerEnter"
          @pointerleave="hovered = false"
          @keydown="keyboardFocused = true"
          @focus="onLauncherFocus"
          @blur="keyboardFocused = false"
          @pointerdown="onPointerDown"
          @click="toggle"
        >
          <span class="support-entrance">
            <SupportYolk
              :key="pressSequence"
              :motion="motion"
              :ambient="ambient"
              :side="dock.side"
              :launch-down="dock.height < 0.16"
              :pressed="pressed"
              :held="grabbing && !drag"
              :dragging="!!drag"
              :dismissed="auth.supportBubbleDismissed"
              :reaction="reaction"
              :attentive="(hovered || keyboardFocused) && !grabbing"
            />
          </span>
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
.support-entrance { display: block; transform-origin: 50% 82%; }
@media (prefers-reduced-motion: no-preference) {
  .support-entrance { animation: support-entrance 780ms ease-out 100ms both; }
}
@keyframes support-entrance {
  0% { opacity: 0; transform: translateY(-15px) rotate(-8deg) scale(.78); }
  52% { opacity: 1; transform: translateY(2px) scale(1.07, .90); }
  76% { transform: translateY(-2px) scale(.98, 1.03); }
  100% { opacity: 1; transform: none; }
}
.support-launcher > :deep(*) { pointer-events: none; }
.floating-support[data-tucked="true"] .support-launcher { transform: translateX(var(--tuck-shift)); }
.floating-support[data-motion="walking"] .support-launcher { animation: support-walk var(--support-walk-ms) cubic-bezier(.22,.16,.78,.84) both; will-change: translate; }
@keyframes support-walk {
  from { translate: 0 0; }
  to { translate: var(--support-walk-x) var(--support-walk-y); }
}
@media (prefers-reduced-motion: no-preference) {
  .support-launcher[data-launch] {
    --flight-x: min(88px, calc(var(--support-viewport-width) * .22));
    --flight-y: min(32px, calc(var(--support-viewport-height) * .08));
    --flight-dx: var(--flight-x);
    --flight-dy: calc(-1 * var(--flight-y));
    animation: support-launch 2350ms ease-in-out;
  }
  .floating-support[data-side="right"] .support-launcher { --flight-dx: calc(-1 * var(--flight-x)); }
  .support-launcher[data-launch="down"] { --flight-dy: var(--flight-y); }
}
@keyframes support-launch {
  0%, 15%, 92%, 100% { translate: 0 0; }
  47%, 56% { translate: var(--flight-dx) var(--flight-dy); }
  78% { translate: calc(var(--flight-dx) * .37) calc(var(--flight-dy) * .72); }
}
.support-open .support-launcher { top: var(--bubble-launcher-top); cursor: pointer; }
.support-dragging .support-launcher { cursor: grabbing; transition: none; }
.support-launcher { isolation: isolate; }
.support-launcher:focus-visible, .support-close:focus-visible, .support-hint:focus-visible { outline: 2px solid var(--workspace-focus); outline-offset: 3px; }
.support-launcher:focus-visible { outline-offset: -3px; }
.support-hint {
  position: absolute;
  right: calc(100% - var(--support-dock-x) + 6px);
  top: clamp(0px, var(--support-dock-y), calc(100% - 4px));
  max-width: min(15rem, calc(var(--support-dock-x) - 6px));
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
.floating-support[data-side="left"] .support-hint { left: calc(var(--support-dock-x) + var(--dock-size) + 6px); right: auto; max-width: min(15rem, calc(100% - var(--support-dock-x) - 6px)); }
.floating-support[data-hint-above="true"] .support-hint { top: auto; bottom: calc(100% - var(--support-dock-y) - var(--dock-size)); }
.floating-support[data-hint-above="true"] .support-hint::after { top: auto; bottom: 20px; }
.floating-support[data-side="left"] .support-hint::after { right: auto; left: -4px; transform: rotate(225deg); }
.dark .support-hint, .dark .support-hint::after { border-color: #655435; background: #302c23; }
.support-hint-enter-active, .support-hint-leave-active { transition: opacity 160ms ease, transform 160ms ease; }
.support-hint-enter-from, .support-hint-leave-to { opacity: 0; transform: translateY(4px); }
.support-window {
  position: absolute;
  left: var(--bubble-left);
  top: var(--bubble-top);
  pointer-events: auto;
  display: flex;
  flex-direction: column;
  width: var(--bubble-width);
  max-height: var(--bubble-max-height);
  border: 1px solid var(--workspace-rule);
  border-radius: 18px;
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
.floating-support[data-bubble-placement="right"] .support-window::before { left: -6px; right: auto; transform: rotate(225deg); }
.floating-support[data-bubble-placement="top"] .support-window::before,
.floating-support[data-bubble-placement="bottom"] .support-window::before { top: auto; bottom: -6px; left: clamp(18px, calc(var(--bubble-tail-left) - 6px), calc(100% - 30px)); right: auto; transform: rotate(135deg); }
.floating-support[data-bubble-placement="bottom"] .support-window::before { top: -6px; bottom: auto; transform: rotate(315deg); }
.support-window-heading {
  display: flex;
  flex-shrink: 0;
  align-items: center;
  min-height: 2.75rem;
  gap: 0.25rem;
  padding: 0.125rem 0.25rem 0 1rem;
  background: var(--workspace-solid);
}
.support-window-heading h2 { margin-inline-end: auto; font-size: 0.8125rem; font-weight: 600; overflow-wrap: anywhere; }
.support-dismiss-for-login {
  min-height: 2.75rem;
  padding-inline: 0.5rem;
  border-radius: 6px;
  color: var(--workspace-muted);
  font-size: 0.75rem;
  line-height: 1.25;
}
.support-close { display: flex; align-items: center; justify-content: center; width: 2.75rem; height: 2.75rem; flex-shrink: 0; border-radius: 6px; color: var(--workspace-muted); }
.support-close:hover, .support-dismiss-for-login:hover { color: var(--workspace-ink); background: var(--workspace-hover); }
.support-close:focus-visible, .support-dismiss-for-login:focus-visible { outline: 2px solid #b98017; outline-offset: -2px; }
.support-window-enter-active, .support-window-leave-active { transition: opacity 140ms ease, transform 140ms ease; }
.support-window-enter-from, .support-window-leave-to { opacity: 0; transform: translateY(6px); }
.support-window :deep(.trial-section) { padding: 0.375rem 0.875rem 0.625rem; }
.support-window :deep(.trial-summary) { gap: 0.375rem; }
.support-window :deep(.trial-gift) { display: none; }
.support-window :deep(.trial-amount) { font-size: 0.875rem; }
.support-window-compact :deep(.trial-section) { padding-block: 0.25rem; }
.support-window-compact :deep(.trial-section > .support-muted) { display: none; }
@media (prefers-reduced-motion: reduce) {
  .floating-support .support-launcher, .support-launcher :deep(.egg), .support-window-enter-active, .support-window-leave-active, .support-hint-enter-active, .support-hint-leave-active { transition: none; }
}
</style>
