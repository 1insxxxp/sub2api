<script setup lang="ts">
import { ref, watchPostEffect } from 'vue'
import { useI18n } from 'vue-i18n'
import { PDialog } from '@/components/passion'
import { usePassionAppearance } from '@/composables/usePassionAppearance'
import { getTooltipPosition } from '@/utils/floatingPanel'

const props = defineProps<{ title: string; anchor: HTMLElement; expanded: boolean }>()
const emit = defineEmits<{ close: [] }>()
const { t } = useI18n()
const appearance = usePassionAppearance()
const preview = ref<HTMLElement>()

watchPostEffect((cleanup) => {
  const el = preview.value
  if (!el || props.expanded) return
  const { left, top } = getTooltipPosition(props.anchor.getBoundingClientRect(), el.getBoundingClientRect(),
    document.documentElement.clientWidth || window.innerWidth, window.innerHeight, 'right')
  el.style.left = `${left}px`
  el.style.top = `${top}px`
  const close = () => emit('close')
  const onKey = (event: KeyboardEvent) => {
    if (event.key === 'Escape') close()
  }
  document.addEventListener('keydown', onKey)
  document.addEventListener('scroll', close, true)
  window.addEventListener('resize', close)
  cleanup(() => {
    document.removeEventListener('keydown', onKey)
    document.removeEventListener('scroll', close, true)
    window.removeEventListener('resize', close)
  })
})
</script>

<template>
  <PDialog v-if="expanded" v-bind="appearance" open width="narrow" close-on-backdrop
    class="passion-ui usage-breakdown-dialog" :title="title" :close-label="t('common.close')" @close="emit('close')">
    <div class="usage-breakdown"><slot /></div>
  </PDialog>
  <Teleport v-else to="body">
    <div ref="preview" role="tooltip" v-bind="appearance" class="fixed passion-ui usage-breakdown usage-breakdown-preview">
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
  max-height: calc(100dvh - 16px);
  overflow: hidden;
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
.usage-breakdown-preview strong { display: block; margin-bottom: var(--p-space-8); }
.usage-breakdown :deep(.justify-between) { gap: var(--p-space-12); align-items: baseline; padding-block: 2px; }
.usage-breakdown :deep(.justify-between > span) { min-width: 0; color: var(--p-color-text-secondary); }
.usage-breakdown :deep(.justify-between > span:last-child) { text-align: end; color: var(--p-color-text); }
.usage-breakdown :deep(.justify-between > .text-green-400) { color: var(--p-color-success); }
.usage-breakdown :deep(.border-gray-700) { border-color: var(--p-color-border-subtle); }
.usage-breakdown :deep(.text-gray-300) { color: var(--p-color-text-secondary); }
</style>
