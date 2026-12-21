<script setup lang="ts">
import { PSkeleton } from '@/components/passion'
defineProps<{ fullscreen?: boolean }>()
</script>

<template>
  <div class="ops-skeleton" aria-hidden="true">
    <div class="ops-skeleton-heading"><PSkeleton width="180px" height="28px" /><PSkeleton width="100%" height="44px" /></div>
    <div class="ops-skeleton-stats"><PSkeleton v-for="item in 8" :key="item" height="140px" /></div>
    <div class="ops-skeleton-charts"><PSkeleton v-for="item in 3" :key="item" height="280px" /></div>
  </div>
</template>

<style scoped>
.ops-skeleton { display: grid; gap: 24px; min-width: 0; }
.ops-skeleton-heading { display: grid; gap: 16px; }
.ops-skeleton-stats { display: grid; grid-template-columns: repeat(4, minmax(0, 1fr)); gap: 24px; }
.ops-skeleton-charts { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 24px; }
@media (max-width: 800px) { .ops-skeleton-stats, .ops-skeleton-charts { grid-template-columns: repeat(2, minmax(0, 1fr)); } }
@media (max-width: 480px) { .ops-skeleton-charts { grid-template-columns: minmax(0, 1fr); } }
</style>
