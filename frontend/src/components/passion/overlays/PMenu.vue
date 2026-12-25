<script setup lang="ts">
import { computed, nextTick, ref, useId, watch, type ComponentPublicInstance } from 'vue'
import { useOptionPopup } from '../controls/useOptionPopup'
import PIcon from '../controls/PIcon.vue'
import type { IconName, OptionValue } from '../types'

export interface MenuItem {
  key: OptionValue
  label: string
  icon?: IconName
  tone?: 'neutral' | 'danger'
  separatorBefore?: boolean
  disabled?: boolean
  href?: string
}
const props = defineProps<{ items: readonly MenuItem[]; label: string }>()
const emit = defineEmits<{ select: [key: OptionValue] }>()
const open = defineModel<boolean>('open', { default: false })
const controls = useId()
const { trigger, panel, close, show, position } = useOptionPopup({ menu: true }, open)
const keyboard = ref(true)
let last = false
let prefix = ''
let typedAt = 0

function setTrigger(el: Element | ComponentPublicInstance | null) {
  const node = el instanceof Element ? el : el?.$el
  trigger.value = node instanceof HTMLElement ? node : undefined
}
function focusAt(index: number) {
  const nodes = panel.value?.querySelectorAll<HTMLElement>('[role=menuitem]')
  if (!nodes?.length) return
  const item = nodes[(index + nodes.length) % nodes.length]
  item.focus({ preventScroll: true })
  item.scrollIntoView?.({ block: 'nearest' })
}
function dismiss() {
  close()
  trigger.value?.focus({ preventScroll: true })
}
function toggle(event?: MouseEvent) {
  keyboard.value = !event?.detail
  if (open.value) dismiss()
  else if (props.items.length) show()
}
function fromTrigger(event: KeyboardEvent) {
  if (!['ArrowDown', 'ArrowUp'].includes(event.key) || !props.items.length) return
  event.preventDefault()
  keyboard.value = true
  last = event.key === 'ArrowUp'
  if (open.value) focusAt(last ? -1 : 0)
  else show()
}
const triggerProps = computed(() => ({
  ref: setTrigger, type: 'button' as const, 'aria-haspopup': 'menu' as const,
  'aria-expanded': open.value, 'aria-controls': open.value ? controls : undefined,
  onClick: toggle, onKeydown: fromTrigger,
}))
watch(open, async shown => {
  if (!shown) return
  prefix = ''
  await nextTick()
  if (open.value) focusAt(last ? -1 : 0)
  last = false
}, { immediate: true, flush: 'post' })
watch(() => props.items.length, async count => {
  if (!open.value) return
  if (!count) return dismiss()
  await nextTick()
  position()
  if (!panel.value?.contains(document.activeElement)) focusAt(0)
})
function choose(item: MenuItem, event: MouseEvent) {
  if (item.disabled || !open.value) return event.preventDefault()
  dismiss()
  emit('select', item.key)
}
function navigate(event: KeyboardEvent) {
  keyboard.value = true
  if (event.key === 'Tab') return dismiss()
  if (event.altKey || event.ctrlKey || event.metaKey || event.isComposing) return
  const entries = Array.from(panel.value?.querySelectorAll('[role=menuitem]') ?? [])
  const index = entries.indexOf(document.activeElement as Element)
  const targets: Record<string, number> = { ArrowUp: index - 1, ArrowDown: index + 1, Home: 0, End: -1 }
  if (event.key === 'Escape') dismiss()
  else if (Object.prototype.hasOwnProperty.call(targets, event.key)) focusAt(targets[event.key])
  else if (event.key === ' ' && event.target instanceof HTMLAnchorElement) event.target.click()
  else if (event.key.length === 1 && event.key !== ' ') {
    const now = Date.now()
    const char = event.key.toLocaleLowerCase()
    prefix = now - typedAt > 500 || prefix === char ? char : prefix + char
    typedAt = now
    for (let step = 1; step <= props.items.length; step++) {
      const next = (index + step) % props.items.length
      if (props.items[next].label.toLocaleLowerCase().startsWith(prefix)) {
        focusAt(next)
        break
      }
    }
  } else return
  event.stopPropagation()
  event.preventDefault()
}
defineExpose({ focusFirst: () => focusAt(0) })
</script>

<template>
  <slot name="trigger" :open="open" :controls="controls" :toggle="toggle" :trigger-props="triggerProps" />
  <Teleport to="body">
    <div v-if="open" :id="controls" ref="panel" popover="manual" role="menu" :aria-label="label"
      class="p-options p-menu" :data-keyboard="keyboard" @pointerdown="keyboard = false" @keydown="navigate">
      <template v-for="(item, index) in items" :key="item.key">
        <div v-if="index && item.separatorBefore" role="separator" />
        <component :is="item.href ? 'a' : 'button'" :type="item.href ? undefined : 'button'"
          :href="item.disabled ? undefined : item.href" role="menuitem" tabindex="-1"
          :aria-disabled="item.disabled || undefined" :data-tone="item.tone" @click="choose(item, $event)">
          <PIcon v-if="item.icon" :name="item.icon" size="small" />{{ item.label }}
        </component>
      </template>
    </div>
  </Teleport>
</template>

<style scoped>
.p-menu { width: max-content; min-width: min(160px, 100vw - 16px); max-width: min(280px, 100vw - 16px); }
.p-menu [role=separator] { margin-block: var(--p-space-4); border-top: 1px solid var(--p-color-border-subtle); }
.p-menu [role=menuitem] {
  display: flex;
  align-items: center;
  gap: var(--p-space-8);
  width: 100%;
  min-height: var(--p-size-control-compact);
  padding: var(--p-space-4) var(--p-space-8);
  background: transparent;
  border: 0;
  border-radius: var(--p-radius-small);
  color: inherit;
  font: var(--p-type-body);
  text-align: start;
  text-decoration: none;
  overflow-wrap: anywhere;
  cursor: pointer;
}
.p-menu [role=menuitem]:focus { outline: none; }
.p-menu[data-keyboard=true] [role=menuitem]:focus { outline: 2px solid var(--p-color-text-secondary); outline-offset: -2px; }
.p-menu[data-keyboard=true] [role=menuitem]:not([aria-disabled]):focus { background: var(--p-color-hover); }
@media (hover: hover) {
  .p-menu [role=menuitem]:not([aria-disabled]):hover { background: var(--p-color-hover); }
  .p-menu [role=menuitem][data-tone=danger]:not([aria-disabled]):hover { background: var(--p-color-danger-soft); }
}
.p-menu [role=menuitem][data-tone=danger] { color: var(--p-color-danger); }
.p-menu[data-keyboard=true] [role=menuitem][data-tone=danger]:not([aria-disabled]):focus { background: var(--p-color-danger-soft); }
.p-menu [role=menuitem] .p-icon { flex: none; }
@media (max-width: 1023px), (pointer: coarse) {
  .p-menu [role=menuitem] { min-height: var(--p-size-touch-target); }
}
@media (prefers-reduced-motion: no-preference) {
  .p-menu [role=menuitem] { transition: background-color var(--p-motion-feedback); }
}
</style>
