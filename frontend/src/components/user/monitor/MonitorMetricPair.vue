<template>
  <div class="metric-pair">
    <div
      class="metric-value"
    >
      <div
        class="metric-label"
      >
        <PIcon :name="primaryIcon" size="small" />
        <span>{{ primaryLabel }}</span>
      </div>
      <div class="metric-reading">
        {{ primaryValue }}<span>{{ primaryUnit }}</span>
      </div>
    </div>
    <div
      class="metric-value"
    >
      <div
        class="metric-label"
      >
        <PIcon :name="secondaryIcon" size="small" />
        <span>{{ secondaryLabel }}</span>
      </div>
      <div class="metric-reading">
        {{ secondaryValue }}<span>{{ secondaryUnit }}</span>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { PIcon } from '@/components/passion'

defineProps<{
  primaryLabel: string
  primaryValue: string
  primaryUnit: string
  primaryIcon: 'bolt' | 'globe' | 'clock' | 'link'
  secondaryLabel: string
  secondaryValue: string
  secondaryUnit: string
  secondaryIcon: 'bolt' | 'globe' | 'clock' | 'link'
}>()
</script>

<style scoped>
.metric-pair { display: grid; grid-template-columns: repeat(2,minmax(0,1fr)); gap: 12px; margin-top: 16px; }
.metric-value { min-width: 0; }
.metric-label { display: flex; align-items: center; gap: 4px; color: var(--p-color-text-secondary); font: var(--p-type-caption); }
.metric-reading { margin-top: 4px; color: var(--p-color-text); font: var(--p-type-section); font-variant-numeric: tabular-nums; overflow-wrap: anywhere; }
.metric-reading span { margin-left: 2px; color: var(--p-color-text-secondary); font: var(--p-type-caption); }
</style>
