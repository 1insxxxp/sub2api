<template>
    <div class="support-panel" :class="{ 'support-panel-compact': compact }">
      <section class="trial-section" :aria-label="t('onsiteSupport.trial')" :aria-busy="loading || claiming">
        <div class="trial-heading">
          <div class="min-w-0">
            <h3 class="trial-label">{{ t('onsiteSupport.trial') }}</h3>
            <span v-if="status" data-test="trial-amount" class="trial-amount">
              ${{ (status.application?.amount ?? status.amount).toFixed(2) }}
            </span>
          </div>
          <button
            v-if="!status?.application && (!status || status.enabled)"
            data-test="trial-claim"
            type="button"
            class="btn btn-primary min-h-11 gap-2"
            :disabled="!initialized || loading || claiming"
            @click="claim"
          >
            <Icon name="gift" size="sm" />
            {{ t(claiming ? 'onsiteSupport.claiming' : 'onsiteSupport.claim') }}
          </button>
          <button
            v-else
            type="button"
            class="btn btn-secondary workspace-icon-button min-h-11"
            :title="t('onsiteSupport.refresh')"
            :aria-label="t('onsiteSupport.refresh')"
            :disabled="loading || claiming"
            @click="loadStatus"
          >
            <Icon name="refresh" size="sm" />
          </button>
        </div>
        <div v-if="status?.application" class="trial-result" aria-live="polite">
          <span class="trial-state" :class="`trial-state-${status.application.status}`">{{ t(`onsiteSupport.status.${status.application.status}`) }}</span>
          <p>{{ t(`onsiteSupport.${status.application.status}Hint`) }}</p>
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
          <button type="button" class="min-h-11 px-2 underline underline-offset-4" :disabled="loading || claiming" @click="loadStatus">
            {{ t('onsiteSupport.retry') }}
          </button>
        </p>
      </section>

      <section class="support-chat" :aria-label="chatTitle">
        <div ref="transcript" role="log" aria-live="polite" :aria-label="chatTitle" class="chat-transcript">
          <div v-if="!messages.length && !sending" class="chat-welcome">
            <p class="chat-speaker">{{ chatTitle }}</p>
            <p class="chat-content">{{ t('onsiteSupport.emptyChat') }}</p>
          </div>
          <article v-for="(message, index) in messages" :key="index" class="chat-message" :class="{ 'chat-message-user': message.role === 'user' }">
            <p class="chat-speaker">{{ t(message.role === 'user' ? 'onsiteSupport.you' : message.mode === 'ai' ? 'onsiteSupport.ai' : 'onsiteSupport.faq') }}</p>
            <p class="chat-content">{{ message.content }}</p>
          </article>
          <template v-if="sending">
            <article class="chat-message chat-message-user">
              <p class="chat-speaker">{{ t('onsiteSupport.you') }}</p>
              <p class="chat-content">{{ outgoing }}</p>
            </article>
            <div role="status" class="chat-typing">
              <span class="sr-only">{{ t('onsiteSupport.replying') }}</span>
              <span aria-hidden="true" class="typing-dot" />
              <span aria-hidden="true" class="typing-dot" />
              <span aria-hidden="true" class="typing-dot" />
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
            class="input min-w-0 text-sm"
            rows="2"
            maxlength="2000"
            :aria-label="t('onsiteSupport.message')"
            :placeholder="t('onsiteSupport.message')"
            :disabled="sending"
            @keydown="onComposerKeydown"
          />
          <button
            type="submit"
            class="btn btn-primary workspace-icon-button min-h-11"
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
import { useAuthStore } from '@/stores/auth'
import { getStatus, claimTrial, chat, type SupportMessage, type SupportStatus } from '@/api/support'
import { formatDateTime } from '@/utils/format'

const props = withDefaults(defineProps<{ active?: boolean, compact?: boolean }>(), { active: true, compact: false })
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
  if (value.application?.status === 'granted' && previous !== 'granted' && (previous || claiming.value)) {
    void auth.refreshUser().catch(() => {})
  }
}
async function loadStatus() {
  if (disposed || !props.active || loading.value || claiming.value) return
  const version = generation
  const controller = new AbortController()
  statusController = controller
  loading.value = true
  statusError.value = ''
  stopPolling()
  try {
    const value = await getStatus(controller.signal)
    if (version === generation && !controller.signal.aborted) acceptStatus(value)
  } catch {
    if (version === generation && !controller.signal.aborted) statusError.value = 'onsiteSupport.errors.load'
  } finally {
    if (version === generation) {
      loading.value = false
      schedulePoll()
    }
  }
}
async function claim() {
  if (!props.active || !initialized.value || loading.value || claiming.value || !status.value?.enabled || status.value.application) return
  const version = generation
  const controller = new AbortController()
  claimController = controller
  claiming.value = true
  statusError.value = ''
  stopPolling()
  try {
    // Refresh the identity cookie and reconcile any previous claim before submitting.
    const current = await getStatus(controller.signal)
    if (version !== generation || controller.signal.aborted) return
    acceptStatus(current)
    if (current.application || !current.enabled) return
    const result = await claimTrial(controller.signal)
    if (version === generation && !controller.signal.aborted) acceptStatus(result)
  } catch {
    if (version !== generation || controller.signal.aborted) return
    statusError.value = 'onsiteSupport.errors.claim'
    try {
      const result = await getStatus(controller.signal)
      if (version === generation && !controller.signal.aborted) {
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
  if (!message || !props.active || !auth.user || sending.value || disposed) return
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
    if (version !== generation || controller.signal.aborted) return
    messages.value.push({ role: 'user', content: message }, { role: 'assistant', content: result.reply, mode: result.mode })
    suggestClaim.value = result.suggest_claim
    draft.value = ''
  } catch {
    if (version === generation && !controller.signal.aborted) chatError.value = true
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
watch(() => auth.user?.id, () => {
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
}, { immediate: true })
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
onMounted(() => document.addEventListener('visibilitychange', visibilityChanged))
onBeforeUnmount(() => {
  disposed = true
  cancelRequests()
  document.removeEventListener('visibilitychange', visibilityChanged)
})
</script>

<style scoped>
.support-panel { display: flex; flex: 1; flex-direction: column; min-height: 0; color: var(--workspace-ink); }
.support-panel-compact { overflow-y: auto; overscroll-behavior: contain; }
.support-panel-compact .trial-section { max-height: none; overflow: visible; }
.support-panel-compact .support-chat { flex: 1 0 12rem; overflow: visible; }
.trial-section { flex-shrink: 0; max-height: 38%; overflow-y: auto; overscroll-behavior: contain; padding: 0.75rem 1rem; border-bottom: 1px solid var(--workspace-divider); background: var(--workspace-hover); }
.trial-heading { display: flex; align-items: center; justify-content: space-between; gap: 0.75rem; }
.trial-heading > div { display: flex; align-items: baseline; flex-wrap: wrap; gap: 0.5rem; }
.trial-heading .btn { min-height: 2.75rem; padding: 0.5rem 0.75rem; font-size: 0.8125rem; }
.trial-label { font-size: 0.8125rem; font-weight: 500; }
.trial-amount { font-size: 1rem; line-height: 1.2; font-weight: 600; font-variant-numeric: tabular-nums; }
.trial-result { display: grid; gap: 0.375rem; margin-top: 0.375rem; font-size: 0.8125rem; }
.trial-section > .support-muted { margin-top: 0.25rem; font-size: 0.75rem; }
.trial-details summary { cursor: pointer; width: fit-content; padding-block: 0.5rem; color: var(--workspace-muted); font-size: 0.75rem; }
.trial-details summary:focus-visible { outline: 2px solid var(--workspace-focus); outline-offset: 2px; }
.trial-details p { margin-bottom: 0.25rem; }
.trial-state { justify-self: start; font-size: 0.75rem; font-weight: 600; }
.trial-state-pending { color: #a16207; }
.trial-state-granted { color: #15803d; }
.trial-state-rejected { color: #b91c1c; }
.dark .trial-state-pending { color: #fcd34d; }
.dark .trial-state-granted { color: #86efac; }
.dark .trial-state-rejected { color: #fca5a5; }
.trial-date, .support-muted, .chat-speaker { color: var(--workspace-muted); }
.trial-date { font-size: 0.75rem; }
.support-error { color: #b91c1c; font-size: 0.875rem; overflow-wrap: anywhere; }
.dark .support-error { color: #fca5a5; }
.support-chat { display: flex; flex: 1; flex-direction: column; min-height: 0; overflow: hidden; }
.chat-transcript { display: flex; flex: 1; flex-direction: column; gap: 1.25rem; min-height: 0; overflow-y: auto; overscroll-behavior: contain; padding: 1rem; scrollbar-width: thin; }
.chat-welcome { margin-block: 0.25rem; }
.chat-message { max-width: 90%; min-width: 0; align-self: flex-start; }
.chat-message-user { align-self: flex-end; padding: 0.625rem 0.875rem; border: 1px solid var(--workspace-divider); border-radius: 8px; background: var(--workspace-hover); }
.chat-speaker { font-size: 0.6875rem; margin-bottom: 0.25rem; }
.chat-content { white-space: pre-wrap; overflow-wrap: anywhere; font-size: 0.875rem; line-height: 1.65; }
.chat-composer { display: flex; flex-shrink: 0; align-items: flex-end; gap: 0.5rem; padding: 0.75rem; border-top: 1px solid var(--workspace-divider); background: var(--workspace-control); }
.chat-composer textarea { flex: 1; min-height: 2.75rem; max-height: 6rem; resize: none; background: transparent; box-shadow: none; }
.chat-composer button { display: inline-flex; align-items: center; justify-content: center; width: 2.75rem; height: 2.75rem; flex-shrink: 0; padding: 0; }
.chat-claim-link { display: inline-flex; align-items: center; gap: 0.5rem; min-height: 2.75rem; padding-inline: 1rem; color: rgb(var(--brand-rgb)); font-size: 0.8125rem; }
.chat-typing { display: flex; align-items: center; gap: 0.3rem; padding-block: 0.5rem; }
.typing-dot { width: 0.3rem; height: 0.3rem; border-radius: 50%; background: var(--workspace-muted); animation: support-typing 1.2s ease-in-out infinite; }
.typing-dot:nth-of-type(3) { animation-delay: 0.15s; }
.typing-dot:nth-of-type(4) { animation-delay: 0.3s; }
@keyframes support-typing { 0%, 70%, 100% { opacity: 0.35; transform: translateY(0); } 35% { opacity: 1; transform: translateY(-2px); } }
@media (prefers-reduced-motion: reduce) { .typing-dot { animation: none; } }
@media (max-width: 639px) {
  .chat-message { max-width: 100%; }
  .chat-composer textarea { font-size: 1rem; }
}
</style>
