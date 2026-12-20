<script setup lang="ts">
import Icon from '../../icons/Icon.vue'
import type { IconName } from '../types'

withDefaults(defineProps<{
  name: IconName
  size?: 'small' | 'default' | 'large'
  label?: string
}>(), { size: 'default' })
</script>

<template>
  <Icon :name="name" class="p-icon" :data-size="size" :aria-hidden="!label"
    :aria-label="label" :role="label ? 'img' : undefined" />
</template>
