<script setup lang="ts">
import { useId } from 'vue'
import PButton from '../controls/PButton.vue'
import PIcon from '../controls/PIcon.vue'

defineProps<{ activeFilters?: number; filterLabel?: string }>()
const expanded = defineModel<boolean>('filtersOpen', { default: false })
const id = useId()
</script>

<template>
  <div class="p-toolbar">
    <div class="p-controls">
      <div v-if="$slots.search" class="p-search"><slot name="search" /></div>
      <PButton v-if="$slots.filters" :aria-label="filterLabel" :title="filterLabel" :aria-controls="id" :aria-expanded="expanded" @click="expanded = !expanded">
        <template #leading><PIcon name="filter" size="small" /></template>
        {{ filterLabel }}<span v-if="activeFilters">{{ activeFilters }}</span>
      </PButton>
      <div v-if="$slots.actions" class="p-actions"><slot name="actions" /></div>
    </div>
    <div v-if="$slots.filters" v-show="expanded" :id="id" class="p-filters"><slot name="filters" /></div>
    <slot name="secondary" />
  </div>
</template>
