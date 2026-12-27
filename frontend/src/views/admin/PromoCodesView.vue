<template>
  <AppLayout>
    <div class="admin-operations space-y-6">
      <TablePageLayout passion>
      <template #filters>
        <div class="admin-toolbar">
          <!-- Left: Search + Filters -->
          <div class="admin-toolbar-group flex-1">
            <div class="relative w-full sm:w-64">
              <Icon
                name="search"
                size="md"
                class="absolute left-3 top-1/2 -translate-y-1/2 text-gray-400 dark:text-gray-500"
              />
              <input
                v-model="searchQuery"
                type="text"
                :placeholder="t('admin.promo.searchCodes')"
                class="input pl-10"
                @input="handleSearch"
              />
            </div>
            <Select passion
              v-model="filters.status"
              :options="filterStatusOptions"
              class="w-36"
              @change="loadCodes"
            />
          </div>

          <!-- Right: Action buttons -->
          <div class="admin-toolbar-group w-full justify-end lg:w-auto lg:flex-none">
            <PIconButton icon="refresh" :label="t('common.refresh')" :loading="loading" @click="loadCodes" />
            <PButton @click="showCreateDialog = true" variant="primary">
              <Icon name="plus" size="md" class="mr-1" />
              {{ t('admin.promo.createCode') }}
            </PButton>
          </div>
        </div>
      </template>

      <template #table>
        <DataTable passion :desktop-breakpoint="1024"
          :columns="columns" :mobile-layout="{ title: 'code', status: 'status', summary: ['bonus_amount', 'usage'] }"
          :data="codes"
          :loading="loading"
          :server-side-sort="true"
          default-sort-key="created_at"
          default-sort-order="desc"
          @sort="handleSort"
        >
          <template #cell-code="{ value }">
            <div class="promo-code-cell">
              <code class="promo-code-value">{{ value }}</code>
              <PIconButton
                size="compact"
                :icon="copiedCode === value ? 'check' : 'copy'"
                :label="copiedCode === value ? t('admin.promo.copied') : t('keys.copyToClipboard')"
                :class="{ 'promo-code-copied': copiedCode === value }"
                @click="copyToClipboard(value)"
              />
            </div>
          </template>

          <template #cell-bonus_amount="{ value }">
            <span class="promo-money">${{ value.toFixed(2) }}</span>
          </template>

          <template #cell-usage="{ row }">
            <span class="promo-usage-count">{{ row.used_count }} / {{ row.max_uses === 0 ? '∞' : row.max_uses }}</span>
          </template>

          <template #cell-status="{ value, row }">
            <PBadge :tone="getStatusTone(value, row)">{{ getStatusLabel(value, row) }}</PBadge>
          </template>

          <template #cell-expires_at="{ value }">
            <span class="promo-secondary-value">{{ value ? formatDateTime(value) : t('admin.promo.neverExpires') }}</span>
          </template>

          <template #cell-created_at="{ value }">
            <span class="promo-secondary-value">{{ formatDateTime(value) }}</span>
          </template>

          <template #cell-actions="{ row }">
            <div class="promo-row-actions">
              <PIconButton size="compact" icon="link" :label="t('admin.promo.copyRegisterLink')" @click="copyRegisterLink(row)" />
              <PIconButton size="compact" icon="eye" :label="t('admin.promo.viewUsages')" @click="handleViewUsages(row)" />
              <PIconButton size="compact" icon="edit" :label="t('common.edit')" @click="handleEdit(row)" />
              <PIconButton size="compact" icon="trash" :label="t('common.delete')" @click="handleDelete(row)" />
            </div>
          </template>
        </DataTable>
      </template>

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

    <!-- Create Dialog -->
    <PDialog
      :open="showCreateDialog"
      :title="t('admin.promo.createCode')"
      :close-label="t('common.close')"
      @close="showCreateDialog = false"
    >
      <form id="create-promo-form" class="promo-form" @submit.prevent="handleCreate">
        <PFormField v-slot="field" :label="t('admin.promo.code')" :help="t('admin.promo.autoGenerate')">
          <PInput :id="field.controlId" :aria-describedby="field.describedBy" v-model="createForm.code" class="font-mono uppercase" :placeholder="t('admin.promo.codePlaceholder')" />
        </PFormField>
        <PFormField v-slot="field" :label="t('admin.promo.bonusAmount')" required>
          <PNumberInput :id="field.controlId" v-model="createForm.bonus_amount" :step="0.01" :precision="2" :min="0" required />
        </PFormField>
        <PFormField v-slot="field" :label="t('admin.promo.maxUses')" :help="t('admin.promo.zeroUnlimited')">
          <PNumberInput :id="field.controlId" :aria-describedby="field.describedBy" v-model="createForm.max_uses" :min="0" :precision="0" />
        </PFormField>
        <PFormField v-slot="field" :label="t('admin.promo.expiresAt')" :help="t('common.optional')">
          <PInput :id="field.controlId" :aria-describedby="field.describedBy" v-model="createForm.expires_at_str" type="datetime-local" />
        </PFormField>
        <PFormField v-slot="field" :label="t('admin.promo.notes')" :help="t('common.optional')">
          <PTextarea :id="field.controlId" :aria-describedby="field.describedBy" v-model="createForm.notes" :rows="2" :placeholder="t('admin.promo.notesPlaceholder')" />
        </PFormField>
      </form>
      <template #footer>
        <div class="flex justify-end gap-3">
          <PButton type="button" @click="showCreateDialog = false">
            {{ t('common.cancel') }}
          </PButton>
          <PButton type="submit" form="create-promo-form" :disabled="creating" variant="primary">
            {{ creating ? t('common.creating') : t('common.create') }}
          </PButton>
        </div>
      </template>
    </PDialog>

    <!-- Edit Dialog -->
    <PDialog
      :open="showEditDialog"
      :title="t('admin.promo.editCode')"
      :close-label="t('common.close')"
      @close="closeEditDialog"
    >
      <form id="edit-promo-form" class="promo-form" @submit.prevent="handleUpdate">
        <PFormField v-slot="field" :label="t('admin.promo.code')">
          <PInput :id="field.controlId" v-model="editForm.code" class="font-mono uppercase" />
        </PFormField>
        <PFormField v-slot="field" :label="t('admin.promo.bonusAmount')" required>
          <PNumberInput :id="field.controlId" v-model="editForm.bonus_amount" :step="0.01" :precision="2" :min="0" required />
        </PFormField>
        <PFormField v-slot="field" :label="t('admin.promo.maxUses')" :help="t('admin.promo.zeroUnlimited')">
          <PNumberInput :id="field.controlId" :aria-describedby="field.describedBy" v-model="editForm.max_uses" :min="0" :precision="0" />
        </PFormField>
        <PFormField v-slot="field" :label="t('admin.promo.status')">
          <PSelect :id="field.controlId" v-model="editForm.status" :label="t('admin.promo.status')" :options="statusOptions" />
        </PFormField>
        <PFormField v-slot="field" :label="t('admin.promo.expiresAt')" :help="t('common.optional')">
          <PInput :id="field.controlId" :aria-describedby="field.describedBy" v-model="editForm.expires_at_str" type="datetime-local" />
        </PFormField>
        <PFormField v-slot="field" :label="t('admin.promo.notes')" :help="t('common.optional')">
          <PTextarea :id="field.controlId" :aria-describedby="field.describedBy" v-model="editForm.notes" :rows="2" />
        </PFormField>
      </form>
      <template #footer>
        <div class="flex justify-end gap-3">
          <PButton type="button" @click="closeEditDialog">
            {{ t('common.cancel') }}
          </PButton>
          <PButton type="submit" form="edit-promo-form" :disabled="updating" variant="primary">
            {{ updating ? t('common.saving') : t('common.save') }}
          </PButton>
        </div>
      </template>
    </PDialog>

    <!-- Usages Dialog -->
    <PDialog
      :open="showUsagesDialog"
      :title="t('admin.promo.usageRecords')"
      width="wide"
      :close-label="t('common.close')"
      @close="showUsagesDialog = false"
    >
      <div v-if="usagesLoading" class="promo-usage-loading" role="status">
        <PSpinner :label="t('common.loading')" />
      </div>
      <PEmptyState v-else-if="usages.length === 0" icon="inbox" :title="t('admin.promo.noUsages')" />
      <div v-else class="promo-usage-list">
        <div
          v-for="usage in usages"
          :key="usage.id"
          class="promo-usage-row"
        >
          <div class="promo-usage-identity">
            <PIcon name="user" size="small" />
            <div><strong>{{ usage.user?.email || t('admin.promo.userPrefix', { id: usage.user_id }) }}</strong><span>{{ formatDateTime(usage.used_at) }}</span></div>
          </div>
          <strong class="promo-usage-amount">+${{ usage.bonus_amount.toFixed(2) }}</strong>
        </div>
        <!-- Usages Pagination -->
        <div v-if="usagesTotal > usagesPageSize" class="mt-4">
          <Pagination passion
            :page="usagesPage"
            :total="usagesTotal"
            :page-size="usagesPageSize"
            @update:page="handleUsagesPageChange"
            @update:page-size="(size: number) => { usagesPageSize = size; usagesPage = 1; loadUsages() }"
          />
        </div>
      </div>
      <template #footer>
        <div class="flex justify-end">
          <PButton type="button" @click="showUsagesDialog = false">
            {{ t('common.close') }}
          </PButton>
        </div>
      </template>
    </PDialog>

    <!-- Delete Confirmation Dialog -->
    <ConfirmDialog
      :show="showDeleteDialog"
      :title="t('admin.promo.deleteCode')"
      :message="t('admin.promo.deleteCodeConfirm')"
      :confirm-text="t('common.delete')"
      :cancel-text="t('common.cancel')"
      danger
      @confirm="confirmDelete"
      @cancel="showDeleteDialog = false"
    />
  </AppLayout>
</template>

<script setup lang="ts">
import {
  PBadge,
  PButton,
  PDialog,
  PEmptyState,
  PFormField,
  PIcon,
  PIconButton,
  PInput,
  PNumberInput,
  PSelect,
  PSpinner,
  PTextarea,
} from '@/components/passion'
import { ref, reactive, computed, onMounted, onUnmounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores/app'
import { useClipboard } from '@/composables/useClipboard'
import { getPersistedPageSize } from '@/composables/usePersistedPageSize'
import { adminAPI } from '@/api/admin'
import { formatDateTime, formatDateTimeLocalInput } from '@/utils/format'
import type { PromoCode, PromoCodeUsage } from '@/types'
import type { Column } from '@/components/common/types'
import AppLayout from '@/components/layout/AppLayout.vue'
import TablePageLayout from '@/components/layout/TablePageLayout.vue'
import DataTable from '@/components/common/DataTable.vue'
import Pagination from '@/components/common/Pagination.vue'
import ConfirmDialog from '@/components/common/ConfirmDialog.vue'
import Select from '@/components/common/Select.vue'
import Icon from '@/components/icons/Icon.vue'

const { t } = useI18n()
const appStore = useAppStore()
const { copyToClipboard: clipboardCopy } = useClipboard()

// State
const codes = ref<PromoCode[]>([])
const loading = ref(false)
const creating = ref(false)
const updating = ref(false)
const searchQuery = ref('')
const copiedCode = ref<string | null>(null)

const filters = reactive({
  status: ''
})

const pagination = reactive({
  page: 1,
  page_size: getPersistedPageSize(),
  total: 0
})
const sortState = reactive({
  sort_by: 'created_at',
  sort_order: 'desc' as 'asc' | 'desc'
})

// Dialogs
const showCreateDialog = ref(false)
const showEditDialog = ref(false)
const showDeleteDialog = ref(false)
const showUsagesDialog = ref(false)

const editingCode = ref<PromoCode | null>(null)
const deletingCode = ref<PromoCode | null>(null)

// Usages
const usages = ref<PromoCodeUsage[]>([])
const usagesLoading = ref(false)
const currentViewingCode = ref<PromoCode | null>(null)
const usagesPage = ref(1)
const usagesPageSize = ref(20)
const usagesTotal = ref(0)

// Forms
const createForm = reactive({
  code: '',
  bonus_amount: 1,
  max_uses: 0,
  expires_at_str: '',
  notes: ''
})

const editForm = reactive({
  code: '',
  bonus_amount: 0,
  max_uses: 0,
  status: 'active' as 'active' | 'disabled',
  expires_at_str: '',
  notes: ''
})

// Options
const filterStatusOptions = computed(() => [
  { value: '', label: t('admin.promo.allStatus') },
  { value: 'active', label: t('admin.promo.statusActive') },
  { value: 'disabled', label: t('admin.promo.statusDisabled') }
])

const statusOptions = computed(() => [
  { value: 'active', label: t('admin.promo.statusActive') },
  { value: 'disabled', label: t('admin.promo.statusDisabled') }
])

const columns = computed<Column[]>(() => [
  { key: 'code', label: t('admin.promo.columns.code') },
  { key: 'bonus_amount', label: t('admin.promo.columns.bonusAmount'), sortable: true },
  { key: 'usage', label: t('admin.promo.columns.usage') },
  { key: 'status', label: t('admin.promo.columns.status'), sortable: true },
  { key: 'expires_at', label: t('admin.promo.columns.expiresAt'), sortable: true },
  { key: 'created_at', label: t('admin.promo.columns.createdAt'), sortable: true },
  { key: 'actions', label: t('admin.promo.columns.actions') }
])

// Helpers
const getStatusTone = (status: string, row: PromoCode): 'danger' | 'neutral' | 'success' => {
  if (row.expires_at && new Date(row.expires_at) < new Date()) {
    return 'danger'
  }
  if (row.max_uses > 0 && row.used_count >= row.max_uses) {
    return 'neutral'
  }
  return status === 'active' ? 'success' : 'neutral'
}

const getStatusLabel = (status: string, row: PromoCode) => {
  if (row.expires_at && new Date(row.expires_at) < new Date()) {
    return t('admin.promo.statusExpired')
  }
  if (row.max_uses > 0 && row.used_count >= row.max_uses) {
    return t('admin.promo.statusMaxUsed')
  }
  return status === 'active' ? t('admin.promo.statusActive') : t('admin.promo.statusDisabled')
}

// API calls
let abortController: AbortController | null = null

const loadCodes = async () => {
  if (abortController) {
    abortController.abort()
  }
  const currentController = new AbortController()
  abortController = currentController
  loading.value = true

  try {
    const response = await adminAPI.promo.list(
      pagination.page,
      pagination.page_size,
      {
        status: filters.status || undefined,
        search: searchQuery.value || undefined,
        sort_by: sortState.sort_by,
        sort_order: sortState.sort_order
      },
      { signal: currentController.signal }
    )
    if (currentController.signal.aborted || abortController !== currentController) return

    codes.value = response.items
    pagination.total = response.total
  } catch (error: any) {
    if (
      currentController.signal.aborted ||
      abortController !== currentController ||
      error?.name === 'AbortError' ||
      error?.code === 'ERR_CANCELED'
    ) {
      return
    }
    appStore.showError(t('admin.promo.failedToLoad'))
    console.error('Error loading promo codes:', error)
  } finally {
    if (abortController === currentController) {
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

const copyToClipboard = async (text: string) => {
  const success = await clipboardCopy(text, t('admin.promo.copied'))
  if (success) {
    copiedCode.value = text
    setTimeout(() => {
      copiedCode.value = null
    }, 2000)
  }
}

// Create
const handleCreate = async () => {
  creating.value = true
  try {
    await adminAPI.promo.create({
      code: createForm.code || undefined,
      bonus_amount: createForm.bonus_amount,
      max_uses: createForm.max_uses,
      expires_at: createForm.expires_at_str ? Math.floor(new Date(createForm.expires_at_str).getTime() / 1000) : undefined,
      notes: createForm.notes || undefined
    })
    appStore.showSuccess(t('admin.promo.codeCreated'))
    showCreateDialog.value = false
    resetCreateForm()
    loadCodes()
  } catch (error: any) {
    appStore.showError(error.response?.data?.detail || t('admin.promo.failedToCreate'))
  } finally {
    creating.value = false
  }
}

const resetCreateForm = () => {
  createForm.code = ''
  createForm.bonus_amount = 1
  createForm.max_uses = 0
  createForm.expires_at_str = ''
  createForm.notes = ''
}

// Edit
const handleEdit = (code: PromoCode) => {
  editingCode.value = code
  editForm.code = code.code
  editForm.bonus_amount = code.bonus_amount
  editForm.max_uses = code.max_uses
  editForm.status = code.status
  editForm.expires_at_str = code.expires_at
    ? formatDateTimeLocalInput(Math.floor(new Date(code.expires_at).getTime() / 1000))
    : ''
  editForm.notes = code.notes || ''
  showEditDialog.value = true
}

const closeEditDialog = () => {
  showEditDialog.value = false
  editingCode.value = null
}

const handleUpdate = async () => {
  if (!editingCode.value) return

  updating.value = true
  try {
    await adminAPI.promo.update(editingCode.value.id, {
      code: editForm.code,
      bonus_amount: editForm.bonus_amount,
      max_uses: editForm.max_uses,
      status: editForm.status,
      expires_at: editForm.expires_at_str ? Math.floor(new Date(editForm.expires_at_str).getTime() / 1000) : 0,
      notes: editForm.notes
    })
    appStore.showSuccess(t('admin.promo.codeUpdated'))
    closeEditDialog()
    loadCodes()
  } catch (error: any) {
    appStore.showError(error.response?.data?.detail || t('admin.promo.failedToUpdate'))
  } finally {
    updating.value = false
  }
}

// Copy Register Link
const copyRegisterLink = async (code: PromoCode) => {
  const baseUrl = window.location.origin
  const registerLink = `${baseUrl}/register?promo=${encodeURIComponent(code.code)}`

  try {
    await navigator.clipboard.writeText(registerLink)
    appStore.showSuccess(t('admin.promo.registerLinkCopied'))
  } catch (error) {
    // Fallback for older browsers
    const textArea = document.createElement('textarea')
    textArea.value = registerLink
    document.body.appendChild(textArea)
    textArea.select()
    document.execCommand('copy')
    document.body.removeChild(textArea)
    appStore.showSuccess(t('admin.promo.registerLinkCopied'))
  }
}

// Delete
const handleDelete = (code: PromoCode) => {
  deletingCode.value = code
  showDeleteDialog.value = true
}

const confirmDelete = async () => {
  if (!deletingCode.value) return

  try {
    await adminAPI.promo.delete(deletingCode.value.id)
    appStore.showSuccess(t('admin.promo.codeDeleted'))
    showDeleteDialog.value = false
    deletingCode.value = null
    loadCodes()
  } catch (error: any) {
    appStore.showError(error.response?.data?.detail || t('admin.promo.failedToDelete'))
  }
}

// View Usages
const handleViewUsages = async (code: PromoCode) => {
  currentViewingCode.value = code
  showUsagesDialog.value = true
  usagesPage.value = 1
  await loadUsages()
}

const loadUsages = async () => {
  if (!currentViewingCode.value) return
  usagesLoading.value = true
  usages.value = []

  try {
    const response = await adminAPI.promo.getUsages(
      currentViewingCode.value.id,
      usagesPage.value,
      usagesPageSize.value
    )
    usages.value = response.items
    usagesTotal.value = response.total
  } catch (error: any) {
    appStore.showError(error.response?.data?.detail || t('admin.promo.failedToLoadUsages'))
  } finally {
    usagesLoading.value = false
  }
}

const handleUsagesPageChange = (page: number) => {
  usagesPage.value = page
  loadUsages()
}

onMounted(() => {
  loadCodes()
})

onUnmounted(() => {
  clearTimeout(searchTimeout)
  abortController?.abort()
})
</script>

<style scoped>
.admin-operations { min-width: 0; }
.promo-code-cell, .promo-row-actions { display: flex; align-items: center; gap: var(--p-space-8); }
.promo-code-cell { min-width: 0; }
.promo-code-value { min-width: 0; overflow-wrap: anywhere; color: var(--p-color-text); font: var(--p-type-code); }
.promo-code-copied { color: var(--p-color-success); }
.promo-money, .promo-usage-count { color: var(--p-color-text); font: var(--p-type-label); font-variant-numeric: tabular-nums; }
.promo-secondary-value { color: var(--p-color-text-secondary); font: var(--p-type-caption); }
.promo-row-actions { justify-content: flex-end; flex-wrap: wrap; }
.promo-form { display: grid; gap: var(--p-space-16); }
.promo-usage-loading { display: grid; min-block-size: 160px; place-items: center; }
.promo-usage-list { display: grid; gap: var(--p-space-8); }
.promo-usage-row { display: flex; align-items: center; justify-content: space-between; gap: var(--p-space-16); min-width: 0; padding: var(--p-space-12); border: 1px solid var(--p-color-border-subtle); border-radius: var(--p-radius-control); background: var(--p-color-surface-muted); }
.promo-usage-identity { display: flex; align-items: center; gap: var(--p-space-12); min-width: 0; }
.promo-usage-identity > .p-icon { flex: none; color: var(--p-color-success); }
.promo-usage-identity > div { display: grid; gap: 2px; min-width: 0; }
.promo-usage-identity strong { overflow-wrap: anywhere; color: var(--p-color-text); font: var(--p-type-label); }
.promo-usage-identity span { color: var(--p-color-text-secondary); font: var(--p-type-caption); }
.promo-usage-amount { flex: none; color: var(--p-color-success); font: var(--p-type-label); font-variant-numeric: tabular-nums; }
@media (max-width: 640px) {
  .promo-row-actions { justify-content: flex-start; }
  .promo-usage-row { align-items: flex-start; flex-wrap: wrap; gap: var(--p-space-8); }
  .promo-usage-amount { max-width: 100%; margin-inline-start: auto; padding-block-start: 2px; overflow-wrap: anywhere; }
}
</style>
