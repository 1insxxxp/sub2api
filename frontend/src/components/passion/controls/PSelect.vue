<script setup lang="ts" generic="T extends string | number">
import { computed, nextTick, ref, useId, useSlots, watch } from 'vue'
import { useOptionPopup } from './useOptionPopup'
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
const slots = useSlots()
const { trigger, panel, open, show: openPopup, close } = useOptionPopup({ autoWidth: !slots.option })
const listId = useId()
const selected = computed(() => props.options.find(item => item.value === value.value))
const enabled = computed(() => props.options.filter(item => !item.disabled))
const activeIndex = ref(0)
const active = computed(() => enabled.value[activeIndex.value])
const optionId = (index: number) => `${listId}-${index}`
const activeId = computed(() => active.value ? optionId(props.options.indexOf(active.value)) : undefined)
const sections = computed(() => {
  const result: Array<{ label?: string; items: Array<{ item: Option<T>; index: number }> }> = []
  props.options.forEach((item, index) => {
    const last = result[result.length - 1]
    if (last && last.label === item.group) last.items.push({ item, index })
    else result.push({ label: item.group, items: [{ item, index }] })
  })
  return result
})

function move(index: number) {
  if (!enabled.value.length) return
  activeIndex.value = (index + enabled.value.length) % enabled.value.length
  nextTick(() => {
    if (activeId.value) document.getElementById(activeId.value)?.scrollIntoView?.({ block: 'nearest' })
  })
}
function show() {
  if (props.disabled || !panel.value) return
  openPopup()
  move(Math.max(0, enabled.value.findIndex(item => item.value === value.value)))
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
</script>

<template>
  <div class="p-select">
    <button ref="trigger" v-bind="$attrs" type="button" class="p-select-trigger" role="combobox"
      :disabled="disabled" :aria-label="label" :aria-controls="listId" :aria-expanded="open"
      :aria-activedescendant="open ? activeId : undefined" @click="open ? close() : show()" @keydown="onKey">
      <slot name="selected" :option="selected"><span>{{ selected?.label ?? placeholder ?? label }}</span></slot>
      <PIcon name="chevronDown" size="small" />
    </button>
    <div :id="listId" ref="panel" class="p-options" popover="manual" role="listbox" :aria-label="label" :data-open="open">
      <div v-for="(section, sectionIndex) in sections" :key="sectionIndex"
        :role="section.label ? 'group' : undefined"
        :aria-labelledby="section.label ? `${listId}-group-${sectionIndex}` : undefined">
        <div v-if="section.label" :id="`${listId}-group-${sectionIndex}`" class="p-select-group-label">{{ section.label }}</div>
        <div v-for="{ item, index } in section.items" :id="optionId(index)" :key="item.value" role="option"
          :aria-selected="item.value === value" :aria-disabled="!!item.disabled" :data-active="item === active"
          @mousedown.prevent @click="choose(item)">
          <slot name="option" :option="item" :selected="item.value === value" :active="item === active">
            <span class="p-option-label">{{ item.label }}</span>
          </slot>
          <PIcon v-if="item.value === value" name="check" size="small" />
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.p-select-group-label { padding: var(--p-space-8); font: var(--p-type-caption); font-weight: 500; color: var(--p-color-text-secondary); }
[role="group"] + [role="group"] { margin-block-start: var(--p-space-4); padding-block-start: var(--p-space-4); border-block-start: 1px solid var(--p-color-border-subtle); }
</style>
