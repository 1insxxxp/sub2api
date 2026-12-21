<template>
  <PDialog open :title="t('profile.totp.disableTitle')" :close-label="t('common.close')" :dismissible="!loading" width="narrow" @close="$emit('close')">
    <div class="profile-form">
      <PInlineAlert tone="warning">{{ t('profile.totp.disableWarning') }}</PInlineAlert>
      <PSpinner v-if="methodLoading" :label="t('common.loading')" />
      <form v-else class="profile-form" @submit.prevent="handleDisable">
        <PFormField v-if="verificationMethod === 'email'" id="totp-disable-email-code" :label="t('profile.totp.emailCode')" v-slot="field">
          <div class="profile-input-action">
            <PInput v-model="form.emailCode" :id="field.controlId" type="text" maxlength="6" inputmode="numeric" autocomplete="one-time-code" :placeholder="t('profile.totp.enterEmailCode')" />
            <PButton :disabled="sendingCode || codeCooldown > 0" @click="handleSendCode">
              {{ codeCooldown > 0 ? codeCooldown + 's' : (sendingCode ? t('common.sending') : t('profile.totp.sendCode')) }}
            </PButton>
          </div>
        </PFormField>
        <PFormField v-else id="password" :label="t('profile.currentPassword')" v-slot="field">
          <PInput v-model="form.password" :id="field.controlId" type="password" autocomplete="current-password" :placeholder="t('profile.totp.enterPassword')" />
        </PFormField>
        <div class="profile-actions">
          <PButton :disabled="loading" @click="$emit('close')">{{ t('common.cancel') }}</PButton>
          <PButton type="submit" variant="danger" :loading="loading" :disabled="!canSubmit">{{ t('profile.totp.confirmDisable') }}</PButton>
        </div>
      </form>
    </div>
  </PDialog>
</template>

<script setup lang="ts">
import { PButton, PDialog, PFormField, PInlineAlert, PInput, PSpinner } from '@/components/passion'
import { ref, onMounted, onUnmounted, computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores/app'
import { totpAPI } from '@/api'
import { extractApiErrorMessage } from '@/utils/apiError'

const emit = defineEmits<{
  close: []
  success: []
}>()

const { t } = useI18n()
const appStore = useAppStore()

const methodLoading = ref(true)
const verificationMethod = ref<'email' | 'password'>('password')
const loading = ref(false)
const sendingCode = ref(false)
let disposed = false
const codeCooldown = ref(0)
const cooldownTimer = ref<ReturnType<typeof setInterval> | null>(null)
const form = ref({
  emailCode: '',
  password: ''
})

const canSubmit = computed(() => {
  if (verificationMethod.value === 'email') {
    return form.value.emailCode.length === 6
  }
  return form.value.password.length > 0
})

const loadVerificationMethod = async () => {
  methodLoading.value = true
  try {
    const method = await totpAPI.getVerificationMethod()
    verificationMethod.value = method.method
  } catch (err: any) {
    appStore.showError(extractApiErrorMessage(err, t('common.error')))
    emit('close')
  } finally {
    methodLoading.value = false
  }
}

const handleSendCode = async () => {
  sendingCode.value = true
  try {
    await totpAPI.sendVerifyCode()
    if (disposed) return
    appStore.showSuccess(t('profile.totp.codeSent'))
    // Start cooldown
    codeCooldown.value = 60
    if (cooldownTimer.value) {
      clearInterval(cooldownTimer.value)
      cooldownTimer.value = null
    }
    cooldownTimer.value = setInterval(() => {
      codeCooldown.value--
      if (codeCooldown.value <= 0) {
        if (cooldownTimer.value) {
          clearInterval(cooldownTimer.value)
          cooldownTimer.value = null
        }
      }
    }, 1000)
  } catch (err: any) {
    appStore.showError(extractApiErrorMessage(err, t('profile.totp.sendCodeFailed')))
  } finally {
    sendingCode.value = false
  }
}

const handleDisable = async () => {
  if (!canSubmit.value) return

  loading.value = true

  try {
    const request = verificationMethod.value === 'email'
      ? { email_code: form.value.emailCode }
      : { password: form.value.password }

    await totpAPI.disable(request)
    appStore.showSuccess(t('profile.totp.disableSuccess'))
    emit('success')
  } catch (err: any) {
    appStore.showError(extractApiErrorMessage(err, t('profile.totp.disableFailed')))
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  loadVerificationMethod()
})

onUnmounted(() => {
  disposed = true
  if (cooldownTimer.value) {
    clearInterval(cooldownTimer.value)
    cooldownTimer.value = null
  }
})
</script>
