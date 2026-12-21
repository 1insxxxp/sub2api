<template>
  <section class="claims-panel">
    <div class="claim-stats">
      <PStat :label="t('admin.usage.emptyResponseClaims.rate')" :value="formatPercent(metrics?.empty_response_rate ?? 0)" />
      <PStat :label="t('admin.usage.emptyResponseClaims.claims')" :value="String(metrics?.total_claims ?? 0)" />
      <PStat :label="t('admin.usage.emptyResponseClaims.refunded')" :value="'$' + (metrics?.total_refund_amount ?? 0).toFixed(4)" />
      <PStat :label="t('admin.usage.emptyResponseClaims.pending')" :value="String(metrics?.manual_review_claims ?? 0)" />
    </div>
    <PInlineAlert v-if="rateWarning" tone="warning">{{ t('admin.usage.emptyResponseClaims.warning', { rate: formatPercent(metrics?.empty_response_rate ?? 0) }) }}</PInlineAlert>
    <div v-if="hasRankings" class="claim-rankings"><section v-for="ranking in rankings" :key="ranking.key"><h3>{{ ranking.label }}</h3><ol><li v-for="(item, index) in ranking.items.slice(0, 6)" :key="`${ranking.key}-${item.id}-${item.name}`"><span>{{ index + 1 }}</span><span class="claim-ranking-name" :title="item.name">{{ item.name }}</span><span :class="{ 'claim-warning': item.empty_response_rate >= warningThreshold }">{{ formatPercent(item.empty_response_rate) }} · {{ item.claims }} · {{ '$' + item.refund_amount.toFixed(4) }}</span></li></ol></section></div>
    <div class="claim-toolbar">
      <PSelect :model-value="status" :options="statusOptions" :label="t('admin.usage.emptyResponseClaims.statusLabel')" data-testid="claim-status-filter" @update:model-value="setStatus" />
      <PIconButton icon="refresh" :label="t('common.refresh')" :disabled="loading" @click="reload" />
      <PCheckbox :model-value="allPageSelected" :indeterminate="somePageSelected" :disabled="!selectableClaims.length" data-testid="select-page-claims-mobile" :label="t('admin.usage.emptyResponseClaims.selectPage')" @update:model-value="togglePageSelection" />
      <span v-if="selectedIDs.length">{{ t('admin.usage.emptyResponseClaims.selectedCount', { count: selectedIDs.length }) }}</span>
      <div v-if="selectedIDs.length" class="claim-batch-actions"><PButton data-testid="batch-reject-claims" @click="openBatch('reject')">{{ t('admin.usage.emptyResponseClaims.batchReject') }}</PButton><PButton data-testid="batch-approve-claims" variant="primary" @click="openBatch('approve')">{{ t('admin.usage.emptyResponseClaims.batchApprove') }}</PButton></div>
    </div>
    <div v-if="batchResult" data-testid="batch-result" class="claim-batch-result" role="status"><p>{{ t('admin.usage.emptyResponseClaims.batchResult', { succeeded: batchResult.succeeded.length, failed: Object.keys(batchResult.failed).length }) }}</p><ul v-if="Object.keys(batchResult.failed).length"><li v-for="(reason, id) in batchResult.failed" :key="id">#{{ id }} · {{ reason }}</li></ul></div>
    <PSpinner v-if="loading && !claims.length" :label="t('common.loading')" />
    <PEmptyState v-else-if="!loading && !claims.length" :title="t('admin.usage.emptyResponseClaims.empty')" illustration="empty" />
    <div data-testid="claim-mobile-cards" class="claim-mobile">
      <PRecordCard v-for="claim in claims" :key="claim.id">
        <template #selection><PCheckbox :data-testid="`select-claim-${claim.id}-mobile`" :model-value="selected.has(claim.id)" :disabled="!canReview(claim)" hide-label :label="t('common.selectOption') + ' #' + claim.id" @update:model-value="toggleSelected(claim.id)" /></template>
        <template #identity><strong>{{ claim.model }}</strong><p>{{ claim.user_email }}</p></template>
        <template #status><PBadge :tone="statusTone(claim.status)">{{ t(`admin.usage.emptyResponseClaims.status.${claim.status}`) }}</PBadge></template>
        <template #summary><p>{{ claim.group_name }} · {{ claim.account_name }}</p><p>{{ evidenceSummary(claim) }}</p><p>{{ usageSummary(claim) }}</p><p>{{ reasonSummary(claim) }}</p><strong>{{ '$' + claim.estimated_refund.toFixed(6) }}</strong></template>
        <template #actions><div class="claim-actions"><PIconButton :data-testid="`view-claim-${claim.id}`" icon="eye" :label="t('admin.usage.emptyResponseClaims.viewDetails')" @click="openDetail(claim)" /><template v-if="canReview(claim)"><PIconButton :data-testid="`reject-claim-${claim.id}`" icon="x" :label="t('admin.usage.emptyResponseClaims.reject')" @click="openReview(claim, 'reject')" /><PIconButton :data-testid="`approve-claim-${claim.id}`" icon="check" :label="t('admin.usage.emptyResponseClaims.approve')" @click="openReview(claim, 'approve')" /></template></div></template>
      </PRecordCard>
    </div>
    <PTable v-if="claims.length" class="claim-desktop" data-testid="claim-desktop-table" :caption="t('admin.usage.emptyResponseClaims.tab')">
      <thead><tr><th scope="col"><PCheckbox data-testid="select-page-claims" :model-value="allPageSelected" :indeterminate="somePageSelected" :disabled="!selectableClaims.length" hide-label :label="t('admin.usage.emptyResponseClaims.selectPage')" @update:model-value="togglePageSelection" /></th><th scope="col">{{ t('admin.usage.emptyResponseClaims.identity') }}</th><th scope="col">{{ t('usage.model') }}</th><th scope="col">{{ t('admin.usage.emptyResponseClaims.evidence') }}</th><th scope="col">{{ t('admin.usage.emptyResponseClaims.refund') }}</th><th scope="col">{{ t('admin.usage.emptyResponseClaims.statusLabel') }}</th><th scope="col">{{ t('common.actions') }}</th></tr></thead>
      <tbody><tr v-for="claim in claims" :key="claim.id"><td><PCheckbox :data-testid="`select-claim-${claim.id}-desktop`" :model-value="selected.has(claim.id)" :disabled="!canReview(claim)" hide-label :label="t('common.selectOption') + ' #' + claim.id" @update:model-value="toggleSelected(claim.id)" /></td><td><p>{{ claim.user_email }}</p><small>{{ claim.group_name }} · {{ claim.account_name }}</small></td><td>{{ claim.model }}</td><td><p>{{ evidenceSummary(claim) }}</p><small>{{ usageSummary(claim) }}</small><p>{{ reasonSummary(claim) }}</p></td><td>{{ '$' + claim.estimated_refund.toFixed(6) }}</td><td><PBadge :tone="statusTone(claim.status)">{{ t(`admin.usage.emptyResponseClaims.status.${claim.status}`) }}</PBadge></td><td><div class="claim-actions"><PIconButton :data-testid="`view-claim-${claim.id}`" icon="eye" :label="t('admin.usage.emptyResponseClaims.viewDetails')" @click="openDetail(claim)" /><template v-if="canReview(claim)"><PIconButton :data-testid="`reject-claim-${claim.id}`" icon="x" :label="t('admin.usage.emptyResponseClaims.reject')" @click="openReview(claim, 'reject')" /><PIconButton :data-testid="`approve-claim-${claim.id}`" icon="check" :label="t('admin.usage.emptyResponseClaims.approve')" @click="openReview(claim, 'approve')" /></template></div></td></tr></tbody>
    </PTable>
    <PPagination v-if="total > pageSize" :page="page" :total="total" :page-size="pageSize" :label="t('admin.usage.emptyResponseClaims.tab')" :previous-label="t('pagination.previous')" :next-label="t('pagination.next')" @update:page="changePage" />
    <EmptyResponseClaimReviewDialog :show="Boolean(reviewClaim)" :claim="reviewClaim" :claims="batchMode ? selectedClaims : undefined" :action="reviewAction" :submitting="submitting" :batch-count="batchMode ? selectedIDs.length : 1" :batch-estimated-refund="batchMode ? selectedEstimatedRefund : reviewClaim?.estimated_refund" @close="reviewClaim = null" @submit="submitReview" />
  </section>
</template><script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { adminUsageAPI } from '@/api/admin/usage'
import type { AdminEmptyResponseClaim, EmptyResponseClaimMetrics } from '@/api/admin/usage'
import { useAppStore } from '@/stores/app'
import { PBadge, PButton, PCheckbox, PEmptyState, PIconButton, PInlineAlert, PPagination, PRecordCard, PSelect, PSpinner, PStat, PTable, type Tone } from '@/components/passion'
import EmptyResponseClaimReviewDialog from './EmptyResponseClaimReviewDialog.vue'

const props = defineProps<{ startDate: string; endDate: string }>()
const { t } = useI18n()
const appStore = useAppStore()
const claims = ref<AdminEmptyResponseClaim[]>([])
const metrics = ref<EmptyResponseClaimMetrics | null>(null)
const status = ref('')
const page = ref(1)
const pageSize = 20
const total = ref(0)
const loading = ref(false)
const submitting = ref(false)
const selected = ref(new Set<number>())
const claimCache = ref(new Map<number, AdminEmptyResponseClaim>())
const reviewClaim = ref<AdminEmptyResponseClaim | null>(null)
const reviewAction = ref<'view' | 'approve' | 'reject'>('view')
const batchMode = ref(false)
const batchResult = ref<{ succeeded: number[]; failed: Record<number, string>; claims: AdminEmptyResponseClaim[] } | null>(null)
const reviewableStatuses = new Set(['manual_review', 'evaluating', 'approved'])
const canReview = (claim: AdminEmptyResponseClaim) => reviewableStatuses.has(claim.status)
const selectedIDs = computed(() => Array.from(selected.value))
const selectedClaims = computed(() => selectedIDs.value
  .map((id) => claimCache.value.get(id))
  .filter((claim): claim is AdminEmptyResponseClaim => Boolean(claim)))
const selectedEstimatedRefund = computed(() => selectedIDs.value.reduce((sum, id) => sum + (claimCache.value.get(id)?.estimated_refund ?? 0), 0))
const selectableClaims = computed(() => claims.value.filter(canReview))
const selectedPageCount = computed(() => selectableClaims.value.filter((claim) => selected.value.has(claim.id)).length)
const allPageSelected = computed(() => selectableClaims.value.length > 0 && selectedPageCount.value === selectableClaims.value.length)
const somePageSelected = computed(() => selectedPageCount.value > 0 && !allPageSelected.value)
const warningThreshold = 0.01
const rateWarning = computed(() => (metrics.value?.empty_response_rate ?? 0) >= warningThreshold)
const rankings = computed(() => [
  { key: 'group', label: t('admin.usage.emptyResponseClaims.rankings.group'), items: metrics.value?.by_group ?? [] },
  { key: 'account', label: t('admin.usage.emptyResponseClaims.rankings.account'), items: metrics.value?.by_account ?? [] },
  { key: 'model', label: t('admin.usage.emptyResponseClaims.rankings.model'), items: metrics.value?.by_model ?? [] },
])
const hasRankings = computed(() => rankings.value.some((ranking) => ranking.items.length > 0))

const load = async (preserveSelectedIDs: Set<number> | null = null) => {
  loading.value = true
  try {
    const [list, summary] = await Promise.all([
      adminUsageAPI.listClaims({ page: page.value, page_size: pageSize, status: status.value || undefined, start_date: props.startDate, end_date: props.endDate }),
      adminUsageAPI.getClaimMetrics({ start_date: props.startDate, end_date: props.endDate }),
    ])
    claims.value = list.items
    for (const claim of list.items) claimCache.value.set(claim.id, claim)
    total.value = list.total
    metrics.value = summary
    if (preserveSelectedIDs) {
      selected.value = new Set(preserveSelectedIDs)
    } else {
      selected.value = new Set()
      claimCache.value.clear()
      for (const claim of list.items) claimCache.value.set(claim.id, claim)
    }
  } catch (error) {
    console.error('Failed to load empty-response claims:', error)
    appStore.showError(t('admin.usage.emptyResponseClaims.loadFailed'))
  } finally {
    loading.value = false
  }
}
const reload = () => {
  page.value = 1
  batchResult.value = null
  void load()
}
const changePage = (value: number) => {
  if (value === page.value || value < 1) return
  page.value = value
  batchResult.value = null
  void load(selected.value)
}
const toggleSelected = (id: number) => {
  const claim = claimCache.value.get(id)
  if (!claim || !canReview(claim)) return
  const next = new Set(selected.value)
  next.has(id) ? next.delete(id) : next.add(id)
  selected.value = next
}
const togglePageSelection = () => {
  if (selectableClaims.value.length === 0) return
  const next = new Set(selected.value)
  for (const claim of selectableClaims.value) {
    if (allPageSelected.value) next.delete(claim.id)
    else next.add(claim.id)
  }
  selected.value = next
}
const evidenceSummary = (claim: AdminEmptyResponseClaim) => {
  const e = claim.evidence
  return t('admin.usage.emptyResponseClaims.evidenceSummary', {
    http: e.http_status,
    upstream: e.upstream_status,
    events: e.event_count,
    completion: t(e.stream_completed
      ? 'admin.usage.emptyResponseClaims.complete'
      : 'admin.usage.emptyResponseClaims.interrupted'),
  })
}
const reasonSummary = (claim: AdminEmptyResponseClaim) => t(`usage.emptyResponse.reasonCode.${claim.reason_code}`)
const usageSummary = (claim: AdminEmptyResponseClaim) => `${claim.request_id || '—'} · ${claim.input_tokens}/${claim.output_tokens} tokens · ${claim.inbound_endpoint || '—'}`
const statusTone = (value: string): Tone => value === 'compensated' ? 'success' : value === 'rejected' ? 'danger' : 'warning'
const statusOptions = computed(() => [{ value: '', label: t('admin.usage.emptyResponseClaims.allStatuses') }, ...['evaluating', 'manual_review', 'approved', 'compensated', 'rejected'].map(value => ({ value, label: t('admin.usage.emptyResponseClaims.status.' + value) }))])
const setStatus = (value: string | null) => { status.value = value || ''; reload() }
const openDetail = (claim: AdminEmptyResponseClaim) => {
  reviewClaim.value = claim
  reviewAction.value = 'view'
  batchMode.value = false
}
const openReview = (claim: AdminEmptyResponseClaim, action: 'approve' | 'reject') => {
  reviewClaim.value = claim
  reviewAction.value = action
  batchMode.value = false
}
const openBatch = (action: 'approve' | 'reject') => {
  const first = selectedClaims.value[0]
  if (!first) return
  reviewClaim.value = first
  reviewAction.value = action
  batchMode.value = true
  batchResult.value = null
}
const submitReview = async (note: string) => {
  if (!reviewClaim.value || reviewAction.value === 'view') return
  submitting.value = true
  try {
    if (batchMode.value) {
      const result = await adminUsageAPI.batchClaims({
        ids: selectedIDs.value,
        action: reviewAction.value === 'approve' ? 'approved' : 'rejected',
        note,
      })
      batchResult.value = result
      if (Object.keys(result.failed).length) {
        appStore.showError(t('admin.usage.emptyResponseClaims.batchPartialFailure'))
      }
      const failedIDs = new Set(Object.keys(result.failed).map(Number))
      reviewClaim.value = null
      await load(failedIDs)
      return
    } else if (reviewAction.value === 'approve') {
      await adminUsageAPI.approveClaim(reviewClaim.value.id, { note })
    } else {
      await adminUsageAPI.rejectClaim(reviewClaim.value.id, { note })
    }
    reviewClaim.value = null
    appStore.showSuccess(t('admin.usage.emptyResponseClaims.reviewSuccess'))
    await load()
  } catch (error) {
    console.error('Failed to review empty-response claim:', error)
    appStore.showError(t('admin.usage.emptyResponseClaims.reviewFailed'))
  } finally {
    submitting.value = false
  }
}
const formatPercent = (value: number) => `${(value * 100).toFixed(2)}%`

watch(() => [props.startDate, props.endDate], reload)
onMounted(reload)
defineExpose({ reload })
</script>

<style scoped>
.claims-panel { display: grid; gap: var(--p-space-20); min-width: 0; padding-block: var(--p-space-16); }
.claim-stats, .claim-rankings { display: grid; grid-template-columns: repeat(4, minmax(0, 1fr)); gap: var(--p-space-20); }
.claim-stats :deep(dd) { font-size: 22px; overflow-wrap: anywhere; }
.claim-rankings { grid-template-columns: repeat(3, minmax(0, 1fr)); border-block: 1px solid var(--p-color-border-subtle); padding-block: var(--p-space-16); }
.claim-rankings section { min-width: 0; }
.claim-rankings h3 { font: var(--p-type-label); font-weight: 600; }
.claim-rankings ol { margin-top: 12px; display: grid; gap: 10px; }
.claim-rankings li { display: flex; gap: 8px; font: var(--p-type-caption); align-items: baseline; }
.claim-ranking-name { flex: 1; min-width: 0; overflow-wrap: anywhere; }
.claim-warning { color: var(--p-color-warning); }
.claim-toolbar, .claim-batch-actions, .claim-actions { display: flex; flex-wrap: wrap; align-items: center; gap: var(--p-space-8); }
.claim-toolbar > .p-select { width: 180px; }
.claim-toolbar > span { font: var(--p-type-label); color: var(--p-color-text-secondary); }
.claim-batch-actions { margin-inline-start: auto; }
.claim-batch-result { padding-block: var(--p-space-12); border-block: 1px solid var(--p-color-border-subtle); font: var(--p-type-label); }
.claim-batch-result ul { color: var(--p-color-danger); }
.claim-desktop :deep(table) { min-width: 1000px; }
.claim-desktop small { color: var(--p-color-text-secondary); }
.claim-mobile { display: none; }
.claim-mobile p { margin-block: 4px; color: var(--p-color-text-secondary); font: var(--p-type-caption); overflow-wrap: anywhere; }
.claim-mobile strong { font: var(--p-type-label); font-weight: 600; overflow-wrap: anywhere; }
@media(max-width: 1023px) { .claim-desktop { display: none; } .claim-mobile { display: grid; gap: var(--p-space-12); } .claim-rankings { grid-template-columns: minmax(0, 1fr); } }
@media(max-width: 639px) { .claim-stats { grid-template-columns: repeat(2, minmax(0, 1fr)); } .claim-batch-actions { width: 100%; margin: 0; } }
</style>
