<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'
import type { ToastMessage } from '../types'
import PIcon from '../controls/PIcon.vue'
import PIconButton from '../controls/PIconButton.vue'
import PButton from '../controls/PButton.vue'
import { toneIcon } from './toneIcon'

const props = withDefaults(defineProps<ToastMessage>(), { tone: 'neutral' })
const emit = defineEmits<{ dismiss: [id: string]; action: [id: string] }>()
const hovered = ref(false)
const focused = ref(false)
let timer: ReturnType<typeof setTimeout> | undefined
let remaining = 0
let started = 0
let previousFocus: HTMLElement | null = null

function pause() {
  if (timer === undefined) return
  clearTimeout(timer)
  timer = undefined
  remaining = Math.max(1, remaining - (performance.now() - started))
}
function dismiss() {
  pause()
  remaining = 0
  emit('dismiss', props.id)
}
function sync() {
  if (hovered.value || focused.value || document.hidden) return pause()
  if (remaining <= 0 || timer !== undefined) return
  started = performance.now()
  timer = setTimeout(dismiss, remaining)
}
function reset() {
  pause()
  remaining = props.duration ?? (props.tone === 'danger' ? 0 : props.action ? 8000 : 4000)
  sync()
}
function focusIn(event: FocusEvent) {
  if (event.relatedTarget instanceof HTMLElement && !(event.currentTarget as HTMLElement).contains(event.relatedTarget)) {
    previousFocus = event.relatedTarget
  }
  focused.value = true
}
function focusOut(event: FocusEvent) {
  if (!(event.currentTarget as HTMLElement).contains(event.relatedTarget as Node | null)) focused.value = false
}
watch([hovered, focused], sync, { flush: 'sync' })
watch(() => [props.id, props.duration, props.message, props.tone, props.action?.label], reset)
onMounted(() => {
  document.addEventListener('visibilitychange', sync)
  reset()
})
onBeforeUnmount(() => {
  document.removeEventListener('visibilitychange', sync)
  pause()
  remaining = 0
  if (focused.value && previousFocus?.isConnected) previousFocus.focus({ preventScroll: true })
})
</script>

<template>
  <div class="p-toast" @mouseenter="hovered = true" @mouseleave="hovered = false" @focusin="focusIn" @focusout="focusOut">
    <PIcon :name="toneIcon[tone]" :data-tone="tone" />
    <div class="p-message">
      <span :role="urgent ? 'alert' : 'status'">{{ message }}</span>
      <PButton v-if="action" variant="ghost" size="compact" @click="$emit('action', id)">{{ action.label }}</PButton>
    </div>
    <PIconButton icon="x" size="compact" :label="dismissLabel" @click="dismiss" />
  </div>
</template>
