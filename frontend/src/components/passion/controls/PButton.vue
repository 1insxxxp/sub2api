<script setup lang="ts">
import type { ButtonVariant, ControlSize } from '../types'
import PSpinner from '../feedback/PSpinner.vue'

withDefaults(defineProps<{
  variant?: ButtonVariant
  type?: 'button' | 'submit' | 'reset'
  size?: ControlSize
  disabled?: boolean
  loading?: boolean
}>(), { variant: 'secondary', size: 'default', type: 'button' })
defineEmits<{ click: [event: MouseEvent] }>()
</script>

<template>
  <button class="p-button" :type="type" :data-variant="variant" :data-size="size"
    :disabled="disabled || loading" :aria-busy="loading" @click="!disabled && !loading && $emit('click', $event)">
    <span class="p-button-content"><slot name="leading" /><slot /><slot name="trailing" /></span>
    <PSpinner v-if="loading" :size="16" label="" />
  </button>
</template>
