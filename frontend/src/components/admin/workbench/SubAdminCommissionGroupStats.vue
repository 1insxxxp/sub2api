<template>
  <section class="commission-groups min-w-0 pt-5" :aria-label="t('adminWorkbench.commission.groupStats')">
    <header class="group-overview-heading">
      <h3 data-test="commission-group-overview-title">{{ t('adminWorkbench.commission.groupStats') }}</h3>
    </header>
    <p v-if="loading" class="py-10 text-center text-sm text-gray-500 dark:text-dark-400" role="status">{{ t('common.loading') }}</p>
    <p v-else-if="error" class="py-6 text-center text-sm text-gray-500 dark:text-dark-400" role="status">{{ t('adminWorkbench.commission.groupsUnavailable') }}</p>
    <p v-else-if="groups.length === 0" data-test="commission-groups-empty" class="py-10 text-center text-sm text-gray-500 dark:text-dark-400">{{ t('adminWorkbench.commission.groupsEmpty') }}</p>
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
            <Icon name="chevronRight" size="sm" />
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
              <span
                class="share-track"
                role="progressbar"
                :aria-label="`${t('adminWorkbench.commission.earningsShare')} ${group.group_name}`"
                aria-valuemin="0"
                aria-valuemax="100"
                :aria-valuenow="shareProgress(group.commission)"
                :data-test="`commission-group-${group.group_id}-share-bar`"
              >
                <span class="share-fill" :style="{ width: `${shareProgress(group.commission)}%` }" />
              </span>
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
import Icon from '@/components/icons/Icon.vue'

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
.commission-groups { container-type: inline-size; }
.group-overview-heading { display: flex; align-items: center; justify-content: space-between; margin-bottom: .55rem; }
.group-overview-heading h3 { border-inline-start: 2px solid var(--metric); padding-inline-start: .65rem; font-size: .94rem; font-weight: 650; }
.group-list { display: grid; grid-template-columns: minmax(0, 1fr); gap: .35rem; margin: 0; padding: 0; list-style: none; }
@container (min-width: 740px) { .group-list { grid-template-columns: repeat(2, minmax(0, 1fr)); } }
.group-row-wrap { min-width: 0; overflow: hidden; border: 1px solid var(--workspace-divider); border-radius: 6px; background: var(--monitor-surface); }
.group-row-wrap.selected { border-color: color-mix(in srgb, var(--metric) 62%, var(--workspace-divider)); box-shadow: inset 0 0 0 1px color-mix(in srgb, var(--metric) 24%, transparent); }
.group-row { display: grid; width: 100%; min-width: 0; gap: .55rem; padding: .58rem .72rem; text-align: start; }
.group-row:hover { background: var(--workspace-hover); }
.group-row:focus-visible { position: relative; z-index: 1; outline: 2px solid var(--workspace-focus); outline-offset: -2px; }
.group-row-heading { display: grid; grid-template-columns: 1.7rem minmax(0, 1fr) auto; align-items: center; gap: .45rem; min-width: 0; }
.group-rank { color: var(--metric); font: 600 .72rem var(--mono); font-variant-numeric: tabular-nums; }
.group-row-heading strong { min-width: 0; overflow: hidden; font-size: .86rem; font-weight: 600; text-overflow: ellipsis; white-space: nowrap; }
.group-row-heading svg { color: var(--workspace-muted); }
.group-readings { display: grid; grid-template-columns: minmax(0, 1.15fr) minmax(0, .85fr) minmax(5.6rem, .78fr); align-items: end; gap: .45rem .7rem; min-width: 0; }
.group-reading { display: block; min-width: 0; }
.group-reading small { display: block; overflow: hidden; color: var(--workspace-muted); font-size: .67rem; line-height: 1.25; text-overflow: ellipsis; white-space: nowrap; }
.group-reading b { display: block; margin-top: .16rem; overflow: hidden; color: var(--workspace-ink); font: 500 .81rem var(--mono); font-variant-numeric: tabular-nums; text-overflow: ellipsis; white-space: nowrap; }
.primary-reading b { color: var(--metric); font-size: .94rem; font-weight: 600; }
.share-reading { display: grid; gap: .3rem; }
.share-label { display: flex; align-items: baseline; justify-content: space-between; gap: .25rem; min-width: 0; }
.share-label small { min-width: 0; }
.share-label b { flex: none; margin: 0; font-size: .75rem; }
.share-track { display: block; height: 3px; overflow: hidden; border-radius: 1px; background: color-mix(in srgb, var(--workspace-muted) 16%, transparent); }
.share-fill { display: block; height: 100%; background: var(--metric); }
@container (max-width: 420px) {
  .group-readings { grid-template-columns: minmax(0, 1fr) minmax(5.6rem, .72fr); gap: .38rem .65rem; }
  .secondary-reading { grid-column: 1; }
  .share-reading { grid-column: 2; grid-row: 1 / span 2; align-self: end; }
}
@media (prefers-reduced-motion: no-preference) {
  .group-row-wrap { transition: border-color 140ms ease, box-shadow 140ms ease; }
  .share-fill { transition: width 180ms ease; }
}
</style>
