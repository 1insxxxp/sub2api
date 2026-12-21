<template>
  <PDialog
    :open="show"
    :title="title"
    :close-label="t('common.close')"
    width="wide"
    @close="$emit('close')"
  >
    <div v-if="loading" class="monitor-detail-loading" role="status">
      <PSpinner :label="t('common.loading')" />{{ t('common.loading') }}
    </div>
    <PErrorState v-else-if="!detail" :title="t('channelStatus.detailLoadError')" :message="errorMessage" retryable
      :retry-label="t('common.retry')" @retry="monitorId != null && load(monitorId)" />
    <PTable v-else :caption="title" class="monitor-detail-table">
        <thead>
          <tr>
            <th>{{ t('channelStatus.detailColumns.model') }}</th>
            <th>{{ t('channelStatus.detailColumns.latestStatus') }}</th>
            <th>{{ t('channelStatus.detailColumns.latestLatency') }}</th>
            <th>{{ t('channelStatus.detailColumns.availability7d') }}</th>
            <th>{{ t('channelStatus.detailColumns.availability15d') }}</th>
            <th>{{ t('channelStatus.detailColumns.availability30d') }}</th>
            <th>{{ t('channelStatus.detailColumns.avgLatency7d') }}</th>
          </tr>
        </thead>
        <tbody>
          <tr
            v-for="m in detail.models"
            :key="m.model"
          >
            <td class="monitor-detail-model">{{ formatMonitorModel(m.model) }}</td>
            <td>
              <PStatusBadge :tone="statusTone(m.latest_status)" :label="statusLabel(m.latest_status)" />
            </td>
            <td>{{ formatLatency(m.latest_latency_ms) }}</td>
            <td>{{ formatPercent(m.availability_7d) }}</td>
            <td>{{ formatPercent(m.availability_15d) }}</td>
            <td>{{ formatPercent(m.availability_30d) }}</td>
            <td>{{ formatLatency(m.avg_latency_7d_ms) }}</td>
          </tr>
        </tbody>
    </PTable>

    <template #footer>
      <div class="flex justify-end">
        <PButton variant="secondary" @click="$emit('close')">
          {{ t('channelStatus.closeDetail') }}
        </PButton>
      </div>
    </template>
  </PDialog>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores/app'
import { extractApiErrorMessage } from '@/utils/apiError'
import {
  status as fetchChannelMonitorDetail,
  type UserMonitorDetail,
} from '@/api/channelMonitor'
import { PButton, PDialog, PErrorState, PSpinner, PStatusBadge, PTable } from '@/components/passion'
import type { Tone } from '@/components/passion'
import { useChannelMonitorFormat } from '@/composables/useChannelMonitorFormat'

const props = defineProps<{
  show: boolean
  monitorId: number | null
  title: string
}>()

defineEmits<{
  (e: 'close'): void
}>()

const { t } = useI18n()
const appStore = useAppStore()
const { statusLabel, formatLatency, formatPercent, formatMonitorModel } = useChannelMonitorFormat()
function statusTone(status: string): Tone {
  return ({ operational: 'success', degraded: 'warning', failed: 'danger' } as Record<string, Tone>)[status] ?? 'neutral'
}

const detail = ref<UserMonitorDetail | null>(null)
const errorMessage = ref('')
const loading = ref(false)
let requestVersion = 0

async function load(id: number) {
  const version = ++requestVersion
  detail.value = null
  errorMessage.value = ''
  loading.value = true
  try {
    const result = await fetchChannelMonitorDetail(id)
    if (version === requestVersion) detail.value = result
  } catch (err: unknown) {
    if (version !== requestVersion) return
    errorMessage.value = extractApiErrorMessage(err, t('channelStatus.detailLoadError'))
    appStore.showError(errorMessage.value)
  } finally {
    if (version === requestVersion) loading.value = false
  }
}

watch(
  () => [props.show, props.monitorId] as const,
  ([show, id], _, onCleanup) => {
    onCleanup(() => { requestVersion++ })
    if (!show) {
      detail.value = null
      return
    }
    if (id != null) void load(id)
  },
  { immediate: true },
)
</script>

<style scoped>
.monitor-detail-loading { display: flex; align-items: center; justify-content: center; gap: 8px; min-height: 160px; font: var(--p-type-body); color: var(--p-color-text-secondary); }
.monitor-detail-table :deep(table) { min-width: 720px; font-variant-numeric: tabular-nums; }
.monitor-detail-model { overflow-wrap: anywhere; max-width: 240px; font-family: var(--p-font-mono); }
</style>
