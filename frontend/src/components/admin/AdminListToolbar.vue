<script setup lang="ts">
import { computed, getCurrentInstance, nextTick, ref, watch } from 'vue'
import { useMediaQuery } from '@vueuse/core'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'

const props = withDefaults(defineProps<{ activeFilters?: number; filterId?: string; inlineFilters?: boolean; filterStateKey?: string }>(), { activeFilters: 0 })
const { t } = useI18n()
const mobile = useMediaQuery('(max-width: 1023px)')
function readFilterState(): boolean {
  if (!props.filterStateKey) return false
  try {
    return localStorage.getItem(props.filterStateKey) === 'true'
  } catch {
    return false
  }
}
const open = ref(readFilterState())
watch(open, (value) => {
  if (!props.filterStateKey) return
  try {
    localStorage.setItem(props.filterStateKey, String(value))
  } catch {
    // Keep the filter usable when browser storage is unavailable.
  }
})
const toggle = ref<HTMLButtonElement>()
const instanceId = getCurrentInstance()?.uid
const panelId = computed(() => props.filterId || `admin-list-filters-${instanceId}`)
const filtersVisible = computed(() => !mobile.value || open.value)

async function closeFilters(event: KeyboardEvent) {
  if (!mobile.value || !open.value || event.defaultPrevented) return
  event.preventDefault()
  open.value = false
  await nextTick()
  toggle.value?.focus()
}
</script>

<template>
  <div class="admin-list-toolbar" :class="{ 'admin-list-toolbar-inline': inlineFilters }">
    <div class="admin-list-toolbar-main">
      <div v-if="$slots.search" class="admin-list-search"><slot name="search" /></div>
      <div class="admin-list-actions">
        <button
          v-if="$slots.filters"
          ref="toggle"
          type="button"
          class="admin-list-filter-toggle"
          :class="{ 'is-active': activeFilters > 0 || open }"
          :aria-label="t('common.filter')"
          :aria-expanded="filtersVisible"
          :aria-controls="panelId"
          :title="t('common.filter')"
          data-test="admin-filter-toggle"
          @click="open = !open"
        >
          <Icon name="filter" size="sm" />
          <span>{{ t('common.filter') }}</span>
          <span v-if="activeFilters" class="admin-list-filter-count">{{ activeFilters }}</span>
        </button>
        <slot name="actions" />
      </div>
    </div>
    <div
      v-if="$slots.filters"
      v-show="filtersVisible"
      :id="panelId"
      class="admin-list-filters"
      role="group"
      :aria-label="t('common.filter')"
      data-test="admin-filter-panel"
      @keydown.esc="closeFilters"
    ><slot name="filters" /></div>
    <div v-if="$slots.secondary" class="admin-list-secondary"><slot name="secondary" /></div>
  </div>
</template>

<style scoped>
.admin-list-toolbar { display: flex; min-width: 0; flex-direction: column; gap: var(--p-space-12); }
.admin-list-toolbar-main { display: flex; min-width: 0; align-items: center; gap: var(--p-space-16); }
.admin-list-search { min-width: 0; flex: 1 1 16rem; max-width: 26rem; }
.admin-list-search :deep(.input) { width: 100%; }
.admin-list-actions { display: flex; flex: 1 0 auto; flex-wrap: wrap; align-items: center; justify-content: flex-end; gap: var(--p-space-8); }
.admin-list-filters { display: flex; flex-wrap: wrap; gap: var(--p-space-8); align-items: center; padding-top: var(--p-space-12); border-top: 1px solid var(--workspace-divider); }
.admin-list-secondary { min-width: 0; }
.admin-list-filter-toggle { display: none; align-items: center; justify-content: center; gap: var(--p-space-6); min-height: var(--p-size-control-default); padding: 0 var(--p-space-12); border: 1px solid var(--workspace-rule); border-radius: var(--p-radius-control); color: var(--workspace-muted); background: var(--workspace-control); font: var(--p-type-label); font-weight: 500; transition: color var(--p-motion-feedback), border-color var(--p-motion-feedback), background-color var(--p-motion-feedback); }
.admin-list-filter-toggle.is-active { color: var(--p-color-text); border-color: var(--p-color-border-control); background: var(--p-color-active); }
.admin-list-filter-toggle:focus-visible { outline: 2px solid rgb(var(--brand-rgb) / 50%); outline-offset: 2px; }
.admin-list-filter-count { display: inline-flex; min-width: 1.125rem; height: 1.125rem; align-items: center; justify-content: center; border-radius: 4px; background: var(--p-color-active); color: var(--p-color-text); font-size: 0.6875rem; font-variant-numeric: tabular-nums; }
@media (min-width: 1024px) {
  .admin-list-toolbar-inline { display: flex; flex-direction: row; flex-wrap: wrap; align-items: center; gap: 0.625rem; }
  .admin-list-toolbar-inline .admin-list-toolbar-main { display: contents; }
  .admin-list-toolbar-inline .admin-list-search { order: 0; }
  .admin-list-toolbar-inline .admin-list-filters { order: 1; padding-top: 0; border-top: 0; }
  .admin-list-toolbar-inline .admin-list-actions { order: 2; margin-left: auto; }
  .admin-list-toolbar-inline .admin-list-secondary { order: 3; flex-basis: 100%; }
}
@media (max-width: 1023px) {
  .admin-list-toolbar-main { flex-wrap: wrap; gap: 0.625rem; }
  .admin-list-filter-toggle { display: inline-flex; min-height: var(--p-size-touch-target); }
  .admin-list-search { max-width: none; }
  .admin-list-actions { flex: 0 1 auto; }
  .admin-list-filters { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); align-items: start; }
  .admin-list-filters :deep(.select-container) { width: 100%; min-width: 0; }
}
@media (max-width: 639px) {
  .admin-list-search { flex-basis: 100%; }
  .admin-list-actions { flex: 1 1 100%; gap: 0.375rem; }
  .admin-list-filter-toggle { flex: none; margin-right: auto; width: var(--p-size-touch-target); min-width: var(--p-size-touch-target); min-height: var(--p-size-touch-target); padding-inline: var(--p-space-8); }
  .admin-list-filter-toggle > span:first-of-type { display: none; }
}
@media (prefers-reduced-motion: reduce) {
  .admin-list-filter-toggle { transition: none; }
}
</style>
