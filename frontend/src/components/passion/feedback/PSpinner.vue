<script setup lang="ts">
import { useDocumentVisibility } from '@vueuse/core'

withDefaults(defineProps<{ size?: 16 | 18 | 20 | 24; label: string; announce?: boolean }>(), { size: 18 })
const visibility = useDocumentVisibility()
</script>

<template>
  <span class="p-spinner-wrap" :aria-hidden="announce ? undefined : true">
    <span class="p-spinner" :style="{ width: `${size}px`, height: `${size}px` }" :data-paused="visibility === 'hidden'" />
    <span v-if="announce" role="status" class="p-visually-hidden">{{ label }}</span>
  </span>
</template>
