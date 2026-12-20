<script setup lang="ts">
import { computed } from 'vue'
import type { Tone } from '../types'

const props = withDefaults(defineProps<{
  label: string; value?: number | null; max?: number; valueText?: string; tone?: Tone
}>(), { max: 100, tone: 'brand' })
const validMax = computed(() => Number.isFinite(props.max) && props.max > 0)
const current = computed(() => {
  const { value } = props
  if (value == null) return undefined
  if (validMax.value && Number.isFinite(value) && value >= 0 && value <= props.max) return value
  if (import.meta.env.DEV) console.warn('PProgress expects 0 <= value <= max and a positive max')
  return undefined
})
</script>

<template>
  <progress class="p-progress" :data-tone="tone" :aria-label="label" :value="current" :max="validMax ? max : undefined"
    :aria-valuetext="current !== undefined || value == null ? valueText : undefined" />
</template>
