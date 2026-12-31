<script setup lang="ts">
import { PSkeleton } from '@/components/passion'
defineProps<{ fullscreen?: boolean }>()
</script>

<template>
  <div class="ops-skeleton" aria-hidden="true">
    <div class="ops-skeleton-heading"><PSkeleton width="180px" height="28px" /><PSkeleton width="100%" height="44px" /></div>
    <div class="ops-summary-grid">
      <PSkeleton class="ops-health" shape="rect" height="196px" />
      <PSkeleton class="ops-traffic" shape="rect" height="220px" />
      <div class="ops-metric-grid"><PSkeleton v-for="item in 4" :key="item" shape="rect" height="196px" /></div>
      <div class="ops-latency-grid"><PSkeleton v-for="item in 3" :key="item" shape="rect" height="220px" /></div>
    </div>
    <div class="ops-resources"><PSkeleton v-for="item in 6" :key="item" shape="rect" height="152px" /></div>
    <div class="ops-skeleton-charts"><PSkeleton v-for="item in 3" :key="item" height="280px" /></div>
  </div>
</template>

<style scoped src="./ops-overview-grid.css"></style>
<style scoped>
.ops-skeleton { display: grid; gap: 12px; min-width: 0; container-type: inline-size; }
.ops-skeleton-heading { display: grid; gap: 16px; }
.ops-skeleton-charts { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 16px; }
@media (max-width: 800px) { .ops-skeleton-charts { grid-template-columns: repeat(2, minmax(0, 1fr)); } }
@media (max-width: 480px) { .ops-skeleton-charts { grid-template-columns: minmax(0, 1fr); } }
</style>
