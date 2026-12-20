<script setup lang="ts">
const value = defineModel<string>({ required: true })
withDefaults(defineProps<{ rows?: number }>(), { rows: 4 })
</script>

<template>
  <textarea v-model="value" class="p-textarea" :rows="rows" />
</template>
