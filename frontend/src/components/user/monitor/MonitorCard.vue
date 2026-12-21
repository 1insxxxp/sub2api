<template>
  <button
    type="button"
    class="monitor-card flex w-full min-w-0 flex-col text-left"
    @click="emit('click')"
  >
    <!-- Header: icon + name/model + status chip -->
    <div class="flex items-start gap-3">
      <span
        class="provider-icon"
      >
        <ProviderIcon :provider="item.provider" :size="20" />
      </span>
      <div class="flex-1 min-w-0">
        <div class="text-base font-semibold [overflow-wrap:anywhere]">
          {{ item.name }}
        </div>
        <div class="mt-0.5 flex flex-wrap items-center gap-1.5 min-w-0">
          <PBadge>
            {{ providerLabel(item.provider) }}
          </PBadge>
          <!-- 纯配额模式主模型是占位符 "quota"，展示层替换为本地化「配额」标签 -->
          <span class="font-mono text-xs [overflow-wrap:anywhere] monitor-muted">
            {{ formatMonitorModel(item.primary_model) }}
          </span>
          <span
            v-if="item.group_name"
            class="monitor-group"
          >
            {{ item.group_name }}
          </span>
        </div>
      </div>
      <PBadge :tone="statusTone" class="shrink-0">
        {{ statusLabel(item.primary_status) }}
      </PBadge>
    </div>

    <!-- Metrics -->
    <MonitorMetricPair
      primary-icon="bolt"
      :primary-label="t('monitorCommon.dialogLatency')"
      :primary-value="formatLatency(item.primary_latency_ms)"
      primary-unit="ms"
      secondary-icon="globe"
      :secondary-label="t('monitorCommon.endpointPing')"
      :secondary-value="formatLatency(item.primary_ping_latency_ms)"
      secondary-unit="ms"
    />

    <!-- 配额模式：最新用量/余额快照（服务端已按系统开关剥离，此处 flag 为纵深防御） -->
    <MonitorQuotaView v-if="quotaVisible" :snapshot="item.latest_quota" class="mt-2" />

    <!-- Divider -->
    <div class="monitor-divider"></div>

    <!-- Availability row -->
    <MonitorAvailabilityRow
      :window-label="availabilityLabel"
      :value="availabilityValue"
      :samples-label="extraModelsCountLabel"
    />

    <!-- Timeline -->
    <MonitorTimeline
      :buckets="item.timeline"
      :countdown-seconds="countdownSeconds"
    />
  </button>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { UserMonitorView } from '@/api/channelMonitor'
import { PBadge, type Tone } from '@/components/passion'
import { useChannelMonitorFormat } from '@/composables/useChannelMonitorFormat'
import { isChannelMonitorQuotaVisible } from '@/utils/featureFlags'
import ProviderIcon from './ProviderIcon.vue'
import MonitorMetricPair from './MonitorMetricPair.vue'
import MonitorAvailabilityRow from './MonitorAvailabilityRow.vue'
import MonitorTimeline from './MonitorTimeline.vue'
import MonitorQuotaView from '@/components/common/MonitorQuotaView.vue'

const props = defineProps<{
  item: UserMonitorView
  window: '7d' | '15d' | '30d'
  availabilityValue: number | null
  countdownSeconds: number
}>()

const emit = defineEmits<{
  (e: 'click'): void
}>()

const { t } = useI18n()
const {
  statusLabel,
  providerLabel,
  formatLatency,
  formatMonitorModel,
} = useChannelMonitorFormat()

const quotaVisible = computed(
  () => isChannelMonitorQuotaVisible() && !!props.item.latest_quota
)

const availabilityLabel = computed(() => {
  const win = t(`channelStatus.windowTab.${props.window}`)
  return `${t('monitorCommon.availabilityPrefix')} · ${win}`
})

const extraModelsCountLabel = computed(() => {
  const count = props.item.extra_models?.length ?? 0
  if (count === 0) return undefined
  return t('monitorCommon.extraModelsCount', { n: count })
})
const statusTone = computed<Tone>(() => ({ operational: 'success', degraded: 'warning', failed: 'danger', error: 'neutral' }[props.item.primary_status] as Tone | undefined) ?? 'neutral')
</script>

<style scoped>
.monitor-card { color: var(--p-color-text); background: var(--p-color-surface); border: 1px solid var(--p-color-border-subtle); border-radius: var(--p-radius-surface); padding: var(--p-space-16); }
.monitor-card:hover { border-color: var(--p-color-brand); }
.monitor-card:focus-visible { outline: 2px solid var(--p-color-focus); outline-offset: 2px; }
.provider-icon { display: grid; place-items: center; width: 36px; height: 36px; flex: none; border-radius: var(--p-radius-control); background: var(--p-color-surface-muted); color: var(--p-color-text); }
.monitor-muted { color: var(--p-color-text-secondary); }
.monitor-divider { margin-top: 16px; border-top: 1px solid var(--p-color-border-subtle); }
.monitor-group { padding: 2px 6px; border-radius: var(--p-radius-small); background: var(--p-color-surface-muted); color: var(--p-color-text-secondary); font: var(--p-type-caption); overflow-wrap: anywhere; }
</style>
