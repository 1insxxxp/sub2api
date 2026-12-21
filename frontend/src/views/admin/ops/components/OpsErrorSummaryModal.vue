<script setup lang="ts">
import { computed, onBeforeUnmount, reactive, ref, useId, watch } from 'vue'
import { useMediaQuery } from '@vueuse/core'
import { useI18n } from 'vue-i18n'
import { PBadge, PButton, PDialog, PEmptyState, PIcon, PIconButton, PInlineAlert, PPagination, PRecordCard, PSkeleton, PStat, PTable } from '@/components/passion'
import { opsAPI, type OpsErrorListQueryParams, type OpsUpstreamErrorSummary, type OpsUpstreamErrorSummaryGroup } from '@/api/admin/ops'
import { buildOpsErrorTimeParams } from '../utils/opsErrorParams'

export interface OpsErrorSummaryProps {
  show: boolean
  timeRange: string
  customStartTime?: string | null
  customEndTime?: string | null
  platform?: string
  groupId?: number | null
  filters?: OpsErrorListQueryParams
}
interface SummaryRow {
  id: number
  model: string
  userId: number | null
  userEmail: string
  accountId: number | null
  account: string
  errorType: string
  message: string
  statusCode: number
  count: number
  latestAt: string | null
}
interface AccountRows { key: string; account: string; rows: SummaryRow[]; count: number }

const props = defineProps<OpsErrorSummaryProps & { kind: 'upstream' | 'sla' }>()
const emit = defineEmits<{ close: []; openErrorDetail: [id: number] }>()
const { t } = useI18n()
const isDesktop = useMediaQuery('(min-width: 768px)')
const instanceId = useId()
const pageSize = 10
const loading = ref(false)
const hasError = ref(false)
const summary = ref<OpsUpstreamErrorSummary | null>(null)
const pages = reactive<Record<string, number>>({})
const expanded = reactive<Record<string, boolean>>({})
const prefix = computed(() => props.kind === 'sla' ? 'ops-sla-summary' : 'ops-summary')
const localePrefix = computed(() => props.kind === 'sla' ? 'slaSummary' : 'summary')
const query = computed(() => {
  const params: OpsErrorListQueryParams = { ...props.filters, ...buildOpsErrorTimeParams(props.timeRange, props.customStartTime, props.customEndTime) }
  if (props.timeRange === 'custom' && props.customStartTime && props.customEndTime) delete params.time_range
  if (props.platform) params.platform = props.platform
  if (typeof props.groupId === 'number' && props.groupId > 0) params.group_id = props.groupId
  delete params.page
  delete params.page_size
  return params
})
const queryKey = computed(() => JSON.stringify([props.kind, query.value]))
let requestId = 0
let loadedQuery = ''

function label(suffix: string) { return t(`admin.ops.errorDetails.${localePrefix.value}${suffix}`) }
function timestamp(value: string | null) { return value ? Date.parse(value) || 0 : 0 }
function formatDate(value: string | null) {
  if (!value) return '-'
  const date = new Date(value)
  return Number.isNaN(date.getTime()) ? value : date.toLocaleString()
}
function rowsForGroup(group: OpsUpstreamErrorSummaryGroup): SummaryRow[] {
  return (group.models || []).flatMap(model => (model.accounts || []).flatMap(account => (account.reasons || []).map(reason => ({
    id: reason.representative_error_id, model: model.model, userId: reason.user_id ?? null,
    userEmail: reason.user_email || '', accountId: account.account_id, account: account.account_name,
    errorType: reason.error_type, message: reason.message, statusCode: reason.status_code,
    count: reason.count, latestAt: reason.latest_at,
  })))).sort((a, b) => timestamp(b.latestAt) - timestamp(a.latestAt) || b.id - a.id)
}
const groups = computed(() => (summary.value?.groups || []).map((group, index) => {
  const key = `${group.group_id ?? 'none'}-${index}`
  const rows = rowsForGroup(group)
  const page = Math.min(Math.max(pages[key] ?? 1, 1), Math.max(1, Math.ceil(rows.length / pageSize)))
  const accounts = new Map<string, AccountRows>()
  for (const row of rows.slice((page - 1) * pageSize, page * pageSize)) {
    const accountKey = `${key}-${row.accountId ?? 'unknown'}-${row.account}`
    const current = accounts.get(accountKey)
    if (current) { current.rows.push(row); current.count += row.count }
    else accounts.set(accountKey, { key: accountKey, account: row.account || t('common.unknown'), rows: [row], count: row.count })
  }
  const notices = (group.models || []).flatMap(model => [
    ...(model.accounts_truncated ? [t('admin.ops.errorDetails.summaryAccountsTruncated', { model: model.model, count: model.total_accounts })] : []),
    ...(model.accounts || []).filter(account => account.reasons_truncated).map(account => t('admin.ops.errorDetails.summaryReasonsTruncated', {
      model: model.model, account: account.account_name || t('common.unknown'), count: account.total_reasons,
    })),
  ])
  return { ...group, key, index, page, totalRows: rows.length, accounts: [...accounts.values()], notices }
}))
function userLabel(row: SummaryRow) { return row.userEmail || (row.userId != null ? `#${row.userId}` : t('common.noData')) }
function statusTone(code: number) { return code >= 500 ? 'danger' : code >= 400 ? 'warning' : 'neutral' }
function resetPages() {
  Object.keys(pages).forEach(key => delete pages[key])
  Object.keys(expanded).forEach(key => delete expanded[key])
}
async function load() {
  if (!props.show) return
  const current = ++requestId
  const key = queryKey.value
  if (key !== loadedQuery) { summary.value = null; resetPages() }
  loading.value = true
  hasError.value = false
  try {
    const result = await (props.kind === 'sla' ? opsAPI.getSLAErrorSummary : opsAPI.getUpstreamErrorSummary)(query.value)
    if (current !== requestId) return
    summary.value = result
    loadedQuery = key
  } catch {
    if (current === requestId) hasError.value = true
  } finally {
    if (current === requestId) loading.value = false
  }
}
watch(() => [props.show, queryKey.value] as const, ([show], previous) => {
  if (!show) { requestId++; loading.value = false; return }
  if (!previous?.[0]) resetPages()
  void load()
}, { immediate: true })
onBeforeUnmount(() => { requestId++ })
</script>

<template>
  <PDialog :open="show" :title="label('Title')" :close-label="t('common.close')" width="extra-wide" @close="emit('close')">
    <section class="ops-summary" :aria-busy="loading">
      <header class="ops-summary-toolbar">
        <dl v-if="summary" class="ops-summary-total"><dt>{{ label('TotalErrors') }}</dt><dd>{{ summary.total_errors }}</dd></dl>
        <span v-else class="ops-summary-loading" role="status">{{ loading ? label('Loading') : '' }}</span>
        <PIconButton icon="refresh" :label="t('common.refresh')" :loading="loading" @click="load" />
      </header>
      <PInlineAlert v-if="hasError" tone="danger" :title="label('Error')">
        <template #actions><PButton data-action="retry-summary" @click="load">{{ label('Retry') }}</PButton></template>
      </PInlineAlert>
      <div v-if="loading && !summary" class="ops-summary-skeleton"><PSkeleton v-for="index in 4" :key="index" shape="rect" height="72px" /></div>
      <PEmptyState v-else-if="!hasError && !summary?.total_errors" :title="label('Empty')" compact />
      <template v-if="summary?.total_errors">
        <div class="ops-summary-metrics">
          <PStat :label="label('Groups')" :value="summary.group_count" />
          <PStat :label="label('Latest')" :value="formatDate(summary.latest_at)" />
        </div>
        <PInlineAlert v-if="summary.groups_truncated" tone="warning" :title="label('Truncated')" />
        <section v-for="group in groups" :key="group.key" class="ops-summary-group" :data-testid="`${prefix}-group-${group.index}`">
          <header class="ops-summary-group-header">
            <div><h3>{{ group.group_name || t('common.unknown') }}</h3>
              <div class="ops-summary-badges"><PBadge tone="danger">{{ group.error_count }} {{ label('ErrorsShort') }}</PBadge>
                <PBadge>{{ group.model_count }} {{ label('ModelsShort') }}</PBadge><PBadge>{{ group.account_count }} {{ label('AccountsShort') }}</PBadge></div>
            </div>
            <time :datetime="group.latest_at || undefined">{{ formatDate(group.latest_at) }}</time>
          </header>
          <PInlineAlert v-if="group.models_truncated" tone="warning" :title="t(`admin.ops.errorDetails.${localePrefix}NestedTruncated`, { count: group.total_models })" />
          <ul v-if="group.notices.length" class="ops-summary-notices"><li v-for="(notice, index) in group.notices" :key="index">{{ notice }}</li></ul>
          <div :data-testid="`${prefix}-table-${group.index}`">
            <section v-for="(account, index) in group.accounts" :key="account.key" class="ops-summary-account">
              <h4><button type="button" class="ops-summary-toggle" :aria-expanded="!!expanded[account.key]"
                :aria-controls="`${instanceId}-${group.key}-${index}`" @click="expanded[account.key] = !expanded[account.key]">
                <PIcon :name="expanded[account.key] ? 'chevronDown' : 'chevronRight'" size="small" />
                <span class="ops-summary-account-label">{{ label('Account') }}</span><strong>{{ account.account }}</strong>
                <span class="ops-summary-account-count">{{ t('admin.ops.errorDetails.summaryPageErrors', { count: account.count }) }}</span>
              </button></h4>
              <div v-if="expanded[account.key]" :id="`${instanceId}-${group.key}-${index}`" class="ops-summary-account-body">
                <PTable v-if="isDesktop" :caption="`${group.group_name} / ${account.account}`">
                  <thead><tr><th scope="col">{{ label('Model') }}</th><th scope="col">{{ label('User') }}</th><th scope="col">{{ label('Reason') }}</th>
                    <th scope="col">{{ label('Status') }}</th><th scope="col" class="ops-summary-number">{{ label('Count') }}</th>
                    <th scope="col">{{ label('LatestTime') }}</th><th scope="col">{{ label('Action') }}</th></tr></thead>
                  <tbody><tr v-for="(row, rowIndex) in account.rows" :key="`${row.id}-${rowIndex}`" :data-testid="`${prefix}-row-${row.id}`">
                    <td class="ops-summary-model">{{ row.model }}</td><td class="ops-summary-user">{{ userLabel(row) }}</td>
                    <td class="ops-summary-reason"><p>{{ row.message || t('common.noData') }}</p><PBadge>{{ row.errorType }}</PBadge></td>
                    <td><PBadge :tone="statusTone(row.statusCode)">{{ row.statusCode }}</PBadge></td><td class="ops-summary-number">×{{ row.count }}</td>
                    <td class="ops-summary-time">{{ formatDate(row.latestAt) }}</td><td><PButton size="compact" @click="emit('openErrorDetail', row.id)">{{ label('Action') }}</PButton></td>
                  </tr></tbody>
                </PTable>
                <div v-else class="ops-summary-records">
                  <PRecordCard v-for="(row, rowIndex) in account.rows" :key="`${row.id}-${rowIndex}`" :data-testid="`${prefix}-row-${row.id}`">
                    <template #identity><strong>{{ row.model }}</strong><span class="ops-summary-user">{{ userLabel(row) }}</span></template>
                    <template #status><PBadge :tone="statusTone(row.statusCode)">{{ row.statusCode }}</PBadge></template>
                    <template #summary><dl><div><dt>{{ label('Count') }}</dt><dd>×{{ row.count }}</dd></div>
                      <div><dt>{{ label('LatestTime') }}</dt><dd>{{ formatDate(row.latestAt) }}</dd></div>
                      <div class="ops-summary-mobile-reason"><dt>{{ label('Reason') }}</dt><dd>{{ row.message || t('common.noData') }}</dd></div></dl>
                    </template>
                    <template #details><PBadge>{{ row.errorType }}</PBadge></template>
                    <template #actions><PButton size="compact" @click="emit('openErrorDetail', row.id)">{{ label('Action') }}</PButton></template>
                  </PRecordCard>
                </div>
              </div>
            </section>
            <PEmptyState v-if="!group.totalRows" :title="t('common.noData')" compact />
          </div>
          <PPagination v-if="group.totalRows > pageSize" :class="`${prefix}-pagination`" :data-testid="`${prefix}-pagination-${group.index}`"
            :page="group.page" :page-size="pageSize" :total="group.totalRows" :loading="loading" :label="`${group.group_name} ${t('pagination.navigation')}`"
            :previous-label="t('pagination.previous')" :next-label="t('pagination.next')" :page-label="page => t('pagination.goToPage', { page })"
            @update:page="pages[group.key] = $event" />
        </section>
      </template>
    </section>
  </PDialog>
</template>

<style scoped>
.ops-summary, .ops-summary-skeleton, .ops-summary-records { display: grid; gap: var(--p-space-16); min-width: 0; }
.ops-summary-toolbar { display: flex; justify-content: space-between; align-items: center; gap: var(--p-space-12); }
.ops-summary-total { display: flex; align-items: baseline; gap: var(--p-space-8); margin: 0; }
.ops-summary-total dt, .ops-summary-loading { color: var(--p-color-text-secondary); }
.ops-summary-total dd { margin: 0; font: var(--p-type-section); font-variant-numeric: tabular-nums; }
.ops-summary-metrics { display: grid; grid-template-columns: minmax(0, 1fr) minmax(0, 2fr); gap: var(--p-space-16); padding-bottom: var(--p-space-16); border-bottom: 1px solid var(--p-color-border-subtle); }
.ops-summary-metrics :deep(.p-stat) { border: 0; padding: 0; background: transparent; }
.ops-summary-metrics :deep(.p-stat dd) { font: var(--p-type-body); overflow-wrap: anywhere; }
.ops-summary-group { display: grid; gap: var(--p-space-12); min-width: 0; }
.ops-summary-group + .ops-summary-group { border-top: 1px solid var(--p-color-border-subtle); padding-top: var(--p-space-16); }
.ops-summary-group-header { display: flex; align-items: start; justify-content: space-between; gap: var(--p-space-12); }
.ops-summary-group-header > div { min-width: 0; }
.ops-summary-group-header h3 { margin: 0 0 var(--p-space-8); font: var(--p-type-section); overflow-wrap: anywhere; }
.ops-summary-group-header time { color: var(--p-color-text-secondary); font: var(--p-type-label); text-align: end; }
.ops-summary-badges { display: flex; flex-wrap: wrap; gap: var(--p-space-4); }
.ops-summary-notices { margin: 0; padding-inline-start: var(--p-space-16); color: var(--p-color-text-secondary); overflow-wrap: anywhere; }
.ops-summary-account h4 { margin: 0; font: inherit; }
.ops-summary-account + .ops-summary-account { border-top: 1px solid var(--p-color-border-subtle); }
.ops-summary-toggle { display: flex; align-items: center; width: 100%; min-height: var(--p-size-touch-target); gap: var(--p-space-8); padding: var(--p-space-8); color: var(--p-color-text); background: var(--p-color-surface); border: 0; border-radius: var(--p-radius-control); text-align: start; cursor: pointer; }
.ops-summary-toggle:hover { background: var(--p-color-hover); }
.ops-summary-toggle:focus-visible { outline: 2px solid var(--p-color-focus); outline-offset: 2px; }
.ops-summary-toggle .p-icon { flex: none; }
.ops-summary-toggle strong { min-width: 0; overflow-wrap: anywhere; font-weight: 600; }
.ops-summary-account-label, .ops-summary-account-count { flex: none; color: var(--p-color-text-secondary); font: var(--p-type-label); }
.ops-summary-account-count { margin-inline-start: auto; font-variant-numeric: tabular-nums; }
.ops-summary-account-body { min-width: 0; padding-block: var(--p-space-8); }
.ops-summary-number { text-align: end; font-variant-numeric: tabular-nums; white-space: nowrap; }
.ops-summary-model, .ops-summary-user { min-width: 0; max-width: 180px; overflow-wrap: anywhere; }
.ops-summary-reason { max-width: 300px; min-width: 150px; }
.ops-summary-reason p { margin: 0 0 var(--p-space-4); overflow-wrap: anywhere; }
.ops-summary-time { font: var(--p-type-label); font-variant-numeric: tabular-nums; }
.ops-summary-records .ops-summary-user { display: block; margin-top: var(--p-space-4); color: var(--p-color-text-secondary); font: var(--p-type-label); }
.ops-summary-records strong { overflow-wrap: anywhere; }
.ops-summary-records dl { display: grid; grid-column: 1 / -1; gap: var(--p-space-8); margin: 0; }
.ops-summary-records dl > div { display: flex; justify-content: space-between; gap: var(--p-space-12); }
.ops-summary-records dt { flex: none; color: var(--p-color-text-secondary); }
.ops-summary-records dd { min-width: 0; margin: 0; text-align: end; overflow-wrap: anywhere; font-variant-numeric: tabular-nums; }
.ops-summary-records .ops-summary-mobile-reason { display: grid; gap: var(--p-space-4); }
.ops-summary-mobile-reason dd { text-align: start; }
@media (max-width: 600px) {
  .ops-summary-group-header { flex-direction: column; }
  .ops-summary-group-header time { text-align: start; }
  .ops-summary-toggle { display: grid; grid-template-columns: auto minmax(0, 1fr) auto; gap: var(--p-space-4) var(--p-space-8); }
  .ops-summary-toggle .p-icon { grid-row: 1 / 3; }
  .ops-summary-account-label { grid-column: 2; grid-row: 1; }
  .ops-summary-toggle strong { grid-column: 2 / -1; grid-row: 2; }
  .ops-summary-account-count { grid-column: 3; grid-row: 1; }
  .ops-summary-account-count { margin-inline-start: 0; }
}
</style>
