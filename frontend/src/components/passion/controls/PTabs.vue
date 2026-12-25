<script setup lang="ts" generic="T extends string | number">
import { computed, nextTick, ref, shallowRef, useId, watch } from 'vue'
import type { Tab } from '../types'

const props = withDefaults(defineProps<{
  items: readonly Tab<T>[]
  label: string
  activation?: 'manual' | 'automatic'
  orientation?: 'horizontal' | 'vertical'
  listTarget?: HTMLElement | null
  lazy?: boolean
  keepAlive?: boolean
}>(), { activation: 'manual', orientation: 'horizontal', lazy: true, keepAlive: true })
const value = defineModel<T>({ required: true })
defineSlots<{
  toolbar?(): unknown
  panel?(props: { value: T; active: boolean }): unknown
  panels?(props: { panelAttrs: typeof panelAttrs }): unknown
  invalid?(): unknown
}>()
const id = useId()
const strip = ref<HTMLElement>()
const buttons = new Map<T, HTMLButtonElement>()
const visited = shallowRef(new Set<T>())
const focused = ref<T>()
const enabled = computed(() => props.items.filter(item => !item.disabled))
const valid = computed(() => enabled.value.some(item => item.value === value.value))
const focusValue = computed(() => enabled.value.some(item => item.value === focused.value)
  ? focused.value : valid.value ? value.value : enabled.value[0]?.value)

function itemId(item: T) { return `${id}-${typeof item}-${encodeURIComponent(String(item))}` }
function tabId(item: T) { return `${itemId(item)}-tab` }
function panelId(item: T) { return `${itemId(item)}-panel` }
function active(item: T) { return valid.value && value.value === item }
function panelAttrs(item: T) {
  return {
    id: panelId(item), role: 'tabpanel', 'aria-labelledby': tabId(item),
    hidden: !active(item), tabindex: active(item) ? 0 : -1,
  } as const
}
function rendered(item: T) { return active(item) || (props.keepAlive && (!props.lazy || visited.value.has(item))) }
function reveal(item: T) {
  const button = buttons.get(item)
  if (!button || !strip.value) return
  const bounds = strip.value.getBoundingClientRect()
  const target = button.getBoundingClientRect()
  if (props.orientation === 'vertical') {
    const top = target.top < bounds.top ? target.top - bounds.top : Math.max(0, target.bottom - bounds.bottom)
    if (top) strip.value.scrollBy?.({ top, behavior: 'instant' })
    return
  }
  const delta = target.left < bounds.left ? target.left - bounds.left : target.right > bounds.right ? target.right - bounds.right : 0
  if (delta) strip.value.scrollBy?.({ left: delta, behavior: 'instant' })
}
function activate(item: T) {
  if (!enabled.value.some(tab => tab.value === item)) return
  focused.value = item
  if (value.value !== item) value.value = item
}
function focusTab(item: T) {
  if (!enabled.value.some(tab => tab.value === item)) return
  focused.value = item
  buttons.get(item)?.focus({ preventScroll: true })
  reveal(item)
}
function onKeydown(event: KeyboardEvent) {
  if (!(event.target instanceof HTMLElement) || !event.target.closest('[role="tab"]') || !enabled.value.length) return
  const current = enabled.value.findIndex(item => buttons.get(item.value) === document.activeElement)
  const index = current >= 0 ? current : 0
  const vertical = props.orientation === 'vertical'
  const rtl = !vertical && strip.value && getComputedStyle(strip.value).direction === 'rtl'
  const nextKey = vertical ? 'ArrowDown' : rtl ? 'ArrowLeft' : 'ArrowRight'
  const previousKey = vertical ? 'ArrowUp' : rtl ? 'ArrowRight' : 'ArrowLeft'
  let destination: number
  switch (event.key) {
    case nextKey: destination = (index + 1) % enabled.value.length; break
    case previousKey: destination = (index + enabled.value.length - 1) % enabled.value.length; break
    case 'Home': destination = 0; break
    case 'End': destination = enabled.value.length - 1; break
    case 'Enter':
    case ' ':
      event.preventDefault()
      activate(enabled.value[index].value)
      return
    default: return
  }
  event.preventDefault()
  const next = enabled.value[destination].value
  focusTab(next)
  if (props.activation === 'automatic') activate(next)
}
watch(() => [value.value, props.items] as const, (current, previous) => {
  const available = new Set(props.items.map(item => item.value))
  visited.value = new Set([...visited.value].filter(item => available.has(item)))
  if (valid.value) {
    visited.value.add(value.value)
    if (!previous || current[0] !== previous[0] || !enabled.value.some(item => item.value === focused.value)) {
      focused.value = value.value
      void nextTick(() => reveal(value.value))
    }
  }
}, { immediate: true, deep: true })
watch(() => [props.orientation, props.listTarget], () => reveal(focusValue.value ?? value.value), { flush: 'post' })
defineExpose({ focusTab })
</script>

<template>
  <div class="p-tabs" :data-invalid="!valid || undefined">
    <Teleport :to="listTarget ?? 'body'" :disabled="!listTarget">
    <div ref="strip" class="p-tab-list" role="tablist" :aria-orientation="orientation" :aria-label="label" :aria-invalid="!valid || undefined" @keydown="onKeydown">
      <button v-for="item in items" :id="tabId(item.value)" :key="item.value"
        :ref="element => { if (element) buttons.set(item.value, element as HTMLButtonElement); else buttons.delete(item.value) }"
        type="button" class="p-tab" role="tab" :data-value="item.value" :aria-controls="panelId(item.value)"
        :aria-selected="active(item.value)" :disabled="item.disabled" :tabindex="focusValue === item.value ? 0 : -1"
        @focus="focused = item.value; reveal(item.value)" @click="activate(item.value)">
        {{ item.label }}<template v-if="item.count !== undefined">
          <span class="p-tab-count" :aria-hidden="item.countLabel ? true : undefined">{{ item.count }}</span>
          <span v-if="item.countLabel" class="p-visually-hidden">{{ item.countLabel }}</span>
        </template>
      </button>
    </div>
    </Teleport>
    <slot name="toolbar" />
    <slot v-if="!valid" name="invalid" />
    <slot name="panels" :panel-attrs="panelAttrs">
      <template v-for="item in items" :key="item.value">
        <section v-if="rendered(item.value)" v-bind="panelAttrs(item.value)" class="p-tab-panel">
          <slot name="panel" :value="item.value" :active="active(item.value)" />
        </section>
      </template>
    </slot>
  </div>
</template>
