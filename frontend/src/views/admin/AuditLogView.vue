<template>
  <AppLayout>
    <TablePageLayout passion>
      <template #header>
        <PPageHeader :title="t('admin.audit.title')" />
      </template>
      <template #filters>
        <AdminListToolbar
          inline-filters
          filter-id="audit-log-filters"
          :active-filters="activeFilterCount"
        >
          <template #search>
            <div class="w-full min-w-0 sm:w-64">
              <PSearchInput
                v-model.trim="filters.q"
                :label="t('admin.audit.filters.q')"
                :placeholder="t('admin.audit.filters.qPlaceholder')"
                :clear-label="t('common.clear')"
                @search="handleQuerySearch"
              />
            </div>
          </template>

          <template #filters>
            <PFormField class="w-full sm:w-48" :label="t('admin.audit.filters.actorEmail')" v-slot="{ controlId }">
              <PInput :id="controlId" v-model.trim="filters.actor_email" type="text" @keyup.enter="search" />
            </PFormField>
            <PFormField class="w-full sm:w-44" :label="t('admin.audit.filters.action')" v-slot="{ controlId }">
              <PInput :id="controlId" v-model.trim="filters.action" type="text" @keyup.enter="search" />
            </PFormField>
            <PFormField class="w-full sm:w-40" :label="t('admin.audit.filters.clientIp')" v-slot="{ controlId }">
              <PInput :id="controlId" v-model.trim="filters.client_ip" type="text" @keyup.enter="search" />
            </PFormField>
            <PSelect
              v-model="filters.method"
              :label="t('admin.audit.filters.method')"
              :options="methodOptions"
              class="w-full sm:w-36"
              @update:model-value="search"
            />
            <PSelect
              v-model="filters.auth_method"
              :label="t('admin.audit.filters.authMethod')"
              :options="authMethodOptions"
              class="w-full sm:w-44"
              @update:model-value="search"
            />
            <PSelect
              v-model="filters.success"
              :label="t('admin.audit.filters.result')"
              :options="resultOptions"
              class="w-full sm:w-36"
              @update:model-value="search"
            />
            <PSelect
              :model-value="timeRange"
              :label="t('admin.dashboard.timeRange')"
              :options="timeRangeOptions"
              class="w-full sm:w-44"
              @update:model-value="handleTimeRangeChange"
            />
          </template>

          <template #actions>
            <PButton type="button" variant="primary" :disabled="loading" @click="search">
              <template #leading><Icon name="search" size="sm" /></template>
              {{ t('common.search') }}
            </PButton>
            <PButton type="button" :disabled="loading" @click="resetFilters">
              {{ t('common.reset') }}
            </PButton>
            <PButton type="button" variant="danger" @click="openClearDialog">
              <template #leading><Icon name="trash" size="sm" /></template>
              {{ t('admin.audit.clearAll') }}
            </PButton>
          </template>
        </AdminListToolbar>
      </template>

      <!-- Table -->
      <template #table>
        <DataTable passion :desktop-breakpoint="1024" :columns="columns" :mobile-layout="{ title: 'actor', status: 'status_code', summary: ['action', 'created_at'] }" :data="logs" :loading="loading" row-key="id">
          <template #cell-created_at="{ value }">
            <span class="whitespace-nowrap text-gray-600 dark:text-gray-300">{{ formatTime(value) }}</span>
          </template>

          <template #cell-actor="{ row }">
            <div class="min-w-0 max-w-[220px]">
              <div class="truncate font-medium text-gray-900 dark:text-white" :title="row.actor_email">
                {{ row.actor_email || '—' }}
              </div>
              <div class="mt-0.5 truncate text-xs text-gray-400">
                {{ row.actor_role }}<span v-if="row.auth_method"> · {{ authMethodLabel(row.auth_method) }}</span>
              </div>
            </div>
          </template>

          <template #cell-action="{ row }">
            <div class="min-w-0 max-w-xs">
              <div class="truncate font-mono text-sm text-gray-800 dark:text-gray-200" :title="row.action">
                {{ row.action }}
              </div>
              <div class="mt-0.5 truncate font-mono text-xs text-gray-400" :title="`${row.method} ${row.path}`">
                {{ row.method }} {{ row.path }}
              </div>
            </div>
          </template>

          <template #cell-status_code="{ row }">
            <PStatusBadge :tone="statusTone(row.status_code)" :label="String(row.status_code)" />
          </template>

          <template #cell-latency_ms="{ value }">
            <span class="whitespace-nowrap text-gray-500 dark:text-gray-400">{{ value }} ms</span>
          </template>

          <template #cell-client_ip="{ value }">
            <span class="whitespace-nowrap font-mono text-gray-600 dark:text-gray-300">{{ value || '—' }}</span>
          </template>

          <template #cell-actions="{ row }">
            <button
              type="button"
              class="inline-flex items-center gap-1 font-medium text-primary-600 transition-colors hover:text-primary-700 dark:text-primary-400 dark:hover:text-primary-300"
              @click="openDetail(row.id)"
            >
              <Icon name="eye" size="sm" />
              {{ t('admin.audit.columns.detail') }}
            </button>
          </template>

          <template #empty>
            <div class="flex flex-col items-center py-8">
              <Icon name="shield" size="xl" class="mb-4 h-12 w-12 text-gray-300 dark:text-dark-600" />
              <p class="text-sm font-medium text-gray-500 dark:text-gray-400">{{ t('admin.audit.empty') }}</p>
            </div>
          </template>
        </DataTable>
      </template>

      <!-- Pagination -->
      <template #pagination>
        <Pagination passion
          v-if="total > 0"
          :total="total"
          :page="page"
          :page-size="pageSize"
          @update:page="onPageChange"
          @update:pageSize="onPageSizeChange"
        />
      </template>
    </TablePageLayout>

    <!-- Detail dialog -->
    <PDialog
      :open="detailVisible"
      :title="t('admin.audit.detail.title')"
      :close-label="t('common.close')"
      width="wide"
      close-on-backdrop
      @update:open="detailVisible = $event"
      @close="detailVisible = false"
    >
      <div v-if="detailLoading" class="flex items-center justify-center py-16">
        <div class="flex flex-col items-center gap-3">
          <PSpinner :label="t('common.loading')" />
        </div>
      </div>

      <div v-else-if="detail" class="audit-detail-stack">
        <!-- Hero: action + result at a glance -->
        <div class="audit-detail-hero">
          <div class="audit-detail-heading">
            <PStatusBadge :tone="statusTone(detail.status_code)" :label="`${detail.status_code} ${statusText(detail.status_code)}`" />
            <span class="audit-detail-action">
              {{ detail.action }}
            </span>
          </div>

          <div class="audit-detail-route">
            <span class="audit-detail-method">
              {{ detail.method }}
            </span>
            <span class="audit-detail-code">{{ detail.path }}</span>
          </div>

          <div class="audit-detail-meta">
            <span>
              <Icon name="clock" size="xs" />
              {{ formatTime(detail.created_at) }}
            </span>
            <span>{{ t('admin.audit.detail.latency') }} {{ detail.latency_ms }} ms</span>
            <span v-if="detail.request_id" class="inline-flex items-center gap-1">
              {{ t('admin.audit.detail.requestId') }}
              <span class="break-all font-mono">{{ detail.request_id }}</span>
            </span>
          </div>
        </div>

        <!-- Actor / auth / source -->
        <div class="audit-detail-grid">
          <div class="audit-detail-card">
            <div class="audit-detail-label">
              {{ t('admin.audit.columns.actor') }}
            </div>
            <div class="audit-detail-value">
              {{ detail.actor_email || '—' }}
            </div>
            <div class="audit-detail-subvalue">{{ detail.actor_role }}</div>
          </div>

          <div class="audit-detail-card">
            <div class="audit-detail-label">
              {{ t('admin.audit.filters.authMethod') }}
            </div>
            <div class="audit-detail-value">
              {{ authMethodLabel(detail.auth_method) || '—' }}
            </div>
            <div v-if="detail.credential_masked" class="audit-detail-subvalue audit-detail-code">
              {{ detail.credential_masked }}
            </div>
          </div>

          <div class="audit-detail-card">
            <div class="audit-detail-label">
              {{ t('admin.audit.columns.clientIp') }}
            </div>
            <div class="audit-detail-value audit-detail-code">
              {{ detail.client_ip || '—' }}
            </div>
          </div>
        </div>

        <!-- User-Agent -->
        <section class="audit-detail-section">
          <h4 class="audit-detail-label">
            {{ t('admin.audit.detail.userAgent') }}
          </h4>
          <div class="audit-detail-code-block">
            {{ detail.user_agent || '—' }}
          </div>
        </section>

        <!-- Request body (redacted) -->
        <section v-if="detail.request_body" class="audit-detail-section">
          <h4 class="audit-detail-label">
            {{ t('admin.audit.detail.requestBody') }}
          </h4>
          <pre class="audit-detail-code-block audit-detail-scroll">{{ prettyBody(detail.request_body) }}</pre>
        </section>

        <!-- Extra -->
        <section v-if="detail.extra && Object.keys(detail.extra).length" class="audit-detail-section">
          <h4 class="audit-detail-label">
            {{ t('admin.audit.detail.extra') }}
          </h4>
          <pre class="audit-detail-code-block audit-detail-scroll audit-detail-extra">{{ JSON.stringify(detail.extra, null, 2) }}</pre>
        </section>
      </div>
    </PDialog>

    <!-- Custom time range dialog (与 /admin/ops 时间下拉一致的自定义范围，支持时分) -->
    <PDialog
      :open="showCustomTimeRangeDialog"
      :title="t('admin.ops.timeRange.custom')"
      :close-label="t('common.close')"
      width="narrow"
      @update:open="showCustomTimeRangeDialog = $event"
      @close="handleCustomTimeRangeCancel"
    >
      <div class="space-y-4 py-2">
        <PFormField v-slot="{ controlId }" :label="t('admin.ops.customTimeRange.startTime')">
          <PInput :id="controlId" v-model="customStartTimeInput" type="datetime-local" />
        </PFormField>
        <PFormField v-slot="{ controlId }" :label="t('admin.ops.customTimeRange.endTime')">
          <PInput :id="controlId" v-model="customEndTimeInput" type="datetime-local" />
        </PFormField>
      </div>
      <template #footer>
        <PButton type="button"  @click="handleCustomTimeRangeCancel">
          {{ t('common.cancel') }}
        </PButton>
        <PButton
          type="button"
          variant="primary"
          :disabled="!customStartTimeInput || !customEndTimeInput"
          @click="handleCustomTimeRangeConfirm"
        >
          {{ t('common.confirm') }}
        </PButton>
      </template>
    </PDialog>

    <!-- Clear confirmation → step-up TOTP -->
    <PConfirmDialog
      :open="clearConfirmVisible"
      :title="t('admin.audit.clearConfirm.title')"
      :message="t('admin.audit.clearConfirm.message')"
      :confirm-label="t('admin.audit.clearAll')"
      :cancel-label="t('common.cancel')"
      :close-label="t('common.close')"
      tone="danger"
      @update:open="clearConfirmVisible = $event"
      @confirm="onClearConfirmed"
      @cancel="clearConfirmVisible = false"
    />

    <!-- TOTP prompt for the clear operation -->
    <PDialog
      :open="clearTotpVisible"
      :title="t('admin.audit.clearConfirm.totpTitle')"
      :close-label="t('common.close')"
      width="narrow"
      :dismissible="!clearing"
      @update:open="!$event && cancelClearTotp()"
      @close="cancelClearTotp"
    >
      <div class="py-2">
        <p class="text-sm text-gray-500 dark:text-gray-400">{{ t('admin.audit.clearConfirm.totpHint') }}</p>
        <PFormField v-slot="{ controlId, describedBy }" class="mt-4" :label="t('admin.audit.clearConfirm.totpTitle')">
          <PInput :id="controlId" v-model.trim="clearTotpCode" :aria-describedby="describedBy" type="text"
            inputmode="numeric" maxlength="6" autocomplete="one-time-code" placeholder="••••••"
            class="text-center text-lg tracking-[0.5em]" @keyup.enter="submitClear" />
        </PFormField>
      </div>
      <template #footer>
        <PButton type="button" :disabled="clearing" @click="cancelClearTotp">
          {{ t('common.cancel') }}
        </PButton>
        <PButton
          type="button"
          variant="danger"
          :disabled="clearing || clearTotpCode.length !== 6"
          @click="submitClear"
        >
          {{ clearing ? t('common.loading') : t('admin.audit.clearAll') }}
        </PButton>
      </template>
    </PDialog>
  </AppLayout>
</template>

<script setup lang="ts">
import { PButton, PConfirmDialog, PDialog, PFormField, PInput, PPageHeader, PSearchInput, PSelect, PSpinner, PStatusBadge } from '@/components/passion'
import { computed, onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { adminAPI, type AuditLog } from '@/api/admin'
import { totpAPI } from '@/api'
import AppLayout from '@/components/layout/AppLayout.vue'
import TablePageLayout from '@/components/layout/TablePageLayout.vue'
import AdminListToolbar from '@/components/admin/AdminListToolbar.vue'
import DataTable from '@/components/common/DataTable.vue'
import type { Column } from '@/components/common/types'
import Pagination from '@/components/common/Pagination.vue'
import Icon from '@/components/icons/Icon.vue'
import { useAppStore } from '@/stores'

const { t } = useI18n()
const appStore = useAppStore()

const loading = ref(false)
const logs = ref<AuditLog[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = ref(20)

const filters = reactive({
  q: '',
  actor_email: '',
  action: '',
  client_ip: '',
  method: '',
  auth_method: '',
  success: ''
})

// 时间范围：预设窗口（同 /admin/ops 时间下拉）+ 自定义起止（datetime-local，支持时分）
const timeRange = ref('')
const customStartTime = ref('')
const customEndTime = ref('')
const showCustomTimeRangeDialog = ref(false)
const customStartTimeInput = ref('')
const customEndTimeInput = ref('')

const activeFilterCount = computed(() => [
  filters.actor_email,
  filters.action,
  filters.client_ip,
  filters.method,
  filters.auth_method,
  filters.success,
  timeRange.value
].filter((value) => typeof value === 'string' ? value.trim().length > 0 : Boolean(value)).length)

function handleQuerySearch(event: { reason: 'input' | 'enter' | 'clear' }) {
  if (event.reason === 'enter') search()
}

const TIME_RANGE_MINUTES: Record<string, number> = {
  '30m': 30,
  '1h': 60,
  '6h': 6 * 60,
  '24h': 24 * 60,
  '7d': 7 * 24 * 60,
  '30d': 30 * 24 * 60
}

const timeRangeOptions = computed(() => [
  { value: '', label: t('admin.audit.filters.all') },
  { value: '30m', label: t('admin.ops.timeRange.30m') },
  { value: '1h', label: t('admin.ops.timeRange.1h') },
  { value: '6h', label: t('admin.ops.timeRange.6h') },
  { value: '24h', label: t('admin.ops.timeRange.24h') },
  { value: '7d', label: t('admin.ops.timeRange.7d') },
  { value: '30d', label: t('admin.ops.timeRange.30d') },
  {
    value: 'custom',
    label:
      timeRange.value === 'custom' && customStartTime.value && customEndTime.value
        ? `${t('admin.ops.timeRange.custom')} (${formatCustomTimeRangeLabel(customStartTime.value, customEndTime.value)})`
        : t('admin.ops.timeRange.custom')
  }
])

function formatCustomTimeRangeLabel(startTime: string, endTime: string): string {
  const fmt = (raw: string) => {
    const d = new Date(raw)
    if (Number.isNaN(d.getTime())) return raw
    const pad = (n: number) => String(n).padStart(2, '0')
    return `${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}`
  }
  return `${fmt(startTime)} ~ ${fmt(endTime)}`
}

function toDatetimeLocal(d: Date): string {
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}T${pad(d.getHours())}:${pad(d.getMinutes())}`
}

function handleTimeRangeChange(val: string | number | boolean | null) {
  const value = String(val ?? '')
  if (value === 'custom') {
    // 预填：已有自定义值沿用，否则默认最近1小时（本地时区）
    const now = new Date()
    customStartTimeInput.value = customStartTime.value || toDatetimeLocal(new Date(now.getTime() - 60 * 60 * 1000))
    customEndTimeInput.value = customEndTime.value || toDatetimeLocal(now)
    showCustomTimeRangeDialog.value = true
    return
  }
  timeRange.value = value
  search()
}

function handleCustomTimeRangeConfirm() {
  if (!customStartTimeInput.value || !customEndTimeInput.value) return
  customStartTime.value = customStartTimeInput.value
  customEndTime.value = customEndTimeInput.value
  timeRange.value = 'custom'
  showCustomTimeRangeDialog.value = false
  search()
}

function handleCustomTimeRangeCancel() {
  // 未确认不改变当前时间范围；Select 是受控组件，展示值保持不变。
  showCustomTimeRangeDialog.value = false
}

const columns = computed<Column[]>(() => [
  { key: 'created_at', label: t('admin.audit.columns.time') },
  { key: 'actor', label: t('admin.audit.columns.actor') },
  { key: 'action', label: t('admin.audit.columns.action') },
  { key: 'status_code', label: t('admin.audit.columns.result') },
  { key: 'latency_ms', label: t('admin.audit.detail.latency') },
  { key: 'client_ip', label: t('admin.audit.columns.clientIp') },
  { key: 'actions', label: t('common.actions') }
])

const methodOptions = computed(() => [
  { value: '', label: t('admin.audit.filters.all') },
  { value: 'POST', label: 'POST' },
  { value: 'PUT', label: 'PUT' },
  { value: 'PATCH', label: 'PATCH' },
  { value: 'DELETE', label: 'DELETE' },
  { value: 'GET', label: 'GET' }
])

const authMethodOptions = computed(() => [
  { value: '', label: t('admin.audit.filters.all') },
  { value: 'jwt', label: 'JWT' },
  { value: 'admin_api_key', label: 'Admin API Key' },
  { value: 'mcp_oauth', label: 'MCP OAuth' }
])

const resultOptions = computed(() => [
  { value: '', label: t('admin.audit.filters.all') },
  { value: 'true', label: t('admin.audit.filters.resultSuccess') },
  { value: 'false', label: t('admin.audit.filters.resultFailure') }
])

function authMethodLabel(method: string): string {
  const found = authMethodOptions.value.find((o) => o.value === method)
  return found && found.value ? found.label : method
}

function toRFC3339(local: string): string | undefined {
  if (!local) return undefined
  const d = new Date(local)
  if (Number.isNaN(d.getTime())) return undefined
  return d.toISOString()
}

function buildTimeRangeQuery(): { start_time?: string; end_time?: string } {
  if (timeRange.value === 'custom') {
    return {
      start_time: toRFC3339(customStartTime.value),
      end_time: toRFC3339(customEndTime.value)
    }
  }
  const minutes = TIME_RANGE_MINUTES[timeRange.value]
  if (!minutes) return {}
  return { start_time: new Date(Date.now() - minutes * 60 * 1000).toISOString() }
}

function buildQuery() {
  return {
    page: page.value,
    page_size: pageSize.value,
    q: filters.q.trim() || undefined,
    actor_email: filters.actor_email.trim() || undefined,
    action: filters.action.trim() || undefined,
    client_ip: filters.client_ip.trim() || undefined,
    method: filters.method || undefined,
    auth_method: filters.auth_method || undefined,
    success: filters.success || undefined,
    ...buildTimeRangeQuery()
  }
}

async function fetchLogs() {
  loading.value = true
  try {
    const res = await adminAPI.audit.list(buildQuery())
    logs.value = res.items
    total.value = res.total
  } catch (err: any) {
    appStore.showError(err?.message || t('admin.audit.loadFailed'))
  } finally {
    loading.value = false
  }
}

function search() {
  page.value = 1
  fetchLogs()
}

function resetFilters() {
  filters.q = ''
  filters.actor_email = ''
  filters.action = ''
  filters.client_ip = ''
  filters.method = ''
  filters.auth_method = ''
  filters.success = ''
  timeRange.value = ''
  customStartTime.value = ''
  customEndTime.value = ''
  search()
}

function onPageChange(p: number) {
  page.value = p
  fetchLogs()
}

function onPageSizeChange(ps: number) {
  pageSize.value = ps
  page.value = 1
  fetchLogs()
}

// Detail dialog
const detailVisible = ref(false)
const detailLoading = ref(false)
const detail = ref<AuditLog | null>(null)

async function openDetail(id: number) {
  detailVisible.value = true
  detailLoading.value = true
  detail.value = null
  try {
    detail.value = await adminAPI.audit.get(id)
  } catch (err: any) {
    appStore.showError(err?.message || t('admin.audit.loadFailed'))
    detailVisible.value = false
  } finally {
    detailLoading.value = false
  }
}

function prettyBody(body: string): string {
  try {
    return JSON.stringify(JSON.parse(body), null, 2)
  } catch {
    return body
  }
}

// Clear-all flow: confirm → TOTP → clear
const clearConfirmVisible = ref(false)
const clearTotpVisible = ref(false)
const clearTotpCode = ref('')
const clearing = ref(false)
const checkingTotpStatus = ref(false)

// 与其他敏感操作一致：未启用 2FA 时直接提示去个人资料启用 TOTP，
// 而不是弹出一个无法完成的验证码输入框（后端会以 TOTP_NOT_SETUP 拒绝）。
async function openClearDialog() {
  if (checkingTotpStatus.value) return
  checkingTotpStatus.value = true
  try {
    const status = await totpAPI.getStatus()
    if (!status.enabled) {
      appStore.showError(t('stepUp.notEnabled'))
      return
    }
  } catch (err: any) {
    appStore.showError(err?.message || t('admin.audit.loadFailed'))
    return
  } finally {
    checkingTotpStatus.value = false
  }
  clearConfirmVisible.value = true
}

function onClearConfirmed() {
  clearConfirmVisible.value = false
  clearTotpCode.value = ''
  clearTotpVisible.value = true
}

function cancelClearTotp() {
  if (clearing.value) return
  clearTotpVisible.value = false
}

async function submitClear() {
  if (clearTotpCode.value.length !== 6) return
  clearing.value = true
  try {
    const res = await adminAPI.audit.clear(clearTotpCode.value)
    clearTotpVisible.value = false
    appStore.showSuccess(t('admin.audit.clearConfirm.success', { count: res.deleted }))
    search()
  } catch (err: any) {
    appStore.showError(err?.message || t('admin.audit.clearConfirm.failed'))
    clearTotpCode.value = ''
  } finally {
    clearing.value = false
  }
}

// Helpers
function formatTime(iso: string): string {
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return iso
  return d.toLocaleString()
}

function statusText(status: number): string {
  return status < 400 ? t('admin.audit.filters.resultSuccess') : t('admin.audit.filters.resultFailure')
}

function statusTone(status: number): 'success' | 'warning' | 'danger' {
  if (status >= 500) return 'danger'
  if (status >= 400) return 'warning'
  return 'success'
}

onMounted(fetchLogs)
</script>

<style scoped>
.audit-detail-stack { display: grid; gap: var(--p-space-20); padding-block: var(--p-space-8); min-width: 0; color: var(--p-color-text); }
.audit-detail-hero { display: grid; gap: var(--p-space-12); padding: var(--p-space-16); border: 1px solid var(--p-color-border-subtle); border-radius: var(--p-radius-control); background: var(--p-color-surface-muted); }
.audit-detail-heading, .audit-detail-route, .audit-detail-meta { display: flex; align-items: center; flex-wrap: wrap; gap: var(--p-space-8); min-width: 0; }
.audit-detail-action { min-width: 0; overflow-wrap: anywhere; color: var(--p-color-text); font: var(--p-type-body); font-weight: 600; }
.audit-detail-route { padding: var(--p-space-8) var(--p-space-12); border: 1px solid var(--p-color-border-subtle); border-radius: var(--p-radius-control); background: var(--p-color-surface-raised); }
.audit-detail-method { flex: none; padding: 2px var(--p-space-6); border: 1px solid var(--p-color-border-subtle); border-radius: var(--p-radius-small); background: var(--p-color-surface-muted); color: var(--p-color-text-secondary); font: var(--p-type-code); font-weight: 600; }
.audit-detail-code { overflow-wrap: anywhere; color: var(--p-color-text-secondary); font: var(--p-type-code); }
.audit-detail-meta { color: var(--p-color-text-secondary); font: var(--p-type-caption); }
.audit-detail-meta > span { display: inline-flex; align-items: center; gap: var(--p-space-4); min-width: 0; }
.audit-detail-grid { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: var(--p-space-12); }
.audit-detail-card { min-width: 0; padding: var(--p-space-12); border: 1px solid var(--p-color-border-subtle); border-radius: var(--p-radius-control); background: var(--p-color-surface-muted); }
.audit-detail-label { margin: 0; color: var(--p-color-text-secondary); font: var(--p-type-caption); font-weight: 600; }
.audit-detail-value { margin-top: var(--p-space-4); overflow-wrap: anywhere; color: var(--p-color-text); font: var(--p-type-body); font-weight: 600; }
.audit-detail-subvalue { margin-top: var(--p-space-4); overflow-wrap: anywhere; color: var(--p-color-text-secondary); font: var(--p-type-caption); }
.audit-detail-section { display: grid; gap: var(--p-space-6); min-width: 0; }
.audit-detail-code-block { min-width: 0; max-width: 100%; padding: var(--p-space-12); overflow-wrap: anywhere; border: 1px solid var(--p-color-border-subtle); border-radius: var(--p-radius-control); background: var(--p-color-surface-muted); color: var(--p-color-text-secondary); font: var(--p-type-code); line-height: 1.6; white-space: pre-wrap; }
.audit-detail-scroll { max-height: 18rem; overflow: auto; }
.audit-detail-extra { max-height: 12rem; }
@media (max-width: 639px) {
  .audit-detail-grid { grid-template-columns: minmax(0, 1fr); }
}
</style>
