<template>
  <PDialog :open="show" :title="t('usage.exporting')" :close-label="t('usage.cancelExport')" width="narrow" @close="$emit('cancel')">
    <div class="usage-export-progress"><p>{{ t('usage.exportedCount', { current, total }) }}</p><PProgress :value="normalizedProgress" :label="t('usage.exportingProgress')" /><p v-if="estimatedTime" role="status">{{ t('usage.estimatedTime', { time: estimatedTime }) }}</p></div>
    <template #footer><PButton @click="$emit('cancel')">{{ t('usage.cancelExport') }}</PButton></template>
  </PDialog>
</template>
<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { PButton, PDialog, PProgress } from '@/components/passion'
const props = defineProps<{ show: boolean; progress: number; current: number; total: number; estimatedTime: string }>()
defineEmits(['cancel'])
const { t } = useI18n()
const normalizedProgress = computed(() => Number.isFinite(props.progress) ? Math.min(100, Math.max(0, props.progress)) : 0)
</script>
<style scoped>
.usage-export-progress { display: grid; gap: var(--p-space-16); font: var(--p-type-label); }
.usage-export-progress p { margin: 0; color: var(--p-color-text-secondary); }
</style>
