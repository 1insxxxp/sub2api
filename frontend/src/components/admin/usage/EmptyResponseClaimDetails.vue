<template>
  <div class="claim-evidence">
    <div v-if="showSummary" class="claim-evidence-summary">
      <div class="flex flex-wrap items-start justify-between gap-3">
        <p class="break-all font-mono font-semibold text-slate-900 dark:text-white">{{ claim.model }}</p>
        <div class="flex flex-wrap justify-end gap-2">
          <PBadge :tone="statusTone">{{ statusLabel }}</PBadge>
          <PBadge>{{ sourceLabel }}</PBadge>
        </div>
      </div>
      <div class="mt-2 flex flex-wrap justify-between gap-2 text-slate-500 dark:text-slate-400">
        <span>{{ claim.user_email }} · {{ claim.group_name }} · {{ claim.account_name }}</span>
        <span class="font-mono">${{ claim.estimated_refund.toFixed(6) }}</span>
      </div>
    </div>
    <PInlineAlert v-if="claim.reason_code === 'missing_evidence'" tone="warning">{{ t('admin.usage.emptyResponseClaims.missingEvidenceWarning') }}</PInlineAlert>
    <PInlineAlert v-if="claim.reason_code === 'low_output'" tone="info">{{ t('admin.usage.emptyResponseClaims.lowOutputNotice') }}</PInlineAlert>
    <div class="claim-evidence-grid">
      <div class="claim-evidence-field"><span>{{ t('admin.usage.emptyResponseClaims.request') }}</span><strong class="break-all font-mono">{{ claim.request_id || '—' }}</strong></div>
      <div class="claim-evidence-field"><span>{{ t('admin.usage.emptyResponseClaims.usageTime') }}</span><strong>{{ formatDate(claim.usage_created_at) }}</strong></div>
      <div class="claim-evidence-field"><span>{{ t('admin.usage.emptyResponseClaims.tokens') }}</span><strong>{{ claim.input_tokens }} ↓ / {{ claim.output_tokens }} ↑ / {{ claim.cache_read_tokens }} cache</strong></div>
      <div class="claim-evidence-field"><span>{{ t('admin.usage.emptyResponseClaims.cost') }}</span><strong>${{ claim.actual_cost.toFixed(6) }} · {{ claim.request_type || 'unknown' }} · {{ billingTypeLabel }}</strong></div>
      <div class="claim-evidence-field"><span>{{ t('admin.usage.emptyResponseClaims.refund') }}</span><strong data-testid="claim-compensation-estimate">${{ claim.estimated_refund.toFixed(6) }}</strong></div>
      <div class="claim-evidence-field"><span>{{ t('admin.usage.emptyResponseClaims.endpoint') }}</span><strong class="break-all">{{ claim.inbound_endpoint || '—' }} → {{ claim.upstream_endpoint || '—' }}</strong></div>
      <div class="claim-evidence-field"><span>{{ t('admin.usage.emptyResponseClaims.timing') }}</span><strong>{{ claim.duration_ms ?? '—' }} ms · {{ claim.first_token_ms ?? '—' }} ms</strong></div>
    </div>
    <div class="claim-evidence-section">
      <p class="text-xs font-semibold uppercase tracking-wide text-slate-500 dark:text-slate-400">{{ t('admin.usage.emptyResponseClaims.evidence') }}</p>
      <div class="mt-3 grid gap-2 text-sm sm:grid-cols-2">
        <span>{{ t('admin.usage.emptyResponseClaims.httpStatus') }}: {{ claim.evidence.http_status }} / {{ claim.evidence.upstream_status }}</span>
        <span>{{ t('admin.usage.emptyResponseClaims.events') }}: {{ claim.evidence.event_count }} · {{ claim.evidence.output_bytes }} bytes</span>
        <span>{{ t('admin.usage.emptyResponseClaims.outputFlags') }}: {{ outputFlags }}</span>
        <span>{{ t('admin.usage.emptyResponseClaims.disconnect') }}: {{ claim.evidence.disconnect_source || 'none' }} · {{ claim.evidence.upstream_error_kind || 'none' }}</span>
      </div>
    </div>
    <p class="text-xs text-slate-500 dark:text-slate-400">{{ t('admin.usage.emptyResponseClaims.privacyNotice') }}</p>
    <div v-if="claim.user_reason" class="claim-evidence-section">
      <span class="text-xs font-semibold uppercase tracking-wide text-slate-500">{{ t('admin.usage.emptyResponseClaims.userReason') }}</span>
      <p class="mt-1 whitespace-pre-wrap break-words text-slate-700 dark:text-slate-300">{{ claim.user_reason }}</p>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { PBadge, PInlineAlert, type Tone } from '@/components/passion'
import { useI18n } from 'vue-i18n'
import type { AdminEmptyResponseClaim } from '@/api/admin/usage'

const props = withDefaults(defineProps<{
  claim: AdminEmptyResponseClaim
  showSummary?: boolean
}>(), {
  showSummary: true,
})
const { t } = useI18n()
const sourceLabel = computed(() => t(`admin.usage.emptyResponseClaims.source.${props.claim.compensation_source || 'none'}`))
const statusLabel = computed(() => t(`admin.usage.emptyResponseClaims.status.${props.claim.status || 'evaluating'}`))
const statusTone = computed<Tone>(() => props.claim.status === 'compensated' ? 'success' : props.claim.status === 'rejected' ? 'danger' : 'warning')
const billingTypeLabel = computed(() => t(`admin.usage.emptyResponseClaims.billingType.${props.claim.billing_type === 1 ? 'subscription' : 'balance'}`))
const outputFlags = computed(() => {
  const flags: string[] = []
  if (props.claim.evidence.has_text) flags.push('text')
  if (props.claim.evidence.has_tool_call) flags.push('tool')
  if (props.claim.evidence.has_reasoning) flags.push('reasoning')
  if (props.claim.evidence.has_media) flags.push('media')
  return flags.length
    ? flags.map((flag) => t(`admin.usage.emptyResponseClaims.output.${flag}`)).join(', ')
    : t('admin.usage.emptyResponseClaims.output.none')
})
const formatDate = (value: string) => value ? new Date(value).toLocaleString() : '—'
</script>

<style scoped>
.claim-evidence { display: grid; gap: var(--p-space-20); font: var(--p-type-label); color: var(--p-color-text); }
.claim-evidence-summary { padding-block: var(--p-space-12); border-bottom: 1px solid var(--p-color-border-subtle); }
.claim-evidence-grid { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: var(--p-space-16); }
.claim-evidence-field { display: grid; gap: var(--p-space-4); min-width: 0; }
.claim-evidence-field span { font: var(--p-type-caption); color: var(--p-color-text-secondary); }
.claim-evidence-field strong { font-weight: 500; overflow-wrap: anywhere; }
.claim-evidence-section { padding-block: var(--p-space-16); border-top: 1px solid var(--p-color-border-subtle); }
.claim-evidence :is(.text-slate-500, .text-slate-400, .text-slate-600) { color: var(--p-color-text-secondary); }
.claim-evidence :is(.text-slate-900, .text-slate-700) { color: var(--p-color-text); }
@media(max-width: 479px) { .claim-evidence-grid { grid-template-columns: minmax(0, 1fr); } }
</style>
