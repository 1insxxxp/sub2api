<script setup lang="ts">
import { inject, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { PIcon } from '@/components/passion'
import { workspaceSectionsKey } from '@/composables/useWorkspaceSections'

defineProps<{ available: boolean }>()
const { title, target } = inject(workspaceSectionsKey)!
const { t } = useI18n()
const open = ref(true)
</script>

<template>
  <button v-if="available" class="section-menu-toggle" data-test="section-menu-toggle" type="button"
    :aria-label="open ? `${t('common.back')} · ${title}` : title" :aria-expanded="open" @click="open = !open">
    <PIcon :name="open ? 'chevronLeft' : 'chevronRight'" size="small" />
    <span>{{ title }}</span>
  </button>
  <div v-if="available && open" ref="target" class="section-menu-host" />
</template>

<style scoped>
.section-menu-toggle {
  display: grid;
  flex: none;
  grid-template-columns: var(--p-space-16) minmax(0, 1fr) var(--p-space-16);
  align-items: center;
  min-height: max(var(--p-target), var(--p-size-control-default));
  margin: var(--p-space-8);
  padding-inline: var(--p-space-12);
  color: var(--workspace-nav-text, var(--p-color-text-secondary));
  border-radius: var(--p-radius-control);
  font: var(--workspace-nav-font, var(--p-type-body));
  text-align: center;
}
.section-menu-toggle:hover, .section-menu-host :deep(:is(a, .p-tab:enabled):hover:not([aria-current], [aria-selected=true])) {
  background: var(--workspace-nav-hover, var(--p-color-hover));
  color: var(--workspace-nav-selected-text, var(--p-color-text));
}
.section-menu-toggle:focus-visible, .section-menu-host :deep(:focus-visible) {
  outline: 2px solid var(--p-color-text-secondary);
  outline-offset: -2px;
}
.section-menu-host {
  display: flex;
  flex: 1;
  flex-direction: column;
  min-height: 0;
  padding: 0 var(--p-space-8) var(--p-space-12);
}
.section-menu-host :deep(:is(.p-tab-list, nav)) {
  display: flex;
  flex-direction: column;
  min-height: 0;
  gap: 1px;
  overflow: hidden auto;
  overscroll-behavior: contain;
  scrollbar-width: thin;
}
.section-menu-host :deep(:is(.p-tab, a)) {
  display: flex;
  flex: none;
  align-items: center;
  min-height: max(var(--p-target), var(--p-size-control-default));
  padding: var(--p-space-6) var(--p-space-12);
  border: 0;
  border-radius: var(--p-radius-control);
  font: var(--workspace-nav-font, var(--p-type-body));
  color: var(--workspace-nav-text, var(--p-color-text-secondary));
  text-align: start;
}
.section-menu-host :deep(:is(a[aria-current], .p-tab[aria-selected=true])),
.section-menu-host :deep(:is(a[aria-current], .p-tab[aria-selected=true]):hover) {
  background: var(--workspace-nav-selected);
  color: var(--workspace-nav-selected-text);
}
@media (prefers-reduced-motion: no-preference) {
  .section-menu-toggle { transition: color var(--p-motion-control), background-color var(--p-motion-control); }
}
</style>
