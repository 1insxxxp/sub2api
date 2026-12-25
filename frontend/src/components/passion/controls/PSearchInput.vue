<script setup lang="ts">
import { computed, nextTick, ref, useId } from 'vue'
import type { ControlSize } from '../types'
import PIcon from './PIcon.vue'
import PIconButton from './PIconButton.vue'

defineOptions({ inheritAttrs: false })
const props = withDefaults(defineProps<{
  modelValue: string; label?: string; clearLabel: string; clearable?: boolean; placeholder?: string
  size?: ControlSize; id?: string; name?: string; help?: string; error?: string; required?: boolean
  disabled?: boolean; readonly?: boolean; invalid?: boolean
}>(), { clearable: true, size: 'default' })
const emit = defineEmits<{
  'update:modelValue': [value: string]
  search: [detail: { value: string; reason: 'input' | 'enter' | 'clear' }]
  clear: []; focus: [event: FocusEvent]; blur: [event: FocusEvent]
}>()
const input = ref<HTMLInputElement>()
const uid = useId()
const messageId = computed(() => props.error || props.help ? `${props.id || uid}-help` : undefined)
const editable = computed(() => !props.disabled && !props.readonly)
let composing = false
let pending: string | undefined
function focus(options?: Parameters<HTMLInputElement['focus']>[0]) { input.value?.focus(options) }
defineExpose({ focus, select: () => input.value?.select() })

function commit(value: string, clear = false) {
  if (!editable.value || composing || value === (pending ?? props.modelValue)) return
  // Several IMEs fire input again after compositionend, before the controlled value renders.
  pending = value
  emit('update:modelValue', value)
  if (clear) emit('clear')
  emit('search', { value, reason: clear ? 'clear' : 'input' })
  nextTick(() => {
    pending = undefined
    if (input.value && !composing && input.value.value !== props.modelValue) input.value.value = props.modelValue
  })
}
function finishComposition() {
  composing = false
  commit(input.value?.value ?? '')
}
function onKey(event: KeyboardEvent) {
  if (event.isComposing || composing || !editable.value) return
  if (event.key === 'Escape' && input.value?.value) event.preventDefault()
  if (event.key !== 'Enter') return
  event.preventDefault()
  if (!event.repeat) emit('search', { value: input.value?.value ?? '', reason: 'enter' })
}
function clear() {
  commit('', true)
  focus()
}
</script>

<template>
  <div class="p-query">
    <div class="p-input" :data-size="size">
      <PIcon name="search" />
      <input v-bind="$attrs" :id="id" ref="input" type="search" :value="modelValue" :name="name" :aria-label="label || ($attrs['aria-label'] as string)"
        :placeholder="placeholder" :disabled="disabled" :readonly="readonly" :required="required" :aria-invalid="invalid || !!error || ($attrs['aria-invalid'] as boolean)"
        :aria-describedby="[messageId, $attrs['aria-describedby']].filter(Boolean).join(' ') || undefined"
        @compositionstart="composing = true" @compositionend="finishComposition" @keydown="onKey"
        @input="commit(($event.target as HTMLInputElement).value)" @search="!input?.value && commit('', true)"
        @focus="$emit('focus', $event)" @blur="$emit('blur', $event)" />
      <slot name="suffix" />
      <PIconButton v-if="clearable && editable" class="p-query-clear" icon="x" :label="clearLabel" size="compact"
        :style="{ visibility: modelValue ? 'visible' : 'hidden' }" @mousedown.prevent @click="clear" />
    </div>
    <span v-if="messageId" :id="messageId" class="p-help" :class="{ 'p-danger': error }">{{ error || help }}</span>
  </div>
</template>
