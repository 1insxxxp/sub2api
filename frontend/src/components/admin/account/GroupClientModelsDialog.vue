<template>
  <BaseDialog :show="show" :title="t('admin.accounts.clientModels.title')" width="wide" @close="$emit('close')">
    <div class="space-y-4">
      <Select
        :model-value="selectedGroupId"
        :options="groupOptions"
        :placeholder="t('admin.accounts.clientModels.selectGroup')"
        :aria-label="t('admin.accounts.clientModels.selectGroup')"
        @update:model-value="selectGroup"
      />
      <div class="flex min-w-0 items-center gap-2">
        <label class="relative min-w-0 flex-1">
          <Icon name="search" size="sm" class="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-gray-400" />
          <input v-model="search" class="input pl-9" :aria-label="t('admin.accounts.clientModels.search')" :placeholder="t('admin.accounts.clientModels.search')" />
        </label>
        <button type="button" class="btn btn-secondary h-10 w-10 shrink-0 !p-0" :disabled="!selectedGroupId || loading" :title="t('common.refresh')" :aria-label="t('common.refresh')" @click="loadModels">
          <Icon name="refresh" size="sm" :class="{ 'animate-spin': loading }" />
        </button>
        <button type="button" class="btn btn-secondary h-10 w-10 shrink-0 !p-0" :disabled="!filteredModels.length || loading || !!error" :title="t('admin.accounts.clientModels.copyAll')" :aria-label="t('admin.accounts.clientModels.copyAll')" @click="copyToClipboard(filteredModels.join('\n'))">
          <Icon name="copy" size="sm" />
        </button>
      </div>
      <div class="flex flex-wrap items-center justify-between gap-2 text-xs text-gray-500 dark:text-dark-400">
        <div class="flex flex-wrap items-center gap-3">
          <span>{{ t('admin.accounts.clientModels.count', { count: filteredModels.length, total: models.length }) }}</span>
          <code>/v1/models</code>
        </div>
        <button v-if="running" type="button" data-test="client-probe-stop" class="btn btn-secondary min-h-11 gap-2 sm:min-h-9" @click="stopProbes">
          <Icon name="x" size="sm" />{{ t('modelProbes.stop') }}
        </button>
        <button v-else type="button" data-test="client-probe-all" class="btn btn-primary min-h-11 gap-2 sm:min-h-9" :disabled="!filteredModels.length || loading || !!error" @click="confirmBatch = true">
          <Icon name="play" size="sm" />{{ t('admin.accounts.clientModels.probeAll') }}
        </button>
      </div>
      <div v-if="confirmBatch" class="client-probe-confirm" role="alert">
        <p>{{ t('admin.accounts.clientModels.confirmCost', { count: filteredModels.length }) }}</p>
        <div class="flex shrink-0 gap-2">
          <button type="button" class="btn btn-secondary min-h-11 sm:min-h-9" @click="confirmBatch = false">{{ t('common.cancel') }}</button>
          <button type="button" data-test="client-probe-confirm" class="btn btn-primary min-h-11 sm:min-h-9" :disabled="running || !filteredModels.length" @click="startProbes(filteredModels)">{{ t('common.confirm') }}</button>
        </div>
      </div>
      <div v-if="progress.total" class="space-y-2">
        <div class="flex flex-wrap justify-between gap-2 text-xs text-gray-500 dark:text-dark-400" role="status" aria-live="polite">
          <span>{{ t('admin.accounts.clientModels.progress', progress) }}</span>
          <span>{{ t('admin.accounts.clientModels.successCount', { count: successCount }) }}</span>
        </div>
        <div class="client-probe-track" role="progressbar" :aria-label="t('modelProbes.progress')" :aria-valuenow="progress.completed" :aria-valuemin="0" :aria-valuemax="progress.total"><span :style="{ width: `${progress.completed / progress.total * 100}%` }" /></div>
      </div>
      <div class="client-models-list" :aria-busy="loading">
        <div v-if="loading" class="client-models-state" role="status">{{ t('common.loading') }}</div>
        <div v-else-if="error" class="client-models-state text-red-600 dark:text-red-400" role="alert">{{ error }}</div>
        <div v-else-if="!availableGroups.length" class="client-models-state">{{ t('admin.accounts.clientModels.noGroups') }}</div>
        <div v-else-if="!selectedGroupId" class="client-models-state">{{ t('admin.accounts.clientModels.selectGroup') }}</div>
        <div v-else-if="!filteredModels.length" class="client-models-state">{{ t(search ? 'admin.accounts.clientModels.noMatches' : 'admin.accounts.clientModels.empty') }}</div>
        <ul v-else class="divide-y divide-gray-100 dark:divide-dark-700" :aria-label="t('admin.accounts.clientModels.title')">
          <li v-for="model in filteredModels" :key="model" class="flex min-w-0 items-start gap-2 px-3 py-2">
            <div class="min-w-0 flex-1">
              <code class="block whitespace-pre-wrap break-words text-sm leading-6 text-gray-800 [overflow-wrap:anywhere] dark:text-dark-100">{{ model }}</code>
              <div v-if="probes[model]" class="mt-1 space-y-1 text-xs leading-5">
                <div class="flex flex-wrap items-center gap-x-3 gap-y-1">
                  <span :class="statusClass(probes[model].status)">{{ t(`modelProbes.status.${probes[model].status}`) }}</span>
                  <span v-if="probes[model].result" class="tabular-nums text-gray-500 dark:text-dark-400">{{ Math.max(0, Math.round(probes[model].result!.duration_ms)) }} ms</span>
                </div>
                <dl v-if="probes[model].result?.source" class="client-probe-source">
                  <dt>{{ t('admin.accounts.clientModels.account') }}</dt>
                  <dd>{{ probes[model].result!.source!.account_name || t('admin.accounts.clientModels.unnamed') }} <span class="text-gray-400">#{{ probes[model].result!.source!.account_id }}</span></dd>
                  <dt>{{ t('admin.accounts.clientModels.sourceGroup') }}</dt>
                  <dd>{{ probes[model].result!.source!.group_name }} <span class="text-gray-400">#{{ probes[model].result!.source!.group_id }}</span></dd>
                  <dt>{{ t('admin.accounts.clientModels.upstreamModel') }}</dt>
                  <dd class="font-mono">{{ probes[model].result!.source!.upstream_model || t('admin.accounts.clientModels.unknownModel') }}</dd>
                </dl>
                <p v-else-if="isFinished(probes[model].status)" class="text-gray-500 dark:text-dark-400">{{ t('admin.accounts.clientModels.noSource') }}</p>
                <p v-if="['failed', 'timeout', 'unsupported'].includes(probes[model].status)" class="text-gray-500 dark:text-dark-400">{{ t(`modelProbes.reasons.${probes[model].status}`) }}</p>
              </div>
            </div>
            <button type="button" class="client-probe-action" :disabled="running || confirmBatch" :title="`${t('admin.accounts.clientModels.probe')} ${model}`" :aria-label="`${t('admin.accounts.clientModels.probe')} ${model}`" @click="startProbes([model])">
              <Icon :name="probes[model]?.status === 'testing' ? 'refresh' : 'play'" size="sm" :class="{ 'motion-safe:animate-spin': probes[model]?.status === 'testing' }" />
            </button>
            <button type="button" class="flex h-11 w-11 shrink-0 items-center justify-center rounded text-gray-400 hover:bg-gray-100 hover:text-primary-600 focus-visible:ring-2 focus-visible:ring-primary-500 dark:hover:bg-dark-700 dark:hover:text-primary-400 sm:h-8 sm:w-8" :title="t('common.copy')" :aria-label="`${t('common.copy')} ${model}`" @click="copyToClipboard(model)">
              <Icon name="copy" size="sm" />
            </button>
          </li>
        </ul>
      </div>
      <p class="text-xs leading-5 text-gray-500 dark:text-dark-400">{{ t('admin.accounts.clientModels.scope') }}</p>
      <p class="text-xs leading-5 text-gray-500 dark:text-dark-400">{{ t('admin.accounts.clientModels.probeCost') }}</p>
    </div>
  </BaseDialog>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import BaseDialog from '@/components/common/BaseDialog.vue'
import Select from '@/components/common/Select.vue'
import Icon from '@/components/icons/Icon.vue'
import { adminAPI } from '@/api/admin'
import { useClipboard } from '@/composables/useClipboard'
import { extractApiErrorMessage } from '@/utils/apiError'
import type { AdminGroup } from '@/types'
import type { ClientModelProbeResult } from '@/api/admin/groups'

const props = defineProps<{
  show: boolean
  groups: AdminGroup[]
  initialGroupId?: number
  groupIds?: number[]
}>()
defineEmits<{ (e: 'close'): void }>()
const { t } = useI18n()
const { copyToClipboard } = useClipboard()
const selectedGroupId = ref<number | ''>('')
const models = ref<string[]>([])
const search = ref('')
const loading = ref(false)
const error = ref('')
let requestVersion = 0
let controller: AbortController | undefined
type ProbeState = ClientModelProbeResult['status'] | 'pending' | 'testing'
const probes = ref<Record<string, { status: ProbeState; result?: ClientModelProbeResult }>>(Object.create(null))
const running = ref(false)
const confirmBatch = ref(false)
const progress = ref({ completed: 0, total: 0 })
const runModels = ref<string[]>([])
const successCount = computed(() => runModels.value.filter(model => probes.value[model]?.status === 'success').length)
let probeVersion = 0
let probeController: AbortController | undefined

function isFinished(status: ProbeState) { return status !== 'pending' && status !== 'testing' }
function statusClass(status: ProbeState) {
  if (status === 'success') return 'text-emerald-600 dark:text-emerald-400'
  if (status === 'failed') return 'text-red-600 dark:text-red-400'
  if (status === 'timeout' || status === 'unsupported') return 'text-amber-600 dark:text-amber-400'
  return 'text-gray-500 dark:text-dark-400'
}

function stopProbes() {
  probeVersion++
  probeController?.abort()
  running.value = false
  confirmBatch.value = false
  for (const row of Object.values(probes.value)) {
    if (!isFinished(row.status)) row.status = 'cancelled'
  }
}

async function startProbes(targets: string[]) {
  const groupId = selectedGroupId.value
  if (running.value || loading.value || error.value || !props.show || !groupId || !targets.length) return
  const queue = [...new Set(targets)].filter(model => models.value.includes(model))
  if (!queue.length) return
  const version = ++probeVersion
  const current = () => version === probeVersion && props.show && selectedGroupId.value === groupId
  const abort = new AbortController()
  probeController = abort
  running.value = true
  confirmBatch.value = false
  progress.value = { completed: 0, total: queue.length }
  runModels.value = queue
  for (const model of queue) probes.value[model] = { status: 'pending' }
  try {
    for (const model of queue) {
      if (!current()) break
      probes.value[model] = { status: 'testing' }
      try {
        const result = await adminAPI.groups.probeClientModel(groupId, model, abort.signal)
        if (!current()) break
        probes.value[model] = { status: result.status, result }
      } catch {
        if (!current()) break
        probes.value[model] = { status: 'failed' }
      }
      progress.value.completed++
    }
  } finally {
    if (current()) running.value = false
  }
}

const availableGroups = computed(() => {
  const ids = props.groupIds
  return ids ? props.groups.filter(group => ids.includes(group.id)) : props.groups
})
const groupOptions = computed(() => availableGroups.value.map(group => ({ value: group.id, label: group.name })))
const filteredModels = computed(() => {
  const query = search.value.trim().toLowerCase()
  return query ? models.value.filter(model => model.toLowerCase().includes(query)) : models.value
})

function selectGroup(value: string | number | boolean | null) {
  const id = Number(value)
  selectedGroupId.value = availableGroups.value.some(group => group.id === id) ? id : ''
}

async function loadModels() {
  stopProbes()
  probes.value = Object.create(null)
  runModels.value = []
  progress.value = { completed: 0, total: 0 }
  const version = ++requestVersion
  controller?.abort()
  models.value = []
  error.value = ''
  loading.value = false
  if (!props.show || !selectedGroupId.value) return
  controller = new AbortController()
  loading.value = true
  try {
    const result = await adminAPI.groups.getClientModels(selectedGroupId.value, controller.signal)
    if (version === requestVersion) models.value = result
  } catch (cause) {
    if (version === requestVersion) error.value = extractApiErrorMessage(cause, t('admin.accounts.clientModels.loadFailed'))
  } finally {
    if (version === requestVersion) loading.value = false
  }
}

watch([() => props.show, () => props.initialGroupId, availableGroups], () => {
  if (!props.show) return
  if (!availableGroups.value.some(group => group.id === selectedGroupId.value)) {
    selectedGroupId.value = availableGroups.value.find(group => group.id === props.initialGroupId)?.id
      ?? availableGroups.value[0]?.id ?? ''
  }
}, { immediate: true })
watch(() => props.show, () => { search.value = '' })
watch([() => props.show, selectedGroupId], loadModels, { immediate: true })
onBeforeUnmount(() => { requestVersion++; controller?.abort(); stopProbes() })
</script>

<style scoped>
.client-models-list {
  height: min(380px, 45dvh);
  min-height: 160px;
  overflow-y: auto;
  overscroll-behavior: contain;
  border-block: 1px solid rgb(148 163 184 / 18%);
}
.client-models-state {
  display: grid;
  min-height: 160px;
  place-items: center;
  padding: 1.5rem;
  text-align: center;
  font-size: 0.875rem;
  overflow-wrap: anywhere;
}
.client-probe-confirm {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 12px;
  padding-block: 10px;
  border-block: 1px solid var(--workspace-rule, rgb(148 163 184 / 18%));
  font-size: 12px;
  line-height: 1.6;
}
.client-probe-confirm p { flex: 1 1 240px; }
.client-probe-track { height: 3px; overflow: hidden; background: rgb(148 163 184 / 16%); }
.client-probe-track span { display: block; height: 100%; background: rgb(var(--brand-rgb)); }
.client-probe-source { display: grid; grid-template-columns: auto minmax(0, 1fr); gap: 2px 12px; }
.client-probe-source dt { color: var(--workspace-muted, #6b7280); }
.client-probe-source dd { min-width: 0; overflow-wrap: anywhere; color: var(--workspace-ink, inherit); }
.client-probe-action { display: inline-flex; height: 44px; width: 44px; flex-shrink: 0; align-items: center; justify-content: center; border-radius: 4px; color: rgb(var(--brand-rgb)); }
.client-probe-action:hover:not(:disabled) { background: var(--workspace-hover, rgb(148 163 184 / 10%)); }
.client-probe-action:disabled { opacity: .4; cursor: not-allowed; }
.client-probe-action:focus-visible { outline: 2px solid rgb(var(--brand-rgb)); outline-offset: 2px; }
@media (min-width: 640px) { .client-probe-action { height: 32px; width: 32px; } }
</style>
