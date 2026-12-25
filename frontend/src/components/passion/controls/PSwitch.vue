<script setup lang="ts">
defineProps<{ label: string; hideLabel?: boolean; disabled?: boolean; loading?: boolean }>()
const value = defineModel<boolean>({ required: true })
</script>

<template>
  <button type="button" class="p-switch" role="switch" :aria-checked="value" :aria-busy="loading"
    :aria-label="hideLabel ? label : undefined" :disabled="disabled || loading" @click="value = !value">
    <span aria-hidden="true" /><template v-if="!hideLabel">{{ label }}</template>
  </button>
</template>
