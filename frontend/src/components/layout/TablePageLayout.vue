<template>
  <div class="table-page-layout admin-workspace" :class="{ 'mobile-mode': isMobile, 'admin-operations operations-list': passion }">
    <div v-if="$slots.header" class="layout-section-fixed layout-section-page-header">
      <slot name="header" />
    </div>

    <div v-if="$slots.actions" class="layout-section-fixed admin-toolbar-surface">
      <slot name="actions" />
    </div>

    <div v-if="$slots.filters" class="layout-section-fixed admin-toolbar-surface">
      <slot name="filters" />
    </div>

    <div class="layout-section-scrollable">
      <div class="table-scroll-container admin-table-stage" :class="{ card: !passion }">
        <slot name="table" />
      </div>
    </div>

    <div v-if="$slots.pagination" class="layout-section-fixed admin-pagination-surface">
      <slot name="pagination" />
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, onUnmounted } from 'vue'

defineProps<{ passion?: boolean }>()
const isMobile = ref(false)

const checkMobile = () => {
  isMobile.value = window.innerWidth < 1024
}

onMounted(() => {
  checkMobile()
  window.addEventListener('resize', checkMobile)
})

onUnmounted(() => {
  window.removeEventListener('resize', checkMobile)
})
</script>

<style scoped>
.table-page-layout {
  display: flex;
  flex-direction: column;
  gap: var(--p-space-16);
  min-width: 0;
  height: calc(100vh - var(--p-size-header, 4rem) - var(--app-content-padding-total-y, 4rem));
  height: calc(100dvh - var(--p-size-header, 4rem) - var(--app-content-padding-total-y, 4rem));
}

.layout-section-fixed {
  flex-shrink: 0;
}

.layout-section-page-header :deep(.p-page-header) {
  margin: 0;
}

.layout-section-scrollable {
  display: flex;
  min-height: 0;
  flex: 1;
  flex-direction: column;
}

.table-scroll-container {
  display: flex;
  height: 100%;
  min-width: 0;
  flex-direction: column;
  overflow: hidden;
  border: 1px solid var(--p-color-border-subtle);
  border-radius: var(--p-radius-surface);
  background: var(--p-color-surface);
  box-shadow: none;
}

@media (min-width: 1024px) {
  /* Accounts and proxies wrap the table for swipe selection. Keep scrolling on .table-wrapper. */
  .table-scroll-container > :deep(* > .p-data-table),
  .table-scroll-container > :deep(.p-data-table) {
    display: flex;
    flex: 1;
    flex-direction: column;
    min-height: 0;
    min-width: 0;
  }
}

.table-scroll-container :deep(.table-wrapper) {
  flex: 1;
  overflow-x: auto;
  overflow-y: auto;
  scrollbar-gutter: stable;
}

.table-scroll-container :deep(table) {
  width: 100%;
  min-width: max-content;
  display: table;
}

.table-scroll-container :deep(thead) {
  position: sticky;
  top: 0;
  z-index: 10;
  background: var(--p-color-surface-muted);
}

.table-scroll-container :deep(th) {
  height: var(--p-size-table-header);
  padding: 0 var(--p-space-16);
  border-bottom: 1px solid var(--p-color-border-subtle);
  color: var(--p-color-text-secondary);
  font: var(--p-type-label);
  font-weight: 600;
  text-align: left;
  white-space: nowrap;
}

.table-scroll-container :deep(td) {
  height: var(--p-size-table-row-default);
  padding: 0 var(--p-space-16);
  border-bottom: 1px solid var(--p-color-border-subtle);
  color: var(--p-color-text);
  font: var(--p-type-body);
}

.table-scroll-container :deep(tbody tr) {
  transition: background-color var(--p-motion-feedback);
}

.table-scroll-container :deep(tbody tr:hover) {
  background: var(--p-color-hover);
}

.table-page-layout.mobile-mode .table-scroll-container {
  height: auto;
  overflow: visible;
  border: 0;
  border-radius: 0;
  background: transparent;
  box-shadow: none;
}

.table-page-layout.mobile-mode .layout-section-scrollable {
  min-height: fit-content;
  flex: none;
}

.table-page-layout.mobile-mode .table-scroll-container :deep(table) {
  flex: none;
  display: table;
  min-width: 100%;
}

@media (max-width: 1023px) {
  .table-page-layout {
    height: auto;
    min-height: 0;
  }
}
</style>
