<script setup lang="ts">
import { PRecordCard, PTable } from '@/components/passion'

defineProps<{
  caption: string
  identity: string
  columns: string[]
  rows: { id: string; label: string; cells: string[] }[]
}>()
</script>

<template>
  <PTable class="breakdown-table" :caption="caption">
    <thead><tr>
      <th scope="col">{{ identity }}</th>
      <th v-for="column in columns" :key="column" scope="col" data-align="end">{{ column }}</th>
    </tr></thead>
    <tbody>
      <tr v-for="row in rows" :key="row.id">
        <td dir="auto">{{ row.label }}</td>
        <td v-for="(value, index) in row.cells" :key="index" data-align="end">{{ value }}</td>
      </tr>
    </tbody>
  </PTable>
  <div class="breakdown-records">
    <PRecordCard v-for="row in rows" :key="row.id">
      <template #identity><bdi>{{ row.label }}</bdi></template>
      <template #summary>
        <dl v-for="(value, index) in row.cells" :key="index"><dt>{{ columns[index] }}</dt><dd>{{ value }}</dd></dl>
      </template>
    </PRecordCard>
  </div>
</template>

<style scoped>
.breakdown-table { min-width: 0; }
.breakdown-table td:first-child { min-width: 8rem; max-width: 22rem; overflow-wrap: anywhere; }
.breakdown-table :is(th,td)[data-align=end] { white-space: nowrap; }
.breakdown-records { display: none; gap: var(--p-space-12); }
.breakdown-records dt { font: var(--p-type-caption); color: var(--p-color-text-secondary); }
.breakdown-records dd { font: var(--p-type-body); font-weight: 500; }
.breakdown-records :is(dl, bdi) { min-width: 0; overflow-wrap: anywhere; }
@media (max-width: 760px) {
  .breakdown-table { display: none; }
  .breakdown-records { display: grid; }
}
</style>
