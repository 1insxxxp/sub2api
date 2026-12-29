<script setup lang="ts">
import { computed, onMounted, onBeforeUnmount, ref, watch } from 'vue'
import { useMediaQuery } from '@vueuse/core'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores/app'
import { PBadge, PButton, PDialog, PEmptyState, PIconButton, PInlineAlert, PRecordCard, PSelect, PSkeleton, PTable, type Tone } from '@/components/passion'
import { extractApiErrorMessage } from '@/utils/apiError'
import { opsAPI, type AlertEventsQuery } from '@/api/admin/ops'
import type { AlertEvent } from '../types'
import { formatDateTime } from '../utils/opsFormatters'

const { t } = useI18n()
const appStore = useAppStore()
const props = withDefaults(defineProps<{ refreshToken?: number }>(), {
  refreshToken: 0
})

// 与 DataTable 一致：< 768px 切换为卡片视图，避免宽表在移动端被截断。
const isDesktopViewport = useMediaQuery('(min-width: 768px)')

const PAGE_SIZE = 10

const loading = ref(false)
const loadingMore = ref(false)
const events = ref<AlertEvent[]>([])
const hasMore = ref(true)
const listError = ref('')
const moreError = ref('')
let listRequestId = 0
let detailRequestId = 0
let historyRequestId = 0
let disposed = false
onBeforeUnmount(() => {
  disposed = true
  listRequestId++
  detailRequestId++
  historyRequestId++
})

// Detail modal
const showDetail = ref(false)
const selected = ref<AlertEvent | null>(null)
const detailLoading = ref(false)
const detailActionLoading = ref(false)
const historyLoading = ref(false)
const history = ref<AlertEvent[]>([])
const detailError = ref('')
const historyError = ref('')
const actionError = ref('')
const actionSuccess = ref('')
let loadedHistoryQuery = ''
const historyRange = ref('7d')
const historyRangeOptions = computed(() => [
  { value: '7d', label: t('admin.ops.timeRange.7d') },
  { value: '30d', label: t('admin.ops.timeRange.30d') }
])

const silenceDuration = ref('1h')
const silenceDurationOptions = computed(() => [
  { value: '1h', label: t('admin.ops.timeRange.1h') },
  { value: '24h', label: t('admin.ops.timeRange.24h') },
  { value: '7d', label: t('admin.ops.timeRange.7d') }
])

// Filters
const timeRange = ref('24h')
const timeRangeOptions = computed(() => [
  { value: '5m', label: t('admin.ops.timeRange.5m') },
  { value: '30m', label: t('admin.ops.timeRange.30m') },
  { value: '1h', label: t('admin.ops.timeRange.1h') },
  { value: '6h', label: t('admin.ops.timeRange.6h') },
  { value: '24h', label: t('admin.ops.timeRange.24h') },
  { value: '7d', label: t('admin.ops.timeRange.7d') },
  { value: '30d', label: t('admin.ops.timeRange.30d') }
])

const severity = ref<string>('')
const severityOptions = computed(() => [
  { value: '', label: t('common.all') },
  { value: 'P0', label: 'P0' },
  { value: 'P1', label: 'P1' },
  { value: 'P2', label: 'P2' },
  { value: 'P3', label: 'P3' }
])

const status = ref<string>('')
const statusOptions = computed(() => [
  { value: '', label: t('common.all') },
  { value: 'firing', label: t('admin.ops.alertEvents.status.firing') },
  { value: 'resolved', label: t('admin.ops.alertEvents.status.resolved') },
  { value: 'manual_resolved', label: t('admin.ops.alertEvents.status.manualResolved') }
])

const emailSent = ref<string>('')
const emailSentOptions = computed(() => [
  { value: '', label: t('common.all') },
  { value: 'true', label: t('admin.ops.alertEvents.table.emailSent') },
  { value: 'false', label: t('admin.ops.alertEvents.table.emailIgnored') }
])

function buildQuery(overrides: Partial<AlertEventsQuery> = {}): AlertEventsQuery {
  const q: AlertEventsQuery = {
    limit: PAGE_SIZE,
    time_range: timeRange.value
  }
  if (severity.value) q.severity = severity.value
  if (status.value) q.status = status.value
  if (emailSent.value === 'true') q.email_sent = true
  if (emailSent.value === 'false') q.email_sent = false
  return { ...q, ...overrides }
}

async function loadFirstPage() {
  const requestId = ++listRequestId
  loadingMore.value = false
  loading.value = true
  listError.value = ''
  moreError.value = ''
  try {
    const data = await opsAPI.listAlertEvents(buildQuery())
    if (requestId !== listRequestId) return
    events.value = data
    hasMore.value = data.length === PAGE_SIZE
  } catch (err: any) {
    if (requestId !== listRequestId) return
    console.error('[OpsAlertEventsCard] Failed to load alert events', err)
    listError.value = extractApiErrorMessage(err, t('admin.ops.alertEvents.loadFailed'))
  } finally {
    if (requestId === listRequestId) loading.value = false
  }
}

async function loadMore() {
  if (loadingMore.value || loading.value) return
  if (!hasMore.value) return
  const last = events.value[events.value.length - 1]
  if (!last) return

  const requestId = listRequestId
  loadingMore.value = true
  moreError.value = ''
  try {
    const data = await opsAPI.listAlertEvents(
      buildQuery({ before_fired_at: last.fired_at || last.created_at, before_id: last.id })
    )
    if (requestId !== listRequestId) return
    if (!data.length) {
      hasMore.value = false
      return
    }
    const existing = new Set(events.value.map(event => event.id))
    events.value = [...events.value, ...data.filter(event => !existing.has(event.id))]
    if (data.length < PAGE_SIZE) hasMore.value = false
  } catch (err: any) {
    if (requestId !== listRequestId) return
    console.error('[OpsAlertEventsCard] Failed to load more alert events', err)
    moreError.value = extractApiErrorMessage(err, t('admin.ops.alertEvents.loadFailed'))
  } finally {
    if (requestId === listRequestId) loadingMore.value = false
  }
}

function onScroll(e: Event) {
  const el = e.target as HTMLElement | null
  if (!el) return
  const nearBottom = el.scrollTop + el.clientHeight >= el.scrollHeight - 120
  if (nearBottom && !moreError.value && !listError.value) void loadMore()
}

function getDimensionString(event: AlertEvent | null | undefined, key: string): string {
  const v = event?.dimensions?.[key]
  if (v == null) return ''
  if (typeof v === 'string') return v
  if (typeof v === 'number' || typeof v === 'boolean') return String(v)
  return ''
}

function formatDurationMs(ms: number): string {
  const safe = Math.max(0, Math.floor(ms))
  const sec = Math.floor(safe / 1000)
  if (sec < 60) return `${sec}s`
  const min = Math.floor(sec / 60)
  if (min < 60) return `${min}m`
  const hr = Math.floor(min / 60)
  if (hr < 24) return `${hr}h`
  const day = Math.floor(hr / 24)
  return `${day}d`
}

function formatDurationLabel(event: AlertEvent): string {
  const firedAt = new Date(event.fired_at || event.created_at)
  if (Number.isNaN(firedAt.getTime())) return '-'
  const resolvedAtStr = event.resolved_at || null
  const status = String(event.status || '').trim().toLowerCase()

  if (resolvedAtStr) {
    const resolvedAt = new Date(resolvedAtStr)
    if (!Number.isNaN(resolvedAt.getTime())) {
      const ms = resolvedAt.getTime() - firedAt.getTime()
      const prefix = status === 'manual_resolved'
        ? t('admin.ops.alertEvents.status.manualResolved')
        : t('admin.ops.alertEvents.status.resolved')
      return `${prefix} ${formatDurationMs(ms)}`
    }
  }

  const now = Date.now()
  const ms = now - firedAt.getTime()
  return `${t('admin.ops.alertEvents.status.firing')} ${formatDurationMs(ms)}`
}

function formatDimensionsSummary(event: AlertEvent): string {
  const parts: string[] = []
  const platform = getDimensionString(event, 'platform')
  if (platform) parts.push(`platform=${platform}`)
  const groupId = event.dimensions?.group_id
  if (groupId != null && groupId !== '') parts.push(`group_id=${String(groupId)}`)
  const region = getDimensionString(event, 'region')
  if (region) parts.push(`region=${region}`)
  return parts.length ? parts.join(' ') : '-'
}

function closeDetail() {
  if (detailActionLoading.value) return
  showDetail.value = false
  detailRequestId++
  historyRequestId++
  selected.value = null
  history.value = []
  loadedHistoryQuery = ''
}

function openDetail(row: AlertEvent) {
  if (detailActionLoading.value) return
  showDetail.value = true
  selected.value = row
  historyRequestId++
  history.value = []
  historyError.value = ''
  actionError.value = ''
  actionSuccess.value = ''
  loadedHistoryQuery = ''
  void loadDetail()
}

async function loadDetail() {
  const eventId = selected.value?.id
  if (eventId == null || !showDetail.value) return
  const requestId = ++detailRequestId
  detailLoading.value = true
  detailError.value = ''
  try {
    const detail = await opsAPI.getAlertEvent(eventId)
    if (requestId !== detailRequestId) return
    selected.value = detail
  } catch (err) {
    if (requestId !== detailRequestId) return
    detailError.value = extractApiErrorMessage(err, t('admin.ops.alertEvents.detail.loadFailed'))
  } finally {
    if (requestId === detailRequestId) detailLoading.value = false
  }
  if (requestId === detailRequestId) await loadHistory()
}

async function loadHistory() {
  const ev = selected.value
  if (!ev || !showDetail.value) return
  const requestId = ++historyRequestId
  const range = historyRange.value
  const query = JSON.stringify([ev.id, range])
  if (query !== loadedHistoryQuery) history.value = []
  historyLoading.value = true
  historyError.value = ''
  try {
    const platform = getDimensionString(ev, 'platform')
    const groupIdRaw = ev.dimensions?.group_id
    const groupId = typeof groupIdRaw === 'number' ? groupIdRaw : undefined
    const items = await opsAPI.listAlertEvents({
      limit: 20,
      time_range: range,
      platform: platform || undefined,
      group_id: groupId,
      status: ''
    })
    if (requestId !== historyRequestId) return
    // Preserve the existing same-rule, platform and group history scope.
    history.value = items.filter(it => it.rule_id === ev.rule_id
      && getDimensionString(it, 'platform') === getDimensionString(ev, 'platform')
      && (it.dimensions?.group_id ?? null) === (ev.dimensions?.group_id ?? null))
    loadedHistoryQuery = query
  } catch (err) {
    if (requestId !== historyRequestId) return
    historyError.value = extractApiErrorMessage(err, t('admin.ops.alertEvents.detail.historyFailed'))
  } finally {
    if (requestId === historyRequestId) historyLoading.value = false
  }
}

function durationToUntilRFC3339(duration: string): string {
  const now = Date.now()
  if (duration === '1h') return new Date(now + 60 * 60 * 1000).toISOString()
  if (duration === '24h') return new Date(now + 24 * 60 * 60 * 1000).toISOString()
  if (duration === '7d') return new Date(now + 7 * 24 * 60 * 60 * 1000).toISOString()
  return new Date(now + 60 * 60 * 1000).toISOString()
}

async function silenceAlert() {
  const ev = selected.value
  if (!ev) return
  if (detailActionLoading.value) return
  detailActionLoading.value = true
  actionError.value = ''
  actionSuccess.value = ''
  try {
    const platform = getDimensionString(ev, 'platform')
    const groupIdRaw = ev.dimensions?.group_id
    const groupId = typeof groupIdRaw === 'number' ? groupIdRaw : null
    const region = getDimensionString(ev, 'region') || null

    await opsAPI.createAlertSilence({
      rule_id: ev.rule_id,
      platform: platform || '',
      group_id: groupId ?? undefined,
      region: region ?? undefined,
      until: durationToUntilRFC3339(silenceDuration.value),
      reason: `silence from UI (${silenceDuration.value})`
    })

    if (disposed) return
    actionSuccess.value = t('admin.ops.alertEvents.detail.silenceSuccess')
    appStore.showSuccess(actionSuccess.value)
  } catch (err: any) {
    console.error('[OpsAlertEventsCard] Failed to silence alert', err)
    if (!disposed) actionError.value = extractApiErrorMessage(err, t('admin.ops.alertEvents.detail.silenceFailed'))
  } finally {
    detailActionLoading.value = false
  }
}

async function manualResolve() {
  const ev = selected.value
  if (!ev || detailActionLoading.value) return
  detailActionLoading.value = true
  actionError.value = ''
  actionSuccess.value = ''
  try {
    await opsAPI.updateAlertEventStatus(ev.id, 'manual_resolved')
    if (disposed) return
    actionSuccess.value = t('admin.ops.alertEvents.detail.manualResolvedSuccess')
    appStore.showSuccess(actionSuccess.value)
    // The write has succeeded even if the independent detail refresh fails.
    await Promise.all([loadDetail(), loadFirstPage()])
  } catch (err) {
    if (!disposed) actionError.value = extractApiErrorMessage(err, t('admin.ops.alertEvents.detail.manualResolvedFailed'))
  } finally {
    detailActionLoading.value = false
  }
}

onMounted(() => {
  void loadFirstPage()
})

watch([timeRange, severity, status, emailSent], () => {
  events.value = []
  hasMore.value = true
  void loadFirstPage()
})

watch(() => props.refreshToken, () => { void loadFirstPage() })

watch(historyRange, () => {
  if (showDetail.value && !detailLoading.value) void loadHistory()
})

function severityTone(value: string | undefined): Tone {
  const severity = String(value || '').trim().toLowerCase()
  if (severity === 'p0' || severity === 'critical') return 'danger'
  if (severity === 'p1' || severity === 'warning') return 'warning'
  if (severity === 'p2' || severity === 'info') return 'info'
  return 'neutral'
}

function statusTone(value: string | undefined): Tone {
  if (value === 'firing') return 'danger'
  if (value === 'resolved') return 'success'
  return 'neutral'
}

function formatStatusLabel(status: string | undefined): string {
  const s = String(status || '').trim().toLowerCase()
  if (!s) return '-'
  if (s === 'firing') return t('admin.ops.alertEvents.status.firing')
  if (s === 'resolved') return t('admin.ops.alertEvents.status.resolved')
  if (s === 'manual_resolved') return t('admin.ops.alertEvents.status.manualResolved')
  return s.toUpperCase()
}

const empty = computed(() => events.value.length === 0 && !loading.value && !listError.value)
const historyMetric = (event: AlertEvent) => typeof event.metric_value === 'number' && typeof event.threshold_value === 'number'
  ? event.metric_value.toFixed(2) + ' / ' + event.threshold_value.toFixed(2) : '-'
</script>

<template>
  <section class="ops-alert-events" aria-labelledby="ops-alert-events-heading" :aria-busy="loading">
    <header class="ops-alert-heading">
      <h2 id="ops-alert-events-heading">{{ t('admin.ops.alertEvents.title') }}</h2>
      <PIconButton icon="refresh" :label="t('common.refresh')" :loading="loading" @click="loadFirstPage" />
    </header>
    <div class="ops-alert-filters">
      <PSelect v-model="timeRange" :options="timeRangeOptions" :label="t('admin.ops.systemLogs.timeRange')" />
      <PSelect v-model="severity" :options="severityOptions" :label="t('admin.ops.alertEvents.table.severity')" />
      <PSelect v-model="status" :options="statusOptions" :label="t('admin.ops.alertEvents.table.status')" />
      <PSelect v-model="emailSent" :options="emailSentOptions" :label="t('admin.ops.alertEvents.table.email')" />
    </div>
    <PInlineAlert v-if="listError" tone="danger" :title="listError">
      <template #actions><PButton variant="ghost" :loading="loading" @click="loadFirstPage">{{ t('common.retry') }}</PButton></template>
    </PInlineAlert>
    <PSkeleton v-if="loading && !events.length" height="260px" />
    <PEmptyState v-else-if="empty" :title="t('admin.ops.alertEvents.empty')" />
    <div v-else-if="events.length" class="ops-alert-scroll" @scroll="onScroll">
      <div v-if="!isDesktopViewport" class="ops-alert-records">
        <PRecordCard v-for="row in events" :key="row.id">
          <template #identity><h3><button type="button" class="ops-alert-link" @click="openDetail(row)">{{ row.title || '-' }}</button></h3></template>
          <template #status><PBadge :tone="statusTone(row.status)">{{ formatStatusLabel(row.status) }}</PBadge></template>
          <template #summary>
            <div class="ops-alert-meta"><PBadge :tone="severityTone(row.severity)">{{ row.severity || '-' }}</PBadge><time>{{ formatDateTime(row.fired_at || row.created_at) }}</time></div>
            <p v-if="row.description" class="ops-alert-description">{{ row.description }}</p>
            <dl class="ops-alert-values">
              <div><dt>{{ t('admin.ops.alertEvents.table.ruleId') }}</dt><dd>#{{ row.rule_id }}</dd></div>
              <div><dt>{{ t('admin.ops.alertEvents.table.duration') }}</dt><dd>{{ formatDurationLabel(row) }}</dd></div>
              <div><dt>{{ t('admin.ops.alertEvents.table.platform') }}</dt><dd>{{ getDimensionString(row, 'platform') || '-' }}</dd></div>
              <div><dt>{{ t('admin.ops.alertEvents.table.email') }}</dt><dd>{{ row.email_sent ? t('admin.ops.alertEvents.table.emailSent') : t('admin.ops.alertEvents.table.emailIgnored') }}</dd></div>
            </dl>
            <p class="ops-alert-dimensions">{{ formatDimensionsSummary(row) }}</p>
          </template>
          <template #actions><PButton variant="ghost" @click="openDetail(row)">{{ t('common.details') }}</PButton></template>
        </PRecordCard>
      </div>
      <PTable v-else :caption="t('admin.ops.alertEvents.title')">
        <thead><tr>
          <th scope="col">{{ t('admin.ops.alertEvents.table.time') }}</th>
          <th scope="col">{{ t('admin.ops.alertEvents.table.severity') }}</th>
          <th scope="col">{{ t('admin.ops.alertEvents.table.platform') }}</th>
          <th scope="col">{{ t('admin.ops.alertEvents.table.ruleId') }}</th>
          <th scope="col">{{ t('admin.ops.alertEvents.table.title') }}</th>
          <th scope="col">{{ t('admin.ops.alertEvents.table.duration') }}</th>
          <th scope="col">{{ t('admin.ops.alertEvents.table.dimensions') }}</th>
          <th scope="col">{{ t('admin.ops.alertEvents.table.email') }}</th>
        </tr></thead>
        <tbody><tr v-for="row in events" :key="row.id">
          <td class="ops-alert-nowrap">{{ formatDateTime(row.fired_at || row.created_at) }}</td>
          <td><div class="ops-alert-badges"><PBadge :tone="severityTone(row.severity)">{{ row.severity || '-' }}</PBadge><PBadge :tone="statusTone(row.status)">{{ formatStatusLabel(row.status) }}</PBadge></div></td>
          <td>{{ getDimensionString(row, 'platform') || '-' }}</td><td>#{{ row.rule_id }}</td>
          <th scope="row" class="ops-alert-title-cell"><button type="button" class="ops-alert-link" @click="openDetail(row)">{{ row.title || '-' }}</button><p v-if="row.description" class="ops-alert-description">{{ row.description }}</p></th>
          <td>{{ formatDurationLabel(row) }}</td><td class="ops-alert-dimensions">{{ formatDimensionsSummary(row) }}</td>
          <td>{{ row.email_sent ? t('admin.ops.alertEvents.table.emailSent') : t('admin.ops.alertEvents.table.emailIgnored') }}</td>
        </tr></tbody>
      </PTable>
      <PInlineAlert v-if="moreError" tone="danger" :title="moreError">
        <template #actions><PButton variant="ghost" :loading="loadingMore" @click="loadMore">{{ t('common.retry') }}</PButton></template>
      </PInlineAlert>
      <div v-else-if="hasMore" class="ops-alert-more"><PButton variant="ghost" :loading="loadingMore" :disabled="loading" @click="loadMore">{{ t('admin.ops.alertEvents.loadMore') }}</PButton></div>
    </div>
    <PDialog :open="showDetail" :title="t('admin.ops.alertEvents.detail.title')" :close-label="t('common.close')" width="wide"
      :dismissible="!detailActionLoading" :close-on-backdrop="true" @update:open="!$event && closeDetail()">
      <div class="ops-alert-detail" :aria-busy="detailLoading || detailActionLoading">
        <PInlineAlert v-if="detailError" tone="danger" :title="detailError">
          <template #actions><PButton variant="ghost" :loading="detailLoading" @click="loadDetail">{{ t('common.retry') }}</PButton></template>
        </PInlineAlert>
        <PSkeleton v-if="detailLoading" height="220px" />
        <template v-else-if="selected">
          <div class="ops-alert-badges"><PBadge :tone="severityTone(selected.severity)">{{ selected.severity || '-' }}</PBadge><PBadge :tone="statusTone(selected.status)">{{ formatStatusLabel(selected.status) }}</PBadge></div>
          <div><h3>{{ selected.title || '-' }}</h3><p v-if="selected.description" class="ops-alert-description">{{ selected.description }}</p></div>
          <dl class="ops-alert-values">
            <div><dt>{{ t('admin.ops.alertEvents.detail.firedAt') }}</dt><dd>{{ formatDateTime(selected.fired_at || selected.created_at) }}</dd></div>
            <div><dt>{{ t('admin.ops.alertEvents.detail.resolvedAt') }}</dt><dd>{{ selected.resolved_at ? formatDateTime(selected.resolved_at) : '-' }}</dd></div>
            <div><dt>{{ t('admin.ops.alertEvents.detail.ruleId') }}</dt><dd>#{{ selected.rule_id }}</dd></div>
            <div><dt>{{ t('admin.ops.alertEvents.detail.dimensions') }}</dt><dd>{{ formatDimensionsSummary(selected) }}</dd></div>
          </dl>
          <nav class="ops-alert-links" :aria-label="t('admin.ops.alertEvents.detail.title')">
            <a class="ops-alert-link" :href="'/admin/ops?open_alert_rules=1&alert_rule_id=' + selected.rule_id">{{ t('admin.ops.alertEvents.detail.viewRule') }}</a>
            <a class="ops-alert-link" :href="'/admin/ops?platform=' + encodeURIComponent(getDimensionString(selected, 'platform')) + '&group_id=' + (selected.dimensions?.group_id || '') + '&error_type=request&open_error_details=1'">{{ t('admin.ops.alertEvents.detail.viewLogs') }}</a>
          </nav>
          <PInlineAlert v-if="actionError" tone="danger" :title="actionError" />
          <PInlineAlert v-if="actionSuccess" tone="success" :title="actionSuccess" />
          <div class="ops-alert-actions">
            <PSelect v-model="silenceDuration" :options="silenceDurationOptions" :label="t('admin.ops.alertEvents.detail.silence')" :disabled="detailActionLoading" />
            <PButton variant="secondary" :disabled="detailActionLoading" @click="silenceAlert">{{ t('admin.ops.alertEvents.detail.silence') }}</PButton>
            <PButton variant="secondary" :disabled="detailActionLoading" @click="manualResolve">{{ t('admin.ops.alertEvents.detail.manualResolve') }}</PButton>
          </div>
          <section class="ops-alert-history" :aria-busy="historyLoading" aria-labelledby="ops-alert-history-heading">
            <header class="ops-alert-heading"><h3 id="ops-alert-history-heading">{{ t('admin.ops.alertEvents.detail.historyTitle') }}</h3><PSelect v-model="historyRange" :options="historyRangeOptions" :label="t('admin.ops.systemLogs.timeRange')" /></header>
            <p class="ops-alert-description">{{ t('admin.ops.alertEvents.detail.historyHint') }}</p>
            <PInlineAlert v-if="historyError" tone="danger" :title="historyError"><template #actions><PButton variant="ghost" :loading="historyLoading" @click="loadHistory">{{ t('common.retry') }}</PButton></template></PInlineAlert>
            <PSkeleton v-if="historyLoading && !history.length" height="140px" />
            <PEmptyState v-else-if="!history.length && !historyError" :title="t('admin.ops.alertEvents.detail.historyEmpty')" />
            <PTable v-else-if="history.length" :caption="t('admin.ops.alertEvents.detail.historyTitle')">
              <thead><tr><th scope="col">{{ t('admin.ops.alertEvents.table.time') }}</th><th scope="col">{{ t('admin.ops.alertEvents.table.status') }}</th><th scope="col">{{ t('admin.ops.alertEvents.table.metric') }}</th></tr></thead>
              <tbody><tr v-for="event in history" :key="event.id"><th scope="row">{{ formatDateTime(event.fired_at || event.created_at) }}</th><td><PBadge :tone="statusTone(event.status)">{{ formatStatusLabel(event.status) }}</PBadge></td><td>{{ historyMetric(event) }}</td></tr></tbody>
            </PTable>
          </section>
        </template>
      </div>
    </PDialog>
  </section>
</template>

<style scoped>
.ops-alert-events { display: grid; gap: 16px; min-width: 0; padding: 16px; border: 1px solid var(--p-color-border-subtle); border-radius: var(--p-radius-surface); background: var(--p-color-surface); color: var(--p-color-text); }
.ops-alert-heading { display: flex; align-items: center; justify-content: space-between; flex-wrap: wrap; gap: 12px; }
.ops-alert-heading h2, .ops-alert-heading h3, .ops-alert-detail h3 { margin: 0; font-size: 14px; font-weight: 600; }
.ops-alert-filters { display: flex; flex-wrap: wrap; align-items: center; gap: 8px; }
.ops-alert-filters > .p-select { width: 140px; }
.ops-alert-scroll { max-height: 600px; overflow: auto; min-width: 0; }
.ops-alert-scroll :deep(.p-table-scroll) { overflow: visible; }
.ops-alert-scroll :deep(thead) { position: sticky; top: 0; z-index: 1; background: var(--p-color-surface); }
.ops-alert-scroll :deep(thead th) { min-width: 80px; }
.ops-alert-title-cell { min-width: 240px; max-width: 360px; text-align: start; font-weight: 500; background: inherit; color: var(--p-color-text); }
.ops-alert-link { display: inline; border: 0; padding: 0; background: none; color: var(--p-color-primary); font: inherit; text-align: start; text-decoration: underline; text-underline-offset: 3px; cursor: pointer; overflow-wrap: anywhere; }
.ops-alert-link:focus-visible { outline: 2px solid var(--p-color-focus); outline-offset: 3px; border-radius: 2px; }
.ops-alert-badges, .ops-alert-meta { display: flex; flex-wrap: wrap; align-items: center; gap: 8px; }
.ops-alert-nowrap { white-space: nowrap; font-variant-numeric: tabular-nums; }
.ops-alert-description { margin: 6px 0 0; font-size: 12px; font-weight: 400; line-height: 1.6; color: var(--p-color-text-secondary); white-space: pre-wrap; overflow-wrap: anywhere; }
.ops-alert-dimensions { margin: 8px 0 0; font-size: 12px; color: var(--p-color-text-secondary); overflow-wrap: anywhere; }
.ops-alert-more { display: flex; justify-content: center; padding: 12px; }
.ops-alert-records { display: grid; gap: 12px; }
.ops-alert-records h3 { margin: 0; font-size: 13px; font-weight: 600; }
.ops-alert-meta time { margin-inline-start: auto; font-size: 12px; font-variant-numeric: tabular-nums; color: var(--p-color-text-secondary); }
.ops-alert-values { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 16px 24px; margin: 16px 0 0; }
.ops-alert-values > div { display: grid; align-content: start; gap: 4px; min-width: 0; }
.ops-alert-values dt { font-size: 12px; color: var(--p-color-text-secondary); }
.ops-alert-values dd { margin: 0; font-size: 13px; font-variant-numeric: tabular-nums; overflow-wrap: anywhere; }
.ops-alert-detail { display: grid; gap: 16px; }
.ops-alert-links, .ops-alert-actions { display: flex; flex-wrap: wrap; align-items: center; gap: 12px; }
.ops-alert-actions { padding-block: 16px; border-block: 1px solid var(--p-color-border-subtle); }
.ops-alert-actions > .p-select { width: 120px; }
.ops-alert-history { display: grid; gap: 12px; min-width: 0; }
.ops-alert-history > .ops-alert-description { margin: 0; }
.ops-alert-history :deep(tbody th) { text-align: start; font-size: 12px; font-weight: 400; background: inherit; color: var(--p-color-text); }
.ops-alert-history :deep(td:last-child) { text-align: end; font-variant-numeric: tabular-nums; }
@media (max-width: 480px) { .ops-alert-values { gap: 12px; } .ops-alert-filters > .p-select { flex: 1 1 calc(50% - 8px); min-width: 0; } }
@media (max-width: 639px) { .ops-alert-events { padding: 12px; } }
</style>
