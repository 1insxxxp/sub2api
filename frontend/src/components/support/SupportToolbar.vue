<script setup lang="ts">
import { computed, nextTick, onBeforeUpdate, onUpdated, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { PIcon, PTooltip, type IconName } from '@/components/passion'
import { onlineSupportEnabled } from './onlineSupport'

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
const focusedKey = ref(onlineSupportEnabled ? 'support' : 'trial')
const tools = computed(() => {
  const items: Array<{ key: Tool | 'toggle'; label: string; icon: IconName; test: string }> = []
  if (!props.collapsed && onlineSupportEnabled) items.push(
    { key: 'support', label: t('onsiteSupport.title'), icon: 'chat', test: 'support-launcher' },
  )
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
    ?? toolbar.value?.querySelector<HTMLButtonElement>('[data-tool="trial"]')
    ?? toolbar.value?.querySelector<HTMLButtonElement>('[data-tool="toggle"]')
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
onUpdated(() => { if (restoreFocus) { restoreFocus = false; focusTool('toggle') } })
watch(tools, items => {
  if (!items.some(tool => tool.key === focusedKey.value)) focusedKey.value = items[0]?.key ?? 'toggle'
}, { immediate: true })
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
  <nav ref="toolbar" class="support-toolbar" :data-collapsed="collapsed" role="toolbar" :aria-label="t('onsiteSupport.toolbar')" aria-orientation="vertical">
    <PTooltip v-for="(tool, index) in tools" :key="tool.key" :content="tool.label" placement="left">
      <template #trigger>
        <button :data-test="tool.test" :data-tool="tool.key" type="button" class="support-toolbar-button"
          :class="{ 'support-toolbar-toggle': tool.key === 'toggle' }"
          :aria-label="tool.label" :aria-expanded="tool.key === 'toggle' ? !collapsed : tool.key === 'support' || tool.key === 'trial' ? activeTool === tool.key : undefined"
          :aria-controls="(tool.key === 'support' || tool.key === 'trial') && activeTool === tool.key ? controls : undefined"
          :aria-haspopup="tool.key === 'support' || tool.key === 'trial' ? 'dialog' : undefined"
          :tabindex="focusedKey === tool.key ? 0 : -1" @click="activate(tool.key, $event)" @keydown="onKey($event, index)" @focus="focusedKey = tool.key">
          <PIcon :name="tool.icon" />
        </button>
      </template>
    </PTooltip>
  </nav>
</template>

<style scoped>
.support-toolbar { --support-tool-size: 44px; display: grid; gap: var(--p-space-2); width: 46px; max-height: var(--support-toolbar-height, none); overflow-y: auto; overscroll-behavior: contain; scrollbar-width: none; padding: 0; border: 1px solid var(--p-color-border-subtle); border-radius: var(--p-radius-surface); background: var(--p-color-surface); box-shadow: var(--p-color-shadow-popover); }
.support-toolbar-button { position: relative; display: grid; place-items: center; width: var(--support-tool-size); height: var(--support-tool-size); padding: 0; border: 0; border-radius: var(--p-radius-control); color: var(--p-color-text-secondary); background: transparent; cursor: pointer; transition: color var(--p-motion-feedback), background-color var(--p-motion-feedback); }
.support-toolbar-button:hover, .support-toolbar-button[aria-expanded='true']:not(.support-toolbar-toggle) { color: var(--p-color-text); background: var(--p-color-hover); }
.support-toolbar-button:focus-visible { outline: 2px solid var(--p-color-input-focus); outline-offset: -2px; }
.support-toolbar[data-collapsed='true'] { border-inline-end: 0; border-start-end-radius: 0; border-end-end-radius: 0; }
.support-toolbar[data-collapsed='true'] .support-toolbar-toggle { justify-content: start; padding-inline-start: 8px; }
.support-toolbar-toggle::before { content: ''; position: absolute; inset-block-start: -1px; inset-inline: 8px; height: 1px; background: var(--p-color-border-subtle); }
@media (prefers-reduced-motion: reduce) { .support-toolbar-button { transition: none; } }
</style>
