<script setup lang="ts">
import { useDocumentVisibility } from '@vueuse/core'

withDefaults(defineProps<{
  width?: string; height?: string; lines?: number; animated?: boolean; shape?: 'line' | 'rect' | 'circle'
}>(), { height: '16px', lines: 1, shape: 'line' })
const visibility = useDocumentVisibility()
</script>

<template>
  <div class="p-skeleton" aria-hidden="true" :data-shape="shape" :data-animated="animated"
    :data-paused="visibility === 'hidden'" :style="{ width: shape === 'circle' ? (width || height) : (width || '100%') }">
    <span v-for="line in (Number.isSafeInteger(lines) && lines > 0 ? lines : 1)" :key="line"
      :style="{ height: shape === 'circle' ? undefined : height }" />
  </div>
</template>
