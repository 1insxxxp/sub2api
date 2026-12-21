<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { PButton, PDialog, PFormField, PIconButton, PInlineAlert, PInput, PSelect, type Option } from '@/components/passion'
import OpsErrorLogTable from './OpsErrorLogTable.vue'
import { opsAPI, type OpsErrorListQueryParams, type OpsErrorLog } from '@/api/admin/ops'
import { extractApiErrorMessage } from '@/utils/apiError'
import { buildOpsErrorTimeParams } from '../utils/opsErrorParams'

interface Props {
  show: boolean
  timeRange: string
  customStartTime?: string | null
  customEndTime?: string | null
  platform?: string
  groupId?: number | null
  errorType: 'request' | 'upstream'
  resumeState?: boolean
}

const props = defineProps<Props>()
const emit = defineEmits<{
  (e: 'update:show', value: boolean): void
  (e: 'openErrorDetail', errorId: number): void
}>()

const { t } = useI18n()


const loading = ref(false)
const loadError = ref('')
const rows = ref<OpsErrorLog[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = ref(10)

const q = ref('')
const statusCode = ref<number | 'other' | null>(null)
const phase = ref<string>('')
const errorOwner = ref<string>('')
const viewMode = ref<'errors' | 'excluded' | 'all'>('errors')


const modalTitle = computed(() => {
  return props.errorType === 'upstream' ? t('admin.ops.errorDetails.upstreamErrors') : t('admin.ops.errorDetails.requestErrors')
})

const statusCodeSelectOptions = computed<Option<number | '' | 'other'>[]>(() => {
  const codes = [400, 401, 403, 404, 409, 422, 429, 500, 502, 503, 504, 529]
  return [
    { value: '', label: t('common.all') },
    ...codes.map((c) => ({ value: c, label: String(c) })),
    { value: 'other', label: t('admin.ops.errorDetails.statusCodeOther') || 'Other' }
  ]
})

const ownerSelectOptions = computed(() => {
  return [
    { value: '', label: t('common.all') },
    { value: 'provider', label: t('admin.ops.errorDetails.owner.provider') || 'provider' },
    { value: 'client', label: t('admin.ops.errorDetails.owner.client') || 'client' },
    { value: 'platform', label: t('admin.ops.errorDetails.owner.platform') || 'platform' }
  ]
})


const viewModeSelectOptions = computed(() => {
  return [
    { value: 'errors', label: t('admin.ops.errorDetails.viewErrors') || 'errors' },
    { value: 'excluded', label: t('admin.ops.errorDetails.viewExcluded') || 'excluded' },
    { value: 'all', label: t('common.all') }
  ]
})

const phaseSelectOptions = computed(() => {
  const options = [
    { value: '', label: t('common.all') },
    { value: 'request', label: t('admin.ops.errorDetails.phase.request') || 'request' },
    { value: 'auth', label: t('admin.ops.errorDetails.phase.auth') || 'auth' },
    { value: 'account_auth', label: t('admin.ops.errorDetails.phase.account_auth') || 'account_auth' },
    { value: 'routing', label: t('admin.ops.errorDetails.phase.routing') || 'routing' },
    { value: 'upstream', label: t('admin.ops.errorDetails.phase.upstream') || 'upstream' },
    { value: 'network', label: t('admin.ops.errorDetails.phase.network') || 'network' },
    { value: 'internal', label: t('admin.ops.errorDetails.phase.internal') || 'internal' }
  ]
  return options
})

function close() {
  emit('update:show', false)
  void nextTick(() => { if (opener?.isConnected) opener.focus({ preventScroll: true }) })
}

const sortBy = ref('created_at')
const sortOrder = ref<'asc' | 'desc'>('desc')
let requestId = 0
let loadedQuery = ''
let hasLoaded = false
let searchTimeout: ReturnType<typeof setTimeout> | undefined
let opener: HTMLElement | null = null

function clearSearch() {
  clearTimeout(searchTimeout)
  searchTimeout = undefined
}

onBeforeUnmount(() => {
  requestId++
  clearSearch()
})

function onSort(nextSortBy: string, nextSortOrder: 'asc' | 'desc') {
  sortBy.value = nextSortBy
  sortOrder.value = nextSortOrder
  applyFilters()
}

function buildParams(): OpsErrorListQueryParams {
  const params: OpsErrorListQueryParams = {
    page: page.value,
    page_size: pageSize.value,
    view: viewMode.value,
    sort_by: sortBy.value,
    sort_order: sortOrder.value,
    ...buildOpsErrorTimeParams(props.timeRange, props.customStartTime, props.customEndTime)
  }
  const platform = String(props.platform || '').trim()
  if (platform) params.platform = platform
  if (typeof props.groupId === 'number' && props.groupId > 0) params.group_id = props.groupId
  if (q.value.trim()) params.q = q.value.trim()
  if (statusCode.value === 'other') params.status_codes_other = '1'
  else if (typeof statusCode.value === 'number') params.status_codes = String(statusCode.value)
  if (phase.value.trim()) params.phase = phase.value.trim()
  if (errorOwner.value.trim()) params.error_owner = errorOwner.value.trim()
  return params
}

function queryKey() {
  return JSON.stringify([props.errorType, buildParams()])
}

async function fetchErrorLogs() {
  if (!props.show) return
  clearSearch()
  const current = ++requestId
  const query = queryKey()
  if (query !== loadedQuery) {
    rows.value = []
    total.value = 0
  }
  loading.value = true
  loadError.value = ''
  try {
    const params = buildParams()
    const res = props.errorType === 'upstream'
      ? await opsAPI.listUpstreamErrors(params)
      : await opsAPI.listRequestErrors(params)
    if (current !== requestId) return
    rows.value = res.items || []
    total.value = res.total || 0
    loadedQuery = query
    hasLoaded = true
  } catch (err) {
    if (current === requestId) loadError.value = extractApiErrorMessage(err, t('admin.ops.errorDetails.failedToLoad'))
  } finally {
    if (current === requestId) loading.value = false
  }
}

function applyFilters() {
  page.value = 1
  void fetchErrorLogs()
}
function resetFilters() {
  q.value = ''
  statusCode.value = null
  phase.value = props.errorType === 'upstream' ? 'upstream' : ''
  errorOwner.value = ''
  viewMode.value = 'errors'
  applyFilters()
}
function onSearch(value: string) {
  q.value = value
  clearSearch()
  requestId++
  loading.value = props.show
  loadError.value = ''
  rows.value = []
  total.value = 0
  if (props.show) searchTimeout = setTimeout(applyFilters, 350)
}
function onStatus(value: string | number | null) {
  statusCode.value = value === 'other' ? 'other' : typeof value === 'number' ? value : null
  applyFilters()
}
function onPhase(value: string | null) { phase.value = value || ''; applyFilters() }
function onOwner(value: string | null) { errorOwner.value = value || ''; applyFilters() }
function onView(value: string | null) {
  if (value !== 'all' && value !== 'errors' && value !== 'excluded') return
  viewMode.value = value
  applyFilters()
}
function onPage(value: number) { page.value = value; void fetchErrorLogs() }
function onPageSize(value: number) { pageSize.value = value; applyFilters() }

watch(() => [props.show, props.errorType, props.timeRange, props.customStartTime,
  props.customEndTime, props.platform, props.groupId] as const, (current, previous) => {
  if (!props.show) {
    requestId++
    loading.value = false
    clearSearch()
    return
  }
  const opening = !previous?.[0]
  if (opening && !props.resumeState) {
    const active = document.activeElement
    opener = active instanceof HTMLElement && !active.closest('dialog') ? active : null
  }
  if (opening && props.resumeState && hasLoaded && queryKey() === loadedQuery) return
  if (opening || current[1] !== previous?.[1]) {
    pageSize.value = 10
    resetFilters()
  } else {
    applyFilters()
  }
}, { immediate: true })
</script>

<template>
  <PDialog :open="show" :title="modalTitle" :close-label="t('common.close')" width="full" @close="close">
    <section class="ops-error-list" :aria-busy="loading">
      <div class="ops-error-filters">
        <PFormField v-slot="field" class="ops-error-search" :label="t('common.search')">
          <PInput :id="field.controlId" :model-value="q" type="search"
            :aria-label="t('admin.ops.errorDetails.searchPlaceholder')"
            :placeholder="t('admin.ops.errorDetails.searchPlaceholder')" @update:model-value="onSearch" />
        </PFormField>
        <PFormField v-slot="field" :label="t('admin.ops.errorDetails.statusFilter')">
          <PSelect :id="field.controlId" :label="t('admin.ops.errorDetails.statusFilter')" :model-value="statusCode ?? ''" :options="statusCodeSelectOptions" @update:model-value="onStatus" />
        </PFormField>
        <PFormField v-slot="field" :label="t('admin.ops.errorDetails.phaseFilter')">
          <PSelect :id="field.controlId" :label="t('admin.ops.errorDetails.phaseFilter')" :model-value="phase" :options="phaseSelectOptions" @update:model-value="onPhase" />
        </PFormField>
        <PFormField v-slot="field" :label="t('admin.ops.errorDetails.ownerFilter')">
          <PSelect :id="field.controlId" :label="t('admin.ops.errorDetails.ownerFilter')" :model-value="errorOwner" :options="ownerSelectOptions" @update:model-value="onOwner" />
        </PFormField>
        <PFormField v-slot="field" :label="t('admin.ops.errorDetails.viewFilter')">
          <PSelect :id="field.controlId" :label="t('admin.ops.errorDetails.viewFilter')" :model-value="viewMode" :options="viewModeSelectOptions" @update:model-value="onView" />
        </PFormField>
        <PButton data-action="reset-filters" @click="resetFilters">{{ t('common.reset') }}</PButton>
        <PIconButton icon="refresh" :label="t('common.refresh')" :loading="loading" @click="fetchErrorLogs" />
      </div>
      <PInlineAlert v-if="loadError" tone="danger" :title="loadError">
        <template #actions><PButton @click="fetchErrorLogs">{{ t('common.retry') }}</PButton></template>
      </PInlineAlert>
      <div class="ops-error-total" role="status">{{ t('admin.ops.errorDetails.total') }} {{ total }}</div>
      <OpsErrorLogTable summary-first :rows="rows" :total="total" :loading="loading" :page="page" :page-size="pageSize"
        @openErrorDetail="emit('openErrorDetail', $event)" @sort="onSort"
        @update:page="onPage" @update:pageSize="onPageSize" />
    </section>
  </PDialog>
</template>

<style scoped>
.ops-error-list { display: grid; gap: var(--p-space-16); min-width: 0; }
.ops-error-list > * { min-width: 0; }
.ops-error-filters { display: grid; grid-template-columns: minmax(220px, 2fr) repeat(4, minmax(100px, 1fr)) auto auto; align-items: end; gap: var(--p-space-8); }
.ops-error-total { color: var(--p-color-text-secondary); font: var(--p-type-label); font-variant-numeric: tabular-nums; }
@media (max-width: 1100px) {
  .ops-error-filters { grid-template-columns: repeat(4, minmax(0, 1fr)); }
  .ops-error-search { grid-column: 1 / -1; }
}
@media (max-width: 600px) {
  .ops-error-filters { grid-template-columns: repeat(2, minmax(0, 1fr)); }
  .ops-error-filters > .p-icon-button { justify-self: end; }
}
</style>
