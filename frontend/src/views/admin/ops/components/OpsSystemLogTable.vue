<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import LogRetentionSelect from './LogRetentionSelect.vue'
import { opsAPI, type OpsRuntimeLogConfig, type OpsSystemLog, type OpsSystemLogSinkHealth } from '@/api/admin/ops'
import { PBadge, PButton, PDataTable, PDialog, PFormField, PIconButton, PInlineAlert, PInput, PNumberInput, PPagination, PSelect, PSkeleton, PSwitch } from '@/components/passion'
import type { PDataTableColumn, Tone } from '@/components/passion'
import { useAppStore } from '@/stores'
import { extractApiErrorMessage } from '@/utils/apiError'

const appStore = useAppStore()
const { t } = useI18n()

const props = withDefaults(defineProps<{
  platformFilter?: string
  refreshToken?: number
}>(), {
  platformFilter: '',
  refreshToken: 0
})

const loading = ref(false)
const logsError = ref('')
const healthError = ref(false)
const healthLoaded = ref(false)
const runtimeError = ref(false)
const showFilters = ref(false)
const confirmation = ref<'cleanup' | 'reset' | null>(null)
const cleanupBusy = ref(false)
const actionError = ref('')
const runtimeSaveError = ref('')
const confirmationOpen = computed({
  get: () => confirmation.value !== null,
  set: (value: boolean) => { if (!value) confirmation.value = null }
})
const logs = ref<OpsSystemLog[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = ref(20)

const health = ref<OpsSystemLogSinkHealth>({
  queue_depth: 0,
  queue_capacity: 0,
  dropped_count: 0,
  write_failed_count: 0,
  written_count: 0,
  avg_write_delay_ms: 0
})

const runtimeLoading = ref(false)
const runtimeConfigLoaded = ref(false)
const runtimeSaving = ref(false)
const runtimeEditorVersion = ref(0)
const runtimeNumberValidity = ref<Record<string, boolean>>({})
const runtimeConfig = reactive<OpsRuntimeLogConfig>({
  level: 'info',
  persist_access_logs: false,
  enable_sampling: false,
  sampling_initial: 100,
  sampling_thereafter: 100,
  caller: true,
  stacktrace_level: 'error',
  retention_days: 30,
  request_retention_days: 90
})
const runtimeValidation = computed(() => {
  if ((['sampling_initial', 'sampling_thereafter'] as const).some(key => runtimeNumberValidity.value[key] === false ||
      !Number.isInteger(runtimeConfig[key]) || runtimeConfig[key] < 1)) {
    return t('admin.ops.systemLogs.samplingInvalid')
  }
  if (runtimeNumberValidity.value.retention_days === false || runtimeNumberValidity.value.request_retention_days === false ||
      !Number.isInteger(runtimeConfig.retention_days) || runtimeConfig.retention_days < 1 || runtimeConfig.retention_days > 3650 ||
      !Number.isInteger(runtimeConfig.request_retention_days) || runtimeConfig.request_retention_days < 0 || runtimeConfig.request_retention_days > 3650) {
    return t('admin.ops.systemLogs.retentionDaysInvalid')
  }
  return ''
})

const filters = reactive({
  time_range: '1h' as '5m' | '30m' | '1h' | '6h' | '24h' | '7d' | '30d',
  start_time: '',
  end_time: '',
  host: '',
  level: '',
  component: '',
  request_id: '',
  client_request_id: '',
  user_id: '',
  api_key_id: '',
  account_id: '',
  platform: '',
  model: '',
  q: ''
})

const runtimeLevelOptions = [
  { value: 'debug', label: 'debug' },
  { value: 'info', label: 'info' },
  { value: 'warn', label: 'warn' },
  { value: 'error', label: 'error' }
]

const stacktraceLevelOptions = [
  { value: 'none', label: 'none' },
  { value: 'error', label: 'error' },
  { value: 'fatal', label: 'fatal' }
]

const timeRangeOptions = [
  { value: '5m', label: '5m' },
  { value: '30m', label: '30m' },
  { value: '1h', label: '1h' },
  { value: '6h', label: '6h' },
  { value: '24h', label: '24h' },
  { value: '7d', label: '7d' },
  { value: '30d', label: '30d' }
]

const filterLevelOptions = computed(() => [
  { value: '', label: t('admin.ops.systemLogs.all') },
  { value: 'debug', label: 'debug' },
  { value: 'info', label: 'info' },
  { value: 'warn', label: 'warn' },
  { value: 'error', label: 'error' }
])

const levelTone = (level: string): Tone => {
  const v = String(level || '').toLowerCase()
  if (v === 'error' || v === 'fatal') return 'danger'
  if (v === 'warn' || v === 'warning') return 'warning'
  if (v === 'debug') return 'neutral'
  return 'info'
}

const filterFields = computed(() => [
  { key: 'host', label: t('admin.ops.systemLogs.host') },
  { key: 'component', label: t('admin.ops.systemLogs.component'), placeholder: t('admin.ops.systemLogs.componentPlaceholder') },
  { key: 'request_id', label: 'request_id' }, { key: 'client_request_id', label: 'client_request_id' },
  { key: 'user_id', label: 'user_id' }, { key: 'api_key_id', label: t('admin.ops.systemLogs.keyId') },
  { key: 'account_id', label: 'account_id' }, { key: 'platform', label: t('admin.ops.systemLogs.platform') },
  { key: 'model', label: t('admin.ops.systemLogs.model') }
] as const)
const activeFilters = computed(() => Object.entries(filters).filter(([key, value]) =>
  key !== 'time_range' && key !== 'q' && !!value).length)

const formatTime = (value: string) => {
  if (!value) return '-'
  const d = new Date(value)
  if (Number.isNaN(d.getTime())) return value
  return d.toLocaleString()
}

const getExtraString = (extra: Record<string, any> | undefined, key: string) => {
  if (!extra) return ''
  const v = extra[key]
  if (v == null) return ''
  if (typeof v === 'string') return v.trim()
  if (typeof v === 'number' || typeof v === 'boolean') return String(v)
  return ''
}

const formatSystemLogDetail = (row: OpsSystemLog) => {
  const parts: string[] = []
  const msg = String(row.message || '').trim()
  if (msg) parts.push(msg)

  const extra = row.extra || {}
  const statusCode = getExtraString(extra, 'status_code')
  const latencyMs = getExtraString(extra, 'latency_ms')
  const method = getExtraString(extra, 'method')
  const path = getExtraString(extra, 'path')
  const clientIP = getExtraString(extra, 'client_ip')
  const protocol = getExtraString(extra, 'protocol')

  const accessParts: string[] = []
  if (statusCode) accessParts.push(`status=${statusCode}`)
  if (latencyMs) accessParts.push(`latency_ms=${latencyMs}`)
  if (method) accessParts.push(`method=${method}`)
  if (path) accessParts.push(`path=${path}`)
  if (clientIP) accessParts.push(`ip=${clientIP}`)
  if (protocol) accessParts.push(`proto=${protocol}`)
  if (accessParts.length > 0) parts.push(accessParts.join(' '))

  const corrParts: string[] = []
  if (row.request_id) corrParts.push(`req=${row.request_id}`)
  if (row.client_request_id) corrParts.push(`client_req=${row.client_request_id}`)
  if (row.user_id != null) corrParts.push(`user=${row.user_id}`)
  if (row.api_key_id != null) corrParts.push(`key=${row.api_key_id}`)
  if (row.account_id != null) corrParts.push(`acc=${row.account_id}`)
  if (row.platform) corrParts.push(`platform=${row.platform}`)
  if (row.model) corrParts.push(`model=${row.model}`)
  if (corrParts.length > 0) parts.push(corrParts.join(' '))

  const errors = getExtraString(extra, 'errors')
  if (errors) parts.push(`errors=${errors}`)
  const err = getExtraString(extra, 'err') || getExtraString(extra, 'error')
  if (err) parts.push(`error=${err}`)

  // 用空格拼接，交给 CSS 自动换行，尽量“填满再换行”。
  return parts.join('  ')
}

const systemLogColumns = computed<PDataTableColumn<OpsSystemLog>[]>(() => [
  { key: 'created_at', label: t('admin.ops.systemLogs.time'), width: 156, minWidth: 132, maxWidth: 320, mobileRole: 'identity' },
  { key: 'host', label: t('admin.ops.systemLogs.host'), width: 160, minWidth: 112, maxWidth: 480, mobileRole: 'detail' },
  { key: 'level', label: t('admin.ops.systemLogs.level'), width: 104, minWidth: 88, maxWidth: 192, mobileRole: 'status' },
  { key: 'message', label: t('admin.ops.systemLogs.logDetails'), width: 520, minWidth: 360, maxWidth: 1600, mobileRole: 'summary' }
])

const toRFC3339 = (value: string) => {
  if (!value) return undefined
  const d = new Date(value)
  if (Number.isNaN(d.getTime())) return undefined
  return d.toISOString()
}

const buildQuery = () => {
  const query: Record<string, any> = {
    page: page.value,
    page_size: pageSize.value,
    time_range: filters.time_range
  }

  if (filters.time_range === '30d') {
    query.time_range = '30d'
  }
  if (filters.start_time) query.start_time = toRFC3339(filters.start_time)
  if (filters.end_time) query.end_time = toRFC3339(filters.end_time)
  if (filters.host.trim()) query.host = filters.host.trim()
  if (filters.level.trim()) query.level = filters.level.trim()
  if (filters.component.trim()) query.component = filters.component.trim()
  if (filters.request_id.trim()) query.request_id = filters.request_id.trim()
  if (filters.client_request_id.trim()) query.client_request_id = filters.client_request_id.trim()
  if (filters.user_id.trim()) {
    const v = Number.parseInt(filters.user_id.trim(), 10)
    if (Number.isFinite(v) && v > 0) query.user_id = v
  }
  if (filters.api_key_id.trim()) {
    const v = Number.parseInt(filters.api_key_id.trim(), 10)
    if (Number.isFinite(v) && v > 0) query.api_key_id = v
  }
  if (filters.account_id.trim()) {
    const v = Number.parseInt(filters.account_id.trim(), 10)
    if (Number.isFinite(v) && v > 0) query.account_id = v
  }
  if (filters.platform.trim()) query.platform = filters.platform.trim()
  if (filters.model.trim()) query.model = filters.model.trim()
  if (filters.q.trim()) query.q = filters.q.trim()
  return query
}

let logsSequence = 0
let healthSequence = 0
let runtimeSequence = 0
let logsQuery = ''
onBeforeUnmount(() => { logsSequence++; healthSequence++; runtimeSequence++ })
const fetchLogs = async () => {
  const sequence = ++logsSequence
  const query = buildQuery()
  const queryKey = JSON.stringify(query)
  if (queryKey !== logsQuery) {
    logs.value = []
    total.value = 0
    logsQuery = queryKey
  }
  loading.value = true
  logsError.value = ''
  try {
    const res = await opsAPI.listSystemLogs(query)
    if (sequence !== logsSequence) return
    logs.value = res.items || []
    total.value = res.total || 0
  } catch (err: any) {
    if (sequence !== logsSequence) return
    logsError.value = err?.response?.data?.detail || t('admin.ops.systemLogs.loadFailed')
  } finally {
    if (sequence === logsSequence) loading.value = false
  }
}

const fetchHealth = async () => {
  const sequence = ++healthSequence
  try {
    const result = await opsAPI.getSystemLogSinkHealth()
    if (sequence !== healthSequence) return
    health.value = result
    healthLoaded.value = true
    healthError.value = false
  } catch {
    if (sequence === healthSequence) healthError.value = true
  }
}

const loadRuntimeConfig = async () => {
  if (runtimeLoading.value || runtimeSaving.value) return
  const sequence = ++runtimeSequence
  runtimeLoading.value = true
  runtimeError.value = false
  runtimeConfigLoaded.value = false
  try {
    const cfg = await opsAPI.getRuntimeLogConfig()
    if (sequence !== runtimeSequence) return
    runtimeConfig.level = cfg.level
    runtimeConfig.persist_access_logs = cfg.persist_access_logs
    runtimeConfig.enable_sampling = cfg.enable_sampling
    runtimeConfig.sampling_initial = cfg.sampling_initial
    runtimeConfig.sampling_thereafter = cfg.sampling_thereafter
    runtimeConfig.caller = cfg.caller
    runtimeConfig.stacktrace_level = cfg.stacktrace_level
    runtimeConfig.retention_days = cfg.retention_days
    runtimeConfig.request_retention_days = cfg.request_retention_days ?? 90
    runtimeNumberValidity.value = {}
    runtimeEditorVersion.value++
    runtimeConfigLoaded.value = true
  } catch {
    if (sequence === runtimeSequence) runtimeError.value = true
  } finally {
    if (sequence === runtimeSequence) runtimeLoading.value = false
  }
}

const saveRuntimeConfig = async () => {
  if (!runtimeConfigLoaded.value || runtimeLoading.value || runtimeSaving.value) return
  runtimeSaveError.value = ''
  if (runtimeValidation.value) {
    appStore.showError(runtimeValidation.value)
    runtimeSaveError.value = runtimeValidation.value
    return
  }
  runtimeSaving.value = true
  try {
    const saved = await opsAPI.updateRuntimeLogConfig({ ...runtimeConfig })
    runtimeConfig.level = saved.level
    runtimeConfig.persist_access_logs = saved.persist_access_logs
    runtimeConfig.enable_sampling = saved.enable_sampling
    runtimeConfig.sampling_initial = saved.sampling_initial
    runtimeConfig.sampling_thereafter = saved.sampling_thereafter
    runtimeConfig.caller = saved.caller
    runtimeConfig.stacktrace_level = saved.stacktrace_level
    runtimeConfig.retention_days = saved.retention_days
    runtimeConfig.request_retention_days = saved.request_retention_days ?? 90
    appStore.showSuccess(t('admin.ops.systemLogs.runtimeConfigActive'))
  } catch (err: any) {
    console.error('[OpsSystemLogTable] Failed to save runtime log config', err)
    appStore.showError(err?.response?.data?.detail || t('admin.ops.systemLogs.runtimeConfigSaveFailed'))
    runtimeSaveError.value = err?.response?.data?.detail || t('admin.ops.systemLogs.runtimeConfigSaveFailed')
  } finally {
    runtimeSaving.value = false
  }
}

const resetRuntimeConfig = async () => {
  if (runtimeSaving.value || runtimeLoading.value) return false
  runtimeSaving.value = true
  try {
    const saved = await opsAPI.resetRuntimeLogConfig()
    runtimeConfig.level = saved.level
    runtimeConfig.persist_access_logs = saved.persist_access_logs
    runtimeConfig.enable_sampling = saved.enable_sampling
    runtimeConfig.sampling_initial = saved.sampling_initial
    runtimeConfig.sampling_thereafter = saved.sampling_thereafter
    runtimeConfig.caller = saved.caller
    runtimeConfig.stacktrace_level = saved.stacktrace_level
    runtimeConfig.retention_days = saved.retention_days
    runtimeConfig.request_retention_days = saved.request_retention_days ?? 90
    runtimeConfigLoaded.value = true
    runtimeNumberValidity.value = {}
    runtimeEditorVersion.value++
    runtimeError.value = false
    runtimeSaveError.value = ''
    appStore.showSuccess(t('admin.ops.systemLogs.runtimeConfigReset'))
    await fetchHealth()
    return true
  } catch (err: any) {
    console.error('[OpsSystemLogTable] Failed to reset runtime log config', err)
    appStore.showError(err?.response?.data?.detail || t('admin.ops.systemLogs.runtimeConfigResetFailed'))
    actionError.value = err?.response?.data?.detail || t('admin.ops.systemLogs.runtimeConfigResetFailed')
    return false
  } finally {
    runtimeSaving.value = false
  }
}

const cleanupCurrentFilter = async () => {
  if (cleanupBusy.value) return
  cleanupBusy.value = true
  try {
    const payload = {
      start_time: toRFC3339(filters.start_time),
      end_time: toRFC3339(filters.end_time),
      host: filters.host.trim() || undefined,
      level: filters.level.trim() || undefined,
      component: filters.component.trim() || undefined,
      request_id: filters.request_id.trim() || undefined,
      client_request_id: filters.client_request_id.trim() || undefined,
      user_id: filters.user_id.trim() ? Number.parseInt(filters.user_id.trim(), 10) : undefined,
      api_key_id: filters.api_key_id.trim() ? Number.parseInt(filters.api_key_id.trim(), 10) : undefined,
      account_id: filters.account_id.trim() ? Number.parseInt(filters.account_id.trim(), 10) : undefined,
      platform: filters.platform.trim() || undefined,
      model: filters.model.trim() || undefined,
      q: filters.q.trim() || undefined
    }
    const res = await opsAPI.cleanupSystemLogs(payload)
    appStore.showSuccess(t('admin.ops.systemLogs.cleanupSuccess', { count: res.deleted || 0 }))
    page.value = 1
    await Promise.all([fetchLogs(), fetchHealth()])
  } catch (err: any) {
    console.error('[OpsSystemLogTable] Failed to cleanup logs', err)
    appStore.showError(
      extractApiErrorMessage(err, t('admin.ops.systemLogs.cleanupFailed'), {
        OPS_SYSTEM_LOG_CLEANUP_FILTER_REQUIRED: t('admin.ops.systemLogs.cleanupFilterRequired')
      })
    )
    actionError.value = extractApiErrorMessage(err, t('admin.ops.systemLogs.cleanupFailed'), {
      OPS_SYSTEM_LOG_CLEANUP_FILTER_REQUIRED: t('admin.ops.systemLogs.cleanupFilterRequired')
    })
    throw err
  } finally {
    cleanupBusy.value = false
  }
}

function openConfirmation(kind: 'cleanup' | 'reset') {
  if (cleanupBusy.value || runtimeSaving.value || runtimeLoading.value) return
  actionError.value = ''
  confirmation.value = kind
}

async function confirmAction() {
  if (cleanupBusy.value || runtimeSaving.value) return
  actionError.value = ''
  if (confirmation.value === 'reset') {
    if (await resetRuntimeConfig()) confirmation.value = null
  } else if (confirmation.value === 'cleanup') {
    try {
      await cleanupCurrentFilter()
      confirmation.value = null
    } catch {
      // Keep the confirmation open so its inline failure and retry remain available.
    }
  }
}

const resetFilters = () => {
  filters.time_range = '1h'
  filters.start_time = ''
  filters.end_time = ''
  filters.host = ''
  filters.level = ''
  filters.component = ''
  filters.request_id = ''
  filters.client_request_id = ''
  filters.user_id = ''
  filters.api_key_id = ''
  filters.account_id = ''
  filters.platform = props.platformFilter || ''
  filters.model = ''
  filters.q = ''
  page.value = 1
  fetchLogs()
}

watch(() => props.platformFilter, (v) => {
  if (v && !filters.platform) {
    filters.platform = v
    page.value = 1
    fetchLogs()
  }
})

watch(() => props.refreshToken, () => {
  fetchLogs()
  fetchHealth()
})

const onPageChange = (next: number) => {
  page.value = next
  fetchLogs()
}

const onPageSizeChange = (next: number) => {
  pageSize.value = next
  page.value = 1
  fetchLogs()
}

const applyFilters = () => {
  page.value = 1
  fetchLogs()
}

const hasData = computed(() => logs.value.length > 0)
const healthAvailable = computed(() => healthLoaded.value && !healthError.value)

onMounted(async () => {
  if (props.platformFilter) {
    filters.platform = props.platformFilter
  }
  await Promise.all([fetchLogs(), fetchHealth(), loadRuntimeConfig()])
})
</script>

<template>
  <section class="ops-logs" :aria-busy="loading">
    <header class="ops-logs-heading">
      <h2>{{ t('admin.ops.systemLogs.title') }}</h2>
      <PIconButton icon="refresh" :label="t('common.refresh')" :loading="loading" @click="fetchLogs(); fetchHealth()" />
    </header>
    <dl class="ops-log-metrics">
      <div><dt>{{ t('admin.ops.systemLogs.queue') }}</dt><dd>{{ healthAvailable ? `${health.queue_depth} / ${health.queue_capacity}` : '-' }}</dd></div>
      <div><dt>{{ t('admin.ops.systemLogs.written') }}</dt><dd>{{ healthAvailable ? health.written_count : '-' }}</dd></div>
      <div><dt>{{ t('admin.ops.systemLogs.dropped') }}</dt><dd><PBadge :tone="healthAvailable && health.dropped_count ? 'warning' : 'neutral'">{{ healthAvailable ? health.dropped_count : '-' }}</PBadge></dd></div>
      <div><dt>{{ t('admin.ops.systemLogs.failed') }}</dt><dd><PBadge :tone="healthAvailable && health.write_failed_count ? 'danger' : 'neutral'">{{ healthAvailable ? health.write_failed_count : '-' }}</PBadge></dd></div>
    </dl>
    <PInlineAlert v-if="healthError" tone="warning" :title="t('admin.ops.systemLogs.healthLoadFailed')"><template #actions><PButton variant="ghost" @click="fetchHealth">{{ t('common.retry') }}</PButton></template></PInlineAlert>
    <PInlineAlert v-if="healthAvailable && health.last_error" tone="danger" :title="t('admin.ops.systemLogs.latestWriteError')">{{ health.last_error }}</PInlineAlert>
    <form class="ops-log-toolbar" @submit.prevent="applyFilters">
      <PSelect v-model="filters.time_range" :options="timeRangeOptions" :label="t('admin.ops.systemLogs.timeRange')" />
      <PInput v-model="filters.q" type="search" :aria-label="t('admin.ops.systemLogs.keyword')" :placeholder="t('admin.ops.systemLogs.keywordPlaceholder')" />
      <div class="ops-log-actions">
        <PButton type="submit" variant="primary">{{ t('admin.ops.systemLogs.search') }}</PButton>
        <PButton variant="secondary" :aria-expanded="showFilters" aria-controls="ops-log-filters" @click="showFilters = !showFilters">{{ t('common.filter') }}{{ activeFilters ? ' (' + activeFilters + ')' : '' }}</PButton>
        <PIconButton icon="trash" :label="t('admin.ops.systemLogs.cleanCurrentFilters')" :disabled="cleanupBusy" @click="openConfirmation('cleanup')" />
      </div>
    </form>
    <div v-if="showFilters" id="ops-log-filters" class="ops-log-filter-panel">
      <div class="ops-log-fields">
        <PFormField v-slot="field" id="ops-log-start" :label="t('admin.ops.systemLogs.startTime')"><PInput :id="field.controlId" v-model="filters.start_time" type="datetime-local" /></PFormField>
        <PFormField v-slot="field" id="ops-log-end" :label="t('admin.ops.systemLogs.endTime')"><PInput :id="field.controlId" v-model="filters.end_time" type="datetime-local" /></PFormField>
        <PSelect v-model="filters.level" :options="filterLevelOptions" :label="t('admin.ops.systemLogs.level')" />
        <PFormField v-for="field in filterFields" :id="'ops-log-' + field.key" :key="field.key" :label="field.label"><PInput :id="'ops-log-' + field.key" v-model="filters[field.key]" :placeholder="'placeholder' in field ? field.placeholder : undefined" /></PFormField>
      </div>
      <PButton variant="ghost" @click="resetFilters">{{ t('common.reset') }}</PButton>
    </div>
    <PInlineAlert v-if="logsError" tone="danger" :title="logsError"><template #actions><PButton variant="ghost" @click="fetchLogs">{{ t('common.retry') }}</PButton></template></PInlineAlert>
    <PSkeleton v-if="loading && !hasData" height="160px" />
    <PDataTable
      v-else-if="hasData || !logsError"
      :rows="logs"
      :columns="systemLogColumns"
      row-key="id"
      :caption="t('admin.ops.systemLogs.title')"
      :empty-label="t('admin.ops.systemLogs.empty')"
      :refreshing="loading"
      density="compact"
      resizable-columns
      class="ops-log-table"
    >
      <template #cell-created_at="{ row }"><time>{{ formatTime(row.created_at) }}</time></template>
      <template #cell-host="{ row }"><span class="ops-log-host">{{ row.host || '-' }}</span></template>
      <template #cell-level="{ row }"><PBadge :tone="levelTone(row.level)">{{ row.level }}</PBadge></template>
      <template #cell-message="{ row }"><span class="ops-log-message">{{ formatSystemLogDetail(row) }}</span></template>
    </PDataTable>
    <PPagination :page="page" :page-size="pageSize" :total="total" :page-size-options="[10, 20, 50, 100]" :loading="loading" :label="t('admin.ops.systemLogs.title')" :previous-label="t('common.back')" :next-label="t('common.next')" :size-label="t('admin.ops.systemLogs.pageSize')" @update:page="onPageChange" @update:page-size="onPageSizeChange" />
    <details class="ops-log-runtime">
      <summary>{{ t('admin.ops.systemLogs.runtimeConfig') }}</summary>
      <PInlineAlert v-if="runtimeError" tone="danger" :title="t('admin.ops.systemLogs.runtimeConfigLoadFailed')"><template #actions><PButton variant="ghost" @click="loadRuntimeConfig">{{ t('common.retry') }}</PButton></template></PInlineAlert>
      <form class="ops-log-runtime-form" @submit.prevent="saveRuntimeConfig">
        <fieldset :key="runtimeEditorVersion" :disabled="runtimeLoading || runtimeSaving || !runtimeConfigLoaded" class="ops-log-fields">
          <PFormField v-slot="field" :label="t('admin.ops.systemLogs.level')"><PSelect :id="field.controlId" v-model="runtimeConfig.level" :options="runtimeLevelOptions" :label="t('admin.ops.systemLogs.level')" :disabled="runtimeLoading || runtimeSaving || !runtimeConfigLoaded" /></PFormField>
          <PFormField v-slot="field" :label="t('admin.ops.systemLogs.stacktraceThreshold')"><PSelect :id="field.controlId" v-model="runtimeConfig.stacktrace_level" :options="stacktraceLevelOptions" :label="t('admin.ops.systemLogs.stacktraceThreshold')" :disabled="runtimeLoading || runtimeSaving || !runtimeConfigLoaded" /></PFormField>
          <PFormField v-slot="field" id="ops-sampling-initial" :label="t('admin.ops.systemLogs.samplingInitial')"><PNumberInput :id="field.controlId" :model-value="Number.isFinite(runtimeConfig.sampling_initial) ? runtimeConfig.sampling_initial : null" :min="1" :precision="0" required @update:model-value="runtimeConfig.sampling_initial = $event ?? Number.NaN" @validity-change="runtimeNumberValidity.sampling_initial = $event.valid" /></PFormField>
          <PFormField v-slot="field" id="ops-sampling-thereafter" :label="t('admin.ops.systemLogs.samplingThereafter')"><PNumberInput :id="field.controlId" :model-value="Number.isFinite(runtimeConfig.sampling_thereafter) ? runtimeConfig.sampling_thereafter : null" :min="1" :precision="0" required @update:model-value="runtimeConfig.sampling_thereafter = $event ?? Number.NaN" @validity-change="runtimeNumberValidity.sampling_thereafter = $event.valid" /></PFormField>
          <LogRetentionSelect v-model="runtimeConfig.retention_days" :label="t('admin.ops.systemLogs.retentionDays')" @validity-change="runtimeNumberValidity.retention_days = $event.valid" />
          <LogRetentionSelect v-model="runtimeConfig.request_retention_days" :label="t('admin.ops.systemLogs.requestRetentionDays')" allow-forever @validity-change="runtimeNumberValidity.request_retention_days = $event.valid" />
        </fieldset>
        <div class="ops-log-switches">
          <PSwitch v-model="runtimeConfig.caller" :label="t('admin.ops.systemLogs.caller')" :disabled="runtimeLoading || runtimeSaving || !runtimeConfigLoaded" />
          <PSwitch v-model="runtimeConfig.enable_sampling" :label="t('admin.ops.systemLogs.sampling')" :disabled="runtimeLoading || runtimeSaving || !runtimeConfigLoaded" />
          <PSwitch v-model="runtimeConfig.persist_access_logs" :label="t('admin.ops.systemLogs.persistAccessLogs')" :disabled="runtimeLoading || runtimeSaving || !runtimeConfigLoaded" />
        </div>
        <p class="ops-log-hint">{{ t('admin.ops.systemLogs.persistAccessLogsHint') }}</p>
        <p class="ops-log-hint">{{ t('admin.ops.systemLogs.requestRetentionDaysHint') }}</p>
        <PInlineAlert v-if="runtimeSaveError || (runtimeConfigLoaded && runtimeValidation)" :tone="runtimeSaveError ? 'danger' : 'warning'">{{ runtimeSaveError || runtimeValidation }}</PInlineAlert>
        <div class="ops-log-actions">
          <PButton type="submit" variant="primary" :loading="runtimeSaving" :disabled="runtimeLoading || !runtimeConfigLoaded || !!runtimeValidation">{{ t('admin.ops.systemLogs.saveAndApply') }}</PButton>
          <PButton variant="secondary" :disabled="runtimeSaving || runtimeLoading" @click="openConfirmation('reset')">{{ t('admin.ops.systemLogs.resetDefaults') }}</PButton>
        </div>
      </form>
    </details>
    <PDialog v-model:open="confirmationOpen" width="narrow" :title="t(confirmation === 'cleanup' ? 'admin.ops.systemLogs.cleanCurrentFilters' : 'admin.ops.systemLogs.resetDefaults')" :close-label="t('common.close')" :dismissible="!cleanupBusy && !runtimeSaving" :close-on-backdrop="!cleanupBusy && !runtimeSaving">
      <p>{{ t(confirmation === 'cleanup' ? 'admin.ops.systemLogs.cleanupConfirm' : 'admin.ops.systemLogs.resetRuntimeConfigConfirm') }}</p>
      <PInlineAlert v-if="actionError" tone="danger">{{ actionError }}</PInlineAlert>
      <div class="ops-log-actions ops-log-confirm">
        <PButton variant="secondary" :disabled="cleanupBusy || runtimeSaving" @click="confirmationOpen = false">{{ t('common.cancel') }}</PButton>
        <PButton :variant="confirmation === 'cleanup' ? 'danger' : 'primary'" :loading="cleanupBusy || runtimeSaving" @click="confirmAction">{{ t('common.confirm') }}</PButton>
      </div>
    </PDialog>
  </section>
</template>

<style scoped>
.ops-logs { display: grid; grid-template-columns: minmax(0, 1fr); gap: 16px; min-width: 0; padding: 16px; border: 1px solid var(--p-color-border-subtle); border-radius: var(--p-radius-surface); background: var(--p-color-surface); color: var(--p-color-text); }
.ops-logs-heading { display: flex; align-items: center; justify-content: space-between; gap: 12px; }
.ops-logs-heading h2 { margin: 0; font-size: 14px; font-weight: 600; }
.ops-log-metrics { display: flex; flex-wrap: wrap; gap: 12px 24px; margin: 0; font-size: 12px; }
.ops-log-metrics > div { display: flex; align-items: center; gap: 8px; }
.ops-log-metrics dt { color: var(--p-color-text-secondary); }.ops-log-metrics dd { margin: 0; font-variant-numeric: tabular-nums; }
.ops-log-toolbar { display: grid; grid-template-columns: minmax(100px, 140px) minmax(160px, 1fr) auto; align-items: center; gap: 8px; }
.ops-log-actions { display: flex; flex-wrap: wrap; align-items: center; gap: 8px; }
.ops-log-filter-panel { display: grid; justify-items: start; gap: 12px; }
.ops-log-fields { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 12px; margin: 0; border: 0; padding: 0; min-width: 0; width: 100%; align-items: start; }
.ops-log-fields > * { min-width: 0; }
.ops-log-host { color: var(--p-color-text-secondary); font-size: 12px; overflow-wrap: anywhere; }
.ops-log-message { font-family: var(--p-font-mono); font-size: 12px; white-space: pre-wrap; overflow-wrap: anywhere; }
:global(.ops-log-table) { width: 100%; min-width: 0; }
:global(.ops-log-table table) { table-layout: fixed; width: 100%; min-width: 100%; }
:global(.ops-log-table th:first-child) { width: 170px; }
:global(.ops-log-table th:nth-child(2)) { width: 140px; }
:global(.ops-log-table th:nth-child(3)) { width: 80px; }
:global(.ops-log-table td) { vertical-align: top; }
.ops-log-runtime { border-top: 1px solid var(--p-color-border-subtle); padding-top: 8px; }
.ops-log-runtime summary { cursor: pointer; padding-block: 12px; font-size: 13px; }
.ops-log-runtime summary:focus-visible { outline: 2px solid var(--p-color-focus); outline-offset: 2px; }
.ops-log-runtime-form { display: grid; gap: 16px; padding-top: 8px; }
.ops-log-switches { display: flex; flex-wrap: wrap; gap: 12px 24px; }
.ops-log-hint { margin: 0; font-size: 12px; color: var(--p-color-text-secondary); }
.ops-log-confirm { justify-content: end; margin-top: 16px; }
@container (max-width: 700px) { .ops-log-toolbar { grid-template-columns: minmax(90px, 120px) minmax(0, 1fr); }.ops-log-toolbar .ops-log-actions { grid-column: 1 / -1; }.ops-log-fields { grid-template-columns: repeat(2, minmax(0, 1fr)); } }
@container (max-width: 400px) { .ops-log-fields { grid-template-columns: minmax(0, 1fr); } }
@media (pointer: coarse) { .ops-log-runtime summary { min-height: 44px; } }
@media (max-width: 639px) { .ops-logs { padding: 12px; } }
</style>
