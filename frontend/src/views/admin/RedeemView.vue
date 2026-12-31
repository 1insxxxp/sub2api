<template>
  <AppLayout>
    <div class="admin-operations space-y-6" data-redeem-build="assets-404-hotfix-20260823">
      <TablePageLayout passion>
      <template #header>
        <PPageHeader :title="t('admin.redeem.title')" />
      </template>
      <template #filters>
        <AdminListToolbar
          :active-filters="Number(Boolean(filters.type)) + Number(Boolean(filters.status))"
          filter-id="redeem-codes-list-filters"
        >
          <template #search>
            <PSearchInput
              v-model="searchQuery"
              :placeholder="t('admin.redeem.searchCodes')"
              :label="t('admin.redeem.searchCodes')"
              :clear-label="t('common.clear')"
              @search="handleSearch"
            />
          </template>
          <template #filters>
            <PSelect
              :label="t('admin.redeem.allTypes')"
              v-model="filters.type"
              :options="filterTypeOptions"
              :placeholder="t('admin.redeem.allTypes')"
              class="w-full sm:w-36"
              @update:model-value="loadCodes"
            />
            <PSelect
              :label="t('admin.redeem.allStatus')"
              v-model="filters.status"
              :options="filterStatusOptions"
              :placeholder="t('admin.redeem.allStatus')"
              class="w-full sm:w-36"
              @update:model-value="loadCodes"
            />
          </template>
          <template #actions>
            <PIconButton icon="refresh" :label="t('common.refresh')" :loading="loading" @click="loadCodes" />
            <PButton @click="handleExportCodes">
              <template #leading><PIcon name="download" size="small" /></template>
              {{ t('admin.redeem.exportCsv') }}
            </PButton>
            <PButton
              data-test="batch-update-open"
              @click="openBatchUpdateDialog"
              :disabled="selectedCount === 0 || batchUpdating"
            >
              <template #leading><PIcon name="edit" size="small" /></template>
              {{ t('admin.redeem.batchUpdate') }}
            </PButton>
            <PButton data-test="generate-codes-open" @click="showGenerateDialog = true" variant="primary">
              <template #leading><PIcon name="plus" size="small" /></template>
              {{ t('admin.redeem.generateCodes') }}
            </PButton>
          </template>
        </AdminListToolbar>
      </template>

      <template #table>
        <DataTable passion :desktop-breakpoint="1024"
          :columns="columns" :mobile-layout="{ title: 'code', status: 'status', summary: ['type', 'value'] }"
          :data="codes"
          :loading="loading"
          :server-side-sort="true"
          :selectable="true"
          row-key="id"
          :selected-keys="selectedCodeKeyList"
          default-sort-key="id"
          default-sort-order="desc"
          @sort="handleSort"
          @update:selectedKeys="handleSelectedCodeKeysChange"
        >
          <template #cell-code="{ value, row }">
            <div class="redeem-code">
              <div class="redeem-code-identity">
                <code>{{ value }}</code>
                <PIconButton
                  size="compact"
                  :icon="copiedCode === value ? 'check' : 'copy'"
                  :label="copiedCode === value ? t('admin.redeem.copied') : t('keys.copyToClipboard')"
                  :class="{ 'redeem-copied': copiedCode === value }"
                  @click="copyToClipboard(value)"
                />
              </div>
              <div v-if="row.single_use_per_user || row.threshold_exempt" class="redeem-code-badges">
                <PBadge
                  v-if="row.single_use_per_user"
                  data-test="single-use-badge"
                  tone="warning"
                >
                  {{ t('admin.redeem.singleUseBadge') }}
                </PBadge>
                <PBadge
                  v-if="row.threshold_exempt"
                  data-test="gift-credit-badge"
                  tone="neutral"
                >
                  {{ t('admin.redeem.giftBadge') }}
                </PBadge>
              </div>
            </div>
          </template>

          <template #cell-type="{ value }">
            <PBadge>
              {{ t('admin.redeem.types.' + value) }}
            </PBadge>
          </template>

          <template #cell-value="{ value, row }">
            <span class="redeem-value">
              <template v-if="row.type === 'balance'">${{ value.toFixed(2) }}</template>
              <template v-else-if="row.type === 'subscription'">
                {{ row.validity_days || 30 }} {{ t('admin.redeem.days') }}
                <span v-if="row.group" class="redeem-secondary"
                  >({{ row.group.name }})</span
                >
              </template>
              <template v-else>{{ value }}</template>
            </span>
          </template>

          <template #cell-status="{ value }">
            <PBadge :tone="value === 'unused' ? 'success' : value === 'used' ? 'neutral' : 'danger'">
              {{ t('admin.redeem.status.' + value) }}
            </PBadge>
          </template>

          <template #cell-used_by="{ value, row }">
            <span class="redeem-secondary">
              {{ row.user?.email || (value ? t('admin.redeem.userPrefix', { id: value }) : '-') }}
            </span>
          </template>

          <template #cell-used_at="{ value }">
            <span class="redeem-secondary">{{
              value ? formatDateTime(value) : '-'
            }}</span>
          </template>

          <template #cell-expires_at="{ value, row }">
            <span
              class="redeem-secondary"
              :data-expired="row.status === 'expired' || undefined"
            >
              {{ value ? formatDateTime(value) : t('admin.redeem.neverExpires') }}
            </span>
          </template>

          <template #cell-actions="{ row }">
            <div class="redeem-row-actions">
              <PIconButton
                v-if="row.status === 'unused'"
                size="compact"
                icon="trash"
                :label="t('common.delete')"
                @click="handleDelete(row)"
              />
              <span v-else class="redeem-secondary">-</span>
            </div>
          </template>
        </DataTable>
      </template>

      <template #pagination>
        <div
          v-if="selectedCount > 0"
          class="redeem-selection"
        >
          <span role="status">
            {{ t('admin.redeem.selectedCount', { count: selectedCount }) }}
          </span>
          <div class="redeem-selection-actions">
            <PButton
              type="button"
              variant="ghost" size="compact"
              @click="clearSelectedCodes"
            >
              {{ t('admin.redeem.clearSelection') }}
            </PButton>
            <PButton
              type="button"
              variant="primary" size="compact"
              @click="openBatchUpdateDialog"
            >
              {{ t('admin.redeem.batchUpdate') }}
            </PButton>
          </div>
        </div>

        <Pagination passion
          v-if="pagination.total > 0"
          :page="pagination.page"
          :total="pagination.total"
          :page-size="pagination.page_size"
          @update:page="handlePageChange"
          @update:pageSize="handlePageSizeChange"
        />

        <!-- Batch Actions -->
        <div v-if="filters.status === 'unused'" class="flex justify-end">
          <PButton @click="showDeleteUnusedDialog = true" variant="danger">
            {{ t('admin.redeem.deleteAllUnused') }}
          </PButton>
        </div>
      </template>
      </TablePageLayout>
    </div>

    <!-- Delete Confirmation Dialog -->
    <ConfirmDialog
      :show="showDeleteDialog"
      :title="t('admin.redeem.deleteCode')"
      :message="t('admin.redeem.deleteCodeConfirm')"
      :confirm-text="t('common.delete')"
      :cancel-text="t('common.cancel')"
      danger
      @confirm="confirmDelete"
      @cancel="showDeleteDialog = false"
    />

    <!-- Delete Unused Codes Dialog -->
    <ConfirmDialog
      :show="showDeleteUnusedDialog"
      :title="t('admin.redeem.deleteAllUnused')"
      :message="t('admin.redeem.deleteAllUnusedConfirm')"
      :confirm-text="t('admin.redeem.deleteAll')"
      :cancel-text="t('common.cancel')"
      danger
      @confirm="confirmDeleteUnused"
      @cancel="showDeleteUnusedDialog = false"
    />

    <PDialog :open="showGenerateDialog" :title="t('admin.redeem.generateCodesTitle')"
      :close-label="t('common.close')" :dismissible="!generating" :close-on-backdrop="!generating"
      @close="showGenerateDialog = false">
      <form id="generate-redeem-codes" data-test="generate-codes-form" class="redeem-form" @submit.prevent="handleGenerateCodes">
        <PFormField v-slot="field" :label="t('admin.redeem.codeType')">
          <PSelect :id="field.controlId" data-test="generate-code-type" v-model="generateForm.type"
            :label="t('admin.redeem.codeType')" :options="typeOptions" />
        </PFormField>
        <PFormField v-if="generateForm.type !== 'subscription' && generateForm.type !== 'invitation'" v-slot="field"
          :label="generateForm.type === 'balance' ? t('admin.redeem.amount') : t('admin.redeem.columns.value')" required>
          <PNumberInput :id="field.controlId" v-model="generateForm.value"
            :step="generateForm.type === 'balance' ? 0.01 : 1" :min="generateForm.type === 'balance' ? 0.01 : 1"
            :precision="generateForm.type === 'balance' ? 2 : 0" required />
        </PFormField>
        <PInlineAlert v-if="generateForm.type === 'invitation'">{{ t('admin.redeem.invitationHint') }}</PInlineAlert>
        <template v-if="generateForm.type === 'subscription'">
          <PFormField v-slot="field" :label="t('admin.redeem.selectGroup')" required>
            <PSelect :id="field.controlId" data-test="generate-subscription-group" v-model="generateForm.group_id"
              :label="t('admin.redeem.selectGroup')" :options="subscriptionGroupOptions"
              :placeholder="t('admin.redeem.selectGroupPlaceholder')">
              <template #selected="{ option }">
                <GroupBadge v-if="option" :name="option.label" :platform="(option as GroupOption).platform"
                  :subscription-type="(option as GroupOption).subscriptionType" :rate-multiplier="(option as GroupOption).rate" />
                <span v-else class="redeem-secondary">{{ t('admin.redeem.selectGroupPlaceholder') }}</span>
              </template>
              <template #option="{ option, selected }">
                <GroupOptionItem :tag="(option as GroupOption).tag" :tag-color="(option as GroupOption).tag_color"
                  :name="option.label" :platform="(option as GroupOption).platform"
                  :subscription-type="(option as GroupOption).subscriptionType" :rate-multiplier="(option as GroupOption).rate"
                  :description="(option as GroupOption).description" :selected="selected" />
              </template>
            </PSelect>
          </PFormField>
          <PFormField v-slot="field" :label="t('admin.redeem.validityDays')" required>
            <PNumberInput :id="field.controlId" v-model="generateForm.validity_days" :min="1" :max="36500" :precision="0" required />
          </PFormField>
        </template>
        <div v-if="generateForm.type !== 'invitation'" data-test="single-use-option" class="redeem-option w-full min-w-0">
          <PCheckbox v-model="generateForm.single_use_per_user" data-test="single-use-per-user"
            :label="t('admin.redeem.singleUsePerUser')">
            <template #description>{{ t('admin.redeem.singleUsePerUserHint') }}</template>
          </PCheckbox>
        </div>
        <div v-if="generateForm.type === 'balance'" data-test="threshold-exempt-option" class="redeem-option w-full min-w-0">
          <PCheckbox v-model="generateForm.threshold_exempt" data-test="threshold-exempt" :label="t('admin.redeem.giftCredit')">
            <template #description><span data-test="threshold-exempt-copy" class="min-w-0">{{ t('admin.redeem.giftCreditHint') }}</span></template>
          </PCheckbox>
        </div>
        <PFormField :label="t('admin.redeem.codeExpiry')">
          <PSegmentedControl v-model="generateForm.expiry_option" :label="t('admin.redeem.codeExpiry')"
            :options="redeemCodeExpiryOptions" class="redeem-expiry-options" />
        </PFormField>
        <PFormField v-if="generateForm.expiry_option === 'custom'" v-slot="field" :label="t('admin.redeem.customExpiryDays')" required>
          <PNumberInput :id="field.controlId" v-model="generateForm.custom_expiry_days" :min="1" :max="3650" :precision="0"
            :placeholder="t('admin.redeem.customExpiryDays')" required />
        </PFormField>
        <PFormField v-slot="field" :label="t('admin.redeem.count')" required>
          <PNumberInput :id="field.controlId" v-model="generateForm.count" :min="1" :max="100" :precision="0" required />
        </PFormField>
      </form>
      <template #footer>
        <div class="redeem-dialog-actions">
          <PButton :disabled="generating" @click="showGenerateDialog = false">{{ t('common.cancel') }}</PButton>
          <PButton type="submit" form="generate-redeem-codes" :loading="generating" variant="primary">
            {{ generating ? t('admin.redeem.generating') : t('admin.redeem.generate') }}
          </PButton>
        </div>
      </template>
    </PDialog>

    <PDialog :open="showBatchUpdateDialog" :title="t('admin.redeem.batchUpdateTitle')"
      :description="t('admin.redeem.selectedCount', { count: selectedCount })" :close-label="t('common.close')"
      :dismissible="!batchUpdating" :close-on-backdrop="!batchUpdating" @close="closeBatchUpdateDialog">
      <form id="batch-update-redeem-codes" data-test="batch-update-form" class="redeem-form" @submit.prevent="handleBatchUpdate">
        <div class="redeem-batch-field">
          <PCheckbox data-test="batch-field-status" v-model="batchUpdateForm.update_status" :label="t('admin.redeem.batchFields.status')" />
          <PSelect v-if="batchUpdateForm.update_status" v-model="batchUpdateForm.status" data-test="batch-status-select"
            :label="t('admin.redeem.batchFields.status')" :options="batchStatusOptions" />
        </div>
        <div class="redeem-batch-field">
          <PCheckbox v-model="batchUpdateForm.update_expires_at" :label="t('admin.redeem.batchFields.expiresAt')" />
          <template v-if="batchUpdateForm.update_expires_at">
            <PSelect v-model="batchUpdateForm.expires_mode" :label="t('admin.redeem.batchFields.expiresAt')" :options="batchExpiryModeOptions" />
            <PFormField v-if="batchUpdateForm.expires_mode === 'custom'" v-slot="field" :label="t('admin.redeem.customExpiry')"
              :help="t('admin.redeem.localTimeZoneHint', { timezone: browserTimeZone })">
              <PInput :id="field.controlId" v-model="batchUpdateForm.expires_at_local" type="datetime-local" :aria-describedby="field.describedBy" />
            </PFormField>
          </template>
        </div>
        <div class="redeem-batch-field">
          <PCheckbox data-test="batch-field-notes" v-model="batchUpdateForm.update_notes" :label="t('admin.redeem.batchFields.notes')" />
          <PTextarea v-if="batchUpdateForm.update_notes" data-test="batch-notes-input" v-model="batchUpdateForm.notes" :rows="3"
            :aria-label="t('admin.redeem.batchFields.notes')" :placeholder="t('admin.redeem.batchNotesPlaceholder')" />
        </div>
        <div class="redeem-batch-field">
          <PCheckbox v-model="batchUpdateForm.update_group_id" :label="t('admin.redeem.batchFields.group')" />
          <PSelect v-if="batchUpdateForm.update_group_id" v-model="batchGroupSelection" :options="batchGroupOptions"
            :label="t('admin.redeem.selectGroupPlaceholder')" :placeholder="t('admin.redeem.selectGroupPlaceholder')" />
        </div>
      </form>
      <template #footer>
        <div class="redeem-dialog-actions">
          <PButton :disabled="batchUpdating" @click="closeBatchUpdateDialog">{{ t('common.cancel') }}</PButton>
          <PButton data-test="batch-update-submit" type="submit" form="batch-update-redeem-codes"
            :loading="batchUpdating" variant="primary">
            {{ batchUpdating ? t('common.submitting') : t('admin.redeem.batchUpdate') }}
          </PButton>
        </div>
      </template>
    </PDialog>

    <PDialog :open="showResultDialog" :title="t('admin.redeem.generatedSuccessfully')" width="wide"
      :description="t('admin.redeem.codesCreated', { count: generatedCodes.length })" :close-label="t('common.close')" @close="closeResultDialog">
      <div class="redeem-form">
        <PBadge v-if="generatedHasGiftCredit" data-test="generated-result-gift-badge">{{ t('admin.redeem.giftBadge') }}</PBadge>
        <PTextarea :model-value="generatedCodesText" readonly :aria-label="t('admin.redeem.generatedSuccessfully')"
          :style="{ height: textareaHeight }" class="redeem-generated-codes" />
      </div>
      <template #footer>
        <div class="redeem-dialog-actions">
          <PButton @click="copyGeneratedCodes">
            <template #leading><PIcon :name="copiedAll ? 'check' : 'copy'" size="small" /></template>
            {{ copiedAll ? t('admin.redeem.copied') : t('admin.redeem.copyAll') }}
          </PButton>
          <PButton @click="downloadGeneratedCodes" variant="primary">
            <template #leading><PIcon name="download" size="small" /></template>{{ t('admin.redeem.download') }}
          </PButton>
        </div>
      </template>
    </PDialog>
  </AppLayout>
</template>

<script setup lang="ts">
import {
  PBadge, PButton, PCheckbox, PDialog, PFormField, PIcon, PIconButton, PInlineAlert,
  PInput, PNumberInput, PPageHeader, PSearchInput, PSegmentedControl, PSelect, PTextarea
} from '@/components/passion'
import { ref, reactive, computed, onMounted, onUnmounted, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores/app'
import { useClipboard } from '@/composables/useClipboard'
import { useTableSelection } from '@/composables/useTableSelection'
import { getPersistedPageSize } from '@/composables/usePersistedPageSize'
import { adminAPI } from '@/api/admin'
import {
  formatDateTime,
  getBrowserTimeZone,
  parseDateTimeLocalInput
} from '@/utils/format'
import type {
  RedeemCode,
  RedeemCodeType,
  Group,
  GroupPlatform,
  SubscriptionType,
  BatchUpdateRedeemCodeFields
} from '@/types'
import type { Column } from '@/components/common/types'
import AppLayout from '@/components/layout/AppLayout.vue'
import TablePageLayout from '@/components/layout/TablePageLayout.vue'
import DataTable from '@/components/common/DataTable.vue'
import Pagination from '@/components/common/Pagination.vue'
import ConfirmDialog from '@/components/common/ConfirmDialog.vue'
import AdminListToolbar from '@/components/admin/AdminListToolbar.vue'
import GroupBadge from '@/components/common/GroupBadge.vue'
import GroupOptionItem from '@/components/common/GroupOptionItem.vue'

const { t } = useI18n()
const appStore = useAppStore()
const { copyToClipboard: clipboardCopy } = useClipboard()
const browserTimeZone = getBrowserTimeZone()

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

const showGenerateDialog = ref(false)
const showResultDialog = ref(false)
const generatedCodes = ref<RedeemCode[]>([])
const subscriptionGroups = ref<Group[]>([])

// 订阅类型分组选项
const subscriptionGroupOptions = computed(() => {
  return subscriptionGroups.value
    .filter((g) => g.subscription_type === 'subscription')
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
})

const batchGroupOptions = computed(() => [
  { value: 'clear' as const, label: t('admin.redeem.clearGroup') },
  ...subscriptionGroupOptions.value
])

const generatedCodesText = computed(() => {
  return generatedCodes.value.map((code) => code.code).join('\n')
})

const generatedHasGiftCredit = computed(() => {
  return generatedCodes.value.some((code) => code.threshold_exempt)
})

const textareaHeight = computed(() => {
  const lineCount = generatedCodes.value.length
  const lineHeight = 24 // approximate line height in px
  const padding = 24 // top + bottom padding
  const minHeight = 60
  const maxHeight = 240
  const calculatedHeight = Math.min(
    Math.max(lineCount * lineHeight + padding, minHeight),
    maxHeight
  )
  return `${calculatedHeight}px`
})

const copiedAll = ref(false)

const closeResultDialog = () => {
  showResultDialog.value = false
  generatedCodes.value = []
  copiedAll.value = false
}

const copyGeneratedCodes = async () => {
  const success = await clipboardCopy(generatedCodesText.value, t('admin.redeem.copied'))
  if (success) {
    copiedAll.value = true
    setTimeout(() => {
      copiedAll.value = false
    }, 2000)
  }
}

const downloadGeneratedCodes = () => {
  const blob = new Blob([generatedCodesText.value], { type: 'text/plain' })
  const url = window.URL.createObjectURL(blob)
  const link = document.createElement('a')
  link.href = url
  link.download = `redeem-codes-${new Date().toISOString().split('T')[0]}.txt`
  document.body.appendChild(link)
  link.click()
  document.body.removeChild(link)
  window.URL.revokeObjectURL(url)
}

const columns = computed<Column[]>(() => [
  { key: 'code', label: t('admin.redeem.columns.code') },
  { key: 'type', label: t('admin.redeem.columns.type'), sortable: true },
  { key: 'value', label: t('admin.redeem.columns.value'), sortable: true },
  { key: 'status', label: t('admin.redeem.columns.status'), sortable: true },
  { key: 'used_by', label: t('admin.redeem.columns.usedBy') },
  { key: 'used_at', label: t('admin.redeem.columns.usedAt'), sortable: true },
  { key: 'expires_at', label: t('admin.redeem.columns.expiresAt'), sortable: true },
  { key: 'actions', label: t('admin.redeem.columns.actions') }
])

const typeOptions = computed(() => [
  { value: 'balance', label: t('admin.redeem.balance') },
  { value: 'concurrency', label: t('admin.redeem.concurrency') },
  { value: 'subscription', label: t('admin.redeem.subscription') },
  { value: 'invitation', label: t('admin.redeem.invitation') }
])

const filterTypeOptions = computed(() => [
  { value: '', label: t('admin.redeem.allTypes') },
  { value: 'balance', label: t('admin.redeem.balance') },
  { value: 'concurrency', label: t('admin.redeem.concurrency') },
  { value: 'subscription', label: t('admin.redeem.subscription') },
  { value: 'invitation', label: t('admin.redeem.invitation') }
])

const filterStatusOptions = computed(() => [
  { value: '', label: t('admin.redeem.allStatus') },
  { value: 'unused', label: t('admin.redeem.unused') },
  { value: 'used', label: t('admin.redeem.used') },
  { value: 'expired', label: t('admin.redeem.status.expired') },
  { value: 'disabled', label: t('admin.redeem.status.disabled') }
])

const batchStatusOptions = computed(() => [
  { value: 'unused', label: t('admin.redeem.status.unused') },
  { value: 'disabled', label: t('admin.redeem.status.disabled') }
])

const batchExpiryModeOptions = computed(() => [
  { value: 'clear', label: t('admin.redeem.neverExpires') },
  { value: 'custom', label: t('admin.redeem.customExpiry') }
])

const codes = ref<RedeemCode[]>([])
const loading = ref(false)
const generating = ref(false)
const batchUpdating = ref(false)
const searchQuery = ref('')
const filters = reactive({
  type: '',
  status: ''
})
const pagination = reactive({
  page: 1,
  page_size: getPersistedPageSize(),
  total: 0,
  pages: 0
})
const sortState = reactive({
  sort_by: 'id',
  sort_order: 'desc' as 'asc' | 'desc'
})

let abortController: AbortController | null = null

const showDeleteDialog = ref(false)
const showDeleteUnusedDialog = ref(false)
const showBatchUpdateDialog = ref(false)
const deletingCode = ref<RedeemCode | null>(null)
const copiedCode = ref<string | null>(null)

const {
  selectedSet: selectedCodeIds,
  selectedIds: selectedCodeKeyList,
  selectedCount,
  setSelectedIds,
  clear: clearSelectedCodes
} = useTableSelection<RedeemCode>({
  rows: codes,
  getId: (code) => code.id
})

const batchUpdateForm = reactive({
  update_status: false,
  status: 'disabled' as 'unused' | 'disabled',
  update_expires_at: false,
  expires_mode: 'clear' as 'clear' | 'custom',
  expires_at_local: '',
  update_notes: false,
  notes: '',
  update_group_id: false,
  group_id: null as number | null
})

const batchGroupSelection = computed<number | 'clear' | null>({
  get: () => batchUpdateForm.group_id ?? 'clear',
  set: value => { batchUpdateForm.group_id = value === 'clear' ? null : value }
})

type RedeemCodeExpiryOption = 'never' | '1' | '3' | '7' | 'custom'

const redeemCodeExpiryOptions = computed<{ value: RedeemCodeExpiryOption; label: string }[]>(() => [
  { value: 'never', label: t('admin.redeem.neverExpires') },
  { value: '1', label: t('admin.redeem.expiryPresetDays', { days: 1 }) },
  { value: '3', label: t('admin.redeem.expiryPresetDays', { days: 3 }) },
  { value: '7', label: t('admin.redeem.expiryPresetDays', { days: 7 }) },
  { value: 'custom', label: t('admin.redeem.customExpiry') }
])

const generateForm = reactive({
  type: 'balance' as RedeemCodeType,
  value: 10,
  count: 1,
  group_id: null as number | null,
  validity_days: 30,
  expiry_option: 'never' as RedeemCodeExpiryOption,
  custom_expiry_days: 7,
  single_use_per_user: false,
  threshold_exempt: false
})

// 监听类型变化，邀请码类型时自动设置 value 为 0
watch(
  () => generateForm.type,
  (newType) => {
    if (newType === 'invitation') {
      generateForm.value = 0
      generateForm.single_use_per_user = false
    } else if (generateForm.value === 0) {
      generateForm.value = 10
    }
    if (newType !== 'balance') {
      generateForm.threshold_exempt = false
    }
  }
)

const buildRedeemQueryFilters = () => ({
  type: (filters.type || undefined) as RedeemCodeType | undefined,
  status: (filters.status || undefined) as 'used' | 'expired' | 'unused' | 'disabled' | undefined,
  search: searchQuery.value || undefined,
  sort_by: sortState.sort_by,
  sort_order: sortState.sort_order
})

const loadCodes = async () => {
  if (abortController) {
    abortController.abort()
  }
  const currentController = new AbortController()
  abortController = currentController
  loading.value = true
  try {
    const response = await adminAPI.redeem.list(
      pagination.page,
      pagination.page_size,
      buildRedeemQueryFilters(),
      {
        signal: currentController.signal
      }
    )
    if (currentController.signal.aborted) {
      return
    }
    codes.value = response.items
    pagination.total = response.total
    pagination.pages = response.pages
  } catch (error: any) {
    if (
      currentController.signal.aborted ||
      error?.name === 'AbortError' ||
      error?.code === 'ERR_CANCELED'
    ) {
      return
    }
    appStore.showError(t('admin.redeem.failedToLoad'))
    console.error('Error loading redeem codes:', error)
  } finally {
    if (abortController === currentController && !currentController.signal.aborted) {
      loading.value = false
      abortController = null
    }
  }
}

let searchTimeout: ReturnType<typeof setTimeout>
const handleSearch = () => {
  clearTimeout(searchTimeout)
  searchTimeout = setTimeout(() => {
    pagination.page = 1
    loadCodes()
  }, 300)
}

const handlePageChange = (page: number) => {
  pagination.page = page
  loadCodes()
}

const handlePageSizeChange = (pageSize: number) => {
  pagination.page_size = pageSize
  pagination.page = 1
  loadCodes()
}

const handleSort = (key: string, order: 'asc' | 'desc') => {
  sortState.sort_by = key
  sortState.sort_order = order
  pagination.page = 1
  loadCodes()
}

const handleSelectedCodeKeysChange = (keys: Array<string | number>) => {
  setSelectedIds(
    keys
      .map((key) => Number(key))
      .filter((key) => Number.isFinite(key))
  )
}

const getRedeemCodeExpiresInDays = () => {
  if (generateForm.expiry_option === 'never') {
    return undefined
  }
  if (generateForm.expiry_option === 'custom') {
    if (
      !Number.isFinite(generateForm.custom_expiry_days) ||
      generateForm.custom_expiry_days < 1
    ) {
      return null
    }
    return Math.floor(generateForm.custom_expiry_days)
  }
  return Number(generateForm.expiry_option)
}

const toDatetimeLocalInputValue = (date: Date) => {
  const pad = (value: number) => String(value).padStart(2, '0')
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}T${pad(
    date.getHours()
  )}:${pad(date.getMinutes())}`
}

const resetBatchUpdateForm = () => {
  batchUpdateForm.update_status = false
  batchUpdateForm.status = 'disabled'
  batchUpdateForm.update_expires_at = false
  batchUpdateForm.expires_mode = 'clear'
  batchUpdateForm.expires_at_local = toDatetimeLocalInputValue(
    new Date(Date.now() + 24 * 60 * 60 * 1000)
  )
  batchUpdateForm.update_notes = false
  batchUpdateForm.notes = ''
  batchUpdateForm.update_group_id = false
  batchUpdateForm.group_id = null
}

const openBatchUpdateDialog = () => {
  if (selectedCount.value === 0) {
    appStore.showInfo(t('admin.redeem.selectCodesFirst'))
    return
  }
  resetBatchUpdateForm()
  showBatchUpdateDialog.value = true
}

const closeBatchUpdateDialog = () => {
  showBatchUpdateDialog.value = false
}

const buildBatchUpdateFields = (): BatchUpdateRedeemCodeFields | null => {
  const fields: BatchUpdateRedeemCodeFields = {}

  if (batchUpdateForm.update_status) {
    fields.status = batchUpdateForm.status
  }
  if (batchUpdateForm.update_expires_at) {
    if (batchUpdateForm.expires_mode === 'clear') {
      fields.expires_at = null
    } else {
      const expiresAt = parseDateTimeLocalInput(batchUpdateForm.expires_at_local)
      if (expiresAt === null) {
        appStore.showError(t('admin.redeem.expiryDateRequired'))
        return null
      }
      fields.expires_at = new Date(expiresAt * 1000).toISOString()
    }
  }
  if (batchUpdateForm.update_notes) {
    fields.notes = batchUpdateForm.notes
  }
  if (batchUpdateForm.update_group_id) {
    fields.group_id =
      batchUpdateForm.group_id == null ? null : Number(batchUpdateForm.group_id)
  }

  return Object.keys(fields).length > 0 ? fields : null
}

const handleGenerateCodes = async () => {
  // 订阅类型必须选择分组
  if (generateForm.type === 'subscription' && !generateForm.group_id) {
    appStore.showError(t('admin.redeem.groupRequired'))
    return
  }

  const expiresInDays = getRedeemCodeExpiresInDays()
  if (expiresInDays === null) {
    appStore.showError(t('admin.redeem.expiryDaysRequired'))
    return
  }

  generating.value = true
  try {
    const result = await adminAPI.redeem.generate(
      generateForm.count,
      generateForm.type,
      generateForm.value,
      generateForm.type === 'subscription' ? generateForm.group_id : undefined,
      generateForm.type === 'subscription' ? generateForm.validity_days : undefined,
      expiresInDays,
      generateForm.single_use_per_user,
      generateForm.threshold_exempt
    )
    showGenerateDialog.value = false
    generatedCodes.value = result
    showResultDialog.value = true
    // 重置表单
    generateForm.group_id = null
    generateForm.validity_days = 30
    generateForm.expiry_option = 'never'
    generateForm.custom_expiry_days = 7
    generateForm.single_use_per_user = false
    generateForm.threshold_exempt = false
    loadCodes()
  } catch (error: any) {
    appStore.showError(error.response?.data?.detail || t('admin.redeem.failedToGenerate'))
    console.error('Error generating codes:', error)
  } finally {
    generating.value = false
  }
}

const copyToClipboard = async (text: string) => {
  const success = await clipboardCopy(text, t('admin.redeem.copied'))
  if (success) {
    copiedCode.value = text
    setTimeout(() => {
      copiedCode.value = null
    }, 2000)
  }
}

const handleExportCodes = async () => {
  try {
    const blob = await adminAPI.redeem.exportCodes(buildRedeemQueryFilters())

    // Create download link
    const url = window.URL.createObjectURL(blob)
    const link = document.createElement('a')
    link.href = url
    link.download = `redeem-codes-${new Date().toISOString().split('T')[0]}.csv`
    document.body.appendChild(link)
    link.click()
    document.body.removeChild(link)
    window.URL.revokeObjectURL(url)

    appStore.showSuccess(t('admin.redeem.codesExported'))
  } catch (error: any) {
    appStore.showError(error.response?.data?.detail || t('admin.redeem.failedToExport'))
    console.error('Error exporting codes:', error)
  }
}

const handleDelete = (code: RedeemCode) => {
  deletingCode.value = code
  showDeleteDialog.value = true
}

const confirmDelete = async () => {
  if (!deletingCode.value) return

  try {
    await adminAPI.redeem.delete(deletingCode.value.id)
    appStore.showSuccess(t('admin.redeem.codeDeleted'))
    showDeleteDialog.value = false
    deletingCode.value = null
    loadCodes()
  } catch (error: any) {
    appStore.showError(error.response?.data?.detail || t('admin.redeem.failedToDelete'))
    console.error('Error deleting code:', error)
  }
}

const confirmDeleteUnused = async () => {
  try {
    // Get all unused codes and delete them
    const unusedCodesResponse = await adminAPI.redeem.list(1, 1000, { status: 'unused' })
    const unusedCodeIds = unusedCodesResponse.items.map((code) => code.id)

    if (unusedCodeIds.length === 0) {
      appStore.showInfo(t('admin.redeem.noUnusedCodes'))
      showDeleteUnusedDialog.value = false
      return
    }

    const result = await adminAPI.redeem.batchDelete(unusedCodeIds)
    appStore.showSuccess(t('admin.redeem.codesDeleted', { count: result.deleted }))
    showDeleteUnusedDialog.value = false
    loadCodes()
  } catch (error: any) {
    appStore.showError(error.response?.data?.detail || t('admin.redeem.failedToDeleteUnused'))
    console.error('Error deleting unused codes:', error)
  }
}

const handleBatchUpdate = async () => {
  const ids = Array.from(selectedCodeIds.value)
  if (ids.length === 0) {
    appStore.showInfo(t('admin.redeem.selectCodesFirst'))
    return
  }

  const hasSelectedFields =
    batchUpdateForm.update_status ||
    batchUpdateForm.update_expires_at ||
    batchUpdateForm.update_notes ||
    batchUpdateForm.update_group_id
  if (!hasSelectedFields) {
    appStore.showError(t('admin.redeem.noBatchFieldsSelected'))
    return
  }

  const fields = buildBatchUpdateFields()
  if (!fields) {
    return
  }

  batchUpdating.value = true
  try {
    const result = await adminAPI.redeem.batchUpdate(ids, fields)
    appStore.showSuccess(t('admin.redeem.batchUpdateSuccess', { count: result.updated }))
    showBatchUpdateDialog.value = false
    clearSelectedCodes()
    loadCodes()
  } catch (error: any) {
    appStore.showError(error.response?.data?.detail || t('admin.redeem.failedToBatchUpdate'))
    console.error('Error batch updating codes:', error)
  } finally {
    batchUpdating.value = false
  }
}

// 加载订阅类型分组
const loadSubscriptionGroups = async () => {
  try {
    const groups = await adminAPI.groups.getAll()
    subscriptionGroups.value = groups
  } catch (error) {
    console.error('Error loading subscription groups:', error)
  }
}

onMounted(() => {
  loadCodes()
  loadSubscriptionGroups()
})

onUnmounted(() => {
  clearTimeout(searchTimeout)
  abortController?.abort()
})
</script>

<style scoped>
.redeem-code, .redeem-form, .redeem-batch-field {
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  min-width: 0;
  gap: var(--p-space-8);
}
.redeem-code-identity, .redeem-code-badges, .redeem-selection, .redeem-selection-actions, .redeem-dialog-actions {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: var(--p-space-8);
  min-width: 0;
}
.redeem-code-identity { flex-wrap: nowrap; }
.redeem-code-identity code, .redeem-generated-codes {
  min-width: 0;
  white-space: pre-wrap;
  overflow-wrap: anywhere;
  font: var(--p-type-code);
  color: var(--p-color-text);
}
.redeem-code-identity > button { flex: none; }
.redeem-code-identity .redeem-copied { color: var(--p-color-success); }
.redeem-value { font: var(--p-type-label); font-variant-numeric: tabular-nums; }
.redeem-secondary { font: var(--p-type-caption); color: var(--p-color-text-secondary); overflow-wrap: anywhere; }
.redeem-secondary[data-expired] { color: var(--p-color-danger); }
.redeem-row-actions, .redeem-dialog-actions { display: flex; justify-content: flex-end; }
.redeem-dialog-actions, .redeem-generated-codes { width: 100%; }
.redeem-generated-codes { min-height: 6rem; }
.redeem-form > .p-badge { justify-self: start; }
.redeem-selection {
  justify-content: space-between;
  padding-block: var(--p-space-12);
  border-bottom: 1px solid var(--p-color-border-subtle);
  font: var(--p-type-label);
}
.redeem-form { gap: var(--p-space-16); }
.redeem-batch-field + .redeem-batch-field {
  border-top: 1px solid var(--p-color-border-subtle);
  padding-top: var(--p-space-16);
}
.redeem-expiry-options { display: grid; grid-template-columns: 1.5fr repeat(3, 1fr) 1.5fr; }
.redeem-expiry-options :deep(span) { padding-inline: var(--p-space-4); text-align: center; overflow-wrap: anywhere; }
@media (max-width: 767px) {
  .redeem-expiry-options { grid-template-columns: repeat(3, minmax(0, 1fr)); }
  .redeem-expiry-options :deep(label:first-child), .redeem-expiry-options :deep(label:last-child) { grid-column: 1 / -1; }
  .redeem-expiry-options :deep(label), .redeem-form :deep(.p-check), .redeem-selection button,
  .redeem-dialog-actions button, .redeem-row-actions button, .redeem-code-identity button { min-height: 44px; }
  .redeem-row-actions button, .redeem-code-identity button { min-width: 44px; }
  .redeem-dialog-actions button { flex: 1 1 auto; }
}
</style>
