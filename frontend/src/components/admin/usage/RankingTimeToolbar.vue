<template>
  <div class="ranking-time-toolbar" data-test="ranking-time-toolbar">
    <div class="ranking-time-row">
      <div class="flex min-w-0 flex-wrap items-center gap-2">
        <span class="ranking-time-label">{{ t('admin.usage.timeRange.label') }}</span>
        <div class="flex flex-wrap gap-1.5" role="group" :aria-label="t('admin.usage.timeRange.label')">
          <PButton v-for="preset in presets" :key="preset.value" :variant="isActive(preset.value) ? 'primary' : 'secondary'"
            :data-test="`ranking-range-${preset.value}`" :aria-pressed="isActive(preset.value)" @click="selectPreset(preset.value)">{{ t(preset.label) }}</PButton>
        </div>
      </div>
      <div class="ranking-time-custom">
        <DateRangePicker passion :start-date="startDate" :end-date="endDate" @change="onCustomRange" />
        <span class="whitespace-nowrap" data-test="ranking-range-value">{{ startDate }} — {{ endDate }}</span>
      </div>
    </div>
    <p class="ranking-time-zone">{{ t('admin.usage.timeRange.timezone', { timezone }) }}</p>
  </div>
</template>

<script setup lang="ts">
import { PButton } from '@/components/passion'
import { useI18n } from 'vue-i18n'
import DateRangePicker from '@/components/common/DateRangePicker.vue'
import { getRankingDateRange, type RankingDatePreset } from '@/utils/rankingDateRange'

const props = defineProps<{ startDate: string; endDate: string }>()
const emit = defineEmits<{ (e: 'change', range: { startDate: string; endDate: string; preset: string | null }): void }>()
const { t } = useI18n()
const presets: Array<{ value: RankingDatePreset; label: string }> = [
  { value: 'today', label: 'dates.today' },
  { value: 'yesterday', label: 'dates.yesterday' },
  { value: '7days', label: 'dates.last7Days' },
  { value: '30days', label: 'dates.last30Days' },
]
const timezone = Intl.DateTimeFormat().resolvedOptions().timeZone || 'UTC'
const isActive = (preset: RankingDatePreset) => {
  const range = getRankingDateRange(preset)
  return range.start === props.startDate && range.end === props.endDate
}
const selectPreset = (preset: RankingDatePreset) => {
  const range = getRankingDateRange(preset)
  emit('change', { startDate: range.start, endDate: range.end, preset })
}
const onCustomRange = (range: { startDate: string; endDate: string; preset: string | null }) => {
  if (!range.startDate || !range.endDate || range.endDate < range.startDate) return
  emit('change', range)
}
</script>

<style scoped>
.ranking-time-toolbar { padding-block: var(--p-space-16); border-bottom: 1px solid var(--p-color-border-subtle); }
.ranking-time-row, .ranking-time-custom { display: flex; align-items: center; flex-wrap: wrap; gap: var(--p-space-12); }
.ranking-time-row { justify-content: space-between; }
.ranking-time-label { color: var(--p-color-text); font: var(--p-type-label); }
.ranking-time-custom, .ranking-time-zone { color: var(--p-color-text-secondary); font: var(--p-type-caption); }
.ranking-time-zone { margin-block: var(--p-space-8) 0; }
@media(max-width: 639px) { .ranking-time-custom { width: 100%; } }
</style>
