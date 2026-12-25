<script setup lang="ts">
defineOptions({ inheritAttrs: false })
defineProps<{ label: string; indeterminate?: boolean; hideLabel?: boolean }>()
const value = defineModel<boolean>({ required: true })
</script>

<template>
  <label class="p-check">
    <input v-model="value" v-bind="$attrs" type="checkbox" :indeterminate="indeterminate" />
    <span :class="{ 'p-visually-hidden': hideLabel }">
      {{ label }}
      <span v-if="$slots.description" class="p-check-description"><slot name="description" /></span>
    </span>
  </label>
</template>

<style scoped>
.p-check-description { display: block; font: var(--p-type-caption); color: var(--p-color-text-secondary); overflow-wrap: anywhere; }
</style>
