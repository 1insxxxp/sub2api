<script setup lang="ts">
import { useId } from 'vue'
import { useI18n } from 'vue-i18n'
import { PButton, PFormField, PInput } from '@/components/passion'

defineProps<{ timezone: string }>()
const value = defineModel<string>({ required: true })
const emit = defineEmits<{ preset: [months: 1 | 12] }>()
const { t } = useI18n()
const id = `account-expiry-${useId()}`
</script>

<template>
  <div class="account-expiry-fields" data-testid="account-expiry-fields">
    <PFormField v-slot="field" :id="id" :label="t('admin.accounts.expiresAt')"
      :help="`${t('admin.accounts.expiresAtHint')} ${t('admin.accounts.expiresAtTimezoneHint', { timezone })}`">
      <PInput :id="field.controlId" v-model="value" type="datetime-local" :aria-describedby="field.describedBy"
        data-testid="account-expiry-input" />
    </PFormField>
    <div class="account-expiry-actions">
      <PButton type="button" variant="secondary" size="compact" data-testid="account-expiry-month" @click="emit('preset', 1)">
        {{ t('payment.oneMonth') }}
      </PButton>
      <PButton type="button" variant="secondary" size="compact" data-testid="account-expiry-year" @click="emit('preset', 12)">
        {{ t('payment.oneYear') }}
      </PButton>
    </div>
  </div>
</template>

<style scoped>
.account-expiry-fields { display: grid; min-width: 0; gap: var(--p-space-12); border-block-start: 1px solid var(--p-color-border-subtle); padding-block-start: var(--p-space-20); }
.account-expiry-actions { display: flex; flex-wrap: wrap; align-items: center; gap: var(--p-space-8); }
</style>
