<template>
  <BaseDialog :show="show" :title="t('admin.accounts.clientModels.title')" width="wide" @close="$emit('close')">
    <div class="client-models">
      <Select passion
        :model-value="selectedGroupId"
        :options="groupOptions"
        :placeholder="t('admin.accounts.clientModels.selectGroup')"
        :aria-label="t('admin.accounts.clientModels.selectGroup')"
        @update:model-value="selectGroup"
      />
      <div class="client-models-tools">
        <PSearchInput v-model="search" :label="t('admin.accounts.clientModels.search')"
          :placeholder="t('admin.accounts.clientModels.search')" :clear-label="t('common.clear')" />
        <PIconButton icon="refresh" :disabled="!selectedGroupId" :loading="loading"
          :label="t('common.refresh')" @click="loadModels" />
        <PIconButton icon="copy" :disabled="!filteredModels.length || loading || !!error"
          :label="t('admin.accounts.clientModels.copyAll')" @click="copyToClipboard(filteredModels.join('\n'))" />
      </div>
      <div class="client-models-total">
        <div>
          <span>{{ t('admin.accounts.clientModels.count', { count: filteredModels.length, total: models.length }) }}</span>
          <code>/v1/models</code>
        </div>
        <PButton v-if="running" data-test="client-probe-stop" @click="stopProbes">
          <template #leading><PIcon name="x" /></template>{{ t('modelProbes.stop') }}
        </PButton>
        <PButton v-else data-test="client-probe-all" variant="primary"
          :disabled="!filteredModels.length || loading || !!error" @click="startProbes(filteredModels)">
          <template #leading><PIcon name="play" /></template>{{ t('admin.accounts.clientModels.probeAll') }}
        </PButton>
      </div>
      <div v-if="progress.total">
        <div data-test="client-probe-summary" class="client-probe-summary" role="status" aria-live="polite">
          <strong>{{ t('admin.accounts.batchTotalCount', { count: progress.total }) }}</strong>
          <span class="probe-success">{{ t('admin.accounts.batchSuccessCount', { count: successCount }) }}</span>
          <span class="probe-failed">{{ t('admin.accounts.batchFailedCount', { count: failedCount }) }}</span>
          <span v-if="cancelledCount">{{ t('admin.accounts.batchCancelledCount', { count: cancelledCount }) }}</span>
          <span>{{ t('admin.accounts.clientModels.progress', progress) }}</span>
        </div>
        <div class="client-probe-track" role="progressbar" :aria-label="t('modelProbes.progress')"
          :aria-valuenow="progress.completed" :aria-valuemin="0" :aria-valuemax="progress.total">
          <span :style="{ width: progress.completed / progress.total * 100 + '%' }" />
        </div>
      </div>
      <div class="client-models-list" :aria-busy="loading">
        <div v-if="loading" class="client-models-state" role="status">{{ t('common.loading') }}</div>
        <div v-else-if="error" class="client-models-state probe-failed" role="alert">{{ error }}</div>
        <div v-else-if="!availableGroups.length" class="client-models-state">{{ t('admin.accounts.clientModels.noGroups') }}</div>
        <div v-else-if="!selectedGroupId" class="client-models-state">{{ t('admin.accounts.clientModels.selectGroup') }}</div>
        <div v-else-if="!filteredModels.length" class="client-models-state">{{ t(search ? 'admin.accounts.clientModels.noMatches' : 'admin.accounts.clientModels.empty') }}</div>
        <ul v-else :aria-label="t('admin.accounts.clientModels.title')">
          <li v-for="model in filteredModels" :key="model" class="client-model-row">
            <code class="min-w-0 break-words">{{ model }}</code>
            <PIconButton icon="play" :disabled="running" :loading="probes[model]?.status === 'testing'"
              :label="t('admin.accounts.clientModels.probe') + ' ' + model" @click="startProbes([model])" />
            <PIconButton icon="copy" :label="t('common.copy') + ' ' + model" @click="copyToClipboard(model)" />
            <div v-if="probes[model]" data-test="client-probe-details" class="client-probe-details">
              <PBadge :tone="statusTone(probes[model].status)">{{ t('modelProbes.status.' + probes[model].status) }}</PBadge>
              <span v-if="probes[model].result">{{ Math.max(0, Math.round(probes[model].result!.duration_ms)) }} ms</span>
              <template v-if="probes[model].result?.source">
                <span>{{ t('admin.accounts.clientModels.account') }} {{ probes[model].result!.source!.account_name || t('admin.accounts.clientModels.unnamed') }} #{{ probes[model].result!.source!.account_id }}</span>
                <span>{{ t('admin.accounts.clientModels.upstreamModel') }} {{ probes[model].result!.source!.upstream_model || t('admin.accounts.clientModels.unknownModel') }}</span>
              </template>
              <span v-else-if="isFinished(probes[model].status)">{{ t('admin.accounts.clientModels.noSource') }}</span>
              <span v-if="['failed', 'timeout', 'unsupported'].includes(probes[model].status)" data-test="client-probe-error" class="probe-failed">{{ t('modelProbes.reasons.' + probes[model].status) }}</span>
            </div>
          </li>
        </ul>
      </div>
      <div class="client-models-notes">
        <p>{{ t('admin.accounts.clientModels.scope') }}</p>
        <p>{{ t('admin.accounts.clientModels.probeCost') }}</p>
      </div>
    </div>
  </BaseDialog>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import BaseDialog from '@/components/common/BaseDialog.vue'
import Select from '@/components/common/Select.vue'
import { PBadge, PButton, PIcon, PIconButton, PSearchInput } from '@/components/passion'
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
const progress = ref({ completed: 0, total: 0 })
const runModels = ref<string[]>([])
const successCount = computed(() => runModels.value.filter(model => probes.value[model]?.status === 'success').length)
const failedCount = computed(() => runModels.value.filter(model => ['failed', 'timeout', 'unsupported'].includes(probes.value[model]?.status)).length)
const cancelledCount = computed(() => runModels.value.filter(model => probes.value[model]?.status === 'cancelled').length)
let probeVersion = 0
let probeController: AbortController | undefined

function isFinished(status: ProbeState) { return status !== 'pending' && status !== 'testing' }
function statusTone(status: ProbeState) {
  if (status === 'success') return 'success'
  if (status === 'failed') return 'danger'
  if (status === 'timeout' || status === 'unsupported') return 'warning'
  return 'neutral'
}

function stopProbes() {
  probeVersion++
  probeController?.abort()
  running.value = false
  for (const row of Object.values(probes.value)) {
    if (!isFinished(row.status)) row.status = 'cancelled'
  }
}

async function startProbes(targets: string[]) {
  const groupId = selectedGroupId.value
  if (running.value || loading.value || error.value || !props.show || !groupId || !targets.length) return
  const targetGroupId = Number(groupId)
  const queue = [...new Set(targets)].filter(model => models.value.includes(model))
  if (!queue.length) return
  const version = ++probeVersion
  const current = () => version === probeVersion && props.show && selectedGroupId.value === groupId
  const abort = new AbortController()
  probeController = abort
  running.value = true
  progress.value = { completed: 0, total: queue.length }
  runModels.value = queue
  for (const model of queue) probes.value[model] = { status: 'pending' }
  try {
    await Promise.all(queue.map(async model => {
      probes.value[model] = { status: 'testing' }
      try {
        const result = await adminAPI.groups.probeClientModel(targetGroupId, model, abort.signal)
        if (!current()) return
        probes.value[model] = { status: result.status, result }
      } catch {
        if (!current()) return
        probes.value[model] = { status: 'failed' }
      }
      progress.value.completed++
    }))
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
.client-models { display: grid; grid-template-columns: minmax(0, 1fr); gap: var(--p-space-12); font: var(--p-type-caption); color: var(--p-color-text-secondary); overflow-wrap: anywhere; font-variant-numeric: tabular-nums; }
.client-models-tools, .client-model-row { display: grid; grid-template-columns: minmax(0, 1fr) auto auto; align-items: center; gap: var(--p-space-4); }
.client-models-tools :deep(.p-query) { min-width: 0; }
.client-models-total, .client-models-total > div, .client-probe-summary, .client-probe-details { display: flex; flex-wrap: wrap; align-items: center; gap: var(--p-space-4) var(--p-space-8); }
.client-models-total { justify-content: space-between; }
.client-models-total > div { flex: 1 1 8rem; }
.client-models-list { max-height: min(380px, 45dvh); min-height: 128px; overflow-y: auto; overscroll-behavior: contain; border-block: 1px solid var(--p-color-border-subtle); }
.client-model-row { padding-block: var(--p-space-8); }
.client-model-row + .client-model-row { border-top: 1px solid var(--p-color-border-subtle); }
.client-model-row > code { color: var(--p-color-text); font-size: 13px; line-height: 20px; white-space: pre-wrap; }
.client-probe-details { grid-column: 1 / -1; min-width: 0; }
.client-probe-details > span { min-width: 0; }
.client-models-state { display: grid; min-height: 128px; place-items: center; padding: var(--p-space-16); text-align: center; }
.client-probe-track { height: 3px; margin-top: var(--p-space-8); background: var(--p-color-border-subtle); }
.client-probe-track span { display: block; height: 100%; background: var(--p-color-primary); }
.probe-success { color: var(--p-color-success); }
.probe-failed { color: var(--p-color-danger); }
.client-models-notes { display: grid; gap: var(--p-space-4); }
@media (max-width: 1023px), (pointer: coarse) {
  .client-models :deep(.p-icon-button) { min-width: var(--p-size-touch-target); min-height: var(--p-size-touch-target); }
}
</style>
