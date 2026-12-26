<script setup lang="ts">
import { useId } from 'vue'
import { useI18n } from 'vue-i18n'
import { PFormField, PInput } from '@/components/passion'

type NumberDraft = number | ''
const props = withDefaults(defineProps<{ mode?: 'create' | 'edit'; rateManaged?: boolean }>(), { mode: 'create', rateManaged: false })
const concurrency = defineModel<NumberDraft>('concurrency', { required: true })
const loadFactor = defineModel<number | null>('loadFactor', { required: true })
const priority = defineModel<NumberDraft>('priority', { required: true })
const rateMultiplier = defineModel<NumberDraft>('rateMultiplier', { required: true })
const minInputTokens = defineModel<NumberDraft>('minInputTokens', { default: 0 })
const maxInputTokens = defineModel<NumberDraft>('maxInputTokens', { default: 0 })
const emit = defineEmits<{ 'normalize-concurrency': [] }>()
const { t } = useI18n()
const id = `account-scheduling-${useId()}`
function numberDraft(value: string | number): NumberDraft {
  const number = parseFloat(String(value))
  return Number.isNaN(number) ? '' : number
}
function updateConcurrency(value: string | number) {
  concurrency.value = props.mode === 'create' ? Math.max(1, Number(value) || 1) : numberDraft(value)
}
function updateLoadFactor(value: string | number) {
  const number = Number(value)
  loadFactor.value = number && number >= 1 ? number : null
}
// Normalization must also refresh the native draft when its parent value stays unchanged.
function normalizeConcurrencyInput(event: Event) {
  if (props.mode !== 'create') return
  const input = event.target as HTMLInputElement
  input.value = String(Math.max(1, Number(input.value) || 1))
}
function normalizeLoadFactorInput(event: Event) {
  const input = event.target as HTMLInputElement
  if (!(Number(input.value) >= 1)) input.value = ''
}
</script>

<template>
  <div class="account-scheduling-fields" data-testid="account-scheduling-fields">
    <PFormField v-slot="field" :id="`${id}-concurrency`" :label="t('admin.accounts.concurrency')">
      <PInput :id="field.controlId" :model-value="String(concurrency)" type="number" min="1" @update:model-value="updateConcurrency"
        data-testid="account-concurrency" @input="normalizeConcurrencyInput" @blur="mode === 'edit' && emit('normalize-concurrency')" />
    </PFormField>
    <PFormField v-slot="field" :id="`${id}-load`" :label="t('admin.accounts.loadFactor')" :help="t('admin.accounts.loadFactorHint')">
      <PInput :id="field.controlId" :model-value="loadFactor === null ? '' : String(loadFactor)" type="number" min="1"
        :placeholder="String(concurrency || 1)" :aria-describedby="field.describedBy" data-testid="account-load-factor"
        @update:model-value="updateLoadFactor" @input="normalizeLoadFactorInput" />
    </PFormField>
    <PFormField v-slot="field" :id="`${id}-priority`" :label="t('admin.accounts.priority')" :help="t('admin.accounts.priorityHint')">
      <PInput :id="field.controlId" :model-value="String(priority)" type="number" min="1" :aria-describedby="field.describedBy"
        @update:model-value="priority = numberDraft($event)"
        data-testid="account-priority" data-tour="account-form-priority" />
    </PFormField>
    <div class="account-scheduling-rate">
      <PFormField v-slot="field" :id="`${id}-rate`" :label="t('admin.accounts.billingRateMultiplier')"
        :help="t(rateManaged ? 'admin.accounts.upstreamBilling.syncRateManagedHint' : 'admin.accounts.billingRateMultiplierHint')">
        <PInput :id="field.controlId" :model-value="String(rateMultiplier)" type="number" min="0" step="0.001"
          @update:model-value="rateMultiplier = numberDraft($event)"
          :disabled="rateManaged" :aria-describedby="field.describedBy" data-testid="account-rate-multiplier" />
      </PFormField>
    </div>
    <template v-if="mode === 'edit'">
      <PFormField v-slot="field" class="account-scheduling-token" :id="`${id}-min-input`" :label="t('admin.accounts.minInputTokens')" :help="t('admin.accounts.minInputTokensHint')">
        <PInput :id="field.controlId" :model-value="String(minInputTokens)" type="number" min="0" max="10000000" step="1"
          @update:model-value="minInputTokens = numberDraft($event)"
          :aria-describedby="field.describedBy" data-testid="account-min-input" />
      </PFormField>
      <PFormField v-slot="field" class="account-scheduling-token" :id="`${id}-max-input`" :label="t('admin.accounts.maxInputTokens')" :help="t('admin.accounts.maxInputTokensHint')">
        <PInput :id="field.controlId" :model-value="String(maxInputTokens)" type="number" min="0" max="10000000" step="1"
          @update:model-value="maxInputTokens = numberDraft($event)"
          :aria-describedby="field.describedBy" data-testid="account-max-input" />
      </PFormField>
    </template>
    <div v-if="$slots['rate-action']" class="account-scheduling-rate-action"><slot name="rate-action" /></div>
  </div>
</template>

<style scoped>
.account-scheduling-fields { display: grid; min-width: 0; grid-template-columns: minmax(0, 1fr); align-items: start; gap: var(--p-space-16); }
.account-scheduling-rate { display: grid; min-width: 0; gap: var(--p-space-12); }
.account-scheduling-rate-action { min-width: 0; grid-column: 1 / -1; }
.account-scheduling-fields input { font-variant-numeric: tabular-nums; }
@media (min-width: 640px) { .account-scheduling-fields { grid-template-columns: repeat(2, minmax(0, 1fr)); } }
@media (min-width: 1024px) {
  .account-scheduling-fields { grid-template-columns: repeat(4, minmax(0, 1fr)); }
  .account-scheduling-token { grid-column: span 2; }
}
</style>
