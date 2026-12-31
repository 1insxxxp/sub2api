<script setup lang="ts" generic="T extends string | number">
import { computed, nextTick, ref, useId, useSlots, watch } from 'vue'
import type { Option } from '../types'
import PButton from './PButton.vue'
import PIcon from './PIcon.vue'
import { useOptionPopup } from './useOptionPopup'

defineOptions({ inheritAttrs: false })
const props = defineProps<{
  options: readonly Option<T>[]
  label: string
  placeholder?: string
  searchPlaceholder?: string
  closeOnWidthChange?: boolean
  disabled?: boolean
  readonly?: boolean
  filterMode?: 'local' | 'remote'
  loading?: boolean
  loadingLabel: string
  emptyLabel: string
  queryError?: string
  retryLabel?: string
  allowCustom?: boolean
  customLabel?: string
  clearable?: boolean
  clearLabel?: string
}>()
const value = defineModel<T | null>({ required: true })
const query = defineModel<string>('query', { required: true })
const emit = defineEmits<{ search: [query: string]; retry: []; 'update:open': [open: boolean] }>()
const slots = useSlots()
const { trigger, panel, open, show, close, position } = useOptionPopup({
  closeOnWidthChange: props.closeOnWidthChange,
  autoWidth: !slots.option,
})
const input = ref<HTMLInputElement>()
const listId = useId()
const locked = computed(() => props.disabled || props.readonly)
const selected = computed(() => props.options.find(item => item.value === value.value))
const customOption = computed<Option<T> | null>(() => {
  const text = query.value.trim()
  if (!props.allowCustom || props.filterMode === 'remote' || !text) return null
  const normalized = text.toLocaleLowerCase()
  if (props.options.some(item => item.label.toLocaleLowerCase() === normalized || String(item.value).toLocaleLowerCase() === normalized)) return null
  return { value: text as T, label: text }
})
const filtered = computed(() => {
  const text = query.value.trim().toLocaleLowerCase()
  const options = props.filterMode === 'remote' || !text
    ? [...props.options]
    : props.options.filter(item => item.label.toLocaleLowerCase().includes(text))
  if (customOption.value) options.push(customOption.value)
  return options
})
const enabled = computed(() => filtered.value.flatMap((item, i) => item.disabled ? [] : [i]))
const active = ref(-1)
const optionId = (index: number) => `${listId}-option-${index}`
const display = computed({
  get: () => open.value ? query.value : selected.value?.displayLabel ?? selected.value?.label ?? String(value.value ?? ''),
  set: (text: string) => {
    if (locked.value) return
    show()
    // Clearing the selected label is an explicit edit even after the query resets.
    if (text === query.value && !(props.filterMode === 'remote' && text === '' && value.value !== null)) return
    query.value = text
    if (props.filterMode === 'remote') emit('search', text)
  },
})
const canClear = computed(() => props.clearable && value.value !== null && value.value !== undefined && value.value !== '' && !locked.value)

function isCustom(item: Option<T>) {
  return customOption.value?.value === item.value && customOption.value.label === item.label
}

function move(index: number) {
  const indices = enabled.value
  active.value = indices.length ? indices[(index + indices.length) % indices.length] : -1
  void nextTick(() => {
    if (open.value && active.value >= 0) document.getElementById(optionId(active.value))?.scrollIntoView?.({ block: 'nearest' })
  })
}
function start() {
  if (locked.value || open.value) return
  input.value?.focus()
  show()
}
function choose(item?: Option<T>) {
  if (!open.value || !item || item.disabled || locked.value) return
  value.value = item.value
  input.value?.focus({ preventScroll: true })
  close()
}
function clearValue() {
  if (!canClear.value) return
  value.value = null
  query.value = ''
  close()
  void nextTick(() => input.value?.focus({ preventScroll: true }))
}
function onKey(event: KeyboardEvent) {
  if (locked.value || event.isComposing || event.keyCode === 229 || (input.value as { composing?: boolean })?.composing) return
  if (event.key === 'Tab') {
    if (!props.queryError || !props.retryLabel) close()
    return
  }
  if (!open.value && event.key !== 'ArrowDown' && event.key !== 'ArrowUp') return
  if (!['ArrowDown', 'ArrowUp', 'Enter', 'Escape'].includes(event.key)) return
  event.preventDefault()
  event.stopPropagation()
  if (event.key === 'Escape') return close()
  if (event.key === 'Enter') return choose(filtered.value[active.value])
  if (!open.value) return start()
  move(enabled.value.indexOf(active.value) + (event.key === 'ArrowDown' ? 1 : -1))
}

watch(locked, blocked => { if (blocked) close() })
watch(open, shown => {
  emit('update:open', shown)
  if (!shown && query.value) query.value = ''
}, { flush: 'sync' })
watch([open, filtered, query, value], () => {
  if (!open.value) return
  const current = enabled.value.findIndex(i => filtered.value[i].value === value.value)
  move(query.value ? 0 : Math.max(0, current))
}, { flush: 'post' })
watch([filtered, () => props.loading, () => props.queryError], position, { flush: 'post' })
defineExpose({ focus: () => input.value?.focus(), select: () => input.value?.select() })
</script>

<template>
  <div class="p-combobox">
    <div ref="trigger" class="p-input" @click="start">
      <input ref="input" v-model="display" v-bind="$attrs" role="combobox" autocomplete="off" aria-autocomplete="list"
        :disabled="disabled" :readonly="readonly" :aria-label="label" :aria-controls="listId" :aria-expanded="open"
        :aria-activedescendant="open && active >= 0 ? optionId(active) : undefined"
        :placeholder="(open && searchPlaceholder) || placeholder || label" @keydown="onKey" @focus="input?.select()" />
      <button v-if="canClear" type="button" class="p-combobox-clear" :aria-label="clearLabel" @click.stop="clearValue">
        <PIcon name="x" size="small" />
      </button>
      <PIcon name="chevronDown" size="small" />
    </div>
    <div ref="panel" class="p-options" popover="manual" :data-open="open" @keydown.esc.stop.prevent="close(); input?.focus()">
      <div v-if="queryError" role="alert" class="p-option-message p-danger">
        {{ queryError }}
        <PButton v-if="retryLabel" size="compact" :loading="loading" @click="input?.focus(); emit('retry')">{{ retryLabel }}</PButton>
      </div>
      <div v-else-if="loading" role="status" class="p-option-message">{{ loadingLabel }}</div>
      <div v-else-if="!filtered.length" role="status" class="p-option-message"><slot name="empty">{{ emptyLabel }}</slot></div>
      <div :id="listId" role="listbox" :aria-label="label" :aria-busy="loading">
        <template v-if="open">
          <div v-for="(item, index) in filtered" :id="optionId(index)" :key="item.value" role="option"
            :aria-selected="value === item.value" :aria-disabled="!!item.disabled" :data-active="active === index"
            @mousedown.prevent @click="choose(item)">
            <slot name="option" :option="item" :active="active === index" :selected="value === item.value" :custom="isCustom(item)">
              <span class="p-option-label">{{ item.label }}</span>
              <span v-if="isCustom(item) && customLabel" class="p-combobox-custom-label">{{ customLabel }}</span>
            </slot>
            <PIcon v-if="item.value === value" name="check" size="small" />
          </div>
        </template>
      </div>
    </div>
  </div>
</template>
