<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, useId, watch } from 'vue'
import PIconButton from '../controls/PIconButton.vue'
import PTooltip from './PTooltip.vue'
import { cycleDialogFocus } from './dialogFocus'

const props = withDefaults(defineProps<{
  id?: string
  open: boolean
  title: string
  closeLabel: string
  side?: 'left' | 'right' | 'bottom'
  modal?: boolean
  width?: 'normal' | 'wide'
  dismissible?: boolean
  initialFocus?: () => HTMLElement | null
  returnFocus?: () => HTMLElement | null
}>(), {
  side: 'right',
  modal: true,
  width: 'normal',
  dismissible: true,
})

const emit = defineEmits<{
  'update:open': [value: boolean]
  close: [reason: 'escape' | 'outside' | 'trigger']
}>()

const drawer = ref<HTMLDialogElement>()
const heading = ref<HTMLElement>()
const titleId = useId()
let activeMode: boolean | undefined
let returnTarget: HTMLElement | null = null
let backdropPointer: number | null = null
let disposed = false

function focusHeading() {
  const initial = props.initialFocus?.() ?? drawer.value?.querySelector<HTMLElement>('[autofocus]') ?? heading.value
  initial?.focus({ preventScroll: true })
}

function openDrawer() {
  const element = drawer.value
  if (!element) return

  activeMode = props.modal
  if (props.modal && typeof element.showModal === 'function') element.showModal()
  else if (!props.modal && typeof element.show === 'function') element.show()
  else element.open = true

  if (props.modal) focusHeading()
}

function showDrawer() {
  const element = drawer.value
  if (!element) return

  if (!element.open) {
    const active = document.activeElement
    returnTarget = props.returnFocus?.() ?? (active instanceof HTMLElement ? active : null)
    openDrawer()
    return
  }

  if (activeMode === props.modal) return
  const focusedInside = element.contains(document.activeElement)
    ? document.activeElement as HTMLElement
    : null
  if (typeof element.close === 'function') element.close()
  else element.open = false
  activeMode = undefined
  openDrawer()
  if (!props.modal) focusedInside?.focus({ preventScroll: true })
}

function restoreFocus() {
  if (disposed) return
  const target = props.returnFocus?.() ?? returnTarget
  returnTarget = null
  if (target?.isConnected) requestAnimationFrame(() => target.focus({ preventScroll: true }))
}

function hideDrawer(restore = true) {
  const element = drawer.value
  if (!element?.open) return
  if (typeof element.close === 'function') element.close()
  else element.open = false
  activeMode = undefined
  if (restore) restoreFocus()
}

function requestClose(reason: 'escape' | 'outside' | 'trigger') {
  if (!props.dismissible) return
  emit('update:open', false)
  emit('close', reason)
}

function onPointerDown(event: PointerEvent) {
  backdropPointer = props.modal && event.target === drawer.value && event.button === 0
    ? event.pointerId
    : null
}

function onPointerUp(event: PointerEvent) {
  const dismissed = backdropPointer !== null && backdropPointer === event.pointerId && event.target === drawer.value
  backdropPointer = null
  if (dismissed) requestClose('outside')
}

function containFocus(event: KeyboardEvent) {
  if (!drawer.value?.open) return
  if (props.modal && event.key === 'Escape') {
    event.preventDefault()
    event.stopPropagation()
    requestClose('escape')
    return
  }
  if (!props.modal) {
    if (event.key === 'Escape') requestClose('escape')
    return
  }
  if (!heading.value) return
  cycleDialogFocus(event, drawer.value, heading.value)
}

watch(() => [props.open, props.modal] as const, ([open]) => {
  if (open) showDrawer()
  else hideDrawer()
}, { flush: 'post' })

onMounted(() => {
  if (props.open) showDrawer()
})
onBeforeUnmount(() => {
  disposed = true
  hideDrawer(false)
})
</script>

<template>
  <dialog
    ref="drawer"
    :id="id"
    class="p-dialog p-drawer"
    :data-drawer-side="side"
    :data-width="width"
    :data-modal="modal"
    :role="modal ? 'dialog' : 'complementary'"
    :aria-modal="modal ? 'true' : undefined"
    :aria-labelledby="titleId"
    @cancel.prevent="requestClose('escape')"
    @pointerdown="onPointerDown"
    @pointerup="onPointerUp"
    @pointercancel="backdropPointer = null"
    @keydown="containFocus"
  >
    <div v-if="open" class="p-dialog-inner p-drawer-inner">
      <header>
        <h2 :id="titleId" ref="heading" tabindex="-1">{{ title }}</h2>
        <PTooltip v-if="dismissible" :content="closeLabel" placement="bottom-end">
          <template #trigger>
            <PIconButton icon="x" :label="closeLabel" :tooltip="false" @click="requestClose('trigger')" />
          </template>
        </PTooltip>
      </header>
      <div class="p-drawer-body"><slot /></div>
      <footer v-if="$slots.footer"><slot name="footer" /></footer>
    </div>
  </dialog>
</template>

<style scoped>
.p-dialog.p-drawer {
  position: fixed;
  display: flex;
  flex-direction: column;
  width: 400px;
  max-width: calc(100vw - 32px);
  height: 100dvh;
  max-height: 100dvh;
  margin: 0;
  overflow: hidden;
  border: 1px solid var(--p-color-border-subtle);
  border-radius: 0;
  background: var(--p-color-surface-raised);
  color: var(--p-color-text);
  box-shadow: var(--p-color-shadow-dialog);
  --p-limit: 100dvh;
}
.p-dialog.p-drawer:not([open]) { display: none; }
.p-dialog.p-drawer[data-width='wide'] { width: 560px; }
.p-dialog.p-drawer[data-drawer-side='right'] { inset: 0 0 0 auto; border-block: 0; border-inline-end: 0; }
.p-dialog.p-drawer[data-drawer-side='left'] { inset: 0 auto 0 0; border-block: 0; border-inline-start: 0; }
.p-dialog.p-drawer[data-drawer-side='bottom'] {
  inset: auto 0 0;
  width: 100vw;
  max-width: 100vw;
  height: auto;
  max-height: min(85dvh, calc(100dvh - env(safe-area-inset-top)));
  border-inline: 0;
  border-block-end: 0;
  border-radius: var(--p-radius-surface) var(--p-radius-surface) 0 0;
  --p-limit: min(85dvh, calc(100dvh - env(safe-area-inset-top)));
}
.p-drawer[data-drawer-side='bottom'] .p-drawer-body { flex: 0 1 auto; max-height: calc(85dvh - 72px - env(safe-area-inset-top) - env(safe-area-inset-bottom)); }
.p-drawer-inner { display: flex; flex: 1; flex-direction: column; min-width: 0; min-height: 0; }
.p-drawer-inner > header,
.p-drawer-inner > footer { display: flex; flex: none; align-items: center; gap: var(--p-space-12); padding: var(--p-space-16) var(--p-space-20); }
.p-drawer-inner > header { justify-content: space-between; border-block-end: 1px solid var(--p-color-border-subtle); padding-block-start: calc(var(--p-space-16) + env(safe-area-inset-top)); }
.p-drawer-inner > header h2 { min-width: 0; outline: none; font: var(--p-type-section); overflow-wrap: anywhere; }
.p-drawer-inner > footer { justify-content: flex-end; border-block-start: 1px solid var(--p-color-border-subtle); padding-block-end: calc(var(--p-space-16) + env(safe-area-inset-bottom)); }
.p-drawer-body { flex: 1; min-height: 0; overflow: auto; overscroll-behavior: contain; padding: var(--p-space-16) var(--p-space-20); }
@media (prefers-reduced-motion: no-preference) {
  .p-drawer[data-drawer-side='right'][open] .p-drawer-inner { animation: p-drawer-in-right var(--p-motion-overlay-enter) var(--p-motion-easing); }
  .p-drawer[data-drawer-side='left'][open] .p-drawer-inner { animation: p-drawer-in-left var(--p-motion-overlay-enter) var(--p-motion-easing); }
  .p-drawer[data-drawer-side='bottom'][open] .p-drawer-inner { animation: p-drawer-in-bottom var(--p-motion-overlay-enter) var(--p-motion-easing); }
  @keyframes p-drawer-in-right { from { opacity: .7; transform: translateX(12px); } }
  @keyframes p-drawer-in-left { from { opacity: .7; transform: translateX(-12px); } }
  @keyframes p-drawer-in-bottom { from { opacity: .7; transform: translateY(12px); } }
}
@media (max-width: 639px) {
  .p-dialog.p-drawer[data-drawer-side='left'],
  .p-dialog.p-drawer[data-drawer-side='right'] { width: 100vw; max-width: 100vw; }
  .p-drawer-inner > header,
  .p-drawer-inner > footer { padding-inline: var(--p-space-16); }
  .p-drawer-body { padding-inline: var(--p-space-16); }
}
</style>
