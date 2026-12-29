<template>
  <div class="filter-menu">
    <button ref="trigger" type="button" :aria-expanded="isOpen" :aria-controls="panelId"
      :aria-label="label" class="filter-trigger" @click="isOpen ? close() : open()" @keydown.down.prevent="open()">
      <span>{{ t('channelMonitorV2.filters.labelValue', { label, value: selectionLabel }) }}</span>
      <PIcon name="chevronDown" size="small" />
    </button>
    <div :id="panelId" ref="panel" class="filter-dropdown" popover="manual" :data-open="isOpen"
      role="group" :aria-label="label" @keydown.esc.stop.prevent="close(true)">
      <header>
        <strong>{{ label }}</strong>
        <PIconButton icon="x" :label="t('common.close')" @click="close(true)" />
      </header>
      <div class="filter-options">
        <PButton variant="ghost" class="filter-all" @click="emit('update:modelValue', [])">
          {{ allLabel }}<PIcon v-if="modelValue.length === 0" name="check" size="small" />
        </PButton>
        <div v-for="option in options" :key="option.value" class="filter-option">
          <PCheckbox :label="option.label" :model-value="modelValue.includes(option.value)" @update:model-value="toggle(option.value)" />
          <small v-if="option.count != null">{{ formatCount(option.count) }}</small>
        </div>
        <PEmptyState v-if="!options.length" compact :title="t('channelMonitorV2.filters.empty')" />
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, ref, useId, watch } from 'vue'
import { useEventListener, useMediaQuery } from '@vueuse/core'
import { useI18n } from 'vue-i18n'
import { PButton, PCheckbox, PEmptyState, PIcon, PIconButton } from '@/components/passion'
import { monitorIntlLocale } from './monitorFormat'

interface FilterOption { value: string; label: string; count?: number }
const props = defineProps<{
  label: string
  allLabel: string
  modelValue: string[]
  options: FilterOption[]
  compact?: boolean
}>()
const emit = defineEmits<{ 'update:modelValue': [value: string[]] }>()
const { t, locale } = useI18n()
const trigger = ref<HTMLButtonElement>()
const panel = ref<HTMLElement>()
const panelId = useId()
const isOpen = ref(false)
const mobile = useMediaQuery('(max-width: 767px)')
const selectionLabel = computed(() => {
  if (!props.modelValue.length) return props.allLabel
  if (props.modelValue.length === 1) return props.options.find(item => item.value === props.modelValue[0])?.label ?? props.modelValue[0]
  return t('channelMonitorV2.filters.selectedCount', { count: props.modelValue.length })
})
function position() {
  const rect = trigger.value?.getBoundingClientRect()
  if (!rect || !panel.value) return
  const viewport = window.visualViewport
  const left = viewport?.offsetLeft ?? 0
  const top = viewport?.offsetTop ?? 0
  const width = viewport?.width ?? window.innerWidth
  const height = viewport?.height ?? window.innerHeight
  if (mobile.value) {
    Object.assign(panel.value.style, { left: `${left + 8}px`, top: `${top + height - 8}px`, width: `${width - 16}px`, maxHeight: `${height * .65}px`, transform: 'translateY(-100%)' })
    return
  }
  const panelWidth = Math.min(Math.max(240, rect.width), width - 16)
  const below = top + height - rect.bottom - 14
  const above = rect.top - top - 14
  const flip = below < Math.min(panel.value.scrollHeight, 360) && above > below
  Object.assign(panel.value.style, {
    left: `${Math.max(left + 8, Math.min(rect.left, left + width - panelWidth - 8))}px`,
    top: `${flip ? rect.top - 6 : rect.bottom + 6}px`, width: `${panelWidth}px`,
    maxHeight: `${Math.min(420, Math.max(0, flip ? above : below))}px`, transform: flip ? 'translateY(-100%)' : 'none',
  })
}
async function open() {
  if (isOpen.value) return
  isOpen.value = true
  await nextTick()
  panel.value?.showPopover?.()
  position()
  panel.value?.querySelector<HTMLButtonElement>('button')?.focus({ preventScroll: true })
}
function close(restoreFocus = false) {
  isOpen.value = false
  panel.value?.hidePopover?.()
  if (restoreFocus) trigger.value?.focus({ preventScroll: true })
}
function toggle(value: string) {
  const selected = new Set(props.modelValue)
  if (selected.has(value)) selected.delete(value)
  else selected.add(value)
  emit('update:modelValue', [...selected])
}
function formatCount(value: number) {
  return Intl.NumberFormat(locale.value || monitorIntlLocale(), { notation: value >= 10000 ? 'compact' : 'standard' }).format(value)
}
watch(isOpen, (shown, _, cleanup) => {
  if (!shown) return
  const outside = (event: Event) => {
    const node = event.target as Node
    if (!trigger.value?.contains(node) && !panel.value?.contains(node)) close()
  }
  const stops = [
    useEventListener(document, ['pointerdown', 'focusin'], outside, true),
    useEventListener(window, 'resize', position),
    useEventListener(document, 'scroll', event => { if (!panel.value?.contains(event.target as Node)) position() }, true),
  ]
  if (window.visualViewport) stops.push(useEventListener(window.visualViewport, ['resize', 'scroll'], position))
  cleanup(() => stops.forEach(stop => stop()))
}, { flush: 'sync' })
watch(mobile, position)
onBeforeUnmount(() => panel.value?.hidePopover?.())
</script>

<style scoped>
.filter-menu { min-width: 0; }
.filter-trigger { display: flex; align-items: center; gap: 8px; width: 100%; min-height: max(var(--p-target), var(--p-size-control-default)); padding: 6px 12px; border: 1px solid var(--p-color-border-control); border-radius: var(--p-radius-control); background: var(--p-color-surface); color: var(--p-color-text); font: var(--p-type-label); justify-content: space-between; text-align: start; }
.filter-trigger:hover { background: var(--p-color-hover); }
.filter-trigger[aria-expanded="true"] { color: var(--p-color-text); border-color: var(--p-color-border-control); background: var(--p-color-active); }
.filter-trigger:focus-visible { outline: 2px solid var(--p-color-focus); outline-offset: 2px; }
.filter-trigger span { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.filter-dropdown { display: none; position: fixed; inset: auto; margin: 0; padding: 0; z-index: var(--p-layer-popover); border: 1px solid var(--p-color-border-control); border-radius: var(--p-radius-surface); background: var(--p-color-surface); color: var(--p-color-text); box-shadow: var(--p-color-shadow-popover); overflow: auto; overscroll-behavior: contain; }
.filter-dropdown[data-open="true"] { display: block; }
.filter-dropdown header { position: sticky; top: 0; display: flex; align-items: center; justify-content: space-between; padding: 4px 8px 4px 12px; border-bottom: 1px solid var(--p-color-border-subtle); background: var(--p-color-surface); font: var(--p-type-label); z-index: 1; }
.filter-options { padding: 4px; }
.filter-all { width: 100%; justify-content: flex-start; }
.filter-option { display: flex; align-items: center; gap: 8px; padding-inline: 8px; border-radius: var(--p-radius-small); }
.filter-option:hover { background: var(--p-color-hover); }
.filter-option :deep(.p-check) { flex: 1; justify-content: flex-start; gap: 8px; min-width: 0; padding-block: 4px; }
.filter-option :deep(.p-check span) { overflow-wrap: anywhere; font: var(--p-type-label); }
.filter-option small { color: var(--p-color-text-secondary); font: var(--p-type-caption); }
</style>
