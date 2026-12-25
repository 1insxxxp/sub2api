<script setup lang="ts">
import { computed, onBeforeUnmount, ref, useId } from 'vue'
import PIconButton from '../controls/PIconButton.vue'

const props = withDefaults(defineProps<{
  code: string
  label: string
  language?: string
  wrap?: boolean
  copyable?: boolean
  copyLabel?: string
  lineNumbers?: boolean
  maxHeight?: number
}>(), { language: 'text', wrap: false, copyable: true, lineNumbers: false })
const emit = defineEmits<{ copied: []; error: [error: Error] }>()
const labelId = useId()
const content = ref<HTMLElement>()
const region = ref<HTMLElement>()
const copying = ref(false)
const lines = computed(() => props.code.split('\n'))
const heightStyle = computed(() => props.maxHeight && Number.isFinite(props.maxHeight) && props.maxHeight > 0
  ? { maxBlockSize: `${props.maxHeight}px` } : undefined)
let mounted = true

async function copy() {
  if (copying.value) return
  copying.value = true
  try {
    if (!navigator.clipboard?.writeText) throw new Error('Clipboard unavailable')
    await navigator.clipboard.writeText(props.code)
    if (mounted) emit('copied')
  } catch (error) {
    if (mounted) emit('error', error instanceof Error ? error : new Error('Copy failed'))
  } finally {
    if (mounted) copying.value = false
  }
}

function selectAll() {
  if (!content.value) return
  region.value?.focus({ preventScroll: true })
  const range = document.createRange()
  range.selectNodeContents(content.value)
  const selection = window.getSelection()
  selection?.removeAllRanges()
  selection?.addRange(range)
}
function scrollToEnd() {
  if (region.value) region.value.scrollTop = region.value.scrollHeight
}
defineExpose({ selectAll, scrollToEnd })
onBeforeUnmount(() => { mounted = false })
</script>

<template>
  <section class="p-code-block" :data-wrap="wrap" :data-language="language">
    <header>
      <span :id="labelId">{{ label }}</span>
      <PIconButton v-if="copyable && copyLabel" icon="copy" :label="copyLabel" :loading="copying" @click="copy" />
    </header>
    <pre ref="region" tabindex="0" role="region" :aria-labelledby="labelId" :style="heightStyle"><code ref="content"><template v-if="lineNumbers"><span v-for="(line, index) in lines" :key="index" class="p-code-line" :style="{ gridTemplateColumns: `${String(lines.length).length + 1}ch minmax(0, 1fr)` }"><span aria-hidden="true" class="p-code-line-number" :data-line-number="index + 1" /><span>{{ line }}{{ index < lines.length - 1 ? '\n' : '' }}</span></span></template><template v-else>{{ code }}</template></code></pre>
  </section>
</template>

<style scoped>
.p-code-block { min-inline-size: 0; max-inline-size: 100%; border: 1px solid var(--p-color-border-subtle); border-radius: var(--p-radius-control); background: var(--p-color-surface-muted); color: var(--p-color-text); }
header { display: flex; align-items: center; justify-content: space-between; gap: var(--p-space-12); min-block-size: var(--p-size-touch-target); padding-inline: var(--p-space-12); border-block-end: 1px solid var(--p-color-border-subtle); }
header > span { min-inline-size: 0; padding-block: var(--p-space-8); font: var(--p-type-label); overflow-wrap: anywhere; }
pre { max-inline-size: 100%; margin: 0; padding: var(--p-space-12); overflow: auto; white-space: pre; tab-size: 2; font: var(--p-type-code); }
pre:focus-visible { outline: 2px solid var(--p-color-focus); outline-offset: -2px; }
code { font: inherit; }
.p-code-line { display: grid; min-inline-size: max-content; min-block-size: 1lh; column-gap: var(--p-space-12); }
.p-code-line-number { user-select: none; color: var(--p-color-text-secondary); text-align: end; }
.p-code-line-number::before { content: attr(data-line-number); }
[data-wrap='true'] pre { white-space: pre-wrap; overflow-wrap: anywhere; }
[data-wrap='true'] .p-code-line { min-inline-size: 0; }
</style>
