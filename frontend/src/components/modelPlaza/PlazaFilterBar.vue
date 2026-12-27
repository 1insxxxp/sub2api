<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useMediaQuery } from '@vueuse/core'
import { PButton, PFormField, PListToolbar, PSearchInput, PSelect, type Option } from '@/components/passion'
import { platformLabel } from '@/utils/platformColors'

type Selection = number | 'all'
const props = defineProps<{
  platforms: string[]
  groups: Array<{ id: number; name: string; platform: string; rate: number }>
  rates: number[]
  platform: string
  groupId: Selection
  rate: Selection
  search: string
}>()
defineEmits<{
  'update:platform': [value: string]
  'update:groupId': [value: Selection]
  'update:rate': [value: Selection]
  'update:search': [value: string]
  reset: []
}>()

const { t } = useI18n()
const expanded = ref(useMediaQuery('(min-width: 768px)').value)
const active = computed(() => [props.platform, props.groupId, props.rate].filter(v => v !== 'all').length)
const all = computed(() => ({ value: 'all' as const, label: t('modelPlaza.filters.all') }))

// Each facet ignores its own constraint so switching it never requires a reset.
const platformOptions = computed<Option<string>[]>(() => [all.value, ...props.platforms.map(value => ({
  value, label: platformLabel(value),
  disabled: !props.groups.some(g => g.platform === value && (props.groupId === 'all' || props.groupId === g.id)
    && (props.rate === 'all' || props.rate === g.rate))
}))])
const groupOptions = computed<Option<Selection>[]>(() => [all.value, ...props.groups.map(g => ({
  value: g.id, label: g.name,
  disabled: (props.platform !== 'all' && props.platform !== g.platform) || (props.rate !== 'all' && props.rate !== g.rate)
}))])
const rateOptions = computed<Option<Selection>[]>(() => [all.value, ...props.rates.map(value => ({
  value, label: `${value}x`,
  disabled: !props.groups.some(g => g.rate === value && (props.platform === 'all' || props.platform === g.platform)
    && (props.groupId === 'all' || props.groupId === g.id))
}))])
</script>

<template>
  <PListToolbar v-model:filters-open="expanded" class="plaza-toolbar" :active-filters="active" :filter-label="t('common.filter')">
    <template #search>
      <PSearchInput :model-value="search" :label="t('modelPlaza.filters.modelLabel')" :clear-label="t('common.clear')"
        :placeholder="t('modelPlaza.filters.searchPlaceholder')" @update:model-value="$emit('update:search', $event)" />
    </template>
    <template #filters>
      <PFormField v-slot="{ controlId }" :label="t('modelPlaza.filters.platformLabel')">
        <PSelect :id="controlId" :label="t('modelPlaza.filters.platformLabel')" :model-value="platform"
          :options="platformOptions" @update:model-value="$emit('update:platform', $event ?? 'all')" />
      </PFormField>
      <PFormField v-slot="{ controlId }" :label="t('modelPlaza.filters.groupLabel')">
        <PSelect :id="controlId" :label="t('modelPlaza.filters.groupLabel')" :model-value="groupId"
          :options="groupOptions" @update:model-value="$emit('update:groupId', $event ?? 'all')" />
      </PFormField>
      <PFormField v-slot="{ controlId }" :label="t('modelPlaza.filters.rateLabel')">
        <PSelect :id="controlId" :label="t('modelPlaza.filters.rateLabel')" :model-value="rate"
          :options="rateOptions" @update:model-value="$emit('update:rate', $event ?? 'all')" />
      </PFormField>
      <PButton :disabled="!active && !search" @click="$emit('reset')">{{ t('common.reset') }}</PButton>
    </template>
  </PListToolbar>
</template>

<style scoped>
.plaza-toolbar {
  padding: var(--p-space-12);
  border: 1px solid var(--p-color-border-subtle);
  border-radius: var(--p-radius-surface);
  background: var(--p-color-surface);
}
.plaza-toolbar :deep(.p-search) { min-width: 0; flex-basis: 0; }
.plaza-toolbar :deep(.p-filters) { grid-template-columns: minmax(0, 1fr) minmax(0, 2fr) minmax(0, 1fr) auto; }
.plaza-toolbar :deep(.p-select-trigger span) { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.plaza-toolbar :deep(.p-options span) { min-width: 0; overflow-wrap: anywhere; }
@media (max-width: 767px) {
  .plaza-toolbar { padding: var(--p-space-8); }
  .plaza-toolbar :deep(.p-filters) { grid-template-columns: repeat(2, minmax(0, 1fr)); }
}
</style>
