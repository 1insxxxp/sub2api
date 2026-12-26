<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { PFormField, PNumberInput, PSelect, PSwitch } from '@/components/passion'
import { QUOTA_THRESHOLD_TYPE_FIXED, QUOTA_THRESHOLD_TYPE_PERCENTAGE, type QuotaThresholdType } from '@/constants/account'

const props = defineProps<{
  enabled: boolean | null
  threshold: number | null
  thresholdType: QuotaThresholdType | null
  label?: string
}>()

const { t } = useI18n()
const switchLabel = computed(() => props.label || t('admin.accounts.quotaNotify.enabled'))
const unitOptions = [
  { value: QUOTA_THRESHOLD_TYPE_FIXED, label: '$' },
  { value: QUOTA_THRESHOLD_TYPE_PERCENTAGE, label: '%' },
]
const emit = defineEmits<{
  'update:enabled': [value: boolean | null]
  'update:threshold': [value: number | null]
  'update:thresholdType': [value: QuotaThresholdType | null]
}>()
</script>

<template>
  <div class="account-quota-notification">
    <PSwitch :model-value="!!enabled" :label="switchLabel" @update:model-value="emit('update:enabled', $event)" />
    <div v-if="enabled" class="account-quota-threshold">
      <PNumberInput :model-value="threshold" :label="t('admin.accounts.quotaNotify.alert')"
        :aria-label="`${switchLabel} ${t('admin.accounts.quotaNotify.alert')}`" :min="0"
        :max="thresholdType === QUOTA_THRESHOLD_TYPE_PERCENTAGE ? 100 : undefined"
        :step="thresholdType === QUOTA_THRESHOLD_TYPE_PERCENTAGE ? 1 : 0.01"
        @update:model-value="emit('update:threshold', $event || null)" />
      <PFormField v-slot="field" :label="t('admin.accounts.quotaNotify.unit')">
        <PSelect :id="field.controlId" :model-value="thresholdType || QUOTA_THRESHOLD_TYPE_FIXED"
          :label="`${switchLabel} ${t('admin.accounts.quotaNotify.unit')}`" :options="unitOptions"
          @update:model-value="emit('update:thresholdType', $event)" />
      </PFormField>
    </div>
  </div>
</template>

<style scoped>
.account-quota-notification { display: grid; min-width: 0; gap: var(--p-space-12); }
.account-quota-notification > .p-switch { justify-self: start; }
.account-quota-threshold { display: grid; min-width: 0; grid-template-columns: minmax(0, 1fr) minmax(5rem, 6rem); align-items: start; gap: var(--p-space-12); }
</style>
