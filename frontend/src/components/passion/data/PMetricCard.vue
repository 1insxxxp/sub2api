<script setup lang="ts">
import PIcon from '../controls/PIcon.vue'
import type { IconName } from '../types'

defineProps<{
  icon: IconName
  accent?: 'brand' | 'info' | 'violet' | 'green' | 'amber' | 'muted'
}>()
</script>

<template>
  <div class="p-metric-card" :data-accent="accent">
    <span class="p-metric-mark" aria-hidden="true"><PIcon :name="icon" size="small" /></span>
    <slot />
  </div>
</template>

<style scoped>
.p-metric-card {
  --accent: var(--p-color-brand);
  --inset: var(--p-space-16);
  --mark: 28px;
  position: relative;
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  min-width: 0;
  gap: var(--p-space-4);
  padding: var(--inset);
  border: 1px solid var(--p-color-border-subtle);
  border-radius: var(--p-radius-surface);
  background: var(--p-color-surface);
  background: linear-gradient(125deg, var(--p-color-surface), color-mix(in srgb, var(--accent) 2%, var(--p-color-surface)));
  box-shadow: var(--workspace-panel-shadow, 0 1px 2px color-mix(in srgb, var(--p-color-text) 4%, transparent));
  font-variant-numeric: tabular-nums;
  overflow-wrap: anywhere;
}
.p-metric-card[data-accent="green"] { --accent: var(--p-color-chart5); }
.p-metric-card[data-accent="info"] { --accent: var(--p-color-info); }
.p-metric-card[data-accent="violet"] { --accent: var(--p-color-chart2); }
.p-metric-card[data-accent="amber"] { --accent: var(--p-color-chart3); }
.p-metric-card[data-accent="muted"] { --accent: var(--p-color-chart6); }
.p-metric-mark {
  position: absolute;
  inset-block-start: var(--inset);
  inset-inline-end: var(--inset);
  display: grid;
  place-items: center;
  width: var(--mark);
  height: var(--mark);
  color: var(--accent);
  border-radius: var(--p-radius-control);
  background: color-mix(in srgb, var(--accent) 8%, var(--p-color-surface));
}
.p-metric-card :deep(.p-stat) { width: 100%; min-width: 0; }
.p-metric-card :deep(.p-stat dt) { min-height: var(--mark); padding-inline-end: calc(var(--mark) + var(--p-space-4)); }
.p-metric-card :deep(.p-stat dd:first-of-type) { margin-block-start: var(--p-space-4); font: var(--p-type-page); }
.p-metric-card :deep(.p-stat small) { font: var(--p-type-caption); color: var(--p-color-text-secondary); }
.p-metric-card :deep(.p-help) { font: var(--p-type-caption); margin-top: var(--p-space-4); }
@supports not (container-type: inline-size) {
  @media (max-width: 855px) {
    .p-metric-card { --inset: var(--p-space-8); --mark: 20px; }
    .p-metric-card :deep(.p-stat dt) { font: var(--p-type-caption); }
    .p-metric-card :deep(.p-stat dd:first-of-type) { font-size: 1rem; }
  }
}
@container (max-width: 855px) {
  .p-metric-card { --inset: var(--p-space-12); --mark: 24px; }
  .p-metric-card :deep(.p-stat dt) { font: var(--p-type-caption); }
  .p-metric-card :deep(.p-stat dd:first-of-type) { font-size: 1.25rem; }
}
@container (max-width: 350px) {
  .p-metric-card { --inset: var(--p-space-8); --mark: 20px; }
  .p-metric-card :deep(.p-stat dd:first-of-type) { font-size: 1.0625rem; }
}
</style>
