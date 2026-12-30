<template>
  <AppLayout>
    <div class="admin-operations subscriptions-admin-page space-y-6">
      <TablePageLayout passion>
      <template #header>
        <PPageHeader :title="t('admin.subscriptions.title')" />
      </template>
      <template #filters>
        <AdminListToolbar
          :active-filters="Number(Boolean(filters.status)) + Number(Boolean(filters.group_id)) + Number(Boolean(filters.platform))"
          filter-id="subscriptions-list-filters"
        >
          <template #search>
            <div class="w-full sm:w-64" data-filter-user-search>
              <PCombobox
                :model-value="filters.user_id" v-model:query="filterUserKeyword"
                :options="filterUserOptions" filter-mode="remote"
                :label="t('admin.users.searchUsers')" :placeholder="t('admin.users.searchUsers')"
                :loading="filterUserLoading" :loading-label="t('common.loading')"
                :empty-label="t('common.noOptionsFound')" clearable :clear-label="t('common.clear')"
                @search="debounceSearchFilterUsers" @update:model-value="chooseFilterUser"
              >
                <template #option="{ option }">
                  <span class="subscription-user-option"><span>{{ option.label }}</span><small>#{{ option.value }}</small></span>
                </template>
              </PCombobox>
            </div>
          </template>
          <template #filters>
            <PSelect
              :label="t('admin.subscriptions.allStatus')"
              v-model="filters.status"
              :options="statusOptions"
              :placeholder="t('admin.subscriptions.allStatus')"
              class="w-full sm:w-40"
              @update:model-value="applyFilters"
            />
            <PSelect
              :label="t('admin.subscriptions.allGroups')"
              v-model="filters.group_id"
              :options="groupOptions"
              :placeholder="t('admin.subscriptions.allGroups')"
              class="w-full sm:w-48"
              @update:model-value="applyFilters"
            />
            <PSelect
              :label="t('admin.subscriptions.allPlatforms')"
              v-model="filters.platform"
              :options="platformFilterOptions"
              :placeholder="t('admin.subscriptions.allPlatforms')"
              class="w-full sm:w-40"
              @update:model-value="applyFilters"
            />
          </template>
          <template #actions>
            <PIconButton icon="refresh" :label="t('common.refresh')" :loading="loading" @click="loadSubscriptions" />
            <!-- Column Settings Dropdown -->
            <div class="relative" ref="columnDropdownRef" @keydown.esc.stop="closeColumnMenu" @focusout="onColumnFocusOut">
              <button ref="columnTriggerRef" type="button" class="p-icon-button"
                @click="showColumnDropdown = !showColumnDropdown"
                :title="t('admin.users.columnSettings')" :aria-label="t('admin.users.columnSettings')"
                :aria-expanded="showColumnDropdown" aria-controls="subscription-column-menu"
              >
                <PIcon name="grid" />
              </button>
              <!-- Dropdown menu -->
              <div
                v-if="showColumnDropdown"
                id="subscription-column-menu" class="admin-action-menu subscription-column-menu absolute right-0 z-50 mt-2 w-48 origin-top-right"
              >
                <div class="p-2">
                  <!-- User column mode selection -->
                  <div class="mb-2 border-b border-gray-200 pb-2 dark:border-gray-700">
                    <div class="px-3 py-1 text-xs font-medium text-gray-500 dark:text-gray-400">
                      {{ t('admin.subscriptions.columns.user') }}
                    </div>
                    <button
                      @click="setUserColumnMode('email')"
                      type="button" :aria-pressed="userColumnMode === 'email'"
                      class="admin-action-menu-item justify-between"
                    >
                      <span>{{ t('admin.users.columns.email') }}</span>
                      <Icon v-if="userColumnMode === 'email'" name="check" size="sm" class="text-primary-500" />
                    </button>
                    <button
                      @click="setUserColumnMode('username')"
                      type="button" :aria-pressed="userColumnMode === 'username'"
                      class="admin-action-menu-item justify-between"
                    >
                      <span>{{ t('admin.users.columns.username') }}</span>
                      <Icon v-if="userColumnMode === 'username'" name="check" size="sm" class="text-primary-500" />
                    </button>
                  </div>
                  <!-- Other columns toggle -->
                  <button
                    v-for="col in toggleableColumns"
                    :key="col.key"
                    @click="toggleColumn(col.key)"
                    type="button" :aria-pressed="isColumnVisible(col.key)"
                    class="admin-action-menu-item justify-between"
                  >
                    <span>{{ col.label }}</span>
                    <Icon v-if="isColumnVisible(col.key)" name="check" size="sm" class="text-primary-500" />
                  </button>
                </div>
              </div>
            </div>
            <PIconButton icon="questionCircle" :label="t('admin.subscriptions.guide.showGuide')" @click="showGuideModal = true" />
            <PButton @click="showAssignModal = true" variant="primary">
              <template #leading><PIcon name="plus" /></template>
              {{ t('admin.subscriptions.assignSubscription') }}
            </PButton>
          </template>
          <template #secondary>
        <div v-if="selectedSubscriptionIds.length" class="mt-3 flex flex-wrap items-center gap-2">
          <span class="text-sm text-gray-600 dark:text-gray-300" aria-live="polite">
            {{ t('admin.subscriptions.bulk.selected', { count: selectedSubscriptionIds.length }) }}
          </span>
          <PButton
            v-for="option in bulkActions"
            :key="option.action"
            type="button"
            class="gap-1.5"
            :data-test="`bulk-${option.action}`"
            :disabled="loading || option.targets.length === 0"
            @click="openBulkAction(option.action)"
          >
            <Icon :name="option.icon" size="sm" />
            {{ t(`admin.subscriptions.bulk.${option.action}`) }}
          </PButton>
          <PIconButton icon="x" :label="t('admin.subscriptions.bulk.clearSelection')" @click="selectedSubscriptionIds = []" />
        </div>
          </template>
        </AdminListToolbar>
      </template>

      <!-- Subscriptions Table -->
      <template #table>
        <DataTable passion :desktop-breakpoint="1024"
          :columns="columns"
          :data="subscriptions"
          :loading="loading"
          selectable
          row-key="id"
          :selected-keys="selectedSubscriptionIds"
          :selection-label="row => t('admin.subscriptions.bulk.selectSubscription', { id: row.id })"
          @update:selectedKeys="updateSelectedSubscriptions"
          :mobile-layout="{
            title: 'user',
            leading: 'group',
            status: 'status',
            summary: ['usage', 'expires_at']
          }"
          :server-side-sort="true"
          default-sort-key="created_at"
          default-sort-order="desc"
          @sort="handleSort"
        >
          <template #cell-user="{ row }">
            <div class="subscription-user">
              <PAvatar :name="row.user?.email || String(row.user_id)" :size="24" />
              <RouterLink
                :to="{ path: '/admin/usage', query: { user_id: row.user_id } }"
                class="subscription-user-link"
              >
                {{ userColumnMode === 'email'
                  ? (row.user?.email || t('admin.redeem.userPrefix', { id: row.user_id }))
                  : (row.user?.username || t('admin.redeem.userPrefix', { id: row.user_id }))
                }}
              </RouterLink>
            </div>
          </template>

          <template #cell-group="{ row }">
            <GroupBadge
              v-if="row.group"
              :name="row.group.name"
              :platform="row.group.platform"
              :subscription-type="row.group.subscription_type"
              :rate-multiplier="row.group.rate_multiplier"
              :show-rate="false"
            />
            <span v-else class="text-sm text-gray-400 dark:text-dark-500">-</span>
          </template>

          <template #cell-usage="{ row }">
            <div class="subscription-quotas">
              <div v-for="quota in quotaRows(row)" :key="quota.period" class="subscription-quota">
                <div class="subscription-quota-heading">
                  <span>{{ t(`admin.subscriptions.${quota.period}`) }}</span>
                  <span class="subscription-quota-amount">{{ money(quota.used) }} <span>/</span> {{ money(quota.limit) }}</span>
                </div>
                <PProgress :label="t(`admin.subscriptions.${quota.period}`)" :value="Math.min(Math.max(quota.used, 0), quota.limit)"
                  :max="quota.limit" :tone="quota.used / quota.limit >= 0.9 ? 'danger' : quota.used / quota.limit >= 0.7 ? 'warning' : 'brand'"
                  :value-text="`${money(quota.used)} / ${money(quota.limit)}`" />
                <div v-if="quota.reset" class="subscription-quota-reset"><PIcon name="clock" size="small" /><span>{{ quota.reset }}</span></div>
              </div>
              <PBadge v-if="!quotaRows(row).length" tone="success" class="subscriptions-unlimited">{{ t('admin.subscriptions.unlimited') }}</PBadge>
            </div>
          </template>
          <template #cell-expires_at="{ value }">
            <div v-if="value">
              <span
                class="text-sm"
                :class="
                  isExpiringSoon(value)
                    ? 'text-orange-600 dark:text-orange-400'
                    : 'text-gray-700 dark:text-gray-300'
                "
              >
                {{ formatDateOnly(value) }}
              </span>
              <template
                v-for="remainingExpiry in [formatRemainingExpiry(value)]"
                :key="remainingExpiry ?? 'expired'"
              >
                <div v-if="remainingExpiry" class="text-xs text-gray-500">
                  {{ remainingExpiry }}
                </div>
              </template>
            </div>
            <span v-else class="text-sm text-gray-500">{{
              t('admin.subscriptions.noExpiration')
            }}</span>
          </template>

          <template #cell-status="{ value }">
            <PBadge :tone="value === 'active' ? 'success' : value === 'expired' ? 'warning' : 'danger'" dot>
              {{ t(`admin.subscriptions.status.${value}`) }}
            </PBadge>
          </template>

          <template #cell-actions="{ row }">
            <div class="subscription-row-actions">
              <PIconButton v-if="row.status === 'active' || row.status === 'expired'" icon="calendar"
                :label="t('admin.subscriptions.adjust')" @click="handleExtend(row)" />
              <PIconButton v-if="row.status === 'active'" icon="refresh" :label="t('admin.subscriptions.resetQuota')"
                :loading="resettingQuota && resettingSubscription?.id === row.id" @click="handleResetQuota(row)" />
              <PIconButton v-if="row.status === 'active'" icon="ban" class="p-danger"
                :label="t('admin.subscriptions.revoke')" @click="handleRevoke(row)" />
              <PIconButton v-if="row.status === 'revoked'" icon="refresh"
                :label="t('admin.subscriptions.restore')" @click="handleRestore(row)" />
            </div>
          </template>
          <template #empty>
            <PEmptyState illustration="empty" :title="t('admin.subscriptions.noSubscriptionsYet')" :description="t('admin.subscriptions.assignFirstSubscription')">
              <template #action>
                <PButton variant="primary" @click="showAssignModal = true">
                  <template #leading><PIcon name="plus" /></template>{{ t('admin.subscriptions.assignSubscription') }}
                </PButton>
              </template>
            </PEmptyState>
          </template>
        </DataTable>
      </template>

      <!-- Pagination -->
      <template #pagination>
      <Pagination passion
        v-if="pagination.total > 0"
        :page="pagination.page"
        :total="pagination.total"
        :page-size="pagination.page_size"
        @update:page="handlePageChange"
        @update:pageSize="handlePageSizeChange"
      />
      </template>
      </TablePageLayout>
    </div>

    <BulkSubscriptionActionDialog
      v-if="bulkAction"
      :show="true"
      :action="bulkAction"
      :subscriptions="bulkTargets"
      @close="bulkAction = null"
      @completed="handleBulkCompleted"
    />

    <PDialog :open="showAssignModal" :title="t('admin.subscriptions.assignSubscription')" :close-label="t('common.close')"
      :dismissible="!submitting" @close="closeAssignModal">
      <form id="assign-subscription-form" class="subscription-form" novalidate @submit.prevent="handleAssignSubscription">
        <PCheckbox v-model="batchAssignMode" :disabled="submitting" :label="t('admin.subscriptions.batchAssign.enable')" @update:model-value="toggleBatchAssignMode" />
        <div data-assign-user-search>
          <PCombobox :model-value="assignForm.user_id" v-model:query="userSearchKeyword"
            :label="t('admin.subscriptions.form.user')" :placeholder="t('admin.usage.searchUserPlaceholder')"
            :options="assignUserOptions" filter-mode="remote" :disabled="submitting"
            :loading="userSearchLoading" :loading-label="t('common.loading')" :empty-label="t('common.noOptionsFound')"
            clearable :clear-label="t('common.clear')" @search="debounceSearchUsers" @update:model-value="chooseAssignUser"
          >
            <template #option="{ option }"><span class="subscription-user-option"><span>{{ option.label }}</span><small>#{{ option.value }}</small></span></template>
          </PCombobox>
        </div>
        <div v-if="batchAssignMode && assignUsers.length" data-test="assign-users" class="subscription-assignees">
          <p class="subscription-muted" aria-live="polite">{{ t('admin.subscriptions.batchAssign.selected', { count: assignUsers.length }) }}</p>
          <ul>
            <li v-for="user in assignUsers" :key="user.id">
              <span>{{ user.email }}</span>
              <PIconButton icon="x" :disabled="submitting" :label="t('admin.subscriptions.batchAssign.removeUser', { email: user.email })" @click="removeAssignUser(user.id)" />
            </li>
          </ul>
        </div>
        <div>
          <p class="subscription-field-label">{{ t('admin.subscriptions.form.group') }}</p>
          <PSelect v-model="assignForm.group_id" :label="t('admin.subscriptions.selectGroup')" :disabled="submitting"
            :options="subscriptionGroupOptions" :placeholder="t('admin.subscriptions.selectGroup')">
            <template #selected="{ option }">
              <GroupBadge v-if="option" :name="(option as GroupOption).label" :platform="(option as GroupOption).platform"
                :subscription-type="(option as GroupOption).subscriptionType" :rate-multiplier="(option as GroupOption).rate" />
              <span v-else>{{ t('admin.subscriptions.selectGroup') }}</span>
            </template>
            <template #option="{ option }">
              <GroupOptionItem :name="(option as GroupOption).label" :platform="(option as GroupOption).platform"
                :subscription-type="(option as GroupOption).subscriptionType" :rate-multiplier="(option as GroupOption).rate"
                :description="(option as GroupOption).description" :tag="(option as GroupOption).tag" :tag-color="(option as GroupOption).tag_color" />
            </template>
          </PSelect>
          <p class="subscription-hint">{{ t('admin.subscriptions.groupHint') }}</p>
        </div>
        <PNumberInput v-model="assignForm.validity_days" :label="t('admin.subscriptions.form.validityDays')" :min="1" :precision="0"
          :help="t('admin.subscriptions.validityHint')" :disabled="submitting" required @validity-change="assignDaysValid = $event.valid" />
        <PInlineAlert v-if="batchAssignResult" data-test="batch-assign-result" :tone="batchAssignResult.failed_count ? 'warning' : 'success'" :dismiss-label="t('common.close')">
          <p>{{ t('admin.subscriptions.batchAssign.result', { success: batchAssignResult.success_count, failed: batchAssignResult.failed_count }) }}</p>
          <ul v-if="batchAssignResult.errors.length"><li v-for="(error, index) in batchAssignResult.errors" :key="index">{{ error }}</li></ul>
          <p v-if="assignUsers.length">{{ t('admin.subscriptions.batchAssign.retryHint') }}</p>
        </PInlineAlert>
      </form>
      <template #footer>
        <PButton :disabled="submitting" @click="closeAssignModal">{{ t('common.cancel') }}</PButton>
        <PButton type="submit" form="assign-subscription-form" variant="primary" :loading="submitting" :disabled="!assignDaysValid">
          {{ submitting ? t('admin.subscriptions.assigning') : t('admin.subscriptions.assign') }}
        </PButton>
      </template>
    </PDialog>

    <PDialog :open="showExtendModal" :title="t('admin.subscriptions.adjustSubscription')" :close-label="t('common.close')"
      width="narrow" :dismissible="!submitting" @close="closeExtendModal">
      <form v-if="extendingSubscription" id="extend-subscription-form" class="subscription-form" novalidate @submit.prevent="handleExtendSubscription">
        <dl class="subscription-summary">
          <div><dt>{{ t('admin.subscriptions.form.user') }}</dt><dd>{{ extendingSubscription.user?.email || t('admin.redeem.userPrefix', { id: extendingSubscription.user_id }) }}</dd></div>
          <div><dt>{{ t('admin.subscriptions.currentExpiration') }}</dt><dd>{{ extendingSubscription.expires_at ? formatDateOnly(extendingSubscription.expires_at) : t('admin.subscriptions.noExpiration') }}</dd></div>
          <div v-if="extendingSubscription.expires_at"><dt>{{ t('admin.subscriptions.remainingDays') }}</dt><dd>{{ getDaysRemaining(extendingSubscription.expires_at) ?? 0 }}</dd></div>
        </dl>
        <PNumberInput v-model="extendForm.days" :label="t('admin.subscriptions.form.adjustDays')" :precision="0"
          :placeholder="t('admin.subscriptions.adjustDaysPlaceholder')" :help="t('admin.subscriptions.adjustHint')"
          :disabled="submitting" required @validity-change="extendDaysValid = $event.valid" />
      </form>
      <template #footer>
        <PButton :disabled="submitting" @click="closeExtendModal">{{ t('common.cancel') }}</PButton>
        <PButton type="submit" form="extend-subscription-form" variant="primary" :loading="submitting" :disabled="!extendDaysValid || !extendForm.days">
          {{ submitting ? t('admin.subscriptions.adjusting') : t('admin.subscriptions.adjust') }}
        </PButton>
      </template>
    </PDialog>
    <!-- Revoke Confirmation Dialog -->
    <ConfirmDialog
      :show="showRevokeDialog"
      :title="t('admin.subscriptions.revokeSubscription')"
      :message="t('admin.subscriptions.revokeConfirm', { user: revokingSubscription?.user?.email })"
      :confirm-text="t('admin.subscriptions.revoke')"
      :cancel-text="t('common.cancel')"
      :danger="true"
      @confirm="confirmRevoke"
      @cancel="showRevokeDialog = false"
    />

    <!-- Restore Confirmation Dialog -->
    <ConfirmDialog
      :show="showRestoreDialog"
      :title="t('admin.subscriptions.restoreSubscription')"
      :message="t('admin.subscriptions.restoreConfirm', { user: restoringSubscription?.user?.email })"
      :confirm-text="t('admin.subscriptions.restore')"
      :cancel-text="t('common.cancel')"
      @confirm="confirmRestore"
      @cancel="showRestoreDialog = false"
    />

    <!-- Reset Quota Confirmation Dialog -->
    <ConfirmDialog
      :show="showResetQuotaConfirm"
      :title="t('admin.subscriptions.resetQuotaTitle')"
      :message="t('admin.subscriptions.resetQuotaConfirm', { user: resettingSubscription?.user?.email })"
      :confirm-text="t('admin.subscriptions.resetQuota')"
      :cancel-text="t('common.cancel')"
      @confirm="confirmResetQuota"
      @cancel="showResetQuotaConfirm = false"
    />
    <PDialog :open="showGuideModal" :title="t('admin.subscriptions.guide.title')" :description="t('admin.subscriptions.guide.subtitle')"
      :close-label="t('common.close')" width="wide" close-on-backdrop @close="showGuideModal = false">
      <div class="subscription-guide">
        <section v-for="step in [1, 2]" :key="step">
          <h3>{{ t(`admin.subscriptions.guide.step${step}.title`) }}</h3>
          <ol><li v-for="line in [1, 2, 3]" :key="line">{{ t(`admin.subscriptions.guide.step${step}.line${line}`) }}</li></ol>
          <RouterLink v-if="step === 1" to="/admin/groups" class="subscription-guide-link" @click="showGuideModal = false">
            {{ t('admin.subscriptions.guide.step1.link') }}<PIcon name="arrowRight" size="small" />
          </RouterLink>
        </section>
        <section>
          <h3>{{ t('admin.subscriptions.guide.step3.title') }}</h3>
          <dl class="subscription-summary"><div v-for="row in guideActionRows" :key="row.action"><dt>{{ row.action }}</dt><dd>{{ row.desc }}</dd></div></dl>
        </section>
        <PInlineAlert :dismiss-label="t('common.close')">{{ t('admin.subscriptions.guide.tip') }}</PInlineAlert>
      </div>
      <template #footer><PButton @click="showGuideModal = false">{{ t('common.close') }}</PButton></template>
    </PDialog>
  </AppLayout>
</template>

<script setup lang="ts">
import { PAvatar, PBadge, PButton, PCheckbox, PCombobox, PDialog, PEmptyState, PIcon, PIconButton, PInlineAlert, PNumberInput, PPageHeader, PProgress, PSelect } from '@/components/passion'
import { ref, reactive, computed, onMounted, onUnmounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores/app'
import { adminAPI } from '@/api/admin'
import type { BulkAssignSubscriptionResult, SubscriptionBulkAction, SubscriptionBulkActionResult } from '@/api/admin/subscriptions'
import type { AdminUser, UserSubscription, Group, GroupPlatform, SubscriptionType } from '@/types'
import type { SimpleUser } from '@/api/admin/usage'
import type { Column } from '@/components/common/types'
import { formatDateOnly } from '@/utils/format'
import { getPersistedPageSize } from '@/composables/usePersistedPageSize'
import AppLayout from '@/components/layout/AppLayout.vue'
import TablePageLayout from '@/components/layout/TablePageLayout.vue'
import DataTable from '@/components/common/DataTable.vue'
import Pagination from '@/components/common/Pagination.vue'
import ConfirmDialog from '@/components/common/ConfirmDialog.vue'
import AdminListToolbar from '@/components/admin/AdminListToolbar.vue'
import GroupBadge from '@/components/common/GroupBadge.vue'
import GroupOptionItem from '@/components/common/GroupOptionItem.vue'
import BulkSubscriptionActionDialog from '@/components/admin/subscription/BulkSubscriptionActionDialog.vue'
import Icon from '@/components/icons/Icon.vue'
import {
  getRemainingDurationParts,
  getRemainingExpiryDuration,
  isOneTimeDailyQuota,
  type RemainingDurationParts
} from '@/utils/subscriptionQuota'
import { GROUP_PLATFORM_OPTIONS } from '@/constants/platforms'

const { t } = useI18n()
const appStore = useAppStore()

interface GroupOption {
  tag?: import('@/types').GroupTag
  tag_color?: string
  value: number
  label: string
  description: string | null
  platform: GroupPlatform
  subscriptionType: SubscriptionType
  rate: number
}

// Guide modal state
const showGuideModal = ref(false)

const guideActionRows = computed(() => [
  { action: t('admin.subscriptions.guide.actions.adjust'), desc: t('admin.subscriptions.guide.actions.adjustDesc') },
  { action: t('admin.subscriptions.guide.actions.resetQuota'), desc: t('admin.subscriptions.guide.actions.resetQuotaDesc') },
  { action: t('admin.subscriptions.guide.actions.revoke'), desc: t('admin.subscriptions.guide.actions.revokeDesc') }
])

// User column display mode: 'email' or 'username'
const userColumnMode = ref<'email' | 'username'>('email')
const USER_COLUMN_MODE_KEY = 'subscription-user-column-mode'

const loadUserColumnMode = () => {
  try {
    const saved = localStorage.getItem(USER_COLUMN_MODE_KEY)
    if (saved === 'email' || saved === 'username') {
      userColumnMode.value = saved
    }
  } catch (e) {
    console.error('Failed to load user column mode:', e)
  }
}

const saveUserColumnMode = () => {
  try {
    localStorage.setItem(USER_COLUMN_MODE_KEY, userColumnMode.value)
  } catch (e) {
    console.error('Failed to save user column mode:', e)
  }
}

const setUserColumnMode = (mode: 'email' | 'username') => {
  userColumnMode.value = mode
  saveUserColumnMode()
}

// All available columns
const allColumns = computed<Column[]>(() => [
  {
    key: 'user',
    label: userColumnMode.value === 'email'
      ? t('admin.subscriptions.columns.user')
      : t('admin.users.columns.username'),
    sortable: false
  },
  { key: 'group', label: t('admin.subscriptions.columns.group'), sortable: false },
  { key: 'usage', label: t('admin.subscriptions.columns.usage'), sortable: false },
  { key: 'expires_at', label: t('admin.subscriptions.columns.expires'), sortable: true },
  { key: 'status', label: t('admin.subscriptions.columns.status'), sortable: true },
  { key: 'actions', label: t('admin.subscriptions.columns.actions'), sortable: false }
])

// Columns that can be toggled (exclude user and actions which are always visible)
const toggleableColumns = computed(() =>
  allColumns.value.filter(col => col.key !== 'user' && col.key !== 'actions')
)

// Hidden columns set
const hiddenColumns = reactive<Set<string>>(new Set())

// Default hidden columns
const DEFAULT_HIDDEN_COLUMNS: string[] = []

// localStorage key
const HIDDEN_COLUMNS_KEY = 'subscription-hidden-columns'

// Load saved column settings
const loadSavedColumns = () => {
  try {
    const saved = localStorage.getItem(HIDDEN_COLUMNS_KEY)
    if (saved) {
      const parsed = JSON.parse(saved) as string[]
      parsed.forEach(key => hiddenColumns.add(key))
    } else {
      DEFAULT_HIDDEN_COLUMNS.forEach(key => hiddenColumns.add(key))
    }
  } catch (e) {
    console.error('Failed to load saved columns:', e)
    DEFAULT_HIDDEN_COLUMNS.forEach(key => hiddenColumns.add(key))
  }
}

// Save column settings to localStorage
const saveColumnsToStorage = () => {
  try {
    localStorage.setItem(HIDDEN_COLUMNS_KEY, JSON.stringify([...hiddenColumns]))
  } catch (e) {
    console.error('Failed to save columns:', e)
  }
}

// Toggle column visibility
const toggleColumn = (key: string) => {
  if (hiddenColumns.has(key)) {
    hiddenColumns.delete(key)
  } else {
    hiddenColumns.add(key)
  }
  saveColumnsToStorage()
}

// Check if column is visible
const isColumnVisible = (key: string) => !hiddenColumns.has(key)

// Filtered columns for display
const columns = computed<Column[]>(() =>
  allColumns.value.filter(col =>
    col.key === 'user' || col.key === 'actions' || !hiddenColumns.has(col.key)
  )
)

// Column dropdown state
const showColumnDropdown = ref(false)
const columnDropdownRef = ref<HTMLElement | null>(null)
const columnTriggerRef = ref<HTMLButtonElement | null>(null)
const closeColumnMenu = () => {
  showColumnDropdown.value = false
  columnTriggerRef.value?.focus()
}
const onColumnFocusOut = (event: FocusEvent) => {
  if (!columnDropdownRef.value?.contains(event.relatedTarget as Node | null)) showColumnDropdown.value = false
}

// Filter options
const statusOptions = computed(() => [
  { value: '', label: t('admin.subscriptions.allStatus') },
  { value: 'active', label: t('admin.subscriptions.status.active') },
  { value: 'expired', label: t('admin.subscriptions.status.expired') },
  { value: 'revoked', label: t('admin.subscriptions.status.revoked') }
])

const subscriptions = ref<UserSubscription[]>([])
const selectedSubscriptionIds = ref<number[]>([])
const selectedSubscriptions = computed(() => {
  const ids = new Set(selectedSubscriptionIds.value)
  return subscriptions.value.filter(subscription => ids.has(subscription.id))
})
const bulkActions = computed(() => [
  {
    action: 'extend' as const,
    icon: 'calendar' as const,
    targets: selectedSubscriptions.value.filter(subscription => subscription.status === 'active' || subscription.status === 'expired')
  },
  {
    action: 'reset_quota' as const,
    icon: 'refresh' as const,
    targets: selectedSubscriptions.value.filter(subscription => subscription.status === 'active')
  },
  {
    action: 'revoke' as const,
    icon: 'ban' as const,
    targets: selectedSubscriptions.value.filter(subscription => subscription.status === 'active')
  },
  {
    action: 'restore' as const,
    icon: 'refresh' as const,
    targets: selectedSubscriptions.value.filter(subscription => subscription.status === 'revoked')
  }
])
const bulkAction = ref<SubscriptionBulkAction | null>(null)
const bulkTargets = ref<UserSubscription[]>([])
const groups = ref<Group[]>([])
const loading = ref(false)
let abortController: AbortController | null = null

// Toolbar user filter (fuzzy search -> select user_id)
const filterUserKeyword = ref('')
const filterUserResults = ref<SimpleUser[]>([])
const filterUserLoading = ref(false)
const selectedFilterUser = ref<SimpleUser | null>(null)
let filterUserSearchTimeout: ReturnType<typeof setTimeout> | null = null
let filterUserSearchVersion = 0
const filterUserOptions = computed(() => [...new Map([
  ...filterUserResults.value,
  ...(selectedFilterUser.value ? [selectedFilterUser.value] : [])
].map(user => [user.id, { value: user.id, label: user.email }])).values()])

// User search state
const userSearchKeyword = ref('')
const userSearchResults = ref<AdminUser[]>([])
const userSearchLoading = ref(false)
const selectedUser = ref<AdminUser | null>(null)
const assignUserOptions = computed(() => [...new Map([
  ...userSearchResults.value,
  ...(selectedUser.value ? [selectedUser.value] : [])
].map(user => [user.id, { value: user.id, label: user.email }])).values()])
let userSearchTimeout: ReturnType<typeof setTimeout> | null = null
let userSearchVersion = 0
const batchAssignMode = ref(false)
const assignUsers = ref<AdminUser[]>([])
const batchAssignResult = ref<BulkAssignSubscriptionResult | null>(null)

const filters = reactive({
  status: 'active',
  group_id: '',
  platform: '',
  user_id: null as number | null
})

// Sorting state
const sortState = reactive({
  sort_by: 'created_at',
  sort_order: 'desc' as 'asc' | 'desc'
})

const pagination = reactive({
  page: 1,
  page_size: getPersistedPageSize(),
  total: 0,
  pages: 0
})

const showAssignModal = ref(false)
const showExtendModal = ref(false)
const showRevokeDialog = ref(false)
const showRestoreDialog = ref(false)
const showResetQuotaConfirm = ref(false)
const submitting = ref(false)
const resettingSubscription = ref<UserSubscription | null>(null)
const resettingQuota = ref(false)
const extendingSubscription = ref<UserSubscription | null>(null)
const revokingSubscription = ref<UserSubscription | null>(null)
const restoringSubscription = ref<UserSubscription | null>(null)

const assignForm = reactive({
  user_id: null as number | null,
  group_id: null as number | null,
  validity_days: 30 as number | null
})

const extendForm = reactive({
  days: 30 as number | null
})
const assignDaysValid = ref(true)
const extendDaysValid = ref(true)

// Group options for filter (all groups)
const groupOptions = computed(() => [
  { value: '', label: t('admin.subscriptions.allGroups') },
  ...groups.value.map((g) => ({ value: g.id.toString(), label: g.name }))
])

const platformFilterOptions = computed(() => [
  { value: '', label: t('admin.subscriptions.allPlatforms') },
  ...GROUP_PLATFORM_OPTIONS
])

// Group options for assign (only subscription type groups)
const subscriptionGroupOptions = computed(() =>
  groups.value
    .filter((g) => g.subscription_type === 'subscription' && g.status === 'active')
    .map((g) => ({
      value: g.id,
      label: g.name,
      description: g.description,
      tag: g.tag,
      tag_color: g.tag_color,
      platform: g.platform,
      subscriptionType: g.subscription_type,
      rate: g.rate_multiplier
    }))
)

const applyFilters = () => {
  selectedSubscriptionIds.value = []
  pagination.page = 1
  loadSubscriptions()
}

const updateSelectedSubscriptions = (keys: Array<string | number>) => {
  const requestedIds = new Set(keys)
  const visibleIds = subscriptions.value.filter(subscription => requestedIds.has(subscription.id)).map(subscription => subscription.id)
  if (visibleIds.length > 100) {
    appStore.showError(t('admin.subscriptions.bulk.selectionLimit'))
    return
  }
  selectedSubscriptionIds.value = visibleIds
}

const openBulkAction = (action: SubscriptionBulkAction) => {
  const option = bulkActions.value.find(option => option.action === action)
  if (loading.value || !option?.targets.length) return
  bulkTargets.value = [...option.targets]
  bulkAction.value = action
}

const handleBulkCompleted = async (result: SubscriptionBulkActionResult) => {
  const succeeded = new Set(result.results.filter(item => item.success).map(item => item.subscription_id))
  selectedSubscriptionIds.value = selectedSubscriptionIds.value.filter(id => !succeeded.has(id))
  await loadSubscriptions()
}

const loadSubscriptions = async () => {
  if (abortController) {
    abortController.abort()
  }
  const requestController = new AbortController()
  abortController = requestController
  const { signal } = requestController

  loading.value = true
  try {
    const response = await adminAPI.subscriptions.list(
      pagination.page,
      pagination.page_size,
      {
        status: (filters.status as any) || undefined,
        group_id: filters.group_id ? parseInt(filters.group_id) : undefined,
        platform: filters.platform || undefined,
        user_id: filters.user_id || undefined,
        sort_by: sortState.sort_by,
        sort_order: sortState.sort_order
      },
      {
        signal
      }
    )
    if (signal.aborted || abortController !== requestController) return
    subscriptions.value = response.items
    updateSelectedSubscriptions(selectedSubscriptionIds.value)
    pagination.total = response.total
    pagination.pages = response.pages
  } catch (error: any) {
    if (signal.aborted || error?.name === 'AbortError' || error?.code === 'ERR_CANCELED') {
      return
    }
    appStore.showError(t('admin.subscriptions.failedToLoad'))
    console.error('Error loading subscriptions:', error)
  } finally {
    if (abortController === requestController) {
      loading.value = false
      abortController = null
    }
  }
}

const loadGroups = async () => {
  try {
    groups.value = await adminAPI.groups.getAll()
  } catch (error) {
    console.error('Error loading groups:', error)
  }
}

// Toolbar user filter search with debounce
const debounceSearchFilterUsers = () => {
  filterUserSearchVersion++
  filterUserResults.value = []
  filterUserLoading.value = false
  if (filterUserSearchTimeout) {
    clearTimeout(filterUserSearchTimeout)
  }
  filterUserSearchTimeout = setTimeout(searchFilterUsers, 300)
}

const searchFilterUsers = async () => {
  const keyword = filterUserKeyword.value.trim()
  const version = filterUserSearchVersion

  // Clear active user filter if user modified the search keyword
  if (selectedFilterUser.value && keyword !== selectedFilterUser.value.email) {
    selectedFilterUser.value = null
    filters.user_id = null
    applyFilters()
  }

  if (!keyword) {
    filterUserResults.value = []
    return
  }

  filterUserLoading.value = true
  try {
    const users = await adminAPI.usage.searchUsers(keyword)
    if (version === filterUserSearchVersion) filterUserResults.value = users
  } catch (error) {
    if (version !== filterUserSearchVersion) return
    console.error('Failed to search users:', error)
    filterUserResults.value = []
  } finally {
    if (version === filterUserSearchVersion) filterUserLoading.value = false
  }
}

const chooseFilterUser = (id: number | null) => {
  if (id === null) return clearFilterUser()
  const user = filterUserResults.value.find(item => item.id === id)
  if (!user) return
  filterUserSearchVersion++
  if (filterUserSearchTimeout) clearTimeout(filterUserSearchTimeout)
  filterUserLoading.value = false
  selectedFilterUser.value = user
  filters.user_id = user.id
  applyFilters()
}

const clearFilterUser = () => {
  filterUserSearchVersion++
  if (filterUserSearchTimeout) clearTimeout(filterUserSearchTimeout)
  filterUserLoading.value = false
  selectedFilterUser.value = null
  filterUserKeyword.value = ''
  filterUserResults.value = []
  filters.user_id = null
  applyFilters()
}

// User search with debounce
const debounceSearchUsers = () => {
  userSearchVersion++
  userSearchResults.value = []
  userSearchLoading.value = false
  // Invalidate the assignment target before the debounced search runs.
  if (selectedUser.value && userSearchKeyword.value.trim() !== selectedUser.value.email) {
    selectedUser.value = null
    assignForm.user_id = null
  }
  if (userSearchTimeout) {
    clearTimeout(userSearchTimeout)
  }
  userSearchTimeout = setTimeout(searchUsers, 300)
}

const searchUsers = async () => {
  const keyword = userSearchKeyword.value.trim()
  const version = userSearchVersion

  if (!keyword) {
    userSearchResults.value = []
    return
  }

  userSearchLoading.value = true
  try {
    const result = await adminAPI.users.list(1, 30, {
      search: keyword, sort_by: 'email', sort_order: 'asc'
    })
    if (version !== userSearchVersion) return
    userSearchResults.value = result.items
  } catch (error) {
    if (version !== userSearchVersion) return
    console.error('Failed to search users:', error)
    userSearchResults.value = []
  } finally {
    if (version === userSearchVersion) userSearchLoading.value = false
  }
}

const selectUser = (user: AdminUser) => {
  if (batchAssignMode.value) {
    if (assignUsers.value.some(selected => selected.id === user.id)) {
      clearUserSelection()
      return
    }
    if (assignUsers.value.length >= 100) {
      appStore.showError(t('admin.subscriptions.batchAssign.hint'))
      return
    }
    assignUsers.value.push(user)
    batchAssignResult.value = null
    clearUserSelection()
    return
  }
  selectedUser.value = user
  assignForm.user_id = user.id
}

const chooseAssignUser = (id: number | null) => {
  if (id === null) return clearUserSelection()
  const user = userSearchResults.value.find(item => item.id === id)
  if (user) selectUser(user)
}

const clearUserSelection = () => {
  userSearchVersion++
  if (userSearchTimeout) clearTimeout(userSearchTimeout)
  userSearchLoading.value = false
  selectedUser.value = null
  userSearchKeyword.value = ''
  userSearchResults.value = []
  assignForm.user_id = null
}

const toggleBatchAssignMode = () => {
  assignUsers.value = batchAssignMode.value && selectedUser.value ? [selectedUser.value] : []
  batchAssignResult.value = null
  clearUserSelection()
}

const removeAssignUser = (id: number) => {
  assignUsers.value = assignUsers.value.filter(user => user.id !== id)
  batchAssignResult.value = null
}

const handlePageChange = (page: number) => {
  selectedSubscriptionIds.value = []
  pagination.page = page
  loadSubscriptions()
}

const handlePageSizeChange = (pageSize: number) => {
  selectedSubscriptionIds.value = []
  pagination.page_size = pageSize
  pagination.page = 1
  loadSubscriptions()
}

const handleSort = (key: string, order: 'asc' | 'desc') => {
  selectedSubscriptionIds.value = []
  sortState.sort_by = key
  sortState.sort_order = order
  pagination.page = 1
  loadSubscriptions()
}

const closeAssignModal = () => {
  if (submitting.value) return
  showAssignModal.value = false
  assignForm.user_id = null
  assignForm.group_id = null
  assignForm.validity_days = 30
  batchAssignMode.value = false
  assignUsers.value = []
  batchAssignResult.value = null
  clearUserSelection()
}

const handleAssignSubscription = async () => {
  if (submitting.value || !assignDaysValid.value) return
  if (batchAssignMode.value ? assignUsers.value.length === 0 : !assignForm.user_id) {
    appStore.showError(t('admin.subscriptions.pleaseSelectUser'))
    return
  }
  if (!assignForm.group_id) {
    appStore.showError(t('admin.subscriptions.pleaseSelectGroup'))
    return
  }
  if (!assignForm.validity_days || assignForm.validity_days < 1) {
    appStore.showError(t('admin.subscriptions.validityDaysRequired'))
    return
  }

  submitting.value = true
  try {
    if (batchAssignMode.value) {
      const result = await adminAPI.subscriptions.bulkAssign({
        user_ids: assignUsers.value.map(user => user.id),
        group_id: assignForm.group_id,
        validity_days: assignForm.validity_days
      })
      batchAssignResult.value = result
      const succeeded = new Set(result.subscriptions.map(subscription => subscription.user_id))
      for (const [userId, status] of Object.entries(result.statuses ?? {})) {
        if (status === 'created' || status === 'reused') succeeded.add(Number(userId))
      }
      assignUsers.value = assignUsers.value.filter(user => !succeeded.has(user.id))
      await loadSubscriptions()
      return
    }
    await adminAPI.subscriptions.assign({
      user_id: assignForm.user_id!,
      group_id: assignForm.group_id,
      validity_days: assignForm.validity_days
    })
    appStore.showSuccess(t('admin.subscriptions.subscriptionAssigned'))
    submitting.value = false
    closeAssignModal()
    loadSubscriptions()
  } catch (error: any) {
    appStore.showError(error.response?.data?.detail || t('admin.subscriptions.failedToAssign'))
    console.error('Error assigning subscription:', error)
  } finally {
    submitting.value = false
  }
}

const handleExtend = (subscription: UserSubscription) => {
  extendingSubscription.value = subscription
  extendForm.days = 30
  showExtendModal.value = true
}

const closeExtendModal = () => {
  if (submitting.value) return
  showExtendModal.value = false
  extendingSubscription.value = null
}

const handleExtendSubscription = async () => {
  if (submitting.value || !extendingSubscription.value || !extendDaysValid.value || !extendForm.days) return

  // 前端验证：调整后的过期时间必须在未来
  if (extendingSubscription.value.expires_at) {
    const expiresAt = new Date(extendingSubscription.value.expires_at)
    const newExpiresAt = new Date(expiresAt.getTime() + extendForm.days * 24 * 60 * 60 * 1000)
    if (newExpiresAt <= new Date()) {
      appStore.showError(t('admin.subscriptions.adjustWouldExpire'))
      return
    }
  }

  submitting.value = true
  try {
    await adminAPI.subscriptions.extend(extendingSubscription.value.id, {
      days: extendForm.days
    })
    appStore.showSuccess(t('admin.subscriptions.subscriptionAdjusted'))
    submitting.value = false
    closeExtendModal()
    loadSubscriptions()
  } catch (error: any) {
    appStore.showError(error.response?.data?.detail || t('admin.subscriptions.failedToAdjust'))
    console.error('Error adjusting subscription:', error)
  } finally {
    submitting.value = false
  }
}

const handleRevoke = (subscription: UserSubscription) => {
  revokingSubscription.value = subscription
  showRevokeDialog.value = true
}

const confirmRevoke = async () => {
  if (!revokingSubscription.value) return

  try {
    await adminAPI.subscriptions.revoke(revokingSubscription.value.id)
    appStore.showSuccess(t('admin.subscriptions.subscriptionRevoked'))
    showRevokeDialog.value = false
    revokingSubscription.value = null
    loadSubscriptions()
  } catch (error: any) {
    appStore.showError(error.response?.data?.detail || t('admin.subscriptions.failedToRevoke'))
    console.error('Error revoking subscription:', error)
  }
}

const handleRestore = (subscription: UserSubscription) => {
  restoringSubscription.value = subscription
  showRestoreDialog.value = true
}

const confirmRestore = async () => {
  if (!restoringSubscription.value) return

  try {
    await adminAPI.subscriptions.restore(restoringSubscription.value.id)
    appStore.showSuccess(t('admin.subscriptions.subscriptionRestored'))
    showRestoreDialog.value = false
    restoringSubscription.value = null
    loadSubscriptions()
  } catch (error: any) {
    appStore.showError(error.response?.data?.detail || t('admin.subscriptions.failedToRestore'))
    console.error('Error restoring subscription:', error)
  }
}

const handleResetQuota = (subscription: UserSubscription) => {
  resettingSubscription.value = subscription
  showResetQuotaConfirm.value = true
}

const confirmResetQuota = async () => {
  if (!resettingSubscription.value) return
  if (resettingQuota.value) return
  resettingQuota.value = true
  try {
    await adminAPI.subscriptions.resetQuota(resettingSubscription.value.id, { daily: true, weekly: true, monthly: true })
    appStore.showSuccess(t('admin.subscriptions.quotaResetSuccess'))
    showResetQuotaConfirm.value = false
    resettingSubscription.value = null
    await loadSubscriptions()
  } catch (error: any) {
    appStore.showError(error.response?.data?.detail || t('admin.subscriptions.failedToResetQuota'))
    console.error('Error resetting quota:', error)
  } finally {
    resettingQuota.value = false
  }
}

// Helper functions
const getDaysRemaining = (expiresAt: string): number | null => {
  const now = new Date()
  const expires = new Date(expiresAt)
  const diff = expires.getTime() - now.getTime()
  if (diff < 0) return null
  return Math.ceil(diff / (1000 * 60 * 60 * 24))
}

const formatRemainingExpiry = (expiresAt: string): string | null => {
  const duration = getRemainingExpiryDuration(expiresAt)
  if (!duration) return null
  if (duration.unit === 'days') {
    return t('admin.subscriptions.daysRemaining', { days: duration.days })
  }
  if (duration.hours) {
    return t('admin.subscriptions.hoursMinutesRemaining', {
      hours: duration.hours,
      minutes: duration.minutes
    })
  }
  return t('admin.subscriptions.minutesRemaining', { minutes: duration.minutes })
}

const isExpiringSoon = (expiresAt: string): boolean => {
  const days = getDaysRemaining(expiresAt)
  return days !== null && days <= 7
}

const money = (value: number) => '$' + value.toFixed(2)

const quotaRows = (subscription: UserSubscription) => {
  const periods = ['daily', 'weekly', 'monthly'] as const
  return periods.flatMap(period => {
    const limit = subscription.group?.[`${period}_limit_usd`]
    if (!limit || !Number.isFinite(limit) || limit <= 0) return []
    const used = subscription[`${period}_usage_usd`] ?? 0
    const windowStart = subscription[`${period}_window_start`]
    return [{
      period, limit, used,
      reset: windowStart ? period === 'daily' ? formatDailyUsageWindow(subscription) : formatResetTime(windowStart, period) : ''
    }]
  })
}
const formatResetDuration = (parts: RemainingDurationParts): string => {
  if (parts.days > 0) {
    return t('admin.subscriptions.resetInDaysHours', { days: parts.days, hours: parts.hours })
  }

  if (parts.hours > 0) {
    return t('admin.subscriptions.resetInHoursMinutes', { hours: parts.hours, minutes: parts.minutes })
  }

  return t('admin.subscriptions.resetInMinutes', { minutes: parts.minutes })
}

const formatQuotaEndDuration = (parts: RemainingDurationParts): string => {
  if (parts.days > 0) {
    return t('admin.subscriptions.quotaEndsInDaysHours', { days: parts.days, hours: parts.hours })
  }

  if (parts.hours > 0) {
    return t('admin.subscriptions.quotaEndsInHoursMinutes', { hours: parts.hours, minutes: parts.minutes })
  }

  return t('admin.subscriptions.quotaEndsInMinutes', { minutes: parts.minutes })
}

const formatDailyUsageWindow = (subscription: UserSubscription): string => {
  if (isOneTimeDailyQuota(subscription) && subscription.expires_at) {
    const parts = getRemainingDurationParts(subscription.expires_at)
    return parts ? formatQuotaEndDuration(parts) : t('admin.subscriptions.windowNotActive')
  }

  return formatResetTime(subscription.daily_window_start, 'daily')
}

// Format reset time based on window start and period type
const formatResetTime = (windowStart: string | null, period: 'daily' | 'weekly' | 'monthly'): string => {
  if (!windowStart) return t('admin.subscriptions.windowNotActive')

  const start = new Date(windowStart)
  const now = new Date()

  // Calculate reset time based on period
  let resetTime: Date
  switch (period) {
    case 'daily':
      resetTime = new Date(start.getTime() + 24 * 60 * 60 * 1000)
      break
    case 'weekly':
      resetTime = new Date(start.getTime() + 7 * 24 * 60 * 60 * 1000)
      break
    case 'monthly':
      resetTime = new Date(start.getTime() + 30 * 24 * 60 * 60 * 1000)
      break
  }

  const parts = getRemainingDurationParts(resetTime, now)

  return parts ? formatResetDuration(parts) : t('admin.subscriptions.windowNotActive')
}

// Handle click outside to close dropdowns
const handleClickOutside = (event: MouseEvent) => {
  const target = event.target as HTMLElement
  if (columnDropdownRef.value && !columnDropdownRef.value.contains(target)) {
    showColumnDropdown.value = false
  }
}

onMounted(() => {
  loadUserColumnMode()
  loadSavedColumns()
  loadSubscriptions()
  loadGroups()
  document.addEventListener('click', handleClickOutside)
})

onUnmounted(() => {
  filterUserSearchVersion++
  userSearchVersion++
  abortController?.abort()
  document.removeEventListener('click', handleClickOutside)
  if (filterUserSearchTimeout) {
    clearTimeout(filterUserSearchTimeout)
  }
  if (userSearchTimeout) {
    clearTimeout(userSearchTimeout)
  }
})
</script>

<style scoped>
.subscription-user, .subscription-user-option, .subscription-quota-heading, .subscription-quota-reset, .subscription-row-actions {
  display: flex;
  align-items: center;
  gap: 8px;
  min-width: 0;
}
.subscription-user-link { min-width: 0; overflow-wrap: anywhere; color: var(--p-color-text); font-weight: 500; }
.subscription-user-link:hover { text-decoration: underline; text-underline-offset: 3px; }
.subscription-user-option { flex: 1; justify-content: space-between; }
.subscription-user-option > span { min-width: 0; overflow-wrap: anywhere; }
.subscription-user-option small { color: var(--p-color-text-secondary); white-space: nowrap; }
.subscription-quotas { display: grid; gap: 12px; min-width: 240px; max-width: 380px; }
.subscription-quota { display: grid; gap: 5px; }
.subscription-quota-heading { justify-content: space-between; font-size: 12px; color: var(--p-color-text-secondary); }
.subscription-quota-amount { font-variant-numeric: tabular-nums; white-space: nowrap; color: var(--p-color-text); }
.subscription-quota-amount > span { color: var(--p-color-text-secondary); }
.subscription-quota-reset { align-items: flex-start; gap: 4px; font-size: 11px; color: var(--p-color-text-secondary); }
.subscription-quota-reset .p-icon { flex: 0 0 12px; margin-top: 2px; }
.subscription-row-actions { gap: 2px; }
.subscription-form { display: grid; gap: 20px; }
.subscription-field-label { margin-bottom: 6px; font-size: 13px; font-weight: 500; color: var(--p-color-text); }
.subscription-hint, .subscription-muted { margin-top: 6px; font-size: 12px; line-height: 1.5; color: var(--p-color-text-secondary); }
.subscription-assignees ul { max-height: 192px; overflow-y: auto; margin-top: 8px; border-block: 1px solid var(--p-color-border-subtle); }
.subscription-assignees li { display: flex; align-items: center; gap: 8px; padding: 4px 0; }
.subscription-assignees li + li { border-top: 1px solid var(--p-color-border-subtle); }
.subscription-assignees li > span { flex: 1; min-width: 0; overflow-wrap: anywhere; font-size: 13px; }
.subscription-summary { display: grid; gap: 12px; font-size: 13px; }
.subscription-summary > div { display: grid; grid-template-columns: minmax(96px, 1fr) minmax(0, 2fr); gap: 16px; }
.subscription-summary dt { color: var(--p-color-text-secondary); }
.subscription-summary dd { margin: 0; color: var(--p-color-text); overflow-wrap: anywhere; font-variant-numeric: tabular-nums; }
.subscription-guide { display: grid; gap: 24px; }
.subscription-guide h3 { margin-bottom: 8px; font-size: 14px; font-weight: 600; }
.subscription-guide ol { padding-left: 20px; list-style: decimal; font-size: 13px; line-height: 1.8; color: var(--p-color-text-secondary); }
.subscription-guide-link { display: inline-flex; align-items: center; gap: 6px; margin-top: 8px; font-size: 13px; color: var(--p-color-brand); }
.subscription-column-menu { max-width: calc(100vw - 32px); }
@media (max-width: 1023px) {
  .subscription-quotas { min-width: 0; max-width: none; width: 100%; }
  .subscription-row-actions { justify-content: flex-end; }
}
@media (max-width: 639px) {
  .subscription-summary > div { grid-template-columns: minmax(80px, 1fr) minmax(0, 2fr); gap: 12px; }
  .subscription-column-menu button { min-height: 44px; }
}
</style>
