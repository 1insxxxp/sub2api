<script setup lang="ts">
import OpsErrorSummaryModal, { type OpsErrorSummaryProps } from './OpsErrorSummaryModal.vue'

defineProps<OpsErrorSummaryProps>()
const emit = defineEmits<{ close: []; openErrorDetail: [id: number] }>()
</script>

<template>
  <OpsErrorSummaryModal v-bind="$props" kind="upstream" @close="emit('close')" @open-error-detail="emit('openErrorDetail', $event)" />
</template>
