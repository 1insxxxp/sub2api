<template>
  <section aria-labelledby="prompt-runtime-title" class="audit-section">
    <div class="audit-heading">
      <div>
        <h2 id="prompt-runtime-title">{{ t('admin.promptAudit.runtime.title') }}</h2>
        <p>{{ t('admin.promptAudit.runtime.description') }}</p>
      </div>
      <PIconButton icon="refresh" :label="t('admin.promptAudit.actions.refresh')" :loading="loading" @click="$emit('refresh')" />
    </div>
    <PInlineAlert v-if="error" tone="danger" urgent>{{ error }}</PInlineAlert>
    <p v-else-if="loading && !runtime" aria-busy="true" role="status">{{ t('common.loading') }}</p>
    <template v-else-if="runtime">
      <dl class="runtime-stats">
        <div v-for="item in statusItems" :key="item.label">
          <dt>{{ item.label }}</dt>
          <dd><PStatusBadge v-if="item.tone" :tone="item.tone" :label="item.value" /><template v-else>{{ item.value }}</template></dd>
        </div>
      </dl>
      <div class="runtime-columns">
        <div>
          <h3>{{ t('admin.promptAudit.runtime.guardMetrics') }}</h3>
          <dl class="runtime-stats metrics">
            <div v-for="item in guardMetricItems" :key="item.label"><dt>{{ item.label }}</dt><dd>{{ item.value }}</dd></div>
          </dl>
          <p>
            {{ t('admin.promptAudit.runtime.queueBreakdown', {
              queued: runtime.queue.queued,
              processing: runtime.queue.processing,
              retry: runtime.queue.retry,
              done: runtime.queue.done,
              failed: runtime.queue.failed,
            }) }}
            ·
            {{ t('admin.promptAudit.runtime.deliveryTotals', { enqueued: runtime.enqueued_total, dropped: runtime.dropped_total, processed: runtime.processed_total, failed: runtime.failed_total }) }}
          </p>
        </div>
        <div>
          <h3>{{ t('admin.promptAudit.runtime.latest') }}</h3>
          <p>{{ runtime.last_processed_at ? formatDate(runtime.last_processed_at) : t('admin.promptAudit.common.never') }}</p>
          <p v-if="runtime.last_error_code" class="error">{{ runtime.last_error_code }}<span v-if="runtime.last_error_message"> · {{ runtime.last_error_message }}</span></p>
          <div v-if="Object.keys(runtime.endpoints).length" class="probes">
            <PStatusBadge v-for="(probe, id) in runtime.endpoints" :key="id" :tone="probe.ok ? 'success' : 'danger'"
              :label="id + ' · ' + probe.status + ' · ' + probe.latency_ms + ' ms'" />
          </div>
        </div>
      </div>
    </template>
  </section>
</template>

<script setup lang="ts">
import { PIconButton, PInlineAlert, PStatusBadge, type Tone } from '@/components/passion'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { PromptAuditRuntime } from '../types'

const props = defineProps<{ runtime: PromptAuditRuntime | null; loading: boolean; error: string }>()
defineEmits<{ (event: 'refresh'): void }>()
const { t, locale } = useI18n()

const statusItems = computed(() => {
  const runtime = props.runtime
  if (!runtime) return []
  return [
    { label: t('admin.promptAudit.runtime.process'), value: t(`admin.promptAudit.status.${runtime.process_status}`), tone: statusTone(runtime.process_status) },
    { label: t('admin.promptAudit.runtime.mode'), value: t(`admin.promptAudit.mode.${runtime.effective_mode}`) },
    { label: t('admin.promptAudit.runtime.version'), value: `${runtime.active_config_version} / ${runtime.expected_config_version}` },
    { label: t('admin.promptAudit.runtime.workers'), value: `${runtime.worker_active} / ${runtime.worker_total}` },
    { label: t('admin.promptAudit.runtime.queue'), value: `${runtime.queue.active} / ${runtime.queue_capacity}` },
    { label: t('admin.promptAudit.runtime.dependencies'), value: `DB ${runtime.database_status} · Redis ${runtime.redis_status}` },
  ]
})

const guardMetricItems = computed(() => {
  const metrics = props.runtime?.guard_metrics
  if (!metrics) return []
  return [
    { label: t('admin.promptAudit.metrics.total'), value: metrics.total },
    { label: t('admin.promptAudit.metrics.allowed'), value: metrics.allowed },
    { label: t('admin.promptAudit.metrics.flagged'), value: metrics.flagged },
    { label: t('admin.promptAudit.metrics.blocked'), value: metrics.blocked },
    { label: t('admin.promptAudit.metrics.unavailable'), value: metrics.unavailable },
    { label: t('admin.promptAudit.metrics.timeouts'), value: metrics.timeouts },
    { label: t('admin.promptAudit.metrics.failovers'), value: metrics.failovers },
    { label: 'P95', value: metrics.latency_p95_ms != null ? `${metrics.latency_p95_ms} ms` : '—' },
  ]
})

function formatDate(value: string): string {
  return new Intl.DateTimeFormat(locale.value, { dateStyle: 'medium', timeStyle: 'medium' }).format(new Date(value))
}

function statusTone(status: string): Tone {
  if (status === 'running') return 'success'
  if (status === 'disabled') return 'neutral'
  return status === 'degraded' ? 'warning' : 'danger'
}
</script>

<style scoped>
.runtime-stats { display: grid; gap: var(--p-space-12); grid-template-columns: repeat(6, minmax(0, 1fr)); font-variant-numeric: tabular-nums; }
.runtime-stats dt, p { color: var(--p-color-text-secondary); font: var(--p-type-caption); }
.runtime-stats dd { margin-top: var(--p-space-4); font-weight: 600; }
.runtime-columns { display: grid; grid-template-columns: minmax(0, 2fr) minmax(0, 1fr); gap: var(--p-space-20); }
.runtime-columns > div { display: grid; align-content: start; gap: var(--p-space-8); }
.metrics { grid-template-columns: repeat(4, minmax(0, 1fr)); }
h3 { font: var(--p-type-label); }
.error { color: var(--p-color-danger); }
.probes { display: flex; gap: var(--p-space-8); flex-wrap: wrap; }
.probes :deep(.p-status) { white-space: normal; }
@container (max-width: 880px) {
  .runtime-columns { grid-template-columns: minmax(0, 1fr); }
  .runtime-stats:not(.metrics) { grid-template-columns: repeat(3, minmax(0, 1fr)); }
}
@container (max-width: 480px) {
  .runtime-stats:not(.metrics), .metrics { grid-template-columns: repeat(2, minmax(0, 1fr)); }
}
</style>
