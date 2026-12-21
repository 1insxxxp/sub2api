<template>
  <section ref="panel" aria-labelledby="prompt-events-title" class="audit-section events">
    <div class="audit-heading">
      <div>
        <h2 id="prompt-events-title">{{ t('admin.promptAudit.events.title') }}</h2>
        <p>{{ t('admin.promptAudit.events.description') }}</p>
      </div>
      <div class="row-actions">
        <PButton v-if="selectedIds.length" size="compact" @click="$emit('batch-delete')">
          {{ t('admin.promptAudit.events.deleteSelected', { count: selectedIds.length }) }}
        </PButton>
        <PButton size="compact" variant="ghost" data-test="filter-delete" @click="$emit('preview-delete')">
          <PIcon name="trash" size="small" />{{ t('admin.promptAudit.events.deleteByFilter') }}
        </PButton>
      </div>
    </div>
    <form @submit.prevent="applyFilters">
      <PListToolbar v-model:filters-open="expanded" :active-filters="activeCount" :filter-label="t('common.filter')">
        <template #search>
          <PSearchInput :model-value="localFilters.keyword" :label="t('admin.promptAudit.events.keyword')" :clear-label="t('common.clear')"
            :placeholder="t('admin.promptAudit.events.keyword')" @update:model-value="updateFilters({ keyword: $event })"
            @search="$event.reason !== 'input' && applyFilters()" />
        </template>
        <template #filters>
          <AuditFilterFields :filters="localFilters" :fields="fields" @change="updateFilters" />
        </template>
        <template #actions>
          <PButton type="submit" variant="primary" :loading="loading">{{ t('common.search') }}</PButton>
          <PButton @click="resetFilters">{{ t('common.reset') }}</PButton>
        </template>
      </PListToolbar>
    </form>
    <PInlineAlert v-if="error" tone="danger" urgent>{{ error }}</PInlineAlert>
    <p v-if="loading" role="status" aria-busy="true">{{ t('common.loading') }}</p>
    <PEmptyState v-else-if="!events.length && !error" compact icon="search" :title="t('admin.promptAudit.events.empty')" />
    <PTable v-else-if="events.length && width >= 1000" :caption="t('admin.promptAudit.events.title')">
      <thead>
        <tr>
          <th class="selection"><PCheckbox :model-value="allSelected" :indeterminate="partial" :label="t('admin.promptAudit.events.selectAll')" hide-label @update:model-value="toggleAll" /></th>
          <th>{{ t('admin.promptAudit.events.time') }}</th>
          <th class="identity">{{ t('admin.promptAudit.events.identity') }}</th>
          <th>{{ t('admin.promptAudit.events.group') }}</th>
          <th class="route-column">{{ t('admin.promptAudit.events.route') }}</th>
          <th>{{ t('admin.promptAudit.events.result') }}</th>
          <th>{{ t('admin.promptAudit.events.preview') }}</th>
          <th class="actions-column" data-align="end">{{ t('admin.promptAudit.common.actions') }}</th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="event in events" :key="event.id" :data-test="'event-' + event.id" :aria-selected="selectedIds.includes(event.id)">
          <td><PCheckbox :model-value="selectedIds.includes(event.id)" hide-label :label="selectLabel(event.id)" :aria-label="selectLabel(event.id)" @update:model-value="toggleOne(event.id)" /></td>
          <td>{{ formatDate(event.created_at) }}</td>
          <td><EventIdentity :snapshot="event.snapshot" /></td>
          <td>{{ event.snapshot.group_name || '—' }}</td>
          <td>{{ event.snapshot.endpoint }}<small>{{ routeDetail(event) }}</small></td>
          <td>
            <PStatusBadge :tone="decisionTone(event.decision)" :label="formatDecisionRisk(event.decision, event.risk_level)" />
            <small>{{ formatCategories(event.categories) }}</small>
          </td>
          <td><p class="line-clamp-2">{{ event.snapshot.redacted_preview || '—' }}</p></td>
          <td><div class="row-actions">
            <PIconButton icon="eye" :label="t('common.view') + ' #' + event.id" @click="$emit('view', event.id)" />
            <PIconButton icon="trash" :label="t('common.delete') + ' #' + event.id" @click="$emit('delete', event.id)" />
          </div></td>
        </tr>
      </tbody>
    </PTable>
    <div v-else-if="events.length" class="records">
      <div><PCheckbox :model-value="allSelected" :indeterminate="partial" :label="t('admin.promptAudit.events.selectAll')" @update:model-value="toggleAll" /></div>
      <PRecordCard v-for="event in events" :key="event.id" :data-test="'event-' + event.id">
        <template #selection>
          <PCheckbox :model-value="selectedIds.includes(event.id)" hide-label :label="selectLabel(event.id)" :aria-label="selectLabel(event.id)" @update:model-value="toggleOne(event.id)" />
        </template>
        <template #identity>{{ event.snapshot.group_name || '—' }}<small>{{ formatDate(event.created_at) }}</small></template>
        <template #status><PStatusBadge :tone="decisionTone(event.decision)" :label="formatDecisionRisk(event.decision, event.risk_level)" /></template>
        <template #summary>
          <p>{{ event.snapshot.endpoint }}<small>{{ routeDetail(event) }}</small></p>
          <p class="line-clamp-2">{{ event.snapshot.redacted_preview || '—' }}</p>
          <small>{{ formatCategories(event.categories) }}</small>
          <EventIdentity :snapshot="event.snapshot" />
        </template>
        <template #actions>
          <div class="row-actions">
            <PIconButton icon="eye" :label="t('common.view') + ' #' + event.id" @click="$emit('view', event.id)" />
            <PIconButton icon="trash" :label="t('common.delete') + ' #' + event.id" @click="$emit('delete', event.id)" />
          </div>
        </template>
      </PRecordCard>
    </div>
    <Pagination v-if="total" passion :total="total" :page="page" :page-size="pageSize" :loading="loading" @update:page="$emit('page', $event)" @update:page-size="$emit('page-size', $event)" />
  </section>
</template>

<script setup lang="ts">
import { computed, ref, reactive, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useElementSize } from '@vueuse/core'
import { PButton, PCheckbox, PEmptyState, PIcon, PIconButton, PInlineAlert, PListToolbar, PRecordCard, PSearchInput, PStatusBadge, PTable, type Tone } from '@/components/passion'
import AuditFilterFields from './AuditFilterFields.vue'
import EventIdentity from './EventIdentity.vue'
import Pagination from '@/components/common/Pagination.vue'
import type { PromptAuditEvent, PromptEventFilters } from '../types'
import { cloneData, emptyEventFilters, SCANNER_CATALOG } from '../viewModel'

const props = defineProps<{
  events: PromptAuditEvent[]; total: number; page: number; pageSize: number
  filters: PromptEventFilters; selectedIds: number[]; loading: boolean; error: string
}>()
const emit = defineEmits<{
  (event: 'filters-change', value: PromptEventFilters): void
  (event: 'search', value: PromptEventFilters): void
  (event: 'selection', value: number[]): void
  (event: 'page', value: number): void
  (event: 'page-size', value: number): void
  (event: 'view', id: number): void
  (event: 'delete', id: number): void
  (event: 'batch-delete'): void
  (event: 'preview-delete'): void
}>()
const { t, locale } = useI18n()
const localFilters = reactive<PromptEventFilters>(cloneData(props.filters))
watch(() => props.filters, (value) => Object.assign(localFilters, cloneData(value)), { deep: true })
const allSelected = computed(() => props.events.length > 0 && props.events.every((event) => props.selectedIds.includes(event.id)))

const panel = ref<HTMLElement>()
const { width } = useElementSize(panel)
const expanded = ref(false)
const fields = ['decision', 'risk_level', 'endpoint', 'group_id', 'user_id', 'api_key_id', 'request_id', 'prompt_hash', 'start_at', 'end_at'] as const
const activeCount = computed(() => fields.filter(field => localFilters[field]).length)
const partial = computed(() => !allSelected.value && props.events.some(event => props.selectedIds.includes(event.id)))
function selectLabel(id: number) { return t('admin.promptAudit.events.selectEvent', { id }) }
function routeDetail({ snapshot }: PromptAuditEvent) { return [snapshot.model, snapshot.protocol, snapshot.stage || 'http'].join(' · ') }
function updateFilters(patch: Partial<PromptEventFilters>) {
  Object.assign(localFilters, patch)
  emit('filters-change', cloneData(localFilters))
}
function applyFilters() {
  const value = cloneData(localFilters)
  emit('filters-change', value)
  emit('search', value)
}
function resetFilters() {
  Object.assign(localFilters, emptyEventFilters())
  applyFilters()
}
function toggleOne(id: number) {
  const selected = new Set(props.selectedIds)
  if (selected.has(id)) selected.delete(id)
  else selected.add(id)
  emit('selection', [...selected])
}
function toggleAll() {
  emit('selection', allSelected.value ? [] : props.events.map((event) => event.id))
}
function formatDate(value: string): string {
  return new Intl.DateTimeFormat(locale.value, { dateStyle: 'short', timeStyle: 'medium' }).format(new Date(value))
}
function decisionTone(decision: string): Tone {
  if (decision === 'critical') return 'danger'
  if (decision === 'flag') return 'warning'
  return decision === 'pass' ? 'success' : 'neutral'
}
const DECISIONS = new Set(['pass', 'flag', 'critical'])
const RISK_LEVELS = new Set(['low', 'medium', 'high', 'critical'])

function translateDecision(decision: string): string {
  return DECISIONS.has(decision) ? t(`admin.promptAudit.decisions.${decision}`) : decision
}
function translateRiskLevel(riskLevel: string): string {
  return RISK_LEVELS.has(riskLevel) ? t(`admin.promptAudit.riskLevels.${riskLevel}`) : riskLevel
}
function translateCategory(category: string): string {
  return SCANNER_CATALOG.some((scanner) => scanner.id === category)
    ? t(`admin.promptAudit.scanners.${category}`)
    : category
}
function formatDecisionRisk(decision: string, riskLevel: string): string {
  return `${translateDecision(decision)} · ${translateRiskLevel(riskLevel)}`
}
function formatCategories(categories: string[]): string {
  if (!categories.length) return '—'
  return categories.map(translateCategory).join(', ')
}
</script>

<style scoped>
.events { font: var(--p-type-label); }
.events small { display: block; color: var(--p-color-text-secondary); font: var(--p-type-caption); }
.events :deep(.p-table) { table-layout: fixed; }
.events :deep(.p-status) { white-space: normal; }
.selection { width: 4rem; }
.identity { width: 21%; }
.route-column { width: 18%; }
.actions-column { width: 8rem; }
.row-actions { display: flex; align-items: center; justify-content: end; gap: var(--p-space-4); flex-wrap: wrap; }
.records { display: grid; gap: var(--p-space-12); grid-template-columns: repeat(auto-fit, minmax(min(100%, 22rem), 1fr)); }
.records > div { grid-column: 1 / -1; }
.records :deep(.p-record) { background: var(--p-color-surface); }
.records :deep(.p-record-summary) { grid-template-columns: minmax(0, 1fr); gap: var(--p-space-8); }
.records :deep(.p-record-footer) { justify-content: end; }
@container (max-width: 370px) { .records :deep(.p-record > header) { flex-wrap: wrap; } }
</style>
