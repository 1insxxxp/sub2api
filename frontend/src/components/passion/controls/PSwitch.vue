<script setup lang="ts">
defineProps<{ label: string; disabled?: boolean; loading?: boolean }>()
const value = defineModel<boolean>({ required: true })
</script>

<template>
  <button type="button" class="p-switch" role="switch" :aria-checked="value" :aria-busy="loading"
    :disabled="disabled || loading" @click="value = !value">
    <span aria-hidden="true" />{{ label }}
  </button>
</template>
