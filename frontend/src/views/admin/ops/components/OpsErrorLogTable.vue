<template>
  <div class="ops-error-records">
    <div class="ops-error-records-body">
      <IpGeoBatchToolbar passion :ips="rows.map((r) => r.client_ip)" @failed="emit('ipGeoBatchFailed')" />

      <PDataTable
        :caption="t('admin.ops.errorDetails.viewErrors')"
        :columns="columns"
        :rows="rows"
        row-key="id"
        mobile-subtitle="user"
        :desktop-from="768"
        :loading="loading"
        clickable-rows
        :sort="sort"
        @update:sort="onSort"
        @row-activate="(row) => emit('openErrorDetail', row.id)"
      >
        <template #cell-created_at="{ row }">
          <span
            class="ops-error-secondary"
            :title="row.request_id || row.client_request_id"
          >{{ formatDateTime(row.created_at) }}</span>
        </template>

        <template #cell-type="{ row }">
          <PBadge :tone="getTypeBadge(row).tone">{{ getTypeBadge(row).label }}</PBadge>
        </template>

        <template #cell-endpoint="{ row }">
          <div class="ops-error-endpoints">
            <div>
              <span class="ops-error-secondary">{{ t('usage.inbound') }}</span>
              <span>{{ row.inbound_endpoint?.trim() || '-' }}</span>
            </div>
            <div v-if="row.upstream_endpoint">
              <span class="ops-error-secondary">{{ t('usage.upstream') }}</span>
              <span>{{ row.upstream_endpoint?.trim() || '-' }}</span>
            </div>
          </div>
        </template>

        <template #cell-platform="{ row }">
          <span>{{ row.platform || '-' }}</span>
        </template>

        <template #cell-model="{ row }">
          <div v-if="hasModelMapping(row)" class="ops-error-model" dir="auto">
            <div>{{ row.requested_model }}</div>
            <div class="ops-error-secondary"><PIcon name="arrowRight" size="small" />{{ row.upstream_model }}</div>
          </div>
          <span v-else-if="displayModel(row)" class="ops-error-model" dir="auto">{{ displayModel(row) }}</span>
          <span v-else class="ops-error-secondary">-</span>
        </template>

        <template #cell-group="{ row }">
          <PBadge
            v-if="row.group_id"
            :title="t('admin.ops.errorLog.id') + ' ' + row.group_id"
          >
            {{ row.group_name || '#' + row.group_id }}
          </PBadge>
          <span v-else class="ops-error-secondary">-</span>
        </template>

        <template #cell-user="{ row }">
          <div v-if="row.user_id" class="ops-error-identity" dir="auto">
            <button
              v-if="userClickable && row.user_email"
              type="button"
              class="ops-error-user"
              :title="t('admin.usage.clickToViewBalance')"
              @click.stop="emit('userClick', row.user_id, row.user_email)"
            >
              {{ row.user_email }}
            </button>
            <span v-else>{{ row.user_email || '-' }}</span>
            <span class="ops-error-secondary">#{{ row.user_id }}</span>
          </div>
          <span v-else class="ops-error-secondary">-</span>
        </template>

        <template #cell-api_key="{ row }">
          <div v-if="row.api_key_id || row.api_key_name" class="ops-error-identity" dir="auto">
            <span>{{ row.api_key_name || '#' + row.api_key_id }}</span>
            <PBadge v-if="row.api_key_deleted" tone="danger">{{ t('admin.ops.errorLog.keyDeletedBadge') }}</PBadge>
          </div>
          <span v-else class="ops-error-secondary">-</span>
        </template>

        <template #cell-account="{ row }">
          <span
            v-if="row.account_id"
            class="ops-error-name" dir="auto"
            :title="t('admin.ops.errorLog.accountId') + ' ' + row.account_id"
          >{{ row.account_name || '#' + row.account_id }}</span>
          <span v-else class="ops-error-secondary">-</span>
        </template>

        <template #cell-category="{ row }">
          <span>
            {{ t('usage.errors.categories.' + mapErrorCategory(row.phase, row.type, row.client_canceled)) }}
          </span>
        </template>

        <template #cell-status="{ row }">
          <div class="ops-error-statuses">
            <PBadge data-testid="error-downstream-status" :title="row.client_canceled ? t('usage.errors.downstreamStatus') : undefined" :tone="statusTone(errorDisplayStatus(row))">
              {{ errorDisplayStatus(row) || '—' }}
            </PBadge>
            <PBadge v-if="row.client_canceled" data-testid="error-client-canceled" :title="t('usage.errors.clientCanceledHint')" tone="warning">{{ t('usage.errors.categories.client_cancel') }}</PBadge>
            <PBadge
              v-if="row.severity && !row.client_canceled"
              :tone="severityTone(row.severity)"
            >{{ row.severity }}</PBadge>
            <PBadge
              v-if="row.request_type != null && row.request_type > 0"
            >{{ formatRequestType(row.request_type) }}</PBadge>
          </div>
        </template>

        <template #cell-message="{ row }">
          <span v-if="row.client_canceled" class="ops-error-message" :title="t('usage.errors.clientCanceledHint')">{{ t('usage.errors.clientCanceledHint') }}</span>
          <span
            v-else-if="row.message"
            class="ops-error-message" dir="auto"
            :title="row.message"
          >{{ formatSmartMessage(row.message) || '-' }}</span>
          <span v-else class="ops-error-secondary">-</span>
        </template>

        <template #cell-user_agent="{ row }">
          <span
            v-if="row.user_agent"
            class="ops-error-agent"
            :title="row.user_agent"
          >{{ row.user_agent }}</span>
          <span v-else class="ops-error-secondary">-</span>
        </template>

        <template #cell-client_ip="{ row }">
          <div @click.stop>
            <div v-if="row.client_ip">
              <span class="ops-error-ip">{{ row.client_ip }}</span>
              <IpGeoCell passion :ip="row.client_ip" />
            </div>
            <span v-else class="ops-error-secondary">-</span>
          </div>
        </template>

        <template #cell-actions="{ row }">
          <PIconButton icon="eye" :label="t('admin.ops.errorLog.details')" @click.stop="emit('openErrorDetail', row.id)" />
        </template>

        <template #empty><PEmptyState :title="t('admin.ops.errorLog.noErrors')" illustration="empty" /></template>
      </PDataTable>
    </div>

    <div class="ops-error-pagination">
      <PPagination :label="t('nav.adminUsage')" :previous-label="t('pagination.previous')" :next-label="t('pagination.next')" :size-label="t('pagination.perPage')" :page-size-options="[10, 20, 50, 100]" :loading="loading"
        v-if="total > 0"
        :total="total"
        :page="page"
        :page-size="pageSize"
        @update:page="emit('update:page', $event)"
        @update:pageSize="emit('update:pageSize', $event)"
      />
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { PBadge, PDataTable, PEmptyState, PIcon, PIconButton, PPagination, type Tone } from '@/components/passion'
import IpGeoCell from '@/components/common/IpGeoCell.vue'
import IpGeoBatchToolbar from '@/components/common/IpGeoBatchToolbar.vue'
import type { OpsErrorLog } from '@/api/admin/ops'
import type { PDataTableColumn, PDataTableSort } from '@/components/passion'
import { formatDateTime } from '../utils/opsFormatters'
import { mapErrorCategory } from '@/utils/errorCategory'
import { errorDisplayStatus, mapErrorSortKey } from '@/utils/errorBadges'

const { t } = useI18n()

// 列序对齐管理端用量明细:身份(用户→Key→账号)→ 请求形态(平台→模型→端点→分组→类型)
// → 结果(状态→消息)→ 时间→UA→IP→操作
const allColumns = computed<PDataTableColumn[]>(() => [
  { key: 'user', mobileRole: 'detail', label: t('admin.ops.errorLog.user') },
  { key: 'api_key', mobileRole: 'detail', label: t('admin.ops.errorLog.apiKey') },
  { key: 'account', mobileRole: 'summary', label: t('admin.ops.errorLog.account') },
  { key: 'platform', mobileRole: 'detail', label: t('admin.ops.errorLog.platform') },
  { key: 'model', mobileRole: 'identity', label: t('admin.ops.errorLog.model'), sortable: true },
  { key: 'endpoint', mobileRole: 'detail', label: t('admin.ops.errorLog.endpoint') },
  { key: 'group', mobileRole: 'detail', label: t('admin.ops.errorLog.group') },
  { key: 'type', mobileRole: 'detail', label: t('admin.ops.errorLog.type') },
  { key: 'category', mobileRole: 'detail', label: t('usage.errors.category') },
  { key: 'status', mobileRole: 'status', label: t('admin.ops.errorLog.status'), sortable: true },
  { key: 'message', mobileRole: 'summary', label: t('admin.ops.errorLog.message') },
  { key: 'created_at', mobileRole: 'summary', label: t('admin.ops.errorLog.time'), sortable: true },
  { key: 'user_agent', mobileRole: 'detail', label: t('usage.userAgent') },
  { key: 'client_ip', mobileRole: 'detail', label: t('admin.ops.errorLog.ip') },
  { key: 'actions', mobileRole: 'actions', label: t('admin.ops.errorLog.action') },
])

// 传入 visibleColumnKeys 时按其过滤(列设置);未传则全量(Ops 弹窗等使用方)
const columns = computed<PDataTableColumn[]>(() => {
  const visibleColumns = props.visibleColumnKeys
    ? allColumns.value.filter((c) => props.visibleColumnKeys!.includes(c.key))
    : allColumns.value
  if (!props.summaryFirst) return visibleColumns

  return [
    ...visibleColumns.filter((c) => c.key === 'created_at'),
    ...visibleColumns.filter((c) => c.key === 'message'),
    ...visibleColumns.filter((c) => c.key !== 'created_at' && c.key !== 'message'),
  ]
})

function isUpstreamRow(log: OpsErrorLog): boolean {
  const phase = String(log.phase || '').toLowerCase()
  const owner = String(log.error_owner || '').toLowerCase()
  return phase === 'upstream' && owner === 'provider'
}

function hasModelMapping(log: OpsErrorLog): boolean {
  const requested = String(log.requested_model || '').trim()
  const upstream = String(log.upstream_model || '').trim()
  return !!requested && !!upstream && requested !== upstream
}

function displayModel(log: OpsErrorLog): string {
  const upstream = String(log.upstream_model || '').trim()
  if (upstream) return upstream
  const requested = String(log.requested_model || '').trim()
  if (requested) return requested
  return String(log.model || '').trim()
}

function formatRequestType(type: number | null | undefined): string {
  switch (type) {
    case 1: return t('admin.ops.errorLog.requestTypeSync')
    case 2: return t('admin.ops.errorLog.requestTypeStream')
    case 3: return t('admin.ops.errorLog.requestTypeWs')
    default: return ''
  }
}

function getTypeBadge(log: OpsErrorLog): { label: string; tone: Tone } {
  const phase = String(log.phase || '').toLowerCase()
  const owner = String(log.error_owner || '').toLowerCase()

  if (isUpstreamRow(log)) {
    return { label: t('admin.ops.errorLog.typeUpstream'), tone: 'danger' }
  }
  if (phase === 'request' && owner === 'client') {
    return { label: t('admin.ops.errorLog.typeRequest'), tone: 'warning' }
  }
  if (phase === 'auth' && owner === 'client') {
    return { label: t('admin.ops.errorLog.typeAuth'), tone: 'info' }
  }
  if (phase === 'account_auth') {
    return { label: t('admin.ops.errorLog.typeAccountAuth'), tone: 'warning' }
  }
  if (phase === 'routing' && owner === 'platform') {
    return { label: t('admin.ops.errorLog.typeRouting'), tone: 'info' }
  }
  if (phase === 'internal' && owner === 'platform') {
    return { label: t('admin.ops.errorLog.typeInternal'), tone: 'neutral' }
  }

  const fallback = phase || owner || t('common.unknown')
  return { label: fallback, tone: 'neutral' }
}

interface Props {
  rows: OpsErrorLog[]
  total: number
  loading: boolean
  page: number
  pageSize: number
  /** 用户邮箱可点击(emit userClick),仅在有弹窗承接的使用方开启 */
  userClickable?: boolean
  /** 列设置:仅显示这些 key 的列;不传则全量 */
  visibleColumnKeys?: string[]
  /** 运维弹窗优先展示时间和响应内容 */
  summaryFirst?: boolean
  /** 嵌入统一卡片内使用：去掉自身卡片外观 */
  flat?: boolean
}

interface Emits {
  (e: 'openErrorDetail', id: number): void
  (e: 'update:page', value: number): void
  (e: 'update:pageSize', value: number): void
  (e: 'ipGeoBatchFailed'): void
  (e: 'sort', sortBy: string, sortOrder: 'asc' | 'desc'): void
  (e: 'userClick', userId: number, email?: string): void
}

const props = defineProps<Props>()
const emit = defineEmits<Emits>()

const sort = ref<PDataTableSort>({ key: 'created_at', direction: 'desc' })

function onSort(next: PDataTableSort | null) {
  // The error log API requires a direction even when the table clears its sort.
  sort.value = next ?? { key: sort.value.key, direction: 'asc' }
  emit('sort', mapErrorSortKey(sort.value.key), sort.value.direction)
}

function statusTone(code: number): Tone {
  return code >= 500 ? 'danger' : code >= 400 ? 'warning' : 'neutral'
}
function severityTone(severity: string): Tone {
  return severity === 'P0' ? 'danger' : severity === 'P1' || severity === 'P2' ? 'warning' : 'info'
}

function formatSmartMessage(msg: string): string {
  if (!msg) return ''

  if (msg.startsWith('{') || msg.startsWith('[')) {
    try {
      const obj = JSON.parse(msg)
      if (obj?.error?.message) return String(obj.error.message)
      if (obj?.message) return String(obj.message)
      if (obj?.detail) return String(obj.detail)
      if (typeof obj === 'object') return JSON.stringify(obj).substring(0, 150)
    } catch {
      // ignore parse error
    }
  }

  if (msg.includes('context deadline exceeded')) return t('admin.ops.errorLog.commonErrors.contextDeadlineExceeded')
  if (msg.includes('connection refused')) return t('admin.ops.errorLog.commonErrors.connectionRefused')
  if (msg.toLowerCase().includes('rate limit')) return t('admin.ops.errorLog.commonErrors.rateLimit')

  return msg.length > 200 ? msg.substring(0, 200) + '...' : msg
}
</script>

<style scoped>
.ops-error-records { display: flex; flex-direction: column; min-block-size: 0; block-size: 100%; gap: var(--p-space-12); color: var(--p-color-text); font: var(--p-type-body); }
.ops-error-records-body { display: flex; flex: 1; flex-direction: column; min-block-size: 0; overflow: hidden; }
.ops-error-secondary, .ops-error-message, .ops-error-agent, .ops-error-ip { color: var(--p-color-text-secondary); }
.ops-error-statuses, .ops-error-identity { display: flex; align-items: center; flex-wrap: wrap; gap: var(--p-space-4); }
.ops-error-identity, .ops-error-name, .ops-error-model { min-inline-size: 0; overflow-wrap: anywhere; }
.ops-error-model { font: var(--p-type-code); }
.ops-error-model svg { display: inline-block; margin-inline-end: var(--p-space-4); vertical-align: middle; }
.ops-error-user { min-block-size: var(--p-size-control-compact); color: var(--p-color-primary); text-align: start; overflow-wrap: anywhere; text-decoration: underline; text-decoration-style: dotted; text-underline-offset: 3px; }
.ops-error-user:focus-visible { outline: 2px solid var(--p-color-focus); outline-offset: 2px; }
.ops-error-endpoints { display: grid; max-inline-size: 320px; gap: var(--p-space-4); font: var(--p-type-caption); overflow-wrap: anywhere; }
.ops-error-endpoints > div { display: flex; flex-wrap: wrap; column-gap: var(--p-space-4); }
.ops-error-message, .ops-error-agent { display: block; max-inline-size: 280px; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
.ops-error-agent { max-inline-size: 320px; }
.ops-error-ip { font: var(--p-type-code); }
.ops-error-pagination { flex-shrink: 0; }
@media (max-width: 767px) {
  .ops-error-user { min-block-size: var(--p-size-touch-target); }
  .ops-error-message, .ops-error-agent { max-inline-size: 100%; white-space: normal; overflow-wrap: anywhere; }
}
</style>
