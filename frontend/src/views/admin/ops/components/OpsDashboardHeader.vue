<script setup lang="ts">
import { computed, onMounted, onBeforeUnmount, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { PBadge, PButton, PDialog, PFormField, PIconButton, PInlineAlert, PInput, PPageHeader, PProgress, PSegmentedControl, PSelect, PStat, PStatusBadge, PTooltip } from '@/components/passion'
import type { Tone } from '@/components/passion'
import { CONCRETE_PLATFORM_OPTIONS } from '@/constants/platforms'
import { adminAPI } from '@/api'
import { opsAPI, type OpsDashboardOverview, type OpsMetricThresholds, type OpsRealtimeTrafficSummary } from '@/api/admin/ops'
import type { OpsRequestDetailsPreset } from './OpsRequestDetailsModal.vue'
import { useAdminSettingsStore } from '@/stores'
import { formatDateTimeLocalInput, formatNumber } from '@/utils/format'
import { formatMemorySizeMB } from '../utils/opsFormatters'

type RealtimeWindow = '1min' | '5min' | '30min' | '1h'

interface Props {
  overview?: OpsDashboardOverview | null
  platform: string
  groupId: number | null
  timeRange: string
  queryMode: string
  loading: boolean
  lastUpdated: Date | null
  thresholds?: OpsMetricThresholds | null // 阈值配置
  autoRefreshEnabled?: boolean
  autoRefreshCountdown?: number
  fullscreen?: boolean
  customStartTime?: string | null
  customEndTime?: string | null
}

interface Emits {
  (e: 'update:platform', value: string): void
  (e: 'update:group', value: number | null): void
  (e: 'update:timeRange', value: string): void
  (e: 'update:queryMode', value: string): void
  (e: 'update:customTimeRange', startTime: string, endTime: string): void
  (e: 'refresh'): void
  (e: 'openRequestDetails', preset?: OpsRequestDetailsPreset): void
  (e: 'openErrorDetails', kind: 'request' | 'upstream'): void
  (e: 'openUpstreamSummary'): void
  (e: 'openSlaSummary'): void
  (e: 'openSettings'): void
  (e: 'openAlertRules'): void
  (e: 'enterFullscreen'): void
  (e: 'exitFullscreen'): void
}

const props = defineProps<Props>()
const emit = defineEmits<Emits>()

const { t } = useI18n()
const adminSettingsStore = useAdminSettingsStore()

const realtimeWindow = ref<RealtimeWindow>('1min')

const overview = computed(() => props.overview ?? null)
const systemMetrics = computed(() => overview.value?.system_metrics ?? null)

const REALTIME_WINDOW_MINUTES: Record<RealtimeWindow, number> = {
  '1min': 1,
  '5min': 5,
  '30min': 30,
  '1h': 60
}

const TOOLBAR_RANGE_MINUTES: Record<string, number> = {
  '5m': 5,
  '30m': 30,
  '1h': 60,
  '6h': 6 * 60,
  '24h': 24 * 60
}

const availableRealtimeWindows = computed(() => {
  const toolbarMinutes = TOOLBAR_RANGE_MINUTES[props.timeRange] ?? 60
  return (['1min', '5min', '30min', '1h'] as const).filter((w) => REALTIME_WINDOW_MINUTES[w] <= toolbarMinutes)
})

watch(
  () => props.timeRange,
  () => {
    // The realtime window must be inside the toolbar window; reset to keep UX predictable.
    const alreadyDefault = realtimeWindow.value === '1min'
    realtimeWindow.value = '1min'
    // Keep realtime traffic consistent with toolbar changes even when the window is already 1min.
    if (alreadyDefault) loadRealtimeTrafficSummary()
  }
)

// --- Filters ---

const showCustomTimeRangeDialog = ref(false)
const customRangeError = ref('')
const groupsError = ref(false)
const groupsLoading = ref(false)
const customStartTimeInput = ref('')
const customEndTimeInput = ref('')

function formatCustomTimeRangeLabel(startTime: string, endTime: string): string {
  const start = new Date(startTime)
  const end = new Date(endTime)
  const formatDate = (d: Date) => {
    const month = String(d.getMonth() + 1).padStart(2, '0')
    const day = String(d.getDate()).padStart(2, '0')
    const hour = String(d.getHours()).padStart(2, '0')
    const minute = String(d.getMinutes()).padStart(2, '0')
    return `${month}-${day} ${hour}:${minute}`
  }
  return `${formatDate(start)} ~ ${formatDate(end)}`
}

const groups = ref<Array<{ id: number; name: string; platform: string }>>([])

const platformOptions = computed(() => [
  { value: '', label: t('common.all') },
  ...CONCRETE_PLATFORM_OPTIONS
])

const timeRangeOptions = computed(() => [
  { value: '5m', label: t('admin.ops.timeRange.5m'), icon: 'clock' },
  { value: '30m', label: t('admin.ops.timeRange.30m'), icon: 'clock' },
  { value: '1h', label: t('admin.ops.timeRange.1h'), icon: 'clock' },
  { value: '6h', label: t('admin.ops.timeRange.6h'), icon: 'clock' },
  { value: '24h', label: t('admin.ops.timeRange.24h'), icon: 'clock' },
  {
    value: 'custom',
    icon: 'clock',
    label: props.timeRange === 'custom' && props.customStartTime && props.customEndTime
      ? `${t('admin.ops.timeRange.custom')} (${formatCustomTimeRangeLabel(props.customStartTime, props.customEndTime)})`
      : t('admin.ops.timeRange.custom')
  }
])

const groupOptions = computed(() => {
  const filtered = props.platform ? groups.value.filter((g) => g.platform === props.platform) : groups.value
  return [{ value: '' as const, label: t('common.all') }, ...filtered.map((g) => ({ value: g.id, label: g.name, platform: g.platform }))]
})

watch(
  () => props.platform,
  (newPlatform) => {
    if (!newPlatform) return
    const currentGroup = groups.value.find((g) => g.id === props.groupId)
    if (currentGroup && currentGroup.platform !== newPlatform) {
      emit('update:group', null)
    }
  }
)

async function loadGroups() {
  groupsLoading.value = true
  groupsError.value = false
  try {
    const list = await adminAPI.groups.getAll()
    groups.value = list.map((g) => ({ id: g.id, name: g.name, platform: g.platform }))
  } catch {
    groupsError.value = true
  } finally {
    groupsLoading.value = false
  }
}
onMounted(loadGroups)

function handlePlatformChange(val: string | number | boolean | null) {
  emit('update:platform', String(val || ''))
}

function handleGroupChange(val: string | number | boolean | null) {
  if (val === null || val === '' || typeof val === 'boolean') {
    emit('update:group', null)
    return
  }
  const id = typeof val === 'number' ? val : Number.parseInt(String(val), 10)
  emit('update:group', Number.isFinite(id) && id > 0 ? id : null)
}

function handleTimeRangeChange(val: string | number | boolean | null) {
  const newValue = String(val || '1h')
  if (newValue === 'custom') {
    customRangeError.value = ''
    // Default to the previous local hour.
    const now = new Date()
    const oneHourAgo = new Date(now.getTime() - 60 * 60 * 1000)
    customStartTimeInput.value = formatDateTimeLocalInput(oneHourAgo.getTime() / 1000)
    customEndTimeInput.value = formatDateTimeLocalInput(now.getTime() / 1000)
    showCustomTimeRangeDialog.value = true
  } else {
    emit('update:timeRange', newValue)
  }
}

function handleCustomTimeRangeConfirm() {
  const start = new Date(customStartTimeInput.value)
  const end = new Date(customEndTimeInput.value)
  if (!Number.isFinite(start.getTime()) || !Number.isFinite(end.getTime()) || start >= end) {
    customRangeError.value = t('admin.ops.customTimeRange.invalidRange')
    return
  }
  customRangeError.value = ''
  const startTime = start.toISOString()
  const endTime = end.toISOString()
  // Emit custom time range first so the parent can build correct API params
  // when it reacts to timeRange switching to "custom".
  emit('update:customTimeRange', startTime, endTime)
  emit('update:timeRange', 'custom')
  showCustomTimeRangeDialog.value = false
}

function handleCustomTimeRangeCancel() {
  showCustomTimeRangeDialog.value = false
  // 如果当前不是 custom，不需要做任何事
  // 如果当前是 custom，保持不变
}

function openDetails(preset?: OpsRequestDetailsPreset) {
  emit('openRequestDetails', preset)
}

function openErrorDetails(kind: 'request' | 'upstream') {
  emit('openErrorDetails', kind)
}

// --- Threshold checking helpers ---
type ThresholdLevel = 'normal' | 'warning' | 'critical'

function getSLAThresholdLevel(slaPercent: number | null): ThresholdLevel {
  if (slaPercent == null) return 'normal'
  const threshold = props.thresholds?.sla_percent_min
  if (threshold == null) return 'normal'

  // SLA is "higher is better":
  // - below threshold => critical
  // - within +0.1% buffer => warning
  const warningBuffer = 0.1

  if (slaPercent < threshold) return 'critical'
  if (slaPercent < threshold + warningBuffer) return 'warning'
  return 'normal'
}

function getTTFTThresholdLevel(ttftMs: number | null): ThresholdLevel {
  if (ttftMs == null) return 'normal'
  const threshold = props.thresholds?.ttft_p99_ms_max
  if (threshold == null) return 'normal'
  if (ttftMs >= threshold) return 'critical'
  if (ttftMs >= threshold * 0.8) return 'warning'
  return 'normal'
}

function getRequestErrorRateThresholdLevel(errorRatePercent: number | null): ThresholdLevel {
  if (errorRatePercent == null) return 'normal'
  const threshold = props.thresholds?.request_error_rate_percent_max
  if (threshold == null) return 'normal'
  if (errorRatePercent >= threshold) return 'critical'
  if (errorRatePercent >= threshold * 0.8) return 'warning'
  return 'normal'
}

function getUpstreamErrorRateThresholdLevel(upstreamErrorRatePercent: number | null): ThresholdLevel {
  if (upstreamErrorRatePercent == null) return 'normal'
  const threshold = props.thresholds?.upstream_error_rate_percent_max
  if (threshold == null) return 'normal'
  if (upstreamErrorRatePercent >= threshold) return 'critical'
  if (upstreamErrorRatePercent >= threshold * 0.8) return 'warning'
  return 'normal'
}

function getThresholdColorClass(level: ThresholdLevel): string {
  switch (level) {
    case 'critical':
      return 'ops-danger'
    case 'warning':
      return 'ops-warning'
    default:
      return 'ops-success'
  }
}

// --- Realtime / Overview labels ---

const totalRequestsLabel = computed(() => formatNumber(overview.value?.request_count_total ?? 0))
const totalTokensLabel = computed(() => formatNumber(overview.value?.token_consumed ?? 0))

const realtimeTrafficSummary = ref<OpsRealtimeTrafficSummary | null>(null)
const realtimeTrafficLoading = ref(false)

function makeZeroRealtimeTrafficSummary(): OpsRealtimeTrafficSummary {
  const now = new Date().toISOString()
  return {
    window: realtimeWindow.value,
    start_time: now,
    end_time: now,
    platform: props.platform,
    group_id: props.groupId,
    qps: { current: 0, peak: 0, avg: 0 },
    tps: { current: 0, peak: 0, avg: 0 }
  }
}

let trafficSequence = 0
const realtimeTrafficError = ref(false)
onBeforeUnmount(() => { trafficSequence++ })
async function loadRealtimeTrafficSummary() {
  const sequence = ++trafficSequence
  if (!adminSettingsStore.opsRealtimeMonitoringEnabled) {
    realtimeTrafficSummary.value = makeZeroRealtimeTrafficSummary()
    realtimeTrafficLoading.value = false
    realtimeTrafficError.value = false
    return
  }
  realtimeTrafficLoading.value = true
  realtimeTrafficError.value = false
  try {
    const res = await opsAPI.getRealtimeTrafficSummary(realtimeWindow.value, props.platform, props.groupId)
    if (sequence !== trafficSequence) return
    if (res && res.enabled === false) adminSettingsStore.setOpsRealtimeMonitoringEnabledLocal(false)
    realtimeTrafficSummary.value = res?.summary ?? null
  } catch {
    if (sequence === trafficSequence) realtimeTrafficError.value = true
  } finally {
    if (sequence === trafficSequence) realtimeTrafficLoading.value = false
  }
}

watch(
  () => [realtimeWindow.value, props.platform, props.groupId] as const,
  () => {
    realtimeTrafficSummary.value = null
    loadRealtimeTrafficSummary()
  },
  { immediate: true }
)

watch(
  () => adminSettingsStore.opsRealtimeMonitoringEnabled,
  (enabled) => {
    if (!enabled) {
      loadRealtimeTrafficSummary()
    } else {
      loadRealtimeTrafficSummary()
    }
  }
)

// Realtime traffic refresh follows the parent (OpsDashboard) refresh cadence.
watch(
  () => [props.autoRefreshEnabled, props.autoRefreshCountdown, props.loading] as const,
  ([enabled, countdown, loading]) => {
    if (!enabled) return
    if (loading) return
    // Treat countdown reset (or reaching 0) as a refresh boundary.
    if (countdown === 0) {
      loadRealtimeTrafficSummary()
    }
  }
)

// no-op: parent controls refresh cadence

const displayRealTimeQps = computed(() => {
  const v = realtimeTrafficSummary.value?.qps?.current
  return typeof v === 'number' && Number.isFinite(v) ? v.toFixed(1) : '-'
})

const displayRealTimeTps = computed(() => {
  const v = realtimeTrafficSummary.value?.tps?.current
  return typeof v === 'number' && Number.isFinite(v) ? v.toFixed(1) : '-'
})

const realtimeQpsPeakLabel = computed(() => {
  const v = realtimeTrafficSummary.value?.qps?.peak
  return typeof v === 'number' && Number.isFinite(v) ? v.toFixed(1) : '-'
})
const realtimeTpsPeakLabel = computed(() => {
  const v = realtimeTrafficSummary.value?.tps?.peak
  return typeof v === 'number' && Number.isFinite(v) ? v.toFixed(1) : '-'
})
const realtimeQpsAvgLabel = computed(() => {
  const v = realtimeTrafficSummary.value?.qps?.avg
  return typeof v === 'number' && Number.isFinite(v) ? v.toFixed(1) : '-'
})
const realtimeTpsAvgLabel = computed(() => {
  const v = realtimeTrafficSummary.value?.tps?.avg
  return typeof v === 'number' && Number.isFinite(v) ? v.toFixed(1) : '-'
})

const qpsAvgLabel = computed(() => {
  const v = overview.value?.qps?.avg
  if (typeof v !== 'number') return '-'
  return v.toFixed(1)
})

const tpsAvgLabel = computed(() => {
  const v = overview.value?.tps?.avg
  if (typeof v !== 'number') return '-'
  return v.toFixed(1)
})

const slaPercent = computed(() => {
  const v = overview.value?.sla
  if (typeof v !== 'number') return null
  if ((overview.value?.request_count_sla ?? 0) <= 0) return null
  return v * 100
})

const errorRatePercent = computed(() => {
  const v = overview.value?.error_rate
  if (typeof v !== 'number') return null
  return v * 100
})

const upstreamErrorRatePercent = computed(() => {
  const v = overview.value?.upstream_error_rate
  if (typeof v !== 'number') return null
  return v * 100
})

const durationP99Ms = computed(() => overview.value?.duration?.p99_ms ?? null)
const durationP95Ms = computed(() => overview.value?.duration?.p95_ms ?? null)
const durationP90Ms = computed(() => overview.value?.duration?.p90_ms ?? null)
const durationP50Ms = computed(() => overview.value?.duration?.p50_ms ?? null)
const durationAvgMs = computed(() => overview.value?.duration?.avg_ms ?? null)
const durationMaxMs = computed(() => overview.value?.duration?.max_ms ?? null)

const ttftP99Ms = computed(() => overview.value?.ttft?.p99_ms ?? null)
const ttftP95Ms = computed(() => overview.value?.ttft?.p95_ms ?? null)
const ttftP90Ms = computed(() => overview.value?.ttft?.p90_ms ?? null)
const ttftP50Ms = computed(() => overview.value?.ttft?.p50_ms ?? null)
const ttftAvgMs = computed(() => overview.value?.ttft?.avg_ms ?? null)
const ttftMaxMs = computed(() => overview.value?.ttft?.max_ms ?? null)

// --- Health Score & Diagnosis (primary) ---

const isSystemIdle = computed(() => {
  const ov = overview.value
  if (!ov) return true
  const qps = ov.qps?.current
  const errorRate = ov.error_rate ?? 0
  return (qps ?? 0) === 0 && errorRate === 0
})

const healthScoreValue = computed<number | null>(() => {
  const v = overview.value?.health_score
  return typeof v === 'number' && Number.isFinite(v) ? v : null
})

const healthScoreClass = computed(() => {
  if (isSystemIdle.value) return 'ops-muted'
  const score = healthScoreValue.value
  if (score == null) return 'ops-muted'
  if (score >= 90) return 'ops-success'
  if (score >= 60) return 'ops-warning'
  return 'ops-danger'
})

interface DiagnosisItem {
  type: 'critical' | 'warning' | 'info'
  message: string
  impact: string
  action?: string
}

const diagnosisReport = computed<DiagnosisItem[]>(() => {
  const ov = overview.value
  if (!ov) return []

  const report: DiagnosisItem[] = []

  if (isSystemIdle.value) {
    report.push({
      type: 'info',
      message: t('admin.ops.diagnosis.idle'),
      impact: t('admin.ops.diagnosis.idleImpact')
    })
    return report
  }

  // Resource diagnostics (highest priority)
  const sm = ov.system_metrics
  if (sm) {
    if (sm.db_ok === false) {
      report.push({
        type: 'critical',
        message: t('admin.ops.diagnosis.dbDown'),
        impact: t('admin.ops.diagnosis.dbDownImpact'),
        action: t('admin.ops.diagnosis.dbDownAction')
      })
    }
    if (sm.redis_ok === false) {
      report.push({
        type: 'warning',
        message: t('admin.ops.diagnosis.redisDown'),
        impact: t('admin.ops.diagnosis.redisDownImpact'),
        action: t('admin.ops.diagnosis.redisDownAction')
      })
    }

    const cpuPct = sm.cpu_usage_percent ?? 0
    if (cpuPct > 90) {
      report.push({
        type: 'critical',
        message: t('admin.ops.diagnosis.cpuCritical', { usage: cpuPct.toFixed(1) }),
        impact: t('admin.ops.diagnosis.cpuCriticalImpact'),
        action: t('admin.ops.diagnosis.cpuCriticalAction')
      })
    } else if (cpuPct > 80) {
      report.push({
        type: 'warning',
        message: t('admin.ops.diagnosis.cpuHigh', { usage: cpuPct.toFixed(1) }),
        impact: t('admin.ops.diagnosis.cpuHighImpact'),
        action: t('admin.ops.diagnosis.cpuHighAction')
      })
    }

    const memPct = sm.memory_usage_percent ?? 0
    if (memPct > 90) {
      report.push({
        type: 'critical',
        message: t('admin.ops.diagnosis.memoryCritical', { usage: memPct.toFixed(1) }),
        impact: t('admin.ops.diagnosis.memoryCriticalImpact'),
        action: t('admin.ops.diagnosis.memoryCriticalAction')
      })
    } else if (memPct > 85) {
      report.push({
        type: 'warning',
        message: t('admin.ops.diagnosis.memoryHigh', { usage: memPct.toFixed(1) }),
        impact: t('admin.ops.diagnosis.memoryHighImpact'),
        action: t('admin.ops.diagnosis.memoryHighAction')
      })
    }
  }

  const ttftP99 = ov.ttft?.p99_ms ?? 0
  if (ttftP99 > 500) {
    report.push({
      type: 'warning',
      message: t('admin.ops.diagnosis.ttftHigh', { ttft: ttftP99.toFixed(0) }),
      impact: t('admin.ops.diagnosis.ttftHighImpact'),
      action: t('admin.ops.diagnosis.ttftHighAction')
    })
  }

  // Error rate diagnostics (adjusted thresholds)
  const upstreamRatePct = (ov.upstream_error_rate ?? 0) * 100
  if (upstreamRatePct > 5) {
    report.push({
      type: 'critical',
      message: t('admin.ops.diagnosis.upstreamCritical', { rate: upstreamRatePct.toFixed(2) }),
      impact: t('admin.ops.diagnosis.upstreamCriticalImpact'),
      action: t('admin.ops.diagnosis.upstreamCriticalAction')
    })
  } else if (upstreamRatePct > 2) {
    report.push({
      type: 'warning',
      message: t('admin.ops.diagnosis.upstreamHigh', { rate: upstreamRatePct.toFixed(2) }),
      impact: t('admin.ops.diagnosis.upstreamHighImpact'),
      action: t('admin.ops.diagnosis.upstreamHighAction')
    })
  }

  const errorPct = (ov.error_rate ?? 0) * 100
  if (errorPct > 3) {
    report.push({
      type: 'critical',
      message: t('admin.ops.diagnosis.errorHigh', { rate: errorPct.toFixed(2) }),
      impact: t('admin.ops.diagnosis.errorHighImpact'),
      action: t('admin.ops.diagnosis.errorHighAction')
    })
  } else if (errorPct > 0.5) {
    report.push({
      type: 'warning',
      message: t('admin.ops.diagnosis.errorElevated', { rate: errorPct.toFixed(2) }),
      impact: t('admin.ops.diagnosis.errorElevatedImpact'),
      action: t('admin.ops.diagnosis.errorElevatedAction')
    })
  }

  // SLA diagnostics
  const slaPct = (ov.sla ?? 0) * 100
  if (slaPct < 90) {
    report.push({
      type: 'critical',
      message: t('admin.ops.diagnosis.slaCritical', { sla: slaPct.toFixed(2) }),
      impact: t('admin.ops.diagnosis.slaCriticalImpact'),
      action: t('admin.ops.diagnosis.slaCriticalAction')
    })
  } else if (slaPct < 98) {
    report.push({
      type: 'warning',
      message: t('admin.ops.diagnosis.slaLow', { sla: slaPct.toFixed(2) }),
      impact: t('admin.ops.diagnosis.slaLowImpact'),
      action: t('admin.ops.diagnosis.slaLowAction')
    })
  }

  // Health score diagnostics (lowest priority)
  if (healthScoreValue.value != null) {
    if (healthScoreValue.value < 60) {
      report.push({
        type: 'critical',
        message: t('admin.ops.diagnosis.healthCritical', { score: healthScoreValue.value }),
        impact: t('admin.ops.diagnosis.healthCriticalImpact'),
        action: t('admin.ops.diagnosis.healthCriticalAction')
      })
    } else if (healthScoreValue.value < 90) {
      report.push({
        type: 'warning',
        message: t('admin.ops.diagnosis.healthLow', { score: healthScoreValue.value }),
        impact: t('admin.ops.diagnosis.healthLowImpact'),
        action: t('admin.ops.diagnosis.healthLowAction')
      })
    }
  }

  if (report.length === 0) {
    report.push({
      type: 'info',
      message: t('admin.ops.diagnosis.healthy'),
      impact: t('admin.ops.diagnosis.healthyImpact')
    })
  }

  return report
})

// --- System health (secondary) ---

function formatTimeShort(ts?: string | null): string {
  if (!ts) return '-'
  const d = new Date(ts)
  if (Number.isNaN(d.getTime())) return '-'
  return d.toLocaleTimeString()
}

const cpuPercentValue = computed<number | null>(() => {
  const v = systemMetrics.value?.cpu_usage_percent
  return typeof v === 'number' && Number.isFinite(v) ? v : null
})

const cpuPercentClass = computed(() => {
  const v = cpuPercentValue.value
  if (v == null) return ''
  if (v >= 95) return 'ops-danger'
  if (v >= 80) return 'ops-warning'
  return 'ops-success'
})

const memPercentValue = computed<number | null>(() => {
  const v = systemMetrics.value?.memory_usage_percent
  return typeof v === 'number' && Number.isFinite(v) ? v : null
})

const memPercentClass = computed(() => {
  const v = memPercentValue.value
  if (v == null) return ''
  if (v >= 95) return 'ops-danger'
  if (v >= 85) return 'ops-warning'
  return 'ops-success'
})

const dbConnActiveValue = computed<number | null>(() => {
  const v = systemMetrics.value?.db_conn_active
  return typeof v === 'number' && Number.isFinite(v) ? v : null
})

const dbConnIdleValue = computed<number | null>(() => {
  const v = systemMetrics.value?.db_conn_idle
  return typeof v === 'number' && Number.isFinite(v) ? v : null
})

const dbConnWaitingValue = computed<number | null>(() => {
  const v = systemMetrics.value?.db_conn_waiting
  return typeof v === 'number' && Number.isFinite(v) ? v : null
})

const dbConnOpenValue = computed<number | null>(() => {
  if (dbConnActiveValue.value == null || dbConnIdleValue.value == null) return null
  return dbConnActiveValue.value + dbConnIdleValue.value
})

const dbMaxOpenConnsValue = computed<number | null>(() => {
  const v = systemMetrics.value?.db_max_open_conns
  return typeof v === 'number' && Number.isFinite(v) ? v : null
})

const dbUsagePercent = computed<number | null>(() => {
  if (dbConnOpenValue.value == null || dbMaxOpenConnsValue.value == null || dbMaxOpenConnsValue.value <= 0) return null
  return Math.min(100, Math.max(0, (dbConnOpenValue.value / dbMaxOpenConnsValue.value) * 100))
})

const dbMiddleLabel = computed(() => {
  if (systemMetrics.value?.db_ok === false) return 'FAIL'
  if (dbUsagePercent.value != null) return `${dbUsagePercent.value.toFixed(0)}%`
  if (systemMetrics.value?.db_ok === true) return t('admin.ops.ok')
  return t('admin.ops.noData')
})

const dbMiddleClass = computed(() => {
  if (systemMetrics.value?.db_ok === false) return 'ops-danger'
  if (dbUsagePercent.value != null) {
    if (dbUsagePercent.value >= 90) return 'ops-danger'
    if (dbUsagePercent.value >= 70) return 'ops-warning'
    return 'ops-success'
  }
  if (systemMetrics.value?.db_ok === true) return 'ops-success'
  return ''
})

const redisConnTotalValue = computed<number | null>(() => {
  const v = systemMetrics.value?.redis_conn_total
  return typeof v === 'number' && Number.isFinite(v) ? v : null
})

const redisConnIdleValue = computed<number | null>(() => {
  const v = systemMetrics.value?.redis_conn_idle
  return typeof v === 'number' && Number.isFinite(v) ? v : null
})

const redisConnActiveValue = computed<number | null>(() => {
  if (redisConnTotalValue.value == null || redisConnIdleValue.value == null) return null
  return Math.max(redisConnTotalValue.value - redisConnIdleValue.value, 0)
})

const redisPoolSizeValue = computed<number | null>(() => {
  const v = systemMetrics.value?.redis_pool_size
  return typeof v === 'number' && Number.isFinite(v) ? v : null
})

const redisUsagePercent = computed<number | null>(() => {
  if (redisConnTotalValue.value == null || redisPoolSizeValue.value == null || redisPoolSizeValue.value <= 0) return null
  return Math.min(100, Math.max(0, (redisConnTotalValue.value / redisPoolSizeValue.value) * 100))
})

const redisMiddleLabel = computed(() => {
  if (systemMetrics.value?.redis_ok === false) return 'FAIL'
  if (redisUsagePercent.value != null) return `${redisUsagePercent.value.toFixed(0)}%`
  if (systemMetrics.value?.redis_ok === true) return t('admin.ops.ok')
  return t('admin.ops.noData')
})

const redisMiddleClass = computed(() => {
  if (systemMetrics.value?.redis_ok === false) return 'ops-danger'
  if (redisUsagePercent.value != null) {
    if (redisUsagePercent.value >= 90) return 'ops-danger'
    if (redisUsagePercent.value >= 70) return 'ops-warning'
    return 'ops-success'
  }
  if (systemMetrics.value?.redis_ok === true) return 'ops-success'
  return ''
})

const goroutineCountValue = computed<number | null>(() => {
  const v = systemMetrics.value?.goroutine_count
  return typeof v === 'number' && Number.isFinite(v) ? v : null
})

const goroutinesWarnThreshold = 8_000
const goroutinesCriticalThreshold = 15_000

const goroutineStatus = computed<'ok' | 'warning' | 'critical' | 'unknown'>(() => {
  const n = goroutineCountValue.value
  if (n == null) return 'unknown'
  if (n >= goroutinesCriticalThreshold) return 'critical'
  if (n >= goroutinesWarnThreshold) return 'warning'
  return 'ok'
})

const goroutineStatusLabel = computed(() => {
  switch (goroutineStatus.value) {
    case 'ok':
      return t('admin.ops.ok')
    case 'warning':
      return t('common.warning')
    case 'critical':
      return t('common.critical')
    default:
      return t('admin.ops.noData')
  }
})

const goroutineStatusClass = computed(() => {
  switch (goroutineStatus.value) {
    case 'ok':
      return 'ops-success'
    case 'warning':
      return 'ops-warning'
    case 'critical':
      return 'ops-danger'
    default:
      return ''
  }
})

const jobHeartbeats = computed(() => overview.value?.job_heartbeats ?? [])

const jobsStatus = computed<'ok' | 'warn' | 'unknown'>(() => {
  const list = jobHeartbeats.value
  if (!list.length) return 'unknown'
  for (const hb of list) {
    if (!hb) continue
    if (hb.last_error_at && (!hb.last_success_at || hb.last_error_at > hb.last_success_at)) return 'warn'
  }
  return 'ok'
})

const jobsWarnCount = computed(() => {
  let warn = 0
  for (const hb of jobHeartbeats.value) {
    if (!hb) continue
    if (hb.last_error_at && (!hb.last_success_at || hb.last_error_at > hb.last_success_at)) warn++
  }
  return warn
})

const jobsStatusLabel = computed(() => {
  switch (jobsStatus.value) {
    case 'ok':
      return t('admin.ops.ok')
    case 'warn':
      return t('common.warning')
    default:
      return t('admin.ops.noData')
  }
})

const jobsStatusClass = computed(() => {
  switch (jobsStatus.value) {
    case 'ok':
      return 'ops-success'
    case 'warn':
      return 'ops-warning'
    default:
      return ''
  }
})

const showJobsDetails = ref(false)

function openJobsDetails() {
  showJobsDetails.value = true
}

function handleToolbarRefresh() {
  loadRealtimeTrafficSummary()
  emit('refresh')
}

const realtimeOptions = computed(() => availableRealtimeWindows.value.map(value => ({ value, label: value })))
const healthTone = computed<Tone>(() => isSystemIdle.value || healthScoreValue.value == null ? 'neutral' : healthScoreValue.value >= 90 ? 'success' : healthScoreValue.value >= 60 ? 'warning' : 'danger')
const durationDetails = computed(() => [ ['P95', durationP95Ms.value], ['P90', durationP90Ms.value], ['P50', durationP50Ms.value], ['Avg', durationAvgMs.value], ['Max', durationMaxMs.value] ] as const)
const ttftDetails = computed(() => [ ['P95', ttftP95Ms.value], ['P90', ttftP90Ms.value], ['P50', ttftP50Ms.value], ['Avg', ttftAvgMs.value], ['Max', ttftMaxMs.value] ] as const)
function formatMetric(value: number | null | undefined) { return typeof value === 'number' && Number.isFinite(value) ? value.toLocaleString(undefined, { maximumFractionDigits: 2 }) : '-' }
function diagnosisTone(type: DiagnosisItem['type']): Tone { return type === 'critical' ? 'danger' : type === 'warning' ? 'warning' : 'info' }
</script>

<template>
  <section class="ops-overview" :data-fullscreen="!!fullscreen">
    <PPageHeader :title="t('admin.ops.title')">
      <template #actions>
        <PTooltip v-if="!fullscreen" :content="t('common.refresh')">
          <template #trigger><PIconButton icon="refresh" :label="t('common.refresh')" :tooltip="false" :loading="loading" @click="handleToolbarRefresh" /></template>
        </PTooltip>
        <PTooltip v-if="!fullscreen" :content="t('admin.ops.alertRules.title')">
          <template #trigger><PIconButton icon="bell" :label="t('admin.ops.alertRules.title')" :tooltip="false" @click="emit('openAlertRules')" /></template>
        </PTooltip>
        <PTooltip v-if="!fullscreen" :content="t('admin.ops.settings.title')">
          <template #trigger><PIconButton icon="cog" :label="t('admin.ops.settings.title')" :tooltip="false" @click="emit('openSettings')" /></template>
        </PTooltip>
        <PTooltip :content="t(fullscreen ? 'admin.ops.fullscreen.exit' : 'admin.ops.fullscreen.enter')">
          <template #trigger><PIconButton :icon="fullscreen ? 'x' : 'externalLink'" :label="t(fullscreen ? 'admin.ops.fullscreen.exit' : 'admin.ops.fullscreen.enter')" :tooltip="false" @click="fullscreen ? emit('exitFullscreen') : emit('enterFullscreen')" /></template>
        </PTooltip>
      </template>
    </PPageHeader>
    <div class="ops-toolbar">
      <div v-if="!fullscreen" class="ops-filters">
        <PSelect :model-value="platform" :options="platformOptions" :label="t('admin.ops.platformFilter')" @update:model-value="handlePlatformChange" />
        <PSelect :model-value="groupId ?? ''" :options="groupOptions" :label="t('admin.ops.groupFilter')" :disabled="groupsLoading" @update:model-value="handleGroupChange" />
        <PSelect :model-value="timeRange" :options="timeRangeOptions" :label="t('admin.ops.timeRangeLabel')" @update:model-value="handleTimeRangeChange" />
      </div>
      <div class="ops-refresh-state">
        <PStatusBadge :tone="loading ? 'neutral' : 'success'" :label="t(loading ? 'admin.ops.loadingText' : 'admin.ops.ready')" />
        <span>{{ t('common.refresh') }} {{ lastUpdated ? lastUpdated.toLocaleString() : t('common.unknown') }}</span>
        <span v-if="autoRefreshEnabled && autoRefreshCountdown !== undefined">{{ t('admin.ops.autoRefreshRemaining', { seconds: autoRefreshCountdown }) }}</span>
      </div>
    </div>
    <PInlineAlert v-if="groupsError" tone="warning" :title="t('admin.ops.groupLoadFailed')"><template #actions><PButton variant="ghost" @click="loadGroups">{{ t('common.retry') }}</PButton></template></PInlineAlert>

    <template v-if="overview">
      <div class="ops-health-traffic">
        <section class="ops-health">
          <div class="ops-section-heading"><h2>{{ t('admin.ops.health') }}</h2><PBadge :tone="healthTone">{{ isSystemIdle ? t('admin.ops.idleStatus') : healthScoreValue == null ? t('admin.ops.noData') : healthScoreValue >= 90 ? t('admin.ops.healthyStatus') : t('admin.ops.riskyStatus') }}</PBadge></div>
          <strong class="ops-health-score" :class="healthScoreClass">{{ healthScoreValue == null ? '-' : formatMetric(healthScoreValue) }}<small>/ 100</small></strong>
          <PProgress v-if="healthScoreValue != null" :value="Math.min(100, Math.max(0, healthScoreValue))" :label="t('admin.ops.health')" :tone="healthTone" />
          <details class="ops-disclosure">
            <summary>{{ t('admin.ops.diagnosis.title') }}</summary>
            <div class="ops-diagnosis">
              <PInlineAlert v-for="(item, index) in diagnosisReport" :key="index" :title="item.message" :tone="diagnosisTone(item.type)"><p>{{ item.impact }}</p><p v-if="item.action">{{ item.action }}</p></PInlineAlert>
            </div>
          </details>
        </section>
        <section class="ops-traffic" :aria-busy="realtimeTrafficLoading">
          <div class="ops-section-heading"><h2>{{ t('admin.ops.realtime.title') }}</h2><PSegmentedControl v-model="realtimeWindow" :options="realtimeOptions" :label="t('admin.ops.timeRangeLabel')" /></div>
          <PInlineAlert v-if="realtimeTrafficError" tone="warning" :title="t('admin.ops.trafficLoadFailed')"><template #actions><PButton variant="ghost" @click="loadRealtimeTrafficSummary">{{ t('common.retry') }}</PButton></template></PInlineAlert>
          <div class="ops-live-metrics"><PStat label="QPS" :value="displayRealTimeQps" /><PStat :label="t('admin.ops.tps')" :value="displayRealTimeTps" /></div>
          <dl class="ops-traffic-summary"><div><dt>{{ t('admin.ops.peak') }} QPS</dt><dd>{{ realtimeQpsPeakLabel }}</dd></div><div><dt>{{ t('admin.ops.average') }} QPS</dt><dd>{{ realtimeQpsAvgLabel }}</dd></div><div><dt>{{ t('admin.ops.peak') }} {{ t('admin.ops.tps') }}</dt><dd>{{ realtimeTpsPeakLabel }}</dd></div><div><dt>{{ t('admin.ops.average') }} {{ t('admin.ops.tps') }}</dt><dd>{{ realtimeTpsAvgLabel }}</dd></div></dl>
        </section>
      </div>
      <div class="ops-metric-grid">
        <section class="ops-metric">
          <div class="ops-section-heading"><h2>{{ t('admin.ops.requestsTitle') }}</h2><PIconButton v-if="!fullscreen" icon="arrowRight" :label="t('admin.ops.requestDetails.title')" @click="openDetails({ title: t('admin.ops.requestDetails.title') })" /></div>
          <PStat :label="t('admin.ops.requests')" :value="totalRequestsLabel" />
          <dl class="ops-submetrics"><div><dt>{{ t('admin.ops.tokens') }}</dt><dd>{{ totalTokensLabel }}</dd></div><div><dt>{{ t('admin.ops.avgQps') }}</dt><dd>{{ qpsAvgLabel }}</dd></div><div><dt>{{ t('admin.ops.avgTps') }}</dt><dd>{{ tpsAvgLabel }}</dd></div></dl>
        </section>
        <section class="ops-metric">
          <div class="ops-section-heading"><h2>{{ t('admin.ops.sla') }}</h2><PIconButton v-if="!fullscreen" icon="arrowRight" :label="t('admin.ops.requestDetails.title')" @click="openDetails({ title: t('admin.ops.requestDetails.title'), kind: 'error' })" /></div>
          <strong class="ops-value" :class="getThresholdColorClass(getSLAThresholdLevel(slaPercent))">{{ slaPercent == null ? '-' : slaPercent.toFixed(3) + '%' }}</strong>
          <dl class="ops-submetrics"><div><dt>{{ t('admin.ops.exceptions') }}</dt><dd>{{ formatNumber((overview.request_count_sla ?? 0) - (overview.success_count ?? 0)) }}</dd></div></dl>
          <PButton v-if="!fullscreen" variant="ghost" @click="emit('openSlaSummary')">{{ t('admin.ops.errorDetails.slaSummaryButton') }}</PButton>
        </section>
        <section class="ops-metric">
          <div class="ops-section-heading"><h2>{{ t('admin.ops.requestErrors') }}</h2><PIconButton v-if="!fullscreen" icon="arrowRight" :label="t('admin.ops.errorDetails.requestErrors')" @click="openErrorDetails('request')" /></div>
          <strong class="ops-value" :class="getThresholdColorClass(getRequestErrorRateThresholdLevel(errorRatePercent))">{{ errorRatePercent == null ? '-' : errorRatePercent.toFixed(2) + '%' }}</strong>
          <dl class="ops-submetrics"><div><dt>{{ t('admin.ops.errorCount') }}</dt><dd>{{ formatNumber(overview.error_count_sla ?? 0) }}</dd></div><div><dt>{{ t('admin.ops.businessLimited') }}</dt><dd>{{ formatNumber(overview.business_limited_count ?? 0) }}</dd></div></dl>
        </section>
        <section class="ops-metric">
          <div class="ops-section-heading"><h2>{{ t('admin.ops.upstreamErrors') }}</h2><PIconButton v-if="!fullscreen" icon="arrowRight" :label="t('admin.ops.errorDetails.upstreamErrors')" @click="openErrorDetails('upstream')" /></div>
          <strong class="ops-value" :class="getThresholdColorClass(getUpstreamErrorRateThresholdLevel(upstreamErrorRatePercent))">{{ upstreamErrorRatePercent == null ? '-' : upstreamErrorRatePercent.toFixed(2) + '%' }}</strong>
          <dl class="ops-submetrics"><div><dt>{{ t('admin.ops.errorCount') }}</dt><dd>{{ formatNumber(overview.upstream_error_count_excl_429_529 ?? 0) }}</dd></div><div><dt>429 / 529</dt><dd>{{ formatNumber(overview.upstream_429_count ?? 0) }} / {{ formatNumber(overview.upstream_529_count ?? 0) }}</dd></div></dl>
          <PButton v-if="!fullscreen" variant="ghost" @click="emit('openUpstreamSummary')">{{ t('admin.ops.errorDetails.summaryButton') }}</PButton>
        </section>
        <section class="ops-metric">
          <div class="ops-section-heading"><h2>{{ t('admin.ops.latencyDuration') }}</h2><PIconButton v-if="!fullscreen" icon="arrowRight" :label="t('admin.ops.latencyDuration')" @click="openDetails({ title: t('admin.ops.latencyDuration'), sort: 'duration_desc' })" /></div>
          <strong class="ops-value">{{ formatMetric(durationP99Ms) }}<small>ms (P99)</small></strong>
          <dl class="ops-submetrics"><div v-for="[name, value] in durationDetails" :key="name"><dt>{{ name }}</dt><dd>{{ formatMetric(value) }} ms</dd></div></dl>
        </section>
        <section class="ops-metric">
          <div class="ops-section-heading"><h2>TTFT</h2><PIconButton v-if="!fullscreen" icon="arrowRight" :label="t('admin.ops.ttftLabel')" @click="openDetails({ title: t('admin.ops.ttftLabel'), kind: 'success', sort: 'ttft_desc' })" /></div>
          <strong class="ops-value" :class="getThresholdColorClass(getTTFTThresholdLevel(ttftP99Ms))">{{ formatMetric(ttftP99Ms) }}<small>ms (P99)</small></strong>
          <dl class="ops-submetrics"><div v-for="[name, value] in ttftDetails" :key="name"><dt>{{ name }}</dt><dd :class="getThresholdColorClass(getTTFTThresholdLevel(value))">{{ formatMetric(value) }} ms</dd></div></dl>
        </section>
        <section class="ops-metric" data-testid="output-tps-card">
          <div class="ops-section-heading"><h2>{{ t('admin.ops.outputTps') }}</h2></div>
          <div class="ops-value"><strong data-testid="output-tps-p50">{{ overview.output_tps?.p50?.toFixed(1) ?? '—' }}</strong><small>tok/s (P50)</small></div>
          <dl class="ops-submetrics"><div v-for="metric in ['p5', 'p10', 'avg'] as const" :key="metric"><dt>{{ metric.toUpperCase() }}</dt><dd :data-testid="'output-tps-' + metric">{{ overview.output_tps?.[metric]?.toFixed(1) ?? '—' }}</dd></div></dl>
          <p class="ops-muted" data-testid="output-tps-samples">{{ t('admin.ops.outputTpsSamples', { count: overview.output_tps == null ? '—' : formatNumber(overview.output_tps.sample_count) }) }}</p>
        </section>
      </div>
      <div class="ops-resources">
        <section><h2>CPU</h2><strong :class="cpuPercentClass">{{ cpuPercentValue == null ? '-' : cpuPercentValue.toFixed(1) + '%' }}</strong><p>{{ t('common.warning') }} 80% · {{ t('common.critical') }} 95%</p></section>
        <section><h2>{{ t('admin.ops.memory') }}</h2><strong :class="memPercentClass">{{ memPercentValue == null ? '-' : memPercentValue.toFixed(1) + '%' }}</strong><p>{{ systemMetrics?.memory_used_mb == null || systemMetrics?.memory_total_mb == null ? '-' : formatMemorySizeMB(systemMetrics.memory_used_mb) + ' / ' + formatMemorySizeMB(systemMetrics.memory_total_mb) }}</p></section>
        <section><h2>{{ t('admin.ops.db') }}</h2><strong :class="dbMiddleClass">{{ dbMiddleLabel }}</strong><p>{{ t('admin.ops.conns') }} {{ dbConnOpenValue ?? '-' }} / {{ dbMaxOpenConnsValue ?? '-' }}</p><p>{{ t('admin.ops.active') }} {{ dbConnActiveValue ?? '-' }} · {{ t('admin.ops.idle') }} {{ dbConnIdleValue ?? '-' }} · {{ t('admin.ops.waiting') }} {{ dbConnWaitingValue ?? '-' }}</p></section>
        <section><h2>Redis</h2><strong :class="redisMiddleClass">{{ redisMiddleLabel }}</strong><p>{{ t('admin.ops.conns') }} {{ redisConnTotalValue ?? '-' }} / {{ redisPoolSizeValue ?? '-' }}</p><p>{{ t('admin.ops.active') }} {{ redisConnActiveValue ?? '-' }} · {{ t('admin.ops.idle') }} {{ redisConnIdleValue ?? '-' }}</p></section>
        <section><h2>{{ t('admin.ops.goroutines') }}</h2><strong :class="goroutineStatusClass">{{ goroutineStatusLabel }}</strong><p>{{ t('admin.ops.current') }} {{ goroutineCountValue ?? '-' }} · {{ t('admin.ops.queue') }} {{ systemMetrics?.concurrency_queue_depth ?? '-' }}</p><p>{{ t('common.warning') }} {{ goroutinesWarnThreshold }} · {{ t('common.critical') }} {{ goroutinesCriticalThreshold }}</p></section>
        <section><div class="ops-section-heading"><h2>{{ t('admin.ops.jobs') }}</h2><PIconButton v-if="!fullscreen" icon="arrowRight" :label="t('admin.ops.jobs')" @click="openJobsDetails" /></div><strong :class="jobsStatusClass">{{ jobsStatusLabel }}</strong><p>{{ t('common.total') }} {{ jobHeartbeats.length }} · {{ t('common.warning') }} {{ jobsWarnCount }}</p></section>
      </div>
      <p v-if="systemMetrics?.created_at" class="ops-collected-at">{{ t('admin.ops.collectedAt') }} {{ formatTimeShort(systemMetrics.created_at) }} · {{ t('admin.ops.window') }} {{ systemMetrics.window_minutes }} min</p>
    </template>
    <details v-if="overview && !fullscreen" class="ops-definitions ops-disclosure">
      <summary>{{ t('admin.ops.metricDefinitions') }}</summary>
      <dl class="ops-submetrics"><div v-for="key in ['totalRequests', 'qps', 'sla', 'latency', 'ttft', 'errors', 'upstreamErrors', 'outputTps', 'cpu', 'memory', 'db', 'redis', 'goroutines', 'jobs']" :key="key"><dd>{{ t('admin.ops.tooltips.' + key) }}</dd></div></dl>
    </details>
    <PDialog v-model:open="showJobsDetails" :title="t('admin.ops.jobs')" :close-label="t('common.close')" width="wide">
      <p v-if="!jobHeartbeats.length">{{ t('admin.ops.noData') }}</p>
      <div v-for="hb in jobHeartbeats" :key="hb.job_name" class="ops-job">
        <div class="ops-section-heading"><h3>{{ hb.job_name }}</h3><span>{{ hb.last_duration_ms == null ? '-' : hb.last_duration_ms + ' ms' }}</span></div>
        <dl class="ops-submetrics"><div><dt>{{ t('admin.ops.updatedAt') }}</dt><dd>{{ formatTimeShort(hb.updated_at) }}</dd></div><div><dt>{{ t('admin.ops.lastRun') }}</dt><dd>{{ formatTimeShort(hb.last_run_at) }}</dd></div><div><dt>{{ t('admin.ops.lastSuccess') }}</dt><dd>{{ formatTimeShort(hb.last_success_at) }}</dd></div><div><dt>{{ t('admin.ops.lastError') }}</dt><dd>{{ formatTimeShort(hb.last_error_at) }}</dd></div><div><dt>{{ t('admin.ops.result') }}</dt><dd>{{ hb.last_result || '-' }}</dd></div></dl>
        <PInlineAlert v-if="hb.last_error" tone="danger">{{ hb.last_error }}</PInlineAlert>
      </div>
    </PDialog>
    <PDialog v-model:open="showCustomTimeRangeDialog" :title="t('admin.ops.timeRange.custom')" :close-label="t('common.close')">
      <form class="ops-range-form" @submit.prevent="handleCustomTimeRangeConfirm">
        <PFormField id="ops-custom-start" :label="t('admin.ops.customTimeRange.startTime')"><PInput id="ops-custom-start" v-model="customStartTimeInput" type="datetime-local" required /></PFormField>
        <PFormField id="ops-custom-end" :label="t('admin.ops.customTimeRange.endTime')"><PInput id="ops-custom-end" v-model="customEndTimeInput" type="datetime-local" required /></PFormField>
        <PInlineAlert v-if="customRangeError" tone="danger">{{ customRangeError }}</PInlineAlert>
        <div class="ops-dialog-actions"><PButton variant="secondary" @click="handleCustomTimeRangeCancel">{{ t('common.cancel') }}</PButton><PButton type="submit">{{ t('common.confirm') }}</PButton></div>
      </form>
    </PDialog>
  </section>
</template>

<style scoped>
.ops-overview {
  display: grid;
  gap: 16px;
  min-width: 0;
  container-type: inline-size;
  padding: 16px;
  border: 1px solid var(--p-color-border-subtle);
  border-radius: var(--p-radius-surface);
  background: var(--p-color-surface);
  color: var(--p-color-text);
}
.ops-toolbar, .ops-section-heading { display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: 12px; }
.ops-toolbar { padding-block-end: 12px; border-bottom: 1px solid var(--p-color-border-subtle); }
.ops-filters { display: grid; grid-template-columns: minmax(120px, 1fr) minmax(160px, 1.3fr) minmax(130px, 1fr); gap: 8px; max-width: 100%; }
.ops-filters > * { min-width: 0; }
.ops-refresh-state { display: flex; flex-wrap: wrap; align-items: center; gap: 8px 12px; font-size: 12px; color: var(--p-color-text-secondary); }
.ops-health-traffic { display: grid; grid-template-columns: minmax(240px, 1fr) minmax(0, 2fr); border-bottom: 1px solid var(--p-color-border-subtle); }
.ops-health, .ops-traffic { display: grid; align-content: start; gap: 16px; padding: 20px 0; min-width: 0; }
.ops-traffic { padding-left: 24px; margin-left: 24px; border-left: 1px solid var(--p-color-border-subtle); }
.ops-section-heading h2, .ops-resources h2 { margin: 0; font-size: 13px; font-weight: 600; }
.ops-health-score { font-size: 32px; font-weight: 600; font-variant-numeric: tabular-nums; }
.ops-health-score small, .ops-value small { font-size: 12px; font-weight: 400; margin-left: 8px; color: var(--p-color-text-secondary); }
.ops-live-metrics, .ops-traffic-summary { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 12px 24px; }
.ops-traffic-summary, .ops-submetrics { margin: 0; font-size: 12px; }
.ops-traffic-summary > div, .ops-submetrics > div { display: flex; flex-wrap: wrap; justify-content: space-between; gap: 4px 12px; }
.ops-traffic-summary dt, .ops-submetrics dt, .ops-muted { color: var(--p-color-text-secondary); }
.ops-traffic-summary dd, .ops-submetrics dd { margin: 0; font-variant-numeric: tabular-nums; overflow-wrap: anywhere; }
.ops-metric-grid { display: grid; grid-template-columns: repeat(4, minmax(0, 1fr)); gap: 16px; }
.ops-metric { display: flex; flex-direction: column; align-items: stretch; gap: 12px; min-width: 0; padding-bottom: 16px; border-bottom: 1px solid var(--p-color-border-subtle); }
.ops-metric .p-button { align-self: start; margin-top: auto; }
.ops-submetrics { display: grid; gap: 6px; }
.ops-value { display: block; font-size: 24px; font-weight: 600; font-variant-numeric: tabular-nums; overflow-wrap: anywhere; }
.ops-value strong { font-weight: inherit; }
.ops-metric > p { margin: 0; font-size: 12px; }
.ops-resources { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 16px; }
.ops-resources > section { display: grid; align-content: start; gap: 8px; min-width: 0; border-bottom: 1px solid var(--p-color-border-subtle); padding-block: 8px 16px; }
.ops-resources strong { font-size: 20px; font-weight: 600; font-variant-numeric: tabular-nums; }
.ops-resources p { margin: 0; font-size: 12px; color: var(--p-color-text-secondary); overflow-wrap: anywhere; }
.ops-collected-at { margin: 0; font-size: 12px; color: var(--p-color-text-secondary); }
.ops-success { color: var(--p-color-success); }.ops-warning { color: var(--p-color-warning); }.ops-danger { color: var(--p-color-danger); }
.ops-disclosure summary { cursor: pointer; font-size: 13px; padding: 8px 0; }
.ops-disclosure summary:focus-visible { outline: 2px solid var(--p-color-focus); outline-offset: 2px; }
.ops-diagnosis, .ops-range-form { display: grid; gap: 12px; }
.ops-diagnosis p { margin: 0; }
.ops-dialog-actions { display: flex; justify-content: end; gap: 8px; }
.ops-job { display: grid; gap: 12px; border-bottom: 1px solid var(--p-color-border-subtle); padding-block: 16px; }
.ops-job h3 { font-size: 14px; overflow-wrap: anywhere; }
.ops-overview[data-fullscreen=true] { padding: 24px; }
@container (max-width: 1000px) { .ops-metric-grid { grid-template-columns: repeat(3, minmax(0, 1fr)); } }
@container (max-width: 720px) { .ops-metric-grid, .ops-resources { grid-template-columns: repeat(2, minmax(0, 1fr)); } .ops-health-traffic { grid-template-columns: 1fr; } .ops-traffic { margin: 0; padding-left: 0; border-left: 0; border-top: 1px solid var(--p-color-border-subtle); } .ops-filters { grid-template-columns: repeat(3, minmax(0, 1fr)); width: 100%; } }
@container (max-width: 420px) { .ops-overview { padding: 12px; } .ops-filters { grid-template-columns: 1fr; } .ops-metric-grid { gap: 16px; } .ops-traffic .ops-section-heading { display: grid; } .ops-live-metrics { gap: 12px; } }
@media (pointer: coarse) { .ops-disclosure summary { min-height: 44px; } }
</style>
