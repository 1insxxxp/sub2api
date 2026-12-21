<template>
  <PDialog :open="show" :title="t('admin.promptAudit.events.filterDeleteDialogTitle')" width="wide" :close-label="t('common.close')" @close="$emit('close')">
    <div class="delete-options">
      <p>{{ t('admin.promptAudit.events.filterDeleteDialogDesc') }}</p>
      <fieldset>
        <legend>{{ t('admin.promptAudit.events.filterTimeRange') }}</legend>
        <PSegmentedControl v-model="preset" :label="t('admin.promptAudit.events.filterTimeRange')" :options="presets" @update:model-value="criteriaChanged" />
        <p>{{ t('admin.promptAudit.events.filterTimeRangeHint') }}</p>
      </fieldset>
      <div v-if="preset === 'custom'" class="delete-grid" data-test="custom-range">
        <AuditFilterFields :fields="['start_at', 'end_at']" :filters="local" @change="updateFilter" />
        <span v-if="!canPreview" class="p-danger">{{ t('admin.promptAudit.events.customRangeInvalid') }}</span>
      </div>
      <div class="delete-grid">
        <AuditFilterFields :fields="['decision', 'risk_level']" :filters="local" @change="updateFilter" />
      </div>
      <details data-test="more-conditions">
        <summary>{{ t('admin.promptAudit.events.moreConditions') }}</summary>
        <div class="delete-grid">
          <AuditFilterFields :fields="['endpoint', 'keyword', 'group_id', 'user_id', 'api_key_id', 'request_id', 'prompt_hash']" :filters="local" @change="updateFilter" />
        </div>
      </details>
      <PInlineAlert v-if="preview" tone="warning" data-test="delete-preview-result" :title="t('admin.promptAudit.events.filterDeleteCount', { count: preview.matched_count })">
        <dl>
          <dt>{{ t('admin.promptAudit.events.snapshotMax') }}</dt><dd>{{ preview.snapshot_max_id }}</dd>
          <dt>Filter SHA-256</dt><dd>{{ preview.filter_hash }}</dd>
          <dt>{{ t('admin.promptAudit.events.expiresAt') }}</dt><dd>{{ formatDate(preview.expires_at) }}</dd>
        </dl>
        {{ t('admin.promptAudit.events.filterDeleteWarning') }}
      </PInlineAlert>
      <p v-else data-test="delete-preview-empty">{{ t('admin.promptAudit.events.filterDeleteNeedPreview') }}</p>
      <p v-if="confirmDisabledReason" role="status" data-test="confirm-disabled-reason">{{ t(confirmDisabledReason) }}</p>
    </div>
    <template #footer>
      <PButton @click="$emit('close')">{{ t('common.cancel') }}</PButton>
      <PButton :disabled="!canPreview || deleting" :loading="previewing" data-test="run-delete-preview" @click="requestPreview">
        {{ previewing ? t('admin.promptAudit.events.filterDeletePreviewing') : t('admin.promptAudit.events.filterDeletePreviewAction') }}
      </PButton>
      <PButton variant="danger" :disabled="confirmDisabled" :loading="deleting" :title="confirmDisabledReason ? t(confirmDisabledReason) : undefined"
        data-test="confirm-filter-delete" @click="requestConfirm">
        {{ deleting ? t('common.submitting') : t('admin.promptAudit.events.confirmFilterDelete') }}
      </PButton>
    </template>
  </PDialog>
</template>

<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { PButton, PDialog, PInlineAlert, PSegmentedControl } from '@/components/passion'
import AuditFilterFields from './AuditFilterFields.vue'
import type { PromptDeletePreview, PromptEventFilters } from '../types'
import {
  DELETE_RANGE_PRESETS,
  cloneData,
  emptyEventFilters,
  hasExplicitDeleteRange,
  resolveDeleteRangeFilters,
  type DeleteRangePreset,
} from '../viewModel'

const props = defineProps<{
  show: boolean
  initialFilters: PromptEventFilters
  preview: PromptDeletePreview | null
  previewing: boolean
  deleting: boolean
}>()
const emit = defineEmits<{
  (event: 'close'): void
  (event: 'preview', value: PromptEventFilters): void
  (event: 'confirm', value: PromptEventFilters): void
  (event: 'criteria-change'): void
}>()
const { t, locale } = useI18n()

const presets = computed(() => DELETE_RANGE_PRESETS.map(({ id }) => ({ value: id, label: t('admin.promptAudit.events.timePresets.' + id) })))
const preset = ref<DeleteRangePreset>('7d')
const local = reactive<PromptEventFilters>(emptyEventFilters())

watch(
  () => props.show,
  (visible) => {
    if (!visible) return
    const initial = cloneData(props.initialFilters)
    // Only inherit an explicit list-filter range; otherwise default to the
    // seven-day preset so a careless click can never target everything.
    preset.value = hasExplicitDeleteRange(initial) ? 'custom' : '7d'
    Object.assign(local, initial)
  },
  { immediate: true },
)

const canPreview = computed(() => preset.value !== 'custom' || hasExplicitDeleteRange(local))

// One-click flow: a valid criteria selection is enough to confirm — the parent
// mints the server-side confirmation token on the fly. The button stays
// disabled only when the range is invalid, work is in flight, or a fresh
// preview already proved there is nothing to delete.
const confirmDisabled = computed(
  () => !canPreview.value || props.previewing || props.deleting || (props.preview !== null && props.preview.matched_count === 0),
)
const confirmDisabledReason = computed(() => {
  if (props.previewing || props.deleting) return ''
  if (!canPreview.value) return 'admin.promptAudit.events.filterDeleteConfirmInvalidRange'
  if (props.preview && props.preview.matched_count === 0) return 'admin.promptAudit.events.filterDeleteConfirmNoMatches'
  return ''
})

function updateFilter(patch: Partial<PromptEventFilters>) {
  Object.assign(local, patch)
  criteriaChanged()
}
function criteriaChanged() {
  emit('criteria-change')
}
function requestPreview() {
  if (!canPreview.value) return
  emit('preview', resolveDeleteRangeFilters(local, preset.value))
}
function requestConfirm() {
  if (confirmDisabled.value) return
  emit('confirm', resolveDeleteRangeFilters(local, preset.value))
}
function formatDate(value: string): string {
  return new Intl.DateTimeFormat(locale.value, { dateStyle: 'medium', timeStyle: 'medium' }).format(new Date(value))
}
</script>

<style scoped>
.delete-options { display: grid; grid-template-columns: minmax(0, 1fr); gap: var(--p-space-16); overflow-wrap: anywhere; }
.delete-options p, dl { font: var(--p-type-caption); color: var(--p-color-text-secondary); }
.delete-grid { display: grid; grid-template-columns: repeat(auto-fit, minmax(min(100%, 14rem), 1fr)); gap: var(--p-space-12); }
.delete-options :deep(.p-segment) { display: flex; flex-wrap: wrap; gap: var(--p-space-4); margin-block: var(--p-space-8); }
summary { cursor: pointer; padding-block: var(--p-space-12); border-top: 1px solid var(--p-color-border-subtle); }
dl { display: grid; grid-template-columns: minmax(0, 1fr) minmax(0, 2fr); gap: var(--p-space-8); margin-block: var(--p-space-8); }
</style>
