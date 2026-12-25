<script setup lang="ts">
import { computed, nextTick, onBeforeUpdate, onUpdated, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { PIcon, PTooltip, type IconName } from '@/components/passion'
import SupportYolk from './SupportYolk.vue'

type Tool = 'support' | 'trial' | 'checkin' | 'top'
const props = withDefaults(defineProps<{
  collapsed?: boolean; activeTool?: Tool | null; controls?: string
}>(), { collapsed: false, activeTool: null })
const emit = defineEmits<{
  'update:collapsed': [value: boolean]
  select: [tool: Exclude<Tool, 'support'>]
  toggleSupport: [event: MouseEvent]
}>()
const { t } = useI18n()
const toolbar = ref<HTMLElement>()
const focusedKey = ref('support')
const tools = computed(() => {
  const items: Array<{ key: Tool | 'toggle'; label: string; icon: IconName; test: string }> = [
    { key: 'support', label: t('onsiteSupport.title'), icon: 'chat', test: 'support-launcher' },
  ]
  if (!props.collapsed) items.push(
    { key: 'trial', label: t('onsiteSupport.trial'), icon: 'gift', test: 'support-trial-tool' },
    { key: 'checkin', label: t('onsiteSupport.checkinTool'), icon: 'calendar', test: 'support-checkin-tool' },
    { key: 'top', label: t('onsiteSupport.topTool'), icon: 'arrowUp', test: 'support-top-tool' },
  )
  items.push({ key: 'toggle', label: t(props.collapsed ? 'onsiteSupport.expandToolbar' : 'onsiteSupport.collapseToolbar'),
    icon: props.collapsed ? 'chevronLeft' : 'chevronRight', test: 'support-toolbar-toggle' })
  return items
})
function focusTool(key: string) {
  const button = toolbar.value?.querySelector<HTMLButtonElement>(`[data-tool="${key}"]`)
    ?? toolbar.value?.querySelector<HTMLButtonElement>('[data-tool="support"]')
  if (button) {
    focusedKey.value = button.dataset.tool ?? 'support'
    button.focus({ preventScroll: true })
    button.scrollIntoView?.({ block: 'nearest', inline: 'nearest', behavior: 'instant' })
  }
}
let restoreFocus = false
onBeforeUpdate(() => {
  const active = document.activeElement as HTMLElement | null
  restoreFocus = !!toolbar.value?.contains(active) && !tools.value.some(tool => tool.key === active?.dataset.tool)
})
onUpdated(() => { if (restoreFocus) { restoreFocus = false; focusTool('support') } })
watch(tools, items => {
  if (!items.some(tool => tool.key === focusedKey.value)) focusedKey.value = 'support'
})
function onKey(event: KeyboardEvent, index: number) {
  if (event.isComposing || event.altKey || event.ctrlKey || event.metaKey) return
  const last = tools.value.length - 1
  let next = index
  if (event.key === 'ArrowDown' || event.key === 'ArrowRight') next = index === last ? 0 : index + 1
  else if (event.key === 'ArrowUp' || event.key === 'ArrowLeft') next = index === 0 ? last : index - 1
  else if (event.key === 'Home') next = 0
  else if (event.key === 'End') next = last
  else return
  event.preventDefault()
  focusTool(tools.value[next].key)
}
function activate(key: Tool | 'toggle', event: MouseEvent) {
  if (key === 'support') emit('toggleSupport', event)
  else if (key === 'toggle') {
    emit('update:collapsed', !props.collapsed)
    void nextTick(() => focusTool('toggle'))
  } else emit('select', key)
}
defineExpose({ focusTool })
</script>

<template>
  <nav ref="toolbar" class="support-toolbar" role="toolbar" :aria-label="t('onsiteSupport.toolbar')" aria-orientation="vertical">
    <PTooltip v-for="(tool, index) in tools" :key="tool.key" :content="tool.label" placement="left">
      <template #trigger>
        <button :data-test="tool.test" :data-tool="tool.key" type="button" class="support-toolbar-button"
          :class="{ 'support-toolbar-yolk': tool.key === 'support', 'support-toolbar-toggle': tool.key === 'toggle' }"
          :aria-label="tool.label" :aria-expanded="tool.key === 'toggle' ? !collapsed : tool.key === 'support' || tool.key === 'trial' ? activeTool === tool.key : undefined"
          :aria-controls="(tool.key === 'support' || tool.key === 'trial') && activeTool === tool.key ? controls : undefined"
          :aria-haspopup="tool.key === 'support' || tool.key === 'trial' ? 'dialog' : undefined"
          :tabindex="focusedKey === tool.key ? 0 : -1" @click="activate(tool.key, $event)" @keydown="onKey($event, index)" @focus="focusedKey = tool.key">
          <span v-if="tool.key === 'support'" class="support-toolbar-avatar"><SupportYolk motion="resting" side="right" :pressed="false" /></span>
          <PIcon v-else :name="tool.icon" />
        </button>
      </template>
    </PTooltip>
  </nav>
</template>

<style scoped>
.support-toolbar { display: grid; gap: var(--p-space-2); width: 54px; max-height: var(--support-toolbar-height, none); overflow-y: auto; overscroll-behavior: contain; scrollbar-width: none; padding: var(--p-space-4); border: 1px solid var(--p-color-border-subtle); border-radius: var(--p-radius-surface); background: var(--p-color-surface); box-shadow: var(--p-color-shadow-popover); }
.support-toolbar-button { position: relative; display: grid; place-items: center; width: var(--p-size-touch-target); height: var(--p-size-touch-target); padding: 0; border: 0; border-radius: var(--p-radius-control); color: var(--p-color-text-secondary); background: transparent; cursor: pointer; transition: color var(--p-motion-feedback), background-color var(--p-motion-feedback); }
.support-toolbar-button:hover, .support-toolbar-button[aria-expanded='true']:not(.support-toolbar-toggle) { color: var(--p-color-text); background: var(--p-color-hover); }
.support-toolbar-button:focus-visible { outline: 2px solid var(--p-color-input-focus); outline-offset: -2px; }
.support-toolbar-avatar { display: grid; place-items: center; width: 44px; height: 44px; pointer-events: none; }
.support-toolbar-avatar :deep(.mascot) { transform: scale(.8); }
.support-toolbar-yolk:hover :deep(.mascot-pat), .support-toolbar-yolk:focus-visible :deep(.mascot-pat) { transform: translateY(-2px); }
.support-toolbar-yolk:active :deep(.mascot-pat) { transform: scale(.94, .9); }
.support-toolbar-toggle::before { content: ''; position: absolute; inset-block-start: -1px; inset-inline: 8px; height: 1px; background: var(--p-color-border-subtle); }
@media (prefers-reduced-motion: reduce) { .support-toolbar-button { transition: none; } .support-toolbar-yolk:is(:hover, :focus-visible, :active) :deep(.mascot-pat) { transform: none; } }
</style>
