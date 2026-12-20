<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { PBadge, PChartFrame, PIcon, PSegmentedControl } from '@/components/passion'
import ModelIcon from '@/components/common/ModelIcon.vue'

const { t, locale } = useI18n()
const metrics = ['requests', 'tokens', 'cost'] as const
type Metric = typeof metrics[number]
const metric = ref<Metric>('requests')
const options = computed(() => metrics.map(value => ({ value, label: t(`home.entry.${value}`) })))
// Local examples only. Each metric and breakdown is derived from the same fixture.
const sample = [
  { model: 'GPT', tokens: 984, cents: 0.35, days: [104, 173, 148, 182, 191, 131, 167, 224, 185, 241, 289, 253, 279, 344] },
  { model: 'Claude', tokens: 1360, cents: 0.82, days: [92, 81, 103, 116, 95, 98, 89, 134, 129, 158, 143, 111, 155, 171] },
  { model: 'Gemini', tokens: 746, cents: 0.14, days: [62, 56, 68, 51, 92, 95, 73, 112, 78, 114, 94, 132, 145, 153] }
]
const sum = (values: number[]) => values.reduce((total, value) => total + value, 0)
const data = computed(() => sample.map(item => {
  const rate = { requests: 1, tokens: item.tokens, cost: item.cents / 100 }[metric.value]
  const values = item.days.map(value => value * rate)
  return { model: item.model, values, total: sum(values) }
}))
const total = computed(() => sum(data.value.map(row => row.total)))
const days = computed(() => sample[0].days.map((_, index) => {
  const parts = data.value.map(row => row.values[index])
  const day = new Date()
  day.setDate(day.getDate() - sample[0].days.length + index + 1)
  return { date: `${day.getMonth() + 1}/${day.getDate()}`, parts, value: sum(parts) }
}))
const peak = computed(() => Math.max(...days.value.map(day => day.value)))
const format = (value: number) => metric.value === 'cost' ? `$${value.toFixed(2)}` : value.toLocaleString(locale.value)
</script>

<template>
  <section id="preview" class="preview" :aria-label="t('home.entry.preview')">
    <header>
      <PIcon name="chartBar" />
      <span>{{ t('home.entry.preview') }}</span>
      <PBadge>{{ t('home.entry.demo') }}</PBadge>
      <PSegmentedControl v-model="metric" :options="options" :label="t('home.entry.trend')" />
    </header>
    <div class="sample-body">
      <PChartFrame :title="t(`home.entry.${metric}`)" :range="t('home.entry.period')">
        <template #chart>
          <strong aria-live="polite">{{ format(total) }}</strong>
          <div class="plot" aria-hidden="true">
            <div v-for="(day, i) of days" :key="day.date" class="column" :title="`${day.date} · ${format(day.value)}`">
              <i v-for="(part, index) in day.parts" :key="index" :style="{ height: `${part / peak * 100}%` }" />
              <span v-if="i % 3 === 0">{{ day.date }}</span>
            </div>
          </div>
        </template>
        <template #fallback>
          <ul class="p-visually-hidden"><li v-for="day of days" :key="day.date">{{ day.date }} · {{ format(day.value) }}</li></ul>
        </template>
      </PChartFrame>
      <div class="breakdown">
        <h2>{{ t('home.entry.models') }}</h2>
        <div v-for="row in data" :key="row.model" class="model-row">
          <ModelIcon :model="row.model.toLowerCase()" size="20px" aria-hidden="true" />
          <span>{{ row.model }}</span><b>{{ format(row.total) }}</b>
          <div class="track"><i :style="{ width: `${row.total / total * 100}%` }" /></div>
        </div>
      </div>
    </div>
  </section>
</template>

<style scoped>
.preview {
  --series-a: var(--p-color-chart1);
  --series-b: color-mix(in srgb, var(--p-color-chart3) 76%, var(--p-color-surface));
  --series-c: color-mix(in srgb, var(--p-color-chart2) 56%, var(--p-color-surface));
  position: relative;
  background: var(--p-color-surface);
  border: 1px solid var(--p-color-border-subtle);
  border-radius: var(--p-radius-surface);
  overflow: hidden;
}
header { display: flex; align-items: center; gap: var(--p-space-8); padding: var(--p-space-12) var(--p-space-24); border-bottom: 1px solid var(--p-color-border-subtle); font-weight: 600; }
header :deep(.p-icon) { color: var(--p-color-brand); }
header :deep(.p-segment) { margin-inline-start: auto; }
.sample-body { display: grid; grid-template-columns: minmax(0, 2fr) minmax(260px, 1fr); }
.sample-body > * { min-width: 0; padding: var(--p-space-24); }
.sample-body :deep(figcaption) { justify-content: space-between; }
.sample-body :deep(h2) { font: var(--p-type-body); font-weight: 500; }
strong { display: block; font: var(--p-type-metric); margin-block: 4px 20px; }
.plot { position: relative; display: flex; gap: 2%; height: 136px; margin: 0 0 var(--p-space-24); border-block: 1px dashed var(--p-color-border-subtle); }
.plot::before { content: ''; position: absolute; inset: 50% 0 auto; border-top: 1px dashed var(--p-color-border-subtle); }
.column { flex: 1; position: relative; display: flex; flex-direction: column-reverse; }
.column span { position: absolute; top: calc(100% + 6px); left: 50%; transform: translateX(-50%); color: var(--p-color-text-secondary); font: var(--p-type-caption); white-space: nowrap; }
i { display: block; background: var(--series-a); }
.column i:nth-child(2), .model-row:nth-of-type(2) i { background: var(--series-b); }
.column i:nth-child(3), .model-row:nth-of-type(3) i { background: var(--series-c); border-radius: 3px 3px 0 0; }
.breakdown { border-inline-start: 1px solid var(--p-color-border-subtle); display: grid; align-content: space-between; gap: var(--p-space-20); }
.model-row { display: grid; align-items: center; grid-template-columns: auto 1fr auto; gap: var(--p-space-8); }
.model-row b { font-weight: 500; }
.model-row:first-of-type :deep(path) { fill: var(--p-color-text); }
.track { grid-column: 1/-1; background: var(--p-color-surface-muted); border-radius: var(--p-radius-small); overflow: hidden; }
.track i { height: 6px; }
@media (max-width: 759px) {
  header { flex-wrap: wrap; padding: var(--p-space-16); gap: var(--p-space-12); }
  header :deep(.p-segment) { width: 100%; }
  header :deep(.p-segment span) { padding-inline: 2px; text-align: center; font: var(--p-type-caption); }
  .sample-body { display: block; }
  .sample-body > * { padding: var(--p-space-16); }
  .column:first-child span { left: 0; transform: none; }
  .breakdown { border-inline-start: none; border-top: 1px solid var(--p-color-border-subtle); gap: var(--p-space-12); }
}
@media (prefers-reduced-motion: no-preference) {
  i { transition: height var(--p-motion-theme), width var(--p-motion-theme); }
}
</style>
