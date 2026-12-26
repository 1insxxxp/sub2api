<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { PButton, PFormField, PInput } from '@/components/passion'

withDefaults(defineProps<{ presets?: boolean; inputTestId?: string }>(), {
  presets: false,
  inputTestId: 'ollama-monthly-credit-usd',
})
const credit = defineModel<string>({ required: true })
const { t } = useI18n()
</script>

<template>
  <div class="ollama-credit-field">
    <PFormField v-slot="field" :label="t('admin.accounts.ollamaCloud.accountMode.monthlyCreditUsd')">
      <PInput :id="field.controlId" :model-value="credit" type="number" min="0" step="any"
        :placeholder="t('admin.accounts.ollamaCloud.accountMode.monthlyCreditUsdPlaceholder')"
        :data-testid="inputTestId" @update:model-value="credit = String($event)" />
    </PFormField>
    <div v-if="presets" class="ollama-credit-presets">
      <PButton v-for="amount in [60, 300]" :key="amount" type="button" variant="secondary" size="compact"
        :data-testid="`ollama-credit-preset-${amount}`" @click="credit = String(amount)">{{ amount }}</PButton>
    </div>
  </div>
</template>

<style scoped>
.ollama-credit-field { display: grid; min-width: 0; gap: var(--p-space-8); }
.ollama-credit-presets { display: flex; flex-wrap: wrap; gap: var(--p-space-8); }
input { font-variant-numeric: tabular-nums; }
</style>
