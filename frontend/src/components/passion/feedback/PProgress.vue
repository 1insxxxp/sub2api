<script setup lang="ts">
withDefaults(defineProps<{ label: string; value?: number | null; max?: number; valueText?: string }>(), { max: 100 })
</script>

<template>
  <progress class="p-progress" :aria-label="label" :value="value ?? undefined" :max="max" :aria-valuetext="valueText" />
</template>
