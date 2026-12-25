<template>
  <div class="support-panel" :class="{ 'support-panel-trial-only': trialOnly || !status?.ai_enabled }">
    <div ref="scrollArea" class="support-scroll">
      <section class="trial-section" :aria-label="t('onsiteSupport.trial')" :aria-busy="loading || claiming">
        <div class="trial-heading">
          <div class="trial-summary">
            <span class="trial-gift" aria-hidden="true">
              <SupportYolk v-if="active && status?.application?.status === 'granted'" motion="free" side="right" :pressed="false" ambient="celebrate" />
              <PIcon v-else name="gift" />
            </span>
            <div class="trial-identity">
              <h3 class="trial-label">{{ t('onsiteSupport.trial') }}</h3>
              <span v-if="status" data-test="trial-amount" class="trial-amount">
                ${{ (status.application?.amount ?? status.amount).toFixed(2) }}
              </span>
            </div>
          </div>
          <PButton
            v-if="!status?.application && (!status || status.enabled)"
            data-test="trial-claim"
            type="button"
            class="support-action trial-claim"
            variant="primary"
            :disabled="!initialized || loading || claiming"
            @click="claim"
          >
            <PIcon name="gift" />
            {{ t(claiming ? 'onsiteSupport.claiming' : 'onsiteSupport.claim') }}
          </PButton>
          <PIconButton
            v-else
            type="button"
            class="support-icon-button trial-refresh"
            icon="refresh"
            :label="t('onsiteSupport.refresh')"
            :loading="loading"
            :disabled="loading || claiming"
            @click="loadStatus"
          />
        </div>
        <div v-if="status?.application" class="trial-result" aria-live="polite">
          <div class="trial-status-line">
            <span class="trial-state" :class="`trial-state-${status.application.status}`">{{ t(`onsiteSupport.status.${status.application.status}`) }}</span>
            <p>{{ t(`onsiteSupport.${status.application.status}Hint`) }}</p>
          </div>
          <p v-if="status.application.review_reason" class="whitespace-pre-wrap break-words">{{ t('onsiteSupport.reason') }} · {{ status.application.review_reason }}</p>
        </div>
        <p v-else-if="status" class="support-muted text-sm">{{ t(status.enabled ? 'onsiteSupport.eligible' : 'onsiteSupport.disabled') }}</p>
        <p v-else-if="loading" role="status" class="support-muted text-sm">{{ t('onsiteSupport.loading') }}</p>
        <p v-if="statusError" role="alert" class="support-error">
          {{ t(statusError) }}
          <button type="button" class="support-retry" :disabled="loading || claiming" @click="loadStatus">
            {{ t('onsiteSupport.retry') }}
          </button>
        </p>
      </section>

      <section v-if="status?.ai_enabled && !trialOnly" class="support-chat" :aria-label="chatTitle">
        <div role="log" aria-live="polite" :aria-label="chatTitle" class="chat-transcript">
          <div v-if="!messages.length && !sending" class="chat-welcome">
            <span class="chat-avatar" aria-hidden="true">
              <SupportYolk motion="free" side="right" :pressed="false" />
            </span>
            <div class="chat-message-body">
              <p class="chat-speaker">{{ chatTitle }}</p>
              <p class="chat-content">{{ t('onsiteSupport.emptyChat') }}</p>
            </div>
          </div>
          <article v-for="(message, index) in messages" :key="index" class="chat-message" :class="{ 'chat-message-user': message.role === 'user' }">
            <span v-if="message.role !== 'user'" class="chat-avatar" aria-hidden="true">
              <SupportYolk motion="free" side="right" :pressed="false" />
            </span>
            <div class="chat-message-body">
              <p class="chat-speaker">{{ t(message.role === 'user' ? 'onsiteSupport.you' : message.mode === 'ai' ? 'onsiteSupport.ai' : 'onsiteSupport.faq') }}</p>
              <p class="chat-content">{{ message.content }}</p>
            </div>
          </article>
          <template v-if="sending">
            <article class="chat-message chat-message-user">
              <div class="chat-message-body">
                <p class="chat-speaker">{{ t('onsiteSupport.you') }}</p>
                <p class="chat-content">{{ outgoing }}</p>
              </div>
            </article>
            <div role="status" class="chat-typing">
              <span class="chat-avatar" aria-hidden="true">
                <SupportYolk motion="free" side="right" :pressed="false" />
              </span>
              <span class="sr-only">{{ t('onsiteSupport.replying') }}</span>
              <span class="typing-bubble" aria-hidden="true">
                <span class="typing-dot" />
                <span class="typing-dot" />
                <span class="typing-dot" />
              </span>
            </div>
          </template>
          <button
            v-if="suggestClaim && status?.enabled && !status.application"
            data-test="chat-trial-claim"
            type="button"
            class="chat-claim-link"
            :disabled="claiming || loading || !initialized"
            @click="claim"
          >
            <PIcon name="gift" />
            {{ t('onsiteSupport.claim') }}
          </button>
          <p v-if="chatError" role="alert" class="support-error">{{ t('onsiteSupport.errors.chat') }}</p>
        </div>
      </section>
    </div>
    <form v-if="status?.ai_enabled && !trialOnly" data-test="support-chat-form" class="chat-composer" :aria-label="chatTitle" @submit.prevent="send">
      <textarea
        ref="composer"
        v-model="draft"
        data-test="support-message"
        class="chat-input"
        rows="1"
        maxlength="2000"
        :aria-label="t('onsiteSupport.message')"
        :placeholder="t('onsiteSupport.message')"
        :disabled="sending"
        @keydown="onComposerKeydown"
      />
      <PIconButton
        type="submit"
        class="support-action support-icon-button chat-send"
        icon="arrowUp"
        variant="primary"
        :label="t('onsiteSupport.send')"
        :disabled="sending || !draft.trim()"
      />
    </form>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { PButton, PIcon, PIconButton } from '@/components/passion'
import SupportYolk from './SupportYolk.vue'
import { useAuthStore } from '@/stores/auth'
import { getStatus, claimTrial, chat, type SupportMessage, type SupportStatus } from '@/api/support'
import { isSupportSessionCurrent } from './supportSession'

const props = withDefaults(defineProps<{ active?: boolean, compact?: boolean, trialOnly?: boolean }>(), { active: true, compact: false, trialOnly: false })
const emit = defineEmits<{ status: [value: SupportStatus] }>()

const { t } = useI18n()
const auth = useAuthStore()
const status = ref<SupportStatus | null>(null)
const initialized = ref(false)
const loading = ref(false)
const claiming = ref(false)
const statusError = ref('')
const messages = ref<Array<SupportMessage & { mode?: 'ai' | 'faq' }>>([])
const draft = ref('')
const outgoing = ref('')
const sending = ref(false)
const suggestClaim = ref(false)
const chatError = ref(false)
const scrollArea = ref<HTMLElement>()
const composer = ref<HTMLTextAreaElement>()
const chatTitle = computed(() => t(status.value?.ai_enabled ? 'onsiteSupport.ai' : 'onsiteSupport.faq'))
let generation = 0
let disposed = false
let timer: ReturnType<typeof setTimeout> | undefined
let statusController: AbortController | undefined
let claimController: AbortController | undefined
let chatController: AbortController | undefined

function stopPolling() {
  clearTimeout(timer)
  timer = undefined
}
function schedulePoll() {
  stopPolling()
  if (!disposed && props.active && document.visibilityState !== 'hidden' && status.value?.application?.status === 'pending' && !claiming.value) {
    timer = setTimeout(() => { void loadStatus() }, 15000)
  }
}
function acceptStatus(value: SupportStatus) {
  const previous = status.value?.application?.status
  status.value = value
  emit('status', value)
  initialized.value = true
  if (value.application?.status === 'granted' && previous !== 'granted') {
    void auth.refreshUser().catch(() => {})
  }
}
function isCurrentRequest(version: number, controller: AbortController) {
  return !disposed && version === generation && !controller.signal.aborted && isSupportSessionCurrent(auth.token)
}
async function loadStatus() {
  if (disposed || !props.active || loading.value || claiming.value || !isSupportSessionCurrent(auth.token)) return
  const version = generation
  const controller = new AbortController()
  statusController = controller
  loading.value = true
  statusError.value = ''
  stopPolling()
  try {
    const value = await getStatus(controller.signal)
    if (isCurrentRequest(version, controller)) acceptStatus(value)
  } catch {
    if (isCurrentRequest(version, controller)) statusError.value = 'onsiteSupport.errors.load'
  } finally {
    if (version === generation) {
      loading.value = false
      schedulePoll()
    }
  }
}
async function claim() {
  if (!props.active || !initialized.value || loading.value || claiming.value || !status.value?.enabled || status.value.application || !isSupportSessionCurrent(auth.token)) return
  const version = generation
  const controller = new AbortController()
  claimController = controller
  claiming.value = true
  statusError.value = ''
  stopPolling()
  try {
    // Refresh the identity cookie and reconcile any previous claim before submitting.
    const current = await getStatus(controller.signal)
    if (!isCurrentRequest(version, controller)) return
    acceptStatus(current)
    if (current.application || !current.enabled) return
    const result = await claimTrial(controller.signal)
    if (isCurrentRequest(version, controller)) acceptStatus(result)
  } catch {
    if (!isCurrentRequest(version, controller)) return
    statusError.value = 'onsiteSupport.errors.claim'
    try {
      const result = await getStatus(controller.signal)
      if (isCurrentRequest(version, controller)) {
        acceptStatus(result)
        if (result.application) statusError.value = ''
      }
    } catch {
      // Keep the retry action available after a network failure.
    }
  } finally {
    if (version === generation) {
      claiming.value = false
      schedulePoll()
      await nextTick()
      if (isCurrentRequest(version, controller) && scrollArea.value) {
        scrollArea.value.scrollTop = 0
        scrollArea.value.querySelector('.trial-section .support-error, .trial-result')?.scrollIntoView?.({ block: 'start' })
      }
    }
  }
}
async function scrollToLatest() {
  await nextTick()
  if (scrollArea.value) scrollArea.value.scrollTop = scrollArea.value.scrollHeight
}
async function send() {
  const message = draft.value.trim()
  if (!message || !props.active || !auth.user || !status.value?.ai_enabled || sending.value || disposed || !isSupportSessionCurrent(auth.token)) return
  const version = generation
  const controller = new AbortController()
  chatController = controller
  sending.value = true
  outgoing.value = message
  chatError.value = false
  const history = messages.value.slice(-8).map(({ role, content }) => ({ role, content }))
  void scrollToLatest()
  try {
    const result = await chat({ message, history }, controller.signal)
    if (!isCurrentRequest(version, controller)) return
    messages.value.push({ role: 'user', content: message }, { role: 'assistant', content: result.reply, mode: result.mode })
    suggestClaim.value = result.suggest_claim
    draft.value = ''
  } catch {
    if (isCurrentRequest(version, controller)) chatError.value = true
  } finally {
    if (version === generation) {
      sending.value = false
      outgoing.value = ''
      void scrollToLatest()
    }
  }
}
function onComposerKeydown(event: KeyboardEvent) {
  if (event.key !== 'Enter' || event.shiftKey || event.ctrlKey || event.altKey || event.metaKey || event.isComposing) return
  event.preventDefault()
  void send()
}
function focusComposer() {
  composer.value?.focus({ preventScroll: true })
  if (props.compact) composer.value?.scrollIntoView?.({ block: 'nearest' })
}
defineExpose({ focusComposer })
function visibilityChanged() {
  stopPolling()
  if (props.active && document.visibilityState !== 'hidden' && status.value?.application?.status === 'pending') void loadStatus()
}
function cancelRequests() {
  generation++
  stopPolling()
  statusController?.abort()
  claimController?.abort()
  chatController?.abort()
}
function resetSession() {
  cancelRequests()
  status.value = null
  initialized.value = false
  loading.value = false
  claiming.value = false
  sending.value = false
  messages.value = []
  draft.value = ''
  outgoing.value = ''
  statusError.value = ''
  suggestClaim.value = false
  chatError.value = false
  if (auth.user && props.active) void loadStatus()
}
watch([() => auth.user?.id, () => auth.token], ([userId], [previousUserId]) => {
  if (userId !== previousUserId || !isSupportSessionCurrent(auth.token) || !initialized.value) resetSession()
}, { immediate: true })
function storageChanged(event: StorageEvent) {
  if ((event.key === 'auth_token' || event.key === null) && (!isSupportSessionCurrent(auth.token) || !initialized.value)) resetSession()
}
watch(() => props.active, (active) => {
  stopPolling()
  if (active) {
    void loadStatus()
    void scrollToLatest()
  }
})
watch(() => props.compact, async (compact) => {
  if (compact && props.active && document.activeElement === composer.value) {
    await nextTick()
    composer.value?.scrollIntoView?.({ block: 'nearest' })
  }
})
onMounted(() => {
  document.addEventListener('visibilitychange', visibilityChanged)
  window.addEventListener('storage', storageChanged)
})
onBeforeUnmount(() => {
  disposed = true
  cancelRequests()
  document.removeEventListener('visibilitychange', visibilityChanged)
  window.removeEventListener('storage', storageChanged)
})
</script>

<style scoped>
.support-panel {
  display: flex;
  flex: 1;
  flex-direction: column;
  min-height: 0;
  min-width: 0;
  color: var(--p-color-text);
  background: var(--p-color-surface);
  font: var(--p-type-body);
}
.support-scroll { flex: 1 1 auto; min-height: 0; max-height: 18rem; overflow-y: auto; overscroll-behavior: contain; scrollbar-width: thin; }
.support-panel-trial-only .support-scroll { max-height: none; }
.support-panel-trial-only .trial-section { border-bottom: 0; }
.support-action, .support-icon-button { flex-shrink: 0; min-height: var(--p-size-touch-target); }
.support-icon-button { width: var(--p-size-touch-target); height: var(--p-size-touch-target); padding: 0; }
.chat-claim-link:focus-visible, .support-retry:focus-visible { outline: 2px solid var(--p-color-input-focus); outline-offset: 2px; }
.trial-section {
  padding: 0.75rem 1rem;
  border-bottom: 1px solid var(--p-color-border-subtle);
}
.trial-heading { display: flex; align-items: center; justify-content: space-between; flex-wrap: wrap; gap: var(--p-space-8); }
.trial-summary { display: flex; flex: 1 1 128px; align-items: center; gap: var(--p-space-8); min-width: 0; }
.trial-gift { position: relative; display: grid; flex-shrink: 0; place-items: center; width: 2rem; height: 2rem; border-radius: var(--p-radius-control); color: var(--p-color-text-secondary); background: var(--p-color-surface-muted); }
.trial-identity { display: flex; align-items: baseline; flex-wrap: wrap; gap: 0.25rem 0.5rem; min-width: 0; }
.trial-label { font-size: 0.8125rem; font-weight: 500; overflow-wrap: anywhere; }
.trial-amount { font-size: 1rem; line-height: 1.2; font-weight: 600; font-variant-numeric: tabular-nums; }
.trial-result { display: grid; gap: 0.25rem; margin-top: 0.375rem; font-size: 0.8125rem; line-height: 1.6; }
.trial-gift :deep(.mascot) { position: absolute; top: 50%; left: 50%; transform: translate(-50%, -50%) scale(.74); }
.trial-status-line { display: flex; align-items: baseline; flex-wrap: wrap; gap: 0.25rem 0.5rem; }
.trial-status-line > p { color: var(--p-color-text-secondary); overflow-wrap: anywhere; }
.trial-section > .support-muted { margin-top: 0.375rem; font-size: 0.75rem; line-height: 1.6; }
.trial-state { flex-shrink: 0; font-size: 0.75rem; font-weight: 600; }
.trial-state-pending { color: var(--p-color-warning); }
.trial-state-granted { color: var(--p-color-success); }
.trial-state-rejected { color: var(--p-color-danger); }
.support-muted, .chat-speaker { color: var(--p-color-text-secondary); }
.support-error { margin-top: 0.375rem; color: var(--p-color-danger); font-size: 0.8125rem; line-height: 1.6; overflow-wrap: anywhere; }
.support-retry { min-height: 2.75rem; margin-inline-start: 0.25rem; text-decoration: underline; text-underline-offset: 3px; }
.chat-transcript { display: flex; flex-direction: column; gap: 0.75rem; min-width: 0; padding: 0.875rem; }
.chat-welcome { display: flex; align-items: flex-start; gap: 0.5rem; }
.chat-welcome .chat-avatar, .chat-welcome .chat-speaker { display: none; }
.chat-welcome .chat-message-body { padding: 0.125rem; border: 0; background: transparent; }
.chat-welcome .chat-message-body::before { display: none; }
.chat-message { display: flex; align-items: flex-start; align-self: flex-start; gap: 0.5rem; max-width: 95%; min-width: 0; animation: support-message-in 160ms ease-out; }
.chat-message-body { position: relative; min-width: 0; padding: 0.625rem 0.75rem; border: 1px solid var(--p-color-border-subtle); border-radius: var(--p-radius-surface); background: var(--p-color-surface); }
.chat-message-body::before { content: ''; position: absolute; top: 12px; left: -4px; width: 7px; height: 7px; border-left: 1px solid var(--p-color-border-subtle); border-bottom: 1px solid var(--p-color-border-subtle); background: var(--p-color-surface); transform: rotate(45deg); }
.chat-avatar { display: grid; flex-shrink: 0; place-items: center; width: 1.875rem; height: 2rem; }
.chat-avatar :deep(.mascot) { transform: scale(.62); }
.chat-message-user { align-self: flex-end; max-width: 88%; padding-right: 4px; }
.chat-message-user .chat-message-body { background: var(--p-color-surface-muted); }
.chat-message-user .chat-message-body::before { left: auto; right: -4px; background: var(--p-color-surface-muted); transform: rotate(225deg); }
.chat-speaker { font-size: 0.6875rem; margin-bottom: 0.25rem; }
.chat-content { white-space: pre-wrap; overflow-wrap: anywhere; font-size: 0.875rem; line-height: 1.65; }
.chat-composer {
  display: flex;
  flex-shrink: 0;
  align-items: flex-end;
  gap: 0.5rem;
  margin: 0.25rem 0.625rem 0.625rem;
  padding: 0.25rem;
  border: 1px solid var(--p-color-border-control);
  border-radius: var(--p-radius-surface);
  background: var(--p-color-surface);
  transition: border-color var(--p-motion-control) var(--p-motion-easing);
}
.chat-composer:focus-within { border-color: var(--p-color-input-focus); box-shadow: none; }
.chat-input { flex: 1; min-width: 0; height: 2.75rem; max-height: 6rem; padding: 0.6875rem 0.5rem; border: 0; border-radius: var(--p-radius-small); outline: none; color: var(--p-color-text); background: transparent; box-shadow: none; font: var(--p-type-body); line-height: 1.5; resize: none; }
.chat-input::placeholder { color: var(--p-color-text-secondary); }
.chat-input:disabled { cursor: wait; }
.chat-claim-link { display: inline-flex; align-items: center; align-self: flex-start; gap: 0.5rem; min-height: 2.75rem; margin-inline: 1rem; color: var(--p-color-text); font-size: 0.8125rem; }
.chat-claim-link:hover:not(:disabled) { text-decoration: underline; text-underline-offset: 3px; }
.chat-claim-link:disabled { color: var(--p-color-text-disabled); cursor: not-allowed; }
.chat-typing { display: flex; align-items: flex-start; gap: 0.5rem; }
.typing-bubble { display: flex; align-items: center; justify-content: center; gap: 0.3rem; min-width: 3.5rem; height: 2.5rem; border: 1px solid var(--p-color-border-subtle); border-radius: var(--p-radius-surface); background: var(--p-color-surface-muted); }
.typing-dot { width: 0.3rem; height: 0.3rem; border-radius: 50%; background: var(--p-color-text-secondary); animation: support-typing 1.2s ease-in-out infinite; }
.typing-dot:nth-child(2) { animation-delay: 0.15s; }
.typing-dot:nth-child(3) { animation-delay: 0.3s; }
@keyframes support-message-in { from { opacity: 0; transform: translateY(3px); } to { opacity: 1; transform: none; } }
@keyframes support-typing { 0%, 70%, 100% { opacity: 0.35; transform: translateY(0); } 35% { opacity: 1; transform: translateY(-2px); } }
@media (prefers-reduced-motion: reduce) {
  .chat-message, .typing-dot { animation: none; }
  .support-action, .support-icon-button, .chat-composer { transition: none; }
}
@media (max-width: 639px) {
  .chat-message { max-width: 100%; }
  .chat-message-user { max-width: 92%; }
  .chat-input { font-size: 1rem; }
}
</style>
