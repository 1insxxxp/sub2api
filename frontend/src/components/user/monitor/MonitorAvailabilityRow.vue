<template>
  <div class="mt-3 flex items-end justify-between">
    <div class="availability-label">
      {{ windowLabel }}
    </div>
    <div class="flex items-baseline gap-0.5">
      <span
        class="text-3xl font-bold tabular-nums leading-none"
        :style="colorStyle"
      >
        {{ displayValue }}
      </span>
      <span
        class="text-base font-semibold leading-none"
        :style="colorStyle"
      >%</span>
    </div>
  </div>
  <div
    v-if="samplesLabel"
    class="mt-1 availability-label text-right"
  >
    {{ samplesLabel }}
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

const props = defineProps<{
  windowLabel: string
  value: number | null
  samplesLabel?: string
}>()

const { t } = useI18n()

const displayValue = computed(() => {
  if (props.value === null || Number.isNaN(props.value)) return t('monitorCommon.latencyEmpty')
  return props.value.toFixed(2)
})

const colorStyle = computed(() => {
  const value = props.value
  if (value == null || !Number.isFinite(value)) return { color: 'var(--p-color-text-secondary)' }
  const percent = Math.max(0, Math.min(100, value))
  return { color: percent > 50
    ? `color-mix(in srgb, var(--p-color-success) ${(percent - 50) * 2}%, var(--p-color-warning))`
    : `color-mix(in srgb, var(--p-color-warning) ${percent * 2}%, var(--p-color-danger))` }
})
</script>

<style scoped>
.availability-label { font: var(--p-type-caption); color: var(--p-color-text-secondary); }
</style>
