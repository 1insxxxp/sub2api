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
        <article v-for="group in groups" :key="group.group_id" :data-test="`group-card-${group.group_id}`" class="rounded-lg border border-slate-200 bg-white/70 p-4 shadow-sm dark:border-slate-700 dark:bg-slate-900/60 sm:p-5">
          <div class="flex flex-wrap items-start justify-between gap-3">
            <div>
              <h4 class="break-all font-medium text-slate-900 dark:text-slate-100">{{ group.group_name || group.group_id }}</h4>
              <p v-if="group.group_name" class="mt-1 break-all text-xs text-slate-500">{{ t('qqModelMonitor.groupId', { id: group.group_id }) }}</p>
            </div>
            <div class="flex items-center gap-3">
              <button type="button" class="btn btn-secondary min-h-11" :data-test="`remove-group-${group.group_id}`" @click="removeGroup(group.group_id)">{{ t('qqModelMonitor.removeGroup') }}</button>
              <label class="inline-flex min-h-11 items-center gap-2 text-sm">
                <input v-model="group.enabled" type="checkbox" class="h-4 w-4 rounded border-slate-300 text-primary-600 focus:ring-primary-500" :aria-label="t('qqModelMonitor.enabled', { group: group.group_name || group.group_id })" />
                <span>{{ t('qqModelMonitor.enabledLabel') }}</span>
              </label>
            </div>
          </div>

          <label class="mt-4 block text-sm font-medium text-slate-700 dark:text-slate-300" :for="`models-${group.group_id}`">{{ t('qqModelMonitor.modelsLabel') }}</label>
          <textarea :id="`models-${group.group_id}`" v-model="group.modelText" rows="3" class="form-input mt-1 w-full font-mono text-sm" :placeholder="t('qqModelMonitor.modelsPlaceholder')" />
          <p class="mt-1 text-xs text-slate-500">{{ t('qqModelMonitor.modelsHint') }}</p>
          <div v-if="groupModels(group).length" class="mt-3">
            <p class="text-xs font-medium text-slate-600 dark:text-slate-400">{{ group.enabled ? t('qqModelMonitor.currentModels') : t('qqModelMonitor.pausedModels') }}</p>
            <ul class="mt-2 flex flex-wrap gap-2">
              <li v-for="model in groupModels(group)" :key="model" class="inline-flex items-center gap-2 rounded-full bg-slate-100 px-3 py-1.5 font-mono text-xs text-slate-700 dark:bg-slate-800 dark:text-slate-300">
                <span>{{ model }}</span>
                <button type="button" class="rounded px-1 text-red-600 hover:bg-red-50 dark:hover:bg-red-950" :aria-label="t('qqModelMonitor.removeModel', { model })" @click="removeModel(group, model)">×</button>
              </li>
            </ul>
          </div>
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
            <select id="monitoring-group-select" v-model="selectedGroupId" data-test="monitoring-group-select" class="form-input mt-1 w-full">
              <option v-for="group in groups" :key="group.group_id" :value="group.group_id">{{ group.group_name ? group.group_name + ' · ' + group.group_id : group.group_id }}</option>
            </select>
          </label>
          <button type="button" class="btn btn-secondary min-h-11" data-test="fetch-model-catalog" :disabled="reads.has('catalog')" @click="fetchModels">
            {{ reads.has('catalog') ? t('qqModelMonitor.fetchingModels') : t('qqModelMonitor.fetchModels') }}
          </button>
        </div>
        <p v-if="catalogError" class="text-sm text-red-600 dark:text-red-400" role="alert">{{ t('qqModelMonitor.catalogError') }}</p>
        <template v-if="modelCatalog.length">
          <label class="block text-sm font-medium text-slate-700 dark:text-slate-300" for="model-catalog-search">{{ t('qqModelMonitor.searchLabel') }}</label>
          <input id="model-catalog-search" v-model="catalogSearch" data-test="model-catalog-search" type="search" class="form-input w-full" :placeholder="t('qqModelMonitor.searchPlaceholder')" />
        </template>
        <div v-if="filteredCatalogModels.length" class="grid gap-2 sm:grid-cols-2 lg:grid-cols-3">
          <label v-for="model in filteredCatalogModels" :key="model" :data-test="`catalog-model-${selectedGroupId || 'none'}-${model}`" class="flex min-h-11 items-center gap-2 rounded-lg border border-slate-200 px-3 py-2 text-sm dark:border-slate-700">
            <input v-if="selectedGroup" type="checkbox" class="h-4 w-4 shrink-0 rounded border-slate-300 text-primary-600 focus:ring-primary-500" :checked="selectedModels.has(model)" @change="toggleModel(selectedGroup, model, $event)" />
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
        <span v-if="hasInvalidGroups" class="text-sm text-red-600 dark:text-red-400">{{ t('qqModelMonitor.missingModels') }}</span>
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
import {
  fetchQQModelMonitorModels,
  getQQModelMonitorConfig,
  getQQModelMonitorStatus,
  saveQQModelMonitorConfig,
  type QQModelMonitorConfig,
  type QQModelMonitorGroup,
  type QQModelMonitorGroupStatus,
} from '@/api/admin/qqModelMonitor'

interface EditableGroup extends Omit<QQModelMonitorGroup, 'models'> { modelText: string }
type Resource = 'config' | 'status' | 'catalog'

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
const hasInvalidGroups = computed(() => groups.value.some(group => group.enabled && parseModels(group.modelText).length === 0))
const normalizedSearch = computed(() => catalogSearch.value.trim().toLocaleLowerCase())
const selectedGroup = computed(() => groups.value.find(group => group.group_id === selectedGroupId.value))
const selectedModels = computed(() => new Set(selectedGroup.value ? groupModels(selectedGroup.value) : []))
const filteredCatalogModels = computed(() => modelCatalog.value.filter(model => !normalizedSearch.value || model.toLocaleLowerCase().includes(normalizedSearch.value)))

function removeGroup(groupId: string) {
  groups.value = groups.value.filter(group => group.group_id !== groupId)
  if (selectedGroupId.value === groupId) selectedGroupId.value = groups.value[0]?.group_id || ''
}
function groupModels(group: EditableGroup) {
  return parseModels(group.modelText)
}
function updateGroupModels(group: EditableGroup, models: string[]) {
  group.modelText = [...new Set(models)].join('\n')
}
function toggleModel(group: EditableGroup, model: string, event: Event) {
  const checked = (event.target as HTMLInputElement).checked
  const selected = groupModels(group)
  updateGroupModels(group, checked ? [...selected, model] : selected.filter(item => item !== model))
}
function removeModel(group: EditableGroup, model: string) {
  updateGroupModels(group, groupModels(group).filter(item => item !== model))
}
function parseModels(value: string) {
  return [...new Set(value.split(/[\s,，;；]+/).map(item => item.trim()).filter(Boolean))]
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
  groups.value = (config.groups || []).map(({ models, ...group }) => ({ ...group, modelText: (models || []).join('\n') }))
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
      groups: groups.value.map(({ modelText, ...group }) => ({ ...group, models: parseModels(modelText) })),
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
