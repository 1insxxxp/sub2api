<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import { PIcon, PIconButton, PTooltip } from '@/components/passion'
import { useAuthStore } from '@/stores/auth'
import { useVisibleViewport } from '@/composables/useVisibleViewport'
import { type SupportStatus } from '@/api/support'
import SupportPanel from './SupportPanel.vue'
import SupportToolbar from './SupportToolbar.vue'
import TrialWelcomeDialog from './TrialWelcomeDialog.vue'
import { isSupportSessionCurrent } from './supportSession'
import { onlineSupportEnabled } from './onlineSupport'
import { useTrialOnboarding } from './useTrialOnboarding'

const props = defineProps<{ onboardingBlocked?: boolean }>()
const { t } = useI18n()
const auth = useAuthStore()
const route = useRoute()
const router = useRouter()
const open = ref(false)
const activated = ref(false)
const activeTool = ref<'support' | 'trial'>('support')
const toolbar = ref<InstanceType<typeof SupportToolbar>>()
const panel = ref<InstanceType<typeof SupportPanel>>()
const windowElement = ref<HTMLElement>()
const viewport = useVisibleViewport()
const visible = ref(document.visibilityState !== 'hidden')
const collapseStoragePrefix = 'onsite-support:toolbar-collapsed:v1'
const compactViewport = window.matchMedia('(max-width: 1199px)')
const isReadingRoute = () => ['/usage', '/affiliate', '/model-status'].includes(route.path)
function collapseKey(userId = auth.user?.id) {
  return userId ? `${collapseStoragePrefix}:${userId}` : collapseStoragePrefix
}
function readCollapsed(userId = auth.user?.id) {
  try {
    const saved = localStorage.getItem(collapseKey(userId))
    if (saved === 'true' || saved === 'false') return saved === 'true'
    if (userId) {
      const legacy = localStorage.getItem(collapseStoragePrefix)
      if (legacy === 'true' || legacy === 'false') {
        localStorage.setItem(collapseKey(userId), legacy)
        localStorage.removeItem(collapseStoragePrefix)
        return legacy === 'true'
      }
    }
  } catch { /* Keep tools usable when browser storage is unavailable. */ }
  return isReadingRoute() || compactViewport.matches
}
const collapsed = ref(readCollapsed())
function syncCollapsed() { collapsed.value = readCollapsed() }
watch(() => route.path, syncCollapsed)
function setCollapsed(value: boolean) {
  collapsed.value = value
  try { localStorage.setItem(collapseKey(), String(value)) } catch { /* In-memory preference remains available. */ }
}
const { show: welcomeVisible, status: welcomeStatus, acceptStatus: acceptWelcomeStatus, dismiss: dismissWelcome } = useTrialOnboarding(
  computed(() => !!props.onboardingBlocked || open.value), visible,
)
const compact = computed(() => viewport.value.height < 540)
const viewportStyle = computed(() => ({
  '--support-height': `${viewport.value.height}px`, '--support-width': `${viewport.value.width}px`,
  '--support-left': `${viewport.value.left}px`, '--support-top': `${viewport.value.top}px`,
}))
const keyboardOpen = computed(() => viewport.value.height < 420)
function showPanel(tool: 'support' | 'trial') {
  if (tool === 'support' && !onlineSupportEnabled) return
  if (props.onboardingBlocked || welcomeVisible.value || !isSupportSessionCurrent(auth.token)) return
  if (open.value && activeTool.value === tool) { open.value = false; return }
  activeTool.value = tool
  activated.value = true
  open.value = true
  void nextTick(() => {
    if (!open.value) return
    windowElement.value?.focus({ preventScroll: true })
    if (tool === 'support') panel.value?.focusComposer()
  })
}
function selectTool(tool: 'trial' | 'checkin' | 'top') {
  if (props.onboardingBlocked || welcomeVisible.value || !isSupportSessionCurrent(auth.token)) return
  if (tool === 'trial') showPanel('trial')
  else if (tool === 'checkin') { open.value = false; void router.push('/checkin') }
  else {
    const behavior = window.matchMedia('(prefers-reduced-motion: reduce)').matches ? 'instant' : 'smooth'
    const workspace = document.querySelector<HTMLElement>('.app-shell-content')
    workspace?.scrollTo?.({ top: 0, behavior })
    window.scrollTo({ top: 0, behavior })
  }
}
function dismissForLogin() {
  if (isSupportSessionCurrent(auth.token)) auth.dismissSupportBubble()
  open.value = false
}
function acceptStatus(value: SupportStatus) {
  acceptWelcomeStatus(value)
  if (open.value && activeTool.value === 'support') void nextTick(() => {
    if (open.value && document.activeElement === windowElement.value) panel.value?.focusComposer()
  })
}
function closeOnEscape(event: KeyboardEvent) {
  if (event.isComposing) return
  event.stopPropagation()
  open.value = false
}
watch(open, async value => {
  if (!value) {
    await nextTick()
    toolbar.value?.focusTool(activeTool.value)
  }
})
watch(() => auth.user?.id, userId => {
  collapsed.value = readCollapsed(userId)
  open.value = false
  activated.value = false
})
watch(() => auth.token, () => {
  if (!isSupportSessionCurrent(auth.token)) { open.value = false; activated.value = false }
})
watch(() => auth.supportBubbleDismissed, value => { if (value) open.value = false })
watch(() => route.query.support, value => {
  if (value !== 'open') return
  showPanel('support')
  const query = { ...route.query }
  delete query.support
  void router.replace({ path: route.path, query, hash: route.hash })
}, { immediate: true })
function visibilityChanged() { visible.value = document.visibilityState !== 'hidden' }
function storageChanged(event: StorageEvent) {
  if (event.key === collapseKey() || event.key === collapseStoragePrefix) collapsed.value = readCollapsed()
  if ((event.key === 'auth_token' || event.key === null) && !isSupportSessionCurrent(auth.token)) {
    open.value = false
    activated.value = false
  }
}
onMounted(() => {
  compactViewport.addEventListener('change', syncCollapsed)
  document.addEventListener('visibilitychange', visibilityChanged)
  window.addEventListener('storage', storageChanged)
})
onBeforeUnmount(() => {
  compactViewport.removeEventListener('change', syncCollapsed)
  document.removeEventListener('visibilitychange', visibilityChanged)
  window.removeEventListener('storage', storageChanged)
})
</script>

<template>
  <aside class="floating-support passion-support-tools" :class="{ 'support-tools-short': keyboardOpen }" :data-toolbar-collapsed="collapsed" :aria-label="t('onsiteSupport.toolbar')" :style="viewportStyle" :inert="welcomeVisible || !!onboardingBlocked">
    <div class="support-tools-anchor" :class="{
      'usage-dock': collapsed && route.path === '/usage',
      'affiliate-dock': collapsed && route.path === '/affiliate'
    }">
      <SupportToolbar ref="toolbar" :collapsed="collapsed" :active-tool="open ? activeTool : null" :controls="activated ? 'onsite-support-window' : undefined"
        @update:collapsed="setCollapsed" @toggle-support="showPanel('support')" @select="selectTool" />
    </div>
    <Transition name="support-window">
      <section v-if="activated" v-show="open" id="onsite-support-window" ref="windowElement" role="dialog" aria-labelledby="onsite-support-title" :inert="!open" tabindex="-1"
        class="support-window" :class="{ 'support-window-compact': compact, 'support-window-trial': activeTool === 'trial' }" @keydown.esc="closeOnEscape">
        <header class="support-window-heading">
          <h2 id="onsite-support-title">
            <PIcon v-if="activeTool === 'trial'" name="gift" />
            {{ t(activeTool === 'trial' ? 'onsiteSupport.trial' : 'onsiteSupport.title') }}
          </h2>
          <PTooltip :content="t('onsiteSupport.dismissForLogin')" placement="bottom-end"><template #trigger>
            <PIconButton data-test="support-dismiss-for-login" icon="eyeOff" :label="t('onsiteSupport.dismissForLogin')" :tooltip="false" @click="dismissForLogin" />
          </template></PTooltip>
          <PIconButton data-test="support-close" icon="x" :label="t('onsiteSupport.close')" @click="open = false" />
        </header>
        <SupportPanel ref="panel" :active="open && !onboardingBlocked" :compact="compact" :trial-only="activeTool === 'trial'" @status="acceptStatus" />
      </section>
    </Transition>
  </aside>
  <TrialWelcomeDialog v-if="welcomeStatus" :key="auth.user?.id" :show="welcomeVisible" :status="welcomeStatus" @status="acceptStatus" @close="dismissWelcome" />
</template>

<style scoped>
.passion-support-tools { --support-top-gap: max(64px, env(safe-area-inset-top)); --support-bottom: max(88px, env(safe-area-inset-bottom)); --support-available-height: calc(var(--support-height) - var(--support-bottom) - var(--support-top-gap)); position: fixed; left: var(--support-left); top: var(--support-top); width: var(--support-width); height: var(--support-height); z-index: var(--p-layer-floating-assistant); pointer-events: none; color: var(--p-color-text); font: var(--p-type-body); }
.support-tools-anchor { --support-toolbar-height: var(--support-available-height); position: absolute; right: max(0px, env(safe-area-inset-right)); bottom: var(--support-bottom); pointer-events: auto; transition: transform var(--p-motion-feedback) var(--p-motion-easing); }
.support-window { position: absolute; display: flex; flex-direction: column; right: max(58px, calc(env(safe-area-inset-right) + 54px)); bottom: var(--support-bottom); width: min(360px, calc(100% - 78px)); max-height: var(--support-available-height); min-height: min(400px, var(--support-available-height)); overflow: hidden; border: 1px solid var(--p-color-border-subtle); border-radius: var(--p-radius-surface); background: var(--p-color-surface); box-shadow: var(--p-color-shadow-popover); pointer-events: auto; outline: none; }
.support-window-heading { display: flex; flex: none; align-items: center; gap: var(--p-space-4); padding: var(--p-space-8) var(--p-space-8) var(--p-space-8) var(--p-space-16); border-block-end: 1px solid var(--p-color-border-subtle); }
.support-window-heading h2 { display: flex; align-items: center; gap: var(--p-space-8); min-width: 0; margin-inline-end: auto; color: var(--p-color-text); font: var(--p-type-body); font-weight: 600; overflow-wrap: anywhere; }
.support-window-heading h2 :deep(svg) { flex: none; width: 18px; height: 18px; color: var(--p-color-brand); }
.support-window-heading :deep(button) { min-width: 44px; min-height: 44px; }
.support-window :deep(.support-scroll) { max-height: none; }
.support-window.support-window-trial { min-height: 0; background: var(--p-color-surface-raised); }
.support-window-trial .support-window-heading { padding-block: var(--p-space-4); }
.support-window-trial :deep(.support-panel) { flex: 0 1 auto; background: transparent; }
.support-window-enter-active { transition: opacity var(--p-motion-overlay-enter) var(--p-motion-easing), transform var(--p-motion-overlay-enter) var(--p-motion-easing); }
.support-window-leave-active { transition: opacity var(--p-motion-overlay-exit) var(--p-motion-easing), transform var(--p-motion-overlay-exit) var(--p-motion-easing); }
.support-window-enter-from, .support-window-leave-to { opacity: 0; transform: translateX(8px); }
.passion-support-tools[data-toolbar-collapsed='true'] .support-tools-anchor { transform: translateX(calc(100% - 24px)); }
.passion-support-tools[data-toolbar-collapsed='true'] .support-tools-anchor :deep(.support-toolbar-toggle) {
  width: 23px;
  justify-content: center;
  padding-inline: 0;
}
@media (max-width: 639px) {
  .passion-support-tools { --support-bottom: max(80px, env(safe-area-inset-bottom)); }
  .support-window { right: max(56px, calc(env(safe-area-inset-right) + 54px)); width: calc(100% - max(68px, calc(env(safe-area-inset-right) + 62px)) - env(safe-area-inset-left)); min-height: min(360px, var(--support-available-height)); }
  .support-window-heading { padding-inline-start: var(--p-space-12); }
}
@media (max-width: 1199px) {
  /* Keep the collapsed rail discoverable without covering the page gutter.
   * The full toolbar still opens from the same edge after an explicit toggle. */
  .passion-support-tools[data-toolbar-collapsed='true'] .support-tools-anchor { transform: translateX(calc(100% - 24px)); }
  .passion-support-tools[data-toolbar-collapsed='true'] .support-tools-anchor :deep(.support-toolbar-toggle) { width: 23px; }
  .support-tools-anchor :deep(.support-toolbar[data-collapsed='true'] .support-toolbar-toggle svg) { width: 14px; height: 14px; }
}
.support-tools-short { --support-bottom: max(8px, env(safe-area-inset-bottom)); }
.support-tools-short .support-window { min-height: 0; }
@media (prefers-reduced-motion: reduce) { .support-tools-anchor, .support-window-enter-active, .support-window-leave-active { transition: none; } }
</style>
