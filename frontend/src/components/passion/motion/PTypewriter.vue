<script setup lang="ts">
withDefaults(defineProps<{ text: string; running?: boolean }>(), { running: true })
</script>

<template>
  <span class="p-typewriter" :data-running="running" :aria-label="text">
    <span aria-hidden="true">{{ text }}</span>
  </span>
</template>

<style scoped>
.p-typewriter { display: inline-block; }
.p-typewriter > span { display: inline-block; animation: reveal 1.8s steps(24, end) both; }
.p-typewriter[data-running="false"] > span { animation: none; }
@keyframes reveal { from { clip-path: inset(0 100% 0 0); } to { clip-path: inset(0); } }
@media (prefers-reduced-motion: reduce) { .p-typewriter > span { animation: none; } }
</style>
