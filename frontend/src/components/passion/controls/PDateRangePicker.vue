<script setup lang="ts">
import { computed, nextTick, ref, useId, watch } from 'vue'
import { useEventListener } from '@vueuse/core'
import { civilDate, todayIn, validDay, type DateRange, type DateRangePreset } from './dateRange'
import PButton from './PButton.vue'
import PIcon from './PIcon.vue'
import PIconButton from './PIconButton.vue'
import PInput from './PInput.vue'
import RangeCalendar from './RangeCalendar.vue'
import './dateRange.css'

const props = withDefaults(defineProps<{
  modelValue: DateRange | null; label: string; timezone: string; locale?: string
  presets?: DateRangePreset[]; min?: string; max?: string; clearable?: boolean; disabled?: boolean; readonly?: boolean
  startLabel?: string; endLabel?: string; previousLabel?: string; nextLabel?: string; calendarLabel?: string
  applyLabel: string; cancelLabel: string; clearLabel?: string; invalidLabel?: string
}>(), {
  presets: () => [], locale: 'en-US', min: '0001-01-01', max: '9999-12-31', clearable: true,
  startLabel: 'Start', endLabel: 'End', previousLabel: 'Previous month', nextLabel: 'Next month', calendarLabel: 'Calendar',
  invalidLabel: 'Enter a valid date range.', clearLabel: 'Clear',
})
const emit = defineEmits<{
  'update:modelValue': [value: DateRange | null]; apply: [value: DateRange, preset: string | null]; clear: []; open: []
}>()
const uid = useId()
const root = ref<HTMLElement>()
const panel = ref<HTMLElement>()
const calendar = ref<InstanceType<typeof RangeCalendar>>()
const trigger = ref<HTMLButtonElement>()
const opener = ref<HTMLButtonElement>()
const mobile = ref(false)
const surface = ref<'presets' | 'calendar' | null>(null)
const today = ref('')
const draft = ref<DateRange>({ start: '', end: '' })
const selecting = ref(false)
const chosen = ref<string | null>(null)
const valid = ({ start, end }: DateRange) => validDay(start) && validDay(end) && start >= props.min && end <= props.max && start <= end
const canApply = computed(() => valid(draft.value))
const invalid = computed(() => !selecting.value && !canApply.value && !!(draft.value.start || draft.value.end))
const matching = (range: DateRange | null) => props.presets.find(({ value }) => range?.start === value.start && range.end === value.end)
const display = computed(() => {
  const range = props.modelValue
  const preset = matching(range)
  if (preset) return preset.label
  if (!range || !validDay(range.start) || !validDay(range.end)) return props.label
  const formatter = new Intl.DateTimeFormat(props.locale, { month: 'short', day: 'numeric', timeZone: 'UTC',
    year: range.start.slice(0, 4) === range.end.slice(0, 4) ? undefined : 'numeric' })
  return [...new Set([range.start, range.end])].map(day => formatter.format(civilDate(day))).join(' - ')
})
const accessibleLabel = computed(() => [props.label, props.modelValue?.start, props.modelValue?.end].filter(Boolean).join(' '))

function close(restore = true) {
  if (!surface.value) return
  if (mobile.value) (panel.value as HTMLDialogElement)?.close?.()
  else if (panel.value?.isConnected) panel.value.hidePopover?.()
  surface.value = null
  if (restore) opener.value?.focus({ preventScroll: true })
}
function toggle(event: MouseEvent, view: 'presets' | 'calendar') {
  if (props.disabled || props.readonly) return
  if (surface.value === view) return close()
  opener.value = event.currentTarget as HTMLButtonElement
  if (!surface.value) {
    emit('open')
    mobile.value = window.innerWidth < 640
    today.value = todayIn(props.timezone)
    draft.value = props.modelValue ? { ...props.modelValue } : { start: '', end: '' }
    chosen.value = null
    selecting.value = false
  }
  surface.value = view
}
function preset(item: DateRangePreset) {
  draft.value = { ...item.value }
  chosen.value = item.key
  selecting.value = false
}
function edit() {
  chosen.value = null
  selecting.value = false
}
function pick(day: string) {
  chosen.value = null
  if (!selecting.value) draft.value = { start: day, end: '' }
  else {
    const start = draft.value.start
    draft.value = day < start ? { start: day, end: start } : { start, end: day }
  }
  selecting.value = !selecting.value
}
function apply() {
  if (!surface.value || !canApply.value || props.disabled || props.readonly) return
  const value = { ...draft.value }
  const key = chosen.value ?? matching(value)?.key ?? null
  close()
  emit('update:modelValue', value)
  emit('apply', value, key)
}
function clear() {
  close()
  emit('update:modelValue', null)
  emit('clear')
}
function position() {
  if (!panel.value || !root.value) return
  if ((window.innerWidth < 640) !== mobile.value) return close()
  const viewport = window.visualViewport
  const top = viewport?.offsetTop ?? 0
  const left = viewport?.offsetLeft ?? 0
  const width = viewport?.width ?? window.innerWidth
  const height = viewport?.height ?? window.innerHeight
  if (mobile.value) {
    Object.assign(panel.value.style, { top: `${top}px`, height: `${height}px` })
    return
  }
  const rect = root.value.getBoundingClientRect()
  if (rect.height && (rect.bottom < top || rect.top > top + height)) return close(false)
  const size = Math.min(window.matchMedia?.('(pointer: coarse)').matches ? 336 : 280, width - 16)
  panel.value.style.width = `${size}px`
  const below = top + height - rect.bottom - 14
  const above = rect.top - top - 14
  const natural = panel.value.firstElementChild?.scrollHeight ?? panel.value.scrollHeight
  const flip = below < natural && above > below
  const panelHeight = Math.min(height - 16, natural + 2)
  const beside = panelHeight > Math.max(above, below) && (left + width - rect.right >= size + 14 || rect.left - left >= size + 14)
  const x = beside ? (left + width - rect.right >= size + 14 ? rect.right + 6 : rect.left - size - 6) : rect.left
  const preferred = beside ? rect.top : flip ? rect.top - 6 - panelHeight : rect.bottom + 6
  Object.assign(panel.value.style, {
    maxHeight: `${height - 16}px`,
    top: `${Math.max(top + 8, Math.min(preferred, top + height - panelHeight - 8))}px`,
    left: `${Math.max(left + 8, Math.min(x, left + width - size - 8))}px`,
  })
}
watch(surface, (view, previous, cleanup) => {
  if (!view || !panel.value) return
  const element = panel.value
  if (!previous && element.isConnected) {
    if (mobile.value) {
      const dialog = element as HTMLDialogElement
      if (typeof dialog.showModal === 'function') dialog.showModal()
      else dialog.open = true
    }
    else element.showPopover?.()
  }
  position()
  if (view === 'calendar') calendar.value?.focus()
  else (element.querySelector<HTMLElement>('[aria-pressed=true]:enabled') ?? element.querySelector<HTMLElement>('.date-picker-preset:enabled'))?.focus({ preventScroll: true })
  const outside = (e: Event) => {
    if (e.target instanceof Node && !root.value?.contains(e.target)) close(false)
  }
  const stops = [
    useEventListener(document, ['click', 'focusin'], outside, true),
    useEventListener(document, 'keydown', e => {
      if (e.key !== 'Escape') return
      e.preventDefault()
      e.stopPropagation()
      close()
    }, true),
    useEventListener(window, 'resize', position),
    useEventListener(document, 'scroll', e => { if (!element.contains(e.target as Node)) position() }, true),
  ]
  if (window.visualViewport) stops.push(useEventListener(window.visualViewport, ['resize', 'scroll'], position))
  cleanup(() => stops.forEach(stop => stop()))
}, { flush: 'post' })
watch([() => props.disabled, () => props.readonly, () => props.modelValue?.start, () => props.modelValue?.end], () => close(false))
watch([invalid, () => draft.value.end], () => { if (surface.value) void nextTick(position) })
defineExpose({ focus: () => trigger.value?.focus() })
</script>

<template>
  <div ref="root" class="p-range">
    <button ref="trigger" type="button" class="date-picker-trigger" :aria-label="accessibleLabel" :title="accessibleLabel"
      :disabled="disabled" :aria-disabled="readonly" aria-haspopup="dialog" :aria-expanded="surface === (presets.length ? 'presets' : 'calendar')"
      :aria-controls="surface ? uid : undefined" @click="toggle($event, presets.length ? 'presets' : 'calendar')">
      <PIcon v-if="!presets.length" name="calendar" size="small" />
      <span class="date-picker-value">{{ display }}</span><PIcon name="chevronDown" size="small" />
    </button>
    <button v-if="presets.length" type="button" class="p-range-calendar-trigger" :title="calendarLabel" :aria-label="`${calendarLabel} ${accessibleLabel}`"
      :disabled="disabled" :aria-disabled="readonly" aria-haspopup="dialog" :aria-expanded="surface === 'calendar'" :aria-controls="surface ? uid : undefined"
      @click="toggle($event, 'calendar')"><PIcon name="calendar" size="small" /></button>
    <component :is="mobile ? 'dialog' : 'div'" v-if="surface" :id="uid" ref="panel" role="dialog" :aria-label="label"
      :popover="mobile ? undefined : 'manual'" :aria-modal="mobile || undefined" :data-test="mobile ? 'date-picker-backdrop' : undefined"
      class="p-range-layer" :class="{ 'p-range-backdrop': mobile }" @click.self="close()" @cancel.prevent="close()">
      <div class="p-range-panel passion-date-picker" :class="mobile ? 'date-picker-mobile-sheet' : 'date-picker-dropdown'"
        :data-theme="$attrs['data-theme']" :data-palette="$attrs['data-palette']" data-test="date-picker-sheet" @click.stop>
        <div v-if="mobile" class="p-range-heading"><span>{{ label }}</span><PIconButton icon="x" :label="cancelLabel" @click="close()" /></div>
        <div class="p-range-options">
          <RangeCalendar v-if="surface === 'calendar'" ref="calendar" :range="draft" :selecting="selecting" :locale="locale"
            :min="min" :max="max" :today="today" :previous-label="previousLabel" :next-label="nextLabel" @pick="pick" />
          <div v-else class="p-range-presets">
            <button v-for="item in presets" :key="item.key" type="button" class="date-picker-preset" :disabled="!valid(item.value)"
              :aria-pressed="(chosen ?? matching(draft)?.key) === item.key" @click="preset(item)">
              {{ item.label }}<PIcon v-if="(chosen ?? matching(draft)?.key) === item.key" name="check" size="small" />
            </button>
          </div>
        </div>
        <div class="p-range-fields">
          <label>{{ startLabel }}<PInput v-model="draft.start" type="date" :min="min" :max="max" :aria-invalid="invalid"
            :aria-describedby="invalid ? `${uid}-error` : undefined" @input="edit" @keydown.enter.prevent="apply" /></label>
          <label>{{ endLabel }}<PInput v-model="draft.end" type="date" :min="min" :max="max" :aria-invalid="invalid"
            :aria-describedby="invalid ? `${uid}-error` : undefined" @input="edit" @keydown.enter.prevent="apply" /></label>
          <span v-if="invalid" :id="`${uid}-error`" role="alert" class="p-danger">{{ invalidLabel }}</span>
          <PButton size="compact" class="date-picker-apply" :disabled="!canApply" @click="apply">{{ applyLabel }}<span aria-hidden="true">&#8629;</span></PButton>
          <div class="p-range-footer"><PButton v-if="clearable" size="compact" variant="ghost" @click="clear">{{ clearLabel }}</PButton>
            <span>{{ timezone }}</span><PButton v-if="!mobile" size="compact" variant="ghost" @click="close()">{{ cancelLabel }}</PButton></div>
        </div>
      </div>
    </component>
  </div>
</template>
