<script setup lang="ts">
defineProps<{ title: string; unit?: string; range?: string; loading?: boolean; error?: string }>()
</script>

<template>
  <figure class="p-chart" :aria-busy="loading">
    <figcaption>
      <h2>{{ title }}</h2><span v-if="unit || range">{{ [unit, range].filter(Boolean).join(' · ') }}</span>
      <slot name="actions" />
    </figcaption>
    <div v-if="error" role="alert" class="p-danger">{{ error }}</div>
    <slot name="legend" /><slot name="chart" /><slot name="fallback" />
  </figure>
</template>
