<template>
  <BaseDialog :show="show" :title="t('categoryDefaults.title')" width="wide" @close="requestClose">
    <div class="category-default-dialog space-y-4" :aria-busy="loading || busy">
      <p class="p-help">{{ t('categoryDefaults.description') }}</p>

      <div class="flex flex-wrap gap-1.5" role="group" :aria-label="t('categoryDefaults.title')">
        <PButton
          v-for="item in CATEGORY_DEFAULT_CATEGORIES"
          :key="item"
          variant="ghost"
          data-testid="category-default-category"
          :data-category="item"
          :aria-pressed="category === item"
          :disabled="busy"
          class="category-default-tab"
          :class="{ 'is-active': category === item }"
          @click="category = item"
        >{{ t(`keys.providers.${item}`) }}</PButton>
      </div>

      <PInlineAlert v-if="errorMessage" tone="danger" urgent>{{ errorMessage }}</PInlineAlert>

      <div class="category-default-summary">
        <div class="category-default-meta">
          <template v-if="config?.group_id">
            <strong>{{ t('categoryDefaults.published', { count: config.models_count }) }}</strong>
            <span>{{ t('categoryDefaults.revision', { revision: config.revision }) }}</span>
          </template>
          <span v-else>{{ t('categoryDefaults.notConfigured') }}</span>
        </div>
        <PButton
          v-if="config?.group_id"
          variant="ghost"
          role="switch"
          data-testid="category-default-status"
          :aria-checked="config.enabled"
          :aria-label="t('categoryDefaults.statusLabel')"
          :disabled="loading || busy"
          class="category-default-status"
          @click="changeStatus"
        >
          <span class="category-default-dot" :class="{ 'is-enabled': config.enabled }" aria-hidden="true" />
          {{ t(config.enabled ? 'categoryDefaults.enabled' : 'categoryDefaults.disabled') }}
        </PButton>
      </div>

      <PInlineAlert v-if="config?.conflicts?.length" data-testid="category-default-live-conflicts" tone="warning">
        <p>{{ t('categoryDefaults.liveConflictHint') }}</p>
        <ul class="mt-1 space-y-1">
          <li v-for="conflict in config.conflicts" :key="conflict.public_model" class="break-words">
            <strong class="font-mono font-medium">{{ conflict.public_model }}</strong> · {{ conflictSources(conflict).join('、') }}
          </li>
        </ul>
      </PInlineAlert>
      <div v-if="config?.unavailable_sources?.length" data-testid="category-default-unavailable-sources" class="category-default-warning" role="status">
        <p>{{ t('categoryDefaults.unavailableSourcesHint') }}</p>
        <ul>
          <li v-for="source in config.unavailable_sources" :key="source.source_group_id">
            {{ sourceName(source.source_group_id) }} · {{ t(source.reason === 'unbounded' ? 'categoryDefaults.invalidSource' : 'categoryDefaults.sourceUnavailable') }}
          </li>
        </ul>
      </div>

      <section>
        <div class="mb-2 flex items-center justify-between gap-3">
          <h3>{{ t('categoryDefaults.sources') }}</h3>
          <span class="p-help tabular-nums">{{ t('categoryDefaults.sourceCount', { count: selectedIds.length }) }}</span>
        </div>
        <p class="p-help mb-3">{{ t('categoryDefaults.sourceHint') }}</p>
        <div class="category-default-search">
          <PSearchInput v-model="search" :placeholder="t('categoryDefaults.search')" :label="t('categoryDefaults.search')" :clear-label="t('common.clear')" />
        </div>
        <div v-if="loading" class="p-help py-8 text-center" role="status">{{ t('common.loading') }}</div>
        <div v-else class="category-default-sources">
          <label v-for="candidate in filteredCandidates" :key="candidate.group.id" class="category-default-source" :class="{ 'is-selected': selectedIds.includes(candidate.group.id), 'is-disabled': !!candidate.invalid_reason && !selectedIds.includes(candidate.group.id) }">
            <input
              v-model="selectedIds"
              type="checkbox"
              :value="candidate.group.id"
              :disabled="busy || (!!candidate.invalid_reason && !selectedIds.includes(candidate.group.id))"
              data-testid="category-default-source"
              :data-source-id="candidate.group.id"
              class="category-default-checkbox"
            />
            <span class="min-w-0 flex-1">
              <span class="category-default-source-name">{{ candidate.group.name }}</span>
              <span class="p-help mt-0.5 block">{{ candidate.invalid_reason || t('categoryDefaults.availableModels', { count: candidate.models_count }) }}</span>
            </span>
          </label>
          <p v-if="filteredCandidates.length === 0" class="p-help col-span-full py-6 text-center">{{ t('categoryDefaults.noSources') }}</p>
        </div>
        <div v-if="missingSourceIds.length" class="category-default-warning mt-2 space-y-2">
          <p>{{ t('categoryDefaults.missingSources') }}</p>
          <p v-for="id in missingSourceIds" :key="id">{{ sourceName(id) }}</p>
        </div>
      </section>

      <section v-if="preview" data-testid="category-default-preview-result" class="category-default-preview" aria-live="polite">
        <h3 class="mb-3">{{ t('categoryDefaults.previewTitle') }}</h3>
        <div class="grid grid-cols-2 gap-2 sm:grid-cols-4">
          <div v-for="kind in changeKinds" :key="kind" class="category-default-count">
            <span class="p-help block">{{ t(`categoryDefaults.${kind}`) }}</span>
            <strong class="mt-1 block text-lg font-semibold tabular-nums">{{ preview[kind].length }}</strong>
          </div>
        </div>
        <PInlineAlert v-if="preview.conflicts.length" data-testid="category-default-conflicts" class="mt-3" tone="danger" urgent>
          <p>{{ t('categoryDefaults.conflictHint') }}</p>
          <ul class="mt-2 space-y-2 text-xs">
            <li v-for="conflict in preview.conflicts" :key="conflict.public_model" class="break-words">
              <strong class="font-mono font-medium">{{ conflict.public_model }}</strong>
              <span class="p-help mt-0.5 block">{{ conflictSources(conflict).join('、') }}</span>
            </li>
          </ul>
        </PInlineAlert>
        <details v-for="kind in changedKinds" :key="kind" class="mt-2 text-xs">
          <summary class="category-default-details">{{ t(`categoryDefaults.${kind}`) }} · {{ preview[kind].length }}</summary>
          <ul class="category-default-models max-h-40 space-y-1 overflow-y-auto px-3 py-2">
            <li v-for="model in preview[kind]" :key="`${model.source_group_id}:${model.public_model}`" class="flex flex-wrap justify-between gap-x-3 gap-y-0.5 py-1">
              <span class="min-w-0 break-words font-mono">{{ model.public_model }}</span>
              <span class="p-help">{{ sourceName(model.source_group_id) }}</span>
            </li>
          </ul>
        </details>
      </section>
      <p class="p-help">{{ t('categoryDefaults.previewHint') }}</p>
    </div>

    <template #footer>
      <div class="category-default-actions">
        <PButton :disabled="busy" @click="requestClose">{{ t('common.cancel') }}</PButton>
        <PButton data-testid="category-default-preview" :disabled="loading || busy || selectedIds.length === 0" @click="buildPreview">{{ t('categoryDefaults.previewAction') }}</PButton>
        <PButton variant="primary" data-testid="category-default-publish" :disabled="!canPublish" @click="publish">{{ t(publishing ? 'categoryDefaults.publishing' : 'categoryDefaults.publishAction') }}</PButton>
      </div>
    </template>
  </BaseDialog>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import BaseDialog from '@/components/common/BaseDialog.vue'
import { PButton, PInlineAlert, PSearchInput } from '@/components/passion'
import { categoryDefaultGroupsAPI, type CategoryDefaultCandidate, type CategoryDefaultConfig, type CategoryDefaultConflict, type CategoryDefaultPreview } from '@/api/admin/categoryDefaultGroups'
import { CATEGORY_DEFAULT_CATEGORIES, type CategoryDefaultCategory } from '@/utils/categoryDefaultGroups'

const props = defineProps<{ show: boolean; initialCategory?: CategoryDefaultCategory }>()
const emit = defineEmits<{ close: []; saved: [config: CategoryDefaultConfig] }>()
const { t } = useI18n()
const category = ref<CategoryDefaultCategory>(props.initialCategory ?? 'anthropic')
const configs = ref<CategoryDefaultConfig[]>([])
const candidates = ref<CategoryDefaultCandidate[]>([])
const selectedIds = ref<number[]>([])
const search = ref('')
const loading = ref(false)
const busy = ref(false)
const publishing = ref(false)
const errorMessage = ref('')
const preview = ref<CategoryDefaultPreview | null>(null)
const changeKinds = ['added', 'modified', 'removed', 'unchanged'] as const
const changedKinds = computed(() => changeKinds.filter(kind => kind !== 'unchanged' && (preview.value?.[kind].length ?? 0) > 0))
const config = computed(() => configs.value.find(item => item.category === category.value))
const canPublish = computed(() => !loading.value && !busy.value && !!preview.value && preview.value.conflicts.length === 0 && selectedIds.value.length > 0)
const filteredCandidates = computed(() => candidates.value.filter(item => item.group.name.toLowerCase().includes(search.value.trim().toLowerCase())))
const missingSourceIds = computed(() => (config.value?.source_group_ids ?? []).filter(id => !candidates.value.some(item => item.group.id === id)))
let loadGeneration = 0

const errorKeys: Record<string, string> = {
  CATEGORY_DEFAULT_NOT_FOUND: 'categoryDefaults.errors.notFound',
  CATEGORY_DEFAULT_INVALID_CATEGORY: 'categoryDefaults.errors.invalidCategory',
  CATEGORY_DEFAULT_INVALID_SOURCE: 'categoryDefaults.errors.invalidSource',
  CATEGORY_DEFAULT_UNBOUNDED_SOURCE: 'categoryDefaults.errors.unboundedSource',
  CATEGORY_DEFAULT_MODEL_CONFLICT: 'categoryDefaults.errors.modelConflict',
  CATEGORY_DEFAULT_STALE_PREVIEW: 'categoryDefaults.errors.stalePreview',
  CATEGORY_DEFAULT_PENDING_SYNC: 'categoryDefaults.errors.pendingSync',
  CATEGORY_DEFAULT_MODEL_NOT_ALLOWED: 'categoryDefaults.errors.modelNotAllowed',
  CATEGORY_DEFAULT_SOURCE_UNAVAILABLE: 'categoryDefaults.errors.sourceUnavailable',
  CATEGORY_DEFAULT_ENDPOINT_UNSUPPORTED: 'categoryDefaults.errors.endpointUnsupported',
}

function errorText(error: unknown, fallback: string): string {
  const e = error as { reason?: string; response?: { data?: { reason?: string } } } | null
  const reason = e?.reason ?? e?.response?.data?.reason
  const key = errorKeys[reason ?? '']
  return typeof key === 'string' ? t(key) : t(fallback)
}
function sourceName(id: number) { return candidates.value.find(item => item.group.id === id)?.group.name ?? `#${id}` }
function conflictSources(conflict: CategoryDefaultConflict) { return conflict.source_group_names?.length ? conflict.source_group_names : conflict.source_group_ids.map(sourceName) }
function updateConfig(value: CategoryDefaultConfig) {
  configs.value = [...configs.value.filter(item => item.category !== value.category), value]
}
function requestClose() { if (!busy.value) emit('close') }

async function load() {
  const generation = ++loadGeneration
  preview.value = null
  errorMessage.value = ''
  search.value = ''
  candidates.value = []
  selectedIds.value = []
  if (!props.show) { loading.value = false; return }
  loading.value = true
  const selectedCategory = category.value
  try {
    const [all, sources] = await Promise.all([categoryDefaultGroupsAPI.list(), categoryDefaultGroupsAPI.candidates(selectedCategory)])
    if (generation !== loadGeneration || !props.show) return
    configs.value = all ?? []
    candidates.value = sources ?? []
    selectedIds.value = (config.value?.source_group_ids ?? []).filter(id => candidates.value.some(item => item.group.id === id))
  } catch (error) {
    if (generation === loadGeneration) errorMessage.value = errorText(error, 'categoryDefaults.loadFailed')
  } finally { if (generation === loadGeneration) loading.value = false }
}

async function buildPreview() {
  if (busy.value || loading.value || !selectedIds.value.length) return
  busy.value = true
  errorMessage.value = ''
  preview.value = null
  try {
    candidates.value = await categoryDefaultGroupsAPI.candidates(category.value) ?? []
    selectedIds.value = selectedIds.value.filter(id => candidates.value.some(item => item.group.id === id))
    if (!selectedIds.value.length) {
      errorMessage.value = t('categoryDefaults.selectionUnavailable')
      return
    }
    const result = await categoryDefaultGroupsAPI.preview(category.value, [...selectedIds.value])
    preview.value = { ...result, added: result.added ?? [], modified: result.modified ?? [], removed: result.removed ?? [], unchanged: result.unchanged ?? [], conflicts: result.conflicts ?? [] }
  } catch (error) { errorMessage.value = errorText(error, 'categoryDefaults.previewFailed') }
  finally { busy.value = false }
}

async function publish() {
  if (!canPublish.value || !preview.value) return
  busy.value = true
  publishing.value = true
  errorMessage.value = ''
  try {
    const saved = await categoryDefaultGroupsAPI.apply(category.value, [...selectedIds.value], preview.value)
    updateConfig(saved)
    emit('saved', saved)
  } catch (error) { errorMessage.value = errorText(error, 'categoryDefaults.publishFailed') }
  finally { preview.value = null; busy.value = false; publishing.value = false }
}

async function changeStatus() {
  if (!config.value?.group_id || busy.value || loading.value) return
  busy.value = true
  errorMessage.value = ''
  preview.value = null
  try {
    const saved = await categoryDefaultGroupsAPI.setStatus(category.value, !config.value.enabled)
    updateConfig(saved)
    emit('saved', saved)
  } catch (error) { errorMessage.value = errorText(error, 'categoryDefaults.statusFailed') }
  finally { busy.value = false }
}

watch(selectedIds, () => { preview.value = null }, { deep: true, flush: 'sync' })
watch(() => props.initialCategory, value => { if (value) category.value = value })
watch([() => props.show, category], load, { immediate: true })
</script>

<style scoped>
.category-default-dialog { min-width: 0; color: var(--p-color-text); overflow-wrap: anywhere; }
.category-default-dialog h3 { font: var(--p-type-body); font-weight: 600; }
.category-default-tab.is-active { color: var(--p-color-text); background: var(--p-color-active); }
.category-default-summary { display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: var(--p-space-8); padding-block: var(--p-space-8); border-block: 1px solid var(--p-color-border-subtle); }
.category-default-meta { display: flex; flex-wrap: wrap; gap: var(--p-space-4) var(--p-space-12); color: var(--p-color-text-secondary); font: var(--p-type-caption); }
.category-default-meta strong { color: var(--p-color-text); font-weight: 500; }
.category-default-dot { width: 6px; height: 6px; margin-right: var(--p-space-8); border-radius: 50%; background: var(--p-color-text-disabled); }
.category-default-dot.is-enabled { background: var(--p-color-success); }
.category-default-warning { color: var(--p-color-warning); font: var(--p-type-caption); }
.category-default-search { margin-bottom: var(--p-space-8); }
.category-default-sources { display: grid; grid-template-columns: minmax(0, 1fr); gap: var(--p-space-8); max-height: 18rem; overflow-y: auto; overscroll-behavior: contain; }
.category-default-source { display: flex; min-width: 0; min-height: var(--p-size-touch-target); align-items: flex-start; gap: var(--p-space-12); padding: var(--p-space-12); border: 1px solid var(--p-color-border-subtle); border-radius: var(--p-radius-control); background: var(--p-color-surface); cursor: pointer; transition: background-color var(--p-motion-control); }
.category-default-source:hover { background: var(--p-color-hover); }
.category-default-source.is-selected { border-color: var(--p-color-border-control); background: var(--p-color-active); }
.category-default-source.is-disabled { cursor: not-allowed; opacity: 0.55; }
.category-default-checkbox { flex: 0 0 auto; width: 16px; height: 16px; margin-top: var(--p-space-4); accent-color: var(--p-color-primary); }
.category-default-source-name { display: block; font: var(--p-type-body); font-weight: 500; }
.category-default-count { padding: var(--p-space-12); border: 1px solid var(--p-color-border-subtle); border-radius: var(--p-radius-control); background: var(--p-color-surface); }
.category-default-preview { padding-top: var(--p-space-16); border-top: 1px solid var(--p-color-border-subtle); }
.category-default-details { display: flex; min-height: var(--p-size-touch-target); align-items: center; color: var(--p-color-text-secondary); cursor: pointer; }
.category-default-models { background: var(--p-color-surface-muted); border-radius: var(--p-radius-control); }
.category-default-actions { display: flex; flex-wrap: wrap; justify-content: flex-end; gap: var(--p-space-8); }
@media (min-width: 640px) { .category-default-sources { grid-template-columns: repeat(2, minmax(0, 1fr)); } }
@media (max-width: 639px) { .category-default-actions > * { flex: 1 1 auto; } }
@media (prefers-reduced-motion: reduce) { .category-default-source { transition: none; } }
</style>
