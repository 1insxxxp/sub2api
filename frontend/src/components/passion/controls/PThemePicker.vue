<script setup lang="ts">
import { ref, useId } from 'vue'
import PIcon from './PIcon.vue'
import { themeColors, type ThemeMode, type ThemePalette } from '../theme'

const props = withDefaults(defineProps<{
  label: string
  options: readonly { value: ThemePalette; label: string }[]
  mode?: ThemeMode
  disabled?: boolean
}>(), { mode: 'light', disabled: false })
const value = defineModel<ThemePalette>({ required: true })
const name = useId()
const root = ref<HTMLFieldSetElement>()
function select(palette: ThemePalette) {
  if (!props.disabled && palette !== value.value) value.value = palette
}
defineExpose({ focus(options?: Parameters<HTMLInputElement['focus']>[0]) {
  const input = root.value?.querySelector<HTMLInputElement>('input:checked:not(:disabled)')
    ?? root.value?.querySelector<HTMLInputElement>('input:not(:disabled)')
  input?.focus(options)
} })
</script>

<template>
  <fieldset ref="root" class="p-theme-picker" :disabled="disabled">
    <legend>{{ label }}</legend>
    <div class="p-theme-options">
      <label v-for="option in options" :key="option.value" class="p-theme-option">
        <input type="radio" :name="name" :value="option.value" :checked="value === option.value" @change="select(option.value)" />
        <span class="p-theme-chip" :style="{ '--p-color-brand': themeColors(option.value, mode).brand, '--p-color-on-brand': themeColors(option.value, mode).onBrand }" aria-hidden="true">
          <PIcon v-if="value === option.value" name="check" size="small" />
        </span>
        <span>{{ option.label }}</span>
      </label>
    </div>
  </fieldset>
</template>
