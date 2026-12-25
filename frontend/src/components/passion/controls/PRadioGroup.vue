<script setup lang="ts" generic="T extends string | number">
import { computed, nextTick, ref, useId } from 'vue'
import type { RadioOption } from '../types'

defineOptions({ inheritAttrs: false })
const props = withDefaults(defineProps<{
  modelValue: T | null; options: readonly RadioOption<T>[]; label: string
  id?: string; name?: string; help?: string; error?: string; describedBy?: string
  required?: boolean; disabled?: boolean; readonly?: boolean; invalid?: boolean
  orientation?: 'vertical' | 'horizontal'
}>(), { orientation: 'vertical' })
const emit = defineEmits<{ 'update:modelValue': [value: T] }>()
const generated = useId()
const controlId = computed(() => props.id || `p-radio-${generated}`)
const groupName = computed(() => props.name || `p-radio-name-${generated}`)
const messageId = computed(() => props.error || props.help ? `${controlId.value}-message` : undefined)
const selected = computed(() => props.options.find(option => option.value === props.modelValue))
const enabled = computed(() => props.disabled ? [] : props.options.flatMap((option, index) => option.disabled ? [] : [index]))
const tabIndex = computed(() => enabled.value.find(index => props.options[index].value === props.modelValue) ?? enabled.value[0])
const inputs = ref<HTMLInputElement[]>([])

function restoreChecked() {
  for (const input of inputs.value) {
    const index = Number(input.dataset.optionIndex)
    input.checked = props.options[index]?.value === props.modelValue
  }
}
function choose(index: number) {
  const option = props.options[index]
  if (!option || props.readonly || props.disabled || option.disabled) return
  if (props.modelValue !== option.value) emit('update:modelValue', option.value)
  // Native radios change before Vue receives the parent's controlled value.
  nextTick(restoreChecked)
}
function onKey(event: KeyboardEvent, index: number) {
  if (event.isComposing || event.altKey || event.ctrlKey || event.metaKey || props.readonly || !enabled.value.includes(index)) return
  const delta = ({ ArrowRight: 1, ArrowDown: 1, ArrowLeft: -1, ArrowUp: -1 } as Record<string, number>)[event.key]
  if (delta === undefined && event.key !== ' ') return
  event.preventDefault()
  const next = delta === undefined ? index
    : enabled.value[(enabled.value.indexOf(index) + delta + enabled.value.length) % enabled.value.length]
  inputs.value.find(input => Number(input.dataset.optionIndex) === next)?.focus()
  choose(next)
}
function focus(options?: Parameters<HTMLInputElement['focus']>[0]) {
  if (props.readonly) return
  inputs.value.find(input => Number(input.dataset.optionIndex) === tabIndex.value)?.focus(options)
}
defineExpose({ focus })
</script>

<template>
  <fieldset v-bind="$attrs" :id="controlId" class="p-radio-field" :role="readonly ? 'group' : 'radiogroup'"
    :aria-labelledby="`${controlId}-label`" :aria-orientation="readonly ? undefined : orientation"
    :aria-describedby="[messageId, describedBy, $attrs['aria-describedby']].filter(Boolean).join(' ') || undefined"
    :aria-invalid="invalid || !!error" :disabled="disabled && !readonly">
    <legend :id="`${controlId}-label`" class="p-radio-label">{{ label }}<span v-if="required" class="p-danger" aria-hidden="true"> *</span></legend>
    <div v-if="readonly" class="p-radio-readonly">
      <slot v-if="selected" name="option" :option="selected" :checked="true">
        <span>{{ selected.label }}</span><span v-if="selected.description" class="p-radio-description">{{ selected.description }}</span>
      </slot>
      <span v-else>-</span>
    </div>
    <div v-else class="p-radio-options" :data-orientation="orientation">
      <label v-for="(option, index) in options" :key="`${typeof option.value}:${option.value}`" class="p-radio-option"
        :data-disabled="disabled || option.disabled || undefined">
        <input :id="`${controlId}-option-${index}`" ref="inputs" type="radio" :name="groupName" :value="option.value"
          :data-option-index="index" :checked="option.value === modelValue" :required="required"
          :tabindex="index === tabIndex ? 0 : -1" :disabled="disabled || option.disabled"
          :aria-invalid="invalid || !!error"
          :aria-describedby="[messageId, describedBy, $attrs['aria-describedby'], option.description ? `${controlId}-option-${index}-description` : undefined].filter(Boolean).join(' ') || undefined"
          @change="choose(index)" @keydown="onKey($event, index)" />
        <span class="p-radio-content">
          <slot name="option" :option="option" :checked="option.value === modelValue">
            <span>{{ option.label }}</span>
            <span v-if="option.description" :id="`${controlId}-option-${index}-description`" class="p-radio-description">{{ option.description }}</span>
          </slot>
          <span v-if="$slots.option && option.description" :id="`${controlId}-option-${index}-description`" class="p-visually-hidden">{{ option.description }}</span>
        </span>
      </label>
    </div>
    <span v-if="messageId" :id="messageId" class="p-help" :class="{ 'p-danger': error }" :role="error ? 'alert' : undefined">{{ error || help }}</span>
  </fieldset>
</template>

<style scoped>
.p-radio-field { min-width: 0; margin: 0; padding: 0; border: 0; font: var(--p-type-body); color: var(--p-color-text); letter-spacing: 0; }
.p-radio-label { max-width: 100%; padding: 0; margin-bottom: var(--p-space-8); font: var(--p-type-label); overflow-wrap: anywhere; }
.p-radio-options { display: flex; flex-direction: column; gap: var(--p-space-8); }
.p-radio-options[data-orientation="horizontal"] { flex-direction: row; flex-wrap: wrap; }
.p-radio-option { display: flex; align-items: flex-start; gap: var(--p-space-8); min-width: 0; min-height: var(--p-size-touch-target); padding: 10px var(--p-space-8); border-radius: var(--p-radius-small); cursor: pointer; transition: background-color var(--p-motion-feedback) var(--p-motion-easing); }
.p-radio-option:hover:not([data-disabled]) { background: var(--p-color-hover); }
.p-radio-option[data-disabled] { color: var(--p-color-text-disabled); cursor: not-allowed; }
.p-radio-option input { appearance: none; flex: 0 0 16px; width: 16px; height: 16px; margin: 3px 0 0; border: 1px solid var(--p-color-border-control); border-radius: 50%; background: var(--p-color-surface); color: var(--p-color-text); cursor: inherit; }
.p-radio-option input:checked { background: currentColor; border-color: currentColor; box-shadow: inset 0 0 0 3px var(--p-color-surface); }
.p-radio-option input:focus-visible { outline: 2px solid var(--p-color-input-focus); outline-offset: 3px; }
.p-radio-option input:disabled { color: var(--p-color-text-disabled); }
.p-radio-option input[aria-invalid="true"] { border-color: var(--p-color-danger); }
.p-radio-content, .p-radio-readonly { display: grid; gap: var(--p-space-2); min-width: 0; overflow-wrap: anywhere; }
.p-radio-description { display: block; font: var(--p-type-caption); color: var(--p-color-text-secondary); }
.p-radio-field > .p-help { display: block; margin-top: var(--p-space-8); }
@media (max-width: 639px) { .p-radio-options[data-orientation="horizontal"] { flex-direction: column; } }
@media (prefers-reduced-motion: reduce) { .p-radio-option { transition: none; } }
@media (forced-colors: active) { .p-radio-option input { appearance: auto; } }
</style>
