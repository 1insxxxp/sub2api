<template>
  <PSettingsSection layout="panel" :title="t('profile.balanceNotify.title')" :description="t('profile.balanceNotify.description')">
    <PSwitch v-model="notifyEnabled" :label="t('profile.balanceNotify.enabled')" @update:model-value="handleToggle" />
    <template v-if="notifyEnabled">
      <PFormField id="profile-notify-threshold" :label="t('profile.balanceNotify.threshold')" :help="t('profile.balanceNotify.thresholdHint')" v-slot="field">
        <form class="profile-input-action" @submit.prevent="handleThresholdUpdate">
          <div class="p-input"><span aria-hidden="true">$</span><input v-model.number="customThreshold" :id="field.controlId" :aria-describedby="field.describedBy" type="number" min="0" step="0.01"
            :placeholder="systemDefaultThreshold > 0 ? t('profile.balanceNotify.systemDefault') + ' $' + systemDefaultThreshold : t('profile.balanceNotify.thresholdPlaceholder')"></div>
          <PButton type="submit" variant="primary" :loading="savingThreshold">{{ t('common.save') }}</PButton>
        </form>
      </PFormField>
      <div class="profile-form">
        <h3>{{ t('profile.balanceNotify.extraEmails') }}</h3>
        <p class="profile-muted">{{ t('profile.balanceNotify.extraEmailsHint') }}</p>
        <div v-if="emailEntries.length" class="profile-records">
          <div v-for="entry in emailEntries" :key="entry.email" class="profile-notify-row">
            <div class="profile-row">
              <div class="profile-notify-address">
                <PSwitch :model-value="!entry.disabled" :label="entry.email" @update:model-value="handleEmailToggle(entry)" />
              </div>
              <div class="profile-inline">
                <PStatusBadge :tone="entry.verified ? 'success' : 'warning'" :label="entry.verified ? t('profile.balanceNotify.verified') : t('profile.balanceNotify.unverified')" />
                <PButton v-if="!entry.verified && verifyingEmail !== entry.email" :loading="sendingSavedCode" @click="sendCodeForSaved(entry.email)">{{ t('profile.balanceNotify.verify') }}</PButton>
                <PIconButton icon="trash" :label="t('profile.balanceNotify.removeEmail')" @click="handleRemoveEmail(entry.email)" />
              </div>
            </div>
            <form v-if="!entry.verified && verifyingEmail === entry.email" class="profile-input-action profile-inset" @submit.prevent="verifySavedEmail(entry.email)">
              <PInput v-model="verifyCode" type="text" maxlength="6" inputmode="numeric" autocomplete="one-time-code" :aria-label="t('profile.balanceNotify.codePlaceholder')" :placeholder="t('profile.balanceNotify.codePlaceholder')" />
              <div class="profile-inline">
                <PButton type="submit" variant="primary" :disabled="verifyCode.length !== 6" :loading="verifyingSaved">{{ t('profile.balanceNotify.verify') }}</PButton>
                <PButton :disabled="verifyCountdown > 0 || sendingSavedCode" @click="sendCodeForSaved(entry.email)">{{ verifyCountdown > 0 ? verifyCountdown + 's' : t('profile.balanceNotify.resend') }}</PButton>
                <PButton @click="verifyingEmail = ''">{{ t('common.cancel') }}</PButton>
              </div>
            </form>
          </div>
        </div>
        <div v-for="(pe, idx) in pendingEmails" :key="pe.email" class="profile-notify-pending-row">
          <span class="profile-pending-address">{{ pe.email }}</span>
          <div v-if="!pe.codeSent" class="profile-inline">
            <PButton :loading="pe.sending" @click="sendCodeFor(idx)">{{ t('profile.balanceNotify.sendCode') }}</PButton>
            <PButton @click="pendingEmails.splice(idx, 1)">{{ t('profile.balanceNotify.removeEmail') }}</PButton>
          </div>
          <form v-else class="profile-input-action" @submit.prevent="verifyPending(idx)">
            <PInput v-model="pe.code" type="text" maxlength="6" inputmode="numeric" autocomplete="one-time-code" :aria-label="t('profile.balanceNotify.codePlaceholder')" :placeholder="t('profile.balanceNotify.codePlaceholder')" />
            <div class="profile-inline">
              <PButton type="submit" variant="primary" :disabled="pe.code.length !== 6" :loading="pe.verifying">{{ t('profile.balanceNotify.verify') }}</PButton>
              <PButton :disabled="pe.countdown > 0 || pe.sending" @click="sendCodeFor(idx)">{{ pe.countdown > 0 ? pe.countdown + 's' : t('profile.balanceNotify.resend') }}</PButton>
            </div>
          </form>
        </div>
        <form v-if="canAddMore" data-testid="profile-notify-add-form" class="profile-input-action" @submit.prevent="addPendingEmail">
          <PInput v-model="newEmail" type="email" autocomplete="email" :aria-label="t('profile.balanceNotify.extraEmails')" :placeholder="t('profile.balanceNotify.emailPlaceholder')" />
          <PButton type="submit" :disabled="!newEmail">{{ t('common.add') }}</PButton>
        </form>
        <p v-else class="profile-muted">{{ t('profile.balanceNotify.maxEmailsReached') }}</p>
      </div>
    </template>
  </PSettingsSection>
</template>

<script setup lang="ts">
import { PButton, PFormField, PIconButton, PInput, PSettingsSection, PStatusBadge, PSwitch } from '@/components/passion'
import { ref, computed, watch, onMounted, onUnmounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAuthStore } from '@/stores/auth'
import { useAppStore } from '@/stores/app'
import { userAPI } from '@/api'
import { extractApiErrorMessage } from '@/utils/apiError'
import type { NotifyEmailEntry } from '@/types'

const maxTotalEmails = 3

interface PendingEmail {
  email: string
  codeSent: boolean
  code: string
  sending: boolean
  verifying: boolean
  countdown: number
  timer: ReturnType<typeof setInterval> | null
}

const props = defineProps<{
  enabled: boolean
  threshold: number | null
  extraEmails: NotifyEmailEntry[]
  systemDefaultThreshold: number
  userEmail: string
}>()

const { t } = useI18n()
const authStore = useAuthStore()
const appStore = useAppStore()

const notifyEnabled = ref(props.enabled)
const customThreshold = ref<number | null>(props.threshold)
const emailEntries = ref<NotifyEmailEntry[]>([...props.extraEmails])
const pendingEmails = ref<PendingEmail[]>([])
const newEmail = ref('')
const savingThreshold = ref(false)

// State for verifying saved unverified emails
const verifyingEmail = ref('')
const verifyCode = ref('')
const verifyingSaved = ref(false)
const sendingSavedCode = ref(false)
const verifyCountdown = ref(0)
let verifyTimer: ReturnType<typeof setInterval> | null = null
let disposed = false

const canAddMore = computed(() => {
  return emailEntries.value.length + pendingEmails.value.length < maxTotalEmails
})

watch(() => props.enabled, (val) => { notifyEnabled.value = val })
watch(() => props.threshold, (val) => { customThreshold.value = val })
watch(() => props.extraEmails, (val) => { emailEntries.value = [...val] })

// When list is empty on mount, pre-fill the add input with user's email
onMounted(() => {
  if (emailEntries.value.length === 0 && props.userEmail) {
    newEmail.value = props.userEmail
  }
})

onUnmounted(() => {
  disposed = true
  for (const pe of pendingEmails.value) {
    if (pe.timer) clearInterval(pe.timer)
  }
  if (verifyTimer) clearInterval(verifyTimer)
})

const handleToggle = async () => {
  try {
    const updated = await userAPI.updateProfile({ balance_notify_enabled: notifyEnabled.value })
    authStore.user = updated
  } catch (err: unknown) {
    appStore.showError(extractApiErrorMessage(err, t('common.error')))
    notifyEnabled.value = !notifyEnabled.value
  }
}

const handleThresholdUpdate = async () => {
  savingThreshold.value = true
  try {
    const threshold = customThreshold.value && customThreshold.value > 0 ? customThreshold.value : 0
    const updated = await userAPI.updateProfile({ balance_notify_threshold: threshold })
    authStore.user = updated
    appStore.showSuccess(t('common.saved'))
  } catch (err: unknown) {
    appStore.showError(extractApiErrorMessage(err, t('common.error')))
  } finally {
    savingThreshold.value = false
  }
}

async function handleEmailToggle(entry: NotifyEmailEntry) {
  const newDisabled = !entry.disabled
  try {
    const updated = await userAPI.toggleNotifyEmail(entry.email, newDisabled)
    authStore.user = updated
    emailEntries.value = [...updated.balance_notify_extra_emails]
  } catch (err: unknown) {
    appStore.showError(extractApiErrorMessage(err, t('common.error')))
  }
}

function addPendingEmail() {
  const email = newEmail.value.trim()
  if (!email) return
  // Check duplicates
  const isDuplicate = emailEntries.value.some(e => e.email.toLowerCase() === email.toLowerCase())
    || pendingEmails.value.some(p => p.email.toLowerCase() === email.toLowerCase())
  if (isDuplicate) {
    appStore.showError(t('profile.balanceNotify.emailDuplicate'))
    return
  }
  pendingEmails.value.push({ email, codeSent: false, code: '', sending: false, verifying: false, countdown: 0, timer: null })
  newEmail.value = ''
}

async function sendCodeFor(idx: number) {
  const pe = pendingEmails.value[idx]
  if (!pe) return
  pe.sending = true
  try {
    await userAPI.sendNotifyEmailCode(pe.email)
    if (disposed || !pendingEmails.value.includes(pe)) return
    pe.codeSent = true
    pe.countdown = 60
    pe.timer = setInterval(() => {
      pe.countdown--
      if (pe.countdown <= 0 && pe.timer) {
        clearInterval(pe.timer)
        pe.timer = null
      }
    }, 1000)
    appStore.showSuccess(t('profile.balanceNotify.codeSent'))
  } catch (err: unknown) {
    appStore.showError(extractApiErrorMessage(err, t('common.error')))
  } finally {
    pe.sending = false
  }
}

async function verifyPending(idx: number) {
  const pe = pendingEmails.value[idx]
  if (!pe || !pe.code || pe.code.length !== 6) return
  pe.verifying = true
  try {
    await userAPI.verifyNotifyEmail(pe.email, pe.code)
    if (pe.timer) clearInterval(pe.timer)
    pendingEmails.value = pendingEmails.value.filter(entry => entry !== pe)
    appStore.showSuccess(t('profile.balanceNotify.verifySuccess'))
    const updated = await userAPI.getProfile()
    authStore.user = updated
    emailEntries.value = [...updated.balance_notify_extra_emails]
  } catch (err: unknown) {
    appStore.showError(extractApiErrorMessage(err, t('common.error')))
  } finally {
    pe.verifying = false
  }
}

const handleRemoveEmail = async (email: string) => {
  try {
    await userAPI.removeNotifyEmail(email)
    appStore.showSuccess(t('profile.balanceNotify.removeSuccess'))
    const updated = await userAPI.getProfile()
    authStore.user = updated
    emailEntries.value = [...updated.balance_notify_extra_emails]
  } catch (err: unknown) {
    appStore.showError(extractApiErrorMessage(err, t('common.error')))
  }
}

// Verify saved unverified emails
async function sendCodeForSaved(email: string) {
  sendingSavedCode.value = true
  try {
    await userAPI.sendNotifyEmailCode(email)
    if (disposed) return
    verifyingEmail.value = email
    verifyCode.value = ''
    verifyCountdown.value = 60
    if (verifyTimer) clearInterval(verifyTimer)
    verifyTimer = setInterval(() => {
      verifyCountdown.value--
      if (verifyCountdown.value <= 0 && verifyTimer) {
        clearInterval(verifyTimer)
        verifyTimer = null
      }
    }, 1000)
    appStore.showSuccess(t('profile.balanceNotify.codeSent'))
  } catch (err: unknown) {
    appStore.showError(extractApiErrorMessage(err, t('common.error')))
  } finally {
    sendingSavedCode.value = false
  }
}

async function verifySavedEmail(email: string) {
  if (!verifyCode.value || verifyCode.value.length !== 6) return
  verifyingSaved.value = true
  try {
    await userAPI.verifyNotifyEmail(email, verifyCode.value)
    verifyingEmail.value = ''
    verifyCode.value = ''
    if (verifyTimer) { clearInterval(verifyTimer); verifyTimer = null }
    appStore.showSuccess(t('profile.balanceNotify.verifySuccess'))
    const updated = await userAPI.getProfile()
    authStore.user = updated
    emailEntries.value = [...updated.balance_notify_extra_emails]
  } catch (err: unknown) {
    appStore.showError(extractApiErrorMessage(err, t('common.error')))
  } finally {
    verifyingSaved.value = false
  }
}
</script>
