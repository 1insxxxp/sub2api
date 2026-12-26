<script setup lang="ts">
import { computed, useId } from 'vue'
import { useI18n } from 'vue-i18n'
import { PFormField, PNumberInput, PSelect } from '@/components/passion'
import QuotaNotifyToggle from './QuotaNotifyToggle.vue'
import type { QuotaThresholdType, QuotaResetMode } from '@/constants/account'

const { t } = useI18n()
const hintId = `quota-hint-${useId()}`

const props = defineProps<{
  dim: 'daily' | 'weekly' | 'total'
  label: string
  limit: number | null
  quotaNotifyGlobalEnabled: boolean
  notifyEnabled: boolean | null
  notifyThreshold: number | null
  notifyThresholdType: QuotaThresholdType | null
  // Reset mode (only for daily/weekly, null for total)
  resetMode: QuotaResetMode | null
  resetHour: number | null
  resetDay: number | null  // weekly only
  resetTimezone: string | null
  hintRolling: string
  hintFixed: string
  // Shared options passed from parent
  hourOptions: number[]
  dayOptions: { value: number; key: string }[]
  timezoneOptions?: string[]
}>()

const emit = defineEmits<{
  'update:limit': [value: number | null]
  'update:notifyEnabled': [value: boolean | null]
  'update:notifyThreshold': [value: number | null]
  'update:notifyThresholdType': [value: QuotaThresholdType | null]
  'update:resetMode': [value: QuotaResetMode | null]
  'update:resetHour': [value: number | null]
  'update:resetDay': [value: number | null]
  'update:resetTimezone': [value: string | null]
}>()

const hasResetMode = computed(() => props.dim !== 'total')
const resetModeOptions = computed(() => [
  { value: 'rolling' as const, label: t('admin.accounts.quotaResetModeRolling') },
  { value: 'fixed' as const, label: t('admin.accounts.quotaResetModeFixed') },
])
const resetHourOptions = computed(() => props.hourOptions.map(hour => ({ value: hour, label: `${String(hour).padStart(2, '0')}:00` })))
const resetDayOptions = computed(() => props.dayOptions.map(day => ({ value: day.value, label: t('admin.accounts.dayOfWeek.' + day.key) })))
const resetTimezoneOptions = computed(() => (props.timezoneOptions || []).map(timezone => ({ value: timezone, label: `${timezone} (${getTimezoneOffsetLabel(timezone)})` })))

const onModeChange = (val: QuotaResetMode | null) => {
  if (!val) return
  emit('update:resetMode', val)
  if (val === 'fixed') {
    if (props.resetHour == null) emit('update:resetHour', 0)
    if (props.dim === 'weekly' && props.resetDay == null) emit('update:resetDay', 1)
    if (!props.resetTimezone) emit('update:resetTimezone', 'UTC')
  }
}

function getTimezoneOffsetLabel(tz: string): string {
  try {
    const dtf = new Intl.DateTimeFormat('en-US', { timeZone: tz, timeZoneName: 'shortOffset' })
    const parts = dtf.formatToParts(new Date())
    const tzPart = parts.find(p => p.type === 'timeZoneName')
    return tzPart ? (tzPart.value === 'GMT' ? 'GMT+0' : tzPart.value) : ''
  } catch {
    return ''
  }
}
</script>

<template>
  <div class="account-quota-dimension" :data-testid="`quota-dimension-${dim}`">
    <PNumberInput :model-value="limit" :label="label" :min="0" :step="0.01" :aria-describedby="hintId"
      :placeholder="t('admin.accounts.quotaLimitPlaceholder')" :data-testid="`quota-limit-${dim}`"
      @update:model-value="emit('update:limit', $event)">
      <template #prefix><span class="account-quota-unit" aria-hidden="true">$</span></template>
    </PNumberInput>
    <QuotaNotifyToggle v-if="quotaNotifyGlobalEnabled && limit && limit > 0"
      :enabled="notifyEnabled" :threshold="notifyThreshold" :threshold-type="notifyThresholdType"
      :label="`${label} ${t('admin.accounts.quotaNotify.enabled')}`"
      @update:enabled="emit('update:notifyEnabled', $event)" @update:threshold="emit('update:notifyThreshold', $event)"
      @update:threshold-type="emit('update:notifyThresholdType', $event)" />
    <div v-if="hasResetMode" class="account-settings-fields">
      <PFormField v-slot="field" :label="t('admin.accounts.quotaResetMode')">
        <PSelect :id="field.controlId" :model-value="resetMode || 'rolling'" :label="t('admin.accounts.quotaResetMode')"
          :options="resetModeOptions" :aria-describedby="hintId" @update:model-value="onModeChange" />
      </PFormField>
      <template v-if="resetMode === 'fixed'">
        <PFormField v-if="dim === 'weekly'" v-slot="field" :label="t('admin.accounts.quotaWeeklyResetDay')">
          <PSelect :id="field.controlId" :model-value="resetDay ?? 1" :label="t('admin.accounts.quotaWeeklyResetDay')"
            :options="resetDayOptions" @update:model-value="emit('update:resetDay', $event)" />
        </PFormField>
        <PFormField v-slot="field" :label="t('admin.accounts.quotaResetHour')">
          <PSelect :id="field.controlId" :model-value="resetHour ?? 0" :label="t('admin.accounts.quotaResetHour')"
            :options="resetHourOptions" @update:model-value="emit('update:resetHour', $event)" />
        </PFormField>
        <PFormField v-if="resetTimezoneOptions.length" v-slot="field" :label="t('admin.accounts.quotaResetTimezone')">
          <PSelect :id="field.controlId" :model-value="resetTimezone || 'UTC'" :label="t('admin.accounts.quotaResetTimezone')"
            :options="resetTimezoneOptions" @update:model-value="emit('update:resetTimezone', $event)" />
        </PFormField>
      </template>
    </div>
    <p :id="hintId" class="p-help">{{ resetMode === 'fixed' && hasResetMode ? hintFixed : hintRolling }}</p>
  </div>
</template>

<style scoped>
.account-quota-dimension { display: grid; gap: var(--p-space-16); min-width: 0; }
.account-quota-unit { color: var(--p-color-text-secondary); }
.account-quota-dimension > .p-help { margin: 0; overflow-wrap: anywhere; }
</style>
