<script setup lang="ts">
withDefaults(defineProps<{ caption: string; density?: 'compact' | 'default'; stickyHeader?: boolean }>(), { density: 'default', stickyHeader: false })
</script>

<template>
  <div class="p-table-scroll" tabindex="0" role="region" :aria-label="caption" :data-density="density" :data-sticky-header="stickyHeader">
    <table class="p-table"><caption class="p-visually-hidden">{{ caption }}</caption><slot /></table>
  </div>
</template>
