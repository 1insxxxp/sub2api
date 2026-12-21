<template>
  <PDialog :open="show && Boolean(primaryClaim)" :title="dialogTitle" :close-label="t('common.close')" width="wide" @close="emit('close')">
    <div v-if="primaryClaim" class="claim-review">
      <div v-if="isBatch" data-testid="batch-review-summary"><p>{{ t('admin.usage.emptyResponseClaims.batchSelected', { count: batchCount }) }}</p><p>{{ t('admin.usage.emptyResponseClaims.batchEstimatedRefund', { amount: batchEstimatedRefund.toFixed(6) }) }}</p></div>
      <section v-if="isBatch"><h3>{{ t('admin.usage.emptyResponseClaims.batchReviewItems') }}</h3><div data-testid="batch-review-list" class="claim-review-list">
        <article v-for="item in reviewClaims" :key="item.id" :data-testid="`batch-review-item-${item.id}`">
          <button :data-testid="`toggle-batch-review-item-${item.id}`" type="button" class="claim-review-toggle" :aria-expanded="expandedClaimID === item.id" @click="toggleExpanded(item.id)"><span>#{{ item.id }}</span><span class="claim-review-identity"><strong>{{ item.model }}</strong><small>{{ item.user_email }} · {{ item.group_name }} · {{ item.account_name }}</small><small>{{ t(`usage.emptyResponse.reasonCode.${item.reason_code}`) }} · {{ evidenceSummary(item) }}</small></span><strong>{{ '$' + item.estimated_refund.toFixed(6) }}</strong><PIcon :name="expandedClaimID === item.id ? 'chevronDown' : 'chevronRight'" /></button>
          <div v-if="expandedClaimID === item.id" :data-testid="`batch-review-detail-${item.id}`" class="claim-review-expanded"><EmptyResponseClaimDetails :claim="item" :show-summary="false" /></div>
        </article>
      </div></section>
      <EmptyResponseClaimDetails v-else data-testid="claim-review-context" :claim="primaryClaim" />
      <PFormField v-if="action !== 'view'" :label="t(action === 'reject' ? 'admin.usage.emptyResponseClaims.rejectionNote' : 'admin.usage.emptyResponseClaims.reviewNote')" :required="action === 'reject'">
        <PTextarea v-model="note" :label="t(action === 'reject' ? 'admin.usage.emptyResponseClaims.rejectionNote' : 'admin.usage.emptyResponseClaims.reviewNote')" :rows="4" maxlength="2000" />
      </PFormField>
    </div>
    <template #footer><PButton v-if="action === 'view'" variant="primary" @click="emit('close')">{{ t('admin.usage.emptyResponseClaims.closeDetail') }}</PButton><template v-else><PButton :disabled="submitting" @click="emit('close')">{{ t('common.cancel') }}</PButton><PButton data-testid="submit-claim-review" :variant="action === 'approve' ? 'primary' : 'danger'" :loading="submitting" :disabled="submitting || (action === 'reject' && !note.trim())" @click="emit('submit', note.trim())">{{ t('common.confirm') }}</PButton></template></template>
  </PDialog>
</template><script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { PButton, PDialog, PFormField, PIcon, PTextarea } from '@/components/passion'
import { useI18n } from 'vue-i18n'
import type { AdminEmptyResponseClaim } from '@/api/admin/usage'
import EmptyResponseClaimDetails from './EmptyResponseClaimDetails.vue'

const props = defineProps<{
  show: boolean
  claim: AdminEmptyResponseClaim | null
  claims?: AdminEmptyResponseClaim[]
  action: 'view' | 'approve' | 'reject'
  submitting: boolean
  batchCount?: number
  batchEstimatedRefund?: number
}>()
const emit = defineEmits<{ close: []; submit: [note: string] }>()
const { t } = useI18n()
const note = ref('')
const expandedClaimID = ref<number | null>(null)
const reviewClaims = computed(() => props.claims?.length ? props.claims : props.claim ? [props.claim] : [])
const primaryClaim = computed(() => reviewClaims.value[0] ?? null)
const isBatch = computed(() => reviewClaims.value.length > 1)
const batchCount = computed(() => props.batchCount ?? reviewClaims.value.length)
const batchEstimatedRefund = computed(() => props.batchEstimatedRefund ?? reviewClaims.value.reduce((sum, item) => sum + item.estimated_refund, 0))
const dialogTitle = computed(() => props.action === 'view'
  ? t('admin.usage.emptyResponseClaims.detailTitle')
  : props.action === 'approve'
    ? t('admin.usage.emptyResponseClaims.approve')
    : t('admin.usage.emptyResponseClaims.reject'))
const toggleExpanded = (id: number) => {
  expandedClaimID.value = expandedClaimID.value === id ? null : id
}
const evidenceSummary = (claim: AdminEmptyResponseClaim) => t('admin.usage.emptyResponseClaims.evidenceSummary', {
  http: claim.evidence.http_status,
  upstream: claim.evidence.upstream_status,
  events: claim.evidence.event_count,
  completion: t(claim.evidence.stream_completed
    ? 'admin.usage.emptyResponseClaims.complete'
    : 'admin.usage.emptyResponseClaims.interrupted'),
})

watch(() => props.show, (show) => {
  if (!show) return
  note.value = ''
  expandedClaimID.value = reviewClaims.value[0]?.id ?? null
})
</script>

<style scoped>
.claim-review { display: grid; gap: var(--p-space-20); }
.claim-review h3 { font: var(--p-type-label); font-weight: 600; }
.claim-review-list { max-height: 54dvh; overflow-y: auto; overscroll-behavior: contain; margin-top: 12px; }
.claim-review-list article { border-bottom: 1px solid var(--p-color-border-subtle); }
.claim-review-toggle { display: flex; align-items: start; gap: var(--p-space-12); width: 100%; padding-block: var(--p-space-16); text-align: start; font: var(--p-type-label); }
.claim-review-toggle:hover { background: var(--p-color-hover); }
.claim-review-toggle:focus-visible { outline: 2px solid var(--p-color-focus); outline-offset: -2px; }
.claim-review-identity { flex: 1; min-width: 0; display: grid; gap: 4px; overflow-wrap: anywhere; }
.claim-review-identity small { color: var(--p-color-text-secondary); }
.claim-review-expanded { padding-block: var(--p-space-16); border-top: 1px solid var(--p-color-border-subtle); }
</style>
