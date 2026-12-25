<script setup lang="ts">
import { computed } from 'vue'
import StatCounter from './StatCounter.vue'

const props = defineProps<{
  label: string
  value?: string | number | null
  unit?: string
  trend?: string
  loading?: boolean
  animated?: boolean | 'updates'
  formatValue?: (value: number) => string
}>()

const target = computed(() => !props.loading && typeof props.value === 'number' && Number.isFinite(props.value) ? props.value : null)
const format = (value: number) => props.formatValue?.(value) ?? String(value)
const text = computed(() => {
  if (props.loading) return '…'
  if (target.value !== null) return format(target.value)
  return typeof props.value === 'string' ? props.value : '-'
})
</script>

<template>
  <dl class="p-stat" :aria-busy="loading">
    <dt>{{ label }}</dt>
    <dd>
      <StatCounter v-if="animated && target !== null" :target="target" :format="format" :appear="animated !== 'updates'" />
      <template v-else>{{ text }}</template>
      <small v-if="unit && value != null && !loading">{{ unit }}</small>
    </dd>
    <dd v-if="trend" class="p-help">{{ trend }}</dd>
  </dl>
</template>
