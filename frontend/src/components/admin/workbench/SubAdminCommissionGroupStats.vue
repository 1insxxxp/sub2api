<template>
  <section class="commission-groups" :aria-label="t('adminWorkbench.commission.groupStats')">
    <header class="group-overview-heading">
      <h3 data-test="commission-group-overview-title">{{ t('adminWorkbench.commission.groupStats') }}</h3>
    </header>
    <p v-if="loading" class="group-message" role="status">{{ t('common.loading') }}</p>
    <PInlineAlert v-else-if="error" tone="warning">{{ t('adminWorkbench.commission.groupsUnavailable') }}</PInlineAlert>
    <PEmptyState v-else-if="!groups.length" data-test="commission-groups-empty" compact :title="t('adminWorkbench.commission.groupsEmpty')" />
    <ol v-else data-test="commission-group-list" class="group-list">
      <li v-for="group in rankedGroups" :key="group.group_id" class="group-row-wrap" :class="{ selected: selectedGroupId === group.group_id }">
        <button
          type="button" class="group-row" :data-rank="group.rank"
          :data-test="`commission-group-${group.group_id}`" :aria-pressed="selectedGroupId === group.group_id"
          :title="`${t('adminWorkbench.commission.viewGroup')} ${group.group_name}`"
          @click="emit('select-group', group.group_id)"
        >
          <span class="group-row-heading">
            <span class="group-rank" aria-hidden="true">{{ String(group.rank).padStart(2, '0') }}</span>
            <strong>{{ group.group_name }}</strong>
            <PIcon :name="selectedGroupId === group.group_id ? 'check' : 'chevronRight'" size="small" />
          </span>
          <span class="group-readings">
            <span class="group-reading primary-reading">
              <small>{{ metricLabel }}</small>
              <b :data-test="`commission-group-${group.group_id}-primary`" :title="formatCurrency(primaryAmount(group))">{{ formatCurrency(primaryAmount(group)) }}</b>
            </span>
            <span class="group-reading secondary-reading">
              <small>{{ secondaryMetricLabel }}</small>
              <b :data-test="`commission-group-${group.group_id}-secondary`" :title="formatCurrency(secondaryAmount(group))">{{ formatCurrency(secondaryAmount(group)) }}</b>
            </span>
            <span class="group-reading share-reading">
              <span class="share-label">
                <small>{{ t('adminWorkbench.commission.earningsShare') }}</small>
                <b :data-test="`commission-group-${group.group_id}-share`">{{ formatShare(group.commission) }}</b>
              </span>
              <PProgress :label="t('adminWorkbench.commission.earningsShare') + ' ' + group.group_name"
                :value="shareProgress(group.commission)" :value-text="formatShare(group.commission)"
                :data-test="'commission-group-' + group.group_id + '-share-bar'" />
            </span>
          </span>
        </button>
      </li>
    </ol>
  </section>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { SubAdminCommissionMonthlyGroup } from '@/api/admin'
import { PEmptyState, PIcon, PInlineAlert, PProgress } from '@/components/passion'

const props = withDefaults(defineProps<{
  groups: SubAdminCommissionMonthlyGroup[]
  totalCommission: number
  metric?: 'commission' | 'actual'
  selectedGroupId?: number | null
  loading?: boolean
  error?: string
}>(), { metric: 'commission', selectedGroupId: null, loading: false, error: '' })
const emit = defineEmits<{ (event: 'select-group', groupId: number): void }>()
const { t } = useI18n()
const metricLabel = computed(() => t(`adminWorkbench.commission.${props.metric === 'actual' ? 'actualCost' : 'commissionAmount'}`))
const secondaryMetricLabel = computed(() => t(`adminWorkbench.commission.${props.metric === 'actual' ? 'commissionAmount' : 'actualCost'}`))

const rankedGroups = computed(() => props.groups.map(group => ({
  ...group,
  actual: group.days.reduce((sum, day) => sum + day.actual_cost, 0),
  commission: group.days.reduce((sum, day) => sum + day.commission_amount, 0),
})).sort((left, right) => right.commission - left.commission || left.group_id - right.group_id)
  .map((group, index) => ({ ...group, rank: index + 1 })))

function primaryAmount(group: (typeof rankedGroups.value)[number]) {
  return props.metric === 'actual' ? group.actual : group.commission
}
function secondaryAmount(group: (typeof rankedGroups.value)[number]) {
  return props.metric === 'actual' ? group.commission : group.actual
}
function formatCurrency(value: number) { return `$${value.toFixed(2)}` }
function sharePercent(value: number) { return props.totalCommission > 0 ? value / props.totalCommission * 100 : 0 }
function formatShare(value: number) { return `${sharePercent(value).toFixed(1)}%` }
function shareProgress(value: number) { return Math.max(0, Math.min(sharePercent(value), 100)) }
</script>

<style scoped>
.commission-groups { container-type: inline-size; min-width: 0; margin-top: var(--p-space-24); }
.group-overview-heading h3 { margin-bottom: var(--p-space-12); font: var(--p-type-section); }
.group-message { color: var(--p-color-text-secondary); font: var(--p-type-label); }
.group-list { display: grid; grid-template-columns: repeat(auto-fill, minmax(min(100%, 20rem), 1fr)); gap: var(--p-space-12); margin: 0; padding: 0; list-style: none; }
.group-row-wrap { min-width: 0; border-radius: var(--p-radius-surface); border: 1px solid var(--p-color-border-subtle); background: var(--p-color-surface); }
.group-row-wrap:hover { border-color: var(--p-color-border-control); }
.group-row-wrap.selected { border-color: var(--p-color-border-control); background: var(--p-color-active); }
.group-row { display: grid; height: 100%; width: 100%; gap: var(--p-space-12); padding: var(--p-space-16); text-align: start; border-radius: inherit; }
.group-row-heading { display: grid; grid-template-columns: auto minmax(0, 1fr) auto; align-items: center; gap: var(--p-space-8); min-width: 0; }
.group-rank, .group-row-heading svg { color: var(--p-color-text-secondary); font: var(--p-type-caption); }
.selected .group-row-heading svg { color: var(--p-color-text); }
.group-row-heading strong { overflow-wrap: anywhere; font: var(--p-type-label); }
.group-readings { display: grid; align-self: end; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: var(--p-space-12); }
.group-reading { min-width: 0; }
.group-reading small, .share-label b { display: block; color: var(--p-color-text-secondary); font: var(--p-type-caption); }
.group-reading > b { display: block; margin-top: var(--p-space-2); font: var(--p-type-section); overflow-wrap: anywhere; }
.secondary-reading > b { font-weight: 500; color: var(--p-color-text-secondary); }
.share-reading { display: grid; grid-column: 1 / -1; gap: var(--p-space-6); }
.share-label { display: flex; justify-content: space-between; gap: var(--p-space-8); }
</style>
