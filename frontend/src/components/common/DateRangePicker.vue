<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { PDateRangePicker, type DateRange, type DateRangePreset } from '@/components/passion'
import { usePassionAppearance } from '@/composables/usePassionAppearance'

defineProps<{ passion?: boolean; ariaLabel?: string; startDate: string; endDate: string }>()
const emit = defineEmits<{
  'update:startDate': [date: string]
  'update:endDate': [date: string]
  change: [range: { startDate: string; endDate: string; preset: string | null }]
}>()
const { t, locale } = useI18n()
const appearance = usePassionAppearance()
const now = ref(new Date())
const timezone = Intl.DateTimeFormat().resolvedOptions().timeZone
const localDay = (date: Date) => [date.getFullYear(), String(date.getMonth() + 1).padStart(2, '0'),
  String(date.getDate()).padStart(2, '0')].join('-')
function day(offset: number) {
  const date = new Date(now.value)
  date.setDate(date.getDate() + offset)
  return localDay(date)
}
const presets = computed<DateRangePreset[]>(() => {
  const end = day(0)
  const year = now.value.getFullYear()
  const month = now.value.getMonth()
  const startOfMonth = (offset: number) => localDay(new Date(year, month + offset, 1))
  return [
    { key: 'today', label: t('dates.today'), value: { start: end, end } },
    { key: 'yesterday', label: t('dates.yesterday'), value: { start: day(-1), end: day(-1) } },
    // The rolling preset uses elapsed hours, unlike the calendar-day presets below.
    { key: 'last24Hours', label: t('dates.last24Hours'), value: { start: localDay(new Date(now.value.getTime() - 86400000)), end } },
    ...[7, 14, 30].map(days => ({ key: `${days}days`, label: t(`dates.last${days}Days`), value: { start: day(1 - days), end } })),
    { key: 'thisMonth', label: t('dates.thisMonth'), value: { start: startOfMonth(0), end } },
    { key: 'lastMonth', label: t('dates.lastMonth'), value: { start: startOfMonth(-1), end: localDay(new Date(year, month, 0)) } },
  ]
})
function apply({ start, end }: DateRange, preset: string | null) {
  emit('update:startDate', start)
  emit('update:endDate', end)
  emit('change', { startDate: start, endDate: end, preset })
}
</script>

<template>
  <PDateRangePicker class="passion-ui" v-bind="appearance"
    :model-value="{ start: startDate, end: endDate }" :presets="presets" :timezone="timezone"
    :label="ariaLabel || t('dates.selectDateRange')" :locale="locale" :max="day(1)" :clearable="false"
    :start-label="t('dates.startDate')" :end-label="t('dates.endDate')" :apply-label="t('dates.apply')"
    :cancel-label="t('common.cancel')" :calendar-label="t('dates.custom')" :invalid-label="t('dates.invalidRange')"
    :previous-label="t('dates.previousMonth')" :next-label="t('dates.nextMonth')"
    @open="now = new Date()" @apply="apply" />
</template>
