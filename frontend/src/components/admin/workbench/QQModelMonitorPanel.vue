<template>
  <div class="space-y-4" data-test="qq-model-monitor-panel">
    <header class="space-y-1">
      <h2 class="text-lg font-semibold text-slate-900 dark:text-slate-100">{{ t('qqModelMonitor.title') }}</h2>
      <p class="text-sm text-slate-600 dark:text-slate-400">{{ t('qqModelMonitor.description') }}</p>
    </header>

    <div v-if="loading" class="text-sm text-slate-500" role="status">{{ t('qqModelMonitor.loading') }}</div>
    <div v-else-if="error" class="flex flex-wrap items-center gap-3 text-sm text-red-600 dark:text-red-400" role="alert">
      <span>{{ error }}</span>
      <button class="btn btn-secondary min-h-11" type="button" @click="load">{{ t('qqModelMonitor.reload') }}</button>
    </div>

    <template v-else>
      <section class="space-y-3 rounded-xl border border-slate-200 bg-white/70 p-4 dark:border-slate-700 dark:bg-slate-900/60" data-test="model-catalog-controls">
        <div class="flex flex-wrap items-end gap-3">
          <label class="min-w-56 flex-1 text-sm font-medium text-slate-700 dark:text-slate-300" for="model-catalog-key">
            {{ t('qqModelMonitor.apiKeyLabel') }}
            <input id="model-catalog-key" v-model="apiKey" data-test="model-catalog-key" type="password" autocomplete="off" class="form-input mt-1 w-full font-mono" :placeholder="t('qqModelMonitor.apiKeyPlaceholder')" />
          </label>
          <button type="button" class="btn btn-secondary min-h-11" data-test="fetch-model-catalog" :disabled="!apiKey.trim() || fetchingModels" @click="fetchModels">
            {{ fetchingModels ? t('qqModelMonitor.fetchingModels') : t('qqModelMonitor.fetchModels') }}
          </button>
        </div>
        <p class="text-xs text-slate-500">{{ t('qqModelMonitor.apiKeyHint') }}</p>
        <p v-if="catalogError" class="text-sm text-red-600 dark:text-red-400" role="alert">{{ catalogError }}</p>
      </section>

      <form class="flex flex-wrap items-end gap-3 rounded-xl border border-slate-200 bg-white/70 p-4 dark:border-slate-700 dark:bg-slate-900/60" data-test="add-group-form" @submit.prevent="addGroup">
        <label class="min-w-56 flex-1 text-sm font-medium text-slate-700 dark:text-slate-300" for="new-group-id">
          {{ t('qqModelMonitor.newGroupLabel') }}
          <input id="new-group-id" v-model="newGroupId" data-test="new-group-id" class="form-input mt-1 w-full font-mono" :placeholder="t('qqModelMonitor.newGroupPlaceholder')" maxlength="80" />
        </label>
        <button class="btn btn-secondary min-h-11" data-test="add-group" type="submit" :disabled="!canAddGroup">{{ t('qqModelMonitor.addGroup') }}</button>
      </form>

      <section class="space-y-3" data-test="configured-groups">
        <h3 class="text-sm font-semibold text-slate-800 dark:text-slate-200">{{ t('qqModelMonitor.groupsHeading') }}</h3>
        <article v-for="group in groups" :key="group.group_id" :data-test="`group-card-${group.group_id}`" class="rounded-xl border border-slate-200 bg-white/70 p-4 shadow-sm dark:border-slate-700 dark:bg-slate-900/60 sm:p-5">
          <div class="flex flex-wrap items-start justify-between gap-3">
            <div>
              <h4 class="font-medium text-slate-900 dark:text-slate-100">{{ group.group_name || group.group_id }}</h4>
              <p class="mt-1 text-xs text-slate-500">{{ t('qqModelMonitor.groupId', { id: group.group_id }) }}</p>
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

      <section v-if="catalogLoaded" class="space-y-3 rounded-xl border border-slate-200 bg-white/70 p-4 dark:border-slate-700 dark:bg-slate-900/60" data-test="model-catalog">
        <div class="flex flex-wrap items-end justify-between gap-3">
          <div>
            <h3 class="text-sm font-semibold text-slate-800 dark:text-slate-200">{{ t('qqModelMonitor.catalogHeading') }}</h3>
            <p class="mt-1 text-xs text-slate-500">{{ t('qqModelMonitor.catalogCount', { count: modelCatalog.length }) }}</p>
          </div>
          <label v-if="groups.length" class="min-w-56 flex-1 text-sm font-medium text-slate-700 dark:text-slate-300 sm:max-w-xs" for="monitoring-group-select">
            {{ t('qqModelMonitor.selectGroupLabel') }}
            <select id="monitoring-group-select" v-model="selectedGroupId" data-test="monitoring-group-select" class="form-input mt-1 w-full">
              <option v-for="group in groups" :key="group.group_id" :value="group.group_id">{{ group.group_name || group.group_id }} · {{ group.group_id }}</option>
            </select>
          </label>
        </div>
        <label class="block text-sm font-medium text-slate-700 dark:text-slate-300" for="model-catalog-search">{{ t('qqModelMonitor.searchLabel') }}</label>
        <input id="model-catalog-search" v-model="catalogSearch" data-test="model-catalog-search" type="search" class="form-input w-full" :placeholder="t('qqModelMonitor.searchPlaceholder')" />
        <p v-if="!groups.length" class="text-xs text-slate-500">{{ t('qqModelMonitor.addGroupBeforeSelecting') }}</p>
        <div v-if="filteredCatalogModels.length" class="grid gap-2 sm:grid-cols-2 lg:grid-cols-3">
          <label v-for="model in filteredCatalogModels" :key="model" :data-test="`catalog-model-${selectedGroupId || 'none'}-${model}`" class="flex min-h-11 items-center gap-2 rounded-lg border border-slate-200 px-3 py-2 text-sm dark:border-slate-700">
            <input v-if="selectedGroup" type="checkbox" class="h-4 w-4 shrink-0 rounded border-slate-300 text-primary-600 focus:ring-primary-500" :checked="groupModels(selectedGroup).includes(model)" @change="toggleModel(selectedGroup, model, $event)" />
            <code class="break-all">{{ model }}</code>
          </label>
        </div>
        <p v-else class="text-xs text-slate-500">{{ t('qqModelMonitor.noCatalogMatches') }}</p>
      </section>

      <div class="flex flex-wrap items-center gap-3">
        <button type="button" class="btn btn-primary min-h-11" :disabled="saving || !dirty || hasInvalidGroups" @click="save">
          {{ saving ? t('qqModelMonitor.saving') : t('qqModelMonitor.save') }}
        </button>
        <span v-if="saved" class="text-sm text-emerald-600 dark:text-emerald-400" role="status">{{ t('qqModelMonitor.saved') }}</span>
        <span v-if="saveError" class="text-sm text-red-600 dark:text-red-400" role="alert">{{ saveError }}</span>
      </div>
    </template>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { fetchQQModelMonitorModels, getQQModelMonitorConfig, getQQModelMonitorStatus, saveQQModelMonitorConfig, type QQModelMonitorGroup, type QQModelMonitorGroupStatus } from '@/api/admin/qqModelMonitor'

interface EditableGroup extends QQModelMonitorGroup { modelText: string }
const { t } = useI18n()
const groups = ref<EditableGroup[]>([])
const initial = ref('')
const statuses = ref<QQModelMonitorGroupStatus[]>([])
const loading = ref(true)
const saving = ref(false)
const saved = ref(false)
const error = ref('')
const saveError = ref('')
const apiKey = ref('')
const fetchingModels = ref(false)
const catalogLoaded = ref(false)
const catalogError = ref('')
const modelCatalog = ref<string[]>([])
const catalogSearch = ref('')
const selectedGroupId = ref('')
const newGroupId = ref('')
const normalizedNewGroupId = computed(() => newGroupId.value.trim())
const canAddGroup = computed(() => /^[A-Za-z0-9_-]{1,80}$/.test(normalizedNewGroupId.value) && !groups.value.some(group => group.group_id === normalizedNewGroupId.value))
const statusByGroup = computed(() => Object.fromEntries(statuses.value.map(item => [item.group_id, item])))
const serialize = () => JSON.stringify(groups.value.map(({ group_id, enabled, modelText }) => ({ group_id, enabled, models: parseModels(modelText) })))
const dirty = computed(() => serialize() !== initial.value)
const hasInvalidGroups = computed(() => groups.value.some(group => group.enabled && parseModels(group.modelText).length === 0))
const normalizedSearch = computed(() => catalogSearch.value.trim().toLocaleLowerCase())
const selectedGroup = computed(() => groups.value.find(group => group.group_id === selectedGroupId.value))
const filteredCatalogModels = computed(() => modelCatalog.value.filter(model => !normalizedSearch.value || model.toLocaleLowerCase().includes(normalizedSearch.value)))

function addGroup() {
  if (!canAddGroup.value) return
  const groupId = normalizedNewGroupId.value
  groups.value.push({ group_id: groupId, group_name: '', origin: `qq_official:GroupMessage:${groupId}`, enabled: true, models: [], modelText: '' })
  selectedGroupId.value = groupId
  newGroupId.value = ''
}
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
async function fetchModels() {
  const key = apiKey.value.trim()
  if (!key || fetchingModels.value) return
  fetchingModels.value = true
  catalogError.value = ''
  modelCatalog.value = []
  catalogLoaded.value = false
  try {
    modelCatalog.value = [...new Set((await fetchQQModelMonitorModels(key)).map(model => model.trim()).filter(Boolean))]
    catalogLoaded.value = true
  } catch {
    catalogError.value = t('qqModelMonitor.catalogError')
  } finally {
    fetchingModels.value = false
  }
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
async function load() {
  loading.value = true; error.value = ''; saveError.value = ''; saved.value = false
  try {
    const config = await getQQModelMonitorConfig()
    groups.value = (config.groups || []).map(group => ({ ...group, models: group.models || [], modelText: (group.models || []).join('\n') }))
    selectedGroupId.value = groups.value[0]?.group_id || ''
    initial.value = serialize()
    try {
      statuses.value = (await getQQModelMonitorStatus()).groups || []
    } catch {
      statuses.value = []
    }
  } catch {
    error.value = t('qqModelMonitor.loadError')
  } finally {
    loading.value = false
  }
}
async function save() {
  saving.value = true; saved.value = false; saveError.value = ''
  if (hasInvalidGroups.value) {
    saveError.value = t('qqModelMonitor.missingModels')
    saving.value = false
    return
  }
  try {
    const result = await saveQQModelMonitorConfig(groups.value.map(group => ({
      group_id: group.group_id,
      origin: group.origin || `qq_official:GroupMessage:${group.group_id}`,
      enabled: group.enabled,
      models: parseModels(group.modelText),
    })))
    groups.value = (result.groups || []).map(group => ({ ...group, models: group.models || [], modelText: (group.models || []).join('\n') }))
    initial.value = serialize()
    saved.value = true
  } catch {
    saveError.value = t('qqModelMonitor.saveError')
  } finally {
    saving.value = false
  }
}
watch(apiKey, () => {
  modelCatalog.value = []
  catalogLoaded.value = false
  catalogSearch.value = ''
  catalogError.value = ''
})
onMounted(() => { void load() })
onBeforeUnmount(() => { apiKey.value = '' })
</script>
