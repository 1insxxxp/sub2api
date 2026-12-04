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
      <form class="flex flex-wrap items-end gap-3 rounded-xl border border-slate-200 bg-white/70 p-4 dark:border-slate-700 dark:bg-slate-900/60" data-test="add-group-form" @submit.prevent="addGroup">
        <label class="min-w-56 flex-1 text-sm font-medium text-slate-700 dark:text-slate-300" for="new-group-id">
          {{ t('qqModelMonitor.newGroupLabel') }}
          <input id="new-group-id" v-model="newGroupId" data-test="new-group-id" class="form-input mt-1 w-full font-mono" :placeholder="t('qqModelMonitor.newGroupPlaceholder')" maxlength="80" />
        </label>
        <button class="btn btn-secondary min-h-11" data-test="add-group" type="submit" :disabled="!canAddGroup">{{ t('qqModelMonitor.addGroup') }}</button>
      </form>
      <article v-for="group in groups" :key="group.group_id" class="rounded-xl border border-slate-200 bg-white/70 p-4 shadow-sm dark:border-slate-700 dark:bg-slate-900/60 sm:p-5">
        <div class="flex flex-wrap items-start justify-between gap-3">
          <div>
            <h3 class="font-medium text-slate-900 dark:text-slate-100">{{ group.group_name || group.group_id }}</h3>
            <p class="mt-1 text-xs text-slate-500">{{ t('qqModelMonitor.groupId', { id: group.group_id }) }}</p>
          </div>
          <div class="flex items-center gap-3">
          <button type="button" class="btn btn-secondary min-h-11" :data-test="`remove-group-${group.group_id}`" @click="removeGroup(group.group_id)">{{ t('qqModelMonitor.removeGroup') }}</button>
          <label class="inline-flex min-h-11 items-center gap-2 text-sm">
            <input v-model="group.enabled" type="checkbox" class="h-4 w-4 rounded border-slate-300 text-primary-600 focus:ring-primary-500" :aria-label="t('qqModelMonitor.enabled', { group: group.group_name || group.group_id })">
            <span>{{ t('qqModelMonitor.enabledLabel') }}</span>
          </label>
          </div>
        </div>
        <label class="mt-4 block text-sm font-medium text-slate-700 dark:text-slate-300" :for="`models-${group.group_id}`">{{ t('qqModelMonitor.modelsLabel') }}</label>
        <textarea :id="`models-${group.group_id}`" v-model="group.modelText" rows="4" class="form-input mt-1 w-full font-mono text-sm" :placeholder="t('qqModelMonitor.modelsPlaceholder')" :disabled="!group.enabled" />
        <p class="mt-1 text-xs text-slate-500">{{ t('qqModelMonitor.modelsHint') }}</p>
        <div v-if="statusByGroup[group.group_id]" class="mt-3 space-y-2 text-xs" data-test="bot-status">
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

      <div v-if="!groups.length" class="rounded-xl border border-dashed border-slate-300 p-6 text-center text-sm text-slate-500 dark:border-slate-700">{{ t('qqModelMonitor.empty') }}</div>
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
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { getQQModelMonitorConfig, getQQModelMonitorStatus, saveQQModelMonitorConfig, type QQModelMonitorGroup, type QQModelMonitorGroupStatus } from '@/api/admin/qqModelMonitor'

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
const newGroupId = ref('')
const normalizedNewGroupId = computed(() => newGroupId.value.trim())
const canAddGroup = computed(() => /^[A-Za-z0-9_-]{1,80}$/.test(normalizedNewGroupId.value) && !groups.value.some(group => group.group_id === normalizedNewGroupId.value))
const statusByGroup = computed(() => Object.fromEntries(statuses.value.map(item => [item.group_id, item])))
const serialize = () => JSON.stringify(groups.value.map(({ group_id, enabled, modelText }) => ({ group_id, enabled, models: parseModels(modelText) })))
const dirty = computed(() => serialize() !== initial.value)
const hasInvalidGroups = computed(() => groups.value.some(group => group.enabled && parseModels(group.modelText).length === 0))

function addGroup() {
  if (!canAddGroup.value) return
  const groupId = normalizedNewGroupId.value
  groups.value.push({ group_id: groupId, group_name: '', origin: `qq_official:GroupMessage:${groupId}`, enabled: true, models: [], modelText: '' })
  newGroupId.value = ''
}
function removeGroup(groupId: string) {
  groups.value = groups.value.filter(group => group.group_id !== groupId)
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
      models: group.enabled ? parseModels(group.modelText) : [],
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
onMounted(() => { void load() })
</script>
