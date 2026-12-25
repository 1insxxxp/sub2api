<script setup lang="ts">
import { computed, nextTick, ref, watch } from 'vue'
import { addDays, civilDate, moveMonth, validDay, type DateRange } from './dateRange'
import PIconButton from './PIconButton.vue'

const props = defineProps<{
  range: DateRange; today: string; locale: string; min: string; max: string
  previousLabel: string; nextLabel: string; selecting: boolean
}>()
const emit = defineEmits<{ pick: [day: string] }>()
const grid = ref<HTMLElement>()
const hover = ref('')
const clamp = (day: string) => day < props.min ? props.min : day > props.max ? props.max : day
const active = ref('')
watch(() => [props.range.start, props.range.end, props.min, props.max], () => {
  active.value = clamp([props.range.end, props.range.start].find(validDay) || props.today)
  hover.value = ''
}, { immediate: true })
const formatter = (options: Intl.DateTimeFormatOptions) => computed(() =>
  new Intl.DateTimeFormat(props.locale, { timeZone: 'UTC', ...options }))
const monthFormat = formatter({ year: 'numeric', month: 'long' })
const dayFormat = formatter({ dateStyle: 'full' })
const weekdayFormat = formatter({ weekday: 'narrow' })
const month = computed(() => active.value.slice(0, 7))
const title = computed(() => monthFormat.value.format(civilDate(active.value)))
const weekStarts = computed(() => props.locale.startsWith('zh') ? 1 : 0)
const weekday = (day: string) => (civilDate(day).getUTCDay() - weekStarts.value + 7) % 7
const weeks = computed(() => {
  const first = `${month.value}-01`
  const offset = weekday(first)
  const last = civilDate(first)
  last.setUTCMonth(last.getUTCMonth() + 1, 0)
  const days = last.getUTCDate()
  return Array.from({ length: Math.ceil((days + offset) / 7) }, (_, row) =>
    Array.from({ length: 7 }, (_, col) => {
      const step = row * 7 + col - offset
      if ((month.value === '9999-12' && step >= days) || (month.value === '0001-01' && step < 0)) {
        return { day: '', label: '', number: 0 }
      }
      const day = addDays(first, step)
      return { day, label: dayFormat.value.format(civilDate(day)), number: Number(day.slice(-2)) }
    }))
})
const weekdays = computed(() => Array.from({ length: 7 }, (_, i) =>
  weekdayFormat.value.format(civilDate(addDays('2024-01-07', i + weekStarts.value)))))
const preview = (day: string) => props.selecting && !!hover.value &&
  ((day >= props.range.start && day <= hover.value) || (day >= hover.value && day <= props.range.start))
const selected = (day: string) => day === props.range.start || (day > props.range.start && day <= props.range.end && !!props.range.start)
function focus() { grid.value?.querySelector<HTMLElement>('[tabindex="0"]')?.focus({ preventScroll: true }) }
function changeMonth(offset: number) {
  hover.value = ''
  active.value = clamp(moveMonth(active.value, offset))
}
function onKey(event: KeyboardEvent) {
  const day = active.value
  const moves: Record<string, number> = { ArrowRight: 1, ArrowLeft: -1, ArrowDown: 7, ArrowUp: -7, Home: -weekday(day), End: 6 - weekday(day) }
  if (typeof moves[event.key] === 'number') active.value = clamp(addDays(day, moves[event.key]))
  else if (event.key === 'PageDown' || event.key === 'PageUp') changeMonth((event.key === 'PageDown' ? 1 : -1) * (event.shiftKey ? 12 : 1))
  else return
  event.preventDefault()
  event.stopPropagation()
  hover.value = active.value
  void nextTick(focus)
}
function pick(day: string) {
  if (day !== clamp(day)) return
  emit('pick', day)
  void nextTick(focus)
}
defineExpose({ focus })
</script>

<template>
  <div class="p-range-month">
    <div class="p-range-month-heading">
      <span aria-live="polite">{{ title }}</span>
      <PIconButton icon="chevronLeft" size="compact" :label="previousLabel" :disabled="month <= min.slice(0, 7)" @click="changeMonth(-1)" />
      <PIconButton icon="chevronRight" size="compact" :label="nextLabel" :disabled="month >= max.slice(0, 7)" @click="changeMonth(1)" />
    </div>
    <div ref="grid" role="grid" :aria-label="title" aria-multiselectable="true" @keydown="onKey" @mouseleave="hover = ''">
      <div role="row"><span v-for="(name, i) in weekdays" :key="i" role="columnheader">{{ name }}</span></div>
      <div v-for="week in weeks" :key="week[0].day" role="row">
        <div v-for="({ day, label, number }, column) in week" :key="column" role="gridcell" :aria-selected="selected(day)"
          :data-fill="selected(day) || preview(day)" :data-first="day === (selecting && hover && hover < range.start ? hover : range.start)"
          :data-last="day === (selecting ? (hover > range.start ? hover : range.start) : range.end)">
          <button v-if="day" type="button" :aria-label="label" :data-date="day" :tabindex="active === day ? 0 : -1"
            :disabled="day !== clamp(day)" :aria-current="day === today ? 'date' : undefined" :data-outside="!day.startsWith(month)"
            :data-preview="preview(day)" :data-edge="day === range.start || day === range.end"
            @mouseenter="hover = day === clamp(day) ? day : ''" @click="pick(day)">{{ number }}</button>
        </div>
      </div>
    </div>
  </div>
</template>
