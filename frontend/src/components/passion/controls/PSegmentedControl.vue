<script setup lang="ts" generic="T extends string | number">
import { useId } from 'vue'
import type { Option } from '../types'

defineProps<{ label: string; options: readonly Option<T>[]; disabled?: boolean; optionClass?: string }>()
const value = defineModel<T>({ required: true })
const name = useId()
</script>

<template>
  <div class="p-segment" role="radiogroup" :aria-label="label">
    <label v-for="item in options" :key="item.value" :class="optionClass">
      <input v-model="value" type="radio" :value="item.value" :name="name" :disabled="disabled || item.disabled" />
      <span>{{ item.label }}</span>
    </label>
  </div>
</template>
