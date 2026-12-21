<template>
  <div class="model-probe-panel" data-test="model-probe-panel">
    <div class="probe-toolbar">
      <PFormField v-slot="field" id="probe-group" :label="t('modelProbes.group')">
        <PCombobox :id="field.controlId" v-model="selectedGroup" v-model:query="groupQuery" data-test="probe-group"
          :options="groupOptions" :label="t('modelProbes.group')" :placeholder="t('modelProbes.selectGroup')"
          :search-placeholder="t('modelProbes.searchGroups')" :empty-label="t('modelProbes.config.noMatchingGroups')"
          :loading-label="t('modelProbes.loading')" :disabled="checking || denied || loadingGroups" />
      </PFormField>
      <div class="p-actions">
        <PButton v-if="running" data-test="probe-stop" @click="stop">
          <template #leading><PIcon name="x" size="small" /></template>{{ t('modelProbes.stop') }}
        </PButton>
        <PButton v-else data-test="probe-all" variant="primary" :disabled="!rows.length || loadingModels || denied" @click="start(rows)">
          <template #leading><PIcon name="play" size="small" /></template>{{ t('modelProbes.probeAll') }}
        </PButton>
        <PButton data-test="probe-retry-failed" :disabled="running || !retryRows.length || denied" @click="start(retryRows)">
          {{ t('modelProbes.retryFailed') }}
        </PButton>
      </div>
    </div>
    <p class="p-help">{{ t('modelProbes.description') }}</p>
    <PInlineAlert v-if="errorKey" urgent tone="danger">
      {{ t(errorKey) }}
      <template v-if="!denied" #actions><PButton @click="reload">{{ t('modelProbes.reload') }}</PButton></template>
    </PInlineAlert>
    <div v-if="checking || loadingGroups || loadingModels" role="status">
      <span class="p-visually-hidden">{{ t(checking ? 'modelProbes.checkingAccess' : 'modelProbes.loading') }}</span>
      <PSkeleton :lines="3" shape="rect" height="var(--p-space-40)" />
    </div>
    <template v-else-if="rows.length">
      <div class="probe-summary" role="status" data-test="probe-progress">
        <span>{{ t('modelProbes.models') }} <strong>{{ rows.length }}</strong></span>
        <span>{{ t('modelProbes.completed') }} <strong>{{ completed }} / {{ rows.length }}</strong></span>
        <span>{{ t('modelProbes.status.success') }} <strong>{{ counts.success }}</strong></span>
        <span>{{ t('modelProbes.failures') }} <strong>{{ failedCount }}</strong></span>
        <span v-if="counts.cancelled">{{ t('modelProbes.status.cancelled') }} <strong>{{ counts.cancelled }}</strong></span>
      </div>
      <PProgress v-if="running || completed" :label="t('modelProbes.progress')" :value="completed" :max="rows.length" />
      <section class="probe-list" :aria-label="t('modelProbes.models')">
        <PRecordCard v-for="row in rows" :key="row.id" data-test="probe-row" :data-probe-status="row.status" :aria-label="row.id">
          <template #identity>
            <bdi>{{ row.display_name || row.id }}</bdi>
            <p v-if="row.display_name && row.display_name !== row.id" class="p-help"><bdi>{{ row.id }}</bdi></p>
          </template>
          <template #status>
            <PIconButton icon="refresh" :data-test="'probe-single-' + row.id" :disabled="running || denied"
              :label="t(isFailure(row.status) || row.status === 'cancelled' ? 'modelProbes.retry' : 'modelProbes.probe') + ' ' + row.id"
              @click="start([row])" />
          </template>
          <template #summary>
            <PStatusBadge :tone="probeTones[row.status]" :label="t('modelProbes.status.' + row.status)" />
            <span class="probe-duration"><span class="p-visually-hidden">{{ t('modelProbes.duration') }}</span>
              {{ row.duration_ms !== undefined ? Math.max(0, Math.round(row.duration_ms)) + ' ms' : '-' }}
            </span>
            <p v-if="isFailure(row.status)" class="p-help">{{ t('modelProbes.reasons.' + row.status) }}</p>
          </template>
        </PRecordCard>
      </section>
    </template>
    <PEmptyState v-else-if="!denied && !errorKey" icon="search"
      :title="t(selectedGroup ? 'modelProbes.noModels' : groups.length ? 'modelProbes.initial' : 'modelProbes.noGroups')" />
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAuthStore } from '@/stores/auth'
import { useUserSupportAccess } from '@/composables/useUserSupportAccess'
import {
  PButton, PCombobox, PEmptyState, PFormField, PIcon, PIconButton, PInlineAlert, PProgress, PRecordCard,
  PSkeleton, PStatusBadge, type Tone,
} from '@/components/passion'
import { listGroups, listModels, runProbe, type ProbeGroup, type ProbeModel, type ProbeStatus } from '@/api/admin/modelProbes'

type RowStatus = ProbeStatus | 'idle' | 'pending' | 'testing'
interface ProbeRow extends ProbeModel { status: RowStatus; duration_ms?: number }
const { t } = useI18n()
const emit = defineEmits<{ 'access-denied': [] }>()
const auth = useAuthStore()
const access = useUserSupportAccess(auth)
const selectedGroup = ref<number | null>(null)
const groupQuery = ref('')
const probeTones: Record<RowStatus, Tone> = {
  idle: 'neutral', pending: 'neutral', testing: 'brand', success: 'success', failed: 'danger',
  timeout: 'warning', unsupported: 'warning', cancelled: 'neutral',
}
const groups = ref<ProbeGroup[]>([])
const rows = ref<ProbeRow[]>([])
const checking = ref(true)
const denied = ref(false)
const loadingGroups = ref(false)
const loadingModels = ref(false)
const running = ref(false)
const errorKey = ref('')
let sessionVersion = 0
let modelVersion = 0
let runVersion = 0
let metadataController: AbortController | null = null
const controllers = new Set<AbortController>()
const identity = () => `${auth.user?.id}:${auth.user?.role}:${auth.token ?? ''}`
const groupOptions = computed(() => groups.value.map(group => ({ value: group.id, label: group.name })))
const isFailure = (status: RowStatus) => ['failed', 'timeout', 'unsupported'].includes(status)
const retryRows = computed(() => rows.value.filter(row => isFailure(row.status) || row.status === 'cancelled'))
const completed = computed(() => rows.value.filter(row => !['idle', 'pending', 'testing'].includes(row.status)).length)
const counts = computed(() => ({
  success: rows.value.filter(row => row.status === 'success').length,
  cancelled: rows.value.filter(row => row.status === 'cancelled').length,
}))
const failedCount = computed(() => rows.value.filter(row => isFailure(row.status)).length)

function isUnauthorized(error: unknown) {
  const failure = error as { status?: number; response?: { status?: number } } | null
  const status = failure?.status ?? failure?.response?.status
  return status === 401 || status === 403
}

function stop() {
  runVersion++
  controllers.forEach(controller => controller.abort())
  controllers.clear()
  rows.value.forEach(row => {
    if (row.status === 'pending' || row.status === 'testing') row.status = 'cancelled'
  })
  running.value = false
}

function revokeAccess() {
  if (denied.value) return
  stop()
  modelVersion++
  metadataController?.abort()
  denied.value = true
  loadingGroups.value = false
  loadingModels.value = false
  rows.value = []
  groups.value = []
  errorKey.value = 'modelProbes.errors.forbidden'
  access.revoke()
  emit('access-denied')
}

async function initialize() {
  const version = ++sessionVersion
  stop()
  modelVersion++
  metadataController?.abort()
  selectedGroup.value = null
  groupQuery.value = ''
  rows.value = []
  groups.value = []
  errorKey.value = ''
  denied.value = false
  checking.value = true
  loadingGroups.value = false
  loadingModels.value = false
  if (!['admin', 'sub_admin'].includes(auth.user?.role ?? '')) {
    checking.value = false
    denied.value = true
    errorKey.value = 'modelProbes.errors.forbidden'
    return
  }
  const allowed = await access.refresh()
  if (version !== sessionVersion) return
  checking.value = false
  if (!allowed) {
    revokeAccess()
    return
  }
  await reload()
}

async function reload() {
  if (denied.value) return
  if (typeof selectedGroup.value === 'number') {
    await loadModels(selectedGroup.value)
    return
  }
  const version = sessionVersion
  metadataController?.abort()
  const controller = new AbortController()
  metadataController = controller
  loadingGroups.value = true
  errorKey.value = ''
  try {
    const data = await listGroups(controller.signal)
    if (version !== sessionVersion || controller.signal.aborted) return
    groups.value = data.items
  } catch (error) {
    if (version !== sessionVersion || controller.signal.aborted) return
    if (isUnauthorized(error)) revokeAccess()
    else errorKey.value = 'modelProbes.errors.groups'
  } finally {
    if (version === sessionVersion && !controller.signal.aborted) loadingGroups.value = false
  }
}

async function loadModels(value: typeof selectedGroup.value) {
  stop()
  const version = ++modelVersion
  metadataController?.abort()
  rows.value = []
  errorKey.value = ''
  loadingModels.value = false
  if (typeof value !== 'number' || !Number.isSafeInteger(value) || value <= 0 || denied.value) return
  const controller = new AbortController()
  metadataController = controller
  loadingModels.value = true
  try {
    const data = await listModels(value, controller.signal)
    if (version !== modelVersion || controller.signal.aborted) return
    rows.value = data.items.map(model => ({ id: model.id, display_name: model.display_name, status: 'idle' }))
  } catch (error) {
    if (version !== modelVersion || controller.signal.aborted) return
    if (isUnauthorized(error)) revokeAccess()
    else errorKey.value = 'modelProbes.errors.models'
  } finally {
    if (version === modelVersion && !controller.signal.aborted) loadingModels.value = false
  }
}
watch(selectedGroup, loadModels)

async function start(items: ProbeRow[]) {
  if (running.value || denied.value || checking.value || loadingModels.value || typeof selectedGroup.value !== 'number') return
  const queue = [...items]
  if (!queue.length) return
  const version = ++runVersion
  const groupId = selectedGroup.value
  const actor = identity()
  errorKey.value = ''
  running.value = true
  queue.forEach(row => {
    row.status = 'pending'
    row.duration_ms = undefined
  })
  let next = 0
  const current = () => version === runVersion && groupId === selectedGroup.value && actor === identity() && !denied.value
  async function worker() {
    while (current() && next < queue.length) {
      const row = queue[next++]
      row.status = 'testing'
      const controller = new AbortController()
      controllers.add(controller)
      try {
        const result = await runProbe(groupId, row.id, controller.signal)
        if (!current() || controller.signal.aborted) return
        // Never render upstream text; bind terminal status to the requested public identity.
        const matches = result.group_id === groupId && result.model === row.id
        const terminal = ['success', 'failed', 'timeout', 'cancelled', 'unsupported'].includes(result.status)
        row.status = matches && terminal ? result.status : 'failed'
        row.duration_ms = matches && Number.isFinite(result.duration_ms) && result.duration_ms >= 0
          ? result.duration_ms
          : undefined
      } catch (error) {
        if (!current() || controller.signal.aborted) return
        if (isUnauthorized(error)) {
          revokeAccess()
          return
        }
        row.status = (error as { code?: string } | null)?.code === 'ECONNABORTED' ? 'timeout' : 'failed'
      } finally {
        controllers.delete(controller)
      }
    }
  }
  await Promise.all(Array.from({ length: Math.min(3, queue.length) }, worker))
  if (current()) running.value = false
}

watch(identity, initialize, { immediate: true })
watch(access.canAccess, value => {
  if (!checking.value && !value && !denied.value) revokeAccess()
})
onBeforeUnmount(() => {
  sessionVersion++
  modelVersion++
  stop()
  metadataController?.abort()
})
</script>

<style scoped>
.model-probe-panel { container: model-probes / inline-size; display: grid; min-width: 0; grid-template-columns: minmax(0, 1fr); gap: var(--p-space-16); }
.probe-toolbar, .probe-summary { display: flex; flex-wrap: wrap; align-items: end; gap: var(--p-space-12); }
.probe-toolbar .p-field { flex: 1 1 18rem; max-width: var(--p-layout-search-max); min-width: 0; }
.probe-toolbar .p-actions { margin-inline-start: auto; }
.probe-summary { border-top: 1px solid var(--p-color-border-subtle); padding-top: var(--p-space-16); font: var(--p-type-label); color: var(--p-color-text-secondary); }
.probe-summary strong { color: var(--p-color-text); }
.probe-list { display: grid; gap: var(--p-space-12); grid-template-columns: repeat(auto-fit, minmax(min(100%, 18rem), 1fr)); }
.probe-list .p-record { background: var(--p-color-surface); align-content: start; min-width: 0; padding-block: var(--p-space-12); }
.probe-list .p-help { grid-column: 1 / -1; }
.probe-duration { text-align: end; font: var(--p-type-label); }
@container model-probes (max-width: 580px) {
  .probe-toolbar .p-field { max-width: none; flex-basis: 100%; }
  .probe-toolbar .p-actions { margin-inline-start: 0; }
  .probe-toolbar .p-button { flex: auto; }
}
</style>
