<template>
  <div v-if="loading && !items.length" class="monitor-grid" aria-busy="true" :aria-label="t('common.loading')">
    <PSkeleton v-for="i in 6" :key="i" shape="rect" height="240px" animated />
  </div>
  <PEmptyState v-else-if="!items.length" illustration="empty" :title="t('channelStatus.empty.title')"
    :description="t('channelStatus.empty.description')" />
  <div v-else class="monitor-grid">
    <MonitorCard v-for="item in items" :key="item.id" :item="item" :window="window"
      :availability-value="resolveAvailability(item)" :countdown-seconds="countdownSeconds" @click="emit('cardClick', item)" />
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import type { UserMonitorView, UserMonitorDetail } from '@/api/channelMonitor'
import { PEmptyState, PSkeleton } from '@/components/passion'
import MonitorCard from './MonitorCard.vue'

const props = defineProps<{
  items: UserMonitorView[]
  window: '7d' | '15d' | '30d'
  countdownSeconds: number
  loading: boolean
  detailCache: Record<number, UserMonitorDetail>
}>()

const emit = defineEmits<{
  (e: 'cardClick', item: UserMonitorView): void
}>()

const { t } = useI18n()

function resolveAvailability(item: UserMonitorView): number | null {
  if (props.window === '7d') {
    return item.availability_7d ?? null
  }
  const detail = props.detailCache[item.id]
  if (!detail) return null
  const primary = detail.models.find(m => m.model === item.primary_model)
  if (!primary) return null
  return props.window === '15d' ? primary.availability_15d ?? null : primary.availability_30d ?? null
}
</script>

<style scoped>
.monitor-grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(min(100%, 340px), 1fr)); gap: var(--p-space-16); }
</style>
