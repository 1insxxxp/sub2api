<template>
  <div class="space-y-4" data-test="qq-model-monitor-panel">
    <header class="space-y-1">
      <h2 id="qq-monitor-title" class="text-lg font-semibold text-slate-900 dark:text-slate-100">{{ t('qqModelMonitor.title') }}</h2>
      <i18n-t keypath="qqModelMonitor.description" tag="p" scope="global" class="text-sm text-slate-600 dark:text-slate-400">
        <template #command><code class="select-all font-mono">/设置模型监控</code></template>
      </i18n-t>
    </header>

    <div v-if="!configLoaded && !configError" class="text-sm text-slate-500" role="status">{{ t('qqModelMonitor.loading') }}</div>
    <div v-if="configError" class="flex flex-wrap items-center gap-3 text-sm text-red-600 dark:text-red-400" role="alert">
      <span>{{ t('qqModelMonitor.loadError') }}</span>
      <button v-if="!conflict && !dirty" class="btn btn-secondary min-h-11" type="button" :disabled="reads.has('config')" @click="loadConfig()">{{ t('qqModelMonitor.reload') }}</button>
    </div>

    <fieldset v-if="configLoaded" class="min-w-0 space-y-4" :disabled="saving || (conflict && reads.has('config'))" aria-labelledby="qq-monitor-title">
      <section class="space-y-3" data-test="configured-groups">
        <h3 class="text-sm font-semibold text-slate-800 dark:text-slate-200">{{ t('qqModelMonitor.groupsHeading') }}</h3>
        <article v-for="group in groups" :key="group.group_id" :data-test="`group-card-${group.group_id}`" class="monitor-group-card rounded-lg p-3.5 sm:p-4">
          <div class="flex flex-wrap items-start justify-between gap-x-4 gap-y-1">
            <div class="min-w-0 flex-1 basis-48">
              <h4 class="break-words font-semibold text-slate-900 dark:text-slate-100">{{ groupTitle(group) }}</h4>
              <details class="mt-1 text-xs text-slate-500 dark:text-slate-400">
                <summary class="w-fit cursor-pointer rounded py-2 focus-visible:outline-primary-500">{{ t('qqModelMonitor.groupDetails') }}</summary>
                <div class="grid gap-2 pb-2 pt-1">
                  <p v-if="reportedName(group)" class="break-all">{{ t('qqModelMonitor.reportedName', { name: reportedName(group) }) }}</p>
                  <p class="break-all">{{ isGroupNumber(group.group_id) ? t('qqModelMonitor.groupNumber') : t('qqModelMonitor.botGroupId') }} <code class="select-all">{{ group.group_id }}</code></p>
                  <label class="grid max-w-sm gap-1 font-medium">
                    {{ t('qqModelMonitor.groupRemark') }}
                    <input v-model.trim="group.group_remark" :data-test="'group-remark-' + group.group_id" maxlength="40" type="text" class="input min-h-11 text-sm" :placeholder="t('qqModelMonitor.remarkPlaceholder')" />
                  </label>
                </div>
              </details>
            </div>
            <div class="flex items-center gap-3">
              <button type="button" class="btn btn-secondary min-h-11" :data-test="`remove-group-${group.group_id}`" @click="removeGroup(group.group_id)">{{ t('qqModelMonitor.removeGroup') }}</button>
              <label class="inline-flex min-h-11 items-center gap-2 text-sm">
                <input v-model="group.enabled" type="checkbox" class="h-4 w-4 rounded border-slate-300 text-primary-600 focus:ring-primary-500" :aria-label="t('qqModelMonitor.enabled', { group: groupTitle(group) })" />
                <span>{{ t('qqModelMonitor.enabledLabel') }}</span>
              </label>
            </div>
          </div>

          <div class="mt-4 flex items-baseline justify-between gap-3">
            <label class="text-sm font-medium" :for="`models-${group.group_id}`">{{ t('qqModelMonitor.modelsLabel') }}</label>
            <span class="text-xs tabular-nums text-slate-500 dark:text-slate-400">{{ group.models.length }} / {{ maxModels }}</span>
          </div>
          <div class="monitor-model-editor mt-1.5">
            <ul v-if="group.models.length" :data-test="`selected-models-${group.group_id}`" class="monitor-model-tags">
              <li v-for="model in group.models" :key="model" class="monitor-model-tag">
                <code>{{ model }}</code>
                <button type="button" :aria-label="t('qqModelMonitor.removeModel', { model })" @click="removeModel(group, model)"><Icon name="x" size="xs" /></button>
              </li>
            </ul>
            <div class="flex items-center gap-2 px-2">
              <textarea :id="`models-${group.group_id}`" v-model="group.modelText" rows="1" class="monitor-model-input" :aria-describedby="`model-hint-${group.group_id}`" :placeholder="t('qqModelMonitor.modelsPlaceholder')" spellcheck="false" @paste="pasteModels(group, $event)" @keydown.enter="onModelEnter(group, $event)" />
              <button class="monitor-model-add" type="button" :disabled="!group.modelText.trim() || modelsToSave(group).length > maxModels" @click="commitModels(group)">
                <Icon name="plus" size="xs" />{{ t('qqModelMonitor.addModels') }}
              </button>
            </div>
          </div>
          <p :id="`model-hint-${group.group_id}`" class="mt-1.5 text-xs text-slate-500 dark:text-slate-400">{{ t('qqModelMonitor.modelsHint') }}</p>
          <p v-if="modelsToSave(group).length > maxModels" role="alert" class="mt-1 text-xs text-red-600 dark:text-red-400">{{ t('qqModelMonitor.modelLimit', { max: maxModels }) }}</p>
          <div v-if="statusByGroup[group.group_id]" class="mt-3 space-y-2 text-xs" :data-test="`bot-status-${group.group_id}`">
            <p class="text-slate-500">{{ t('qqModelMonitor.botStatus', { status: statusText(statusByGroup[group.group_id]), time: formatDate(statusByGroup[group.group_id].last_run_at) }) }}</p>
            <ul v-if="statusByGroup[group.group_id].model_results?.length" class="space-y-1">
              <li v-for="result in statusByGroup[group.group_id].model_results || []" :key="result.model" class="flex flex-wrap items-center gap-x-2 text-slate-600 dark:text-slate-400">
                <span :class="result.status === 'success' ? 'text-emerald-600 dark:text-emerald-400' : 'text-red-600 dark:text-red-400'">{{ t(`qqModelMonitor.modelStatus.${result.status}`) }}</span>
                <code>{{ result.model }}</code>
                <span>{{ t('qqModelMonitor.duration', { seconds: (result.duration_ms / 1000).toFixed(1) }) }}</span>
              </li>
            </ul>
          </div>
        </article>
        <div v-if="!groups.length" class="rounded-xl border border-dashed border-slate-300 p-6 text-center text-sm text-slate-500 dark:border-slate-700" data-test="empty-groups">{{ t('qqModelMonitor.empty') }}</div>
      </section>

      <section class="space-y-3" data-test="model-catalog">
        <div class="flex flex-wrap items-end justify-between gap-3">
          <div>
            <h3 class="text-sm font-semibold text-slate-800 dark:text-slate-200">{{ t('qqModelMonitor.catalogHeading') }}</h3>
            <p v-if="modelCatalog.length" class="mt-1 text-xs text-slate-500">{{ t('qqModelMonitor.catalogCount', { count: modelCatalog.length }) }}</p>
          </div>
          <label v-if="groups.length && modelCatalog.length" class="min-w-0 text-sm font-medium text-slate-700 dark:text-slate-300 sm:max-w-xs" for="monitoring-group-select">
            {{ t('qqModelMonitor.selectGroupLabel') }}
            <select id="monitoring-group-select" v-model="selectedGroupId" data-test="monitoring-group-select" class="input mt-1 min-h-11 w-full">
              <option v-for="group in groups" :key="group.group_id" :value="group.group_id">{{ groupOptions.get(group.group_id) }}</option>
            </select>
          </label>
          <button type="button" class="btn btn-secondary min-h-11" data-test="fetch-model-catalog" :disabled="reads.has('catalog')" @click="fetchModels">
            {{ reads.has('catalog') ? t('qqModelMonitor.fetchingModels') : t('qqModelMonitor.fetchModels') }}
          </button>
        </div>
        <p v-if="catalogError" class="text-sm text-red-600 dark:text-red-400" role="alert">{{ t('qqModelMonitor.catalogError') }}</p>
        <template v-if="modelCatalog.length">
          <div class="flex flex-wrap items-center gap-2">
            <label class="monitor-catalog-search" for="model-catalog-search">
              <Icon name="search" size="sm" /><span class="sr-only">{{ t('qqModelMonitor.searchLabel') }}</span>
              <input id="model-catalog-search" v-model="catalogSearch" data-test="model-catalog-search" type="search" :placeholder="t('qqModelMonitor.searchPlaceholder')" />
            </label>
            <template v-if="selectedGroup && filteredCatalogModels.length">
              <button type="button" class="monitor-model-batch" data-test="add-catalog-matches" :disabled="!addableMatches.length || catalogLimitExceeded" @click="commitModels(selectedGroup, addableMatches)">{{ t('qqModelMonitor.addMatches', { count: addableMatches.length }) }}</button>
              <button type="button" class="monitor-model-batch" data-test="remove-catalog-matches" :disabled="!removableMatchCount" @click="removeCatalogMatches(selectedGroup)">{{ t('qqModelMonitor.removeMatches', { count: removableMatchCount }) }}</button>
            </template>
          </div>
          <p v-if="catalogLimitExceeded" class="text-xs text-slate-500 dark:text-slate-400">{{ t('qqModelMonitor.filterFewer', { max: maxModels }) }}</p>
        </template>
        <div v-if="filteredCatalogModels.length" class="grid max-h-[min(24rem,50dvh)] gap-1.5 overflow-y-auto overscroll-contain p-0.5 sm:grid-cols-2 lg:grid-cols-3">
          <label v-for="model in filteredCatalogModels" :key="model" :data-test="`catalog-model-${selectedGroupId || 'none'}-${model}`" class="flex min-h-11 items-center gap-2 rounded-lg border border-slate-200 px-3 py-2 text-sm dark:border-slate-700">
            <input v-if="selectedGroup" type="checkbox" class="h-4 w-4 shrink-0 rounded border-slate-300 text-primary-600 focus:ring-primary-500" :checked="selectedModels.has(model)" :disabled="!selectedModels.has(model) && selectedModels.size >= maxModels" @change="toggleModel(selectedGroup, model, $event)" />
            <code class="break-all">{{ model }}</code>
          </label>
        </div>
        <p v-else-if="modelCatalog.length" class="text-xs text-slate-500">{{ t('qqModelMonitor.noCatalogMatches') }}</p>
        <p v-else-if="!catalogError && !reads.has('catalog')" class="text-xs text-slate-500">{{ t('qqModelMonitor.catalogEmpty') }}</p>
      </section>

      <div class="flex flex-wrap items-center gap-3">
        <button type="button" class="btn btn-primary min-h-11" :disabled="saving || conflict || !dirty || hasInvalidGroups" @click="save">
          {{ saving ? t('qqModelMonitor.saving') : t('qqModelMonitor.save') }}
        </button>
        <span v-if="saved && !dirty" class="text-sm text-emerald-600 dark:text-emerald-400" role="status">{{ t('qqModelMonitor.saved') }}</span>
        <span v-if="hasMissingModels" class="text-sm text-red-600 dark:text-red-400">{{ t('qqModelMonitor.missingModels') }}</span>
        <span v-if="saveError" class="text-sm text-red-600 dark:text-red-400" role="alert">{{ t('qqModelMonitor.saveError') }}</span>
        <template v-if="conflict">
          <span class="text-sm text-red-600 dark:text-red-400" role="alert">{{ t('qqModelMonitor.conflict') }}</span>
          <button type="button" class="btn btn-secondary min-h-11" data-test="reload-conflict" @click="loadConfig(true)">
            {{ dirty ? t('qqModelMonitor.discardAndReload') : t('qqModelMonitor.reload') }}
          </button>
        </template>
      </div>
    </fieldset>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, shallowReactive } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import {
  fetchQQModelMonitorModels,
  getQQModelMonitorConfig,
  getQQModelMonitorStatus,
  saveQQModelMonitorConfig,
  type QQModelMonitorConfig,
  type QQModelMonitorGroup,
  type QQModelMonitorGroupStatus,
} from '@/api/admin/qqModelMonitor'

interface EditableGroup extends QQModelMonitorGroup { modelText: string }
type Resource = 'config' | 'status' | 'catalog'
const maxModels = 100

const reads = shallowReactive(new Map<Resource, AbortController>())
let saveRequest: AbortController | undefined
let pollTimer: number | undefined

const { t } = useI18n()
const groups = ref<EditableGroup[]>([])
const initial = ref('[]')
const version = ref('')
const statuses = ref<QQModelMonitorGroupStatus[]>([])
const configLoaded = ref(false)
const configError = ref(false)
const conflict = ref(false)
const saving = ref(false)
const saved = ref(false)
const saveError = ref(false)
const catalogError = ref(false)
const modelCatalog = ref<string[]>([])
const catalogSearch = ref('')
const selectedGroupId = ref('')
const statusByGroup = computed(() => Object.fromEntries(statuses.value.map(item => [item.group_id, item])))
const draft = computed(() => JSON.stringify(groups.value))
const dirty = computed(() => draft.value !== initial.value)
const hasMissingModels = computed(() => groups.value.some(group => group.enabled && !modelsToSave(group).length))
const hasInvalidGroups = computed(() => hasMissingModels.value || groups.value.some(group => modelsToSave(group).length > maxModels))
const normalizedSearch = computed(() => catalogSearch.value.trim().toLocaleLowerCase())
const selectedGroup = computed(() => groups.value.find(group => group.group_id === selectedGroupId.value))
const selectedModels = computed(() => new Set(selectedGroup.value ? modelsToSave(selectedGroup.value) : []))
const filteredCatalogModels = computed(() => modelCatalog.value.filter(model => !normalizedSearch.value || model.toLocaleLowerCase().includes(normalizedSearch.value)))
const addableMatches = computed(() => filteredCatalogModels.value.filter(model => !selectedModels.value.has(model)))
const removableMatchCount = computed(() => filteredCatalogModels.value.length - addableMatches.value.length)
const catalogLimitExceeded = computed(() => !!selectedGroup.value && addableMatches.value.length > 0 && selectedModels.value.size + addableMatches.value.length > maxModels)

function reportedName(group: QQModelMonitorGroup) {
  const name = group.group_name?.trim()
  return name && name !== group.group_id ? name : ''
}
function isGroupNumber(id: string) {
  return /^\d{5,12}$/.test(id)
}
function compactGroupId(id: string) {
  return id.length > 12 ? id.slice(0, 4) + '…' + id.slice(-4) : id
}
function groupTitle(group: QQModelMonitorGroup) {
  return group.group_remark?.trim() || reportedName(group) || (isGroupNumber(group.group_id)
    ? group.group_id : t('qqModelMonitor.unnamedGroup', { id: compactGroupId(group.group_id) }))
}
const groupOptions = computed(() => {
  const titles = groups.value.map(groupTitle)
  return new Map(groups.value.map((group, index) => {
    const title = titles[index]
    const duplicate = titles.indexOf(title) !== titles.lastIndexOf(title)
    return [group.group_id, duplicate ? title + ' · ' + compactGroupId(group.group_id) + ' (#' + (index + 1) + ')' : title]
  }))
})
function removeGroup(groupId: string) {
  groups.value = groups.value.filter(group => group.group_id !== groupId)
  if (selectedGroupId.value === groupId) selectedGroupId.value = groups.value[0]?.group_id || ''
}
function modelsToSave(group: Pick<EditableGroup, 'models' | 'modelText'>, additions: string[] = []) {
  return [...new Set([...group.models, ...parseModels(group.modelText), ...additions])]
}
function commitModels(group: EditableGroup, additions: string[] = []) {
  const models = modelsToSave(group, additions)
  if (models.length > maxModels) return
  group.models = models
  group.modelText = ''
}
function onModelEnter(group: EditableGroup, event: KeyboardEvent) {
  if (event.isComposing) return
  event.preventDefault()
  commitModels(group)
}
function pasteModels(group: EditableGroup, event: ClipboardEvent) {
  const text = event.clipboardData?.getData('text/plain')
  if (!text || parseModels(text).length < 2) return
  event.preventDefault()
  const input = event.target as HTMLTextAreaElement
  group.modelText = group.modelText.slice(0, input.selectionStart) + text + group.modelText.slice(input.selectionEnd)
  commitModels(group)
}
function toggleModel(group: EditableGroup, model: string, event: Event) {
  const checked = (event.target as HTMLInputElement).checked
  if (checked) commitModels(group, [model])
  else removeModel(group, model)
}
function removeModel(group: EditableGroup, model: string) {
  removeModels(group, new Set([model]))
}
function removeCatalogMatches(group: EditableGroup) {
  removeModels(group, new Set(filteredCatalogModels.value))
}
function removeModels(group: EditableGroup, removed: Set<string>) {
  group.models = group.models.filter(model => !removed.has(model))
  group.modelText = parseModels(group.modelText).filter(model => !removed.has(model)).join(' ')
}
function parseModels(value: string) {
  return value.split(/[\s,，;；、]+/).filter(Boolean)
}
function statusText(status: QQModelMonitorGroupStatus) {
  if (!status.last_run_at) return t('qqModelMonitor.statusUnknown')
  const normalized = status.last_status === 'error' ? 'failed' : status.last_status
  return ['success', 'failed', 'partial'].includes(normalized) ? t(`qqModelMonitor.status.${normalized}`) : t('qqModelMonitor.statusUnknown')
}
function formatDate(value?: string) {
  if (!value) return t('qqModelMonitor.never')
  const date = new Date(value)
  return Number.isNaN(date.getTime()) ? t('qqModelMonitor.never') : date.toLocaleString()
}
async function read<T>(
  resource: Resource,
  request: (signal: AbortSignal) => Promise<T>,
  apply: (data: T) => void,
  onError?: () => void,
) {
  if (document.visibilityState !== 'visible' || reads.has(resource)) return
  const controller = new AbortController()
  reads.set(resource, controller)
  try {
    const data = await request(controller.signal)
    if (!controller.signal.aborted) apply(data)
  } catch {
    if (!controller.signal.aborted) onError?.()
  } finally {
    if (reads.get(resource) === controller) reads.delete(resource)
  }
}

function applyConfig(config: QQModelMonitorConfig) {
  groups.value = (config.groups || []).map(group => ({ ...group, models: group.models || [], modelText: '' }))
  if (!selectedGroup.value) selectedGroupId.value = groups.value[0]?.group_id || ''
  initial.value = draft.value
  version.value = config.version
  conflict.value = !version.value?.trim()
  configLoaded.value = true
  configError.value = false
  saveError.value = false
  saved.value = false
}

function loadConfig(discardEdits = false) {
  if (saving.value || (!discardEdits && (dirty.value || conflict.value))) return
  void read('config', getQQModelMonitorConfig, config => {
    configError.value = false
    if (configLoaded.value && !config.version?.trim()) {
      conflict.value = true
      return
    }
    // The user may have started editing while the background request was in flight.
    if (discardEdits || (!dirty.value && (!configLoaded.value || config.version !== version.value))) {
      applyConfig(config)
    }
  }, () => { configError.value = true })
}

function fetchModels() {
  void read('catalog', fetchQQModelMonitorModels, models => {
    modelCatalog.value = [...new Set(models.map(model => model.trim()).filter(Boolean))]
    catalogError.value = false
  }, () => {
    catalogError.value = true
  })
}

function refresh() {
  loadConfig()
  void read('status', getQQModelMonitorStatus, status => { statuses.value = status.groups || [] })
}

async function save() {
  if (document.visibilityState !== 'visible' || saving.value || conflict.value || !dirty.value || hasInvalidGroups.value) return
  // A read started before this write must never replace the saved configuration.
  reads.get('config')?.abort()
  reads.delete('config')
  const controller = new AbortController()
  saveRequest = controller
  saving.value = true
  saved.value = false
  saveError.value = false
  try {
    const result = await saveQQModelMonitorConfig({
      version: version.value,
      groups: groups.value.map(({ modelText, ...group }) => ({
        ...group,
        models: modelsToSave({ models: group.models, modelText }),
      })),
    }, controller.signal)
    if (controller.signal.aborted) return
    applyConfig(result)
    saved.value = true
  } catch (error) {
    if (controller.signal.aborted) return
    if ((error as { status?: number } | null)?.status === 409) conflict.value = true
    else saveError.value = true
  } finally {
    saving.value = false
    saveRequest = undefined
  }
}

function stopReading() {
  window.clearInterval(pollTimer)
  pollTimer = undefined
  for (const controller of reads.values()) controller.abort()
  reads.clear()
}

function syncVisibility() {
  if (document.visibilityState !== 'visible') {
    stopReading()
  } else if (pollTimer === undefined) {
    refresh()
    fetchModels()
    pollTimer = window.setInterval(refresh, 15_000)
  }
}

onMounted(() => {
  document.addEventListener('visibilitychange', syncVisibility)
  syncVisibility()
})
onBeforeUnmount(() => {
  document.removeEventListener('visibilitychange', syncVisibility)
  stopReading()
  saveRequest?.abort()
})
</script>

<style scoped>
.monitor-group-card {
  border: 1px solid var(--workspace-rule);
  background: linear-gradient(135deg, var(--workspace-highlight), transparent 65%), var(--workspace-surface);
  box-shadow: var(--workspace-shadow);
}
.monitor-model-editor,
.monitor-catalog-search {
  min-width: 0;
  border: 1px solid var(--workspace-rule);
  border-radius: .5rem;
  background: linear-gradient(125deg, var(--workspace-highlight), transparent 66%), var(--workspace-control);
  box-shadow: var(--workspace-shadow);
}
.monitor-model-editor:focus-within,
.monitor-catalog-search:focus-within { outline: 2px solid var(--workspace-focus); outline-offset: 1px; }
.monitor-model-tags { display: flex; flex-wrap: wrap; gap: .3rem; max-height: 10rem; overflow-y: auto; padding: .5rem .5rem 0; }
.monitor-model-tag {
  display: inline-flex;
  align-items: center;
  gap: .125rem;
  max-width: 100%;
  padding-inline-start: .45rem;
  border: 1px solid var(--workspace-rule);
  border-radius: .375rem;
  background: var(--workspace-hover);
  color: var(--workspace-ink);
  font-size: .75rem;
}
.monitor-model-tag code { min-width: 0; overflow-wrap: anywhere; }
.monitor-model-tag button { display: grid; place-items: center; flex: none; width: 1.625rem; min-height: 1.625rem; color: var(--workspace-muted); border-radius: .25rem; }
.monitor-model-tag button:hover { background: var(--workspace-divider); color: var(--workspace-ink); }
.monitor-model-input, .monitor-catalog-search input {
  flex: 1;
  min-width: 0;
  border: 0;
  background: transparent;
  color: var(--workspace-ink);
  font-size: .875rem;
  line-height: 1.35rem;
  outline: none;
  box-shadow: none;
}
.monitor-model-input { resize: none; padding: .6rem .25rem; }
.monitor-model-add, .monitor-model-batch { display: inline-flex; align-items: center; justify-content: center; gap: .25rem; min-height: 2rem; border-radius: .375rem; padding-inline: .625rem; white-space: nowrap; font-size: .75rem; font-weight: 500; }
.monitor-model-add { color: rgb(var(--brand-rgb)); }
.monitor-model-batch { border: 1px solid var(--workspace-rule); color: var(--workspace-ink); background: var(--workspace-control); }
.monitor-model-add:enabled:hover, .monitor-model-batch:enabled:hover { background: var(--workspace-hover); }
.monitor-model-add:disabled, .monitor-model-batch:disabled { opacity: .5; }
.monitor-catalog-search { display: flex; flex: 1 1 13rem; align-items: center; gap: .5rem; padding-inline: .65rem; color: var(--workspace-muted); }
.monitor-catalog-search input { padding: .5rem 0; }
@media (max-width: 639px) {
  .monitor-catalog-search { flex-basis: 100%; }
  .monitor-model-batch { flex: 1; min-height: 2.75rem; }
}
@media (pointer: coarse) {
  .monitor-model-tag button { min-width: 2rem; min-height: 2rem; }
  .monitor-model-add, .monitor-model-batch { min-height: 2.75rem; }
}
</style>
