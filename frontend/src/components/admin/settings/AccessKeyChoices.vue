<script setup lang="ts" generic="T extends string | number">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { PCheckbox, PSearchInput } from '@/components/passion'

const props = defineProps<{
  label: string
  options: readonly { value: T; label: string; description?: string }[]
  disabled?: boolean
  searchable?: boolean
}>()
const selected = defineModel<T[]>({ required: true })
const { t } = useI18n()
const query = ref('')
const canSearch = computed(() => props.searchable && props.options.length > 8)
const visible = computed(() => {
  const text = query.value.trim().toLowerCase()
  return !canSearch.value || !text ? props.options : props.options.filter(option =>
    `${option.label} ${option.value}`.toLowerCase().includes(text))
})

function toggle(value: T, checked: boolean) {
  if (props.disabled || selected.value.includes(value) === checked) return
  // Account and group operations share an array. Never reconstruct it from the visible subset.
  selected.value = checked ? [...selected.value, value] : selected.value.filter(id => id !== value)
}
</script>

<template>
  <fieldset class="key-choices" :disabled="disabled">
    <legend>{{ label }}</legend>
    <slot />
    <PSearchInput v-if="canSearch" v-model="query" :label="`${t('common.search')} · ${label}`"
      :placeholder="t('common.search')" :clear-label="t('common.clear')" :disabled="disabled" size="compact" />
    <div class="p-choice-grid" :class="{ 'key-choices-scroll': canSearch }">
      <PCheckbox v-for="option in visible" :key="option.value" :value="option.value" :label="option.label"
        :disabled="disabled" :model-value="selected.includes(option.value)" @update:model-value="toggle(option.value, $event)">
        <template v-if="option.description" #description><code>{{ option.description }}</code></template>
      </PCheckbox>
      <p v-if="!visible.length" class="p-help">{{ t('common.noData') }}</p>
    </div>
  </fieldset>
</template>

<style scoped>
.key-choices { min-inline-size: 0; }
.key-choices legend { padding: 0; margin-bottom: var(--p-space-6); font: var(--p-type-label); }
.key-choices .p-query { margin-block-end: var(--p-space-8); }
.key-choices-scroll { overflow-y: auto; max-height: 200px; overscroll-behavior: contain; scrollbar-width: thin; }
.key-choices code { font-family: var(--p-font-mono); }
</style>
