<script setup lang="ts" generic="T extends string | number">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import type { Option } from '@/components/passion'
import { PCombobox, PSelect } from '@/components/passion'

defineOptions({ inheritAttrs: false })

const props = withDefaults(defineProps<{
  options: readonly Option<T>[]
  label: string
  placeholder?: string
  searchable?: boolean | 'auto'
}>(), { searchable: 'auto' })
const value = defineModel<T | null>({ required: true })
const query = ref('')
const { t } = useI18n()
const isSearchable = computed(() => props.searchable === 'auto' ? props.options.length > 5 : props.searchable)
</script>

<template>
  <PCombobox
    v-if="isSearchable"
    v-model="value"
    v-model:query="query"
    v-bind="$attrs"
    :options="options"
    :label="label"
    :placeholder="placeholder ?? label"
    :search-placeholder="t('common.searchPlaceholder')"
    :empty-label="t('common.noOptionsFound')"
    :loading-label="t('common.loading')"
  >
    <template v-if="$slots.option" #option="slotProps">
      <slot name="option" v-bind="slotProps" />
    </template>
  </PCombobox>
  <PSelect
    v-else
    v-model="value"
    v-bind="$attrs"
    :options="options"
    :label="label"
    :placeholder="placeholder ?? label"
  >
    <template v-if="$slots.option" #option="slotProps">
      <slot name="option" v-bind="slotProps" />
    </template>
  </PSelect>
</template>
