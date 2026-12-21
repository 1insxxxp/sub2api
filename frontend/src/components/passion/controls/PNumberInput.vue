<script setup lang="ts">
import { computed, nextTick, ref, useAttrs, useId, watch } from 'vue'
import type { HTMLAttributes, StyleValue } from 'vue'
import type { ControlSize } from '../types'
import PIconButton from './PIconButton.vue'
import { numberNotation, parseNumberInput, stepNumber, type NumberInputInvalidReason } from './numberInput'

defineOptions({ inheritAttrs: false })
const props = withDefaults(defineProps<{
  modelValue: number | null; label?: string; id?: string; name?: string; help?: string; error?: string
  required?: boolean; disabled?: boolean; readonly?: boolean; invalid?: boolean; placeholder?: string
  min?: number; max?: number; step?: number; precision?: number; controls?: boolean; locale?: string
  decrementLabel?: string; incrementLabel?: string; size?: ControlSize
}>(), { step: 1, controls: false, size: 'default' })
const emit = defineEmits<{
  'update:modelValue': [value: number | null]
  change: [value: number | null]
  invalid: [detail: { input: string; reason: NumberInputInvalidReason }]
  validityChange: [detail: { valid: boolean; reason?: NumberInputInvalidReason }]
  focus: [event: FocusEvent]
  blur: [event: FocusEvent]
}>()
const attrs = useAttrs()
const inputAttrs = () => Object.fromEntries(Object.entries(attrs).filter(([key]) => key !== 'class' && key !== 'style'))
const inputMode = computed<HTMLAttributes['inputmode']>(() => (attrs.inputmode as HTMLAttributes['inputmode'])
  || (props.min !== undefined && props.min >= 0 ? (props.precision === 0 ? 'numeric' : 'decimal') : 'text'))
const input = ref<HTMLInputElement>()
const generatedId = useId()
const controlId = computed(() => props.id || generatedId)
const messageId = computed(() => props.error || props.help ? `${controlId.value}-message` : undefined)
const notation = computed(() => numberNotation(props.locale))
const text = ref(notation.value.format(props.modelValue))
const issue = ref<NumberInputInvalidReason | null>(null)
const editable = computed(() => !props.disabled && !props.readonly)
const configured = computed(() => Number.isFinite(props.step) && props.step > 0
  && (props.min === undefined || Number.isFinite(props.min)) && (props.max === undefined || Number.isFinite(props.max))
  && (props.min === undefined || props.max === undefined || props.min <= props.max)
  && (props.precision === undefined || Number.isInteger(props.precision) && props.precision >= 0))
const hasControls = computed(() => props.controls && !!props.decrementLabel && !!props.incrementLabel)
const validNumber = computed(() => read().valid)
watch(() => {
  const result = read()
  return result.valid ? null : result.reason
}, reason => emit('validityChange', { valid: reason === null, ...(reason ? { reason } : {}) }), { immediate: true, flush: 'sync' })
let composing = false
let dirty = false
let revision = 0
let proposed: { value: number | null } | undefined

function read() {
  const normalized = notation.value.normalize(text.value)
  return normalized === null ? { valid: false as const, reason: 'syntax' as const } : parseNumberInput(normalized, props)
}
function reset() {
  text.value = notation.value.format(props.modelValue)
  issue.value = null
  dirty = false
  revision++
}
watch(() => props.modelValue, value => { if (!proposed || !Object.is(proposed.value, value)) reset() })
watch(() => props.locale, reset)

function propose(value: number | null) {
  if (Object.is(props.modelValue, value) || proposed && Object.is(proposed.value, value)) return
  const request = { value }
  proposed = request
  const currentRevision = revision
  emit('update:modelValue', value)
  nextTick(() => {
    if (proposed !== request) return
    proposed = undefined
    if (revision === currentRevision && !Object.is(props.modelValue, value)) reset()
  })
}
function edit() {
  if (!editable.value) return
  revision++
  text.value = input.value?.value || ''
  dirty = true
  issue.value = null
  if (composing) return
  const result = read()
  if (result.valid) propose(result.value)
}
function startComposition() { composing = true }
function finishComposition() { composing = false; edit() }
function commit() {
  if (!editable.value || composing || !dirty) return
  dirty = false
  const result = read()
  if (!result.valid) {
    issue.value = result.reason
    emit('invalid', { input: text.value, reason: result.reason })
  } else {
    issue.value = null
    propose(result.value)
    emit('change', result.value)
  }
}
function candidate(direction: -1 | 1) {
  if (!configured.value) return null
  const current = read()
  if (!current.valid) return null
  const value = current.value === null
    ? (direction === 1 ? props.min : props.max) ?? 0
    : stepNumber(current.value, direction * props.step)
  if (Object.is(value, current.value)) return null
  const result = parseNumberInput(String(value), props)
  return result.valid ? result.value : null
}
function stepBy(direction: -1 | 1) {
  if (!editable.value || !hasControls.value || composing) return
  const value = candidate(direction)
  if (value === null) return
  revision++
  text.value = notation.value.format(value)
  issue.value = null
  dirty = false
  propose(value)
  emit('change', value)
}
function onKey(event: KeyboardEvent) {
  if (!editable.value || composing || event.isComposing) return
  if (event.key === 'Enter' && !event.repeat) commit()
  if (hasControls.value && (event.key === 'ArrowUp' || event.key === 'ArrowDown')) {
    event.preventDefault()
    stepBy(event.key === 'ArrowUp' ? 1 : -1)
  }
}
function focus(options?: Parameters<HTMLInputElement['focus']>[0]) { input.value?.focus(options) }
defineExpose({ focus, select: () => input.value?.select() })
</script>

<template>
  <div class="p-number" :class="attrs.class" :style="attrs.style as StyleValue">
    <label v-if="label" class="p-number-label" :for="controlId">{{ label }}</label>
    <div class="p-number-row">
      <div class="p-input" :data-size="size">
        <slot name="prefix" />
        <input v-bind="inputAttrs()" :id="controlId" ref="input" type="text" :value="text" :name="name"
          :inputmode="inputMode"
          :placeholder="placeholder" :required="required"
          :pattern="validNumber ? (attrs.pattern as string) : '^$'"
          :disabled="disabled" :readonly="readonly" :aria-label="attrs['aria-label'] as string"
          :aria-invalid="invalid || !!error || !!issue || (attrs['aria-invalid'] as boolean)"
          :aria-describedby="[messageId, attrs['aria-describedby']].filter(Boolean).join(' ') || undefined"
          @input="edit" @compositionstart="startComposition" @compositionend="finishComposition"
          @keydown="onKey" @invalid="commit" @focus="emit('focus', $event)" @blur="commit(); emit('blur', $event)" />
        <slot name="suffix" />
      </div>
      <template v-if="hasControls">
        <PIconButton icon="chevronDown" :label="decrementLabel!" :size="size" :disabled="!editable || candidate(-1) === null"
          @mousedown.prevent @click="stepBy(-1)" />
        <PIconButton icon="chevronUp" :label="incrementLabel!" :size="size" :disabled="!editable || candidate(1) === null"
          @mousedown.prevent @click="stepBy(1)" />
      </template>
    </div>
    <span v-if="messageId" :id="messageId" class="p-help" :class="{ 'p-danger': error }">{{ error || help }}</span>
  </div>
</template>

<style scoped>
.p-number { display: grid; min-inline-size: 0; gap: var(--p-space-6); }
.p-number-label { font: var(--p-type-label); overflow-wrap: anywhere; }
.p-number-row { display: flex; min-inline-size: 0; align-items: center; gap: var(--p-space-4); }
.p-input { min-inline-size: 0; flex: 1; }
.p-input[data-size='compact'] { --p-height: var(--p-size-control-compact); }
.p-input[data-size='comfortable'] { --p-height: var(--p-size-control-comfortable); }
.p-input input { font-variant-numeric: tabular-nums; }
.p-number-row > .p-icon-button { flex-shrink: 0; }
</style>
