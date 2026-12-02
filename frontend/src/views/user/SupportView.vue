<template>
  <AppLayout>
    <div class="user-workspace support-page mx-auto w-full max-w-4xl">
      <section class="trial-section" :aria-label="t('onsiteSupport.trial')" :aria-busy="loading || claiming">
        <div class="trial-heading">
          <div class="min-w-0">
            <h2 class="text-sm font-semibold">{{ t('onsiteSupport.trial') }}</h2>
            <p v-if="status" data-test="trial-amount" class="trial-amount">
              ${{ (status.application?.amount ?? status.amount).toFixed(2) }}
            </p>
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
          <p class="trial-date">{{ t('onsiteSupport.createdAt') }} · {{ formatDateTime(status.application.created_at) }}</p>
          <p v-if="status.application.granted_at" class="trial-date">{{ t('onsiteSupport.grantedAt') }} · {{ formatDateTime(status.application.granted_at) }}</p>
          <p v-if="status.application.legacy" class="trial-date">{{ t('onsiteSupport.legacy') }}</p>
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

      <section class="workspace-surface support-chat" :aria-label="chatTitle">
        <div class="chat-heading">
          <Icon name="chat" size="sm" />
          <h2 class="text-sm font-semibold">{{ chatTitle }}</h2>
        </div>
        <div ref="transcript" role="log" aria-live="polite" :aria-label="chatTitle" class="chat-transcript">
          <p v-if="!messages.length && !sending" class="chat-empty">{{ t('onsiteSupport.emptyChat') }}</p>
          <article v-for="(message, index) in messages" :key="index" class="chat-message" :class="{ 'chat-message-user': message.role === 'user' }">
            <p class="chat-speaker">{{ t(message.role === 'user' ? 'onsiteSupport.you' : message.mode === 'ai' ? 'onsiteSupport.ai' : 'onsiteSupport.faq') }}</p>
            <p class="chat-content">{{ message.content }}</p>
          </article>
          <template v-if="sending">
            <article class="chat-message chat-message-user">
              <p class="chat-speaker">{{ t('onsiteSupport.you') }}</p>
              <p class="chat-content">{{ outgoing }}</p>
            </article>
            <p role="status" class="support-muted text-sm">{{ t('onsiteSupport.replying') }}</p>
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
            v-model="draft"
            data-test="support-message"
            class="input min-w-0 resize-y text-sm"
            rows="2"
            :aria-label="t('onsiteSupport.message')"
            :placeholder="t('onsiteSupport.message')"
            :disabled="sending"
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
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import AppLayout from '@/components/layout/AppLayout.vue'
import Icon from '@/components/icons/Icon.vue'
import { useAuthStore } from '@/stores/auth'
import { getStatus, claimTrial, chat, type SupportMessage, type SupportStatus } from '@/api/support'
import { formatDateTime } from '@/utils/format'
import '@/styles/user-workspace.css'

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
  if (!disposed && document.visibilityState !== 'hidden' && status.value?.application?.status === 'pending' && !claiming.value) {
    timer = setTimeout(() => { void loadStatus() }, 15000)
  }
}
function acceptStatus(value: SupportStatus) {
  const previous = status.value?.application?.status
  status.value = value
  initialized.value = true
  if (value.application?.status === 'granted' && previous !== 'granted' && (previous || claiming.value)) {
    void auth.refreshUser().catch(() => {})
  }
}
async function loadStatus() {
  if (disposed || loading.value || claiming.value) return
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
  if (!initialized.value || loading.value || claiming.value || !status.value?.enabled || status.value.application) return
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
  if (!message || sending.value || disposed) return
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
function visibilityChanged() {
  stopPolling()
  if (document.visibilityState !== 'hidden' && status.value?.application?.status === 'pending') void loadStatus()
}
function cancelRequests() {
  generation++
  stopPolling()
  statusController?.abort()
  claimController?.abort()
  chatController?.abort()
}
watch(() => `${auth.user?.id}:${auth.token ?? ''}`, () => {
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
  if (auth.user) void loadStatus()
}, { immediate: true })
onMounted(() => document.addEventListener('visibilitychange', visibilityChanged))
onBeforeUnmount(() => {
  disposed = true
  cancelRequests()
  document.removeEventListener('visibilitychange', visibilityChanged)
})
</script>

<style scoped>
.support-page { gap: 1.25rem; }
.trial-section { padding: 0.25rem 0 0.5rem; }
.trial-heading { display: flex; align-items: center; justify-content: space-between; gap: 1rem; margin-bottom: 0.75rem; }
.trial-amount { margin-top: 0.375rem; font-size: 1.75rem; line-height: 1.2; font-weight: 600; font-variant-numeric: tabular-nums; }
.trial-result { display: grid; gap: 0.5rem; font-size: 0.875rem; }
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
.support-chat { overflow: hidden; }
.chat-heading { display: flex; align-items: center; gap: 0.5rem; padding: 0.875rem 1rem; border-bottom: 1px solid var(--workspace-divider); }
.chat-transcript { display: flex; flex-direction: column; gap: 1rem; min-height: 12rem; max-height: 28rem; overflow-y: auto; overscroll-behavior: contain; padding: 1rem; }
.chat-empty { margin: auto; padding-block: 3rem; font-size: 0.875rem; color: var(--workspace-muted); }
.chat-message { max-width: 90%; min-width: 0; align-self: flex-start; }
.chat-message-user { align-self: flex-end; padding: 0.625rem 0.875rem; border-radius: 6px; background: var(--workspace-hover); }
.chat-speaker { font-size: 0.6875rem; margin-bottom: 0.25rem; }
.chat-content { white-space: pre-wrap; overflow-wrap: anywhere; font-size: 0.875rem; line-height: 1.65; }
.chat-composer { display: flex; align-items: flex-end; gap: 0.75rem; padding: 0.875rem 1rem; border-top: 1px solid var(--workspace-divider); }
.chat-composer textarea { flex: 1; max-height: 10rem; }
.chat-claim-link { display: inline-flex; align-items: center; gap: 0.5rem; min-height: 2.75rem; padding-inline: 1rem; color: rgb(var(--brand-rgb)); font-size: 0.8125rem; }
@media (max-width: 639px) {
  .chat-transcript { max-height: 45dvh; }
  .chat-message { max-width: 100%; }
  .chat-composer { padding: 0.75rem; gap: 0.5rem; }
}
</style>
