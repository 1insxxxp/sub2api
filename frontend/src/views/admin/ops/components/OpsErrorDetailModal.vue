<script setup lang="ts">
import { computed, onBeforeUnmount, ref, useId, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { PBadge, PButton, PCodeBlock, PDialog, PEmptyState, PIcon, PIconButton, PInlineAlert, PSkeleton, type Tone } from '@/components/passion'
import { useAppStore } from '@/stores'
import { opsAPI, type OpsErrorDetail } from '@/api/admin/ops'
import { formatDateTime } from '@/utils/format'
import { errorDisplayStatus } from '@/utils/errorBadges'
import { useClipboard } from '@/composables/useClipboard'
import { extractReportedHeaderGroups, resolveUpstreamPayload } from '../utils/errorDetailResponse'

interface Props {
  show: boolean
  errorId: number | null
  errorType?: 'request' | 'upstream'
  backToList?: boolean
}
const props = defineProps<Props>()
const emit = defineEmits<{ 'update:show': [value: boolean]; back: [] }>()
const { t } = useI18n()
const appStore = useAppStore()
const { copyToClipboard } = useClipboard()
const instanceId = useId()
const loading = ref(false)
const loadError = ref(false)
const detail = ref<OpsErrorDetail | null>(null)
const correlatedUpstream = ref<OpsErrorDetail[]>([])
const correlatedLoading = ref(false)
const correlatedError = ref(false)
const correlatedTotal = ref(0)
const expandedUpstreamDetailIds = ref(new Set<number>())
let detailRequest = 0
let correlatedRequest = 0

const showUpstreamList = computed(() => props.errorType === 'request')
const title = computed(() => props.errorId
  ? t('admin.ops.errorDetail.titleWithId', { id: String(props.errorId) }) : t('admin.ops.errorDetail.title'))
const requestId = computed(() => detail.value?.request_id || detail.value?.client_request_id || '')
type DiagnosticPayloadKey = 'client' | 'upstream_message' | 'upstream_detail' | 'upstream_events'

function meaningfulPayload(candidate: unknown): string {
  const value = String(candidate || '').trim()
  return !value || value === '[]' || value === '{}' || value.toLowerCase() === 'null' ? '' : value
}
const rootCauseMessage = computed(() => {
  const current = detail.value
  if (!current) return ''
  if (current.client_canceled) return t('usage.errors.clientCanceledHint')
  for (const candidate of [current.upstream_error_message, current.upstream_error_detail, current.message, current.error_body]) {
    const value = meaningfulPayload(candidate)
    if (value) return value
  }
  return ''
})
const diagnosticPayloadSections = computed(() => {
  const current = detail.value
  if (!current) return []
  const candidates: Array<{ key: DiagnosticPayloadKey; value: string }> = [
    { key: 'client', value: meaningfulPayload(current.error_body) },
    { key: 'upstream_message', value: meaningfulPayload(current.upstream_error_message) },
    { key: 'upstream_detail', value: meaningfulPayload(current.upstream_error_detail) },
    { key: 'upstream_events', value: meaningfulPayload(current.upstream_errors) }
  ]
  return candidates.filter((section, index, all) => section.value
    && all.findIndex(candidate => candidate.value === section.value) === index)
})
const reportedHeaderGroups = computed(() => extractReportedHeaderGroups(detail.value?.upstream_errors))
const infoFields = computed(() => {
  const current = detail.value
  if (!current) return []
  const fields = [
    { key: 'requestId', value: requestId.value || '-', mono: true },
    { key: 'time', value: formatDateTime(current.created_at), mono: false },
  ]
  if (!isUpstreamError(current) || (props.errorType !== 'upstream' && (current.user_email || current.user_id != null))) {
    fields.push({ key: 'user', value: current.user_email || String(current.user_id ?? '-'), mono: false })
  }
  if (isUpstreamError(current)) fields.push({ key: 'account', value: current.account_name || String(current.account_id ?? '-'), mono: false })
  fields.push(
    { key: 'platform', value: current.platform || '-', mono: false },
    { key: 'group', value: current.group_name || String(current.group_id ?? '-'), mono: false },
    { key: 'model', value: displayModel(current) || '-', mono: true },
    { key: 'inboundEndpoint', value: current.inbound_endpoint || '-', mono: true },
    { key: 'upstreamEndpoint', value: current.upstream_endpoint || '-', mono: true },
  )
  if (current.api_key_prefix) fields.push({ key: 'apiKeyPrefix', value: current.api_key_prefix, mono: true })
  if (current.attempted_key_prefix) fields.push({ key: 'attemptedKeyPrefix', value: current.attempted_key_prefix, mono: true })
  if (current.deleted_key_owner_email) fields.push({ key: 'deletedKeyOwner', value: current.deleted_key_owner_email, mono: false })
  return fields
})
function isUpstreamError(value: OpsErrorDetail): boolean {
  return value.phase?.toLowerCase() === 'upstream' && value.error_owner?.toLowerCase() === 'provider'
}
function hasModelMapping(value: OpsErrorDetail): boolean {
  const requested = String(value.requested_model || '').trim()
  const upstream = String(value.upstream_model || '').trim()
  return !!requested && !!upstream && requested !== upstream
}
function displayModel(value: OpsErrorDetail): string {
  return String(value.upstream_model || '').trim() || String(value.requested_model || '').trim() || String(value.model || '').trim()
}
function requestTypeLabel(type: number | null | undefined): string {
  const suffix = type === 1 ? 'Sync' : type === 2 ? 'Stream' : type === 3 ? 'Ws' : 'Unknown'
  return t(`admin.ops.errorDetail.requestType${suffix}`)
}
function statusTone(code: number): Tone {
  return code >= 500 ? 'danger' : code >= 400 ? 'warning' : 'neutral'
}
function prettyJSON(raw: string): string {
  try { return JSON.stringify(JSON.parse(raw), null, 2) } catch { return raw }
}
function getUpstreamResponsePreview(value: OpsErrorDetail): string {
  return resolveUpstreamPayload(value) || String(value.error_body || '').trim()
}
function toggleUpstreamDetail(id: number) {
  const next = new Set(expandedUpstreamDetailIds.value)
  if (next.has(id)) next.delete(id)
  else next.add(id)
  expandedUpstreamDetailIds.value = next
}
function copyReportedHeader(name: string, value: string) {
  void copyToClipboard(`${name}: ${value}`, t('admin.ops.errorDetail.reportedHeaders.copied'))
}
function copied() { appStore.showSuccess(t('common.copiedToClipboard')) }
function copyFailed() { appStore.showError(t('common.copyFailed')) }

async function fetchDetail() {
  const id = props.errorId
  if (!props.show || id == null || id <= 0) return
  const current = ++detailRequest
  loading.value = true
  loadError.value = false
  try {
    const result = await (props.errorType === 'upstream' ? opsAPI.getUpstreamErrorDetail : opsAPI.getRequestErrorDetail)(id)
    if (current === detailRequest) detail.value = result
  } catch {
    if (current === detailRequest) loadError.value = true
  } finally {
    if (current === detailRequest) loading.value = false
  }
}
async function fetchCorrelatedUpstreamErrors() {
  const id = props.errorId
  if (!props.show || !showUpstreamList.value || id == null || id <= 0) return
  const current = ++correlatedRequest
  correlatedLoading.value = true
  correlatedError.value = false
  try {
    const result = await opsAPI.listRequestErrorUpstreamErrors(id, { page: 1, page_size: 100, view: 'all' }, { include_detail: true })
    if (current !== correlatedRequest) return
    correlatedUpstream.value = result.items || []
    correlatedTotal.value = result.total ?? correlatedUpstream.value.length
  } catch {
    if (current === correlatedRequest) correlatedError.value = true
  } finally {
    if (current === correlatedRequest) correlatedLoading.value = false
  }
}
watch(() => [props.show, props.errorId, props.errorType] as const, ([show, id]) => {
  detailRequest++
  correlatedRequest++
  detail.value = null
  correlatedUpstream.value = []
  expandedUpstreamDetailIds.value = new Set()
  loading.value = false
  correlatedLoading.value = false
  loadError.value = false
  correlatedError.value = false
  correlatedTotal.value = 0
  if (show && typeof id === 'number' && id > 0) {
    void fetchDetail()
    void fetchCorrelatedUpstreamErrors()
  }
}, { immediate: true })
onBeforeUnmount(() => { detailRequest++; correlatedRequest++ })
function close() { emit('update:show', false) }
function goBack() { close(); emit('back') }
</script>

<template>
  <PDialog :open="show" :title="title" :close-label="t('common.close')" width="extra-wide" @close="close">
    <div class="error-detail" :aria-busy="loading">
      <PInlineAlert v-if="loadError" data-testid="error-detail-load-error" tone="danger" :title="t('admin.ops.failedToLoadErrorDetail')">
        <template #actions><PButton data-action="retry-detail" :loading="loading" @click="fetchDetail">{{ t('common.retry') }}</PButton></template>
      </PInlineAlert>
      <div v-if="loading && !detail" class="error-detail-skeleton" role="status" :aria-label="t('admin.ops.errorDetail.loading')">
        <PSkeleton shape="rect" height="84px" /><PSkeleton v-for="index in 6" :key="index" height="48px" />
      </div>
      <PEmptyState v-else-if="!detail && !loadError" :title="t('admin.ops.errorDetail.noErrorSelected')" compact />
      <template v-if="detail">
        <section class="error-detail-outcome">
          <div class="error-detail-statuses">
            <span>{{ t(detail.client_canceled ? 'usage.errors.downstreamStatus' : 'admin.ops.errorDetail.status') }}</span>
            <PBadge data-testid="error-downstream-status" :tone="statusTone(errorDisplayStatus(detail))">{{ errorDisplayStatus(detail) || '-' }}</PBadge>
            <PBadge v-if="detail.client_canceled" data-testid="error-client-canceled" tone="warning">{{ t('usage.errors.categories.client_cancel') }}</PBadge>
            <span>{{ t('admin.ops.errorDetail.upstreamStatus') }}</span>
            <PBadge :tone="statusTone(detail.upstream_status_code ?? 0)">{{ detail.upstream_status_code ?? '-' }}</PBadge>
            <PBadge>{{ requestTypeLabel(detail.request_type) }}</PBadge>
          </div>
          <h3>{{ t('admin.ops.errorDetail.rootCause') }}</h3>
          <p class="error-detail-message" dir="auto">{{ rootCauseMessage || '-' }}</p>
        </section>

        <section class="error-detail-section">
          <h3>{{ t('admin.ops.errorDetail.basicInfo') }}</h3>
          <dl class="error-detail-fields">
            <div v-for="field in infoFields" :key="field.key">
              <dt>{{ t(`admin.ops.errorDetail.${field.key}`) }}</dt>
              <dd :class="{ 'error-detail-mono': field.mono }" dir="auto">
                <template v-if="field.key === 'model' && hasModelMapping(detail)"><bdi>{{ detail.requested_model }}</bdi><PIcon name="arrowRight" size="small" /><bdi>{{ detail.upstream_model }}</bdi></template>
                <template v-else>{{ field.value }}</template>
                <template v-if="field.key === 'deletedKeyOwner'">
                  <span v-if="detail.deleted_key_name">({{ detail.deleted_key_name }})</span>
                  <PBadge tone="danger">{{ t('admin.ops.errorDetail.keyDeletedBadge') }}</PBadge>
                </template>
              </dd>
            </div>
          </dl>
        </section>

        <section v-if="reportedHeaderGroups.length" class="error-detail-section" data-testid="error-detail-reported-headers">
          <h3>{{ t('admin.ops.errorDetail.reportedHeaders.title') }}</h3>
          <p class="error-detail-help">{{ t('admin.ops.errorDetail.reportedHeaders.hint') }}</p>
          <div v-for="group in reportedHeaderGroups" :key="group.key" class="error-detail-header-group">
            <div v-if="group.accountName || group.accountId != null" class="error-detail-header-owner">
              <span>{{ t('admin.ops.errorDetail.account') }}</span><bdi>{{ group.accountName || '-' }}</bdi><span v-if="group.accountId != null">#{{ group.accountId }}</span>
            </div>
            <dl class="error-detail-headers">
              <div v-for="header in group.headers" :key="header.name">
                <dt>{{ header.name }}</dt><dd dir="auto">{{ header.value }}</dd>
                <PIconButton icon="copy" :label="`${t('common.copy')} ${header.name}`" @click="copyReportedHeader(header.name, header.value)" />
              </div>
            </dl>
          </div>
        </section>

        <section class="error-detail-section">
          <h3>{{ t('admin.ops.errorDetail.diagnosticPayloads') }}</h3>
          <p v-if="!diagnosticPayloadSections.length" class="error-detail-help">{{ t('common.noData') }}</p>
          <div v-else class="error-detail-payloads">
            <PCodeBlock v-for="section in diagnosticPayloadSections" :key="section.key" :code="prettyJSON(section.value)"
              :label="t(`admin.ops.errorDetail.payloads.${section.key}`)" :copy-label="t('common.copy')" :max-height="520" wrap
              @copied="copied" @error="copyFailed" />
          </div>
        </section>

        <section v-if="showUpstreamList" class="error-detail-section" :aria-busy="correlatedLoading">
          <h3>{{ t('admin.ops.errorDetails.upstreamErrors') }}</h3>
          <PInlineAlert v-if="correlatedError" data-testid="error-correlated-load-error" tone="danger" :title="t('admin.ops.errorDetail.correlatedLoadError')">
            <template #actions><PButton data-action="retry-correlated" :loading="correlatedLoading" @click="fetchCorrelatedUpstreamErrors">{{ t('common.retry') }}</PButton></template>
          </PInlineAlert>
          <div v-if="correlatedLoading && !correlatedUpstream.length" role="status" :aria-label="t('common.loading')"><PSkeleton shape="rect" height="84px" /></div>
          <p v-else-if="!correlatedError && !correlatedUpstream.length" class="error-detail-help">{{ t('common.noData') }}</p>
          <p v-if="correlatedTotal > correlatedUpstream.length" class="error-detail-help">{{ t('admin.ops.errorDetail.correlatedLimit', { shown: correlatedUpstream.length, total: correlatedTotal }) }}</p>
          <article v-for="(event, index) in correlatedUpstream" :key="event.id" class="error-detail-event">
            <div class="error-detail-event-heading">
              <strong>#{{ index + 1 }}</strong><PBadge v-if="event.type">{{ event.type }}</PBadge>
              <PBadge :tone="statusTone(event.status_code)">{{ event.status_code ?? '-' }}</PBadge>
              <PButton variant="ghost" :disabled="!getUpstreamResponsePreview(event)" :aria-expanded="expandedUpstreamDetailIds.has(event.id)"
                :aria-controls="`${instanceId}-response-${event.id}`" @click="toggleUpstreamDetail(event.id)">
                <template #leading><PIcon :name="expandedUpstreamDetailIds.has(event.id) ? 'chevronDown' : 'chevronRight'" size="small" /></template>
                {{ t(expandedUpstreamDetailIds.has(event.id) ? 'admin.ops.errorDetail.responsePreview.collapse' : 'admin.ops.errorDetail.responsePreview.expand') }}
              </PButton>
            </div>
            <dl class="error-detail-event-fields">
              <div><dt>{{ t('admin.ops.errorDetail.upstreamEvent.requestId') }}</dt><dd class="error-detail-mono" dir="auto">{{ event.request_id || event.client_request_id || '-' }}</dd></div>
              <div v-if="event.account_name || event.account_id != null"><dt>{{ t('admin.ops.errorDetail.account') }}</dt><dd dir="auto">{{ event.account_name || `#${event.account_id}` }}</dd></div>
            </dl>
            <p v-if="event.message" class="error-detail-message" dir="auto">{{ event.message }}</p>
            <PCodeBlock v-if="expandedUpstreamDetailIds.has(event.id)" :id="`${instanceId}-response-${event.id}`"
              :code="prettyJSON(getUpstreamResponsePreview(event))" :label="t('admin.ops.errorDetail.responseBody')"
              :copy-label="t('common.copy')" :max-height="520" wrap @copied="copied" @error="copyFailed" />
          </article>
        </section>
      </template>
    </div>
    <template v-if="backToList" #footer><PButton data-testid="error-detail-back-to-list" @click="goBack"><template #leading><PIcon name="arrowLeft" size="small" /></template>{{ t('admin.ops.errorDetail.backToList') }}</PButton></template>
  </PDialog>
</template>

<style scoped>
.error-detail { display: grid; min-inline-size: 0; gap: var(--p-space-24); color: var(--p-color-text); font: var(--p-type-body); }
.error-detail h3, .error-detail p, .error-detail dl, .error-detail dd { margin: 0; }
.error-detail h3 { font: var(--p-type-label); font-weight: 600; }
.error-detail-outcome, .error-detail-section, .error-detail-payloads { display: grid; min-inline-size: 0; gap: var(--p-space-12); }
.error-detail-section { padding-block-start: var(--p-space-20); border-block-start: 1px solid var(--p-color-border-subtle); }
.error-detail-statuses, .error-detail-event-heading { display: flex; align-items: center; flex-wrap: wrap; gap: var(--p-space-8); }
.error-detail-statuses > span:not(.p-badge), .error-detail-help, dt { color: var(--p-color-text-secondary); font: var(--p-type-caption); }
.error-detail-statuses > span:not(.p-badge):not(:first-child) { margin-inline-start: var(--p-space-8); }
.error-detail-message { white-space: pre-wrap; overflow-wrap: anywhere; }
.error-detail-fields, .error-detail-event-fields { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: var(--p-space-16) var(--p-space-24); }
.error-detail-fields > div, .error-detail-event-fields > div { display: grid; min-inline-size: 0; align-content: start; gap: var(--p-space-4); }
dd { min-inline-size: 0; overflow-wrap: anywhere; }
.error-detail-mono { font: var(--p-type-code); }
.error-detail-mono > svg { display: inline-block; margin-inline: var(--p-space-4); vertical-align: middle; }
.error-detail-header-group { border-block-end: 1px solid var(--p-color-border-subtle); }
.error-detail-header-owner { display: flex; flex-wrap: wrap; gap: var(--p-space-8); padding-block: var(--p-space-8); font: var(--p-type-caption); }
.error-detail-header-owner span { color: var(--p-color-text-secondary); }
.error-detail-header-owner bdi { overflow-wrap: anywhere; }
.error-detail-headers > div { display: grid; grid-template-columns: minmax(0, 1fr) minmax(0, 2fr) auto; align-items: center; gap: var(--p-space-12); padding-block: var(--p-space-4); border-block-start: 1px solid var(--p-color-border-subtle); }
.error-detail-headers dt, .error-detail-headers dd { font: var(--p-type-code); overflow-wrap: anywhere; }
.error-detail-event { display: grid; min-inline-size: 0; gap: var(--p-space-12); padding-block: var(--p-space-16); border-block-end: 1px solid var(--p-color-border-subtle); }
.error-detail-event-heading > .p-button { margin-inline-start: auto; }
.error-detail-skeleton { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: var(--p-space-16); }
.error-detail-skeleton > :first-child { grid-column: 1 / -1; }
@media (max-width: 639px) {
  .error-detail-fields, .error-detail-event-fields { grid-template-columns: minmax(0, 1fr); }
  .error-detail-headers > div { grid-template-columns: minmax(0, 1fr) auto; }
  .error-detail-headers dt { grid-column: 1; }
  .error-detail-headers dd { grid-column: 1; }
  .error-detail-headers .p-icon-button { grid-column: 2; grid-row: 1 / 3; }
}
</style>
