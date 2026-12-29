<template>
  <div ref="root" class="passion-ui custom-groups-manager" :class="{ 'is-embedded': appearance === 'neutral' }"
    v-bind="themeAttrs" data-test="custom-groups-manager">
    <template v-if="mode === 'list'">
      <header class="group-toolbar">
        <strong>{{ t('customGroups.count', { count: groups.length }) }}</strong>
        <PButton data-test="custom-groups-create" variant="primary" :disabled="busy || failed" @click="startCreate">
          <template #leading><PIcon name="plus" /></template>{{ t('customGroups.new') }}
        </PButton>
      </header>
      <div class="group-scroll" :aria-busy="loading">
        <div v-if="loading" class="group-loading"><PSpinner announce :label="t('common.loading')" /></div>
        <PEmptyState v-else-if="failed" :title="t('customGroups.unavailable')" compact>
          <template #action><PButton data-test="custom-groups-retry" @click="load">{{ t('common.retry') }}</PButton></template>
        </PEmptyState>
        <PEmptyState v-else-if="!groups.length" :title="t('customGroups.empty')" illustration="empty" />
        <div v-else class="group-list" role="list" :aria-label="t('customGroups.count', { count: groups.length })">
          <PRecordCard v-for="group in groups" :key="group.id" class="group-card" role="listitem">
            <template #identity>
              <div class="group-identity">
                <h3>{{ group.name }}</h3>
                <p class="group-caption">{{ t('customGroups.models', { count: group.models.length }) }}</p>
              </div>
            </template>
            <template #status>
              <PStatusBadge :tone="group.status === 'active' ? 'success' : 'neutral'"
                :label="t(group.status === 'active' ? 'customGroups.enabledState' : 'customGroups.disabledState')" />
            </template>
            <template #summary>
              <div class="model-tags">
                <code v-for="model in group.models.slice(0, 3)" :key="model.id" :title="model.source_group?.name">{{ model.public_model }}</code>
                <span v-if="group.models.length > 3">+{{ group.models.length - 3 }}</span>
              </div>
            </template>
            <template #actions>
              <div v-if="deletion?.id === group.id" class="confirm-removal" @keydown.esc.stop.prevent="cancelRemoval">
                <p role="alert">{{ deletion.force ? t('customGroups.unbind', { keys: deletion.count ? t('customGroups.affected', { count: deletion.count }) : t('customGroups.bound') }) : t('customGroups.confirm', { name: group.name }) }}</p>
                <div class="group-actions">
                  <PButton data-test="cancel-removal" :disabled="busy" @click="cancelRemoval">{{ t('common.cancel') }}</PButton>
                  <PButton :key="String(deletion.force)" data-test="confirm-removal" variant="danger" :loading="saving" @click="remove">
                    {{ t(deletion.force ? 'customGroups.force' : 'common.delete') }}
                  </PButton>
                </div>
              </div>
              <div v-else class="group-actions">
                <PButton :data-test="'custom-groups-edit-' + group.id" :disabled="busy" @click="startEdit(group)">
                  <template #leading><PIcon name="edit" size="small" /></template>{{ t('common.edit') }}
                </PButton>
                <PButton :data-test="'custom-groups-toggle-' + group.id" variant="ghost" :disabled="busy" @click="toggle(group)">
                  {{ t(group.status === 'active' ? 'customGroups.disabled' : 'customGroups.active') }}
                </PButton>
                <PIconButton :data-test="'custom-groups-delete-' + group.id" class="remove-action" icon="trash"
                  :label="t('customGroups.delete') + ' · ' + group.name" :disabled="busy" @click="requestRemoval(group.id)" />
              </div>
            </template>
          </PRecordCard>
        </div>
      </div>
    </template>
    <form v-else class="group-form" @submit.prevent="save">
      <header class="editor-heading">
        <PIconButton data-test="custom-groups-back" icon="arrowLeft" :label="t('customGroups.back')" :disabled="busy" @click="backToList" />
        <h3>{{ t(editing ? 'customGroups.edit' : 'customGroups.create') }}</h3>
      </header>
      <div class="group-scroll">
        <label class="name-field">{{ t('customGroups.name') }}
          <PInput v-model="name" maxlength="100" required :placeholder="t('customGroups.example')" :disabled="busy" />
        </label>
        <div class="source-toolbar">
          <strong>{{ t('customGroups.sources') }}</strong>
          <PSearchInput v-model="searchQuery" :aria-label="t('customGroups.search')" :clear-label="t('customGroups.clear')"
            :placeholder="t('customGroups.searchHint')" autocomplete="off" @keydown.enter.prevent />
        </div>
        <div class="group-actions selection-tools">
          <div data-test="custom-group-sources-select-all">
            <PCheckbox :label="t(isSearching ? 'customGroups.matches' : 'customGroups.all')"
              :model-value="allSelectableModelsSelected" :indeterminate="someSelectableModelsSelected"
              :aria-label="t(isSearching ? 'customGroups.matchesLabel' : 'customGroups.allLabel')"
              :disabled="!totalSelectableModelCount || busy" @update:model-value="toggleAllModels" />
          </div>
          <PButton data-test="custom-group-sources-toggle-all" variant="ghost" size="compact" :disabled="!filteredCandidates.length"
            @click="allSourcesExpanded ? collapseAllSources() : expandAllSources()">
            {{ t(allSourcesExpanded ? 'customGroups.collapseAll' : 'customGroups.expandAll') }}
          </PButton>
          <span v-if="isSearching" role="status" class="group-caption">{{ t('customGroups.results', { groups: filteredCandidates.length, models: totalSelectableModelCount }) }}</span>
        </div>
        <PEmptyState v-if="!filteredCandidates.length" data-test="custom-group-search-empty" compact
          :title="t(isSearching ? 'customGroups.none' : 'customGroups.noModels')" />
        <section v-for="source in filteredCandidates" :key="source.id" class="source-section">
          <div class="source-heading">
            <button type="button" class="source-disclosure" :data-test="'custom-group-source-toggle-' + source.id"
              :aria-expanded="isSourceExpanded(source.id)" :aria-controls="isSourceExpanded(source.id) ? uid + '-' + source.id : undefined"
              @click="toggleSource(source.id)">
              <PIcon name="chevronDown" size="small" />
              <span class="source-title">
                <strong>{{ source.name }}</strong>
                <span class="group-caption">{{ source.platform }} · {{ t('customGroups.models', { count: source.models.length }) }}</span>
                <span v-if="selectedCountForSource(source.id)" class="selection-total">{{ t('customGroups.selected', { count: selectedCountForSource(source.id) }) }}</span>
              </span>
            </button>
            <div :data-test="'custom-group-source-select-all-' + source.id">
              <PCheckbox :label="t(isSearching ? 'customGroups.matchedInGroup' : 'customGroups.allInGroup')"
                :aria-label="t(isSearching ? 'customGroups.selectMatches' : 'customGroups.selectGroup', { name: source.name })"
                :model-value="allModelsForSourceSelected(source)" :indeterminate="someModelsForSourceSelected(source)"
                :disabled="!source.models.length || busy" @update:model-value="toggleAllModelsForSource(source)" />
            </div>
          </div>
          <p v-if="source.description?.trim()" :data-test="'custom-group-source-description-' + source.id"
            class="group-caption source-description whitespace-pre-line [overflow-wrap:anywhere]">{{ source.description }}</p>
          <div v-if="isSourceExpanded(source.id)" :id="uid + '-' + source.id" :data-test="'custom-group-source-models-' + source.id">
            <p v-if="!source.models.length" class="group-caption model-row">{{ t('customGroups.noModels') }}</p>
            <article v-for="(model, index) in source.models" :key="sourceMappingKey(source.id, model)" class="model-row"
              :class="{ 'is-selected': isSelected(source.id, model) }">
              <div class="model-name">
                <span v-if="isSelected(source.id, model)" class="group-caption">{{ t('customGroups.model') }} · {{ t('customGroups.source') }} {{ source.name }}</span>
                <PCheckbox :model-value="isSelected(source.id, model)" :label="model" :disabled="busy"
                  @update:model-value="selectModel(source.id, model, source.name)" />
              </div>
              <label v-if="isSelected(source.id, model)" class="alias-field">
                {{ t('customGroups.alias') }}
                <PInput :model-value="selectedItem(source.id, model)?.public_model ?? ''" class="font-mono" :disabled="busy"
                  :aria-label="t('customGroups.alias') + ' · ' + source.name + ' · ' + model"
                  :aria-invalid="aliasErrors.has(sourceMappingKey(source.id, model))"
                  :aria-describedby="aliasErrors.has(sourceMappingKey(source.id, model)) ? uid + '-error-' + source.id + '-' + index : undefined"
                  @update:model-value="updateCallName(source.id, model, $event)" />
                <span v-if="aliasErrors.has(sourceMappingKey(source.id, model))" :id="uid + '-error-' + source.id + '-' + index" class="alias-error">
                  {{ aliasErrors.get(sourceMappingKey(source.id, model)) }}
                </span>
              </label>
            </article>
          </div>
        </section>
        <p class="group-caption alias-hint">{{ t('customGroups.aliasHint') }}</p>
      </div>
      <footer class="group-actions editor-actions">
        <span class="selection-total" role="status">{{ t('customGroups.selected', { count: selected.size }) }}</span>
        <PButton v-if="aliasErrors.size" class="alias-error" variant="ghost" @click="revealError">{{ t('customGroups.fix') }}</PButton>
        <PButton :disabled="busy" @click="backToList">{{ t('common.cancel') }}</PButton>
        <PButton type="submit" variant="primary" :loading="saving" :disabled="!name.trim() || (!canSaveEmpty && !selected.size) || !!aliasErrors.size">
          {{ t('common.save') }}
        </PButton>
      </footer>
    </form>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onMounted, ref, useId, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { PButton, PCheckbox, PEmptyState, PIcon, PIconButton, PInput, PRecordCard, PSearchInput, PSpinner, PStatusBadge } from '@/components/passion'
import { usePassionAppearance } from '@/composables/usePassionAppearance'
import { customGroupsAPI, type CustomGroupModelInput } from '@/api/customGroups'
import type { CustomGroupCandidate, UserCustomGroup } from '@/types'
import { useAppStore } from '@/stores/app'
import { sourceMappingKey, suggestCallName, validateCallNames } from './modelAliases'

const props = withDefaults(defineProps<{ appearance?: 'default' | 'neutral' }>(), { appearance: 'default' })
const appearance = computed(() => props.appearance)
const emit = defineEmits<{ (e: 'changed'): void }>()
const app = useAppStore()
const { t } = useI18n()
const themeAttrs = usePassionAppearance()
const uid = useId()
const root = ref<HTMLElement>()
const failed = ref(false)
const deletion = ref<{ id: number; force: boolean; count: number } | null>(null)
const mode = ref<'list' | 'form'>('list')
const groups = ref<UserCustomGroup[]>([])
const candidates = ref<CustomGroupCandidate[]>([])
const loading = ref(true)
const saving = ref(false)
const editing = ref<UserCustomGroup | null>(null)
const name = ref('')
const busy = computed(() => loading.value || saving.value)
const searchQuery = ref('')
const searchTokens = computed(() => searchQuery.value.trim().toLowerCase().split(/\s+/).filter(Boolean))
const isSearching = computed(() => searchTokens.value.length > 0)
const filteredCandidates = computed(() => {
  if (!isSearching.value) return candidates.value
  return candidates.value.flatMap(source => {
    const sourceText = `${source.name} ${source.platform}`.toLowerCase()
    if (searchTokens.value.every(token => sourceText.includes(token))) return [source]
    const models = source.models.filter(model => {
      const text = `${sourceText} ${model.toLowerCase()}`
      return searchTokens.value.every(token => text.includes(token))
    })
    return models.length > 0 ? [{ ...source, models }] : []
  })
})
const selected = ref(new Map<string, CustomGroupModelInput>())
const expandedSourceIds = ref(new Set<number>())
const searchExpandedSourceIds = ref(new Set<number>())
const visibleExpandedSourceIds = computed(() => isSearching.value ? searchExpandedSourceIds.value : expandedSourceIds.value)
watch(filteredCandidates, sources => {
  searchExpandedSourceIds.value = new Set(sources.map(source => source.id))
})
const canSaveEmpty = computed(() => !!editing.value && (editing.value.models.length === 0 || !!editing.value.suspended_model_ids?.length))
const selectedEntries = computed(() => [...selected.value.entries()])
const aliasErrors = computed(() => validateCallNames(
  selectedEntries.value.map(([key, item]) => ({ key, callName: item.public_model })),
  { blank: t('customGroups.blank'), duplicate: t('customGroups.duplicate'), tooLong: t('customGroups.tooLong') }
))
const allSourcesExpanded = computed(() => filteredCandidates.value.length > 0 && filteredCandidates.value.every(source => visibleExpandedSourceIds.value.has(source.id)))
const selectableModelEntries = computed(() => filteredCandidates.value.flatMap(source =>
  source.models.map(model => ({ key: sourceMappingKey(source.id, model), sourceId: source.id, sourceName: source.name, model }))
))
const totalSelectableModelCount = computed(() => selectableModelEntries.value.length)
const selectedSelectableModelCount = computed(() => selectableModelEntries.value.filter(entry => selected.value.has(entry.key)).length)
const allSelectableModelsSelected = computed(() => totalSelectableModelCount.value > 0 && selectableModelEntries.value.every(entry => selected.value.has(entry.key)))
const someSelectableModelsSelected = computed(() => selectedSelectableModelCount.value > 0 && !allSelectableModelsSelected.value)

const load = async () => {
  loading.value = true
  failed.value = false
  try {
    const [loadedGroups, loadedCandidates] = await Promise.all([customGroupsAPI.list(), customGroupsAPI.candidates()])
    groups.value = loadedGroups
    candidates.value = loadedCandidates.map(source => ({
      ...source,
      models: Array.isArray(source.models) ? source.models : [],
    }))
  } catch {
    failed.value = true
  } finally {
    loading.value = false
  }
}
const startCreate = () => {
  editing.value = null
  name.value = ''
  selected.value = new Map()
  resetExpandedSources()
  mode.value = 'form'
}
const startEdit = (group: UserCustomGroup) => {
  editing.value = group
  name.value = group.name
  selected.value = new Map(group.models.map(model => [sourceMappingKey(model.source_group_id, model.source_model), { public_model: model.public_model, source_group_id: model.source_group_id, source_model: model.source_model }]))
  resetExpandedSources()
  mode.value = 'form'
}
const backToList = () => { mode.value = 'list' }
const revealError = async () => {
  const first = selected.value.get(aliasErrors.value.keys().next().value ?? '')
  if (!first) return
  searchQuery.value = ''
  expandedSourceIds.value.add(first.source_group_id)
  await nextTick()
  root.value?.querySelector<HTMLInputElement>('input[aria-invalid="true"]')?.focus()
}
const resetExpandedSources = () => {
  deletion.value = null
  searchQuery.value = ''
  expandedSourceIds.value = new Set()
}
const setExpandedSources = (ids: Set<number>) => {
  if (isSearching.value) searchExpandedSourceIds.value = ids
  else expandedSourceIds.value = ids
}
const isSourceExpanded = (sourceId: number) => visibleExpandedSourceIds.value.has(sourceId)
const toggleSource = (sourceId: number) => {
  const next = new Set(visibleExpandedSourceIds.value)
  if (next.has(sourceId)) next.delete(sourceId)
  else next.add(sourceId)
  setExpandedSources(next)
}
const expandAllSources = () => { setExpandedSources(new Set(filteredCandidates.value.map(source => source.id))) }
const collapseAllSources = () => { setExpandedSources(new Set()) }
const toggleAllModels = () => {
  if (allSelectableModelsSelected.value) {
    const next = new Map(selected.value)
    for (const entry of selectableModelEntries.value) next.delete(entry.key)
    selected.value = next
    return
  }
  const next = new Map(selected.value)
  for (const entry of selectableModelEntries.value) {
    if (next.has(entry.key)) continue
    next.set(entry.key, {
      public_model: suggestCallName(entry.model, entry.sourceName, [...next.values()].map(item => item.public_model)),
      source_group_id: entry.sourceId,
      source_model: entry.model,
    })
  }
  selected.value = next
}
const allModelsForSourceSelected = (source: CustomGroupCandidate) =>
  source.models.length > 0 && source.models.every(model => selected.value.has(sourceMappingKey(source.id, model)))
const someModelsForSourceSelected = (source: CustomGroupCandidate) =>
  source.models.some(model => selected.value.has(sourceMappingKey(source.id, model))) && !allModelsForSourceSelected(source)
const toggleAllModelsForSource = (source: CustomGroupCandidate) => {
  const next = new Map(selected.value)
  if (allModelsForSourceSelected(source)) {
    for (const model of source.models) {
      next.delete(sourceMappingKey(source.id, model))
    }
    selected.value = next
    return
  }
  for (const model of source.models) {
    const key = sourceMappingKey(source.id, model)
    if (next.has(key)) continue
    next.set(key, {
      public_model: suggestCallName(model, source.name, [...next.values()].map(item => item.public_model)),
      source_group_id: source.id,
      source_model: model,
    })
  }
  selected.value = next
}
const selectedCountForSource = (sourceId: number) => [...selected.value.values()].filter(item => item.source_group_id === sourceId).length
const selectedItem = (sourceId: number, model: string) => selected.value.get(sourceMappingKey(sourceId, model))
const isSelected = (sourceId: number, model: string) => selected.value.has(sourceMappingKey(sourceId, model))
const selectModel = (sourceId: number, model: string, sourceName: string) => {
  const next = new Map(selected.value)
  const key = sourceMappingKey(sourceId, model)
  if (next.has(key)) next.delete(key)
  else next.set(key, { public_model: suggestCallName(model, sourceName, [...next.values()].map(item => item.public_model)), source_group_id: sourceId, source_model: model })
  selected.value = next
}
const updateCallName = (sourceId: number, model: string, publicModel: string) => {
  const key = sourceMappingKey(sourceId, model)
  const item = selected.value.get(key)
  if (!item) return
  const next = new Map(selected.value)
  next.set(key, { ...item, public_model: publicModel })
  selected.value = next
}
const save = async () => {
  if (busy.value || !name.value.trim()) return
  const models = [...selected.value.values()]
  if (!canSaveEmpty.value && models.length === 0) {
    app.showError(t('customGroups.choose'))
    return
  }
  if (aliasErrors.value.size > 0) {
    app.showError(t('customGroups.fix'))
    return
  }
  saving.value = true
  try {
    if (editing.value) {
      const suspended = editing.value.suspended_model_ids
      await customGroupsAPI.update(editing.value.id, {
        name: name.value.trim(), models,
        ...(suspended?.length ? { preserve_model_ids: suspended } : {}),
      })
    } else {
      await customGroupsAPI.create(name.value.trim(), models)
    }
    await load()
    mode.value = 'list'
    emit('changed')
    app.showSuccess(t('customGroups.saved'))
  } catch (error: unknown) {
    app.showError((error as { message?: string })?.message || t('customGroups.saveFailed'))
  } finally {
    saving.value = false
  }
}
const toggle = async (group: UserCustomGroup) => {
  if (busy.value) return
  deletion.value = null
  saving.value = true
  try {
    await customGroupsAPI.update(group.id, { status: group.status === 'active' ? 'disabled' : 'active' })
    await load()
    emit('changed')
  } catch (error: unknown) {
    app.showError((error as { message?: string })?.message || t('customGroups.saveFailed'))
  } finally {
    saving.value = false
  }
}
const focusAction = async (action: string) => {
  await nextTick()
  root.value?.querySelector<HTMLButtonElement>('[data-test="' + action + '"]')?.focus()
}
const requestRemoval = (id: number) => {
  deletion.value = { id, force: false, count: 0 }
  void focusAction('cancel-removal')
}
const cancelRemoval = () => {
  if (!deletion.value || busy.value) return
  const id = deletion.value.id
  deletion.value = null
  void focusAction('custom-groups-delete-' + id)
}
const remove = async () => {
  if (busy.value || !deletion.value) return
  const { id, force, count } = deletion.value
  saving.value = true
  try {
    const result = force ? await customGroupsAPI.delete(id, true) : await customGroupsAPI.delete(id)
    deletion.value = null
    await load()
    emit('changed')
    const unbound = Number(result?.unbound_api_key_count) || count
    app.showSuccess(unbound ? t('customGroups.unbound', { count: unbound }) : t('customGroups.deleted'))
  } catch (error: unknown) {
    const failure = error as { reason?: string; metadata?: { bound_api_key_count?: string }; message?: string }
    if (!force && failure?.reason === 'CUSTOM_GROUP_IN_USE') {
      const affected = Number(failure.metadata?.bound_api_key_count)
      deletion.value = { id, force: true, count: Number.isSafeInteger(affected) && affected > 0 ? affected : 0 }
    } else {
      app.showError(failure?.message || t('customGroups.deleteFailed'))
    }
  } finally {
    saving.value = false
    void focusAction(deletion.value ? 'cancel-removal' : 'custom-groups-create')
  }
}

onMounted(load)
</script>

<style scoped>
.custom-groups-manager, .group-form {
  display: flex;
  flex-direction: column;
  min-height: 0;
  min-width: 0;
  flex: 1;
  color: var(--p-color-text);
  font: var(--p-type-body);
  overflow-wrap: anywhere;
}
.custom-groups-manager { container: custom-groups / inline-size; }
.custom-groups-manager:not(.is-embedded) { background: transparent; }
.group-scroll { min-width: 0; padding: 4px 2px 12px; }
.is-embedded .group-scroll { flex: 1; min-height: 0; overflow-y: auto; overscroll-behavior: contain; }
.group-toolbar, .group-card header, .editor-heading, .source-heading, .source-toolbar, .group-actions, .source-title, .model-tags {
  display: flex;
  align-items: center;
  gap: var(--p-space-8);
  flex-wrap: wrap;
}
.group-toolbar, .group-card header, .source-heading, .source-toolbar { justify-content: space-between; }
.group-toolbar, .editor-heading { padding-bottom: var(--p-space-12); }
.group-toolbar strong, h3 { font: var(--p-type-section); }
.group-loading { display: grid; place-items: center; min-height: 160px; }
.group-list { display: grid; border-block-start: 1px solid var(--p-color-border-subtle); }
.group-list :deep(.group-card) {
  display: grid;
  grid-template-columns: minmax(180px, 1fr) minmax(0, 2fr) auto;
  align-items: center;
  gap: var(--p-space-16);
  padding: var(--p-space-12) var(--p-space-8);
  border: 0;
  border-radius: 0;
  background: transparent;
  border-block-end: 1px solid var(--p-color-border-subtle);
  transition: background-color var(--p-motion-control);
  min-width: 0;
}
.group-list :deep(.group-card:hover) { background: var(--p-color-hover); }
.group-identity { display: grid; gap: var(--p-space-4); min-width: 0; }
.group-card :deep(header) { gap: var(--p-space-4); }
.group-card h3 { min-width: 0; }
.group-caption, .model-tags, .alias-field { color: var(--p-color-text-secondary); font: var(--p-type-caption); font-weight: 400; }
.model-tags { min-width: 0; align-content: center; }
.model-tags code { font: var(--p-type-code); padding: 2px 6px; background: var(--p-color-surface-muted); border-radius: var(--p-radius-small); }
.group-card :deep(.p-record-summary) { display: block; min-width: 0; }
.group-card :deep(.p-record-footer) { justify-content: flex-end; min-width: 0; }
.group-card .group-actions { justify-content: flex-end; flex-wrap: nowrap; padding: 0; border: 0; }
.editor-actions { padding-top: 12px; border-top: 1px solid var(--p-color-border-subtle); }
.group-card .remove-action { margin-inline-start: auto; color: var(--p-color-danger); }
.group-card .confirm-removal { width: 100%; }
.confirm-removal p { color: var(--p-color-danger); margin-bottom: 12px; }
.confirm-removal .group-actions, .editor-actions { justify-content: end; }
.group-form { width: 100%; max-width: var(--p-layout-dialog-wide); margin-inline: auto; }
.name-field, .alias-field { display: grid; gap: 4px; min-width: 0; }
.name-field { font: var(--p-type-label); margin-bottom: 20px; }
.source-toolbar > :last-child { flex: 1 1 var(--p-layout-search-min); min-width: 0; max-width: var(--p-layout-search-max); }
.selection-tools { margin-block: 8px; }
.selection-tools .group-caption { margin-inline-start: auto; }
.source-section { border-top: 1px solid var(--p-color-border-subtle); padding-block: 6px; }
.source-heading { flex-wrap: nowrap; }
.source-disclosure {
  display: flex;
  align-items: center;
  min-height: var(--p-size-touch-target);
  flex: 1;
  min-width: 0;
  gap: var(--p-space-8);
  padding: 4px;
  border-radius: var(--p-radius-control);
  text-align: start;
}
.source-disclosure:hover { background: var(--p-color-hover); }
.source-disclosure:focus-visible { outline: 2px solid var(--p-color-focus); }
.source-disclosure[aria-expanded="false"] > :first-child { transform: rotate(-90deg); }
.source-title { min-width: 0; row-gap: 2px; }
.source-description { margin: 0 4px 8px 28px; }
.model-row { padding: 4px 12px; border-top: 1px solid var(--p-color-border-subtle); display: grid; align-items: start; gap: 8px; scroll-margin-block: 80px; }
.model-row.is-selected { padding-block: 10px; background: var(--p-color-active); grid-template-columns: 1fr 1fr; }
.model-name { min-width: 0; display: grid; gap: 4px; }
.model-name :deep(.p-check) { font: var(--p-type-code); min-width: 0; white-space: normal; justify-content: flex-start; }
.model-name :deep(.p-check input) { flex: none; }
.model-name :deep(.p-check span) { min-width: 0; overflow-wrap: anywhere; }
.alias-field :deep(input) { font-family: var(--p-font-mono); }
.alias-hint { padding: 12px 0; }
.selection-total { font: var(--p-type-label); color: var(--p-color-brand); }
.editor-actions { background: var(--p-color-canvas); padding-block: 8px; position: sticky; bottom: 0; z-index: var(--p-layer-sticky); }
.is-embedded .editor-actions { background: var(--p-color-surface); position: static; }
.editor-actions .selection-total { margin-inline-end: auto; }
.editor-actions .alias-error, .alias-error { color: var(--p-color-danger); }
@container custom-groups (max-width: 680px) {
  .group-list { gap: var(--p-space-8); border-block-start: 0; }
  .group-list :deep(.group-card) {
    display: flex;
    align-items: stretch;
    flex-direction: column;
    gap: 0;
    padding: 12px;
    border: 1px solid var(--p-color-border-subtle);
    border-radius: var(--p-radius-surface);
    background: var(--p-color-surface);
  }
  .group-list :deep(.group-card:hover) { background: var(--p-color-surface); }
  .group-card :deep(.p-record-summary) { display: grid; }
  .group-card :deep(.p-record-footer) { justify-content: space-between; }
  .model-tags { margin: 8px 0 12px; }
  .group-card .group-actions { justify-content: flex-start; flex-wrap: wrap; padding-top: 12px; border-top: 1px solid var(--p-color-border-subtle); }
  .group-card .remove-action { margin-inline-start: auto; }
  .model-row.is-selected { grid-template-columns: minmax(0, 1fr); }
  .source-toolbar { align-items: stretch; flex-direction: column; }
  .source-toolbar > :last-child { flex: auto; max-width: none; }
  .source-title { display: grid; }
  .editor-actions .alias-error { order: -1; width: 100%; }
}
@media (prefers-reduced-motion: reduce) { .group-card { transition: none; } }
</style>
