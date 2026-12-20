<script setup lang="ts">
defineProps<{ caption: string }>()
</script>

<template>
  <div class="p-table-scroll" tabindex="0" role="region" :aria-label="caption">
    <table class="p-table"><caption class="p-visually-hidden">{{ caption }}</caption><slot /></table>
  </div>
</template>
