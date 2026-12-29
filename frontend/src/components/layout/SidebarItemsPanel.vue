<script setup lang="ts">
import { computed, nextTick, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { PIcon, PIconButton } from '@/components/passion'

type SidebarSectionKey = 'workspace' | 'models' | 'billing' | 'account'

interface SidebarOption {
  path: string
  label: string
  section: SidebarSectionKey
  visible: boolean
  fixed: boolean
}

const props = withDefaults(defineProps<{
  items: SidebarOption[]
  showToolbar?: boolean
}>(), {
  showToolbar: true,
})
const emit = defineEmits<{
  reset: []
  visibility: [path: string, visible: boolean]
}>()
const { t } = useI18n()
const panel = ref<HTMLElement>()
const sectionOrder: SidebarSectionKey[] = ['workspace', 'models', 'billing', 'account']

const sections = computed(() => sectionOrder.map(key => ({
  key,
  label: t(`nav.sidebarGroups.${key}`),
  items: props.items.filter(item => item.section === key),
})).filter(section => section.items.length > 0))

function reset() {
  emit('reset')
  void nextTick(() => panel.value?.querySelector('.item-list')?.scrollTo({ top: 0 }))
}
</script>

<template>
  <div ref="panel" class="sidebar-items-panel-content" data-test="sidebar-navigation-settings">
    <div v-if="props.showToolbar" class="sidebar-items-toolbar">
      <span>{{ t('nav.sidebarSettings') }}</span>
      <button type="button" class="sidebar-items-reset" @click="reset">{{ t('nav.sidebarSettingsReset') }}</button>
    </div>
    <div class="item-list">
      <section v-for="section in sections" :key="section.key" class="item-section">
        <h3>{{ section.label }}</h3>
        <ul>
          <li v-for="item in section.items" :key="item.path" :data-path="item.path" :data-hidden="!item.visible">
            <span class="item-label">{{ item.label }}</span>
            <span v-if="item.fixed" class="item-required">
              {{ t('nav.sidebarSettingsRequired') }}<PIcon name="lock" size="small" />
            </span>
            <PIconButton v-else class="item-visibility" :icon="item.visible ? 'eye' : 'eyeOff'" size="compact"
              :label="t(item.visible ? 'nav.sidebarHide' : 'nav.sidebarVisible', { name: item.label })" :aria-pressed="item.visible"
              @click="emit('visibility', item.path, !item.visible)" />
          </li>
        </ul>
      </section>
    </div>
  </div>
</template>

<style scoped>
.sidebar-items-panel-content { min-width: 0; }
.sidebar-items-toolbar { display: flex; align-items: center; justify-content: space-between; gap: var(--p-space-8); padding-block-end: var(--p-space-12); color: var(--p-color-text-secondary); font: var(--p-type-caption); }
.sidebar-items-reset { min-height: var(--p-target); padding-inline: var(--p-space-8); border: 1px solid var(--p-color-border-subtle); border-radius: var(--p-radius-control); background: var(--p-color-surface-muted); color: var(--p-color-text-secondary); font: var(--p-type-caption); }
.sidebar-items-reset:hover { background: var(--p-color-hover); color: var(--p-color-text); }
.item-list { overflow-y: auto; overscroll-behavior: contain; }
.item-section + .item-section { margin-top: var(--p-space-8); padding-top: var(--p-space-8); border-top: 1px solid var(--p-color-border-subtle); }
.item-section h3 { padding: var(--p-space-4) var(--p-space-6); color: var(--p-color-text-secondary); font: var(--p-type-caption); font-weight: 600; }
.item-section ul { list-style: none; margin: 0; padding: 0; }
li { display: flex; align-items: center; min-height: var(--p-size-control-default); border-radius: var(--p-radius-control); }
li:hover, li:focus-within { background: var(--p-color-hover); }
.item-label { flex: 1; min-width: 0; padding-inline: var(--p-space-6); font: var(--p-type-label); overflow-wrap: anywhere; }
.item-visibility, .item-required, [data-hidden="true"] { color: var(--p-color-text-secondary); }
li .p-icon-button:hover { color: var(--p-color-text); background: var(--p-color-surface); }
.item-required { display: inline-flex; align-items: center; gap: var(--p-space-8); padding-right: calc((var(--p-target) - var(--p-size-icon-small)) / 2); font: var(--p-type-caption); }
@media (prefers-reduced-motion: reduce) { .sidebar-items-reset { transition: none; } }
</style>
