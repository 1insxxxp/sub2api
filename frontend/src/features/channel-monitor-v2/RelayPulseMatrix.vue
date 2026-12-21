<template>
  <section
    class="monitor-matrix-card passion-monitor"
  >
    <div class="matrix-heading">
      <div class="min-w-0">
        <h2>
          <PIcon name="grid" size="small" />
          {{ t('channelMonitorV2.matrix.title') }}
        </h2>
        <p>
          {{ t('channelMonitorV2.matrix.description') }}
        </p>
      </div>
      <div class="matrix-tools">
        <PBadge>{{ bucketLabel }}</PBadge>
        <PIconButton icon="refresh" :label="t('channelMonitorV2.matrix.resetZoom')"
          :disabled="!zoomed"
          @click="resetMatrixZoom"
        />
      </div>
    </div>

    <div class="min-h-0 flex-1">
      <div
        v-if="rows.length"
        ref="scrollRef"
        class="matrix-scroll max-h-[min(42vh,420px)] max-w-full overflow-auto"
        @wheel="onMatrixWheel"
        @scroll.capture="hideTooltip"
        @pointercancel="hideTooltip"
      >
        <div class="matrix-table w-full" :style="tableStyle">
          <div
            class="matrix-header matrix-row"
            :class="showThroughput ? 'matrix-row--with-tps' : ''"
          >
            <span>{{ t('channelMonitorV2.matrix.dimension') }}</span>
            <span>{{ t('channelMonitorV2.metrics.successRate') }}</span>
            <span>{{ t('channelMonitorV2.metrics.ttft') }}</span>
            <span v-if="showThroughput">{{ t('channelMonitorV2.metrics.tps') }}</span>
            <span>{{ t('channelMonitorV2.metrics.cacheRate') }}</span>
            <span class="pulse-axis flex justify-between gap-3">
              <i class="not-italic">{{ axisStart }}</i>
              <i class="not-italic">{{ axisEnd }}</i>
            </span>
          </div>
          <div
            v-for="entry in alignedRows"
            :key="rowKey(entry.row)"
            class="matrix-row"
            :class="showThroughput ? 'matrix-row--with-tps' : ''"
          >
            <div class="dimension-cell flex min-w-0 items-center gap-2" :title="rowLabel(entry.row)">
              <span :class="['status-dot', cellClass(entry.row.health, entry.row.metrics.request_count)]"></span>
              <strong class="dimension-label truncate text-xs font-semibold">{{ rowLabel(entry.row) }}</strong>
            </div>
            <strong
              class="summary-value"
              :data-mobile-label="t('channelMonitorV2.metrics.successRate')"
            >
              {{ successRate(entry.row.metrics) }}
            </strong>
            <strong
              class="summary-value"
              :data-mobile-label="t('channelMonitorV2.metrics.ttft')"
              :title="latencyPrivacy(entry.row.metrics.ttft)"
            >
              {{ formatMs(entry.row.metrics.ttft.p50_ms) }}
            </strong>
            <strong
              v-if="showThroughput"
              class="summary-value"
              :data-mobile-label="t('channelMonitorV2.metrics.tps')"
              :title="exactTps(entry.row.metrics.tpm)"
            >
              {{ formatTps(entry.row.metrics.tpm) }}
            </strong>
            <strong
              class="summary-value"
              :data-mobile-label="t('channelMonitorV2.metrics.cacheRate')"
            >
              {{ formatPercent(entry.row.metrics.cache_rate) }}
            </strong>
            <div class="mobile-pulse-axis" aria-hidden="true">
              <i class="not-italic">{{ axisStart }}</i>
              <i class="not-italic">{{ axisEnd }}</i>
            </div>
            <div class="pulse-track-shell">
              <div class="pulse-track grid items-stretch" :style="pulseStyle">
                <span
                  v-for="slot in entry.slots"
                  :key="slot.start"
                  class="pulse-cell relative rounded-sm border-0 p-0 outline-offset-1"
                  :class="[
                    slot.bucket ? cellClass(slot.bucket.health, slot.bucket.metrics.request_count) : 'health-no-traffic',
                    slot.bucket ? 'has-data' : 'is-empty',
                  ]"
                  tabindex="0"
                  role="img"
                  :aria-label="slot.bucket ? bucketTooltip(slot.bucket) : t('channelMonitorV2.matrix.noTrafficAt', { time: formatBucketRange(slot.start) })"
                  @pointerenter="onPointerEnter($event, slot)"
                  @pointermove="moveTooltip"
                  @pointerleave="onPointerLeave"
                  @pointerup="onTouchCell($event, slot)"
                  @focus="showTooltip($event, slot)"
                  @blur="hideTooltip"
                >
                  <span class="pulse-tooltip" role="tooltip">
                    <template v-if="slot.bucket">
                      <span class="pulse-tooltip-line pulse-tooltip-title">{{ formatBucketRange(slot.start) }}</span>
                      <span class="pulse-tooltip-line">{{ t('channelMonitorV2.matrix.scoreLine', { score: formatScore(slot.bucket.health) }) }}</span>
                      <span v-if="slot.bucket.health.low_sample" class="pulse-tooltip-line pulse-tooltip-note">
                        {{ t('channelMonitorV2.matrix.lowSample') }}
                      </span>
                      <span class="pulse-tooltip-line">{{ t('channelMonitorV2.metrics.successRateValue', { value: successRate(slot.bucket.metrics) }) }}</span>
                      <span class="pulse-tooltip-line">{{ t('channelMonitorV2.metrics.ttftValue', { value: latencyPrivacy(slot.bucket.metrics.ttft) }) }}</span>
                      <span v-if="showThroughput" class="pulse-tooltip-line">{{ t('channelMonitorV2.metrics.tpsValue', { value: formatTps(slot.bucket.metrics.tpm) }) }}</span>
                      <span class="pulse-tooltip-line">{{ t('channelMonitorV2.metrics.cacheRateValue', { value: formatPercent(slot.bucket.metrics.cache_rate) }) }}</span>
                      <span class="pulse-tooltip-line">{{ t('channelMonitorV2.metrics.errorRateValue', { value: formatPercent(slot.bucket.metrics.error_rate) }) }}</span>
                      <span v-if="showThroughput" class="pulse-tooltip-line">{{ t('channelMonitorV2.metrics.rpmValue', { value: formatRate(slot.bucket.metrics.rpm) }) }}</span>
                      <span class="pulse-tooltip-line">{{ t('channelMonitorV2.metrics.durationValue', { value: latencyPrivacy(slot.bucket.metrics.duration) }) }}</span>
                    </template>
                    <template v-else>
                      <span class="pulse-tooltip-line pulse-tooltip-title">{{ formatBucketRange(slot.start) }}</span>
                      <span class="pulse-tooltip-line">{{ t('channelMonitorV2.matrix.noTraffic') }}</span>
                    </template>
                  </span>
                </span>
              </div>
            </div>
          </div>
        </div>
      </div>
      <div v-else class="flex min-h-[200px] items-center justify-center py-8">
        <PEmptyState
          :title="t('channelMonitorV2.matrix.emptyTitle')"
          :description="t('channelMonitorV2.empty.description')"
        />
      </div>

      <div class="mt-4 flex flex-col gap-2" :aria-label="t('channelMonitorV2.matrix.legendAria')">
        <div class="matrix-legend flex items-center gap-2">
          <span class="shrink-0">{{ t('channelMonitorV2.matrix.bad') }}</span>
          <div class="score-legend h-2.5 flex-1 overflow-hidden rounded-full" aria-hidden="true">
            <i v-for="level in 11" :key="level" :class="`health-score${level - 1}`"></i>
          </div>
          <span class="shrink-0">{{ t('channelMonitorV2.matrix.good') }}</span>
        </div>
        <div class="matrix-legend flex flex-wrap gap-4">
          <span class="inline-flex items-center gap-1.5"><i class="status-dot health-score10"></i>{{ t('channelMonitorV2.matrix.healthyLegend') }}</span>
          <span class="inline-flex items-center gap-1.5"><i class="status-dot health-score6"></i>{{ t('channelMonitorV2.matrix.warningLegend') }}</span>
          <span class="inline-flex items-center gap-1.5"><i class="status-dot health-score2"></i>{{ t('channelMonitorV2.matrix.criticalLegend') }}</span>
          <span class="inline-flex items-center gap-1.5"><i class="status-dot health-insufficient"></i>{{ t('channelMonitorV2.matrix.insufficientLegend') }}</span>
          <span class="inline-flex items-center gap-1.5"><i class="status-dot health-no-traffic"></i>{{ t('channelMonitorV2.matrix.noTrafficLegend') }}</span>
        </div>
      </div>
    </div>

    <Teleport to="body">
      <div
        v-if="floatingTooltip.visible"
        ref="tooltip"
        v-bind="appearance"
        class="matrix-floating-tooltip passion-ui"
        :style="{ left: `${floatingTooltip.x}px`, top: `${floatingTooltip.y}px` }"
        role="tooltip"
      >
        <span
          v-for="(line, index) in floatingTooltip.lines"
          :key="`${index}:${line}`"
          class="matrix-floating-tooltip-line"
          :class="index === 0 ? 'matrix-floating-tooltip-title' : ''"
        >
          {{ line }}
        </span>
      </div>
    </Teleport>
  </section>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { computed, nextTick, reactive, ref, watch } from 'vue'
import { useEventListener } from '@vueuse/core'
import type {
  LatencyMetric,
  MonitorCoverage,
  MonitorHealth,
  MonitorMatrixBucket,
  MonitorMatrixRow,
  MonitorMetric,
} from '@/api/channelMonitorV2'
import { PBadge, PEmptyState, PIcon, PIconButton } from '@/components/passion'
import { usePassionAppearance } from '@/composables/usePassionAppearance'
import './monitor-health.css'
import {
  formatLatencyPrivacy,
  formatMonitorMs,
  formatMonitorPercent,
  formatMonitorSuccessRateFromError,
  formatMonitorThroughput,
  formatMonitorTokensPerSecond,
  tokensPerSecondFromTpm,
  healthModeScore,
  healthScoreClass,
} from '@/features/channel-monitor-v2/monitorFormat'
import {
  applyWheelZoom,
  clientXRatio,
  isZoomed,
  resetZoom,
  sliceByZoom,
  type ZoomState,
} from '@/features/channel-monitor-v2/monitorZoom'

type HealthMode = 'overall' | 'success' | 'ttft' | 'cache'
const { t, locale } = useI18n()
const appearance = usePassionAppearance()
const tooltip = ref<HTMLElement>()
let tooltipAnchor: HTMLElement | null = null
let touchStart: { x: number; y: number; moved: boolean } | undefined

const props = withDefaults(
  defineProps<{
    rows: MonitorMatrixRow[]
    coverage: MonitorCoverage
    healthMode: HealthMode
    /** When false, RPM/TPM are omitted from tooltips (user scale privacy). */
    showThroughput?: boolean
  }>(),
  { showThroughput: true },
)

type AlignedSlot = { start: string; bucket?: MonitorMatrixBucket }

const floatingTooltip = reactive({
  visible: false,
  x: 0,
  y: 0,
  lines: [] as string[],
})

const scrollRef = ref<HTMLElement | null>(null)
const zoom = ref<ZoomState>(resetZoom())
const zoomed = computed(() => isZoomed(zoom.value))

const allBucketStarts = computed(() => {
  // X-axis always spans the UI-selected range [requested_start, requested_end).
  // Partial backfill leaves empty cells until coverage_start/data_through fill in.
  const step = Math.max(60, props.coverage.bucket_seconds) * 1000
  const requestedStart = new Date(props.coverage.requested_start).getTime()
  const requestedEndRaw = props.coverage.requested_end
    ? new Date(props.coverage.requested_end).getTime()
    : NaN
  // Fallback for older payloads without requested_end.
  const dataThrough = new Date(props.coverage.data_through).getTime()
  const end = Number.isFinite(requestedEndRaw) && requestedEndRaw > requestedStart
    ? requestedEndRaw
    : dataThrough
  if (![requestedStart, end].every(Number.isFinite) || requestedStart >= end) return []
  const starts: string[] = []
  for (let cursor = Math.floor(requestedStart / step) * step; cursor < end; cursor += step) {
    starts.push(new Date(cursor).toISOString())
  }
  return starts
})
/** Visible bucket window after X zoom (cursor-centered), not always the tail. */
const bucketStarts = computed(() => sliceByZoom(allBucketStarts.value, zoom.value))
const tableStyle = computed(() => ({
  '--bucket-count': String(Math.max(1, bucketStarts.value.length)),
  '--matrix-min-width': zoomed.value ? `calc(260px + ${pulseMinWidth.value})` : '0',
}))
const pulseMinWidth = computed(() => {
  const count = Math.max(1, bucketStarts.value.length)
  if (!zoomed.value) return '0px'
  // Zoom in = fewer columns + wider min cell (span shrinks → intensity grows).
  const intensity = Math.min(12, Math.round((1 - zoom.value.span) / 0.08))
  const width = 6 + intensity * 4
  const gap = intensity >= 4 ? 3 : 2
  return `${count * width + Math.max(0, count - 1) * gap}px`
})
const pulseStyle = computed(() => {
  const count = Math.max(1, bucketStarts.value.length)
  const intensity = zoomed.value ? Math.min(12, Math.round((1 - zoom.value.span) / 0.08)) : 0
  const gapPx = !zoomed.value ? (count > 24 ? 1 : 2) : intensity >= 4 ? 3 : 2
  const heightPx = 16
  // Unzoomed: equal flex fractions. Zoomed: enforce growing min width so blocks lengthen.
  const minCell = !zoomed.value ? '0' : `${6 + intensity * 4}px`
  return {
    gridTemplateColumns: `repeat(${count}, minmax(${minCell}, 1fr))`,
    gap: `${gapPx}px`,
    height: `${heightPx}px`,
    minWidth: pulseMinWidth.value,
  }
})
const axisStart = computed(() =>
  bucketStarts.value.length ? formatAxisTime(bucketStarts.value[0]) : ''
)
const axisEnd = computed(() =>
  bucketStarts.value.length ? formatAxisTime(bucketStarts.value[bucketStarts.value.length - 1]) : ''
)
const bucketLabel = computed(() => {
  const minutes = props.coverage.bucket_seconds / 60
  if (minutes < 60) return t('channelMonitorV2.bucket.minutes', { count: minutes })
  const hours = minutes / 60
  if (hours < 24) return t('channelMonitorV2.bucket.hours', { count: hours })
  return t('channelMonitorV2.bucket.days', { count: hours / 24 })
})

/** Shared ISO start → column index for the visible window (rebuilt when zoom/coverage changes). */
const bucketStartIndex = computed(() => {
  const map = new Map<string, number>()
  bucketStarts.value.forEach((start, index) => map.set(start, index))
  return map
})

/** Pre-aligned sparse slots per row so wheel zoom does not rebuild Maps every paint. */
const alignedRows = computed(() => {
  const starts = bucketStarts.value
  const indexByStart = bucketStartIndex.value
  return props.rows.map((row) => {
    const slots: AlignedSlot[] = starts.map((start) => ({ start }))
    for (const bucket of row.buckets || []) {
      const key = new Date(bucket.bucket_start).toISOString()
      const index = indexByStart.get(key)
      if (index != null) slots[index] = { start: starts[index], bucket }
    }
    return { row, slots }
  })
})

function onMatrixWheel(event: WheelEvent) {
  const track = scrollRef.value
  const target = event.target as HTMLElement | null
  const pulse = target?.closest('.pulse-track') as HTMLElement | null
  const overMatrix = Boolean(target?.closest('.matrix-scroll'))
  // Plain vertical wheel over the matrix zooms X (narrower range → wider cells).
  // Shift+wheel or horizontal delta pans; leave non-matrix page scroll alone.
  const isPan = event.shiftKey || Math.abs(event.deltaX) > Math.abs(event.deltaY)
  if (!overMatrix && !pulse) return
  // When not zoomed and user scrolls vertically outside pulse, still zoom if over matrix body.
  if (!overMatrix && !isPan) return
  event.preventDefault()
  const ratioEl = pulse || track
  const ratio = clientXRatio(event.clientX, ratioEl)
  zoom.value = applyWheelZoom(zoom.value, event, ratio)
}

function resetMatrixZoom() {
  zoom.value = resetZoom()
}

watch(
  () => [
    props.coverage.requested_start,
    props.coverage.requested_end,
    props.coverage.coverage_start,
    props.coverage.data_through,
    props.coverage.bucket_seconds,
  ],
  () => {
    zoom.value = resetZoom()
  },
)

function cellClass(health: MonitorHealth, requestCount: number): string {
  return healthScoreClass(health, props.healthMode, requestCount)
}

function rowLabel(row: MonitorMatrixRow): string {
  const parts = [row.platform]
  if (row.group_name || row.group_id) parts.push(row.group_name || `#${row.group_id}`)
  if (row.model) parts.push(row.model === '__other__' ? t('channelMonitorV2.otherModels') : row.model)
  return parts.join(' / ')
}

function rowKey(row: MonitorMatrixRow): string {
  return [row.platform, row.group_id || 0, row.model || ''].join(':')
}

function successRate(metrics: MonitorMetric): string {
  // Empty traffic: no request count and no throughput signal.
  // When throughput is hidden for privacy, still show success from error_rate.
  const noCount = metrics.request_count <= 0
  const noTP = (metrics.rpm || 0) <= 0 && (metrics.tpm || 0) <= 0
  if (noCount && noTP && props.showThroughput) return '-'
  return formatMonitorSuccessRateFromError(metrics.error_rate)
}

function formatScore(health: MonitorHealth): string {
  const score = healthModeScore(health, props.healthMode)
  if (score == null) return '—'
  return `${Math.round(score)}`
}

function bucketTooltip(bucket: MonitorMatrixBucket): string {
  return bucketTooltipLines(bucket).join('\n')
}

function bucketTooltipLines(bucket: MonitorMatrixBucket): string[] {
  const metrics = bucket.metrics
  const lines = [
    formatBucketRange(bucket.bucket_start),
    t('channelMonitorV2.matrix.scoreLine', { score: formatScore(bucket.health) }),
  ]
  if (bucket.health.low_sample) {
    lines.push(t('channelMonitorV2.matrix.lowSample'))
  }
  lines.push(
    t('channelMonitorV2.metrics.successRateValue', { value: successRate(metrics) }),
    t('channelMonitorV2.metrics.ttftValue', { value: latencyPrivacy(metrics.ttft) }),
  )
  if (props.showThroughput) {
    lines.push(t('channelMonitorV2.metrics.tpsValue', { value: formatTps(metrics.tpm) }))
  }
  lines.push(
    t('channelMonitorV2.metrics.cacheRateValue', { value: formatPercent(metrics.cache_rate) }),
    t('channelMonitorV2.metrics.errorRateValue', { value: formatPercent(metrics.error_rate) }),
  )
  if (props.showThroughput) {
    lines.push(t('channelMonitorV2.metrics.rpmValue', { value: formatRate(metrics.rpm) }))
  }
  lines.push(t('channelMonitorV2.metrics.durationValue', { value: latencyPrivacy(metrics.duration) }))
  return lines
}
function emptyTooltipLines(start: string): string[] {
  return [formatBucketRange(start), t('channelMonitorV2.matrix.noTraffic')]
}

function showTooltip(event: MouseEvent | FocusEvent, slot: AlignedSlot) {
  if (touchStart) return
  tooltipAnchor = event.currentTarget as HTMLElement | null
  floatingTooltip.lines = slot.bucket ? bucketTooltipLines(slot.bucket) : emptyTooltipLines(slot.start)
  floatingTooltip.visible = true
  void nextTick(positionTooltip)
}

function onPointerEnter(event: PointerEvent, slot: AlignedSlot) {
  if (event.pointerType !== 'touch') showTooltip(event, slot)
}

function onPointerLeave(event: PointerEvent) {
  if (event.pointerType !== 'touch') hideTooltip()
}

function moveTooltip() {
  if (floatingTooltip.visible) positionTooltip()
}

function hideTooltip() {
  floatingTooltip.visible = false
}

function positionTooltip() {
  const rect = tooltipAnchor?.getBoundingClientRect()
  const tip = tooltip.value
  if (!rect || !tip) return
  floatingTooltip.x = Math.max(8, Math.min(rect.left + rect.width / 2 - tip.offsetWidth / 2, window.innerWidth - tip.offsetWidth - 8))
  floatingTooltip.y = rect.top - tip.offsetHeight - 8 >= 8
    ? rect.top - tip.offsetHeight - 8
    : Math.min(rect.bottom + 8, window.innerHeight - tip.offsetHeight - 8)
}

function onTouchCell(event: PointerEvent, slot: AlignedSlot) {
  if (event.pointerType !== 'touch') return
  const moved = touchStart && (touchStart.moved || Math.hypot(event.clientX - touchStart.x, event.clientY - touchStart.y) > 8)
  touchStart = undefined
  if (moved) return hideTooltip()
  if (floatingTooltip.visible && tooltipAnchor === event.currentTarget) return hideTooltip()
  showTooltip(event, slot)
}
useEventListener(document, 'pointerdown', event => {
  if (event.pointerType === 'touch') touchStart = { x: event.clientX, y: event.clientY, moved: false }
  if (!(event.target as HTMLElement).closest('.pulse-cell')) hideTooltip()
})
useEventListener(document, 'pointercancel', () => { touchStart = undefined; hideTooltip() })
useEventListener(document, 'pointerup', () => { touchStart = undefined })
useEventListener(document, 'pointermove', event => {
  if (touchStart && Math.hypot(event.clientX - touchStart.x, event.clientY - touchStart.y) > 8) {
    touchStart.moved = true
    hideTooltip()
  }
})
useEventListener(document, 'keydown', event => { if (event.key === 'Escape') hideTooltip() })
useEventListener(window, ['scroll', 'resize'], hideTooltip, true)

function latencyPrivacy(metric: LatencyMetric) {
  return formatLatencyPrivacy(metric.p50_ms, metric.p90_ms, metric.avg_ms, metric.p95_ms)
}

function formatPercent(value: number) {
  return formatMonitorPercent(value)
}

function formatRate(value: number) {
  return formatMonitorThroughput(value)
}

function formatTps(tpm: number | null | undefined) {
  return formatMonitorTokensPerSecond(tpm)
}

function exactTps(tpm: number | null | undefined) {
  const tps = tokensPerSecondFromTpm(tpm)
  return Intl.NumberFormat(locale.value || undefined, { maximumFractionDigits: 3 }).format(tps)
}

function formatMs(value: number | null) {
  return formatMonitorMs(value)
}

function formatAxisTime(value: string) {
  return new Intl.DateTimeFormat(locale.value || undefined, {
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
  }).format(new Date(value))
}

function formatBucketRange(value: string) {
  const start = new Date(value)
  const end = new Date(start.getTime() + props.coverage.bucket_seconds * 1000)
  return `${formatAxisTime(start.toISOString())} - ${new Intl.DateTimeFormat(locale.value || undefined, { hour: '2-digit', minute: '2-digit' }).format(end)}`
}
</script>

<style scoped>
.monitor-matrix-card { display: flex; min-width: 0; min-height: 360px; flex-direction: column; color: var(--p-color-text); }
.matrix-heading, .matrix-tools { display: flex; align-items: center; flex-wrap: wrap; gap: 8px; }
.matrix-heading { align-items: flex-start; justify-content: space-between; margin-bottom: 16px; }
.matrix-heading h2 { display: flex; align-items: center; gap: 8px; font: var(--p-type-section); }
.matrix-heading p { margin-top: 4px; color: var(--p-color-text-secondary); font: var(--p-type-caption); }
.matrix-scroll { min-width: 0; overscroll-behavior: contain; }
.matrix-row { display: grid; grid-template-columns: minmax(120px,1.2fr) minmax(52px,.34fr) minmax(58px,.36fr) minmax(52px,.34fr) minmax(120px,2.8fr); align-items: center; gap: 8px; min-height: 44px; border-bottom: 1px solid var(--p-color-border-subtle); }
.matrix-row--with-tps { grid-template-columns: minmax(110px,1.15fr) minmax(48px,.3fr) minmax(54px,.32fr) minmax(58px,.36fr) minmax(48px,.3fr) minmax(120px,2.6fr); }
.matrix-header { position: sticky; top: 0; z-index: 1; font: var(--p-type-caption); background: var(--p-color-surface-muted); color: var(--p-color-text-secondary); }
.matrix-table, .pulse-track, .pulse-track-shell { min-width: 0; }
.matrix-table { min-width: var(--matrix-min-width); }
.summary-value { font: var(--p-type-caption); font-weight: 500; font-variant-numeric: tabular-nums; }
.mobile-pulse-axis { display: none; }
.status-dot { display: inline-block; height: 8px; width: 8px; flex: none; border-radius: 50%; }
.matrix-legend { color: var(--p-color-text-secondary); font: var(--p-type-caption); }
.score-legend { display: flex; }
.score-legend i { flex: 1; }
.pulse-cell { position: relative; min-width: 0; }
.pulse-cell.has-data { cursor: help; }
.pulse-cell.is-empty { cursor: default; }
.pulse-cell:hover, .pulse-cell:focus-visible { outline: 2px solid var(--p-color-focus); outline-offset: 1px; z-index: 2; }
/* The visible tooltip uses a portal to stay outside the scrolling viewport. */
.pulse-tooltip { display: none; }
.matrix-floating-tooltip { pointer-events: none; position: fixed; z-index: var(--p-layer-popover); width: max-content; max-width: min(288px, calc(100vw - 16px)); border-radius: var(--p-radius-control); border: 1px solid var(--p-color-border-control); background: var(--p-color-surface); padding: 8px 12px; box-shadow: var(--p-color-shadow-popover); overflow-wrap: anywhere; }
.matrix-floating-tooltip-line { display: block; font: var(--p-type-caption); color: var(--p-color-text-secondary); }
.matrix-floating-tooltip-title { margin-bottom: 4px; font-weight: 600; color: var(--p-color-text); }
@media (max-width: 767px) {
  .matrix-scroll { overflow-x: hidden; }
  .matrix-table { min-width: 0; }
  .matrix-header { display: none; }
  .matrix-row:not(.matrix-header) { grid-template-columns: repeat(2,minmax(0,1fr)); gap: 8px 16px; min-height: 0; padding-block: 12px; }
  .dimension-cell, .mobile-pulse-axis, .pulse-track-shell { grid-column: 1 / -1; }
  .dimension-cell { align-items: flex-start; }
  .dimension-label { min-width: 0; overflow: visible; white-space: normal; text-overflow: clip; overflow-wrap: anywhere; line-height: 1.5; }
  .summary-value { display: flex; min-width: 0; flex-direction: column; gap: 2px; }
  .summary-value::before { content: attr(data-mobile-label); color: var(--p-color-text-secondary); font: var(--p-type-caption); }
  .mobile-pulse-axis { display: flex; justify-content: space-between; gap: 12px; color: var(--p-color-text-secondary); font: var(--p-type-caption); }
  .pulse-track-shell { max-width: 100%; overflow-x: auto; overflow-y: hidden; padding-block: 4px; overscroll-behavior-inline: contain; scrollbar-width: thin; }
  .pulse-track { width: 100%; }
}
</style>
