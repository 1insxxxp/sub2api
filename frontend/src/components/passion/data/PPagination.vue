<script setup lang="ts">
import { computed } from 'vue'
import PButton from '../controls/PButton.vue'
import PIconButton from '../controls/PIconButton.vue'
import PSelect from '../controls/PSelect.vue'

const props = defineProps<{
  page: number
  pageSize: number
  total: number | null
  totalIsLowerBound?: boolean
  pageSizeOptions?: number[]
  loading?: boolean
  hasNext?: boolean
  label: string
  previousLabel: string
  nextLabel: string
  sizeLabel?: string
  mobileSummary?: string
  pageLabel?: (page: number) => string
}>()
const emit = defineEmits<{ 'update:page': [page: number]; 'update:pageSize': [size: number] }>()

function positive(value: number) { return Number.isSafeInteger(value) && value > 0 }
const last = computed(() => props.total === null ? null : positive(props.pageSize) && positive(props.total)
  ? Math.ceil(props.total / props.pageSize) : 0)
const valid = computed(() => positive(props.page) && positive(props.pageSize) &&
  (last.value === null || props.page <= last.value))
const canBack = computed(() => positive(props.page) && positive(props.pageSize) && props.page > 1 && last.value !== 0)
const canAdvance = computed(() => valid.value && (last.value === null ? props.hasNext === true : props.page < last.value))
const range = computed(() => {
  if (props.total === null) return ''
  const total = (props.totalIsLowerBound ? '≥' : '') + Math.max(0, props.total)
  if (!valid.value) return total
  const first = (props.page - 1) * props.pageSize + 1
  return first + '–' + Math.min(props.total, props.page * props.pageSize) + ' / ' + total
})
const sizes = computed(() => {
  if (!props.pageSizeOptions?.length) return []
  return [...new Set([...props.pageSizeOptions, props.pageSize].filter(positive))]
    .sort((a, b) => a - b).map(value => ({ value, label: String(value) }))
})
const pages = computed(() => {
  const count = last.value
  if (!count || !valid.value) return []
  if (count <= 7) return Array.from({ length: count }, (_, i) => i + 1)
  const start = Math.max(2, Math.min(props.page - 1, count - 3))
  return [1, start > 2 ? -1 : 0, start, start + 1, start + 2, start + 3 < count ? -2 : 0, count].filter(Boolean)
})
function move(page: number) {
  if (props.loading || !positive(page) || page === props.page) return
  if (page < props.page && !canBack.value) return
  if (page > props.page && !canAdvance.value) return
  if (last.value !== null && page > last.value) return
  emit('update:page', page)
}
function resize(size: number | null) {
  if (props.loading || size === null || size === props.pageSize || !sizes.value.some(option => option.value === size)) return
  emit('update:pageSize', size)
}
</script>

<template>
  <nav class="p-pagination" :aria-label="label" :aria-busy="loading">
    <div class="p-pager-row" :class="{ 'p-pager-compact': mobileSummary && last !== null }">
      <span v-if="range" class="p-pager-range" role="status">
        <span class="p-pager-full-range">{{ range }}</span>
        <span v-if="mobileSummary" class="p-pager-summary" aria-hidden="true">{{ mobileSummary }}</span>
      </span>
      <div v-if="sizes.length" class="p-pager-size">
        <PSelect :label="sizeLabel || label" :model-value="pageSize" :options="sizes" :disabled="loading" @update:model-value="resize">
          <template v-if="mobileSummary && sizeLabel" #selected>
            <span><span class="p-pager-prefix">{{ sizeLabel }}</span>{{ pageSize }}</span>
          </template>
        </PSelect>
      </div>
      <div class="p-pager-steps">
        <PIconButton icon="chevronLeft" :label="previousLabel" :disabled="loading || !canBack" @click="move(last === null ? page - 1 : Math.min(page - 1, last))" />
        <template v-if="pages.length">
          <span v-if="mobileSummary" class="p-pager-readout" aria-current="page">{{ page }} / {{ last }}</span>
          <template v-for="n in pages" :key="n">
            <span v-if="n < 0" aria-hidden="true" class="p-pager-gap">…</span>
            <PButton v-else variant="ghost" :data-page="n" :aria-label="pageLabel?.(n) || String(n)" :disabled="loading"
              :aria-current="n === page ? 'page' : undefined" @click="move(n)">
              {{ n }}<span v-if="n === page" class="p-pager-last"> / {{ last }}</span>
            </PButton>
          </template>
        </template>
        <span v-else-if="last === null && valid" aria-current="page">{{ page }}</span>
        <span v-else>{{ last === 0 ? '0' : '–' }}</span>
        <PIconButton icon="chevronRight" :label="nextLabel" :disabled="loading || !canAdvance" @click="move(page + 1)" />
      </div>
    </div>
  </nav>
</template>

<style scoped>
.p-pagination { container-type: inline-size; width: 100%; min-width: 0; color: var(--p-color-text-secondary); font: var(--p-type-label); font-variant-numeric: tabular-nums; }
.p-pager-row, .p-pager-steps { display: flex; align-items: center; flex-wrap: wrap; gap: var(--p-space-8); }
.p-pager-row { min-height: var(--p-size-touch-target); }
.p-pager-range { overflow-wrap: anywhere; margin-inline-end: auto; }
.p-pager-size { width: 5rem; }
.p-pager-steps { gap: var(--p-space-4); }
.p-pager-row > :first-child:not(.p-pager-range) { margin-inline-start: auto; }
.p-pager-steps .p-button { min-width: var(--p-size-control-default); padding-inline: var(--p-space-8); }
.p-pager-steps [aria-current] { color: var(--p-color-text); background: var(--p-color-active); font-weight: 600; }
.p-pager-last, .p-pager-summary, .p-pager-prefix, .p-pager-readout { display: none; }
@container (max-width: 720px) {
  .p-pager-steps [data-page]:not([aria-current]), .p-pager-gap { display: none; }
  .p-pager-last { display: inline; }
  .p-pager-steps .p-button { min-width: var(--p-size-touch-target); min-height: var(--p-size-touch-target); }
}
@container (max-width: 380px) {
  .p-pager-size { order: 2; }
  .p-pager-steps { order: 3; margin-inline-start: auto; }
  .p-pager-range { flex-basis: 100%; }
}
@media (max-width: 767px) {
  .p-pager-compact { gap: 0 var(--p-space-8); }
  .p-pager-compact .p-pager-range { flex-basis: auto; font: var(--p-type-caption); }
  /* The complete range remains available to the live region on page changes. */
  .p-pager-compact .p-pager-full-range { position: absolute; width: 1px; height: 1px; overflow: hidden; clip-path: inset(50%); }
  .p-pager-compact .p-pager-summary, .p-pager-compact .p-pager-prefix { display: inline; }
  .p-pager-compact .p-pager-prefix { margin-inline-end: var(--p-space-4); }
  .p-pager-compact .p-pager-size { width: max-content; }
  .p-pager-compact .p-pager-size :deep(.p-select-trigger) {
    min-width: var(--p-size-touch-target);
    min-height: var(--p-size-touch-target);
    gap: var(--p-space-4);
    padding-inline: var(--p-space-4);
    font: var(--p-type-label);
    border-width: 0;
    background-color: transparent;
  }
  .p-pager-compact .p-pager-size :deep(.p-select-trigger:is(:hover, :active, [aria-expanded='true'])) { background-color: var(--p-color-hover); }
  .p-pager-compact .p-pager-size :deep(.p-select-trigger::before) { border-width: 0; }
  .p-pager-compact .p-pager-steps { gap: 0; margin-inline-start: 0; }
  .p-pager-compact .p-pager-steps :is([data-page], .p-pager-gap) { display: none; }
  .p-pager-compact .p-pager-steps .p-pager-readout {
    display: inline;
    background: transparent;
    font: var(--p-type-label);
    text-align: center;
    white-space: nowrap;
  }
  @container (max-width: 310px) {
    .p-pager-compact .p-pager-prefix { display: none; }
  }
}
</style>
