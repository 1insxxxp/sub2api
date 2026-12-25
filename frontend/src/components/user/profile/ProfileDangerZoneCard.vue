<template>
  <PSettingsSection layout="panel" class="profile-danger" :title="t('profile.accountDeletion.title')" :description="t('profile.accountDeletion.description')">
    <div v-if="!confirming" class="profile-row">
      <p class="profile-muted">{{ t('profile.accountDeletion.summary') }}</p>
      <PButton variant="danger" data-testid="account-delete-open" @click="openConfirm">{{ t('profile.accountDeletion.open') }}</PButton>
    </div>
    <form v-else data-testid="account-delete-form" class="profile-form" @submit.prevent="submitDeletion">
      <PInlineAlert tone="danger">{{ t('profile.accountDeletion.confirmHint') }}</PInlineAlert>
      <PFormField id="account-delete-password" :label="t('profile.currentPassword')" v-slot="field">
        <PInput v-model="password" :id="field.controlId" data-testid="account-delete-password" type="password" autocomplete="current-password"
          :placeholder="t('profile.accountDeletion.passwordPlaceholder')" />
      </PFormField>
      <div class="profile-actions">
        <PButton :disabled="loading" @click="cancelConfirm">{{ t('common.cancel') }}</PButton>
        <PButton type="submit" variant="danger" :loading="loading">{{ loading ? t('common.processing') : t('profile.accountDeletion.confirm') }}</PButton>
      </div>
    </form>
  </PSettingsSection>
</template>

<script setup lang="ts">
import { PButton, PFormField, PInlineAlert, PInput, PSettingsSection } from '@/components/passion'
import { ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import { userAPI } from '@/api'
import { useAppStore } from '@/stores/app'
import { useAuthStore } from '@/stores/auth'
import { extractApiErrorMessage } from '@/utils/apiError'

const { t } = useI18n()
const router = useRouter()
const appStore = useAppStore()
const authStore = useAuthStore()

const confirming = ref(false)
const loading = ref(false)
const password = ref('')

function openConfirm(): void {
  password.value = ''
  confirming.value = true
}

function cancelConfirm(): void {
  if (loading.value) return
  password.value = ''
  confirming.value = false
}

async function submitDeletion(): Promise<void> {
  if (password.value.trim().length === 0) {
    appStore.showError(t('profile.accountDeletion.passwordRequired'))
    return
  }

  loading.value = true
  try {
    await userAPI.deleteOwnAccount(password.value)
    appStore.showSuccess(t('profile.accountDeletion.success'))
    await authStore.logout()
    await router.push('/login')
  } catch (error) {
    appStore.showError(extractApiErrorMessage(error, t('profile.accountDeletion.failed')))
  } finally {
    loading.value = false
  }
}
</script>
