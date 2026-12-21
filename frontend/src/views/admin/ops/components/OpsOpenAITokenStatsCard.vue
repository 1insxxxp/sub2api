<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import { useMediaQuery } from '@vueuse/core'
import { useI18n } from 'vue-i18n'
import { PButton, PEmptyState, PIconButton, PInlineAlert, PPagination, PSegmentedControl, PSelect, PSkeleton, PTable } from '@/components/passion'
import type { OpsOpenAITokenStatsItem } from '@/api/admin/ops'
import { opsAPI, type OpsOpenAITokenStatsResponse, type OpsOpenAITokenStatsTimeRange } from '@/api/admin/ops'
import { formatNumber } from '@/utils/format'

interface Props {
  platformFilter?: string
  groupIdFilter?: number | null
  refreshToken: number
}

type ViewMode = 'topn' | 'pagination'

const props = withDefaults(defineProps<Props>(), {
  platformFilter: '',
  groupIdFilter: null
})

const { t } = useI18n()

// 与 DataTable 一致：< 768px 切换为卡片视图，避免宽表在移动端被截断。
const isDesktopViewport = useMediaQuery('(min-width: 768px)')

const loading = ref(false)
const errorMessage = ref('')
const response = ref<OpsOpenAITokenStatsResponse | null>(null)

const timeRange = ref<OpsOpenAITokenStatsTimeRange>('30d')
const viewMode = ref<ViewMode>('topn')
const topN = ref<number>(20)
const page = ref<number>(1)
const pageSize = ref<number>(20)

const items = computed(() => response.value?.items ?? [])
const total = computed(() => response.value?.total ?? 0)
const totalPages = computed(() => {
  if (viewMode.value !== 'pagination') return 1
  const size = pageSize.value > 0 ? pageSize.value : 20
  return Math.max(1, Math.ceil(total.value / size))
})

const timeRangeOptions = computed(() => [
  { value: '30m', label: t('admin.ops.timeRange.30m') },
  { value: '1h', label: t('admin.ops.timeRange.1h') },
  { value: '1d', label: t('admin.ops.timeRange.1d') },
  { value: '15d', label: t('admin.ops.timeRange.15d') },
  { value: '30d', label: t('admin.ops.timeRange.30d') }
] as const)

const viewModeOptions = computed(() => [
  { value: 'topn', label: t('admin.ops.openaiTokenStats.viewModeTopN') },
  { value: 'pagination', label: t('admin.ops.openaiTokenStats.viewModePagination') }
] as const)

const topNOptions = computed(() => [
  { value: 10, label: 'Top 10' },
  { value: 20, label: 'Top 20' },
  { value: 50, label: 'Top 50' },
  { value: 100, label: 'Top 100' }
])

const columns = computed(() => [
  { key: 'request_count', label: t('admin.ops.openaiTokenStats.table.requestCount'), format: formatInt },
  { key: 'avg_tokens_per_sec', label: t('admin.ops.openaiTokenStats.table.avgTokensPerSec'), format: formatRate },
  { key: 'avg_first_token_ms', label: t('admin.ops.openaiTokenStats.table.avgFirstTokenMs'), format: formatRate },
  { key: 'total_output_tokens', label: t('admin.ops.openaiTokenStats.table.totalOutputTokens'), format: formatInt },
  { key: 'avg_duration_ms', label: t('admin.ops.openaiTokenStats.table.avgDurationMs'), format: formatInt },
  { key: 'requests_with_first_token', label: t('admin.ops.openaiTokenStats.table.requestsWithFirstToken'), format: formatInt }
] satisfies { key: keyof Omit<OpsOpenAITokenStatsItem, 'model'>; label: string; format: typeof formatInt }[])

function formatRate(v?: number | null): string {
  if (typeof v !== 'number' || !Number.isFinite(v)) return '-'
  return v.toFixed(2)
}

function formatInt(v?: number | null): string {
  if (typeof v !== 'number' || !Number.isFinite(v)) return '-'
  return formatNumber(Math.round(v))
}

function buildParams() {
  const params: Record<string, any> = {
    time_range: timeRange.value,
    platform: props.platformFilter || undefined,
    group_id: typeof props.groupIdFilter === 'number' && props.groupIdFilter > 0 ? props.groupIdFilter : undefined
  }

  if (viewMode.value === 'topn') {
    params.top_n = topN.value
  } else {
    params.page = page.value
    params.page_size = pageSize.value
  }
  return params
}

let requestSequence = 0
let queryKey = ''
onBeforeUnmount(() => { requestSequence++ })

async function loadData() {
  const sequence = ++requestSequence
  const params = buildParams()
  const nextKey = JSON.stringify(params)
  if (nextKey !== queryKey) {
    response.value = null
    queryKey = nextKey
  }
  loading.value = true
  errorMessage.value = ''
  try {
    const result = await opsAPI.getOpenAITokenStats(params)
    if (sequence !== requestSequence) return
    response.value = result
    // 防御：若 total 变化导致当前页超出最大页，则回退到末页并重新拉取一次。
    if (viewMode.value === 'pagination' && page.value > totalPages.value) {
      page.value = totalPages.value
    }
  } catch (err: any) {
    if (sequence !== requestSequence) return
    console.error('[OpsOpenAITokenStatsCard] Failed to load data', err)
    errorMessage.value = err?.message || t('admin.ops.openaiTokenStats.failedToLoad')
  } finally {
    if (sequence === requestSequence) loading.value = false
  }
}

watch(
  () => ({
    timeRange: timeRange.value,
    viewMode: viewMode.value,
    topN: topN.value,
    page: page.value,
    pageSize: pageSize.value,
    platform: props.platformFilter,
    groupId: props.groupIdFilter,
    refreshToken: props.refreshToken
  }),
  (next, prev) => {
    // 避免“筛选变化 -> 重置页码 -> 触发两次请求”：
    // 先只重置页码，等待下一次 watch（仅 page 变化）再发起请求。
    const filtersChanged = !prev ||
      next.timeRange !== prev.timeRange ||
      next.viewMode !== prev.viewMode ||
      next.pageSize !== prev.pageSize ||
      next.platform !== prev.platform ||
      next.groupId !== prev.groupId

    if (next.viewMode === 'pagination' && filtersChanged && next.page !== 1) {
      page.value = 1
      return
    }

    void loadData()
  },
  { immediate: true }
)

</script>

<template>
  <section class="ops-token-stats" :aria-busy="loading">
    <header class="ops-token-heading">
      <h2>{{ t('admin.ops.openaiTokenStats.title') }}</h2>
      <PIconButton icon="refresh" :label="t('common.refresh')" :loading="loading" @click="loadData" />
    </header>
    <div class="ops-token-toolbar">
      <PSelect v-model="timeRange" :options="timeRangeOptions" :label="t('admin.ops.systemLogs.timeRange')" />
      <PSegmentedControl v-model="viewMode" :options="viewModeOptions" :label="t('admin.ops.openaiTokenStats.viewModeLabel')" />
      <PSelect v-if="viewMode === 'topn'" v-model="topN" :options="topNOptions" :label="t('admin.ops.openaiTokenStats.topNLabel')" />
    </div>
    <PInlineAlert v-if="errorMessage" tone="danger" :title="errorMessage">
      <template #actions><PButton variant="ghost" :loading="loading" @click="loadData">{{ t('common.retry') }}</PButton></template>
    </PInlineAlert>
    <PSkeleton v-if="loading && !items.length" height="220px" />
    <PEmptyState v-else-if="!items.length && !errorMessage" :title="t('common.noData')" :description="t('admin.ops.openaiTokenStats.empty')" />
    <div v-else-if="items.length" class="ops-token-scroll">
      <div v-if="!isDesktopViewport" class="ops-token-records">
        <article v-for="row in items" :key="row.model">
          <h3>{{ row.model }}</h3>
          <dl>
            <div v-for="column in columns" :key="column.key"><dt>{{ column.label }}</dt><dd>{{ column.format(row[column.key]) }}</dd></div>
          </dl>
        </article>
      </div>
      <PTable v-else :caption="t('admin.ops.openaiTokenStats.title')">
        <thead><tr><th scope="col">{{ t('admin.ops.openaiTokenStats.table.model') }}</th><th v-for="column in columns" :key="column.key" scope="col">{{ column.label }}</th></tr></thead>
        <tbody><tr v-for="row in items" :key="row.model"><th scope="row">{{ row.model }}</th><td v-for="column in columns" :key="column.key">{{ column.format(row[column.key]) }}</td></tr></tbody>
      </PTable>
    </div>
    <PPagination v-if="viewMode === 'pagination'" :page="page" :page-size="pageSize" :total="total" :page-size-options="[10, 20, 50, 100]" :loading="loading"
      :label="t('admin.ops.openaiTokenStats.title')" :previous-label="t('admin.ops.openaiTokenStats.prevPage')" :next-label="t('admin.ops.openaiTokenStats.nextPage')" :size-label="t('admin.ops.openaiTokenStats.pageSize')"
      @update:page="page = $event" @update:page-size="pageSize = $event" />
    <p v-else-if="response" class="ops-token-total">{{ t('admin.ops.openaiTokenStats.totalModels', { total }) }}</p>
  </section>
</template>

<style scoped>
.ops-token-stats { display: grid; gap: 16px; min-width: 0; border-top: 1px solid var(--p-color-border-subtle); padding-top: 24px; color: var(--p-color-text); }
.ops-token-heading { display: flex; align-items: center; justify-content: space-between; gap: 12px; }
.ops-token-heading h2 { margin: 0; font-size: 14px; font-weight: 600; }
.ops-token-toolbar { display: flex; flex-wrap: wrap; align-items: center; gap: 8px; }
.ops-token-toolbar > .p-select { width: 140px; }
.ops-token-scroll { max-height: 420px; overflow: auto; min-width: 0; }
.ops-token-scroll :deep(table) { font-variant-numeric: tabular-nums; }
.ops-token-scroll :deep(thead) { position: sticky; top: 0; z-index: 1; background: var(--p-color-surface); }
.ops-token-scroll :deep(thead th) { white-space: normal; min-width: 95px; }
.ops-token-scroll :deep(tbody th) { min-width: 150px; max-width: 260px; overflow-wrap: anywhere; font-weight: 500; text-align: start; background: inherit; color: var(--p-color-text); }
.ops-token-scroll :deep(td) { text-align: end; }
.ops-token-scroll :deep(thead th:not(:first-child)) { text-align: end; }
.ops-token-records article { padding-block: 12px; border-bottom: 1px solid var(--p-color-border-subtle); }
.ops-token-records h3 { margin: 0 0 12px; font-size: 13px; font-weight: 600; overflow-wrap: anywhere; }
.ops-token-records dl { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 12px 20px; margin: 0; }
.ops-token-records dl > div { display: grid; align-content: start; gap: 4px; min-width: 0; }
.ops-token-records dt { color: var(--p-color-text-secondary); font-size: 12px; overflow-wrap: anywhere; }
.ops-token-records dd { margin: 0; font-size: 13px; font-variant-numeric: tabular-nums; overflow-wrap: anywhere; }
.ops-token-total { margin: 0; font-size: 12px; color: var(--p-color-text-secondary); }
</style>
