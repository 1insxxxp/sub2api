<template>
  <div ref="panel" class="trial-management">
    <div class="trial-heading">
      <PSegmentedControl :model-value="receipts ? 'receipts' : 'reviews'" :label="t('onsiteSupport.admin.title')"
        :options="modes" @update:model-value="switchList" />
      <PButton v-if="!receipts && !forbidden && auth.user?.role === 'admin'" data-test="trial-policy" @click="policyOpen = true">
        <template #leading><PIcon name="cog" size="small" /></template>
        {{ t('onsiteSupport.policy.title') }}
      </PButton>
    </div>
    <PListToolbar v-model:filters-open="filtersOpen" :active-filters="activeFilters" :filter-label="t('common.filter')">
      <template #search>
        <PSearchInput v-model="search" data-test="trial-search" :label="t('onsiteSupport.admin.search')"
          :placeholder="t('onsiteSupport.admin.search')" :clear-label="t('common.clear')"
          @search="$event.reason === 'enter' && applySearch()" />
      </template>
      <template #actions>
        <span class="trial-muted" aria-live="polite">{{ t('onsiteSupport.admin.pendingCount', { count: pendingCount }) }}</span>
        <PIconButton icon="refresh" :label="t('onsiteSupport.refresh')" :loading="loading" :disabled="forbidden || invalidDates" @click="loadList" />
      </template>
      <template #filters>
        <PFormField v-if="!receipts" v-slot="{ controlId }" :label="t('onsiteSupport.admin.status')">
          <PSelect :id="controlId" data-test="trial-status-filter" :model-value="filterStatus" :options="statusOptions"
            :label="t('onsiteSupport.admin.status')" @update:model-value="filterStatus = $event ?? 'pending'" />
        </PFormField>
        <PFormField v-slot="{ controlId }" :label="t('onsiteSupport.admin.from')">
          <PInput :id="controlId" v-model="from" data-test="trial-from" type="date" />
        </PFormField>
        <PFormField v-slot="{ controlId }" :label="t('onsiteSupport.admin.to')">
          <PInput :id="controlId" v-model="to" data-test="trial-to" type="date" :aria-invalid="invalidDates" />
        </PFormField>
      </template>
    </PListToolbar>
    <PInlineAlert v-if="invalidDates" tone="danger" urgent>{{ t('onsiteSupport.errors.dateRange') }}</PInlineAlert>
    <PInlineAlert v-else-if="listError" tone="danger" urgent>
      {{ t(listError) }}
      <template #actions><PButton v-if="!forbidden" @click="loadList">{{ t('onsiteSupport.retry') }}</PButton></template>
    </PInlineAlert>
    <p v-if="loading && !items.length" role="status" class="trial-muted">{{ t('onsiteSupport.loading') }}</p>
    <PEmptyState v-else-if="!items.length && !invalidDates && !listError" compact icon="search"
      :title="t(receipts ? 'onsiteSupport.admin.noReceipts' : 'onsiteSupport.admin.noResults')" />
    <PTable v-else-if="items.length && width >= 820" :caption="t(receipts ? 'onsiteSupport.admin.receipts' : 'onsiteSupport.admin.reviews')">
      <thead>
        <tr>
          <th scope="col">{{ t('onsiteSupport.admin.account') }}</th>
          <th scope="col">{{ t('onsiteSupport.admin.status') }}</th>
          <th scope="col" data-align="end">{{ t('onsiteSupport.amount') }}</th>
          <th v-if="!receipts" scope="col">{{ t('onsiteSupport.admin.risk') }}</th>
          <th scope="col">{{ dateLabel }}</th>
          <th scope="col" data-align="end">{{ t('onsiteSupport.admin.detail') }}</th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="row in items" :key="row.id">
          <td class="trial-account">{{ row.email }}<small>ID {{ row.user_id }}</small></td>
          <td>
            <PStatusBadge :tone="tones[row.status]" :label="t('onsiteSupport.status.' + row.status)" />
            <small v-if="row.legacy">{{ t('onsiteSupport.legacy') }}</small>
          </td>
          <td data-align="end">${{ row.amount.toFixed(2) }}</td>
          <td v-if="!receipts" class="trial-risk">{{ risks(row) }}</td>
          <td>{{ recordDate(row) }}</td>
          <td data-align="end">
            <PIconButton :data-test="'trial-detail-' + row.id" icon="eye" :label="t('onsiteSupport.admin.detail') + ' ' + row.email"
              :disabled="forbidden" @click="openDetail(row.id)" />
          </td>
        </tr>
      </tbody>
    </PTable>
    <div v-else-if="items.length" class="trial-records">
      <PRecordCard v-for="row in items" :key="row.id">
        <template #identity>{{ row.email }}<small>ID {{ row.user_id }}</small></template>
        <template #status>
          <PIconButton :data-test="'trial-detail-' + row.id" icon="eye" :label="t('onsiteSupport.admin.detail') + ' ' + row.email"
            :disabled="forbidden" @click="openDetail(row.id)" />
        </template>
        <template #summary>
          <div class="trial-line">
            <PStatusBadge :tone="tones[row.status]" :label="t('onsiteSupport.status.' + row.status)" />
            <strong>${{ row.amount.toFixed(2) }}</strong>
          </div>
          <div v-if="!receipts"><small>{{ t('onsiteSupport.admin.risk') }}</small>{{ risks(row) }}</div>
          <div class="trial-line"><small>{{ dateLabel }}</small>{{ recordDate(row) }}</div>
          <small v-if="row.legacy">{{ t('onsiteSupport.legacy') }}</small>
        </template>
      </PRecordCard>
    </div>
    <Pagination v-if="total > 0" v-model:page="page" v-model:page-size="pageSize" passion :total="total" :loading="loading" />

    <TrialPolicyDialog v-if="policyOpen && !forbidden && auth.user?.role === 'admin'" @close="policyOpen = false" @applied="loadList" />
    <PDialog :open="detailId !== null" :title="dialogTitle" :width="decision ? 'normal' : 'wide'"
      :close-label="t('onsiteSupport.close')" :dismissible="!reviewing" @close="decision ? cancelReview() : closeDetail()">
      <p v-if="detailLoading" role="status" class="trial-muted">{{ t('onsiteSupport.loading') }}</p>
      <PInlineAlert v-if="detailError" tone="danger" urgent>
        {{ t(detailError) }}
        <template #actions>
          <PButton :disabled="detailLoading || forbidden" @click="refreshDetail">{{ t('onsiteSupport.retry') }}</PButton>
        </template>
      </PInlineAlert>
      <div v-if="selected && decision" class="trial-detail">
        <p ref="step" tabindex="-1">
          {{ decision === 'approve' ? t('onsiteSupport.admin.approveMessage', {
            email: selected.email, id: selected.user_id, amount: selected.amount.toFixed(2),
          }) : selected.email + ' · ID ' + selected.user_id }}
        </p>
        <PFormField v-slot="{ controlId }" :label="t('onsiteSupport.admin.optionalReason')">
          <PTextarea :id="controlId" v-model="reason" data-test="trial-review-reason" :rows="3" maxlength="500"
            :placeholder="t(decision === 'approve' ? 'onsiteSupport.admin.defaultApproval' : 'onsiteSupport.admin.defaultRejection')"
            :disabled="reviewing" />
        </PFormField>
        <PInlineAlert v-if="reviewError" tone="danger" urgent>{{ t('onsiteSupport.errors.review') }}</PInlineAlert>
      </div>
      <div v-else-if="selected" class="trial-detail">
        <div ref="step" class="trial-line" tabindex="-1">
          <div>{{ selected.email }}<small>ID {{ selected.user_id }}</small></div>
          <PStatusBadge :tone="tones[selected.status]" :label="t('onsiteSupport.status.' + selected.status)" />
        </div>
        <dl class="trial-facts">
          <div>
            <dt>{{ t('onsiteSupport.amount') }}</dt>
            <dd class="tabular-nums">${{ selected.amount.toFixed(2) }}</dd>
          </div>
          <div>
            <dt>{{ t('onsiteSupport.createdAt') }}</dt>
            <dd>{{ formatDateTime(selected.created_at) }}</dd>
          </div>
          <div v-if="selected.reviewed_at">
            <dt>{{ t('onsiteSupport.reviewedAt') }}</dt>
            <dd>{{ formatDateTime(selected.reviewed_at) }}</dd>
          </div>
          <div v-if="selected.reviewed_by">
            <dt>{{ t('onsiteSupport.reviewedBy') }}</dt>
            <dd>{{ selected.reviewed_by }}</dd>
          </div>
          <div v-if="selected.granted_at">
            <dt>{{ t('onsiteSupport.grantedAt') }}</dt>
            <dd>{{ formatDateTime(selected.granted_at) }}</dd>
          </div>
        </dl>
        <p v-if="selected.legacy" class="trial-muted text-xs">
          {{ t('onsiteSupport.legacy') }}
        </p>
        <section v-if="selected.review_reason" class="trial-detail-section">
          <h3>{{ t('onsiteSupport.reason') }}</h3>
          <p class="whitespace-pre-wrap break-words">{{ selected.review_reason }}</p>
        </section>
        <section class="trial-detail-section">
          <h3>{{ t('onsiteSupport.admin.risk') }}</h3>
          <RiskEvidenceDetails
            :evidence="selected.risk_evidence"
            :fallback-rules="(selected.risk_reasons ?? []).map(code => ({ code, items: [] }))"
            context="trial"
          />
        </section>
        <section v-if="!selected.risk_evidence" class="trial-detail-section">
          <h3>{{ t('onsiteSupport.admin.related') }}</h3>
          <ul
            v-if="selected.related_accounts?.length"
            class="trial-peers"
          >
            <li
              v-for="peer in selected.related_accounts"
              :key="peer.user_id"
              class="space-y-1 py-3"
            >
              <p class="break-all">
                {{ peer.email }} <span class="trial-muted">· ID {{ peer.user_id }}</span>
              </p>
              <p class="trial-muted">{{ peer.reasons.map(riskLabel).join(' · ') }}</p>
              <p>
                {{ peerStatus(peer.trial_status) }}
                <span v-if="peer.granted_at" class="trial-muted">
                  · {{ formatDateTime(peer.granted_at) }}
                </span>
              </p>
            </li>
          </ul>
          <p v-else class="trial-muted">{{ t('onsiteSupport.admin.noRelated') }}</p>
        </section>
      </div>
      <template #footer>
        <template v-if="decision">
          <PButton :disabled="reviewing" @click="cancelReview">{{ t('common.cancel') }}</PButton>
          <PButton data-test="trial-review-confirm" :variant="decision === 'approve' ? 'primary' : 'danger'"
            :loading="reviewing" :disabled="!canReview" @click="submitReview">
            {{ t(reviewing ? 'onsiteSupport.admin.submitting' : 'onsiteSupport.admin.confirm') }}
          </PButton>
        </template>
        <template v-else-if="selected?.status === 'pending'">
          <PButton data-test="trial-reject" :disabled="detailLoading || forbidden" @click="startReview('reject')">
            {{ t('onsiteSupport.admin.reject') }}
          </PButton>
          <PButton data-test="trial-approve" variant="primary" :disabled="detailLoading || forbidden" @click="startReview('approve')">
            {{ t('onsiteSupport.admin.approve') }}
          </PButton>
        </template>
        <PButton v-else @click="closeDetail">{{ t('onsiteSupport.close') }}</PButton>
      </template>
    </PDialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAuthStore } from '@/stores/auth'
import { listTrials, getTrial, reviewTrial } from '@/api/admin/trials'
import type { TrialApplication, TrialStatus } from '@/api/support'
import { useElementSize, useMediaQuery } from '@vueuse/core'
import {
  PButton, PDialog, PEmptyState, PFormField, PIcon, PIconButton, PInlineAlert, PInput, PListToolbar,
  PRecordCard, PSearchInput, PSegmentedControl, PSelect, PStatusBadge, PTable, PTextarea, type Tone,
} from '@/components/passion'
import RiskEvidenceDetails from '@/components/admin/RiskEvidenceDetails.vue'
import Pagination from '@/components/common/Pagination.vue'
import TrialPolicyDialog from './TrialPolicyDialog.vue'
import { formatDateTime } from '@/utils/format'

const emit = defineEmits<{
  'pending-count': [count: number]
  'access-denied': []
}>()
const { t } = useI18n()
const auth = useAuthStore()
const statuses = ['pending', 'granted', 'rejected', 'all'] as const
const filterStatus = ref<TrialStatus | 'all'>('pending')
const receipts = ref(false)
const policyOpen = ref(false)
const search = ref('')
const query = ref('')
const from = ref('')
const to = ref('')
const page = ref(1)
const pageSize = ref(20)
const items = ref<TrialApplication[]>([])
const total = ref(0)
const pendingCount = ref(0)
const loading = ref(false)
const listError = ref('')
const forbidden = ref(false)
const detailId = ref<number | null>(null)
const selected = ref<TrialApplication | null>(null)
const detailLoading = ref(false)
const detailError = ref('')
const decision = ref<'approve' | 'reject' | null>(null)
const reason = ref('')
const reviewing = ref(false)
const reviewError = ref(false)
const invalidDates = computed(() => !!from.value && !!to.value && to.value < from.value)
const activeFilters = computed(() =>
  Number(!receipts.value && filterStatus.value !== 'pending') + Number(!!from.value) + Number(!!to.value)
)
const panel = ref<HTMLElement>()
const step = ref<HTMLElement>()
const { width } = useElementSize(panel)
const desktop = useMediaQuery('(min-width: 1024px)')
const filtersOpen = ref(desktop.value)
watch(desktop, value => { filtersOpen.value = value })
watch(decision, () => step.value?.focus(), { flush: 'post' })
const modes = computed(() => ([
  { value: 'reviews', label: t('onsiteSupport.admin.reviews') },
  { value: 'receipts', label: t('onsiteSupport.admin.receipts') },
] as const))
const statusOptions = computed(() => statuses.map(value => ({ value, label: t('onsiteSupport.status.' + value) })))
const tones: Record<TrialStatus, Tone> = { pending: 'warning', granted: 'success', rejected: 'danger' }
const dateLabel = computed(() => t(receipts.value ? 'onsiteSupport.grantedAt' : 'onsiteSupport.createdAt'))
const dialogTitle = computed(() => t(!decision.value ? 'onsiteSupport.admin.detail'
  : decision.value === 'approve' ? 'onsiteSupport.admin.approveTitle' : 'onsiteSupport.admin.rejectTitle'))
function recordDate(row: TrialApplication) {
  const date = receipts.value ? row.granted_at : row.created_at
  return date ? formatDateTime(date) : '–'
}
function risks(row: TrialApplication) {
  return row.risk_reasons?.map(riskLabel).join(' · ') || '–'
}
const canReview = computed(() =>
  !!decision.value &&
  selected.value?.status === 'pending' &&
  !reviewing.value &&
  !forbidden.value
)
const identity = () => `${auth.user?.id}:${auth.user?.role}:${auth.token ?? ''}`
const actor = identity()
let disposed = false
let listController: AbortController | undefined
let detailController: AbortController | undefined
let reviewController: AbortController | undefined
let searchTimer: ReturnType<typeof setTimeout> | undefined

function current(controller: AbortController) {
  return !disposed && !controller.signal.aborted && actor === identity() && !forbidden.value
}

function accessDenied(error: unknown) {
  const failure = error as { status?: number; response?: { status?: number } }
  const status = failure?.status ?? failure?.response?.status
  if (status !== 401 && status !== 403) {
    return false
  }

  forbidden.value = true
  cancelRequests()
  items.value = []
  selected.value = null
  detailId.value = null
  decision.value = null
  pendingCount.value = 0
  listError.value = 'onsiteSupport.errors.forbidden'
  emit('pending-count', 0)
  emit('access-denied')
  return true
}

async function loadList() {
  listController?.abort()
  if (disposed || forbidden.value || invalidDates.value) {
    loading.value = false
    return
  }

  const controller = new AbortController()
  listController = controller
  loading.value = true
  listError.value = ''
  // Match the API's UTC+8 date boundaries, including after a manual refresh across midnight.
  const hasCustomDateRange = !!from.value || !!to.value
  const today = receipts.value && !query.value && !hasCustomDateRange
    ? new Intl.DateTimeFormat('en-CA', { timeZone: 'Asia/Shanghai', year: 'numeric', month: '2-digit', day: '2-digit' }).format(new Date())
    : undefined
  try {
    const data = await listTrials({
      status: receipts.value ? 'granted' : filterStatus.value,
      receipts: receipts.value || undefined,
      q: query.value || undefined,
      from: from.value || today,
      to: to.value || today,
      page: page.value,
      page_size: pageSize.value,
    }, controller.signal)
    if (!current(controller)) {
      return
    }

    items.value = data.items
    total.value = data.total
    pendingCount.value = data.pending_count
    emit('pending-count', data.pending_count)
    const lastPage = Math.max(1, Math.ceil(data.total / pageSize.value))
    if (page.value > lastPage) {
      page.value = lastPage
    }
  } catch (error) {
    if (current(controller) && !accessDenied(error)) {
      listError.value = 'onsiteSupport.errors.list'
    }
  } finally {
    if (current(controller)) {
      loading.value = false
    }
  }
}

function applySearch() {
  clearTimeout(searchTimer)
  query.value = search.value.trim()
}

watch(search, () => {
  clearTimeout(searchTimer)
  searchTimer = setTimeout(applySearch, 300)
})

watch([receipts, filterStatus, query, from, to, pageSize], () => {
  items.value = []
  total.value = 0
  if (page.value !== 1) {
    page.value = 1
  } else {
    void loadList()
  }
})

watch(page, () => {
  void loadList()
})

function switchList(mode: 'reviews' | 'receipts') {
  receipts.value = mode === 'receipts'
  if (!receipts.value) filterStatus.value = 'pending'
}

async function refreshDetail() {
  detailController?.abort()
  if (detailId.value === null || forbidden.value) {
    return
  }

  const controller = new AbortController()
  detailController = controller
  detailLoading.value = true
  detailError.value = ''
  try {
    const data = await getTrial(detailId.value, controller.signal)
    if (current(controller)) {
      selected.value = data
    }
  } catch (error) {
    if (current(controller) && !accessDenied(error)) {
      detailError.value = 'onsiteSupport.errors.detail'
    }
  } finally {
    if (current(controller)) {
      detailLoading.value = false
    }
  }
}

function openDetail(id: number) {
  detailId.value = id
  selected.value = null
  void refreshDetail()
}

function closeDetail() {
  detailController?.abort()
  detailId.value = null
  selected.value = null
  detailError.value = ''
}

function startReview(value: 'approve' | 'reject') {
  if (selected.value?.status !== 'pending') {
    return
  }

  decision.value = value
  reason.value = ''
  reviewError.value = false
}

function cancelReview() {
  if (!reviewing.value) {
    decision.value = null
    reviewError.value = false
  }
}

async function submitReview() {
  if (!canReview.value || !selected.value || !decision.value) {
    return
  }

  const id = selected.value.id
  const body = { decision: decision.value, reason: reason.value.trim() }
  const controller = new AbortController()
  reviewController = controller
  reviewing.value = true
  reviewError.value = false
  try {
    const data = await reviewTrial(id, body, controller.signal)
    if (!current(controller)) {
      return
    }

    selected.value = data
    decision.value = null
    void loadList()
  } catch (error) {
    if (!current(controller) || accessDenied(error)) {
      return
    }

    reviewError.value = true
    // Reconcile a response lost after a completed review before allowing another attempt.
    await refreshDetail()
    if (current(controller) && selected.value?.status !== 'pending') {
      decision.value = null
      void loadList()
    }
  } finally {
    if (current(controller)) {
      reviewing.value = false
    }
  }
}

const riskCodes = new Set([
  'registration_ip_24h', 'registration_burst', 'usage_ip_association', 'usage_ip_shared',
  'browser',
  'ip',
  'invitation',
  'confirmed_identity',
  'numeric_qq_required',
  'checkin_review',
  'browser_missing',
  'association_browser',
  'association_ip',
  'association_invitation',
  'association_browser_ip',
  'association_browser_invitation',
  'association_ip_invitation',
  'association_browser_ip_invitation',
])

function riskLabel(value: string) {
  return t(`onsiteSupport.risk.${riskCodes.has(value) ? value : 'other'}`)
}

function peerStatus(value: string) {
  return t(
    `onsiteSupport.status.${statuses.includes(value as TrialStatus) && value !== 'all' ? value : 'none'}`
  )
}

function cancelRequests() {
  clearTimeout(searchTimer)
  listController?.abort()
  detailController?.abort()
  reviewController?.abort()
}

watch(identity, () => {
  disposed = true
  policyOpen.value = false
  cancelRequests()
  selected.value = null
  items.value = []
  detailId.value = null
  decision.value = null
  emit('access-denied')
})

onBeforeUnmount(() => {
  disposed = true
  cancelRequests()
})

void loadList()
</script>

<style scoped>
.trial-management, .trial-detail, .trial-records, .trial-facts { display: grid; grid-template-columns: minmax(0, 1fr); min-width: 0; gap: var(--p-space-16); }
.trial-management { container-type: inline-size; color: var(--p-color-text); font: var(--p-type-body); font-variant-numeric: tabular-nums; overflow-wrap: anywhere; }
.trial-heading, .trial-line { display: flex; flex-wrap: wrap; gap: var(--p-space-8); align-items: center; justify-content: space-between; }
.trial-muted, .trial-facts dt, .trial-management small { color: var(--p-color-text-secondary); font: var(--p-type-caption); }
.trial-management small { display: block; }
.trial-management :deep(.p-filters) { max-width: 46rem; }
.trial-management :deep(.p-table) { font: var(--p-type-label); }
.trial-account { width: 26%; }
.trial-risk { width: 29%; }
.trial-records { grid-template-columns: repeat(auto-fit, minmax(min(100%, 20rem), 1fr)); gap: var(--p-space-12); }
.trial-records :deep(.p-record) { align-content: start; background: var(--p-color-surface); }
.trial-records :deep(.p-record-summary) { grid-template-columns: minmax(0, 1fr); gap: var(--p-space-8); font: var(--p-type-label); }
.trial-detail { --workspace-muted: var(--p-color-text-secondary); }
.trial-facts { grid-template-columns: repeat(auto-fit, minmax(min(100%, 12rem), 1fr)); }
.trial-detail-section, .trial-peers li + li { border-top: 1px solid var(--p-color-border-subtle); padding-top: var(--p-space-12); }
.trial-detail-section h3 { margin-bottom: var(--p-space-8); font: var(--p-type-label); }
@container (max-width: 440px) {
  .trial-heading > * { flex: 1 0 100%; }
  .trial-management :deep(.p-segment span) { text-align: center; }
}
</style>
