<script setup lang="ts">
withDefaults(defineProps<{ running?: boolean }>(), { running: true })
</script>

<template>
  <svg class="p-flow" viewBox="0 0 440 190" fill="none" aria-hidden="true" :data-running="running">
    <path class="p-flow-base" d="M16 95C95 95 94 30 220 30s125 130 204 130" />
    <path class="p-flow-base" d="M16 95C95 95 94 160 220 160s125-130 204-130" />
    <path class="p-flow-signal" pathLength="100" d="M16 95C95 95 94 30 220 30s125 130 204 130" />
    <path class="p-flow-signal p-flow-delay" pathLength="100" d="M16 95C95 95 94 160 220 160s125-130 204-130" />
  </svg>
</template>

<style scoped>
.p-flow { display: block; width: 100%; overflow: visible; }
.p-flow-base { stroke: var(--p-color-border-control); stroke-width: 1.5; stroke-dasharray: 4 7; }
.p-flow-signal { stroke: var(--p-color-brand); stroke-width: 2; stroke-linecap: round; stroke-dasharray: 5 95; animation: flow 4s linear infinite; }
.p-flow-delay { animation-delay: -2s; }
.p-flow[data-running="false"] .p-flow-signal { animation-play-state: paused; }
@keyframes flow { to { stroke-dashoffset: -100; } }
@media (prefers-reduced-motion: reduce) { .p-flow-signal { animation: none; } }
</style>
