<template>
  <PDialog
    v-if="log"
    v-bind="appearance"
    class="passion-ui usage-claim"
    data-testid="empty-response-claim-panel"
    :open="show"
    :title="t('usage.emptyResponse.title')"
    :close-label="t('common.close')"
    :dismissible="!submitting"
    close-on-backdrop
    @close="emit('close')"
  >
    <div class="claim-summary">
      <div>
        <span>{{ t('usage.emptyResponse.model') }}</span>
        <strong>{{ log.model }}</strong>
        <time :datetime="log.created_at">{{ formatDate(log.created_at) }}</time>
      </div>
      <span>{{ log.compensation_eligibility === 'manual_review' ? t('usage.emptyResponse.manualReview') : t('usage.emptyResponse.autoReview') }}</span>
    </div>
    <dl>
      <div>
        <dt>{{ t('usage.emptyResponse.outputTokens') }}</dt>
        <dd>{{ (log.output_tokens ?? 0).toLocaleString() }}</dd>
      </div>
      <div>
        <dt>{{ t('usage.emptyResponse.originalCharge') }}</dt>
        <dd>{{ '$' + log.actual_cost.toFixed(6) }}</dd>
      </div>
      <div>
        <dt>{{ t('usage.emptyResponse.expectedRefund') }}</dt>
        <dd data-testid="compensation-estimated-refund">{{ Number.isFinite(log.compensation_estimated_refund) ? '$' + log.compensation_estimated_refund!.toFixed(6) : '—' }}</dd>
      </div>
    </dl>
    <p>{{ t('usage.emptyResponse.rules') }}</p>
    <EmptyResponseCompensationRules />
    <label>
      {{ t('usage.emptyResponse.reason') }}
      <PTextarea v-model="reason" :maxlength="255" :rows="3" :disabled="submitting" :placeholder="t('usage.emptyResponse.reasonPlaceholder')" />
      <span>{{ reason.length }}/255</span>
    </label>
    <template #footer>
      <PButton :disabled="submitting" @click="emit('close')">{{ t('common.cancel') }}</PButton>
      <PButton data-testid="submit-empty-response-claim" variant="primary" :disabled="!canSubmit" :loading="submitting" @click="submitClaim">
        {{ submitting ? t('usage.emptyResponse.submitting') : t('usage.emptyResponse.submit') }}
      </PButton>
    </template>
  </PDialog>
</template>

<script setup lang="ts">
import { PButton, PDialog, PTextarea } from '@/components/passion'
import { usePassionAppearance } from '@/composables/usePassionAppearance'
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import type { UsageLog } from '@/types'
import EmptyResponseCompensationRules from './EmptyResponseCompensationRules.vue'

const props = defineProps<{ show: boolean; log: UsageLog | null; submitting: boolean }>()
const emit = defineEmits<{ close: []; submit: [reason: string] }>()
const { t } = useI18n()
const appearance = usePassionAppearance()
const reason = ref('')
const canSubmit = computed(() => {
  const log = props.log
  return !!log?.compensation_eligible
    && Number.isFinite(log.compensation_estimated_refund) && log.compensation_estimated_refund! > 0
})
const submitClaim = () => {
  if (canSubmit.value && !props.submitting) emit('submit', reason.value.trim())
}

watch(() => [props.show, props.log?.id] as const, ([show]) => {
  if (show) reason.value = ''
})

const formatDate = (value: string) => new Date(value).toLocaleString()
</script>

<style scoped>
.claim-summary, dl > div { display: flex; align-items: baseline; justify-content: space-between; gap: 12px; }
.claim-summary > div, label { display: grid; gap: 4px; min-width: 0; }
.claim-summary > span { flex-shrink: 0; }
.claim-summary span, time, dt, label span { font: var(--p-type-caption); color: var(--p-color-text-secondary); }
strong, dd { overflow-wrap: anywhere; font-variant-numeric: tabular-nums; }
dl { display: grid; gap: 8px; margin-block: 16px; padding-block: 12px; border-block: 1px solid var(--p-color-border-subtle); }
dd { text-align: end; font-weight: 600; }
dl > div:last-child dd { color: var(--p-color-brand); }
p { margin-block-end: 8px; }
label { margin-block-start: 16px; font: var(--p-type-label); }
label span { text-align: end; }
</style>
