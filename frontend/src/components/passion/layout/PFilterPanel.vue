<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, useId } from 'vue'
import PIcon from '../controls/PIcon.vue'

defineProps<{ label: string; activeCount?: number; layout?: 'rail' | 'bar' }>()

const id = `p-filter-panel-${useId()}`
const expanded = ref(false)
const trigger = ref<HTMLButtonElement | null>(null)
const content = ref<HTMLDivElement | null>(null)
let desktopQuery: MediaQueryList | null = null

function setExpanded(value: boolean) {
  if (!value && content.value?.contains(document.activeElement)) trigger.value?.focus()
  expanded.value = value
}

function syncDefault(event?: MediaQueryListEvent) {
  setExpanded(event?.matches ?? desktopQuery?.matches ?? false)
}

onMounted(() => {
  desktopQuery = window.matchMedia('(min-width: 1024px)')
  syncDefault()
  desktopQuery.addEventListener('change', syncDefault)
})

onBeforeUnmount(() => desktopQuery?.removeEventListener('change', syncDefault))
</script>

<template>
  <section class="p-filter-panel" :data-layout="layout ?? 'rail'" :aria-label="label">
    <div class="p-filter-panel-header">
      <div v-if="$slots.leading" class="p-filter-panel-leading"><slot name="leading" /></div>
      <button
        v-if="$slots.default"
        ref="trigger"
        type="button"
        class="p-filter-panel-toggle"
        :aria-expanded="expanded"
        :aria-controls="id"
        @click="setExpanded(!expanded)"
      >
        <PIcon v-if="layout === 'bar'" name="filter" size="small" />
        <span>{{ label }}</span>
        <span v-if="activeCount" class="p-filter-panel-count">{{ activeCount }}</span>
        <PIcon name="chevronDown" size="small" :class="{ 'p-filter-panel-chevron-expanded': expanded }" />
      </button>
      <div v-if="$slots.actions" class="p-filter-panel-actions"><slot name="actions" /></div>
    </div>
    <div v-if="$slots.default" :id="id" ref="content" v-show="expanded" class="p-filter-panel-content">
      <slot />
    </div>
  </section>
</template>
