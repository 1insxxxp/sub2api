<script setup lang="ts">
defineProps<{ title: string; description?: string }>()
</script>

<template>
  <div class="p-empty" role="status">
    <strong>{{ title }}</strong><span v-if="description">{{ description }}</span><slot name="action" />
  </div>
</template>
