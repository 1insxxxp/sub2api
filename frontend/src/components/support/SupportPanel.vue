<template>
    <div class="support-panel" :class="{ 'support-panel-compact': compact, 'support-panel-trial-only': trialOnly || !status?.ai_enabled }">
      <section class="trial-section" :aria-label="t('onsiteSupport.trial')" :aria-busy="loading || claiming">
        <div class="trial-heading">
          <div class="trial-summary">
            <span class="trial-gift" aria-hidden="true"><Icon name="gift" size="md" /></span>
            <div class="trial-identity">
              <h3 class="trial-label">{{ t('onsiteSupport.trial') }}</h3>
              <span v-if="status" data-test="trial-amount" class="trial-amount">
                ${{ (status.application?.amount ?? status.amount).toFixed(2) }}
              </span>
            </div>
          </div>
          <button
            v-if="!status?.application && (!status || status.enabled)"
            data-test="trial-claim"
            type="button"
            class="support-action trial-claim"
            :disabled="!initialized || loading || claiming"
            @click="claim"
          >
            <Icon name="gift" size="sm" />
            {{ t(claiming ? 'onsiteSupport.claiming' : 'onsiteSupport.claim') }}
          </button>
          <button
            v-else
            type="button"
            class="support-icon-button trial-refresh"
            :title="t('onsiteSupport.refresh')"
            :aria-label="t('onsiteSupport.refresh')"
            :disabled="loading || claiming"
            @click="loadStatus"
          >
            <Icon name="refresh" size="sm" :class="{ 'refresh-spinning': loading }" />
          </button>
        </div>
        <div v-if="status?.application" class="trial-result" aria-live="polite">
          <div class="trial-status-line">
            <span class="trial-state" :class="`trial-state-${status.application.status}`">{{ t(`onsiteSupport.status.${status.application.status}`) }}</span>
            <p>{{ t(`onsiteSupport.${status.application.status}Hint`) }}</p>
          </div>
          <p v-if="status.application.review_reason" class="whitespace-pre-wrap break-words">{{ t('onsiteSupport.reason') }} · {{ status.application.review_reason }}</p>
          <details class="trial-details">
            <summary>{{ t('onsiteSupport.applicationDetails') }}</summary>
            <p class="trial-date">{{ t('onsiteSupport.createdAt') }} · {{ formatDateTime(status.application.created_at) }}</p>
            <p v-if="status.application.granted_at" class="trial-date">{{ t('onsiteSupport.grantedAt') }} · {{ formatDateTime(status.application.granted_at) }}</p>
            <p v-if="status.application.legacy" class="trial-date">{{ t('onsiteSupport.legacy') }}</p>
          </details>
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
        <div ref="transcript" role="log" aria-live="polite" :aria-label="chatTitle" class="chat-transcript">
          <div v-if="!messages.length && !sending" class="chat-welcome">
            <span class="chat-welcome-mascot" aria-hidden="true">
              <SupportYolk motion="free" side="right" :pressed="false" />
            </span>
            <div>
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
        </div>
        <button
          v-if="suggestClaim && status?.enabled && !status.application"
          data-test="chat-trial-claim"
          type="button"
          class="chat-claim-link"
          :disabled="claiming || loading || !initialized"
          @click="claim"
        >
          <Icon name="gift" size="sm" />
          {{ t('onsiteSupport.claim') }}
        </button>
        <p v-if="chatError" role="alert" class="support-error px-4">{{ t('onsiteSupport.errors.chat') }}</p>
        <form data-test="support-chat-form" class="chat-composer" @submit.prevent="send">
          <textarea
            ref="composer"
            v-model="draft"
            data-test="support-message"
            class="chat-input"
            rows="2"
            maxlength="2000"
            :aria-label="t('onsiteSupport.message')"
            :placeholder="t('onsiteSupport.message')"
            :disabled="sending"
            @keydown="onComposerKeydown"
          />
          <button
            type="submit"
            class="support-action support-icon-button chat-send"
            :title="t('onsiteSupport.send')"
            :aria-label="t('onsiteSupport.send')"
            :disabled="sending || !draft.trim()"
          >
            <Icon name="arrowUp" size="sm" />
          </button>
        </form>
      </section>
    </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import SupportYolk from './SupportYolk.vue'
import { useAuthStore } from '@/stores/auth'
import { getStatus, claimTrial, chat, type SupportMessage, type SupportStatus } from '@/api/support'
import { formatDateTime } from '@/utils/format'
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
const transcript = ref<HTMLElement>()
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
    }
  }
}
async function scrollToLatest() {
  await nextTick()
  if (transcript.value) transcript.value.scrollTop = transcript.value.scrollHeight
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
  --support-accent: #ffce58;
  --support-accent-hover: #ffc23d;
  --support-accent-ink: #62420d;
  --support-tint: #fff6db;
  --support-tint-border: #efdfb3;
  --support-focus: #b98017;
  display: flex;
  flex: 1;
  flex-direction: column;
  min-height: 0;
  color: var(--workspace-ink);
  background: var(--workspace-solid);
}
.dark .support-panel {
  --support-accent: #e9b94b;
  --support-accent-hover: #f4c45b;
  --support-accent-ink: #f2d99d;
  --support-tint: #353126;
  --support-tint-border: #5b5033;
  --support-focus: #e9b94b;
}
.support-panel-compact { overflow-y: auto; overscroll-behavior: contain; }
.support-panel-compact .trial-section { max-height: none; overflow: visible; }
.support-panel-compact .support-chat { flex: 1 0 12rem; overflow: visible; }
.support-panel-trial-only { overflow-y: auto; }
.support-panel-trial-only .trial-section { max-height: none; border-bottom: 0; }
.support-action, .support-icon-button {
  display: inline-flex;
  flex-shrink: 0;
  align-items: center;
  justify-content: center;
  gap: 0.375rem;
  min-height: 2.75rem;
  border: 1px solid transparent;
  border-radius: 8px;
  transition: background-color 140ms ease, border-color 140ms ease, color 140ms ease;
}
.support-action {
  padding: 0.5rem 0.75rem;
  color: #4b340f;
  background: var(--support-accent);
  box-shadow: inset 0 1px 0 rgb(255 255 255 / 40%);
  font-size: 0.8125rem;
  font-weight: 600;
}
.support-action:hover:not(:disabled) { background: var(--support-accent-hover); }
.support-icon-button { width: 2.75rem; height: 2.75rem; padding: 0; }
.support-action:disabled { color: var(--workspace-muted); background: var(--workspace-hover); box-shadow: none; cursor: not-allowed; }
.support-icon-button:disabled { cursor: not-allowed; }
.support-action:focus-visible, .support-icon-button:focus-visible, .chat-claim-link:focus-visible, .support-retry:focus-visible, .trial-details summary:focus-visible {
  outline: 2px solid var(--support-focus);
  outline-offset: 2px;
}
.trial-section {
  flex-shrink: 0;
  max-height: 38%;
  overflow-y: auto;
  overscroll-behavior: contain;
  padding: 0.75rem 1rem;
  border-bottom: 1px solid var(--workspace-divider);
  scrollbar-width: thin;
}
.trial-heading { display: flex; align-items: center; justify-content: space-between; gap: 0.5rem; }
.trial-summary { display: flex; align-items: center; gap: 0.625rem; min-width: 0; }
.trial-gift { display: grid; flex-shrink: 0; place-items: center; width: 2rem; height: 2rem; border-radius: 8px; color: var(--support-accent-ink); background: var(--support-tint); }
.trial-identity { display: flex; align-items: baseline; flex-wrap: wrap; gap: 0.25rem 0.5rem; min-width: 0; }
.trial-label { font-size: 0.8125rem; font-weight: 500; overflow-wrap: anywhere; }
.trial-amount { font-size: 1rem; line-height: 1.2; font-weight: 600; font-variant-numeric: tabular-nums; }
.trial-refresh { color: var(--workspace-muted); }
.trial-refresh:hover:not(:disabled) { color: var(--support-accent-ink); background: var(--support-tint); }
.refresh-spinning { animation: support-refresh 1s linear infinite; }
.trial-result { display: grid; gap: 0.25rem; margin-top: 0.375rem; font-size: 0.8125rem; line-height: 1.6; }
.trial-status-line { display: flex; align-items: baseline; flex-wrap: wrap; gap: 0.25rem 0.5rem; }
.trial-status-line > p { color: var(--workspace-muted); overflow-wrap: anywhere; }
.trial-section > .support-muted { margin-top: 0.375rem; font-size: 0.75rem; line-height: 1.6; }
.trial-details summary { cursor: pointer; width: fit-content; padding-block: 0.375rem; color: var(--workspace-muted); font-size: 0.75rem; }
.trial-details p { margin-bottom: 0.25rem; }
.trial-state { flex-shrink: 0; font-size: 0.75rem; font-weight: 600; }
.trial-state-pending { color: #a16207; }
.trial-state-granted { color: #15803d; }
.trial-state-rejected { color: #b91c1c; }
.dark .trial-state-pending { color: #fcd34d; }
.dark .trial-state-granted { color: #86efac; }
.dark .trial-state-rejected { color: #fca5a5; }
.trial-date, .support-muted, .chat-speaker { color: var(--workspace-muted); }
.trial-date { font-size: 0.75rem; }
.support-error { margin-top: 0.375rem; color: #b91c1c; font-size: 0.8125rem; line-height: 1.6; overflow-wrap: anywhere; }
.dark .support-error { color: #fca5a5; }
.support-retry { min-height: 2.75rem; margin-inline-start: 0.25rem; text-decoration: underline; text-underline-offset: 3px; }
.support-chat { display: flex; flex: 1; flex-direction: column; min-height: 0; overflow: hidden; }
.chat-transcript { display: flex; flex: 1; flex-direction: column; gap: 1rem; min-height: 0; overflow-y: auto; overscroll-behavior: contain; padding: 1rem; scrollbar-width: thin; }
.chat-welcome { display: flex; flex: 1; flex-direction: column; align-items: center; justify-content: center; gap: 0.75rem; min-height: 10rem; padding-block: 1rem; text-align: center; }
.chat-welcome-mascot { display: grid; place-items: center; width: 4.5rem; height: 3.75rem; }
.chat-welcome-mascot :deep(.mascot) { transform: scale(1.4); }
.chat-welcome .chat-speaker { margin-bottom: 0.375rem; color: var(--workspace-ink); font-size: 0.875rem; font-weight: 600; }
.chat-welcome .chat-content { color: var(--workspace-muted); }
.chat-message { display: flex; align-items: flex-start; align-self: flex-start; gap: 0.5rem; max-width: 95%; min-width: 0; animation: support-message-in 160ms ease-out; }
.chat-message-body { min-width: 0; padding: 0.625rem 0.75rem; border: 1px solid var(--workspace-divider); border-radius: 8px; background: var(--workspace-hover); }
.chat-avatar { display: grid; flex-shrink: 0; place-items: center; width: 1.875rem; height: 2rem; }
.chat-avatar :deep(.mascot) { transform: scale(.62); }
.chat-message-user { align-self: flex-end; max-width: 88%; }
.chat-message-user .chat-message-body { border-color: var(--support-tint-border); background: var(--support-tint); }
.chat-message-user .chat-speaker { color: var(--support-accent-ink); }
.chat-speaker { font-size: 0.6875rem; margin-bottom: 0.25rem; }
.chat-content { white-space: pre-wrap; overflow-wrap: anywhere; font-size: 0.875rem; line-height: 1.65; }
.chat-composer {
  display: flex;
  flex-shrink: 0;
  align-items: flex-end;
  gap: 0.5rem;
  margin: 0.75rem;
  padding: 0.375rem;
  border: 1px solid var(--workspace-rule);
  border-radius: 8px;
  background: var(--workspace-control);
  box-shadow: var(--workspace-shadow);
  transition: border-color 140ms ease, box-shadow 140ms ease;
}
.chat-composer:focus-within { border-color: var(--support-focus); box-shadow: 0 0 0 2px rgb(233 185 75 / 16%); }
.chat-input { flex: 1; min-width: 0; min-height: 3.75rem; max-height: 6rem; padding: 0.375rem 0.5rem; border: 0; border-radius: 4px; outline: none; color: var(--workspace-ink); background: transparent; box-shadow: none; font-size: 0.875rem; line-height: 1.5; resize: none; }
.chat-input::placeholder { color: var(--workspace-muted); }
.chat-input:disabled { cursor: wait; }
.chat-claim-link { display: inline-flex; align-items: center; align-self: flex-start; gap: 0.5rem; min-height: 2.75rem; margin-inline: 1rem; color: var(--support-accent-ink); font-size: 0.8125rem; }
.chat-claim-link:hover:not(:disabled) { text-decoration: underline; text-underline-offset: 3px; }
.chat-claim-link:disabled { color: var(--workspace-muted); cursor: not-allowed; }
.chat-typing { display: flex; align-items: flex-start; gap: 0.5rem; }
.typing-bubble { display: flex; align-items: center; justify-content: center; gap: 0.3rem; min-width: 3.5rem; height: 2.5rem; border: 1px solid var(--workspace-divider); border-radius: 8px; background: var(--workspace-hover); }
.typing-dot { width: 0.3rem; height: 0.3rem; border-radius: 50%; background: var(--support-accent-ink); animation: support-typing 1.2s ease-in-out infinite; }
.typing-dot:nth-child(2) { animation-delay: 0.15s; }
.typing-dot:nth-child(3) { animation-delay: 0.3s; }
@keyframes support-message-in { from { opacity: 0; transform: translateY(3px); } to { opacity: 1; transform: none; } }
@keyframes support-refresh { to { transform: rotate(360deg); } }
@keyframes support-typing { 0%, 70%, 100% { opacity: 0.35; transform: translateY(0); } 35% { opacity: 1; transform: translateY(-2px); } }
@media (prefers-reduced-motion: reduce) {
  .chat-message, .typing-dot, .refresh-spinning { animation: none; }
  .support-action, .support-icon-button, .chat-composer { transition: none; }
}
@media (max-width: 639px) {
  .chat-message { max-width: 100%; }
  .chat-message-user { max-width: 92%; }
  .chat-input { font-size: 1rem; }
}
</style>
