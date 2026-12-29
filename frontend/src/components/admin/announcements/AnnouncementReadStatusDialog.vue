<template>
  <PDialog
    :open="show"
    :title="t('admin.announcements.readStatus')"
    :close-label="t('common.close')"
    width="extra-wide"
    @update:open="!$event && handleClose()"
  >
    <div class="announcement-read-status">
      <div class="announcement-read-toolbar">
        <PSearchInput
          v-model="search"
          :clear-label="t('common.clear')"
          :placeholder="t('admin.announcements.searchUsers')"
          :label="t('admin.announcements.searchUsers')"
          @search="handleSearch"
        />
        <PIconButton icon="refresh" :label="t('common.refresh')" :loading="loading" @click="load" />
      </div>

      <div class="announcement-read-mobile-sort">
        <PSelect
          :model-value="sortState.sort_by"
          :options="sortOptions"
          :label="t('common.sortBy')"
          data-test="read-status-sort-by"
          @update:model-value="handleSort(String($event), sortState.sort_order)"
        />
        <PIconButton
          :icon="sortState.sort_order === 'asc' ? 'arrowUp' : 'arrowDown'"
          :label="t(sortState.sort_order === 'asc' ? 'admin.usage.rechargeRanking.sortDesc' : 'admin.usage.rechargeRanking.sortAsc')"
          data-test="read-status-sort-direction"
          @click="handleSort(sortState.sort_by, sortState.sort_order === 'asc' ? 'desc' : 'asc')"
        />
      </div>

      <PDataTable
        :columns="columns"
        :rows="items"
        row-key="user_id"
        :caption="t('admin.announcements.readStatus')"
        mobile-layout="records"
        :desktop-from="768"
        density="compact"
        :loading="loading"
        :sort="tableSort"
        @update:sort="handleTableSort"
      >
        <template #cell-email="{ value }">
          <span class="read-identity">{{ value }}</span>
        </template>

        <template #cell-balance="{ value }">
          <span class="read-balance">${{ Number(value ?? 0).toFixed(2) }}</span>
        </template>

        <template #cell-eligible="{ value }">
          <PBadge :tone="value ? 'success' : 'neutral'">
            {{ value ? t('admin.announcements.eligible') : t('common.no') }}
          </PBadge>
        </template>

        <template #cell-read_at="{ value }">
          <span class="read-time">
            {{ value ? formatDateTime(value) : t('admin.announcements.unread') }}
          </span>
        </template>
      </PDataTable>

      <Pagination
        v-if="pagination.total > 0"
        :page="pagination.page"
        :total="pagination.total"
        :page-size="pagination.page_size"
        :loading="loading"
        passion
        @update:page="handlePageChange"
        @update:pageSize="handlePageSizeChange"
      />
    </div>

    <template #footer>
      <div class="flex justify-end">
        <PButton type="button" variant="ghost" @click="handleClose">{{ t('common.close') }}</PButton>
      </div>
    </template>
  </PDialog>
</template>

<script setup lang="ts">
import { computed, onUnmounted, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores/app'
import { adminAPI } from '@/api/admin'
import { formatDateTime } from '@/utils/format'
import type { AnnouncementUserReadStatus } from '@/types'
import { getPersistedPageSize } from '@/composables/usePersistedPageSize'

import Pagination from '@/components/common/Pagination.vue'
import { PBadge, PButton, PDataTable, PDialog, PIconButton, PSearchInput, PSelect, type PDataTableColumn, type PDataTableSort } from '@/components/passion'

const { t } = useI18n()
const appStore = useAppStore()

const props = defineProps<{
  show: boolean
  announcementId: number | null
}>()

const emit = defineEmits<{
  (e: 'close'): void
}>()

const loading = ref(false)
const search = ref('')

const pagination = reactive({
  page: 1,
  page_size: getPersistedPageSize(),
  total: 0,
  pages: 0
})

const sortState = reactive({
  sort_by: 'email',
  sort_order: 'asc' as 'asc' | 'desc'
})

const items = ref<AnnouncementUserReadStatus[]>([])

const columns = computed<PDataTableColumn<AnnouncementUserReadStatus>[]>(() => [
  { key: 'email', label: t('common.email'), sortable: true, mobileRole: 'identity' },
  { key: 'username', label: t('admin.users.columns.username'), sortable: true, mobileRole: 'detail' },
  { key: 'balance', label: t('common.balance'), sortable: true, mobileRole: 'summary', align: 'end' },
  { key: 'eligible', label: t('admin.announcements.eligible'), mobileRole: 'status' },
  { key: 'read_at', label: t('admin.announcements.readAt'), mobileRole: 'detail' }
])

const sortOptions = computed(() => [
  { value: 'email', label: t('common.email') },
  { value: 'username', label: t('admin.users.columns.username') },
  { value: 'balance', label: t('common.balance') }
])

const tableSort = computed<PDataTableSort>(() => ({
  key: sortState.sort_by,
  direction: sortState.sort_order
}))

let currentController: AbortController | null = null
let searchDebounceTimer: number | null = null

function resetDialogState() {
  loading.value = false
  search.value = ''
  items.value = []
  pagination.page = 1
  pagination.total = 0
  pagination.pages = 0
  sortState.sort_by = 'email'
  sortState.sort_order = 'asc'
}

function cancelPendingLoad(resetState = false) {
  if (searchDebounceTimer) {
    window.clearTimeout(searchDebounceTimer)
    searchDebounceTimer = null
  }
  currentController?.abort()
  currentController = null
  if (resetState) {
    resetDialogState()
  }
}

async function load() {
  if (!props.show || !props.announcementId) return

  currentController?.abort()
  const requestController = new AbortController()
  currentController = requestController
  const { signal } = requestController

  try {
    loading.value = true
    const res = await adminAPI.announcements.getReadStatus(
      props.announcementId,
      pagination.page,
      pagination.page_size,
      {
        search: search.value,
        sort_by: sortState.sort_by,
        sort_order: sortState.sort_order
      },
      { signal }
    )

    if (signal.aborted || currentController !== requestController) return

    items.value = res.items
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
    console.error('Failed to load read status:', error)
    appStore.showError(error.response?.data?.detail || t('admin.announcements.failedToLoadReadStatus'))
  } finally {
    if (currentController === requestController) {
      loading.value = false
      currentController = null
    }
  }
}

function handlePageChange(page: number) {
  pagination.page = page
  load()
}

function handlePageSizeChange(pageSize: number) {
  pagination.page_size = pageSize
  pagination.page = 1
  load()
}

function handleSort(key: string, order: 'asc' | 'desc') {
  sortState.sort_by = key
  sortState.sort_order = order
  pagination.page = 1
  load()
}

function handleTableSort(sort: PDataTableSort | null) {
  if (sort) handleSort(sort.key, sort.direction)
}

function handleSearch({ reason }: { reason: 'input' | 'enter' | 'clear' }) {
  if (searchDebounceTimer) window.clearTimeout(searchDebounceTimer)
  if (reason === 'input') {
    searchDebounceTimer = window.setTimeout(() => handlePageChange(1), 300)
  } else {
    searchDebounceTimer = null
    handlePageChange(1)
  }
}

function handleClose() {
  cancelPendingLoad(true)
  emit('close')
}

watch(
  () => props.show,
  (v) => {
    if (!v) {
      cancelPendingLoad(true)
      return
    }
    pagination.page = 1
    load()
  }
)

watch(
  () => props.announcementId,
  () => {
    if (!props.show) return
    pagination.page = 1
    load()
  }
)

onUnmounted(() => {
  cancelPendingLoad()
})
</script>

<style scoped>
.announcement-read-status { display: grid; gap: var(--p-space-12); min-width: 0; }
.announcement-read-toolbar { display: flex; align-items: center; gap: var(--p-space-8); min-width: 0; }
.announcement-read-toolbar :deep(.p-query) { flex: 1 1 auto; min-width: 0; }
.read-identity, .read-balance { color: var(--p-color-text); font-weight: 500; overflow-wrap: anywhere; }
.read-balance, .read-time { font-variant-numeric: tabular-nums; }
.read-time { color: var(--p-color-text-secondary); }
.announcement-read-mobile-sort { display: none; align-items: center; gap: var(--p-space-8); min-width: 0; }
.announcement-read-mobile-sort :deep(.p-select) { flex: 1 1 auto; min-width: 0; }

@media (max-width: 767px) {
  .announcement-read-mobile-sort { display: flex; }
}
</style>
