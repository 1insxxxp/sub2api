<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { PFormField, PInlineAlert, PInput, PNumberInput, PSettingsSection, PSwitch } from '@/components/passion'
import './accountAdvancedFields.css'

defineProps<{ defaultRetryCount: number; maxRetryCount: number; defaultStatusCodes: number[] }>()
const enabled = defineModel<boolean>('enabled', { required: true })
const retryCount = defineModel<number | null>('retryCount', { required: true })
const statusCodes = defineModel<string>('statusCodes', { required: true })
const { t } = useI18n()
</script>

<template>
  <PSettingsSection class="account-settings-section" :title="t('admin.accounts.poolMode')" :description="t('admin.accounts.poolModeHint')" data-testid="pool-mode-section">
    <template #aside><PSwitch v-model="enabled" :label="t('admin.accounts.poolMode')" hide-label data-testid="pool-mode-toggle" /></template>
    <template v-if="enabled">
      <PInlineAlert tone="neutral">{{ t('admin.accounts.poolModeInfo') }}</PInlineAlert>
      <div class="account-settings-fields">
        <PNumberInput v-model="retryCount" :label="t('admin.accounts.poolModeRetryCount')" :min="0" :max="maxRetryCount" :step="1" :precision="0"
          :help="t('admin.accounts.poolModeRetryCountHint', { default: defaultRetryCount, max: maxRetryCount })" data-testid="pool-mode-retry-count" />
        <PFormField v-slot="field" :label="t('admin.accounts.poolModeRetryStatusCodes')" :help="t('admin.accounts.poolModeRetryStatusCodesHint', { default: defaultStatusCodes.join(', ') })">
          <PInput :id="field.controlId" v-model="statusCodes" :aria-describedby="field.describedBy" :placeholder="defaultStatusCodes.join(', ')" data-testid="pool-mode-retry-status-codes" />
        </PFormField>
      </div>
    </template>
  </PSettingsSection>
</template>
