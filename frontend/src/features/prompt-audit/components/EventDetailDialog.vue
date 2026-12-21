<template>
  <PDialog :open="show" :title="t('admin.promptAudit.events.detailTitle')" width="extra-wide" :close-label="t('common.close')" @close="$emit('close')">
    <p v-if="loading" role="status" aria-busy="true">{{ t('common.loading') }}</p>
    <PTabs v-else-if="event" v-model="activeTab" :items="items" :label="t('admin.promptAudit.events.detailTitle')" :keep-alive="false">
      <template #panel="{ value }">
        <div class="detail-panel overflow-y-auto" data-test="event-detail-tab-panel">
          <div v-if="value === 'summary'" class="grid grid-cols-1 gap-5 lg:grid-cols-2">
            <div>
              <h4 class="text-sm font-medium">{{ t('admin.promptAudit.events.promptFull') }}</h4>
              <pre class="mt-2 overflow-auto whitespace-pre-wrap break-words p-4 text-sm" data-test="summary-prompt-full">{{ displayPrompt(event) }}</pre>
            </div>
            <dl class="grid grid-cols-[auto_minmax(0,1fr)] gap-x-4 gap-y-2 text-sm">
              <dt>{{ t('admin.promptAudit.events.decision') }}</dt><dd class="font-medium">{{ formatDecisionAction(event.decision, event.action) }}</dd>
              <dt>{{ t('admin.promptAudit.events.user') }}</dt><dd>{{ event.snapshot.username || '—' }}</dd>
              <dt>{{ t('admin.promptAudit.events.email') }}</dt><dd>{{ event.snapshot.user_email || '—' }}</dd>
              <dt>{{ t('admin.promptAudit.events.apiKey') }}</dt><dd>{{ event.snapshot.api_key_name || '—' }}</dd>
              <dt>{{ t('admin.promptAudit.events.group') }}</dt><dd>{{ event.snapshot.group_name || '—' }}</dd>
              <dt>{{ t('admin.promptAudit.events.model') }}</dt><dd>{{ event.snapshot.model || '—' }}</dd>
              <dt>{{ t('admin.promptAudit.events.categories') }}</dt><dd>{{ formatCategories(event.categories) }}</dd>
            </dl>
          </div>

          <div v-if="value === 'risks'" class="space-y-5">
            <div class="grid grid-cols-1 gap-4 lg:grid-cols-2">
              <section data-test="risk-prompt-preview">
                <h4 class="text-sm font-medium">{{ t('admin.promptAudit.events.promptFull') }}</h4>
                <p class="mt-1 text-xs">{{ t('admin.promptAudit.events.promptFullHint') }}</p>
                <pre class="mt-2 overflow-auto whitespace-pre-wrap break-words p-4 text-sm" data-test="risk-prompt-full">{{ displayPrompt(event) }}</pre>
              </section>
              <section data-test="risk-guard-return">
                <h4 class="text-sm font-medium">{{ t('admin.promptAudit.events.guardReturn') }}</h4>
                <p class="mt-1 text-xs">{{ t('admin.promptAudit.events.guardReturnHint') }}</p>
                <pre class="mt-2 overflow-auto whitespace-pre-wrap break-words p-4 font-mono text-xs">{{ formatGuardReturn(event) }}</pre>
              </section>
            </div>

            <div class="space-y-3">
              <h4 class="text-sm font-medium">{{ t('admin.promptAudit.events.riskSummaries') }}</h4>
              <article v-for="issue in event.issue_summaries" :key="`${issue.scanner_id}-${issue.code}`" data-test="risk-issue">
                <div class="flex flex-wrap items-center gap-2">
                  <h5 class="font-medium">{{ issueTitle(issue) }}</h5>
                  <span class="text-xs">{{ issueSeverity(issue) }} · {{ issueAction(issue) }}</span>
                </div>
                <p class="mt-1 text-sm">{{ issueDescription(issue) }}</p>
                <dl class="mt-2 grid gap-1 text-xs sm:grid-cols-2">
                  <div><dt class="inline">{{ t('admin.promptAudit.events.categories') }} · </dt><dd class="inline">{{ translateCategory(issue.category || issue.scanner_id) }}</dd></div>
                  <div><dt class="inline">{{ t('admin.promptAudit.events.score') }} · </dt><dd class="inline">{{ issue.score }}</dd></div>
                  <div class="sm:col-span-2"><dt class="inline">{{ t('admin.promptAudit.events.evidence') }} · </dt><dd class="inline break-words">{{ issue.evidence ? translateEvidence(issue.evidence) : '—' }}</dd></div>
                </dl>
              </article>
              <p v-if="event.issue_summaries.length === 0" class="py-6 text-center text-sm">{{ t('admin.promptAudit.events.noRisks') }}</p>
            </div>
          </div>

          <dl v-if="value === 'technical'" class="grid grid-cols-[auto_minmax(0,1fr)] gap-x-4 gap-y-2 text-sm">
            <dt>{{ t('admin.promptAudit.events.requestId') }}</dt><dd class="break-all font-mono">{{ event.snapshot.request_id || '—' }}</dd>
            <dt>{{ t('admin.promptAudit.events.promptHash') }}</dt><dd class="break-all font-mono">{{ event.snapshot.prompt_hash }}</dd>
            <dt>{{ t('admin.promptAudit.events.technical.scanner') }}</dt><dd>{{ event.scanner_backend }} · {{ event.scanner_version }}</dd>
            <dt>{{ t('admin.promptAudit.events.technical.policy') }}</dt><dd>{{ event.policy_id }} · v{{ event.policy_version }}</dd>
            <dt>{{ t('admin.promptAudit.events.technical.guardEndpoint') }}</dt><dd>{{ event.guard_endpoint_id }}</dd>
            <dt>{{ t('admin.promptAudit.events.technical.config') }}</dt><dd>v{{ event.config_version }}</dd>
            <dt>{{ t('admin.promptAudit.events.technical.chunks') }}</dt><dd>{{ event.chunk_total }}</dd>
            <dt>{{ t('admin.promptAudit.events.technical.latency') }}</dt><dd>{{ event.latency_ms }} ms</dd>
            <dt>{{ t('admin.promptAudit.events.stage') }}</dt><dd>{{ event.snapshot.stage || 'http' }}</dd>
            <dt>{{ t('admin.promptAudit.events.technical.protocol') }}</dt><dd>{{ event.snapshot.protocol }} · {{ event.snapshot.endpoint }}</dd>
          </dl>
        </div>
      </template>
    </PTabs>
  </PDialog>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { PDialog, PTabs } from '@/components/passion'
import type { PromptAuditEvent, PromptIssueSummary } from '../types'
import { SCANNER_CATALOG } from '../viewModel'

const props = defineProps<{ show: boolean; event: PromptAuditEvent | null; loading: boolean }>()
defineEmits<{ (event: 'close'): void }>()
const { t } = useI18n()
const tabs = ['summary', 'risks', 'technical'] as const
const items = computed(() => tabs.map(value => ({ value, label: t('admin.promptAudit.events.tabs.' + value) })))
const activeTab = ref<(typeof tabs)[number]>('summary')
watch(() => props.event?.id, () => { activeTab.value = 'summary' })

const DECISIONS = new Set(['pass', 'flag', 'critical'])
const ACTIONS = new Set(['Allow', 'Warn', 'Block'])
const RISK_LEVELS = new Set(['low', 'medium', 'high', 'critical'])

function displayPrompt(event: PromptAuditEvent): string {
  return event.snapshot.full_prompt || event.snapshot.redacted_preview || '—'
}

function formatDecisionAction(decision: string, action: string): string {
  const decisionLabel = DECISIONS.has(decision) ? t(`admin.promptAudit.decisions.${decision}`) : decision
  const actionLabel = ACTIONS.has(action) ? t(`admin.promptAudit.actions.${action}`) : action
  return `${decisionLabel} · ${actionLabel}`
}
function translateCategory(category: string): string {
  return SCANNER_CATALOG.some((scanner) => scanner.id === category)
    ? t(`admin.promptAudit.scanners.${category}`)
    : category
}
function formatCategories(categories: string[]): string {
  if (!categories.length) return '—'
  return categories.map(translateCategory).join(', ')
}
function translateEvidence(value: string): string {
  const byId = SCANNER_CATALOG.find((scanner) => scanner.id === value)
  if (byId) return t(`admin.promptAudit.scanners.${byId.id}`)
  const byLabel = SCANNER_CATALOG.find((scanner) => scanner.label === value)
  if (byLabel) return t(`admin.promptAudit.scanners.${byLabel.id}`)
  return value
}
function formatGuardReturn(event: PromptAuditEvent): string {
  const evidence: Record<string, string> = {}
  for (const [key, value] of Object.entries(event.scanner_evidence || {})) {
    evidence[key] = translateEvidence(value)
  }
  return JSON.stringify({
    decision: DECISIONS.has(event.decision) ? t(`admin.promptAudit.decisions.${event.decision}`) : event.decision,
    risk_level: RISK_LEVELS.has(event.risk_level) ? t(`admin.promptAudit.riskLevels.${event.risk_level}`) : event.risk_level,
    action: ACTIONS.has(event.action) ? t(`admin.promptAudit.actions.${event.action}`) : event.action,
    categories: event.categories.map(translateCategory),
    matched_scanners: event.matched_scanners.map(translateCategory),
    scanner_scores: event.scanner_scores,
    scanner_evidence: evidence,
    scanner_backend: event.scanner_backend,
    scanner_version: event.scanner_version,
    guard_endpoint_id: event.guard_endpoint_id,
    chunk_total: event.chunk_total,
    latency_ms: event.latency_ms,
  }, null, 2)
}
function issueTitle(issue: PromptIssueSummary): string {
  return translateCategory(issue.category || issue.scanner_id) || issue.title
}
function issueDescription(issue: PromptIssueSummary): string {
  const category = issue.category || issue.scanner_id
  const key = `admin.promptAudit.scannerDescriptions.${category}`
  const label = t(key)
  return label === key ? issue.description : label
}
function issueSeverity(issue: PromptIssueSummary): string {
  return RISK_LEVELS.has(issue.severity) ? t(`admin.promptAudit.riskLevels.${issue.severity}`) : issue.severity_label || issue.severity
}
function issueAction(issue: PromptIssueSummary): string {
  return ACTIONS.has(issue.action) ? t(`admin.promptAudit.actions.${issue.action}`) : issue.action_label || issue.action
}
</script>

<style scoped>
.detail-panel { height: min(62dvh, 36rem); overflow-wrap: anywhere; scrollbar-gutter: stable; }
.detail-panel dt, .detail-panel p { color: var(--p-color-text-secondary); }
.detail-panel pre { max-height: min(46dvh, 26rem); overflow-wrap: anywhere; background: var(--p-color-surface-muted); border-radius: var(--p-radius-control); font: var(--p-type-code); }
.detail-panel article { padding-block: var(--p-space-12); border-top: 1px solid var(--p-color-border-subtle); }
.detail-panel article span { color: var(--p-color-danger); }
</style>
