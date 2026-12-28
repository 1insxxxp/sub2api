<script setup lang="ts">
import { onBeforeUnmount, ref, watch } from 'vue'
import type { ControlSize } from '../types'
import PIconButton from './PIconButton.vue'

const props = withDefaults(defineProps<{
  text: string
  label: string
  disabled?: boolean
  successLabel: string
  errorLabel: string
  size?: ControlSize
}>(), { size: 'default' })

const emit = defineEmits<{ copied: []; error: [error: Error] }>()
const copying = ref(false)
const copied = ref(false)
const copyError = ref(false)
const fallbackInput = ref<HTMLInputElement | null>(null)
let resetTimer: ReturnType<typeof setTimeout> | null = null
let mounted = true

function clearResetTimer() {
  if (resetTimer) {
    clearTimeout(resetTimer)
    resetTimer = null
  }
}

function clearStatus() {
  clearResetTimer()
  copied.value = false
  copyError.value = false
}

async function copy() {
  if (props.disabled || copying.value) return
  clearStatus()
  copying.value = true
  try {
    if (!navigator.clipboard?.writeText) throw new Error('Clipboard unavailable')
    await navigator.clipboard.writeText(props.text)
    if (!mounted) return
    copied.value = true
    emit('copied')
    resetTimer = setTimeout(() => {
      if (mounted) copied.value = false
      resetTimer = null
    }, 1600)
  } catch (cause) {
    if (!mounted) return
    const error = cause instanceof Error ? cause : new Error('Copy failed')
    copyError.value = true
    emit('error', error)
  } finally {
    if (mounted) copying.value = false
  }
}

function selectFallback() {
  fallbackInput.value?.focus({ preventScroll: true })
  fallbackInput.value?.select()
}

watch(() => props.text, clearStatus)
defineExpose({ focus: () => fallbackInput.value?.focus() })
onBeforeUnmount(() => {
  mounted = false
  clearResetTimer()
})
</script>

<template>
  <span class="p-copy-button" :data-size="size">
    <PIconButton
      :icon="copied ? 'check' : 'copy'"
      :label="copied ? successLabel : label"
      :size="size"
      :disabled="disabled"
      :loading="copying"
      @click="copy"
    />
    <span v-if="copyError" class="p-copy-fallback" role="alert">
      <input
        ref="fallbackInput"
        :value="text"
        readonly
        :aria-label="errorLabel"
        @click="selectFallback"
      />
      <button type="button" @click="selectFallback">{{ errorLabel }}</button>
    </span>
  </span>
</template>

<style scoped>
.p-copy-button { display: inline-flex; min-width: 0; align-items: center; gap: var(--p-space-8); }
.p-copy-fallback { display: inline-flex; min-width: 0; max-width: min(100%, 28rem); align-items: center; gap: var(--p-space-6); color: var(--p-color-danger); font: var(--p-type-caption); }
.p-copy-fallback input { min-width: 0; max-width: 14rem; padding: 2px 6px; border: 1px solid var(--p-color-border-control); border-radius: var(--p-radius-small); background: var(--p-color-surface); color: var(--p-color-text); font: var(--p-type-code); }
.p-copy-fallback button { min-height: var(--p-size-control-compact); padding: 2px 6px; border: 1px solid var(--p-color-border-control); border-radius: var(--p-radius-small); color: var(--p-color-danger); font: var(--p-type-caption); white-space: nowrap; }
.p-copy-fallback :is(input, button):focus-visible { outline: 2px solid var(--p-color-focus); outline-offset: 2px; }
@media (max-width: 639px) {
  .p-copy-fallback { align-items: stretch; flex-direction: column; }
  .p-copy-fallback input { width: min(100%, 14rem); max-width: 100%; min-height: var(--p-size-touch-target); }
  .p-copy-fallback button { min-height: var(--p-size-touch-target); }
}
</style>
