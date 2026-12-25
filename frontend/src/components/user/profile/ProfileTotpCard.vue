<template>
  <PSettingsSection layout="panel" :title="t('profile.totp.title')" :description="t('profile.totp.description')">
    <PSpinner v-if="loading" :label="t('common.loading')" />
    <PErrorState v-else-if="failed" :title="t('common.error')" :message="t('profile.totp.loadFailed')"
      retryable :retry-label="t('common.retry')" @retry="loadStatus" />
    <PInlineAlert v-else-if="status && !status.feature_enabled" tone="neutral" :title="t('profile.totp.featureDisabled')">
      {{ t('profile.totp.featureDisabledHint') }}
    </PInlineAlert>
    <div v-else class="profile-row">
      <div class="profile-form">
        <PStatusBadge :tone="status?.enabled ? 'success' : 'neutral'" :label="status?.enabled ? t('profile.totp.enabled') : t('profile.totp.notEnabled')" />
        <p v-if="status?.enabled && status.enabled_at" class="profile-muted">{{ t('profile.totp.enabledAt') }} {{ formatDate(status.enabled_at) }}</p>
        <p v-if="!status?.enabled" class="profile-muted">{{ t('profile.totp.notEnabledHint') }}</p>
      </div>
      <PButton v-if="status?.enabled" @click="showDisableDialog = true">{{ t('profile.totp.disable') }}</PButton>
      <PButton v-else variant="primary" @click="showSetupModal = true">{{ t('profile.totp.enable') }}</PButton>
    </div>
    <TotpSetupModal v-if="showSetupModal" @close="showSetupModal = false" @success="handleSetupSuccess" />
    <TotpDisableDialog v-if="showDisableDialog" @close="showDisableDialog = false" @success="handleDisableSuccess" />
  </PSettingsSection>
</template>

<script setup lang="ts">
import { PButton, PErrorState, PInlineAlert, PSettingsSection, PSpinner, PStatusBadge } from '@/components/passion'
import { ref, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { totpAPI } from '@/api'
import type { TotpStatus } from '@/types'
import TotpSetupModal from './TotpSetupModal.vue'
import TotpDisableDialog from './TotpDisableDialog.vue'

const { t } = useI18n()

const loading = ref(true)
const failed = ref(false)
const status = ref<TotpStatus | null>(null)
const showSetupModal = ref(false)
const showDisableDialog = ref(false)

const loadStatus = async () => {
  loading.value = true
  failed.value = false
  try {
    status.value = await totpAPI.getStatus()
  } catch (error) {
    failed.value = true
    console.error('Failed to load TOTP status:', error)
  } finally {
    loading.value = false
  }
}

const handleSetupSuccess = () => {
  showSetupModal.value = false
  loadStatus()
}

const handleDisableSuccess = () => {
  showDisableDialog.value = false
  loadStatus()
}

const formatDate = (timestamp: number) => {
  // Backend returns Unix timestamp in seconds, convert to milliseconds
  const date = new Date(timestamp * 1000)
  return date.toLocaleDateString(undefined, {
    year: 'numeric',
    month: 'long',
    day: 'numeric',
    hour: '2-digit',
    minute: '2-digit'
  })
}

onMounted(() => {
  loadStatus()
})
</script>
