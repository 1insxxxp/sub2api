<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { PFormField, PInput, PSelect } from '@/components/passion'
import type { PromptEventFilters } from '../types'

const props = defineProps<{ fields: readonly (keyof PromptEventFilters)[]; filters: PromptEventFilters }>()
const emit = defineEmits<{ change: [patch: Partial<PromptEventFilters>] }>()
const { t } = useI18n()
const names = {
  decision: 'decision', risk_level: 'risk', endpoint: 'endpoint', group_id: 'groupId', user_id: 'userId',
  api_key_id: 'apiKeyId', request_id: 'requestId', prompt_hash: 'promptHash', keyword: 'keyword', start_at: 'startAt', end_at: 'endAt',
} satisfies Record<keyof PromptEventFilters, string>
function choices(section: string, values: string[]) {
  return [{ value: '', label: t('common.all') }, ...values.map(value => ({ value, label: t(`admin.promptAudit.${section}.${value}`) }))]
}
const decisions = computed(() => choices('decisions', ['pass', 'flag', 'critical']))
const risks = computed(() => choices('riskLevels', ['low', 'medium', 'high', 'critical']))
const controls = computed(() => props.fields.map(key => ({
  key, label: t(`admin.promptAudit.events.${names[key]}`),
  options: key === 'decision' ? decisions.value : key === 'risk_level' ? risks.value : null,
  type: key.endsWith('_at') ? 'datetime-local' : ['user_id', 'group_id', 'api_key_id'].includes(key) ? 'number' : 'text',
})))
</script>

<template>
  <PFormField v-for="field in controls" :key="field.key" v-slot="{ controlId }" :label="field.label">
    <PSelect v-if="field.options" :id="controlId" :model-value="filters[field.key]" :label="field.label" :options="field.options"
      :data-test="'filter-' + field.key" @update:model-value="emit('change', { [field.key]: $event ?? '' })" />
    <PInput v-else :id="controlId" :model-value="filters[field.key]" :aria-label="field.label" :type="field.type"
      @update:model-value="emit('change', { [field.key]: String($event) })" />
  </PFormField>
</template>
