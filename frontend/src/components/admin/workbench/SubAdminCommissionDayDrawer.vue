<template>
  <PDialog v-if="date" open data-test="commission-day-dialog" width="wide" close-on-backdrop
    :title="t('adminWorkbench.commission.dayDetails') + ' · ' + date" :close-label="t('common.close')" @close="emit('close')">
    <div class="commission-day">
      <div v-if="day" class="day-summary">
        <PStat :label="t('adminWorkbench.commission.commissionAmount')" :value="formatCurrency(day.commission_amount)" />
        <PStat :label="t('adminWorkbench.commission.actualCost')" :value="formatCurrency(day.actual_cost)" />
      </div>
      <p v-if="loadingGroups" role="status">{{ t('common.loading') }}</p>
      <PInlineAlert v-else-if="errorMessage" tone="danger" urgent>
        {{ errorMessage }}
        <template #actions><PButton @click="fetchGroups">{{ t('common.refresh') }}</PButton></template>
      </PInlineAlert>
      <PEmptyState v-else-if="!visibleGroups.length" compact :title="t('common.noData')" />
      <ul v-else>
        <li v-for="group in visibleGroups" :key="group.group_id" :data-test="'commission-day-group-' + group.group_id"
          class="commission-day-group">
          <h3 :data-test="'commission-day-group-' + group.group_id + '-name'">{{ group.group_name }}</h3>
          <dl :data-test="'commission-day-group-' + group.group_id + '-amounts'" class="day-amounts">
            <div>
              <dt>{{ t('adminWorkbench.commission.commissionAmount') }}</dt>
              <dd>{{ formatCurrency(group.commission_amount) }}</dd>
            </div>
            <div>
              <dt>{{ t('adminWorkbench.commission.actualCost') }}</dt>
              <dd>{{ formatCurrency(group.actual_cost) }}</dd>
            </div>
          </dl>
        </li>
      </ul>
    </div>
  </PDialog>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { adminAPI } from '@/api/admin'
import type { SubAdminCommissionCalendarDay, SubAdminCommissionDayGroup } from '@/api/admin'
import { extractApiErrorMessage } from '@/utils/apiError'
import { PButton, PDialog, PEmptyState, PInlineAlert, PStat } from '@/components/passion'

const props = defineProps<{
  date: string | null
  day: SubAdminCommissionCalendarDay | null
  groupId?: number | null
}>()

const emit = defineEmits<{
  (event: 'close'): void
}>()

const { t } = useI18n()

const groups = ref<SubAdminCommissionDayGroup[]>([])
const visibleGroups = computed(() => props.groupId == null
  ? groups.value
  : groups.value.filter((group) => group.group_id === props.groupId))
const loadingGroups = ref(false)
const errorMessage = ref('')
let groupRequestID = 0

function formatCurrency(value: number) {
  return `$${value.toFixed(2)}`
}

async function fetchGroups() {
  const requestID = ++groupRequestID
  const date = props.date
  groups.value = []
  errorMessage.value = ''
  loadingGroups.value = Boolean(date)
  if (!date) return
  try {
    const result = await adminAPI.subAdminCommission.getWorkbenchDayGroups(date)
    if (requestID === groupRequestID && props.date === date) groups.value = result
  } catch (error: any) {
    if (requestID === groupRequestID && props.date === date) {
      errorMessage.value = extractApiErrorMessage(error, t('adminWorkbench.commission.loadFailed'))
    }
  } finally {
    if (requestID === groupRequestID) loadingGroups.value = false
  }
}

watch(() => props.date, () => { void fetchGroups() }, { immediate: true })
</script>

<style scoped>
.commission-day { container-type: inline-size; font: var(--p-type-body); font-variant-numeric: tabular-nums; overflow-wrap: anywhere; }
.commission-day p, .commission-day dt { color: var(--p-color-text-secondary); font: var(--p-type-caption); }
.day-summary, .commission-day-group, .day-amounts { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: var(--p-space-12); }
.day-summary { padding-block: var(--p-space-8) var(--p-space-20); }
.commission-day-group { padding-block: var(--p-space-12); align-items: center; border-top: 1px solid var(--p-color-border-subtle); }
.commission-day-group h3 { font: var(--p-type-label); }
.day-amounts { text-align: end; }
.day-amounts dd { font-weight: 600; }
@container (max-width: 540px) {
  .commission-day-group { grid-template-columns: minmax(0, 1fr); gap: var(--p-space-6); }
  .day-summary :deep(.p-stat dd) { font: var(--p-type-section); }
  .day-amounts { text-align: start; }
}
</style>
