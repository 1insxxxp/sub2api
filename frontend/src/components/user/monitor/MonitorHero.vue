<template>
  <section class="monitor-summary">
    <PSegmentedControl :model-value="window" :options="windowOptions" :label="t('channelMonitorV2.timeRange')"
      @update:model-value="emit('update:window', $event)" />
    <PStatusBadge :tone="overallStatus === 'operational' ? 'success' : 'warning'" :label="overallLabel" />
    <div class="refresh-tools">
      <PIconButton icon="refresh" variant="secondary" :label="t('common.refresh')" :loading="loading" @click="emit('refresh')" />
      <template v-if="autoRefresh">
        <PSwitch :model-value="autoRefresh.enabled.value" :label="t('common.autoRefresh.title')" @update:model-value="autoRefresh.setEnabled" />
        <PSelect :model-value="autoRefresh.intervalSeconds.value" :options="intervalOptions" :label="t('common.autoRefresh.title')"
          @update:model-value="value => { if (value != null) autoRefresh?.setInterval(value) }" />
        <span v-if="autoRefresh.enabled.value" class="refresh-countdown">{{ t('common.autoRefresh.countdown', { seconds: autoRefresh.countdown.value }) }}</span>
      </template>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { PIconButton, PSegmentedControl, PSelect, PStatusBadge, PSwitch } from '@/components/passion'
export type MonitorWindow = '7d' | '15d' | '30d'
export type OverallStatus = 'operational' | 'degraded'

const props = defineProps<{
  overallStatus: OverallStatus
  intervalSeconds: number
  window: MonitorWindow
  loading: boolean
  autoRefresh?: {
    enabled: { value: boolean }
    intervalSeconds: { value: number }
    countdown: { value: number }
    intervals: readonly number[]
    setEnabled: (v: boolean) => void
    setInterval: (v: number) => void
  }
}>()

const emit = defineEmits<{
  (e: 'update:window', value: MonitorWindow): void
  (e: 'refresh'): void
}>()

const { t } = useI18n()

const windowOptions = computed<{ value: MonitorWindow; label: string }[]>(() => [
  { value: '7d', label: t('channelStatus.windowTab.7d') },
  { value: '15d', label: t('channelStatus.windowTab.15d') },
  { value: '30d', label: t('channelStatus.windowTab.30d') },
])

const overallLabel = computed(() => t(`channelStatus.overall.${props.overallStatus}`))
const intervalOptions = computed(() => (props.autoRefresh?.intervals ?? []).map(value => ({ value, label: t('common.autoRefresh.seconds', { n: value }) })))
</script>

<style scoped>
.monitor-summary, .refresh-tools { display: flex; flex-wrap: wrap; align-items: center; gap: var(--p-space-8); }
.monitor-summary { margin-bottom: var(--p-space-16); }
.refresh-tools { margin-inline-start: auto; }
.refresh-tools :deep(.p-select) { width: 112px; }
.refresh-countdown { font: var(--p-type-caption); color: var(--p-color-text-secondary); font-variant-numeric: tabular-nums; }
</style>
