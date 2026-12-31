<script setup lang="ts">
import { computed, onMounted, onBeforeUnmount, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { PBadge, PButton, PDialog, PFormField, PIcon, PIconButton, PInlineAlert, PInput, PPageHeader, PProgress, PSegmentedControl, PSelect, PStat, PStatusBadge, PTooltip } from '@/components/passion'
import type { Tone } from '@/components/passion'
import { CONCRETE_PLATFORM_OPTIONS } from '@/constants/platforms'
import { adminAPI } from '@/api'
import { opsAPI, type OpsDashboardOverview, type OpsMetricThresholds, type OpsRealtimeTrafficSummary } from '@/api/admin/ops'
import type { OpsRequestDetailsPreset } from './OpsRequestDetailsModal.vue'
import OpsReading from './OpsReading.vue'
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
function slaTone(value: number | null): Tone {
  if (value == null || !Number.isFinite(value)) return 'neutral'
  const threshold = props.thresholds?.sla_percent_min
  if (threshold == null) return 'success'

  // SLA is "higher is better":
  // - below threshold => critical
  // - within +0.1% buffer => warning
  const warningBuffer = 0.1

  if (value < threshold) return 'danger'
  if (value < threshold + warningBuffer) return 'warning'
  return 'success'
}

function limitTone(value: number | null, limit?: number | null, warning?: number): Tone {
  if (value == null || !Number.isFinite(value)) return 'neutral'
  if (limit == null) return 'success'
  if (value >= limit) return 'danger'
  return value >= (warning ?? limit * 0.8) ? 'warning' : 'success'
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

const healthTone = computed<Tone>(() => {
  const score = healthScoreValue.value
  if (isSystemIdle.value || score == null) return 'neutral'
  if (score >= 90) return 'success'
  if (score >= 60) return 'warning'
  return 'danger'
})

const gaugeValue = computed(() => healthScoreValue.value == null ? undefined : Math.min(100, Math.max(0, healthScoreValue.value)))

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

const memPercentValue = computed<number | null>(() => {
  const v = systemMetrics.value?.memory_usage_percent
  return typeof v === 'number' && Number.isFinite(v) ? v : null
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

function poolTone(ok: boolean | null | undefined, usage: number | null): Tone {
  if (ok === false) return 'danger'
  if (usage == null && ok) return 'success'
  return limitTone(usage, 90, 70)
}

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

const goroutineCountValue = computed<number | null>(() => {
  const v = systemMetrics.value?.goroutine_count
  return typeof v === 'number' && Number.isFinite(v) ? v : null
})

const goroutinesWarnThreshold = 8_000
const goroutinesCriticalThreshold = 15_000

function statusLabel(tone: Tone) {
  if (tone === 'success') return t('admin.ops.ok')
  if (tone === 'warning') return t('common.warning')
  if (tone === 'danger') return t('common.critical')
  return t('admin.ops.noData')
}

const jobHeartbeats = computed(() => overview.value?.job_heartbeats ?? [])

const jobsWarnCount = computed(() => {
  let warn = 0
  for (const hb of jobHeartbeats.value) {
    if (!hb) continue
    if (hb.last_error_at && (!hb.last_success_at || hb.last_error_at > hb.last_success_at)) warn++
  }
  return warn
})

const resources = computed(() => {
  const sm = systemMetrics.value
  const cpu = cpuPercentValue.value
  const memory = memPercentValue.value
  const routines = limitTone(goroutineCountValue.value, goroutinesCriticalThreshold, goroutinesWarnThreshold)
  const jobs = !jobHeartbeats.value.length ? 'neutral' : jobsWarnCount.value ? 'warning' : 'success'
  return [
    {
      icon: 'cpu', label: 'CPU', tone: limitTone(cpu, 95, 80), usage: cpu,
      value: cpu == null ? '-' : `${cpu.toFixed(1)}%`,
      details: [`${t('common.warning')} 80% · ${t('common.critical')} 95%`]
    },
    {
      icon: 'layers', label: t('admin.ops.memory'), tone: limitTone(memory, 95, 85), usage: memory,
      value: memory == null ? '-' : `${memory.toFixed(1)}%`,
      details: [sm?.memory_used_mb == null || sm.memory_total_mb == null ? '-' : `${formatMemorySizeMB(sm.memory_used_mb)} / ${formatMemorySizeMB(sm.memory_total_mb)}`]
    },
    {
      icon: 'database', label: t('admin.ops.db'), tone: poolTone(sm?.db_ok, dbUsagePercent.value),
      usage: sm?.db_ok === false ? null : dbUsagePercent.value, value: dbMiddleLabel.value,
      details: [
        `${t('admin.ops.conns')} ${dbConnOpenValue.value ?? '-'} / ${dbMaxOpenConnsValue.value ?? '-'}`,
        `${t('admin.ops.active')} ${dbConnActiveValue.value ?? '-'} · ${t('admin.ops.idle')} ${dbConnIdleValue.value ?? '-'} · ${t('admin.ops.waiting')} ${dbConnWaitingValue.value ?? '-'}`
      ]
    },
    {
      icon: 'server', label: 'Redis', tone: poolTone(sm?.redis_ok, redisUsagePercent.value),
      usage: sm?.redis_ok === false ? null : redisUsagePercent.value, value: redisMiddleLabel.value,
      details: [
        `${t('admin.ops.conns')} ${redisConnTotalValue.value ?? '-'} / ${redisPoolSizeValue.value ?? '-'}`,
        `${t('admin.ops.active')} ${redisConnActiveValue.value ?? '-'} · ${t('admin.ops.idle')} ${redisConnIdleValue.value ?? '-'}`
      ]
    },
    {
      icon: 'bolt', label: t('admin.ops.goroutines'), tone: routines, usage: null, value: statusLabel(routines),
      details: [
        `${t('admin.ops.current')} ${goroutineCountValue.value ?? '-'} · ${t('admin.ops.queue')} ${sm?.concurrency_queue_depth ?? '-'}`,
        `${t('common.warning')} ${goroutinesWarnThreshold} · ${t('common.critical')} ${goroutinesCriticalThreshold}`
      ]
    },
    {
      icon: 'listChecks', label: t('admin.ops.jobs'), tone: jobs, usage: null, value: statusLabel(jobs),
      details: [`${t('common.total')} ${jobHeartbeats.value.length} · ${t('common.warning')} ${jobsWarnCount.value}`],
      action: openJobsDetails
    }
  ] as const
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
const durationDetails = computed(() => [ ['P95', durationP95Ms.value], ['P90', durationP90Ms.value], ['P50', durationP50Ms.value], ['Avg', durationAvgMs.value], ['Max', durationMaxMs.value] ] as const)
const ttftDetails = computed(() => [ ['P95', ttftP95Ms.value], ['P90', ttftP90Ms.value], ['P50', ttftP50Ms.value], ['Avg', ttftAvgMs.value], ['Max', ttftMaxMs.value] ] as const)
function formatMetric(value: number | null | undefined, unit = '') {
  if (typeof value !== 'number' || !Number.isFinite(value)) return '—'
  return value.toLocaleString(undefined, { maximumFractionDigits: 2 }) + unit
}
function diagnosisTone(type: DiagnosisItem['type']): Tone { return type === 'critical' ? 'danger' : type === 'warning' ? 'warning' : 'neutral' }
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
      <div class="ops-summary-grid">
        <section class="ops-health ops-panel">
          <div class="ops-health-reading">
            <div class="ops-health-gauge" :data-tone="healthTone"
              v-bind="gaugeValue == null ? {} : { role: 'meter', 'aria-label': t('admin.ops.health'), 'aria-valuemin': 0, 'aria-valuemax': 100, 'aria-valuenow': gaugeValue }">
              <svg viewBox="0 0 112 112" aria-hidden="true" fill="none" stroke-width="8">
                <circle cx="56" cy="56" r="50" stroke="var(--p-color-surface-muted)" />
                <circle v-if="gaugeValue" cx="56" cy="56" r="50" stroke="currentColor" stroke-linecap="round"
                  pathLength="100" stroke-dasharray="100" :stroke-dashoffset="100 - gaugeValue" transform="rotate(-90 56 56)" />
              </svg>
              <strong class="ops-health-score">{{ formatMetric(healthScoreValue) }}<small>/ 100</small></strong>
            </div>
            <div class="ops-health-label">
              <h2>{{ t('admin.ops.healthCondition') }}</h2>
              <PBadge :tone="healthTone">{{ healthScoreValue == null ? t('admin.ops.noData') : isSystemIdle ? t('admin.ops.idleStatus') : healthScoreValue >= 90 ? t('admin.ops.healthyStatus') : t('admin.ops.riskyStatus') }}</PBadge>
            </div>
          </div>
          <details class="ops-disclosure">
            <summary>{{ t('admin.ops.diagnosis.title') }}</summary>
            <div class="ops-diagnosis">
              <PInlineAlert v-for="(item, index) in diagnosisReport" :key="index" :title="item.message" :tone="diagnosisTone(item.type)"><p>{{ item.impact }}</p><p v-if="item.action">{{ item.action }}</p></PInlineAlert>
            </div>
          </details>
        </section>
        <section class="ops-traffic ops-panel" :aria-busy="realtimeTrafficLoading">
          <div class="ops-section-heading"><h2>{{ t('admin.ops.realtime.title') }}</h2><PSegmentedControl v-model="realtimeWindow" :options="realtimeOptions" :label="t('admin.ops.timeRangeLabel')" /></div>
          <PInlineAlert v-if="realtimeTrafficError" tone="warning" :title="t('admin.ops.trafficLoadFailed')"><template #actions><PButton variant="ghost" @click="loadRealtimeTrafficSummary">{{ t('common.retry') }}</PButton></template></PInlineAlert>
          <div class="ops-live-metrics"><PStat label="QPS" :value="displayRealTimeQps" /><PStat :label="t('admin.ops.tps')" :value="displayRealTimeTps" /></div>
          <dl class="ops-traffic-summary">
            <div><dt>{{ t('admin.ops.peak') }} QPS</dt><dd>{{ realtimeQpsPeakLabel }}</dd></div>
            <div><dt>{{ t('admin.ops.peak') }} {{ t('admin.ops.tps') }}</dt><dd>{{ realtimeTpsPeakLabel }}</dd></div>
            <div><dt>{{ t('admin.ops.average') }} QPS</dt><dd>{{ realtimeQpsAvgLabel }}</dd></div>
            <div><dt>{{ t('admin.ops.average') }} {{ t('admin.ops.tps') }}</dt><dd>{{ realtimeTpsAvgLabel }}</dd></div>
          </dl>
        </section>
        <div class="ops-metric-grid">
          <section class="ops-metric">
            <div class="ops-section-heading">
              <h2>{{ t('admin.ops.requests') }}</h2>
              <PIconButton v-if="!fullscreen" icon="arrowRight" :label="t('admin.ops.requestDetails.title')" @click="openDetails({ title: t('admin.ops.requestDetails.title') })" />
            </div>
            <strong class="ops-value">{{ totalRequestsLabel }}</strong>
            <dl class="ops-submetrics">
              <div><dt>{{ t('admin.ops.tokens') }}</dt><dd>{{ totalTokensLabel }}</dd></div>
              <div><dt>{{ t('admin.ops.avgQps') }}</dt><dd>{{ qpsAvgLabel }}</dd></div>
              <div><dt>{{ t('admin.ops.avgTps') }}</dt><dd>{{ tpsAvgLabel }}</dd></div>
            </dl>
          </section>
          <section class="ops-metric ops-sla">
            <div class="ops-section-heading">
              <h2>{{ t('admin.ops.sla') }}</h2>
              <PIconButton v-if="!fullscreen" icon="arrowRight" :label="t('admin.ops.requestDetails.title')" @click="openDetails({ title: t('admin.ops.requestDetails.title'), kind: 'error' })" />
            </div>
            <OpsReading class="ops-value" :tone="slaTone(slaPercent)">{{ slaPercent == null ? '—' : slaPercent.toFixed(3) + '%' }}</OpsReading>
            <dl class="ops-submetrics">
              <div><dt>{{ t('admin.ops.exceptions') }}</dt><dd>{{ formatNumber((overview.request_count_sla ?? 0) - (overview.success_count ?? 0)) }}</dd></div>
            </dl>
            <PButton v-if="!fullscreen" variant="ghost" @click="emit('openSlaSummary')">{{ t('admin.ops.errorDetails.slaSummaryButton') }}</PButton>
          </section>
          <section class="ops-metric ops-request-errors">
            <div class="ops-section-heading">
              <h2>{{ t('admin.ops.requestErrors') }}</h2>
              <PIconButton v-if="!fullscreen" icon="arrowRight" :label="t('admin.ops.errorDetails.requestErrors')" @click="openErrorDetails('request')" />
            </div>
            <OpsReading class="ops-value" :tone="limitTone(errorRatePercent, thresholds?.request_error_rate_percent_max)">
              {{ errorRatePercent == null ? '—' : errorRatePercent.toFixed(2) + '%' }}
            </OpsReading>
            <dl class="ops-submetrics">
              <div><dt>{{ t('admin.ops.errorCount') }}</dt><dd>{{ formatNumber(overview.error_count_sla ?? 0) }}</dd></div>
              <div><dt>{{ t('admin.ops.businessLimited') }}</dt><dd>{{ formatNumber(overview.business_limited_count ?? 0) }}</dd></div>
            </dl>
          </section>
          <section class="ops-metric ops-upstream-errors">
            <div class="ops-section-heading">
              <h2>{{ t('admin.ops.upstreamErrors') }}</h2>
              <PIconButton v-if="!fullscreen" icon="arrowRight" :label="t('admin.ops.errorDetails.upstreamErrors')" @click="openErrorDetails('upstream')" />
            </div>
            <OpsReading class="ops-value" :tone="limitTone(upstreamErrorRatePercent, thresholds?.upstream_error_rate_percent_max)">
              {{ upstreamErrorRatePercent == null ? '—' : upstreamErrorRatePercent.toFixed(2) + '%' }}
            </OpsReading>
            <dl class="ops-submetrics">
              <div><dt>{{ t('admin.ops.errorCount') }}</dt><dd>{{ formatNumber(overview.upstream_error_count_excl_429_529 ?? 0) }}</dd></div>
              <div><dt>429 / 529</dt><dd>{{ formatNumber(overview.upstream_429_count ?? 0) }} / {{ formatNumber(overview.upstream_529_count ?? 0) }}</dd></div>
            </dl>
            <PButton v-if="!fullscreen" variant="ghost" @click="emit('openUpstreamSummary')">{{ t('admin.ops.errorDetails.summaryButton') }}</PButton>
          </section>
        </div>
        <div class="ops-latency-grid">
          <section class="ops-metric">
            <div class="ops-section-heading">
              <h2>{{ t('admin.ops.latencyDuration') }}</h2>
              <PIconButton v-if="!fullscreen" icon="arrowRight" :label="t('admin.ops.latencyDuration')" @click="openDetails({ title: t('admin.ops.latencyDuration'), sort: 'duration_desc' })" />
            </div>
            <strong class="ops-value">{{ formatMetric(durationP99Ms) }}<small>{{ durationP99Ms == null ? 'P99' : 'ms (P99)' }}</small></strong>
            <dl class="ops-submetrics">
              <div v-for="[name, value] in durationDetails" :key="name"><dt>{{ name }}</dt><dd>{{ formatMetric(value, ' ms') }}</dd></div>
            </dl>
          </section>
          <section class="ops-metric ops-ttft">
            <div class="ops-section-heading">
              <h2>TTFT</h2>
              <PIconButton v-if="!fullscreen" icon="arrowRight" :label="t('admin.ops.ttftLabel')" @click="openDetails({ title: t('admin.ops.ttftLabel'), kind: 'success', sort: 'ttft_desc' })" />
            </div>
            <OpsReading class="ops-value" :tone="limitTone(ttftP99Ms, thresholds?.ttft_p99_ms_max)">
              {{ formatMetric(ttftP99Ms) }}
              <template #unit><small>{{ ttftP99Ms == null ? 'P99' : 'ms (P99)' }}</small></template>
            </OpsReading>
            <dl class="ops-submetrics">
              <div v-for="[name, value] in ttftDetails" :key="name">
                <dt>{{ name }}</dt><dd :data-tone="limitTone(value, thresholds?.ttft_p99_ms_max)">{{ formatMetric(value, ' ms') }}</dd>
              </div>
            </dl>
          </section>
          <section class="ops-metric" data-testid="output-tps-card">
            <div class="ops-section-heading"><h2>{{ t('admin.ops.outputTps') }}</h2></div>
            <div class="ops-value">
              <strong data-testid="output-tps-p50">{{ overview.output_tps?.p50?.toFixed(1) ?? '—' }}</strong>
              <small>{{ overview.output_tps?.p50 == null ? 'P50' : 'tok/s (P50)' }}</small>
            </div>
            <dl class="ops-submetrics">
              <div v-for="metric in ['p5', 'p10', 'avg'] as const" :key="metric">
                <dt>{{ metric.toUpperCase() }}</dt><dd :data-testid="'output-tps-' + metric">{{ overview.output_tps?.[metric]?.toFixed(1) ?? '—' }}</dd>
              </div>
            </dl>
            <p class="ops-muted" data-testid="output-tps-samples">{{ t('admin.ops.outputTpsSamples', { count: overview.output_tps == null ? '—' : formatNumber(overview.output_tps.sample_count) }) }}</p>
          </section>
        </div>
      </div>
      <div class="ops-resources">
        <section v-for="resource in resources" :key="resource.icon" class="ops-panel">
          <div class="ops-section-heading">
            <h2><PIcon :name="resource.icon" size="small" />{{ resource.label }}</h2>
            <PIconButton v-if="!fullscreen && 'action' in resource" icon="arrowRight" :label="resource.label" @click="resource.action" />
          </div>
          <OpsReading :tone="resource.tone">{{ resource.value }}</OpsReading>
          <PProgress v-if="resource.usage != null" :value="Math.max(0, Math.min(100, resource.usage))"
            :tone="resource.tone" :label="resource.label" :value-text="resource.value" />
          <p v-for="detail in resource.details" :key="detail">{{ detail }}</p>
        </section>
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

<style scoped src="./ops-overview-grid.css"></style>
<style scoped>
.ops-overview {
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  gap: 12px;
  min-width: 0;
  container-type: inline-size;
  color: var(--p-color-text);
}
.ops-overview > .p-page-header { margin-block-end: 0; }
.ops-panel, .ops-metric {
  min-width: 0;
  padding: 16px;
  border: 1px solid var(--p-color-border-subtle);
  border-radius: var(--p-radius-surface);
  background: var(--p-color-surface);
  box-shadow: 0 1px 2px color-mix(in srgb, var(--p-color-text) 4%, transparent);
  font-variant-numeric: tabular-nums;
}
.ops-toolbar, .ops-section-heading { display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: 12px; }
.ops-section-heading { min-height: 24px; gap: 4px; }
.ops-section-heading:has(.p-icon-button) { flex-wrap: nowrap; }
.ops-section-heading .p-icon-button { margin: -6px -6px -6px 0; flex-shrink: 0; color: var(--p-color-text-secondary); }
.ops-filters { display: grid; grid-template-columns: minmax(120px, 1fr) minmax(160px, 1.3fr) minmax(130px, 1fr); gap: 8px; max-width: 100%; }
.ops-filters > * { min-width: 0; }
.ops-refresh-state { display: flex; flex-wrap: wrap; align-items: center; gap: 8px 12px; font-size: 12px; color: var(--p-color-text-secondary); }
.ops-health, .ops-traffic { display: grid; grid-template-columns: minmax(0, 1fr); gap: 12px; }
.ops-health { grid-template-rows: 1fr auto; }
.ops-health-reading { display: flex; align-items: center; justify-content: center; gap: 24px; }
.ops-health-gauge { position: relative; width: 112px; flex-shrink: 0; }
.ops-health-gauge svg { display: block; width: 100%; }
.ops-health-gauge[data-tone=neutral] svg { color: var(--p-color-border-control); }
.ops-health-label { display: grid; justify-items: start; gap: 8px; }
.ops-health .ops-disclosure { border-top: 1px solid var(--p-color-border-subtle); }
.ops-health .ops-disclosure summary { padding-bottom: 0; }
.ops-health-score { position: absolute; inset: 0; display: grid; place-content: center; text-align: center; font-size: 30px; line-height: 1.15; font-weight: 600; }
.ops-health-score small, .ops-value small { font-size: 12px; font-weight: 400; color: var(--p-color-text-secondary); white-space: nowrap; }
.ops-health-score small { margin-top: 4px; }
.ops-value small { margin-inline-start: 6px; }
.ops-traffic { align-content: space-between; }
.ops-section-heading h2, .ops-health-label h2 { margin: 0; font-size: 13px; line-height: 18px; font-weight: 600; overflow-wrap: anywhere; text-wrap: balance; }
.ops-live-metrics, .ops-traffic-summary { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 8px 20px; }
.ops-live-metrics { padding-block: 4px 12px; border-bottom: 1px solid var(--p-color-border-subtle); overflow-wrap: anywhere; }
.ops-traffic-summary, .ops-submetrics { margin: 0; font-size: 12px; }
.ops-traffic-summary > div, .ops-submetrics > div { display: flex; flex-wrap: wrap; justify-content: space-between; gap: 2px 6px; }
.ops-traffic-summary dt, .ops-submetrics dt, .ops-muted { color: var(--p-color-text-secondary); }
.ops-traffic-summary dd, .ops-submetrics dd { margin: 0; font-variant-numeric: tabular-nums; overflow-wrap: anywhere; }
.ops-metric { display: flex; flex-direction: column; gap: 8px; }
.ops-metric > .p-button { align-self: start; margin: auto 0 -6px -8px; font-size: 12px; }
.ops-submetrics { display: grid; gap: 4px; line-height: 18px; }
.ops-value { display: block; font-size: 24px; line-height: 1.25; font-weight: 600; overflow-wrap: anywhere; }
.ops-value strong { font-weight: inherit; }
.ops-metric > p { margin: 0; font-size: 12px; }
.ops-resources > section { display: grid; grid-template-columns: minmax(0, 1fr); align-content: start; gap: 6px; }
.ops-resources h2, .ops-resources strong { display: flex; align-items: center; gap: 6px; }
.ops-resources h2 .p-icon { color: var(--p-color-text-secondary); }
.ops-resources strong { font-size: 20px; line-height: 26px; font-weight: 600; }
.ops-resources progress { margin: 2px 0 4px; }
.ops-resources p { margin: 0; font-size: 12px; line-height: 16px; color: var(--p-color-text-secondary); overflow-wrap: anywhere; text-wrap: balance; }
.ops-collected-at { margin: 0; font-size: 12px; color: var(--p-color-text-secondary); }
.ops-disclosure summary { cursor: pointer; font-size: 13px; padding: 8px 0; color: var(--p-color-text-secondary); }
.ops-disclosure summary:hover { color: var(--p-color-text); }
.ops-disclosure summary:focus-visible { outline: 2px solid var(--p-color-focus); outline-offset: 2px; }
.ops-diagnosis, .ops-range-form { display: grid; gap: 12px; }
.ops-diagnosis { margin-top: 12px; }
.ops-diagnosis p { margin: 0; }
.ops-dialog-actions { display: flex; justify-content: end; gap: 8px; }
.ops-job { display: grid; gap: 12px; border-bottom: 1px solid var(--p-color-border-subtle); padding-block: 16px; }
.ops-job h3 { font-size: 14px; overflow-wrap: anywhere; }
@media (prefers-reduced-motion: no-preference) {
  .ops-health-gauge circle { transition: stroke-dashoffset 240ms ease-out, color 160ms ease; }
}
@container (max-width: 790px) {
  .ops-filters { grid-template-columns: repeat(3, minmax(0, 1fr)); width: 100%; }
  .ops-panel, .ops-metric { padding: 12px; }
  .ops-health-reading { gap: 16px; }
  .ops-value { font-size: 21px; }
}
@container (max-width: 630px) {
  .ops-overview > .p-page-header { align-items: center; gap: 4px; }
  .ops-overview > .p-page-header :deep([data-page-actions]) { width: auto; gap: 2px; }
  .ops-health { grid-template-columns: auto minmax(0, 1fr); grid-template-rows: auto auto; gap: 4px 16px; align-items: center; }
  .ops-health-reading { display: contents; }
  .ops-health-label { display: flex; align-items: center; flex-wrap: wrap; }
  .ops-health-gauge { width: 84px; grid-row: 1 / 3; }
  .ops-health .ops-disclosure { border: 0; }
  .ops-health .ops-disclosure summary { padding: 10px 0; }
  .ops-health:has(details[open]) .ops-health-gauge { grid-row: 1; }
  .ops-health .ops-disclosure[open] { grid-column: 1 / -1; }
  .ops-health-score { font-size: 22px; }
  .ops-latency-grid > :last-child .ops-submetrics { grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 10px; }
  .ops-latency-grid > :last-child .ops-submetrics > div { flex-direction: column; }
  .ops-value small { display: inline-block; margin-inline-start: 4px; }
  .ops-refresh-state { gap: 4px 8px; }
}
@container (max-width: 390px) {
  .ops-filters { grid-template-columns: repeat(2, minmax(0, 1fr)); }
  .ops-filters > :last-child { grid-column: 1 / -1; }
  .ops-metric, .ops-resources > section { padding: 10px; }
  .ops-value { font-size: 19px; }
  .ops-latency-grid > :not(:last-child) .ops-value small { display: block; margin: 2px 0 0; }
  .ops-traffic .ops-section-heading { gap: 8px; }
  .ops-metric-grid .ops-section-heading { min-height: 36px; }
}
@media (pointer: coarse) {
  .ops-disclosure summary { min-height: 44px; }
  .ops-section-heading { min-height: 32px; }
}
</style>
