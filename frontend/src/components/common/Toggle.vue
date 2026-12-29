<script setup lang="ts">
import { computed, useAttrs } from 'vue'
import PSwitch from '@/components/passion/controls/PSwitch.vue'

defineOptions({ inheritAttrs: false })

const props = defineProps<{
  modelValue: boolean
}>()

const emit = defineEmits<{
  (e: 'update:modelValue', value: boolean): void
}>()

const attrs = useAttrs()
const accessibleLabel = computed(() => {
  const label = attrs['aria-label']
  return typeof label === 'string' && label.trim() ? label : 'Toggle'
})
</script>

<template>
  <PSwitch
    v-bind="attrs"
    :model-value="props.modelValue"
    :label="accessibleLabel"
    hide-label
    @update:model-value="emit('update:modelValue', $event)"
  />
</template>
