<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { PFormField, PIcon, PIconButton, PInput } from '@/components/passion'

defineProps<{
  index: number
  disabled?: boolean
  fromLabel?: string
  toLabel?: string
  removeLabel?: string
  fromPlaceholder?: string
  toPlaceholder?: string
  fromError?: string
  toError?: string
  inputTestId?: string
}>()
const from = defineModel<string>('from', { required: true })
const to = defineModel<string>('to', { required: true })
defineEmits<{ remove: [] }>()
const { t } = useI18n()
</script>

<template>
  <div class="model-mapping-row" role="group" :aria-label="`${t('admin.accounts.modelMapping')} ${index + 1}`">
    <PFormField v-slot="field" :label="fromLabel || `${t('admin.accounts.requestModel')} ${index + 1}`" :error="fromError">
      <PInput :id="field.controlId" v-model="from" type="text" :disabled="disabled"
        :aria-invalid="field.invalid" :aria-describedby="field.describedBy" :data-testid="inputTestId"
        dir="auto" :spellcheck="false" autocapitalize="none"
        :placeholder="fromPlaceholder || t('admin.accounts.requestModel')" />
    </PFormField>
    <PIcon name="arrowRight" class="model-mapping-direction" />
    <PFormField v-slot="field" :label="toLabel || `${t('admin.accounts.actualModel')} ${index + 1}`" :error="toError">
      <PInput :id="field.controlId" v-model="to" type="text" :disabled="disabled"
        :aria-invalid="field.invalid" :aria-describedby="field.describedBy" :data-testid="inputTestId"
        dir="auto" :spellcheck="false" autocapitalize="none"
        :placeholder="toPlaceholder || t('admin.accounts.actualModel')" />
    </PFormField>
    <PIconButton icon="trash" class="model-mapping-remove" :disabled="disabled"
      :label="removeLabel || `${t('common.remove')} ${t('admin.accounts.modelMapping')} ${index + 1}`" @click="$emit('remove')" />
  </div>
</template>

<style scoped>
.model-mapping-row { display: grid; grid-template-columns: minmax(0, 1fr) 16px minmax(0, 1fr) 44px; align-items: start; gap: var(--p-space-8); min-width: 0; }
.model-mapping-row :deep(.p-field) { min-width: 0; }
.model-mapping-row :deep(.p-field > label) { font: var(--p-type-caption); color: var(--p-color-text-secondary); }
.model-mapping-row :deep(.p-input) { --p-height: var(--p-size-touch-target); }
.model-mapping-row :deep(input) { min-width: 0; font-family: var(--p-font-mono); }
.model-mapping-direction { margin-block-start: 38px; color: var(--p-color-text-secondary); }
.model-mapping-remove { width: 44px; height: 44px; margin-block-start: 24px; color: var(--p-color-text-secondary); }
.model-mapping-remove:hover { color: var(--p-color-danger); background: var(--p-color-hover); }
@media (max-width: 639px) {
  .model-mapping-row { grid-template-columns: minmax(0, 1fr) 44px; padding-block-end: var(--p-space-12); border-block-end: 1px solid var(--p-color-border-subtle); }
  .model-mapping-row > :nth-child(3) { grid-column: 1; }
  .model-mapping-direction { display: none; }
  .model-mapping-remove { grid-column: 2; grid-row: 1; }
}
</style>
