<script setup lang="ts">
import { computed, nextTick, useId, watch, type ComponentPublicInstance } from 'vue'
import { useOptionPopup } from '../controls/useOptionPopup'
import { useMenuNavigation } from './useMenuNavigation'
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
const { keyboard, focusAt, navigate, resetSearch } = useMenuNavigation(panel, dismiss)
let last = false

function setTrigger(el: Element | ComponentPublicInstance | null) {
  const node = el instanceof Element ? el : el?.$el
  trigger.value = node instanceof HTMLElement ? node : undefined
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
  resetSearch()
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

<style src="./menu.css"></style>
