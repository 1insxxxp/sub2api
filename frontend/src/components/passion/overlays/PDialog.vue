<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, useId, watch } from 'vue'
import PIconButton from '../controls/PIconButton.vue'
import PTooltip from './PTooltip.vue'

const props = withDefaults(defineProps<{
  open: boolean
  title: string
  closeLabel: string
  width?: 'narrow' | 'normal' | 'wide' | 'extra-wide' | 'full'
  dismissible?: boolean
  closeOnBackdrop?: boolean
  initialFocus?: () => HTMLElement | null
  side?: 'left' | 'right'
}>(), { width: 'normal', dismissible: true })
const emit = defineEmits<{ 'update:open': [value: boolean]; close: [reason: 'escape' | 'outside' | 'trigger'] }>()
const titleId = useId()
const dialog = ref<HTMLDialogElement>()
const heading = ref<HTMLElement>()

function requestClose(reason: 'escape' | 'outside' | 'trigger') {
  if (!props.dismissible) return
  emit('update:open', false)
  emit('close', reason)
}
function sync() {
  if (!dialog.value || props.open === dialog.value.open) return
  if (!props.open) return dialog.value.close()
  // The native top layer retains theme inheritance and restores focus on close.
  dialog.value.showModal()
  const initial = props.initialFocus?.() ?? dialog.value.querySelector<HTMLElement>('[autofocus]') ?? heading.value
  initial?.focus({ preventScroll: true })
}
function containFocus(event: KeyboardEvent) {
  if (event.key !== 'Tab' || !dialog.value?.open) return
  const target = event.target as HTMLElement
  if (target.closest('dialog') !== dialog.value) return
  const controls = Array.from(dialog.value.querySelectorAll<HTMLElement>(
    'a[href], button, input, select, textarea, [tabindex], [contenteditable="true"]'
  )).filter(element => element.tabIndex >= 0 && !element.closest('[hidden], [inert], :disabled')
    && element.getClientRects().length > 0 && getComputedStyle(element).visibility !== 'hidden')
  const first = controls[0]
  const last = controls[controls.length - 1]
  const focused = document.activeElement
  if (!first || (event.shiftKey && (focused === first || !controls.includes(focused as HTMLElement)))) {
    event.preventDefault()
    const destination = last ?? heading.value
    destination?.focus({ preventScroll: true })
  } else if (!event.shiftKey && focused === last) {
    event.preventDefault()
    first.focus({ preventScroll: true })
  }
}
watch(() => props.open, sync, { flush: 'post' })
onMounted(sync)
onBeforeUnmount(() => dialog.value?.close())
</script>

<template>
  <dialog ref="dialog" class="p-dialog" :data-width="width" :data-side="side" :aria-labelledby="titleId"
    @cancel.prevent="requestClose('escape')" @click.self="closeOnBackdrop && requestClose('outside')" @keydown="containFocus">
    <div v-if="open" class="p-dialog-inner">
      <header>
        <h2 :id="titleId" ref="heading" tabindex="-1">{{ title }}</h2>
        <PTooltip v-if="dismissible" :content="closeLabel" placement="bottom-end">
          <template #trigger><PIconButton icon="x" :label="closeLabel" :tooltip="false" @click="requestClose('trigger')" /></template>
        </PTooltip>
      </header>
      <div class="p-dialog-body"><slot /></div>
      <footer v-if="$slots.footer"><slot name="footer" /></footer>
    </div>
  </dialog>
</template>
