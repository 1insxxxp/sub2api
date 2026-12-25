<script setup lang="ts">
import { computed, nextTick, onMounted, ref } from 'vue'
import { useMediaQuery } from '@vueuse/core'
import { useI18n } from 'vue-i18n'
import { VueDraggable } from 'vue-draggable-plus'
import { PButton, PIcon, PIconButton } from '@/components/passion'

interface SidebarOption {
  path: string
  label: string
  visible: boolean
  fixed: boolean
}

const props = defineProps<{ items: SidebarOption[]; compact: boolean }>()
const emit = defineEmits<{
  close: []
  reset: []
  reorder: [paths: string[]]
  visibility: [path: string, visible: boolean]
}>()
const { t } = useI18n()
const reducedMotion = useMediaQuery('(prefers-reduced-motion: reduce)')
const panel = ref<HTMLElement>()
const moving = ref('')
const paths = computed(() => props.items.map(item => item.path))

onMounted(() => panel.value?.focus({ preventScroll: true }))

function move(from: number, to: number) {
  if (to < 0 || to >= paths.value.length || from === to) return
  const order = [...paths.value]
  order.splice(to, 0, ...order.splice(from, 1))
  emit('reorder', order)
  void nextTick(() => {
    const handle = panel.value?.querySelectorAll<HTMLElement>('.item-grip')[to]
    handle?.focus({ preventScroll: true })
    handle?.scrollIntoView({ block: 'nearest' })
  })
}

function reset() {
  moving.value = ''
  emit('reset')
  panel.value?.querySelector('.item-list')?.scrollTo({ top: 0 })
}
</script>

<template>
  <section id="sidebar-items-dialog" ref="panel" class="sidebar-items-panel" data-test="sidebar-navigation-settings"
    role="dialog" aria-labelledby="sidebar-items-title" tabindex="-1"
    @keydown.esc.stop.prevent="emit('close')" @keydown.left.stop.prevent="emit('close')"
    @keydown.tab.shift.self.prevent="emit('close')">
    <header>
      <PIconButton v-if="compact" icon="chevronLeft" size="compact" :label="t('common.back')" @click="emit('close')" />
      <h2 id="sidebar-items-title">{{ t('nav.sidebarSettings') }}</h2>
      <PButton variant="ghost" size="compact" @click="reset">{{ t('nav.sidebarSettingsReset') }}</PButton>
      <PIconButton v-if="!compact" icon="x" size="compact" :label="t('common.close')" @click="emit('close')" />
    </header>
    <VueDraggable tag="ol" class="item-list" :model-value="paths" :animation="reducedMotion ? 0 : 140"
      handle=".item-grip" ghost-class="item-placeholder" :fallback-tolerance="4" :force-fallback="true"
      @start="moving = ''" @update:model-value="emit('reorder', $event)">
      <li v-for="(item, index) in items" :key="item.path" :data-path="item.path" :data-hidden="!item.visible">
        <PIconButton class="item-grip" icon="arrowsUpDown" size="compact" :label="t('nav.sidebarReorder', { name: item.label })"
          :aria-pressed="moving === item.path" aria-keyshortcuts="ArrowUp ArrowDown Home End"
          @click="moving = moving === item.path ? '' : item.path"
          @keydown.up.prevent="move(index, index - 1)" @keydown.down.prevent="move(index, index + 1)"
          @keydown.home.prevent="move(index, 0)" @keydown.end.prevent="move(index, items.length - 1)" />
        <span class="item-label">{{ item.label }}</span>
        <template v-if="moving === item.path">
          <PIconButton icon="arrowUp" size="compact" :label="t('nav.sidebarMoveUp', { name: item.label })"
            :disabled="index === 0" @click="move(index, index - 1)" />
          <PIconButton icon="arrowDown" size="compact" :label="t('nav.sidebarMoveDown', { name: item.label })"
            :disabled="index === items.length - 1" @click="move(index, index + 1)" />
        </template>
        <span v-else-if="item.fixed" class="item-required">
          {{ t('nav.sidebarSettingsRequired') }}<PIcon name="lock" size="small" />
        </span>
        <PIconButton v-else class="item-visibility" :icon="item.visible ? 'eye' : 'eyeOff'" size="compact"
          :label="t('nav.sidebarVisible', { name: item.label })" :aria-pressed="item.visible"
          @click="emit('visibility', item.path, !item.visible)" />
      </li>
    </VueDraggable>
  </section>
</template>

<style scoped>
.sidebar-items-panel {
  position: absolute;
  z-index: 81;
  bottom: var(--account-bottom);
  left: calc(var(--account-left) + var(--account-width) + var(--p-space-8));
  width: 304px;
  max-height: min(640px, var(--account-height));
  display: flex;
  flex-direction: column;
  background: var(--p-color-surface-raised);
  border: 1px solid var(--p-color-border-subtle);
  border-radius: var(--p-radius-surface);
  box-shadow: var(--p-color-shadow-popover);
  color: var(--p-color-text);
  outline: none;
}
header, li, .item-required { display: flex; align-items: center; }
header { padding: var(--p-space-6) var(--p-space-6) var(--p-space-6) var(--p-space-16); border-bottom: 1px solid var(--p-color-border-subtle); }
header h2 { flex: 1; font: var(--p-type-body); font-weight: 600; }
header .p-button { color: var(--p-color-text-secondary); font: var(--p-type-caption); }
.item-list {
  list-style: none;
  margin: 0;
  padding: var(--p-space-6);
  overflow-y: auto;
  overscroll-behavior: contain;
  scrollbar-width: thin;
}
li { min-height: var(--p-size-control-default); border-radius: var(--p-radius-control); }
li:hover, li:focus-within, li.item-placeholder { background: var(--p-color-hover); }
li.item-placeholder { opacity: .45; }
li.sortable-fallback { background: var(--p-color-surface-raised); box-shadow: var(--p-color-shadow-popover); }
.item-label { flex: 1; padding-inline: var(--p-space-6); font: var(--p-type-label); overflow-wrap: anywhere; }
.item-grip.p-button { touch-action: none; cursor: grab; user-select: none; -webkit-touch-callout: none; }
.item-grip.p-button:active { cursor: grabbing; }
.item-grip, .item-visibility, .item-required, [data-hidden="true"] { color: var(--p-color-text-secondary); }
li .p-button:hover, .item-grip[aria-pressed="true"] { color: var(--p-color-text); background: var(--p-color-surface); }
.item-required { gap: var(--p-space-8); padding-right: calc((var(--p-target) - var(--p-size-icon-small)) / 2); font: var(--p-type-caption); }
@media (max-width: 639px) {
  .sidebar-items-panel { left: var(--account-left); width: var(--account-width); }
  header { padding: var(--p-space-4); }
}
@media (prefers-reduced-motion: no-preference) {
  .sidebar-items-panel { animation: sidebar-enter var(--p-motion-overlay-enter) var(--p-motion-easing); }
  @keyframes sidebar-enter { from { opacity: 0; transform: translateX(var(--p-motion-max-translate)); } }
}
</style>
