<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import DataTable from '../../common/DataTable.vue'
import PEmptyState from '../feedback/PEmptyState.vue'
import { sortRows, toDataTableColumns, toMobileRecordLayout, type PDataTableColumn, type PDataTableKey, type PDataTableSort } from './table'

defineOptions({ inheritAttrs: false })

const props = withDefaults(defineProps<{
  rows: any[]
  columns: readonly PDataTableColumn[]
  rowKey: string | ((row: any) => PDataTableKey)
  caption: string
  loading?: boolean
  refreshing?: boolean
  selectedKeys?: PDataTableKey[]
  selectable?: boolean
  selectionScope?: 'page' | 'filtered' | 'all'
  sort?: PDataTableSort | null
  sortMode?: 'local' | 'remote'
  mobileLayout?: 'records' | 'scroll'
  mobileDetailsOpen?: boolean
  mobileLeading?: string
  mobileSubtitle?: string
  mobileSelection?: string
  desktopFrom?: 768 | 1024
  density?: 'compact' | 'default'
  resizableColumns?: boolean
  emptyLabel?: string
}>(), {
  loading: false,
  refreshing: false,
  selectedKeys: () => [],
  selectable: false,
  selectionScope: 'page',
  sort: null,
  sortMode: 'remote',
  mobileLayout: 'records',
  mobileDetailsOpen: false,
  desktopFrom: 1024,
  density: 'default',
  resizableColumns: false,
  emptyLabel: ''
})

const dataTableRef = ref<InstanceType<typeof DataTable> | null>(null)

const emit = defineEmits<{
  'update:selectedKeys': [keys: PDataTableKey[]]
  'update:sort': [sort: PDataTableSort | null]
  'row-activate': [row: any]
}>()

const internalSort = ref<PDataTableSort | null>(props.sort)
watch(() => props.sort, value => { internalSort.value = value })
const tableSortState = computed(() => internalSort.value
  ? { key: internalSort.value.key, order: internalSort.value.direction }
  : null)

const columns = computed(() => {
  const next = toDataTableColumns(props.columns)
  if (!props.mobileSelection) return next
  return next.map(column => column.key === props.mobileSelection
    ? { ...column, mobileHidden: false }
    : column)
})

const mobileRecordLayout = computed(() => {
  if (props.mobileLayout !== 'records') return undefined
  const base = toMobileRecordLayout(props.columns)
  return {
    ...base,
    leading: props.mobileLeading,
    subtitle: props.mobileSubtitle,
    selection: props.mobileSelection,
    detailsOpen: props.mobileDetailsOpen,
  }
})

const displayRows = computed(() => {
  if (props.sortMode !== 'local' || !internalSort.value) return props.rows
  return sortRows(props.rows, internalSort.value)
})

function headerSlotName(column: PDataTableColumn): string {
  return `header-${column.mobileRole === 'actions' ? 'actions' : column.key}`
}

function onSort(state: { key: string; order: 'asc' | 'desc' } | null) {
  const next = state ? { key: state.key, direction: state.order } : null
  internalSort.value = next
  emit('update:sort', next)
}

// Keep the shared table composable-compatible. Large admin lists use these
// handles for virtual selection and should not need to know which visual table
// shell is wrapping the underlying implementation.
const virtualizer = computed(() => dataTableRef.value?.virtualizer ?? null)
const sortedData = computed(() => dataTableRef.value?.sortedData ?? [])
defineExpose({ virtualizer, sortedData })
</script>

<template>
  <div class="p-data-table" role="region" :aria-label="caption" :aria-busy="loading || refreshing || undefined" :data-density="density" :data-selection-scope="selectionScope">
    <DataTable
      ref="dataTableRef"
      v-bind="$attrs"
      passion
      :columns="columns"
      :data="displayRows"
      :loading="loading"
      :desktop-breakpoint="props.mobileLayout === 'scroll' ? 320 : desktopFrom"
      :mobile-layout="mobileRecordLayout"
      :resizable-columns="resizableColumns"
      :server-side-sort="true"
      :sort-state="tableSortState"
      sort-cycle
      :row-key="rowKey"
      :selectable="selectable"
      :selected-keys="selectedKeys"
      @sort-state="onSort"
      @update:selected-keys="emit('update:selectedKeys', $event)"
      @row-click="emit('row-activate', $event)"
    >
      <template v-for="column in props.columns.filter(item => item.mobileRole !== 'actions')" #[`cell-${column.key}`]="slotProps">
        <slot :name="`cell-${column.key}`" v-bind="slotProps">
          <slot name="cell" :row="slotProps.row" :column="column" :value="slotProps.value" :mobile="slotProps.mobile">
            {{ column.formatter ? column.formatter(slotProps.row) : slotProps.value }}
          </slot>
        </slot>
      </template>
      <template v-for="column in props.columns" #[headerSlotName(column)]="slotProps">
        <slot :name="`header-${column.key}`" v-bind="slotProps" />
      </template>
      <template #cell-actions="slotProps">
        <slot name="row-actions" v-bind="slotProps">
          <slot v-if="props.columns.some(column => column.mobileRole === 'actions')" :name="`cell-${props.columns.find(column => column.mobileRole === 'actions')?.key}`" v-bind="slotProps" />
        </slot>
      </template>
      <template v-if="$slots.empty || emptyLabel" #empty>
        <slot name="empty"><PEmptyState :title="emptyLabel" illustration="empty" /></slot>
      </template>
      <template v-if="$slots['mobile-row']" #mobile-row="slotProps"><slot name="mobile-row" v-bind="slotProps" /></template>
      <template v-if="$slots['mobile-selection-actions']" #mobile-selection-actions="slotProps"><slot name="mobile-selection-actions" v-bind="slotProps" /></template>
    </DataTable>
  </div>
</template>

<style scoped>
.p-data-table[data-density="compact"] :deep(.admin-data-table :is(th, td)) { padding-block: var(--p-space-4); }
.p-data-table[data-density="compact"] :deep(.admin-record) { padding: var(--p-space-12); }
</style>
