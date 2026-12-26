<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { PInlineAlert, PNumberInput, PSettingsSection, PSwitch } from '@/components/passion'
import './accountAdvancedFields.css'

const enabled = defineModel<boolean>('enabled', { required: true })
const maxTtl = defineModel<string | number>('maxTtl', { required: true })
const { t } = useI18n()
const ttl = computed({
  get: () => maxTtl.value === '' ? null : Number(maxTtl.value),
  set: (value: number | null) => { maxTtl.value = value ?? '' },
})
</script>

<template>
  <PSettingsSection class="account-settings-section" :title="t('admin.accounts.explicitCacheUpstream')" :description="t('admin.accounts.explicitCacheUpstreamHint')" data-testid="explicit-cache-upstream-section">
    <template #aside><PSwitch v-model="enabled" :label="t('admin.accounts.explicitCacheUpstream')" hide-label data-testid="explicit-cache-upstream-toggle" /></template>
    <template v-if="enabled">
      <PInlineAlert tone="neutral">{{ t('admin.accounts.explicitCacheUpstreamInfo') }}</PInlineAlert>
      <PNumberInput v-model="ttl" :label="t('admin.accounts.explicitCacheUpstreamMaxTTL')" :min="1" :step="1" :precision="0"
        :help="t('admin.accounts.explicitCacheUpstreamMaxTTLHint')" placeholder="86400" data-testid="explicit-cache-upstream-max-ttl" />
    </template>
  </PSettingsSection>
</template>
