<template>
  <div class="monitor-metric" :title="title || undefined" :data-state="resolvedState ?? (missingValue ? 'unknown' : 'neutral')">
    <span>{{ label }}</span>
    <strong>{{ value }}</strong>
    <div v-if="detailParts.length > 1" class="metric-detail">
      <span v-for="(part, index) in detailParts" :key="index" class="whitespace-nowrap">{{ part }}</span>
    </div>
    <small v-else-if="detail">{{ detail }}</small>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import type { HealthState } from '@/api/channelMonitorV2'

const props = defineProps<{
  label: string
  value: string
  detail: string
  state?: HealthState
  /** Exact numeric tooltip (e.g. uncompacted RPM/TPM). */
  title?: string
}>()

/** Split "AVG 475ms · P90 800ms" into chips so nothing is ellipsized. */
const detailParts = computed(() => {
  const raw = (props.detail || '').trim()
  if (!raw || raw === '-') return []
  return raw
    .split(/\s*[·|]\s*/)
    .map((part) => part.trim())
    .filter(Boolean)
})

const missingValue = computed(() => {
  const value = (props.value || '').trim()
  return value === '' || value === '-' || value === '—'
})

const resolvedState = computed(() => (missingValue.value ? undefined : props.state))
</script>

<style scoped>
.monitor-metric { min-width: 0; padding: 8px 12px; font: var(--p-type-caption); color: var(--p-color-text-secondary); overflow-wrap: anywhere; font-variant-numeric: tabular-nums; }
.monitor-metric strong { display: block; margin-block: 4px; font: var(--p-type-metric); color: var(--p-color-text); }
.monitor-metric[data-state="healthy"] strong { color: var(--p-color-success); }
.monitor-metric[data-state="warning"] strong { color: var(--p-color-warning); }
.monitor-metric[data-state="critical"] strong { color: var(--p-color-danger); }
.monitor-metric[data-state="unknown"] strong { color: var(--p-color-text-secondary); }
.metric-detail { display: flex; flex-wrap: wrap; column-gap: 8px; }
.monitor-metric small { font: inherit; }
@media (max-width: 639px) { .monitor-metric { padding: 6px; } .monitor-metric strong { font: var(--p-type-section); } }
</style>
