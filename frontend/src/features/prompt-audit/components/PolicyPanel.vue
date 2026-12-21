<template>
  <section aria-labelledby="prompt-policy-title" class="audit-section">
    <div class="audit-heading">
      <div>
        <h2 id="prompt-policy-title">{{ t('admin.promptAudit.policy.title') }}</h2>
        <p>{{ t('admin.promptAudit.policy.description') }}</p>
      </div>
      <PSegmentedControl :model-value="draft.all_groups ? 'all' : 'selected'" :label="t('admin.promptAudit.policy.scope')"
        :options="[{ value: 'all', label: t('admin.promptAudit.policy.allGroups') }, { value: 'selected', label: t('admin.promptAudit.policy.selectedGroups') }]"
        @update:model-value="patch($event === 'all' ? { all_groups: true, group_ids: [] } : { all_groups: false })" />
    </div>
    <div class="policy-columns">
      <div class="policy-controls">
        <template v-if="!draft.all_groups">
          <PSearchInput v-model="groupSearch" :label="t('admin.promptAudit.policy.searchGroups')"
            :placeholder="t('admin.promptAudit.policy.searchGroups')" :clear-label="t('common.clear')" />
          <div class="policy-groups">
            <div v-for="group in filteredGroups" :key="group.id" class="policy-group">
              <PCheckbox :model-value="draft.group_ids.includes(group.id)" :label="group.name" @update:model-value="toggleGroup(group.id)" />
              <small>{{ group.platform }} · {{ group.status }}</small>
            </div>
            <p v-if="!filteredGroups.length">{{ t('admin.promptAudit.policy.noGroups') }}</p>
          </div>
          <PInlineAlert v-if="missingGroupIds.length" tone="warning">{{ t('admin.promptAudit.policy.missingGroups') }}: {{ missingGroupIds.join(', ') }}</PInlineAlert>
          <small>{{ t('admin.promptAudit.policy.selectedCount', { count: draft.group_ids.length }) }}</small>
        </template>
        <fieldset>
          <legend>{{ t('admin.promptAudit.policy.scanners') }}</legend>
          <div class="policy-scanners">
            <PCheckbox v-for="scanner in SCANNER_CATALOG" :key="scanner.id" :model-value="draft.scanners.includes(scanner.id)"
              :label="scannerLabel(scanner.id)" :aria-label="scannerLabel(scanner.id)" @update:model-value="toggleScanner(scanner.id)" />
          </div>
        </fieldset>
      </div>
      <div class="policy-controls">
        <PFormField v-for="field in limits" :key="field.key" v-slot="{ controlId }" :label="t('admin.promptAudit.policy.' + field.label)">
          <PInput :id="controlId" type="number" min="1" :max="field.max" :aria-label="t('admin.promptAudit.policy.' + field.label)"
            :model-value="String(draft[field.key])" @update:model-value="patch({ [field.key]: Number($event) })" />
        </PFormField>
        <div>
          <h3>{{ t('admin.promptAudit.policy.strategy') }}</h3>
          <small>priority · {{ t('admin.promptAudit.policy.strategyHint') }}</small>
        </div>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import { PCheckbox, PFormField, PInlineAlert, PInput, PSearchInput, PSegmentedControl } from '@/components/passion'
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import type { PromptAuditDraft, PromptAuditGroup } from '../types'
import { cloneData, SCANNER_CATALOG } from '../viewModel'

const props = defineProps<{ draft: PromptAuditDraft; groups: PromptAuditGroup[] }>()
const emit = defineEmits<{ (event: 'update:draft', value: PromptAuditDraft): void }>()
const { t } = useI18n()
const groupSearch = ref('')
const limits = [
  { key: 'worker_count', label: 'workerCount', max: 32 },
  { key: 'queue_capacity', label: 'queueCapacity', max: 100000 },
] as const

const filteredGroups = computed(() => {
  const query = groupSearch.value.trim().toLowerCase()
  if (!query) return props.groups
  return props.groups.filter((group) => `${group.name} ${group.id} ${group.platform}`.toLowerCase().includes(query))
})
const knownGroupIds = computed(() => new Set(props.groups.map((group) => group.id)))
const missingGroupIds = computed(() => props.draft.group_ids.filter((id) => !knownGroupIds.value.has(id)))

function patch(value: Partial<PromptAuditDraft>) {
  emit('update:draft', { ...cloneData(props.draft), ...value })
}
function toggleGroup(id: number) {
  const selected = new Set(props.draft.group_ids)
  if (selected.has(id)) selected.delete(id)
  else selected.add(id)
  patch({ group_ids: [...selected].sort((a, b) => a - b) })
}
function toggleScanner(id: string) {
  const selected = new Set(props.draft.scanners)
  if (selected.has(id)) selected.delete(id)
  else selected.add(id)
  patch({ scanners: SCANNER_CATALOG.map((item) => item.id).filter((item) => selected.has(item)) })
}
function scannerLabel(id: string): string {
  return t(`admin.promptAudit.scanners.${id}`)
}
</script>

<style scoped>
.policy-columns { display: grid; grid-template-columns: minmax(0, 2fr) minmax(0, 1fr); gap: var(--p-space-24); }
.policy-controls { display: grid; align-content: start; gap: var(--p-space-12); min-width: 0; }
.policy-groups { max-height: 13rem; overflow-y: auto; padding-inline: var(--p-space-8); background: var(--p-color-surface); border: 1px solid var(--p-color-border-subtle); border-radius: var(--p-radius-control); }
.policy-group { display: flex; gap: var(--p-space-8); align-items: center; justify-content: space-between; }
.policy-group + .policy-group { border-top: 1px solid var(--p-color-border-subtle); }
.policy-scanners { display: grid; grid-template-columns: repeat(auto-fit, minmax(min(100%, 15rem), 1fr)); gap: var(--p-space-8); }
.policy-scanners :deep(.p-check) { justify-content: start; }
small { color: var(--p-color-text-secondary); font: var(--p-type-caption); }
legend, h3 { font: var(--p-type-label); }
legend { margin-bottom: var(--p-space-8); }
@container (max-width: 760px) { .policy-columns { grid-template-columns: minmax(0, 1fr); } }
</style>
