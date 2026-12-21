<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, ref, watch } from 'vue'
import { useMediaQuery } from '@vueuse/core'
import { useI18n } from 'vue-i18n'
import { PBadge, PButton, PDialog, PEmptyState, PIconButton, PInlineAlert, PPagination, PRecordCard, PSkeleton, PTable } from '@/components/passion'
import { useClipboard } from '@/composables/useClipboard'
import { useAppStore } from '@/stores'
import { opsAPI, type OpsRequestDetailsParams, type OpsRequestDetail } from '@/api/admin/ops'
import { parseTimeRangeMinutes, formatDateTime } from '../utils/opsFormatters'
import { getAccountNameMap } from '../utils/accountNameMap'
import { extractApiErrorMessage } from '@/utils/apiError'
import { getConfiguredTablePageSizeOptions } from '@/utils/tablePreferences'

export interface OpsRequestDetailsPreset {
  title: string
  kind?: OpsRequestDetailsParams['kind']
  sort?: OpsRequestDetailsParams['sort']
  min_duration_ms?: number
  max_duration_ms?: number
}
const props = defineProps<{
  modelValue: boolean
  timeRange: string
  preset: OpsRequestDetailsPreset
  platform?: string
  groupId?: number | null
  resumeState?: boolean
}>()
const emit = defineEmits<{ 'update:modelValue': [value: boolean]; openErrorDetail: [errorId: number] }>()
const { t } = useI18n()
const appStore = useAppStore()
const { copyToClipboard } = useClipboard()
const isDesktopViewport = useMediaQuery('(min-width: 768px)')
const loading = ref(false)
const loadError = ref('')
const nameError = ref('')
const items = ref<OpsRequestDetail[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = ref(10)
const pageSizes = getConfiguredTablePageSizeOptions()
const accountNameById = ref<Map<number, string>>(new Map())
const title = computed(() => props.preset.title || t('admin.ops.requestDetails.title'))
const showTTFT = computed(() => props.preset.sort === 'ttft_desc')
const latencyLabel = computed(() => t(showTTFT.value ? 'admin.ops.ttftLabel' : 'admin.ops.requestDetails.table.duration'))
let requestId = 0
let nameRequestId = 0
let loadedQuery = ''
let hasLoaded = false
let opener: HTMLElement | null = null
onBeforeUnmount(() => { requestId++; nameRequestId++ })

function close() {
  emit('update:modelValue', false)
  void nextTick(() => { if (opener?.isConnected) opener.focus({ preventScroll: true }) })
}
function formatLatency(row: OpsRequestDetail): string {
  const value = showTTFT.value ? row.first_token_ms : row.duration_ms
  return typeof value === 'number' ? `${value} ms` : '-'
}
const rangeLabel = computed(() => {
  const minutes = parseTimeRangeMinutes(props.timeRange)
  return minutes >= 60
    ? t('admin.ops.requestDetails.rangeHours', { n: Math.round(minutes / 60) })
    : t('admin.ops.requestDetails.rangeMinutes', { n: minutes })
})
function buildTimeParams(): Pick<OpsRequestDetailsParams, 'start_time' | 'end_time'> {
  const minutes = parseTimeRangeMinutes(props.timeRange)
  const endTime = new Date()
  return { start_time: new Date(endTime.getTime() - minutes * 60 * 1000).toISOString(), end_time: endTime.toISOString() }
}
function queryKey() {
  return JSON.stringify([props.timeRange, props.platform, props.groupId, props.preset.kind,
    props.preset.sort, props.preset.min_duration_ms, props.preset.max_duration_ms, page.value, pageSize.value])
}
async function fetchData() {
  if (!props.modelValue) return
  const current = ++requestId
  const query = queryKey()
  if (query !== loadedQuery) { items.value = []; total.value = 0 }
  loading.value = true
  loadError.value = ''
  nameError.value = ''
  try {
    const params: OpsRequestDetailsParams = {
      ...buildTimeParams(), page: page.value, page_size: pageSize.value,
      kind: props.preset.kind ?? 'all', sort: props.preset.sort ?? 'created_at_desc'
    }
    const platform = (props.platform || '').trim()
    if (platform) params.platform = platform
    if (typeof props.groupId === 'number' && props.groupId > 0) params.group_id = props.groupId
    if (typeof props.preset.min_duration_ms === 'number') params.min_duration_ms = props.preset.min_duration_ms
    if (typeof props.preset.max_duration_ms === 'number') params.max_duration_ms = props.preset.max_duration_ms
    const result = await opsAPI.listRequestDetails(params)
    if (current !== requestId) return
    items.value = result.items || []
    total.value = result.total || 0
    loadedQuery = query
    hasLoaded = true
    void refreshAccountNames()
  } catch (error) {
    if (current === requestId) loadError.value = extractApiErrorMessage(error, t('admin.ops.requestDetails.failedToLoad'))
  } finally {
    if (current === requestId) loading.value = false
  }
}

watch(() => [props.modelValue, props.timeRange, props.platform, props.groupId, props.preset.kind,
  props.preset.sort, props.preset.min_duration_ms, props.preset.max_duration_ms] as const, (_, previous) => {
  if (!props.modelValue) { requestId++; nameRequestId++; loading.value = false; return }
  const opening = !previous?.[0]
  if (opening && !props.resumeState) {
    const active = document.activeElement
    opener = active instanceof HTMLElement && !active.closest('dialog') ? active : null
  }
  if (opening && props.resumeState && hasLoaded && queryKey() === loadedQuery) return
  page.value = 1
  if (opening) pageSize.value = 10
  void fetchData()
}, { immediate: true })

function handlePageChange(next: number) { page.value = next; void fetchData() }
function handlePageSizeChange(next: number) { pageSize.value = next; page.value = 1; void fetchData() }
async function handleCopyRequestId(id: string) {
  const ok = await copyToClipboard(id, t('admin.ops.requestDetails.requestIdCopied'))
  if (!ok) appStore.showWarning(t('admin.ops.requestDetails.copyFailed'))
}
function openErrorDetail(id: number | null | undefined) { if (id) emit('openErrorDetail', id) }

// Request rows only contain account IDs. Reuse the lite account-name cache.
async function refreshAccountNames() {
  const current = ++nameRequestId
  const dataRequest = requestId
  nameError.value = ''
  const ids = items.value.map(row => row.account_id).filter((id): id is number => typeof id === 'number' && id > 0)
  if (!ids.length) return
  try {
    let names = await getAccountNameMap()
    if (ids.some(id => !names.has(id))) names = await getAccountNameMap(true)
    if (current === nameRequestId && dataRequest === requestId) accountNameById.value = names
  } catch (error) {
    if (current === nameRequestId && dataRequest === requestId) nameError.value = extractApiErrorMessage(error, t('admin.ops.requestDetails.accountNamesFailed'))
  }
}
function accountLabel(row: OpsRequestDetail): string {
  const id = row.account_id
  return typeof id === 'number' && id > 0 ? accountNameById.value.get(id) || `#${id}` : '-'
}
</script>

<template>
  <PDialog :open="modelValue" :title="title" :close-label="t('common.close')" width="full" @close="close">
    <section class="ops-request-details" :aria-busy="loading">
      <header class="ops-request-toolbar">
        <span>{{ t('admin.ops.requestDetails.rangeLabel', { range: rangeLabel }) }}</span>
        <PIconButton icon="refresh" :label="t('common.refresh')" :loading="loading" @click="fetchData" />
      </header>
      <PInlineAlert v-if="loadError" tone="danger" :title="loadError">
        <template #actions><PButton @click="fetchData">{{ t('common.retry') }}</PButton></template>
      </PInlineAlert>
      <PInlineAlert v-if="nameError" tone="warning" :title="t('admin.ops.requestDetails.accountNamesFailed')">
        <template #actions><PButton @click="refreshAccountNames">{{ t('common.retry') }}</PButton></template>
      </PInlineAlert>
      <div v-if="loading && !items.length" class="ops-request-skeleton" role="status" :aria-label="t('common.loading')">
        <PSkeleton v-for="row in 5" :key="row" height="44px" />
      </div>
      <PEmptyState v-else-if="!items.length && !loadError" :title="t('admin.ops.requestDetails.empty')" :description="t('admin.ops.requestDetails.emptyHint')" />
      <template v-else-if="items.length">
        <PTable v-if="isDesktopViewport" :caption="title">
          <thead><tr>
            <th scope="col">{{ t('admin.ops.requestDetails.table.time') }}</th>
            <th scope="col">{{ t('admin.ops.requestDetails.table.kind') }}</th>
            <th scope="col">{{ t('admin.ops.requestDetails.table.platform') }}</th>
            <th scope="col">{{ t('admin.ops.requestDetails.table.model') }}</th>
            <th scope="col">{{ t('admin.ops.requestDetails.table.account') }}</th>
            <th scope="col" class="ops-request-number">{{ latencyLabel }}</th>
            <th scope="col" class="ops-request-number">{{ t('admin.ops.requestDetails.table.status') }}</th>
            <th scope="col">{{ t('admin.ops.requestDetails.table.requestId') }}</th>
            <th scope="col">{{ t('admin.ops.requestDetails.table.actions') }}</th>
          </tr></thead>
          <tbody><tr v-for="(row, index) in items" :key="`${row.request_id}-${index}`">
            <td class="ops-request-time">{{ formatDateTime(row.created_at) }}</td>
            <td><PBadge :tone="row.kind === 'error' ? 'danger' : 'success'">{{ t(`admin.ops.requestDetails.kind.${row.kind}`) }}</PBadge></td>
            <td>{{ (row.platform || 'unknown').toUpperCase() }}</td>
            <td class="ops-request-text">{{ row.model || '-' }}</td>
            <td class="ops-request-text">{{ accountLabel(row) }}</td>
            <td class="ops-request-number">{{ formatLatency(row) }}</td>
            <td class="ops-request-number">{{ row.status_code ?? '-' }}</td>
            <td><div v-if="row.request_id" class="ops-request-id"><code>{{ row.request_id }}</code><PIconButton icon="copy" :label="t('admin.ops.requestDetails.copy')" @click="handleCopyRequestId(row.request_id)" /></div><span v-else>-</span></td>
            <td><PButton v-if="row.kind === 'error' && row.error_id" size="compact" @click="openErrorDetail(row.error_id)">{{ t('admin.ops.requestDetails.viewError') }}</PButton><span v-else>-</span></td>
          </tr></tbody>
        </PTable>
        <div v-else class="ops-request-records">
          <PRecordCard v-for="(row, index) in items" :key="`${row.request_id}-${index}`">
            <template #identity><strong>{{ row.model || '-' }}</strong><span class="ops-request-platform">{{ (row.platform || 'unknown').toUpperCase() }}</span></template>
            <template #status><PBadge :tone="row.kind === 'error' ? 'danger' : 'success'">{{ t(`admin.ops.requestDetails.kind.${row.kind}`) }}</PBadge></template>
            <template #summary>
              <dl><div><dt>{{ t('admin.ops.requestDetails.table.time') }}</dt><dd>{{ formatDateTime(row.created_at) }}</dd></div>
                <div><dt>{{ t('admin.ops.requestDetails.table.account') }}</dt><dd>{{ accountLabel(row) }}</dd></div>
                <div><dt>{{ latencyLabel }}</dt><dd>{{ formatLatency(row) }}</dd></div>
                <div><dt>{{ t('admin.ops.requestDetails.table.status') }}</dt><dd>{{ row.status_code ?? '-' }}</dd></div></dl>
            </template>
            <template v-if="row.request_id" #details><div class="ops-request-id"><code>{{ row.request_id }}</code><PIconButton icon="copy" :label="t('admin.ops.requestDetails.copy')" @click="handleCopyRequestId(row.request_id)" /></div></template>
            <template v-if="row.kind === 'error' && row.error_id" #actions><PButton size="compact" @click="openErrorDetail(row.error_id)">{{ t('admin.ops.requestDetails.viewError') }}</PButton></template>
          </PRecordCard>
        </div>
      </template>
      <PPagination v-if="total > 0" :page="page" :page-size="pageSize" :total="total" :page-size-options="pageSizes" :loading="loading"
        :label="t('pagination.navigation')" :previous-label="t('pagination.previous')" :next-label="t('pagination.next')"
        :size-label="t('pagination.perPage')" :page-label="n => t('pagination.goToPage', { page: n })"
        @update:page="handlePageChange" @update:page-size="handlePageSizeChange" />
    </section>
  </PDialog>
</template>

<style scoped>
.ops-request-details, .ops-request-skeleton, .ops-request-records { display: grid; gap: 16px; min-width: 0; }
.ops-request-toolbar { display: flex; align-items: center; justify-content: space-between; gap: 12px; color: var(--p-color-text-secondary); }
.ops-request-number { text-align: end; white-space: nowrap; font-variant-numeric: tabular-nums; }
.ops-request-time { white-space: nowrap; }
.ops-request-text { max-width: 240px; overflow-wrap: anywhere; }
.ops-request-id { display: flex; align-items: center; gap: 8px; min-width: 0; }
.ops-request-id code { min-width: 0; overflow-wrap: anywhere; font: var(--p-type-code); }
.ops-request-id .p-icon-button { flex: none; }
.ops-request-platform { display: block; color: var(--p-color-text-secondary); font: var(--p-type-label); }
.ops-request-records dl { display: grid; grid-column: 1 / -1; gap: 8px; margin: 0; }
.ops-request-records dl > div { display: flex; justify-content: space-between; gap: 16px; }
.ops-request-records dt { flex: none; color: var(--p-color-text-secondary); }
.ops-request-records dd { min-width: 0; margin: 0; text-align: end; overflow-wrap: anywhere; font-variant-numeric: tabular-nums; }
.ops-request-records strong { overflow-wrap: anywhere; }
</style>
