<script lang="ts">
export interface ScheduledTestDraft {
  model_id: string
  cron_expression: string
  max_results: string
  enabled: boolean
  auto_recover: boolean
}
</script>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import type { SelectOption } from '@/components/common/Select.vue'
import { PButton, PCombobox, PFormField, PInput, PSwitch } from '@/components/passion'

const props = defineProps<{
  modelValue: ScheduledTestDraft
  modelOptions: SelectOption[]
  saving: boolean
  submitLabel: string
}>()
const emit = defineEmits<{
  'update:modelValue': [value: ScheduledTestDraft]
  submit: []
  cancel: []
}>()
const { t } = useI18n()
const query = ref('')
const options = computed(() => props.modelOptions.flatMap(option =>
  typeof option.value === 'string' || typeof option.value === 'number'
    ? [{ value: String(option.value), label: option.label, disabled: option.disabled }]
    : []
))
function update<K extends keyof ScheduledTestDraft>(key: K, value: ScheduledTestDraft[K]) {
  emit('update:modelValue', { ...props.modelValue, [key]: value })
}
</script>

<template>
  <form class="scheduled-plan-form p-fields" @submit.prevent="!saving && emit('submit')">
    <div class="scheduled-plan-fields">
      <PFormField v-slot="field" :label="t('admin.scheduledTests.model')" required>
        <PCombobox
          :id="field.controlId" v-model:query="query" :model-value="modelValue.model_id" aria-required="true"
          :options="options" :label="t('admin.scheduledTests.model')"
          :placeholder="t('admin.scheduledTests.model')" :search-placeholder="t('common.search')"
          :loading-label="t('common.loading')" :empty-label="t('common.noOptionsFound')"
          :disabled="saving" @update:model-value="update('model_id', String($event ?? ''))"
        />
      </PFormField>
      <PFormField v-slot="field" :label="t('admin.scheduledTests.cronExpression')" :help="t('admin.scheduledTests.cronHelp')" required>
        <PInput :id="field.controlId" :aria-describedby="field.describedBy" :model-value="modelValue.cron_expression" :disabled="saving"
          required placeholder="*/30 * * * *" autocomplete="off" spellcheck="false"
          @update:model-value="update('cron_expression', $event)" />
        <details class="scheduled-plan-help">
          <summary>{{ t('admin.scheduledTests.cronTooltipTitle') }}</summary>
          <p v-for="key in ['cronTooltipMeaning', 'cronTooltipExampleEvery30Min', 'cronTooltipExampleHourly', 'cronTooltipExampleDaily', 'cronTooltipExampleWeekly', 'cronTooltipRange']" :key="key">{{ t(`admin.scheduledTests.${key}`) }}</p>
        </details>
      </PFormField>
      <PFormField v-slot="field" :label="t('admin.scheduledTests.maxResults')">
        <PInput :id="field.controlId" :model-value="modelValue.max_results" :disabled="saving"
          type="number" placeholder="100" @update:model-value="update('max_results', String($event))" />
        <details class="scheduled-plan-help">
          <summary>{{ t('admin.scheduledTests.maxResultsTooltipTitle') }}</summary>
          <p v-for="key in ['maxResultsTooltipMeaning', 'maxResultsTooltipBody', 'maxResultsTooltipExample', 'maxResultsTooltipRange']" :key="key">{{ t(`admin.scheduledTests.${key}`) }}</p>
        </details>
      </PFormField>
      <div class="scheduled-plan-switches">
        <PSwitch :model-value="modelValue.enabled" :label="t('admin.scheduledTests.enabled')" :disabled="saving" @update:model-value="update('enabled', $event)" />
        <PSwitch :model-value="modelValue.auto_recover" :label="t('admin.scheduledTests.autoRecover')" :disabled="saving" @update:model-value="update('auto_recover', $event)" />
        <p>{{ t('admin.scheduledTests.autoRecoverHelp') }}</p>
      </div>
    </div>
    <div class="scheduled-plan-form-actions">
      <PButton variant="secondary" :disabled="saving" @click="emit('cancel')">{{ t('common.cancel') }}</PButton>
      <PButton type="submit" variant="primary" :loading="saving" :disabled="saving || !modelValue.model_id || !modelValue.cron_expression">{{ submitLabel }}</PButton>
    </div>
  </form>
</template>

<style scoped>
.scheduled-plan-fields { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: var(--p-space-16); }
.scheduled-plan-help { font: var(--p-type-caption); color: var(--p-color-text-secondary); }
.scheduled-plan-help summary { cursor: pointer; padding-block: var(--p-space-8); color: var(--p-color-text); }
.scheduled-plan-help p { margin-block: 0 var(--p-space-8); overflow-wrap: anywhere; }
.scheduled-plan-switches { display: grid; align-content: start; justify-items: start; gap: var(--p-space-12); padding-block: var(--p-space-4); }
.scheduled-plan-switches p { margin: 0; font: var(--p-type-caption); color: var(--p-color-text-secondary); }
.scheduled-plan-form-actions { display: flex; justify-content: flex-end; gap: var(--p-space-8); flex-wrap: wrap; }
@media (max-width: 639px) {
  .scheduled-plan-fields { grid-template-columns: minmax(0, 1fr); }
  .scheduled-plan-help summary { display: flex; align-items: center; min-block-size: var(--p-size-touch-target); }
  .scheduled-plan-form-actions > .p-button { flex: 1; }
}
</style>
