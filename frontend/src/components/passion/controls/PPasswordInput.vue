<script setup lang="ts">
import { computed } from 'vue'
import type { IconName } from '../types'
import PIconButton from './PIconButton.vue'
import PInput from './PInput.vue'

defineOptions({ inheritAttrs: false })

const props = withDefaults(defineProps<{
  modelValue: string
  revealed?: boolean
  showLabel: string
  hideLabel: string
  controls?: string
  disabled?: boolean
}>(), {
  revealed: false,
  disabled: false
})

const emit = defineEmits<{
  'update:modelValue': [value: string]
  'update:revealed': [value: boolean]
}>()

const value = computed({
  get: () => props.modelValue,
  set: (next: string) => emit('update:modelValue', next)
})

const revealed = computed({
  get: () => props.revealed,
  set: (next: boolean) => emit('update:revealed', next)
})

const visibilityIcon = computed<IconName>(() => revealed.value ? 'eyeOff' : 'eye')
const visibilityLabel = computed(() => revealed.value ? props.hideLabel : props.showLabel)
</script>

<template>
  <PInput
    v-model="value"
    v-bind="$attrs"
    :type="revealed ? 'text' : 'password'"
    :disabled="disabled"
  >
    <template #prefix><slot name="prefix" /></template>
    <template #suffix>
      <slot name="suffix">
        <PIconButton
          :icon="visibilityIcon"
          :label="visibilityLabel"
          :aria-pressed="revealed"
          :aria-controls="controls"
          :disabled="disabled"
          :tooltip="false"
          @click="revealed = !revealed"
        />
      </slot>
    </template>
  </PInput>
</template>
