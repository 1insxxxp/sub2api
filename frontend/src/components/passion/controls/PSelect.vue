<script setup lang="ts" generic="T extends string | number">
import { computed, nextTick, ref, useId, watch } from 'vue'
import { useEventListener } from '@vueuse/core'
import PIcon from './PIcon.vue'
import type { Option } from '../types'

defineOptions({ inheritAttrs: false })
const props = defineProps<{
  options: readonly Option<T>[]
  label: string
  placeholder?: string
  disabled?: boolean
}>()
const value = defineModel<T | null>({ required: true })
const trigger = ref<HTMLButtonElement>()
const panel = ref<HTMLElement>()
const open = ref(false)
const listId = useId()
const selected = computed(() => props.options.find(item => item.value === value.value))
const enabled = computed(() => props.options.filter(item => !item.disabled))
const activeIndex = ref(0)
const active = computed(() => enabled.value[activeIndex.value])
const optionId = (index: number) => `${listId}-${index}`
const activeId = computed(() => active.value ? optionId(props.options.indexOf(active.value)) : undefined)

function position() {
  if (!trigger.value || !panel.value) return
  const rect = trigger.value.getBoundingClientRect()
  const viewport = window.visualViewport
  const width = Math.min(Math.max(rect.width, 160), (viewport?.width ?? window.innerWidth) - 16)
  const top = viewport?.offsetTop ?? 0
  const left = viewport?.offsetLeft ?? 0
  const bottom = top + (viewport?.height ?? window.innerHeight)
  const below = bottom - rect.bottom - 14
  const above = rect.top - top - 14
  const flip = below < Math.min(panel.value.scrollHeight, 352) && above > below
  Object.assign(panel.value.style, {
    width: `${width}px`, maxHeight: `${Math.min(352, Math.max(0, flip ? above : below))}px`,
    left: `${Math.max(left + 8, Math.min(rect.left, left + (viewport?.width ?? window.innerWidth) - width - 8))}px`,
    top: `${flip ? rect.top - 6 : rect.bottom + 6}px`, transform: flip ? 'translateY(-100%)' : 'none'
  })
}
function move(index: number) {
  if (!enabled.value.length) return
  activeIndex.value = (index + enabled.value.length) % enabled.value.length
  nextTick(() => {
    if (activeId.value) document.getElementById(activeId.value)?.scrollIntoView?.({ block: 'nearest' })
  })
}
function show() {
  if (props.disabled || !panel.value) return
  open.value = true
  panel.value.showPopover?.()
  position()
  move(Math.max(0, enabled.value.findIndex(item => item.value === value.value)))
}
function close() {
  open.value = false
  panel.value?.hidePopover?.()
}
function choose(item?: Option<T>) {
  if (!item || item.disabled || props.disabled) return
  value.value = item.value
  close()
  trigger.value?.focus()
}
function onKey(event: KeyboardEvent) {
  if (event.key === 'Tab') return close()
  if (!['ArrowDown', 'ArrowUp', 'Enter', ' ', 'Home', 'End', 'Escape'].includes(event.key)) return
  if (!open.value && event.key === 'Escape') return
  event.preventDefault()
  event.stopPropagation()
  if (event.key === 'Escape') return close()
  const wasOpen = open.value
  if (!wasOpen) show()
  if (event.key === 'Home') return move(0)
  if (event.key === 'End') return move(-1)
  if (!wasOpen) return
  if (event.key === 'Enter' || event.key === ' ') return choose(active.value)
  move(activeIndex.value + (event.key === 'ArrowDown' ? 1 : -1))
}
watch(() => [props.disabled, props.options], close)
watch(open, (shown, _, cleanup) => {
  if (!shown) return
  const outside = (event: Event) => {
    const node = event.target as Node
    if (!trigger.value?.contains(node) && !panel.value?.contains(node)) close()
  }
  const stops = [
    useEventListener(document, ['pointerdown', 'focusin'], outside, true),
    useEventListener(window, 'resize', position),
    useEventListener(document, 'scroll', event => { if (event.target !== panel.value) position() }, true)
  ]
  if (window.visualViewport) stops.push(useEventListener(window.visualViewport, 'resize', position))
  cleanup(() => stops.forEach(stop => stop()))
}, { flush: 'sync' })
</script>

<template>
  <div class="p-select">
    <button ref="trigger" v-bind="$attrs" type="button" class="p-select-trigger" role="combobox"
      :disabled="disabled" :aria-label="label" :aria-controls="listId" :aria-expanded="open"
      :aria-activedescendant="open ? activeId : undefined" @click="open ? close() : show()" @keydown="onKey">
      <span>{{ selected?.label ?? placeholder ?? label }}</span><PIcon name="chevronDown" size="small" />
    </button>
    <div :id="listId" ref="panel" class="p-options" popover="manual" role="listbox" :aria-label="label" :data-open="open">
      <div v-for="(item, index) in options" :id="optionId(index)" :key="item.value" role="option"
        :aria-selected="item.value === value" :aria-disabled="!!item.disabled" :data-active="item === active"
        @mousedown.prevent @click="choose(item)">
        <span>{{ item.label }}</span><PIcon v-if="item.value === value" name="check" size="small" />
      </div>
    </div>
  </div>
</template>
