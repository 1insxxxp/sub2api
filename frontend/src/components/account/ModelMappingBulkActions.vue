<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores/app'
import { PButton, PFormField, PInput } from '@/components/passion'
import {
  generateModelMappingsFromWhitelist,
  prependModelMappingPrefix,
  rebuildModelMappingSourcesFromTargets,
  type ModelMappingEntry
} from '@/composables/useModelWhitelist'

const props = defineProps<{ modelValue: ModelMappingEntry[]; allowedModels: string[] }>()
const emit = defineEmits<{ (e: 'update:modelValue', value: ModelMappingEntry[]): void }>()
const { t } = useI18n()
const appStore = useAppStore()
const prefix = ref('')
const removePrefix = ref('')
const removeSuffix = ref('')
const wildcardError = computed(() => prefix.value.includes('*') ? t('admin.accounts.wildcardOnlyAtEnd') : undefined)

const cleanupPreview = computed(() => {
  if (!removePrefix.value.trim() && !removeSuffix.value.trim()) {
    return { mappings: props.modelValue, changedCount: 0, collisionCount: 0 }
  }
  return rebuildModelMappingSourcesFromTargets(props.modelValue, prefix.value, removePrefix.value, removeSuffix.value)
})

const cleanupPreviewRows = computed(() => cleanupPreview.value.mappings.flatMap((mapping, index) => {
  const original = props.modelValue[index]
  return original && original.from !== mapping.from ? [{ index, from: mapping.from, before: original.from, after: mapping.from }] : []
}))

const hasInvalidWildcard = () => prefix.value.includes('*')

function generate() {
  if (!props.allowedModels.length) {
    appStore.showError(t('admin.accounts.modelMappingWhitelistEmpty'))
    return
  }
  if (!prefix.value.trim()) {
    appStore.showError(t('admin.accounts.modelMappingPrefixEmpty'))
    return
  }
  if (hasInvalidWildcard()) {
    appStore.showError(t('admin.accounts.wildcardOnlyAtEnd'))
    return
  }
  const result = generateModelMappingsFromWhitelist(props.allowedModels, prefix.value, props.modelValue)
  emit('update:modelValue', result)
  appStore.showInfo(t('admin.accounts.modelMappingsGenerated', { count: result.length - props.modelValue.length }))
}

function prepend() {
  if (!prefix.value.trim()) {
    appStore.showError(t('admin.accounts.modelMappingPrefixEmpty'))
    return
  }
  if (hasInvalidWildcard()) {
    appStore.showError(t('admin.accounts.wildcardOnlyAtEnd'))
    return
  }
  const result = prependModelMappingPrefix(props.modelValue, prefix.value)
  emit('update:modelValue', result)
  const changedCount = result.filter((mapping, index) => mapping.from !== props.modelValue[index]?.from).length
  appStore.showInfo(t('admin.accounts.modelMappingPrefixesApplied', { count: changedCount }))
}
function cleanup() {
  if (!prefix.value.trim()) {
    appStore.showError(t('admin.accounts.modelMappingCleanupPrefixEmpty'))
    return
  }
  if (!removePrefix.value.trim() && !removeSuffix.value.trim()) {
    appStore.showError(t('admin.accounts.modelMappingCleanupEmpty'))
    return
  }
  const result = rebuildModelMappingSourcesFromTargets(props.modelValue, prefix.value, removePrefix.value, removeSuffix.value)
  emit('update:modelValue', result.mappings)
  appStore.showInfo(t('admin.accounts.modelMappingCleanupApplied', { count: result.changedCount, collisions: result.collisionCount }))
}
</script>
<template>
  <section class="model-mapping-bulk-actions" :aria-label="t('admin.accounts.modelMapping')">
    <div class="model-mapping-fields">
      <PFormField :label="t('admin.accounts.modelMappingPrefix')" :help="t('admin.accounts.modelMappingBulkHint')" :error="wildcardError" v-slot="field">
        <PInput :id="field.controlId" v-model="prefix" data-testid="model-mapping-prefix" type="text"
          :placeholder="t('admin.accounts.modelMappingPrefixPlaceholder')" :aria-describedby="field.describedBy"
          :aria-invalid="field.invalid" />
      </PFormField>
      <PFormField :label="t('admin.accounts.modelMappingRemovePrefix')" v-slot="field">
        <PInput :id="field.controlId" v-model="removePrefix" data-testid="remove-upstream-prefix" type="text"
          :placeholder="t('admin.accounts.modelMappingRemovePrefix')" :aria-describedby="field.describedBy" />
      </PFormField>
      <PFormField :label="t('admin.accounts.modelMappingRemoveSuffix')" v-slot="field">
        <PInput :id="field.controlId" v-model="removeSuffix" data-testid="remove-upstream-suffix" type="text"
          :placeholder="t('admin.accounts.modelMappingRemoveSuffix')" :aria-describedby="field.describedBy" />
      </PFormField>
    </div>

    <p class="model-mapping-cleanup-help">{{ t('admin.accounts.modelMappingCleanupHint') }}</p>

    <div v-if="cleanupPreviewRows.length" data-testid="cleanup-preview" class="model-mapping-preview">
      <div role="status" aria-live="polite" class="model-mapping-preview-summary">
        {{ t('admin.accounts.modelMappingCleanupPreview', { count: cleanupPreview.changedCount, collisions: cleanupPreview.collisionCount }) }}
      </div>
      <ul class="model-mapping-preview-list">
        <li v-for="row in cleanupPreviewRows" :key="row.index">
          <code>{{ row.after }}</code>
          <span aria-hidden="true">←</span>
          <del>{{ row.before }}</del>
        </li>
      </ul>
    </div>

    <div class="model-mapping-actions">
      <PButton data-testid="cleanup-mapping-targets" :disabled="!prefix.trim() || (!removePrefix.trim() && !removeSuffix.trim())" @click="cleanup">
        {{ t('admin.accounts.modelMappingCleanup') }}
      </PButton>
      <PButton data-testid="generate-mappings" :disabled="!allowedModels.length || !prefix.trim() || hasInvalidWildcard()" @click="generate">
        {{ t('admin.accounts.generateMappingsFromWhitelist') }}
      </PButton>
      <PButton data-testid="prepend-prefix" :disabled="!prefix.trim() || hasInvalidWildcard()" @click="prepend">
        {{ t('admin.accounts.prependMappingPrefix') }}
      </PButton>
    </div>
  </section>
</template>

<style scoped>
.model-mapping-bulk-actions { display: grid; gap: var(--p-space-12); min-width: 0; margin-block-end: var(--p-space-16); color: var(--p-color-text); font: var(--p-type-body); }
.model-mapping-fields { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: var(--p-space-12); min-width: 0; }
.model-mapping-fields > :first-child { grid-column: 1 / -1; }
.model-mapping-fields :deep(input) { min-width: 0; font-family: var(--p-font-mono); }
.model-mapping-cleanup-help { margin: 0; color: var(--p-color-text-secondary); font: var(--p-type-caption); overflow-wrap: anywhere; }
.model-mapping-actions { display: flex; flex-wrap: wrap; gap: var(--p-space-8); align-items: center; }
.model-mapping-preview { display: grid; gap: var(--p-space-8); min-width: 0; max-height: 192px; overflow: auto; overscroll-behavior: contain; padding-block: var(--p-space-12); border-block: 1px solid var(--p-color-border-subtle); }
.model-mapping-preview-summary { color: var(--p-color-text-secondary); font: var(--p-type-caption); }
.model-mapping-preview-list { display: grid; gap: var(--p-space-4); min-width: 0; margin: 0; padding: 0; list-style: none; }
.model-mapping-preview-list li { display: flex; align-items: baseline; gap: var(--p-space-8); min-width: 0; line-height: 1.5; }
.model-mapping-preview-list code, .model-mapping-preview-list del { min-width: 0; overflow-wrap: anywhere; word-break: break-word; font-family: var(--p-font-mono); }
.model-mapping-preview-list code { color: var(--p-color-text); }
.model-mapping-preview-list del { color: var(--p-color-text-secondary); }
@media (max-width: 767px) {
  .model-mapping-fields { grid-template-columns: minmax(0, 1fr); }
  .model-mapping-actions :deep(.p-button) { flex: 1 1 100%; }
}
</style>
