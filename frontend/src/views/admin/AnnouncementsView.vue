<template>
  <AppLayout>
    <div class="admin-operations announcements-workbench space-y-4">
      <TablePageLayout passion>
      <template #header>
        <PPageHeader :title="t('admin.announcements.title')" />
      </template>
      <template #filters>
        <AdminListToolbar inline-filters filter-id="announcement-list-filters" :active-filters="filters.status ? 1 : 0">
          <!-- Left: Search + Filters -->
          <template #search>
            <div class="w-full min-w-0 sm:w-64">
              <PSearchInput
                v-model="searchQuery"
                :label="t('admin.announcements.searchAnnouncements')"
                :clear-label="t('common.clear')"
                :placeholder="t('admin.announcements.searchAnnouncements')"
                @search="handleSearch"
              />
            </div>
          </template>
          <template #filters>
            <PSelect
              :label="t('admin.announcements.allStatus')"
              v-model="filters.status"
              :options="statusFilterOptions"
              :placeholder="t('admin.announcements.allStatus')"
              class="w-40"
              @update:model-value="handleStatusChange"
            />
          </template>

          <!-- Right: Action buttons -->
          <template #actions>
            <PIconButton icon="refresh" :label="t('common.refresh')" :loading="loading" @click="loadAnnouncements" />
            <PButton @click="openCreateDialog" variant="primary">
              <template #leading><PIcon name="plus" /></template>
              {{ t('admin.announcements.createAnnouncement') }}
            </PButton>
          </template>
        </AdminListToolbar>
      </template>

      <template #table>
        <PDataTable :desktop-from="1024"
          :columns="columns"
          :rows="announcements"
          row-key="id"
          :caption="t('admin.announcements.title')"
          mobile-layout="records"
          :sort="tableSort"
          :loading="loading"
          @update:sort="handleSort"
        >
          <template #cell-title="{ value, row, mobile }">
            <div class="min-w-0">
              <div class="flex items-center gap-2">
                <span class="announcement-title" :class="mobile ? 'announcement-mobile-title' : 'truncate'" :title="String(value)">{{ value }}</span>
              </div>
              <div class="announcement-meta mt-1 flex flex-wrap items-center gap-x-2">
                <span>#{{ row.id }}</span>
                <template v-if="mobile">
                  <span aria-hidden="true">·</span>
                  <span>{{ formatDateTime(row.created_at) }}</span>
                </template>
              </div>
            </div>
          </template>

          <template #cell-status="{ value }">
            <PBadge :tone="value === 'active' ? 'success' : value === 'draft' ? 'neutral' : 'warning'">
              {{ statusLabel(value) }}
            </PBadge>
          </template>

          <template #cell-notify_mode="{ row }">
            <PBadge :tone="row.notify_mode === 'popup' ? 'warning' : 'neutral'">
              {{ row.notify_mode === 'popup' ? t('admin.announcements.notifyModeLabels.popup') : t('admin.announcements.notifyModeLabels.silent') }}
            </PBadge>
          </template>

          <template #cell-targeting="{ row }">
            <span class="announcement-detail">
              {{ targetingSummary(row.targeting) }}
            </span>
          </template>

          <template #cell-timeRange="{ row }">
            <div class="announcement-detail">
              <div>
                <span class="font-medium">{{ t('admin.announcements.form.startsAt') }}:</span>
                <span class="ml-1">{{ row.starts_at ? formatDateTime(row.starts_at) : t('admin.announcements.timeImmediate') }}</span>
              </div>
              <div class="mt-0.5">
                <span class="font-medium">{{ t('admin.announcements.form.endsAt') }}:</span>
                <span class="ml-1">{{ row.ends_at ? formatDateTime(row.ends_at) : t('admin.announcements.timeNever') }}</span>
              </div>
            </div>
          </template>

          <template #cell-created_at="{ value }">
            <span class="announcement-meta">{{ formatDateTime(value) }}</span>
          </template>

          <template #cell-actions="{ row }">
            <div class="announcement-actions">
              <PIconButton icon="eye" :label="t('admin.announcements.preview')" @click="openPreview(row)" />
              <PIconButton icon="chartBar" :label="t('admin.announcements.readStatus')" @click="openReadStatus(row)" />
              <PIconButton icon="edit" :label="t('common.edit')" @click="openEditDialog(row)" />
              <PIconButton icon="trash" class="admin-inline-action-danger" :label="t('common.delete')" @click="handleDelete(row)" />
            </div>
          </template>

          <template #empty>
            <PEmptyState illustration="empty" :title="t('empty.noData')" :description="t('admin.announcements.createFirstAnnouncement')">
              <template #action>
                <PButton variant="primary" @click="openCreateDialog">
                  <template #leading><PIcon name="plus" /></template>{{ t('admin.announcements.createAnnouncement') }}
                </PButton>
              </template>
            </PEmptyState>
          </template>
        </PDataTable>
      </template>

      <template #pagination>
        <PPagination
          v-if="pagination.total > 0"
          :page="pagination.page"
          :total="pagination.total"
          :page-size="pagination.page_size"
          :page-size-options="[20, 50, 100]"
          :label="t('pagination.navigation')"
          :previous-label="t('pagination.previous')"
          :next-label="t('pagination.next')"
          :size-label="t('pagination.perPage')"
          :page-label="page => t('pagination.goToPage', { page })"
          @update:page="handlePageChange"
          @update:page-size="handlePageSizeChange"
        />
      </template>
      </TablePageLayout>
    </div>

    <!-- Create/Edit Dialog -->
    <PDialog
      :open="showEditDialog"
      :title="isEditing ? t('admin.announcements.editAnnouncement') : t('admin.announcements.createAnnouncement')"
      :close-label="t('common.close')"
      width="wide"
      @close="closeEdit"
    >
      <form id="announcement-form" @submit.prevent="handleSave" class="space-y-4">
        <PFormField v-slot="{ controlId, describedBy }" :label="t('admin.announcements.form.title')" required>
          <PInput :id="controlId" v-model="form.title" required :aria-describedby="describedBy" />
        </PFormField>

        <PFormField v-slot="{ controlId, describedBy }" :label="t('admin.announcements.form.content')" required>
          <MarkdownEditor
            :id="controlId"
            v-model="form.content"
            :rows="8"
            required
            :aria-describedby="describedBy"
            :aria-label="t('admin.announcements.form.content')"
            :edit-label="t('releases.editMode')"
            :preview-label="t('releases.preview')"
            :format-hint="t('releases.formatHint')"
          />
        </PFormField>

        <div class="grid grid-cols-1 gap-4 md:grid-cols-2">
          <PFormField :label="t('admin.announcements.form.status')">
            <PSelect v-model="form.status" :label="t('admin.announcements.form.status')" :options="statusOptions" />
          </PFormField>
          <PFormField :label="t('admin.announcements.form.notifyMode')" :help="t('admin.announcements.form.notifyModeHint')">
            <PSelect v-model="form.notify_mode" :label="t('admin.announcements.form.notifyMode')" :options="notifyModeOptions" />
          </PFormField>
        </div>

        <div class="grid grid-cols-1 gap-4 md:grid-cols-2">
          <PFormField :label="t('admin.announcements.form.startsAt')" :help="t('admin.announcements.form.startsAtHint')">
            <PInput v-model="form.starts_at_str" type="datetime-local" max="9999-12-31T23:59" />
          </PFormField>
          <PFormField :label="t('admin.announcements.form.endsAt')" :help="t('admin.announcements.form.endsAtHint')">
            <PInput v-model="form.ends_at_str" type="datetime-local" max="9999-12-31T23:59" />
          </PFormField>
        </div>

        <AnnouncementTargetingEditor
          v-model="form.targeting"
          :groups="subscriptionGroups"
        />
      </form>

      <template #footer>
        <div class="flex justify-end gap-3">
          <PButton type="button" @click="closeEdit">
            {{ t('common.cancel') }}
          </PButton>
          <PButton type="submit" form="announcement-form" :disabled="saving" variant="primary">
            {{ saving ? t('common.saving') : t('common.save') }}
          </PButton>
        </div>
      </template>
    </PDialog>

    <!-- Delete Confirmation -->
    <ConfirmDialog
      :show="showDeleteDialog"
      :title="t('admin.announcements.deleteAnnouncement')"
      :message="t('admin.announcements.deleteConfirm')"
      :confirm-text="t('common.delete')"
      :cancel-text="t('common.cancel')"
      danger
      @confirm="confirmDelete"
      @cancel="showDeleteDialog = false"
    />

    <!-- Read Status Dialog -->
    <AnnouncementReadStatusDialog
      :show="showReadStatusDialog"
      :announcement-id="readStatusAnnouncementId"
      @close="showReadStatusDialog = false"
    />

    <AnnouncementPopup
      :announcement="previewAnnouncement"
      preview
      @close="previewAnnouncement = null"
    />
  </AppLayout>
</template>

<script setup lang="ts">
import { PBadge, PButton, PDataTable, PEmptyState, PFormField, PIcon, PIconButton, PInput, PPageHeader, PPagination, PSearchInput, PSelect, PDialog, type PDataTableColumn } from '@/components/passion'
import { computed, onMounted, onUnmounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores/app'
import { getPersistedPageSize } from '@/composables/usePersistedPageSize'
import { adminAPI } from '@/api/admin'
import { formatDateTime, formatDateTimeLocalInput, parseDateTimeLocalInput } from '@/utils/format'
import type { AdminGroup, Announcement, AnnouncementTargeting } from '@/types'

import AppLayout from '@/components/layout/AppLayout.vue'
import TablePageLayout from '@/components/layout/TablePageLayout.vue'
import AdminListToolbar from '@/components/admin/AdminListToolbar.vue'
import ConfirmDialog from '@/components/common/ConfirmDialog.vue'

import AnnouncementTargetingEditor from '@/components/admin/announcements/AnnouncementTargetingEditor.vue'
import AnnouncementReadStatusDialog from '@/components/admin/announcements/AnnouncementReadStatusDialog.vue'
import AnnouncementPopup from '@/components/common/AnnouncementPopup.vue'
import MarkdownEditor from '@/components/common/MarkdownEditor.vue'

const { t } = useI18n()
const appStore = useAppStore()

const announcements = ref<Announcement[]>([])
const loading = ref(false)

const filters = reactive({
  status: '',
})
const searchQuery = ref('')

const pagination = reactive({
  page: 1,
  page_size: getPersistedPageSize(),
  total: 0,
  pages: 0
})

const sortState = reactive({
  sort_by: 'created_at',
  sort_order: 'desc' as 'asc' | 'desc'
})
const tableSort = computed(() => sortState.sort_by
  ? { key: sortState.sort_by, direction: sortState.sort_order }
  : null)

const statusFilterOptions = computed(() => [
  { value: '', label: t('admin.announcements.allStatus') },
  { value: 'draft', label: t('admin.announcements.statusLabels.draft') },
  { value: 'active', label: t('admin.announcements.statusLabels.active') },
  { value: 'archived', label: t('admin.announcements.statusLabels.archived') }
])

const statusOptions = computed(() => [
  { value: 'draft', label: t('admin.announcements.statusLabels.draft') },
  { value: 'active', label: t('admin.announcements.statusLabels.active') },
  { value: 'archived', label: t('admin.announcements.statusLabels.archived') }
])

const notifyModeOptions = computed(() => [
  { value: 'silent', label: t('admin.announcements.notifyModeLabels.silent') },
  { value: 'popup', label: t('admin.announcements.notifyModeLabels.popup') }
])

const columns = computed<PDataTableColumn<Announcement>[]>(() => [
  { key: 'title', label: t('admin.announcements.columns.title'), sortable: true, mobileRole: 'identity' },
  { key: 'status', label: t('admin.announcements.columns.status'), sortable: true, mobileRole: 'status' },
  { key: 'notify_mode', label: t('admin.announcements.columns.notifyMode'), sortable: true, mobileRole: 'summary' },
  { key: 'targeting', label: t('admin.announcements.columns.targeting'), mobileRole: 'summary' },
  { key: 'timeRange', label: t('admin.announcements.columns.timeRange'), mobileRole: 'detail' },
  { key: 'created_at', label: t('admin.announcements.columns.createdAt'), sortable: true, mobileRole: 'hidden' },
  { key: 'actions', label: t('admin.announcements.columns.actions'), mobileRole: 'actions' }
])

const statusLabel = (status: string) => {
  if (status === 'draft') return t('admin.announcements.statusLabels.draft')
  if (status === 'active') return t('admin.announcements.statusLabels.active')
  if (status === 'archived') return t('admin.announcements.statusLabels.archived')
  return status
}

const targetingSummary = (targeting: AnnouncementTargeting) => {
  const anyOf = targeting?.any_of ?? []
  if (!anyOf || anyOf.length === 0) return t('admin.announcements.targetingSummaryAll')
  return t('admin.announcements.targetingSummaryCustom', { groups: anyOf.length })
}

// ===== CRUD / list =====
let currentController: AbortController | null = null

async function loadAnnouncements() {
  currentController?.abort()
  const requestController = new AbortController()
  currentController = requestController
  const { signal } = requestController

  try {
    loading.value = true
    const res = await adminAPI.announcements.list(pagination.page, pagination.page_size, {
      status: filters.status || undefined,
      search: searchQuery.value || undefined,
      sort_by: sortState.sort_by || undefined,
      sort_order: sortState.sort_by ? sortState.sort_order : undefined
    }, { signal })

    if (signal.aborted || currentController !== requestController) return

    announcements.value = res.items
    pagination.total = res.total
    pagination.pages = res.pages
    pagination.page = res.page
    pagination.page_size = res.page_size
  } catch (error: any) {
    if (
      signal.aborted ||
      currentController !== requestController ||
      error?.name === 'AbortError' ||
      error?.code === 'ERR_CANCELED'
    ) {
      return
    }
    console.error('Error loading announcements:', error)
    appStore.showError(error.response?.data?.detail || t('admin.announcements.failedToLoad'))
  } finally {
    if (currentController === requestController) {
      loading.value = false
      currentController = null
    }
  }
}

function handlePageChange(page: number) {
  pagination.page = page
  loadAnnouncements()
}

function handlePageSizeChange(pageSize: number) {
  pagination.page_size = pageSize
  pagination.page = 1
  loadAnnouncements()
}

function handleStatusChange() {
  pagination.page = 1
  loadAnnouncements()
}

function handleSort(sort: { key: string; direction: 'asc' | 'desc' } | null) {
  sortState.sort_by = sort?.key ?? ''
  sortState.sort_order = sort?.direction ?? 'asc'
  pagination.page = 1
  loadAnnouncements()
}

let searchDebounceTimer: number | null = null
function handleSearch({ reason }: { reason: 'input' | 'enter' | 'clear' }) {
  if (searchDebounceTimer) window.clearTimeout(searchDebounceTimer)
  const refresh = () => {
    searchDebounceTimer = null
    pagination.page = 1
    loadAnnouncements()
  }
  if (reason === 'input') searchDebounceTimer = window.setTimeout(refresh, 300)
  else refresh()
}

// ===== Create/Edit dialog =====
const showEditDialog = ref(false)
const saving = ref(false)
const editingAnnouncement = ref<Announcement | null>(null)

const isEditing = computed(() => !!editingAnnouncement.value)

const form = reactive({
  title: '',
  content: '',
  status: 'draft',
  notify_mode: 'silent',
  starts_at_str: '',
  ends_at_str: '',
  targeting: { any_of: [] } as AnnouncementTargeting
})

const subscriptionGroups = ref<AdminGroup[]>([])

async function loadSubscriptionGroups() {
  try {
    const all = await adminAPI.groups.getAll()
    subscriptionGroups.value = (all || []).filter((g) => g.subscription_type === 'subscription')
  } catch (error: any) {
    console.error('Error loading groups:', error)
    // not fatal
  }
}

function resetForm() {
  form.title = ''
  form.content = ''
  form.status = 'draft'
  form.notify_mode = 'silent'
  form.starts_at_str = ''
  form.ends_at_str = ''
  form.targeting = { any_of: [] }
}

function fillFormFromAnnouncement(a: Announcement) {
  form.title = a.title
  form.content = a.content
  form.status = a.status
  form.notify_mode = a.notify_mode || 'silent'

  // Backend returns RFC3339 strings
  form.starts_at_str = a.starts_at ? formatDateTimeLocalInput(Math.floor(new Date(a.starts_at).getTime() / 1000)) : ''
  form.ends_at_str = a.ends_at ? formatDateTimeLocalInput(Math.floor(new Date(a.ends_at).getTime() / 1000)) : ''

  form.targeting = a.targeting ?? { any_of: [] }
}

function openCreateDialog() {
  editingAnnouncement.value = null
  resetForm()
  showEditDialog.value = true
}

function openEditDialog(row: Announcement) {
  editingAnnouncement.value = row
  fillFormFromAnnouncement(row)
  showEditDialog.value = true
}

function closeEdit() {
  showEditDialog.value = false
  editingAnnouncement.value = null
}

function buildCreatePayload() {
  const startsAt = parseDateTimeLocalInput(form.starts_at_str)
  const endsAt = parseDateTimeLocalInput(form.ends_at_str)

  return {
    title: form.title,
    content: form.content,
    status: form.status as any,
    notify_mode: form.notify_mode as any,
    targeting: form.targeting,
    starts_at: startsAt ?? undefined,
    ends_at: endsAt ?? undefined
  }
}

function buildUpdatePayload(original: Announcement) {
  const payload: any = {}

  if (form.title !== original.title) payload.title = form.title
  if (form.content !== original.content) payload.content = form.content
  if (form.status !== original.status) payload.status = form.status
  if (form.notify_mode !== (original.notify_mode || 'silent')) payload.notify_mode = form.notify_mode

  // starts_at / ends_at: distinguish unchanged vs clear(0) vs set
  const originalStarts = original.starts_at ? Math.floor(new Date(original.starts_at).getTime() / 1000) : null
  const originalEnds = original.ends_at ? Math.floor(new Date(original.ends_at).getTime() / 1000) : null

  const newStarts = parseDateTimeLocalInput(form.starts_at_str)
  const newEnds = parseDateTimeLocalInput(form.ends_at_str)

  if (newStarts !== originalStarts) {
    payload.starts_at = newStarts === null ? 0 : newStarts
  }
  if (newEnds !== originalEnds) {
    payload.ends_at = newEnds === null ? 0 : newEnds
  }

  // targeting: do shallow compare by JSON
  if (JSON.stringify(form.targeting ?? {}) !== JSON.stringify(original.targeting ?? {})) {
    payload.targeting = form.targeting
  }

  return payload
}

async function handleSave() {
  // Frontend validation for targeting (to avoid ANNOUNCEMENT_INVALID_TARGET)
  const anyOf = form.targeting?.any_of ?? []
  if (anyOf.length > 50) {
    appStore.showError(t('admin.announcements.failedToCreate'))
    return
  }
  for (const g of anyOf) {
    const allOf = g?.all_of ?? []
    if (allOf.length > 50) {
      appStore.showError(t('admin.announcements.failedToCreate'))
      return
    }
  }

  saving.value = true
  try {
    if (!editingAnnouncement.value) {
      const payload = buildCreatePayload()
      await adminAPI.announcements.create(payload)
      appStore.showSuccess(t('common.success'))
      showEditDialog.value = false
      await loadAnnouncements()
      return
    }

    const original = editingAnnouncement.value
    const payload = buildUpdatePayload(original)
    await adminAPI.announcements.update(original.id, payload)
    appStore.showSuccess(t('common.success'))
    showEditDialog.value = false
    editingAnnouncement.value = null
    await loadAnnouncements()
  } catch (error: any) {
    console.error('Failed to save announcement:', error)
    appStore.showError(error.response?.data?.detail || (editingAnnouncement.value ? t('admin.announcements.failedToUpdate') : t('admin.announcements.failedToCreate')))
  } finally {
    saving.value = false
  }
}

// ===== Delete =====
const showDeleteDialog = ref(false)
const deletingAnnouncement = ref<Announcement | null>(null)

function handleDelete(row: Announcement) {
  deletingAnnouncement.value = row
  showDeleteDialog.value = true
}

async function confirmDelete() {
  if (!deletingAnnouncement.value) return

  try {
    await adminAPI.announcements.delete(deletingAnnouncement.value.id)
    appStore.showSuccess(t('common.success'))
    showDeleteDialog.value = false
    deletingAnnouncement.value = null
    await loadAnnouncements()
  } catch (error: any) {
    console.error('Failed to delete announcement:', error)
    appStore.showError(error.response?.data?.detail || t('admin.announcements.failedToDelete'))
  }
}

// ===== Read status =====
const showReadStatusDialog = ref(false)
const readStatusAnnouncementId = ref<number | null>(null)
const previewAnnouncement = ref<Announcement | null>(null)

function openPreview(row: Announcement) {
  previewAnnouncement.value = row
}

function openReadStatus(row: Announcement) {
  readStatusAnnouncementId.value = row.id
  showReadStatusDialog.value = true
}

onMounted(async () => {
  await loadSubscriptionGroups()
  await loadAnnouncements()
})

onUnmounted(() => {
  if (searchDebounceTimer) window.clearTimeout(searchDebounceTimer)
  currentController?.abort()
})
</script>

<style scoped>
.announcement-title { font-weight: 500; color: var(--p-color-text); }
.announcement-meta { color: var(--p-color-text-secondary); font: var(--p-type-caption); font-variant-numeric: tabular-nums; }
.announcement-detail { color: var(--p-color-text-secondary); font-size: 13px; line-height: 20px; overflow-wrap: anywhere; }
.announcement-actions { display: flex; align-items: center; gap: 4px; }
.announcement-mobile-title { overflow-wrap: anywhere; white-space: normal; }
@media (max-width: 1023px), (pointer: coarse) {
  .announcement-actions { flex-wrap: wrap; }
  .announcement-actions button { min-width: 44px; min-height: 44px; }
}
</style>
