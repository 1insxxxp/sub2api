<template>
  <PRecordCard class="key-card" :class="{ 'is-selected': selected }">
    <template #identity>
      <div class="key-card-name" :title="row.name"><Cell field="name" /></div>
    </template>
    <template #status>
      <Cell v-if="visible('status')" field="status" />
      <label v-if="selectable" class="key-card-select" @click.stop>
        <input type="checkbox" :checked="selected" :aria-label="selectionLabel" data-test="select-row"
          @change="emit('select', ($event.target as HTMLInputElement).checked)" />
      </label>
    </template>
    <template #summary>
      <div v-if="visible('key')" class="key-card-secret" data-field="key"><Cell field="key" /></div>
      <div v-if="visible('group')" class="key-card-group" data-field="group"><Cell field="group" /></div>
      <div v-if="visible('usage')" class="key-card-usage" data-field="usage"><Cell field="usage" /></div>
      <dl v-if="details.length" v-show="detailsOpen" :id="detailsId" class="key-card-details">
        <div v-if="row.name.length > 24"><dt>{{ t('common.name') }}</dt><dd>{{ row.name }}</dd></div>
        <div v-for="column in details" :key="column.key" :data-field="column.key">
          <dt>{{ column.label }}</dt>
          <dd><Cell :field="column.key" /></dd>
        </div>
      </dl>
    </template>
    <template v-if="visible('actions') || details.length" #actions>
      <div class="key-card-actions">
        <div v-if="visible('actions')" class="key-card-primary-actions" data-field="actions">
          <Cell field="actions" />
        </div>
        <PIconButton v-if="details.length" icon="chevronDown" class="key-card-details-toggle"
          :aria-expanded="detailsOpen" :aria-controls="detailsId" :label="detailsToggleLabel"
          @click="detailsOpen = !detailsOpen" />
      </div>
    </template>
  </PRecordCard>
</template>

<script setup lang="ts">
import { computed, ref, type Slots } from 'vue'
import { useI18n } from 'vue-i18n'
import { useMediaQuery } from '@vueuse/core'
import type { ApiKey } from '@/types'
import type { Column } from '@/components/common/types'
import { PIconButton, PRecordCard } from '@/components/passion'

const props = defineProps<{
  row: ApiKey
  columns: Column[]
  cells: Slots
  selectable: boolean
  selected: boolean
  selectionLabel: string
}>()

const emit = defineEmits<{ select: [checked: boolean] }>()
const { t } = useI18n()
const detailsOpen = ref(false)
const useMobileActions = useMediaQuery('(max-width: 767px)')
const detailsToggleLabel = computed(() => detailsOpen.value ? t('common.collapse') : t('common.details'))
const detailsId = computed(() => `key-details-${props.row.id}`)
const primaryFields = new Set(['name', 'status', 'key', 'group', 'usage', 'actions'])
const visible = (field: string) => props.columns.some(column => column.key === field)
const details = computed(() => props.columns.filter(column => !primaryFields.has(column.key)))

// Reuse the table cells so card actions, formatting and quota controls stay in sync.
const Cell = ({ field }: { field: string }) => {
  const value = props.row[field as keyof ApiKey]
  const slot = props.cells[`cell-${field}`]
  if (slot) return slot({ row: props.row, value, expanded: false, mobile: useMobileActions.value })
  const column = props.columns.find(column => column.key === field)
  return String(column?.formatter ? column.formatter(value, props.row) : value ?? '')
}
</script>

<style scoped>
.key-card {
  height: 100%;
  min-width: 0;
  grid-template-columns: minmax(0, 1fr);
  grid-template-rows: auto 1fr auto;
  padding: var(--p-space-8) var(--p-space-16) var(--p-space-4);
  gap: 0;
  background: var(--p-color-surface);
}
.key-card.is-selected { border-color: var(--p-color-border-control); background: var(--p-color-active); }
.key-card :deep(.p-record-summary) {
  grid-template-columns: minmax(0, 1fr);
  gap: 0;
  align-content: start;
}
.key-card :deep(.p-status) { flex: none; }
.key-card-select {
  display: grid;
  place-items: center;
  width: var(--p-size-touch-target);
  height: var(--p-size-touch-target);
  margin-inline-end: calc(-1 * var(--p-space-12));
  cursor: pointer;
}
.key-card-name { font: var(--p-type-section); overflow-wrap: anywhere; }
@media (max-width: 767px) {
  .key-card { padding-inline: var(--p-space-12); }
  .key-card-name { font: var(--p-type-body); font-weight: 600; }
}
.key-card-name :deep(.keys-name > span) { display: -webkit-box; -webkit-line-clamp: 2; -webkit-box-orient: vertical; overflow: hidden; }
.key-card-secret :deep(.keys-key-value) { justify-content: space-between; }
.key-card-secret :deep(.p-icon-button) {
  min-width: var(--p-size-touch-target);
  min-height: var(--p-size-touch-target);
  margin-inline-end: calc(-1 * var(--p-space-12));
}
.key-card-group :deep(.keys-group-selector) {
  width: 100%;
  margin: 0;
  min-height: var(--p-size-touch-target);
  padding: 0.25rem 0;
  flex-wrap: nowrap;
  text-align: left;
}
.key-card-group :deep(.keys-group-selector > :first-child) { min-width: 0; }
.key-card-group :deep(.group-badge-wrap) {
  display: grid;
  flex: 1;
  grid-template-columns: 1rem minmax(0, 1fr) auto;
  align-items: center;
  gap: 0.375rem 0.5rem;
  padding: 0;
  background: transparent;
  line-height: 1.25rem;
}
.key-card-group :deep([data-test="group-badge-name"] + span:not(.group-badge-peak)) {
  padding: 0;
  border: 0;
  border-radius: 0;
  background: transparent;
  color: var(--p-color-text-secondary);
  font-size: 0.75rem;
  font-weight: 500;
}
.key-card-group :deep(.group-badge-peak) { grid-column: 2 / -1; justify-self: start; }
.key-card-group :deep(.keys-group-selector > .keys-group-hint) { display: none; }
.key-card-group :deep(.keys-group-selector > svg) {
  flex-shrink: 0;
  margin-left: auto;
}
.key-card-group :deep([data-test="group-badge-name"]) {
  white-space: normal;
  overflow-wrap: anywhere;
  color: var(--p-color-text);
}

.key-card-usage {
  container: key-usage / inline-size;
  padding: 0.375rem 0 0.75rem;
}
.key-card-usage :deep(.keys-usage) {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 0.5rem 0.75rem;
}
.key-card-usage :deep(.keys-usage-period) {
  display: flex;
  min-width: 0;
  margin: 0;
  flex-wrap: wrap;
  align-items: baseline;
  gap: 0.125rem 0.3125rem;
  font-variant-numeric: tabular-nums;
  overflow-wrap: anywhere;
}
.key-card-usage :deep(.keys-usage-period > :first-child) { font-size: 0.75rem; white-space: nowrap; }
.key-card-usage :deep(.keys-usage-period:nth-child(2)) {
  justify-content: flex-end;
}
.key-card-usage :deep(.keys-usage-period > :last-child) {
  font-size: 0.875rem;
  font-weight: 600;
  line-height: 1.25rem;
  white-space: nowrap;
}
.key-card-usage :deep(.keys-quota) {
  grid-column: 1 / -1;
  margin: 0;
}
.key-card-usage :deep(.keys-quota > :first-child) { flex-wrap: wrap; }

@container key-usage (max-width: 280px) {
  .key-card-usage :deep(.keys-usage-period) { flex-direction: column; align-items: flex-start; }
  .key-card-usage :deep(.keys-usage-period:nth-child(2)) { align-items: flex-end; }
}

.key-card-details {
  display: flex;
  flex-wrap: wrap;
  gap: 0.25rem 0.875rem;
  margin-top: 0.75rem;
  font-size: 0.75rem;
  line-height: 1.25rem;
  color: var(--p-color-text-secondary);
  padding-bottom: var(--p-space-12);
}
.key-card-details > div {
  display: flex;
  align-items: baseline;
  gap: 0.375rem;
  min-width: 0;
  max-width: 100%;
}
.key-card-details dt { flex-shrink: 0; }
.key-card-details dd { min-width: 0; overflow-wrap: anywhere; }
.key-card-details :deep(dd > span) { font-size: inherit; }
.key-card-details :deep([data-field="current_concurrency"] dd > span) {
  min-width: 0;
  padding: 0;
  background: none;
  box-shadow: none;
}
.key-card-details > [data-field="created_at"],
.key-card-details > [data-field="last_used_at"],
.key-card-details > [data-field="last_used_ip"],
.key-card-details > [data-field="rate_limit"] { width: 100%; }
.key-card-details > [data-field="rate_limit"] dd { flex: 1; }

.key-card-actions {
  display: flex;
  width: 100%;
  gap: var(--p-space-4);
  border-top: 1px solid var(--p-color-border-subtle);
  padding-top: var(--p-space-4);
  color: var(--p-color-text-secondary);
}
.key-card-primary-actions { flex: 1; min-width: 0; }
.key-card-actions .key-card-details-toggle {
  min-width: var(--p-size-touch-target);
  min-height: var(--p-size-touch-target);
  margin-left: auto;
}
.key-card-details-toggle[aria-expanded="true"] :deep(svg) { transform: rotate(180deg); }
@media (prefers-reduced-motion: no-preference) {
  .key-card-details-toggle :deep(svg) { transition: transform var(--p-motion-control) var(--p-motion-easing); }
}
</style>
