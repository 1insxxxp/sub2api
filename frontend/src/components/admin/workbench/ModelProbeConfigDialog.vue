<template>
  <BaseDialog :show="!closed" :title="t('modelProbes.config.title')" width="normal" appearance="neutral" :close-on-escape="!saving" :show-close-button="!saving" @close="close">
    <div class="probe-config min-w-0" data-test="probe-config-dialog">
      <p class="config-description">{{ t('modelProbes.config.description') }}</p>
      <PSearchInput v-model="query" data-test="probe-config-search" :placeholder="t('modelProbes.searchGroups')" :label="t('modelProbes.searchGroups')" :clear-label="t('common.clear')" :disabled="saving || loading || forbidden" />
      <p class="config-scope">{{ t('modelProbes.config.scopeHint') }}</p>
      <PInlineAlert v-if="errorKey" class="config-error" tone="danger" urgent>{{ t(errorKey) }}<template v-if="!forbidden && !saving" #actions><PButton data-test="probe-config-reload" @click="loadGroups">{{ t('modelProbes.reload') }}</PButton></template></PInlineAlert>
      <p v-if="loading" role="status" class="config-empty">{{ t('modelProbes.loading') }}</p>
      <template v-else-if="loaded">
        <div class="config-tools">
          <span class="config-summary" role="status" aria-live="polite">{{ t('modelProbes.config.selected', { count: selectedIds.length, total: groups.length }) }}</span>
          <PButton variant="ghost" data-test="probe-config-select-visible" :disabled="saving || forbidden || !visibleGroups.length" @click="selectVisible">{{ t('modelProbes.config.selectVisible') }}</PButton>
          <PButton variant="ghost" data-test="probe-config-clear" :disabled="saving || forbidden || !selectedIds.length" @click="clear">{{ t('modelProbes.config.clear') }}</PButton>
        </div>
        <p v-if="changes.length > MAX_CHANGES" role="alert" class="config-error">{{ t('modelProbes.config.errors.limit', { max: MAX_CHANGES }) }}</p>
        <div v-if="visibleGroups.length" class="config-groups" :aria-label="t('modelProbes.config.groups')">
          <label v-for="group in visibleGroups" :key="group.id" class="config-group min-h-11" :class="{ 'config-group-selected': selectedSet.has(group.id) }">
            <input type="checkbox" data-test="probe-config-group" :data-group-id="group.id" class="config-checkbox" :checked="selectedSet.has(group.id)" :aria-label="group.name" :disabled="saving || forbidden" @change="toggleGroup(group.id)" />
            <span class="config-group-name">{{ group.name }}</span>
            <PBadge class="config-group-platform">{{ group.platform }}</PBadge>
          </label>
        </div>
        <p v-else class="config-empty">{{ t(query ? 'modelProbes.config.noMatchingGroups' : 'modelProbes.config.noGroups') }}</p>
        <p class="config-footer-note" :class="{ 'config-empty-selection': !selectedIds.length }">{{ t(selectedIds.length ? 'modelProbes.config.saveHint' : 'modelProbes.config.emptyHint', { count: changes.length }) }}</p>
      </template>
    </div>
    <template #footer>
      <PButton data-test="probe-config-cancel" :disabled="saving" @click="close">{{ t('common.cancel') }}</PButton>
      <PButton variant="primary" data-test="probe-config-save" :disabled="!canSave" @click="save">{{ t(saving ? 'modelProbes.config.saving' : 'modelProbes.config.save') }}</PButton>
    </template>
  </BaseDialog>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAuthStore } from '@/stores/auth'
import BaseDialog from '@/components/common/BaseDialog.vue'
import { PBadge, PButton, PInlineAlert, PSearchInput } from '@/components/passion'
import { listConfigGroups, saveConfigGroups, type ProbeConfigGroup, type ProbeGroupChange } from '@/api/admin/modelProbes'

const emit = defineEmits<{ close: []; saved: [] }>()
const { t } = useI18n()
const auth = useAuthStore()
const MAX_CHANGES = 500
const closed = ref(false)
const groups = ref<ProbeConfigGroup[]>([])
const selectedIds = ref<number[]>([])
const query = ref('')
const loaded = ref(false)
const loading = ref(false)
const saving = ref(false)
const forbidden = ref(false)
const errorKey = ref('')
let generation = 0
let metadataController: AbortController | null = null
let saveController: AbortController | null = null
const identity = () => `${auth.user?.id}:${auth.user?.role}:${auth.token ?? ''}`
const actor = identity()
const selectedSet = computed(() => new Set(selectedIds.value))
const visibleGroups = computed(() => {
  const search = query.value.trim().toLowerCase()
  return groups.value.filter(group => !search || group.name.toLowerCase().includes(search))
})
const changes = computed<ProbeGroupChange[]>(() => groups.value
  .filter(group => selectedSet.value.has(group.id) !== group.enabled)
  .map(group => ({ group_id: group.id, enabled: selectedSet.value.has(group.id) })))
const canSave = computed(() => loaded.value && !loading.value && !saving.value && !forbidden.value && !closed.value && changes.value.length > 0 && changes.value.length <= MAX_CHANGES)

function cancel() {
  generation++
  metadataController?.abort()
  saveController?.abort()
}
function terminate() {
  if (closed.value) return
  closed.value = true
  cancel()
  emit('close')
}
function close() { if (!saving.value) terminate() }
function current(version: number, controller: AbortController) {
  return version === generation && !controller.signal.aborted && !closed.value && actor === identity() && auth.user?.role === 'admin'
}
function setError(error: unknown, fallback: string) {
  const failure = error as { status?: number; response?: { status?: number } } | null
  const status = failure?.status ?? failure?.response?.status
  forbidden.value = status === 401 || status === 403
  errorKey.value = forbidden.value ? 'modelProbes.config.errors.forbidden' : fallback
}
function isConfigSnapshot(value: unknown): value is ProbeConfigGroup[] {
  if (!Array.isArray(value)) return false
  const ids = new Set<number>()
  return value.every(group => {
    if (!group || typeof group !== 'object' || !Number.isSafeInteger(group.id) || group.id <= 0 || ids.has(group.id) || typeof group.enabled !== 'boolean' || typeof group.name !== 'string' || typeof group.platform !== 'string') return false
    ids.add(group.id)
    return true
  })
}
async function loadGroups() {
  if (saving.value || closed.value || forbidden.value) return
  if (auth.user?.role !== 'admin') { terminate(); return }
  const version = ++generation
  metadataController?.abort()
  const controller = new AbortController()
  metadataController = controller
  loading.value = true
  loaded.value = false
  errorKey.value = ''
  try {
    const data = await listConfigGroups(controller.signal)
    if (!current(version, controller)) return
    if (!isConfigSnapshot(data?.items)) { errorKey.value = 'modelProbes.config.errors.groups'; return }
    groups.value = data.items
    selectedIds.value = data.items.filter(group => group.enabled).map(group => group.id)
    loaded.value = true
  } catch (error) {
    if (current(version, controller)) setError(error, 'modelProbes.config.errors.groups')
  } finally {
    if (current(version, controller)) loading.value = false
  }
}
function toggleGroup(id: number) {
  if (!loaded.value || saving.value || forbidden.value) return
  selectedIds.value = selectedSet.value.has(id) ? selectedIds.value.filter(value => value !== id) : [...selectedIds.value, id]
}
function selectVisible() {
  if (!loaded.value || saving.value || forbidden.value) return
  selectedIds.value = [...new Set([...selectedIds.value, ...visibleGroups.value.map(group => group.id)])]
}
function clear() { if (loaded.value && !saving.value && !forbidden.value) selectedIds.value = [] }
function confirmsChanges(items: ProbeGroupChange[], requested: ProbeGroupChange[]) {
  if (!Array.isArray(items) || items.length !== requested.length) return false
  const expected = new Map(requested.map(group => [group.group_id, group.enabled]))
  const seen = new Set<number>()
  return items.every(group => {
    if (!group || !expected.has(group.group_id) || seen.has(group.group_id) || typeof group.enabled !== 'boolean' || expected.get(group.group_id) !== group.enabled) return false
    seen.add(group.group_id)
    return true
  })
}
async function save() {
  if (!canSave.value) return
  const requested = changes.value.map(group => ({ ...group }))
  const version = ++generation
  const controller = new AbortController()
  saveController = controller
  saving.value = true
  errorKey.value = ''
  try {
    const data = await saveConfigGroups(requested, controller.signal)
    if (!current(version, controller)) return
    if (!confirmsChanges(data.items, requested)) { errorKey.value = 'modelProbes.config.errors.save'; return }
    closed.value = true
    emit('saved')
  } catch (error) {
    if (current(version, controller)) setError(error, 'modelProbes.config.errors.save')
  } finally {
    if (version === generation && !controller.signal.aborted) saving.value = false
  }
}
watch(identity, terminate)
onBeforeUnmount(cancel)
void loadGroups()
</script>

<style scoped>
.probe-config { color: var(--p-color-text); overflow-wrap: anywhere; }
.config-description, .config-scope, .config-footer-note { color: var(--p-color-text-secondary); font: var(--p-type-caption); }
.config-description { margin: 0 0 var(--p-space-16); }
.config-scope { margin: var(--p-space-8) 0; }
.config-tools { display: flex; flex-wrap: wrap; align-items: center; gap: var(--p-space-4) var(--p-space-8); margin-bottom: var(--p-space-8); }
.config-summary { margin-right: auto; color: var(--p-color-text-secondary); font: var(--p-type-caption); font-variant-numeric: tabular-nums; }
.config-groups { max-height: min(360px, 45dvh); overflow-y: auto; overscroll-behavior: contain; border: 1px solid var(--p-color-border-subtle); border-radius: var(--p-radius-control); background: var(--p-color-surface); }
.config-group { display: grid; grid-template-columns: 16px minmax(0, 1fr) auto; align-items: center; gap: var(--p-space-12); padding: var(--p-space-12); cursor: pointer; transition: background-color var(--p-motion-control); }
.config-group + .config-group { border-top: 1px solid var(--p-color-border-subtle); }
.config-group:hover { background: var(--p-color-hover); }
.config-group-selected { background: var(--p-color-active); }
.config-checkbox { width: 16px; height: 16px; accent-color: var(--p-color-primary); }
.config-group-name { min-width: 0; font: var(--p-type-body); overflow-wrap: anywhere; }
.config-group-platform { max-width: 8rem; white-space: normal; overflow-wrap: anywhere; }
.config-footer-note { margin: var(--p-space-12) 0 0; }
.config-empty-selection { color: var(--p-color-text); }
.config-error { margin: var(--p-space-8) 0; font: var(--p-type-caption); color: var(--p-color-danger); overflow-wrap: anywhere; }
.config-empty { padding: var(--p-space-24) var(--p-space-12); text-align: center; font: var(--p-type-caption); color: var(--p-color-text-secondary); }
@media (prefers-reduced-motion: reduce) { .config-group { transition: none; } }
</style>
