<template>
  <PDialog :open="show" :title="t('admin.usage.cleanup.title')" :close-label="t('common.close')" width="wide" @close="handleClose">
    <div class="cleanup-body">
      <p class="cleanup-scope">{{ cleanupScope }}</p>
      <UsageFilters v-model="localFilters" :model-options="cleanupModelOptions" :start-date="localStartDate" :end-date="localEndDate" mode="cleanup" :exporting="false" :show-actions="false" @change="noop" />
      <PInlineAlert tone="warning">{{ t('admin.usage.cleanup.warning') }}</PInlineAlert>
      <section class="cleanup-tasks">
        <header><h3>{{ t('admin.usage.cleanup.recentTasks') }}</h3><PIconButton icon="refresh" :label="t('common.refresh')" :disabled="tasksLoading" @click="loadTasks" /></header>
        <PSpinner v-if="tasksLoading && !tasks.length" :label="t('admin.usage.cleanup.loadingTasks')" />
        <PEmptyState v-else-if="!tasks.length" :title="t('admin.usage.cleanup.noTasks')" illustration="empty" />
        <PRecordCard v-for="task in tasks" :key="task.id">
          <template #identity><span>#{{ task.id }}</span> <time>{{ formatDateTime(task.created_at) }}</time></template>
          <template #status><PBadge :tone="statusTone(task.status)">{{ statusLabel(task.status) }}</PBadge></template>
          <template #summary><dl><div><dt>{{ t('admin.usage.cleanup.range') }}</dt><dd>{{ formatRange(task) }}</dd></div><div><dt>{{ t('admin.usage.cleanup.deletedRows') }}</dt><dd>{{ task.deleted_rows.toLocaleString() }}</dd></div></dl><PInlineAlert v-if="task.error_message" tone="danger">{{ task.error_message }}</PInlineAlert></template>
          <template v-if="canCancel(task)" #actions><PButton :disabled="canceling" @click="openCancelConfirm(task)">{{ t('admin.usage.cleanup.cancel') }}</PButton></template>
        </PRecordCard>
        <PPagination v-if="tasksTotal > tasksPageSize" :total="tasksTotal" :page="tasksPage" :page-size="tasksPageSize" :label="t('admin.usage.cleanup.recentTasks')" :previous-label="t('pagination.previous')" :next-label="t('pagination.next')" @update:page="handleTaskPageChange" @update:page-size="handleTaskPageSizeChange" />
      </section>
    </div>
    <template #footer><PButton @click="handleClose">{{ t('common.cancel') }}</PButton><PButton variant="danger" :loading="submitting" @click="openConfirm">{{ t('admin.usage.cleanup.submit') }}</PButton></template>
  </PDialog>
  <PDialog :open="confirmVisible" :title="t('admin.usage.cleanup.confirmTitle')" :close-label="t('common.close')" width="narrow" @close="confirmVisible = false">
    <PInlineAlert tone="warning">{{ t('admin.usage.cleanup.confirmMessage') }}</PInlineAlert><p class="cleanup-scope">{{ cleanupScope }}</p>
    <template #footer><PButton @click="confirmVisible = false">{{ t('common.cancel') }}</PButton><PButton variant="danger" :loading="submitting" @click="submitCleanup">{{ t('admin.usage.cleanup.confirmSubmit') }}</PButton></template>
  </PDialog>
  <PDialog :open="cancelConfirmVisible" :title="t('admin.usage.cleanup.cancelConfirmTitle')" :close-label="t('common.close')" width="narrow" @close="cancelConfirmVisible = false">
    <p>{{ t('admin.usage.cleanup.cancelConfirmMessage') }}</p>
    <template #footer><PButton @click="cancelConfirmVisible = false">{{ t('common.cancel') }}</PButton><PButton variant="danger" :loading="canceling" @click="cancelTask">{{ t('admin.usage.cleanup.cancelConfirm') }}</PButton></template>
  </PDialog>
</template><script setup lang="ts">
import { computed, ref, watch, onUnmounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores/app'
import { PBadge, PButton, PDialog, PEmptyState, PIconButton, PInlineAlert, PPagination, PRecordCard, PSpinner, type Tone } from '@/components/passion'
import UsageFilters from '@/components/admin/usage/UsageFilters.vue'
import { adminUsageAPI } from '@/api/admin/usage'
import type { AdminUsageQueryParams, UsageCleanupTask, CreateUsageCleanupTaskRequest } from '@/api/admin/usage'
import { requestTypeLabelKey } from '@/utils/errorBadges'
import { requestTypeToLegacyStream, resolveUsageRequestType } from '@/utils/usageRequestType'

interface Props {
  show: boolean
  filters: AdminUsageQueryParams
  modelOptions?: string[]
  startDate: string
  endDate: string
}

const props = defineProps<Props>()
const emit = defineEmits(['close'])

const { t } = useI18n()
const appStore = useAppStore()

const localFilters = ref<Partial<CreateUsageCleanupTaskRequest>>({})
const localStartDate = ref('')
const localEndDate = ref('')
const cleanupModelOptions = computed(() => {
  const options = props.modelOptions ?? []
  const model = localFilters.value.model
  return model && !options.includes(model) ? [model, ...options] : options
})

const tasks = ref<UsageCleanupTask[]>([])
const tasksLoading = ref(false)
const tasksPage = ref(1)
const tasksPageSize = ref(5)
const tasksTotal = ref(0)
const submitting = ref(false)
const confirmVisible = ref(false)
const cancelConfirmVisible = ref(false)
const canceling = ref(false)
const cancelTarget = ref<UsageCleanupTask | null>(null)
let pollTimer: number | null = null
let taskRequestId = 0

const noop = () => {}

const resetFilters = () => {
  localStartDate.value = props.startDate
  localEndDate.value = props.endDate
  localFilters.value = {
    start_date: props.startDate,
    end_date: props.endDate,
    user_id: props.filters.user_id,
    api_key_id: props.filters.api_key_id,
    account_id: props.filters.account_id,
    group_id: props.filters.group_id,
    model: props.filters.model,
    request_type: props.filters.request_type,
    stream: props.filters.stream,
    billing_type: props.filters.billing_type
  }
  tasksPage.value = 1
  tasksTotal.value = 0
}

const startPolling = () => {
  stopPolling()
  pollTimer = window.setInterval(() => {
    loadTasks()
  }, 10000)
}

const stopPolling = () => {
  if (pollTimer !== null) {
    window.clearInterval(pollTimer)
    pollTimer = null
  }
}

const handleClose = () => {
  taskRequestId++
  stopPolling()
  confirmVisible.value = false
  cancelConfirmVisible.value = false
  canceling.value = false
  cancelTarget.value = null
  submitting.value = false
  emit('close')
}

const statusLabel = (status: string) => {
  const map: Record<string, string> = {
    pending: t('admin.usage.cleanup.status.pending'),
    running: t('admin.usage.cleanup.status.running'),
    succeeded: t('admin.usage.cleanup.status.succeeded'),
    failed: t('admin.usage.cleanup.status.failed'),
    canceled: t('admin.usage.cleanup.status.canceled')
  }
  return map[status] || status
}

const statusTone = (status: string): Tone => ({ pending: 'warning', running: 'info', succeeded: 'success', failed: 'danger', canceled: 'neutral' } as Record<string, Tone>)[status] || 'neutral'

const formatDateTime = (value?: string | null) => {
  if (!value) return '--'
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return value
  return date.toLocaleString()
}

const formatRange = (task: UsageCleanupTask) => {
  const start = formatDateTime(task.filters.start_time)
  const end = formatDateTime(task.filters.end_time)
  return `${start} ~ ${end}`
}

const getUserTimezone = () => {
  try {
    return Intl.DateTimeFormat().resolvedOptions().timeZone
  } catch {
    return 'UTC'
  }
}

const loadTasks = async () => {
  if (!props.show) return
  const requestId = ++taskRequestId
  tasksLoading.value = true
  try {
    const res = await adminUsageAPI.listCleanupTasks({
      page: tasksPage.value,
      page_size: tasksPageSize.value
    })
    if (requestId !== taskRequestId) return
    tasks.value = res.items || []
    tasksTotal.value = res.total || 0
    if (res.page) {
      tasksPage.value = res.page
    }
    if (res.page_size) {
      tasksPageSize.value = res.page_size
    }
  } catch (error) {
    if (requestId !== taskRequestId) return
    console.error('Failed to load cleanup tasks:', error)
    appStore.showError(t('admin.usage.cleanup.loadFailed'))
  } finally {
    if (requestId === taskRequestId) tasksLoading.value = false
  }
}

const handleTaskPageChange = (page: number) => {
  tasksPage.value = page
  loadTasks()
}

const handleTaskPageSizeChange = (size: number) => {
  if (!Number.isFinite(size) || size <= 0) return
  tasksPageSize.value = size
  tasksPage.value = 1
  loadTasks()
}

const openConfirm = () => {
  confirmVisible.value = true
}

const canCancel = (task: UsageCleanupTask) => {
  return task.status === 'pending' || task.status === 'running'
}

const openCancelConfirm = (task: UsageCleanupTask) => {
  cancelTarget.value = task
  cancelConfirmVisible.value = true
}

const cleanupPayload = computed<CreateUsageCleanupTaskRequest | null>(() => {
  if (!localStartDate.value || !localEndDate.value) return null

  const payload: CreateUsageCleanupTaskRequest = {
    start_date: localStartDate.value,
    end_date: localEndDate.value,
    timezone: getUserTimezone()
  }

  if (localFilters.value.user_id && localFilters.value.user_id > 0) {
    payload.user_id = localFilters.value.user_id
  }
  if (localFilters.value.api_key_id && localFilters.value.api_key_id > 0) {
    payload.api_key_id = localFilters.value.api_key_id
  }
  if (localFilters.value.account_id && localFilters.value.account_id > 0) {
    payload.account_id = localFilters.value.account_id
  }
  if (localFilters.value.group_id && localFilters.value.group_id > 0) {
    payload.group_id = localFilters.value.group_id
  }
  if (localFilters.value.model) {
    payload.model = localFilters.value.model
  }
  if (localFilters.value.request_type) {
    payload.request_type = localFilters.value.request_type
    const legacyStream = requestTypeToLegacyStream(localFilters.value.request_type)
    if (legacyStream !== null && legacyStream !== undefined) {
      payload.stream = legacyStream
    }
  } else if (localFilters.value.stream !== null && localFilters.value.stream !== undefined) {
    payload.stream = localFilters.value.stream
  }
  if (localFilters.value.billing_type !== null && localFilters.value.billing_type !== undefined) {
    payload.billing_type = localFilters.value.billing_type
  }

  return payload
})

const cleanupScope = computed(() => {
  const payload = cleanupPayload.value
  if (!payload) return t('admin.usage.cleanup.missingRange')
  const hasRequestType = payload.request_type != null || payload.stream != null
  const billingTypes = [t('admin.usage.billingTypeBalance'), t('admin.usage.billingTypeSubscription')]
  return [
    `${t('admin.usage.cleanup.range')}: ${payload.start_date} – ${payload.end_date} (${payload.timezone})`,
    `${t('usage.model')}: ${payload.model?.trim() || t('admin.usage.allModels')}`,
    payload.user_id && `${t('admin.usage.userFilter')} #${payload.user_id}`,
    payload.api_key_id && `${t('usage.apiKeyFilter')} #${payload.api_key_id}`,
    payload.account_id && `${t('admin.usage.account')} #${payload.account_id}`,
    payload.group_id && `${t('admin.usage.group')} #${payload.group_id}`,
    hasRequestType && `${t('usage.type')}: ${t(requestTypeLabelKey(resolveUsageRequestType(payload)))}`,
    payload.billing_type != null && `${t('admin.usage.billingType')}: ${billingTypes[payload.billing_type] ?? payload.billing_type}`
  ].filter(Boolean).join(' · ')
})

const submitCleanup = async () => {
  const payload = cleanupPayload.value
  if (!payload) {
    appStore.showError(t('admin.usage.cleanup.missingRange'))
    confirmVisible.value = false
    return
  }
  submitting.value = true
  confirmVisible.value = false
  try {
    await adminUsageAPI.createCleanupTask(payload)
    appStore.showSuccess(t('admin.usage.cleanup.submitSuccess'))
    loadTasks()
  } catch (error) {
    console.error('Failed to create cleanup task:', error)
    appStore.showError(t('admin.usage.cleanup.submitFailed'))
  } finally {
    submitting.value = false
  }
}

const cancelTask = async () => {
  const task = cancelTarget.value
  if (!task) {
    cancelConfirmVisible.value = false
    return
  }
  canceling.value = true
  cancelConfirmVisible.value = false
  try {
    await adminUsageAPI.cancelCleanupTask(task.id)
    appStore.showSuccess(t('admin.usage.cleanup.cancelSuccess'))
    loadTasks()
  } catch (error) {
    console.error('Failed to cancel cleanup task:', error)
    appStore.showError(t('admin.usage.cleanup.cancelFailed'))
  } finally {
    canceling.value = false
    cancelTarget.value = null
  }
}

watch(
  () => props.show,
  (show) => {
    if (show) {
      resetFilters()
      loadTasks()
      startPolling()
    } else {
      taskRequestId++
      stopPolling()
    }
  }
)

onUnmounted(() => {
  taskRequestId++
  stopPolling()
})
</script>

<style scoped>
.cleanup-body, .cleanup-tasks { display: grid; gap: var(--p-space-16); min-width: 0; }
.cleanup-scope { font: var(--p-type-label); color: var(--p-color-text-secondary); overflow-wrap: anywhere; }
.cleanup-tasks header { display: flex; justify-content: space-between; align-items: center; gap: var(--p-space-8); }
.cleanup-tasks h3 { font: var(--p-type-body); font-weight: 600; }
.cleanup-tasks time { color: var(--p-color-text-secondary); font: var(--p-type-caption); }
.cleanup-tasks dl { display: flex; flex-wrap: wrap; gap: var(--p-space-12) var(--p-space-24); margin: 0; }
.cleanup-tasks dt { color: var(--p-color-text-secondary); font: var(--p-type-caption); }
.cleanup-tasks dd { margin: 4px 0 0; font: var(--p-type-label); }
</style>
