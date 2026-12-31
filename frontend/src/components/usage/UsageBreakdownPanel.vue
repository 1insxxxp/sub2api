<script setup lang="ts">
import { ref, watchPostEffect } from 'vue'
import { usePassionAppearance } from '@/composables/usePassionAppearance'
import { getTooltipPosition } from '@/utils/floatingPanel'

const props = defineProps<{ id: string; title: string; anchor: HTMLElement; pinned: boolean }>()
const emit = defineEmits<{ close: [] }>()
const appearance = usePassionAppearance()
const preview = ref<HTMLElement>()

watchPostEffect((cleanup) => {
  const el = preview.value
  if (!el) return
  const anchor = props.anchor
  const rect = anchor.getBoundingClientRect()
  const box = el.getBoundingClientRect()
  const width = document.documentElement.clientWidth || window.innerWidth
  const right = getTooltipPosition(rect, box, width, window.innerHeight, 'right')
  // Keep both detail buttons reachable when a side placement covers the next cell.
  const triggers = anchor.closest('tr')?.querySelectorAll('.usage-detail-trigger')
  const overlaps = (target: DOMRect) => right.left < target.right && right.left + box.width > target.left
    && right.top < target.bottom && right.top + box.height > target.top
  const blocked = overlaps(rect) || Array.from(triggers ?? []).some(button =>
    button !== anchor && overlaps(button.getBoundingClientRect()))
  const { left, top } = blocked ? getTooltipPosition(rect, box, width, window.innerHeight, 'top') : right
  el.style.left = `${left}px`
  el.style.top = `${top}px`
  const close = () => emit('close')
  const onKey = (event: KeyboardEvent) => {
    if (event.key === 'Escape' || event.key === 'Tab') close()
  }
  const onPointerDown = (event: PointerEvent) => {
    const path = event.composedPath()
    if (!path.includes(anchor) && !path.includes(el)) close()
  }
  const onScroll = (event: Event) => {
    if (!event.composedPath().includes(el)) close()
  }
  document.addEventListener('keydown', onKey)
  document.addEventListener('pointerdown', onPointerDown, true)
  document.addEventListener('scroll', onScroll, true)
  window.addEventListener('resize', close)
  cleanup(() => {
    document.removeEventListener('keydown', onKey)
    document.removeEventListener('pointerdown', onPointerDown, true)
    document.removeEventListener('scroll', onScroll, true)
    window.removeEventListener('resize', close)
  })
})
</script>

<template>
  <Teleport to="body">
    <div :id="id" ref="preview" role="tooltip" v-bind="appearance" class="fixed passion-ui usage-breakdown usage-breakdown-preview"
      :class="{ 'is-pinned': pinned }">
      <strong>{{ title }}</strong>
      <slot />
    </div>
  </Teleport>
</template>

<style scoped>
.usage-breakdown { font: var(--p-type-body); font-variant-numeric: tabular-nums; overflow-wrap: anywhere; }
.usage-breakdown-preview {
  inset: 0 auto auto 0;
  width: max-content;
  max-width: min(400px, calc(100vw - 16px));
  max-height: calc(100vh - 16px);
  max-height: calc(100dvh - 16px);
  overflow: auto;
  overscroll-behavior: contain;
  pointer-events: none;
  z-index: var(--p-layer-popover);
  background: var(--p-color-surface-raised);
  color: var(--p-color-text);
  border: 1px solid var(--p-color-border-subtle);
  border-radius: var(--p-radius-surface);
  box-shadow: var(--p-color-shadow-popover);
  padding: var(--p-space-12);
  font: var(--p-type-caption);
}
.usage-breakdown-preview.is-pinned { pointer-events: auto; }
.usage-breakdown-preview strong { display: block; margin-bottom: var(--p-space-8); }
.usage-breakdown :deep(.justify-between) { gap: var(--p-space-12); align-items: baseline; padding-block: 2px; }
.usage-breakdown :deep(.justify-between > span) { min-width: 0; color: var(--p-color-text-secondary); }
.usage-breakdown :deep(.justify-between > span:last-child) { text-align: end; color: var(--p-color-text); }
.usage-breakdown :deep(.justify-between > .text-green-400) { color: var(--p-color-success); }
.usage-breakdown :deep(.border-gray-700) { border-color: var(--p-color-border-subtle); }
.usage-breakdown :deep(.text-gray-300) { color: var(--p-color-text-secondary); }
</style>
