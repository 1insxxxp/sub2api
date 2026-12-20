<script setup lang="ts">
defineProps<{ title: string; description?: string }>()
</script>

<template>
  <header class="p-page-header">
    <div><h1>{{ title }}</h1><p v-if="description">{{ description }}</p></div>
    <div v-if="$slots.actions" class="p-actions"><slot name="actions" /></div>
  </header>
</template>
