<script setup lang="ts">
defineProps<{ label: string; value?: string | number | null; unit?: string; trend?: string; loading?: boolean }>()
</script>

<template>
  <dl class="p-stat" :aria-busy="loading">
    <dt>{{ label }}</dt>
    <dd>{{ loading ? '…' : value ?? '-' }}<small v-if="unit && value != null && !loading">{{ unit }}</small></dd>
    <dd v-if="trend" class="p-help">{{ trend }}</dd>
  </dl>
</template>
