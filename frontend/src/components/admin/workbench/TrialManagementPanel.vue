<template>
  <div class="trial-management min-w-0 space-y-4">
    <div class="flex flex-wrap items-center justify-between gap-2">
      <div class="trial-tabs" role="group" :aria-label="t('onsiteSupport.admin.title')">
        <button type="button" :aria-pressed="!receipts" @click="showReviews">{{ t('onsiteSupport.admin.reviews') }}</button>
        <button type="button" data-test="trial-recipients" :aria-pressed="receipts" @click="receipts = true">{{ t('onsiteSupport.admin.receipts') }}</button>
      </div>
      <button v-if="!receipts && !forbidden && auth.user?.role === 'admin'" type="button" class="btn btn-secondary"
        @click="policyOpen = true">{{ t('onsiteSupport.policy.title') }}</button>
    </div>
    <AdminListToolbar :active-filters="activeFilters">
      <template #search>
        <form class="relative" @submit.prevent="applySearch">
          <Icon
            name="search"
            size="sm"
            class="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-gray-400"
          />
          <input
            v-model="search"
            data-test="trial-search"
            type="search"
            class="input min-h-11 pl-9 text-sm"
            :placeholder="t('onsiteSupport.admin.search')"
            :aria-label="t('onsiteSupport.admin.search')"
          />
        </form>
      </template>
      <template #actions>
        <span class="trial-muted text-xs" aria-live="polite">
          {{ t('onsiteSupport.admin.pendingCount', { count: pendingCount }) }}
        </span>
        <button
          type="button"
          class="btn btn-secondary trial-icon"
          :disabled="loading || forbidden"
          :title="t('onsiteSupport.refresh')"
          :aria-label="t('onsiteSupport.refresh')"
          @click="loadList"
        >
          <Icon name="refresh" size="sm" />
        </button>
      </template>
      <template #filters>
        <label v-if="!receipts" class="trial-filter">
          {{ t('onsiteSupport.admin.status') }}
          <select
            v-model="filterStatus"
            data-test="trial-status-filter"
            class="input min-h-11"
          >
            <option v-for="value in statuses" :key="value" :value="value">
              {{ t(`onsiteSupport.status.${value}`) }}
            </option>
          </select>
        </label>
        <label class="trial-filter">
          {{ t('onsiteSupport.admin.from') }}
          <input
            v-model="from"
            data-test="trial-from"
            type="date"
            class="input min-h-11"
          />
        </label>
        <label class="trial-filter">
          {{ t('onsiteSupport.admin.to') }}
          <input
            v-model="to"
            data-test="trial-to"
            type="date"
            class="input min-h-11"
          />
        </label>
      </template>
    </AdminListToolbar>
    <p v-if="invalidDates" role="alert" class="trial-error">
      {{ t('onsiteSupport.errors.dateRange') }}
    </p>
    <p v-if="listError" role="alert" class="trial-error">
      {{ t(listError) }}
      <button
        v-if="!forbidden"
        type="button"
        class="min-h-11 px-2 underline"
        @click="loadList"
      >
        {{ t('onsiteSupport.retry') }}
      </button>
    </p>
    <DataTable
      :columns="columns"
      :data="items"
      :loading="loading"
      row-key="id"
      :mobile-layout="{ title: 'account', status: 'status', summary: ['amount', receipts ? 'granted_at' : 'created_at', ...(receipts ? [] : ['risk'])] }"
    >
      <template #cell-account="{ row }">
        <div class="min-w-0">
          <p class="break-all text-sm">{{ row.email }}</p>
          <p class="trial-muted text-xs">ID {{ row.user_id }}</p>
        </div>
      </template>
      <template #cell-status="{ row }">
        <span class="trial-state" :class="`trial-state-${row.status}`">
          {{ t(`onsiteSupport.status.${row.status}`) }}
        </span>
        <span v-if="row.legacy" class="trial-muted block text-xs">
          {{ t('onsiteSupport.legacy') }}
        </span>
      </template>
      <template #cell-amount="{ row }">
        <span class="tabular-nums">${{ row.amount.toFixed(2) }}</span>
      </template>
      <template #cell-created_at="{ row }">
        {{ formatDateTime(row.created_at) }}
      </template>
      <template #cell-granted_at="{ row }">{{ row.granted_at ? formatDateTime(row.granted_at) : '–' }}</template>
      <template #cell-risk="{ row }">{{ row.risk_reasons?.length ? row.risk_reasons.map(riskLabel).join(' · ') : '–' }}</template>
      <template #cell-actions="{ row }">
        <button
          :data-test="`trial-detail-${row.id}`"
          type="button"
          class="btn btn-secondary trial-icon"
          :disabled="forbidden"
          :title="t('onsiteSupport.admin.detail')"
          :aria-label="`${t('onsiteSupport.admin.detail')} ${row.email}`"
          @click="openDetail(row.id)"
        >
          <Icon name="eye" size="sm" />
        </button>
      </template>
      <template #empty>
        <p class="trial-muted py-8 text-center text-sm">
          {{ t(receipts ? 'onsiteSupport.admin.noReceipts' : 'onsiteSupport.admin.noResults') }}
        </p>
      </template>
    </DataTable>
    <Pagination
      :total="total"
      :page="page"
      :page-size="pageSize"
      variant="compact"
      @update:page="page = $event"
      @update:page-size="changePageSize"
    />

    <BaseDialog
      :show="detailId !== null && !decision"
      :title="t('onsiteSupport.admin.detail')"
      width="wide"
      appearance="neutral"
      @close="closeDetail"
    >
      <p v-if="detailLoading" role="status" class="trial-muted text-sm">
        {{ t('onsiteSupport.loading') }}
      </p>
      <p v-if="detailError" role="alert" class="trial-error">
        {{ t(detailError) }}
        <button
          type="button"
          class="min-h-11 px-2 underline"
          :disabled="detailLoading || forbidden"
          @click="refreshDetail"
        >
          {{ t('onsiteSupport.retry') }}
        </button>
      </p>
      <div v-if="selected" class="trial-detail">
        <div class="flex min-w-0 flex-wrap items-center justify-between gap-3">
          <div class="min-w-0">
            <p class="break-all font-medium">{{ selected.email }}</p>
            <p class="trial-muted text-xs">ID {{ selected.user_id }}</p>
          </div>
          <span class="trial-state" :class="`trial-state-${selected.status}`">
            {{ t(`onsiteSupport.status.${selected.status}`) }}
          </span>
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
            class="divide-y divide-gray-200/50 dark:divide-gray-700/50"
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
        <button type="button" class="btn btn-secondary min-h-11" @click="closeDetail">
          {{ t('onsiteSupport.close') }}
        </button>
        <template v-if="selected?.status === 'pending'">
          <button
            data-test="trial-reject"
            type="button"
            class="btn btn-secondary min-h-11"
            :disabled="detailLoading || forbidden"
            @click="startReview('reject')"
          >
            {{ t('onsiteSupport.admin.reject') }}
          </button>
          <button
            data-test="trial-approve"
            type="button"
            class="btn btn-primary min-h-11"
            :disabled="detailLoading || forbidden"
            @click="startReview('approve')"
          >
            {{ t('onsiteSupport.admin.approve') }}
          </button>
        </template>
      </template>
    </BaseDialog>
    <TrialPolicyDialog v-if="policyOpen && !forbidden && auth.user?.role === 'admin'"
      @close="policyOpen = false" @applied="loadList" />
    <BaseDialog
      :show="decision !== null"
      :title="t(decision === 'approve' ? 'onsiteSupport.admin.approveTitle' : 'onsiteSupport.admin.rejectTitle')"
      width="normal"
      appearance="neutral"
      :close-on-escape="!reviewing"
      :show-close-button="!reviewing"
      @close="cancelReview"
    >
      <p v-if="selected && decision === 'approve'" class="break-words text-sm">
        {{ t('onsiteSupport.admin.approveMessage', {
          email: selected.email,
          id: selected.user_id,
          amount: selected.amount.toFixed(2),
        }) }}
      </p>
      <label class="trial-filter">
        {{ t('onsiteSupport.admin.optionalReason') }}
        <textarea
          v-model="reason"
          data-test="trial-review-reason"
          class="input min-h-24 resize-y"
          rows="3"
          maxlength="500"
          :placeholder="t(decision === 'approve' ? 'onsiteSupport.admin.defaultApproval' : 'onsiteSupport.admin.defaultRejection')"
          :disabled="reviewing"
        />
      </label>
      <p v-if="reviewError" role="alert" class="trial-error">
        {{ t('onsiteSupport.errors.review') }}
      </p>
      <template #footer>
        <button
          type="button"
          class="btn btn-secondary min-h-11"
          :disabled="reviewing"
          @click="cancelReview"
        >
          {{ t('common.cancel') }}
        </button>
        <button
          data-test="trial-review-confirm"
          type="button"
          class="btn btn-primary min-h-11"
          :disabled="!canReview"
          @click="submitReview"
        >
          {{ t(reviewing ? 'onsiteSupport.admin.submitting' : 'onsiteSupport.admin.confirm') }}
        </button>
      </template>
    </BaseDialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAuthStore } from '@/stores/auth'
import { listTrials, getTrial, reviewTrial } from '@/api/admin/trials'
import type { TrialApplication, TrialStatus } from '@/api/support'
import AdminListToolbar from '@/components/admin/AdminListToolbar.vue'
import RiskEvidenceDetails from '@/components/admin/RiskEvidenceDetails.vue'
import DataTable from '@/components/common/DataTable.vue'
import Pagination from '@/components/common/Pagination.vue'
import BaseDialog from '@/components/common/BaseDialog.vue'
import Icon from '@/components/icons/Icon.vue'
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
const columns = computed(() => [
  { key: 'account', label: t('onsiteSupport.admin.account') },
  { key: 'status', label: t('onsiteSupport.admin.status') },
  { key: 'amount', label: t('onsiteSupport.amount') },
  ...(receipts.value ? [{ key: 'granted_at', label: t('onsiteSupport.grantedAt') }] : [
    { key: 'risk', label: t('onsiteSupport.admin.risk') },
    { key: 'created_at', label: t('onsiteSupport.createdAt') },
  ]),
  { key: 'actions', label: t('onsiteSupport.admin.detail') },
])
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
let pollTimer: ReturnType<typeof setTimeout> | undefined
let searchTimer: ReturnType<typeof setTimeout> | undefined

function current(controller: AbortController) {
  return !disposed && !controller.signal.aborted && actor === identity() && !forbidden.value
}

function stopPolling() {
  clearTimeout(pollTimer)
  pollTimer = undefined
}

function schedulePoll() {
  stopPolling()
  if (
    !disposed &&
    !forbidden.value &&
    document.visibilityState !== 'hidden' &&
    !reviewing.value &&
    !invalidDates.value
  ) {
    pollTimer = setTimeout(() => {
      void loadList()
    }, 15000)
  }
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
  stopPolling()
  listController?.abort()
  if (disposed || forbidden.value || invalidDates.value) {
    loading.value = false
    return
  }

  const controller = new AbortController()
  listController = controller
  loading.value = true
  listError.value = ''
  try {
    const data = await listTrials({
      status: receipts.value ? 'granted' : filterStatus.value,
      receipts: receipts.value || undefined,
      q: query.value || undefined,
      from: from.value || undefined,
      to: to.value || undefined,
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
      schedulePoll()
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

function changePageSize(value: number) {
  pageSize.value = value
}

function showReviews() {
  receipts.value = false
  filterStatus.value = 'pending'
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
  stopPolling()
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
      schedulePoll()
    }
  }
}

const riskCodes = new Set([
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

function visibilityChanged() {
  stopPolling()
  if (document.visibilityState !== 'hidden' && !reviewing.value) {
    void loadList()
  }
}

function cancelRequests() {
  stopPolling()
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

onMounted(() => document.addEventListener('visibilitychange', visibilityChanged))

onBeforeUnmount(() => {
  disposed = true
  cancelRequests()
  document.removeEventListener('visibilitychange', visibilityChanged)
})

void loadList()
</script>

<style scoped>
.trial-management, .trial-detail { color: var(--workspace-ink); }
.trial-tabs { display: inline-flex; border-bottom: 1px solid var(--workspace-divider); }
.trial-tabs button { min-height: 2.75rem; padding: 0 .75rem; border-bottom: 2px solid transparent; color: var(--workspace-muted); font-size: .875rem; }
.trial-tabs button[aria-pressed=true] { border-color: currentColor; color: var(--workspace-ink); font-weight: 600; }
.trial-muted { color: var(--workspace-muted); }
.trial-icon { width: 2.75rem; min-width: 2.75rem; height: 2.75rem; padding: 0; }
.trial-filter { display: grid; min-width: 0; gap: 0.375rem; font-size: 0.75rem; color: var(--workspace-muted); }
.trial-filter .input { min-width: 0; width: 100%; font-size: 0.8125rem; color: var(--workspace-ink); }
.trial-error { color: #b91c1c; font-size: 0.8125rem; overflow-wrap: anywhere; }
.trial-state { font-size: 0.75rem; font-weight: 600; }
.trial-state-pending { color: #a16207; }
.trial-state-granted { color: #15803d; }
.trial-state-rejected { color: #b91c1c; }
.dark .trial-error, .dark .trial-state-rejected { color: #fca5a5; }
.dark .trial-state-pending { color: #fcd34d; }
.dark .trial-state-granted { color: #86efac; }
.trial-detail { display: grid; gap: 1rem; font-size: 0.8125rem; }
.trial-facts { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 1rem; }
.trial-facts dt { margin-bottom: 0.25rem; font-size: 0.75rem; color: var(--workspace-muted); }
.trial-facts dd { overflow-wrap: anywhere; }
.trial-detail-section { border-top: 1px solid var(--workspace-divider); padding-top: 0.875rem; }
.trial-detail-section h3 { margin-bottom: 0.625rem; font-weight: 600; }
@media (max-width: 479px) { .trial-facts { grid-template-columns: minmax(0, 1fr); } }
</style>
