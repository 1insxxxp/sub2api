<script setup lang="ts">
import type { ButtonVariant, ControlSize, IconName } from '../types'
import PButton from './PButton.vue'
import PIcon from './PIcon.vue'

withDefaults(defineProps<{
  icon: IconName
  label: string
  variant?: ButtonVariant
  size?: ControlSize
  disabled?: boolean
  loading?: boolean
}>(), { variant: 'ghost' })
</script>

<template>
  <PButton class="p-icon-button" :aria-label="label" :title="label" :variant="variant"
    :size="size" :disabled="disabled" :loading="loading">
    <PIcon :name="icon" />
  </PButton>
</template>
