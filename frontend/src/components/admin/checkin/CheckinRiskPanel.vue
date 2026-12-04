<template>
  <section class="admin-surface checkins-table-card rounded-2xl">
    <h3 class="admin-panel-header">
      <button type="button" data-test="risk-open" :aria-expanded="open" class="flex w-full items-center gap-2 text-left text-base font-semibold" @click="toggle">
        <Icon name="shield" size="sm" />{{ tr('title') }}
        <Icon :name="open ? 'chevronUp' : 'chevronDown'" size="sm" class="ml-auto" />
      </button>
    </h3>
    <div v-if="open" class="space-y-4 p-4 sm:p-5">
      <div class="flex flex-wrap gap-2" role="group" :aria-label="tr('title')">
        <button v-for="item in tabs" :key="item" type="button" :data-test="'risk-' + item"
                :aria-pressed="tab === item" class="btn btn-sm" :class="tab === item ? 'btn-primary' : 'btn-secondary'"
                @click="selectTab(item)">{{ tr(item) }}</button>
      </div>
      <CheckinRiskSettings v-if="tab === 'settings'" />
      <template v-else>
        <form class="flex flex-wrap items-end gap-3" @submit.prevent="applyFilters">
          <label class="min-w-40 flex-1">
            <span class="input-label">{{ tr('email') }}</span>
            <Select
              :key="tab"
              data-test="risk-user-search"
              :model-value="draft.search"
              :options="userOptions(draft.search)"
              remote clearable creatable
              :creatable-prefix="t('admin.users.fuzzySearch')"
              :placeholder="t('admin.usage.searchUserPlaceholder')"
              :search-placeholder="t('admin.usage.searchUserPlaceholder')"
              :loading="usersLoading"
              :aria-label="tr('email')"
              @update:model-value="updateUserFilter"
              @search="searchRiskUsers"
            />
          </label>
          <label v-if="tab === 'reviews' || tab === 'associations'" class="min-w-32">
            <span class="input-label">{{ tr('status') }}</span>
            <Select v-model="draft.status" :options="statusOptions" :aria-label="tr('status')" :searchable="false" />
          </label>
          <label v-if="tab === 'reviews'">
            <span class="input-label">{{ tr('checkin_date') }}</span>
            <input v-model="draft.date" class="input" type="date" />
          </label>
          <template v-if="tab === 'associations'">
            <label class="flex min-h-11 cursor-pointer items-center gap-2 text-sm">
              <input v-model="draft.high_risk" data-test="risk-high-only" type="checkbox" class="h-4 w-4 shrink-0 rounded border-gray-300 text-primary-600 focus:ring-primary-500 dark:border-dark-500 dark:bg-dark-800" />
              <span>{{ tr('highRiskOnly') }}</span>
            </label>
            <label class="min-w-40">
              <span class="input-label">{{ tr('scope') }}</span>
              <Select v-model="draft.scope" data-test="risk-scope" :options="scopeOptions" :aria-label="tr('scope')" :searchable="false" />
            </label>
            <label class="min-w-40">
              <span class="input-label">{{ tr('signal') }}</span>
              <Select v-model="draft.reason" :options="reasonOptions" :aria-label="tr('signal')" :searchable="false" />
            </label>
            <label>
              <span class="input-label">{{ tr('start') }}</span>
              <input v-model="draft.start_date" class="input" type="date" :max="draft.end_date || undefined" />
            </label>
            <label>
              <span class="input-label">{{ tr('end') }}</span>
              <input v-model="draft.end_date" class="input" type="date" :min="draft.start_date || undefined" />
            </label>
          </template>
          <button type="submit" class="btn btn-secondary">{{ t('common.search') }}</button>
          <button v-if="tab === 'whitelist'" type="button" class="btn btn-primary" @click="editWhitelist(true)">{{ tr('addWhitelist') }}</button>
          <button v-if="tab === 'identityGroups'" type="button" data-test="add-identity" class="btn btn-primary" @click="editIdentity()">{{ tr('addIdentity') }}</button>
        </form>
        <div v-if="tab === 'associations'" class="space-y-1 text-xs text-gray-500 dark:text-gray-400">
          <p>{{ tr(filters.scope === 'all' ? 'allHint' : 'relevantHint') }}</p>
          <p v-if="!loading && !loadError">{{ tr('pairCount', { count: total }) }}</p>
          <div v-if="filters.focus_email" class="flex flex-wrap items-center gap-2">
            <span class="min-w-0 max-w-full break-all">{{ tr('focusEmail', { email: filters.focus_email }) }}</span>
            <button type="button" data-test="risk-clear-focus" class="text-primary-600 hover:underline dark:text-primary-400" @click="focusEmail('')">{{ tr('clearFocus') }}</button>
          </div>
        </div>
        <p v-if="tab === 'identityGroups'" class="text-xs text-gray-500 dark:text-gray-400">{{ tr('identityGroupsHint') }}</p>
        <p v-if="tab === 'whitelist'" class="text-xs text-gray-500 dark:text-gray-400">{{ tr('independentHint') }}</p>
        <div v-if="loadError" role="alert" class="text-sm text-red-600 dark:text-red-400">{{ loadError }}</div>
        <DataTable v-else :columns="columns" :data="items" :loading="loading" :row-key="rowKey"
                   :mobile-layout="{ title: tab === 'associations' ? 'account_pair' : tab === 'reviews' ? 'user_email' : 'email', subtitle: tab === 'reviews' ? 'owner_email' : undefined, status: 'status', summary: ['signals', 'trigger_reason', 'checkin_date', 'group_id', 'reason'] }">
          <template #cell-account_pair="{ row }">
            <div class="flex flex-col items-start gap-1">
              <button v-for="email in [row.user_email, row.related_email]" :key="email" type="button" data-test="risk-focus-email"
                      class="max-w-full break-all text-left text-primary-600 hover:underline dark:text-primary-400" :title="tr('focusEmail', { email })" @click="focusEmail(email)">{{ email }}</button>
            </div>
          </template>
          <template #cell-status="{ value }">{{ tr('statuses.' + value) }}</template>
          <template #cell-trigger_reason="{ row }">
            <RiskEvidenceDetails
              :evidence="row.risk_evidence"
              :fallback-rules="[{ code: row.trigger_reason || 'browser', related_email: row.owner_email, items: [] }]"
              compact
            />
          </template>
          <template #cell-created_at="{ value }">{{ formatDateTime(value) || value }}</template>
          <template #cell-signals="{ row }">
            <strong v-if="row.high_risk" class="block text-amber-700 dark:text-amber-300">{{ tr('highRisk') }}</strong>
            <span v-if="row.indicator_count !== undefined" class="block">{{ tr('indicatorCount', { count: row.indicator_count }) }}</span>
            <span>{{ signalNames(row.reasons) }}</span>
            <details v-if="row.shared_ips?.length" class="mt-1 text-xs">
              <summary class="cursor-pointer">{{ tr('sharedIPs') }} · {{ row.shared_ips.length }}</summary>
              <div v-for="ip in row.shared_ips" :key="ip" class="break-all">{{ ip }}</div>
            </details>
            <details v-if="row.evidence?.length" class="mt-1 text-xs">
              <summary class="cursor-pointer">{{ tr('evidence') }}</summary>
              <dl class="space-y-1 pt-1">
                <div v-for="entry in row.evidence" :key="entry.reason">
                  <dt>{{ tr('signals.' + entry.reason) }}</dt>
                  <dd>{{ formatDateTime(entry.first_seen_at) }} – {{ formatDateTime(entry.last_seen_at) }}</dd>
                </div>
                <div v-if="row.user_agent || row.related_user_agent">
                  <dt>{{ tr('userAgent') }}</dt>
                  <dd v-if="row.user_agent" class="break-words">{{ row.user_email }} · {{ row.user_agent }}</dd>
                  <dd v-if="row.related_user_agent" class="break-words">{{ row.related_email }} · {{ row.related_user_agent }}</dd>
                </div>
              </dl>
            </details>
          </template>
          <template #cell-inviter_email="{ value }">{{ value || '—' }}</template>
          <template #cell-activity="{ row }">
            <div>{{ tr('accountReward', { email: row.user_email, count: row.checkin_count, amount: formatUsd(row.reward_amount) }) }}</div>
            <div>{{ tr('accountReward', { email: row.related_email, count: row.related_checkin_count, amount: formatUsd(row.related_reward_amount) }) }}</div>
          </template>
          <template #cell-first_seen_at="{ value }">{{ formatDateTime(value) || value }}</template>
          <template #cell-last_seen_at="{ value }">{{ formatDateTime(value) || value }}</template>
          <template #cell-actions="{ row }">
            <div v-if="tab === 'reviews'" class="flex flex-wrap items-center gap-2">
              <template v-if="row.status === 'pending'">
                <button v-if="canApprove(row)" type="button" class="btn btn-sm btn-secondary" data-test="approve-review" @click="editReview(row, 'approve')">{{ tr('approve') }}</button>
                <button type="button" class="btn btn-sm btn-secondary" data-test="reject-review" @click="editReview(row, 'reject')">{{ tr('reject') }}</button>
              </template>
              <button v-if="(row.status === 'rejected' || (row.status === 'observed' && row.has_reward_snapshot)) && canApprove(row)" type="button" class="btn btn-sm btn-secondary" data-test="appeal-review" @click="editReview(row, 'appeal')">{{ tr('appeal') }}</button>
              <button type="button" class="btn btn-sm btn-secondary" data-test="confirm-independent" @click="editIndependent(row.user_email)">{{ tr('confirmIndependent') }}</button>
              <span v-if="['pending', 'rejected'].includes(row.status) && !canApprove(row)" class="w-full text-xs text-gray-500 dark:text-gray-400">{{ tr('legacyExpiredHint') }}</span>
            </div>
            <div v-else-if="tab === 'associations'" class="flex flex-wrap gap-2">
              <button type="button" class="btn btn-sm btn-secondary" data-test="confirm-identity" @click="editIdentity(row.user_email, row.related_email)">{{ tr('addIdentity') }}</button>
              <button type="button" class="btn btn-sm btn-secondary" data-test="confirm-independent" @click="editIndependent(row.user_email, row.related_email)">{{ tr('confirmIndependent') }}</button>
            </div>
            <button v-else-if="tab === 'identityGroups'" type="button" class="btn btn-sm btn-secondary" data-test="remove-identity" @click="removeIdentity(row.email)">{{ tr('removeIdentity') }}</button>
            <button v-else-if="tab === 'whitelist'" type="button" class="btn btn-sm btn-secondary" @click="editWhitelist(false, row.email)">{{ tr('removeWhitelist') }}</button>
          </template>
        </DataTable>
        <Pagination v-if="total && !loadError" :page="page" :page-size="pageSize" :page-size-options="[10, 20, 50, 100]" :total="total" @update:page="changePage" @update:page-size="changePageSize" />
      </template>
    </div>
    <BaseDialog :show="!!action" :title="action ? tr(action.label) : ''" width="narrow" @close="closeAction">
      <form v-if="action" data-test="risk-action-form" class="space-y-4" @submit.prevent="submitAction">
        <p v-if="'review' in action && action.label !== 'reject'" class="text-sm text-gray-600 dark:text-gray-300" data-test="approval-hint">
          {{ tr(action.review.has_reward_snapshot ? 'approvalRewardHint' : 'approvalRetryHint', { date: action.review.checkin_date }) }}
        </p>
        <p v-if="action.label === 'addIdentity'" class="text-sm text-gray-600 dark:text-gray-300">{{ tr('identityGroupsHint') }}</p>
        <p v-if="action.label === 'confirmIndependent' || action.label === 'addWhitelist'" class="text-sm text-gray-600 dark:text-gray-300">{{ tr('independentHint') }}</p>
        <label v-if="action.label === 'confirmIndependent' && action.emails.length > 1" class="block">
          <span class="input-label">{{ tr('independentAccount') }}</span>
          <Select v-model="action.email" :options="action.emails.map(email => ({ value: email, label: email }))" :aria-label="tr('independentAccount')" :searchable="false" :disabled="saving" />
        </label>
        <label v-else class="block">
          <span class="input-label">{{ tr('email') }}</span>
          <Select v-if="action.label === 'addWhitelist'" :model-value="action.email" :options="userOptions(action.email)" @update:model-value="action.email = String($event ?? '')" remote clearable :loading="usersLoading" :disabled="saving" :aria-label="tr('email')" @search="searchRiskUsers" />
          <input v-else v-model.trim="action.email" required type="email" :readonly="action.label !== 'addIdentity'" :disabled="saving" class="input" />
        </label>
        <label v-if="action.label === 'addIdentity'" class="block">
          <span class="input-label">{{ tr('relatedEmail') }}</span>
          <input v-model.trim="action.related_email" required type="email" :disabled="saving" class="input" />
        </label>
        <label class="block">
          <span class="input-label">{{ tr(reasonRequired ? 'reason' : 'reasonOptional') }}</span>
          <textarea v-model.trim="reason" data-test="risk-action-reason" :required="reasonRequired" maxlength="250" rows="3" :disabled="saving" class="input" />
        </label>
        <div class="flex justify-end gap-2">
          <button type="button" class="btn btn-secondary" :disabled="saving" @click="closeAction">{{ t('common.cancel') }}</button>
          <button data-test="confirm-risk-action" type="submit" class="btn btn-primary" :disabled="saving || !actionValid">{{ tr(action.label) }}</button>
        </div>
      </form>
    </BaseDialog>
  </section>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { checkinRisk, riskReasons, type RiskAssociation, type RiskReview, type RiskWhitelistEntry, type RiskIdentityGroupEntry, type ReviewStatus, type RiskReason } from '@/api/admin/checkinRisk'
import { searchUsers, type SimpleUser } from '@/api/admin/usage'
import { useAppStore } from '@/stores/app'
import { extractApiErrorMessage } from '@/utils/apiError'
import { beijingToday, formatDateTime } from '@/utils/format'
import BaseDialog from '@/components/common/BaseDialog.vue'
import DataTable from '@/components/common/DataTable.vue'
import Pagination from '@/components/common/Pagination.vue'
import Select from '@/components/common/Select.vue'
import Icon from '@/components/icons/Icon.vue'
import CheckinRiskSettings from './CheckinRiskSettings.vue'
import RiskEvidenceDetails from '@/components/admin/RiskEvidenceDetails.vue'

const { t } = useI18n()
const tr = (key: string, params = {}) => t('admin.checkinRisk.' + key, params)
const app = useAppStore()
const tabs = ['reviews', 'associations', 'identityGroups', 'whitelist', 'settings'] as const
type Tab = typeof tabs[number]
type Row = RiskAssociation | RiskReview | RiskWhitelistEntry | RiskIdentityGroupEntry
const reviewStatuses: ReviewStatus[] = ['pending', 'observed', 'approved', 'rejected']
const availableStatuses = computed(() => tab.value === 'associations' ? ['none', ...reviewStatuses] : reviewStatuses)
const statusOptions = computed(() => [
  { value: '', label: tr('all') },
  ...availableStatuses.value.map(value => ({ value, label: tr('statuses.' + value) })),
])
const scopeOptions = computed(() => [
  { value: 'relevant', label: tr('scopeRelevant') },
  { value: 'all', label: tr('scopeAll') },
])
const reasonOptions = computed(() => [
  { value: '', label: tr('all') },
  ...riskReasons.map(value => ({ value, label: tr('signals.' + value) })),
])
const tab = ref<Tab>('reviews')
const open = ref(true)
const items = ref<Row[]>([])
const page = ref(1)
const pageSize = ref(20)
const total = ref(0)
const emptyFilters = () => ({ search: '', status: (tab.value === 'reviews' ? 'pending' : '') as ReviewStatus | 'none' | '', date: '', reason: '' as RiskReason | '', start_date: '', end_date: '', scope: 'relevant' as 'relevant' | 'all', focus_email: '', high_risk: false })
const draft = ref(emptyFilters())
const filters = ref(emptyFilters())
const loading = ref(false)
const loadError = ref('')
const users = ref<SimpleUser[]>([])
const usersLoading = ref(false)
let userSearchGeneration = 0
function userOptions(email: string) {
  const options = users.value.map(user => ({ value: user.email, label: user.email }))
  if (email && !options.some(option => option.value === email)) options.unshift({ value: email, label: email })
  return options
}
function updateUserFilter(value: string | number | boolean | null) {
  draft.value.search = String(value ?? '').trim()
  if (!draft.value.search) {
    userSearchGeneration++
    users.value = []
    usersLoading.value = false
  }
}
async function searchRiskUsers(keyword: string) {
  const serial = ++userSearchGeneration
  users.value = []
  usersLoading.value = false
  if (!keyword.trim()) return
  usersLoading.value = true
  try {
    const result = await searchUsers(keyword.trim())
    if (serial === userSearchGeneration) users.value = result.filter(user => !user.deleted)
  } catch (error) {
    if (serial === userSearchGeneration) app.showError(extractApiErrorMessage(error, tr('loadError')))
  } finally {
    if (serial === userSearchGeneration) usersLoading.value = false
  }
}
let generation = 0
const columnKeys = {
  reviews: ['user_email', 'owner_email', 'trigger_reason', 'checkin_date', 'created_at', 'status', 'actions'],
  associations: ['account_pair', 'signals', 'inviter_email', 'first_seen_at', 'last_seen_at', 'activity', 'status', 'actions'],
  identityGroups: ['group_id', 'email', 'reason', 'created_at', 'actions'],
  whitelist: ['email', 'reason', 'created_at', 'actions'],
}
const columns = computed(() => (tab.value === 'settings' ? [] : columnKeys[tab.value]).map(key => ({ key, label: tr('columns.' + key) })))
const usd = new Intl.NumberFormat('en-US', { style: 'currency', currency: 'USD', maximumFractionDigits: 6 })
const formatUsd = (value: number) => usd.format(value)
const signalNames = (reasons: RiskReason[]) => reasons.map(signal => tr('signals.' + signal)).join(' · ')
function rowKey(row: Row) {
  if ('related_email' in row) return JSON.stringify([row.user_email, row.related_email])
  if ('group_id' in row) return row.user_id.toString()
  if ('user_id' in row) return JSON.stringify([row.user_id, row.browser_hash, row.checkin_date])
  return row.email
}

async function load() {
  const serial = ++generation
  if (!open.value || tab.value === 'settings') return
  loading.value = true
  items.value = []
  loadError.value = ''
  const f = filters.value
  const query = { page: page.value, page_size: pageSize.value, search: f.search || undefined }
  try {
    let result
    if (tab.value === 'reviews') {
      result = await checkinRisk.reviews({ ...query, date: f.date || undefined, status: f.status && f.status !== 'none' ? f.status : undefined })
    } else if (tab.value === 'associations') {
      result = await checkinRisk.associations({ ...query, scope: f.scope, high_risk: f.high_risk || undefined, focus_email: f.focus_email || undefined, status: f.status || undefined, reason: f.reason || undefined, start_date: f.start_date || undefined, end_date: f.end_date || undefined })
    } else if (tab.value === 'identityGroups') {
      result = await checkinRisk.identityGroups(query)
    } else {
      result = await checkinRisk.whitelist(query)
    }
    if (serial !== generation) return
    items.value = result.items
    total.value = result.total
    if (page.value > 1 && result.items.length === 0) {
      page.value = Math.max(1, Math.ceil(result.total / pageSize.value))
      if (page.value !== query.page) await load()
    }
  } catch (e) {
    if (serial === generation) loadError.value = extractApiErrorMessage(e, tr('loadError'))
  } finally {
    if (serial === generation) loading.value = false
  }
}
function toggle() {
  open.value = !open.value
  void load()
}
function selectTab(next: Tab) {
  if (tab.value === next) return
  userSearchGeneration++
  users.value = []
  usersLoading.value = false
  tab.value = next
  draft.value = emptyFilters()
  total.value = 0
  applyFilters()
}
function applyFilters() {
  filters.value = { ...draft.value }
  page.value = 1
  void load()
}
function focusEmail(email: string) {
  draft.value = { ...filters.value, search: '', focus_email: email }
  applyFilters()
}
function changePage(next: number) {
  page.value = next
  void load()
}
function changePageSize(size: number) {
  pageSize.value = size
  changePage(1)
}

type Action = { label: 'approve' | 'reject' | 'appeal'; review: RiskReview; email: string }
  | { label: 'addWhitelist' | 'removeWhitelist' | 'removeIdentity'; email: string }
  | { label: 'addIdentity'; email: string; related_email: string }
  | { label: 'confirmIndependent'; email: string; emails: string[] }
const action = ref<Action | null>(null)
const saving = ref(false)
const reason = ref('')
const reasonRequired = computed(() => action.value?.label === 'addIdentity' || action.value?.label === 'removeIdentity')
const actionValid = computed(() => {
  const input = action.value
  if (!input || !input.email || (reasonRequired.value && !reason.value)) return false
  return input.label !== 'addIdentity' || (!!input.related_email && input.email.toLowerCase() !== input.related_email.toLowerCase())
})
function canApprove(review: RiskReview) {
  return review.has_reward_snapshot || review.checkin_date === beijingToday()
}
function editReview(review: RiskReview, label: 'approve' | 'reject' | 'appeal') {
  reason.value = ''
  action.value = { label, review, email: review.user_email }
}
function editWhitelist(enabled: boolean, email = '') {
  reason.value = ''
  action.value = { label: enabled ? 'addWhitelist' : 'removeWhitelist', email: email || (enabled ? draft.value.search : '') }
}
function editIdentity(email = '', related_email = '') {
  reason.value = ''
  action.value = { label: 'addIdentity', email, related_email }
}
function removeIdentity(email: string) {
  reason.value = ''
  action.value = { label: 'removeIdentity', email }
}
function editIndependent(email: string, relatedEmail?: string) {
  reason.value = ''
  action.value = { label: 'confirmIndependent', email, emails: relatedEmail ? [email, relatedEmail] : [email] }
}
function closeAction() {
  if (!saving.value) action.value = null
}
async function submitAction() {
  const input = action.value
  if (!input || !actionValid.value || saving.value) return
  if ('review' in input && input.label !== 'reject' && !canApprove(input.review)) {
    app.showError(tr('appealExpired'))
    action.value = null
    await load()
    return
  }
  saving.value = true
  try {
    if ('review' in input) {
      const { user_id, browser_hash, checkin_date } = input.review
      await checkinRisk.decide({ user_id, browser_hash, checkin_date, decision: input.label === 'reject' ? 'rejected' : 'approved', reason: reason.value })
    } else if (input.label === 'addIdentity' || input.label === 'removeIdentity') {
      await checkinRisk.changeIdentityGroup({ email: input.email, ...(input.label === 'addIdentity' ? { related_email: input.related_email } : {}), enabled: input.label === 'addIdentity', reason: reason.value })
    } else {
      await checkinRisk.changeWhitelist({ email: input.email, enabled: input.label !== 'removeWhitelist', reason: reason.value })
    }
    action.value = null
    app.showSuccess(tr('saved'))
    await load()
  } catch (e) {
    app.showError(extractApiErrorMessage(e, tr('saveError')))
  } finally {
    saving.value = false
  }
}
onMounted(() => { void load() })
onBeforeUnmount(() => { generation++; userSearchGeneration++ })
</script>
