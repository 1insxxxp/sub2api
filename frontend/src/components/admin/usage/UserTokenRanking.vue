<template>
  <section class="usage-ranking">
    <div class="ranking-toolbar">
      <p>{{ t('admin.usage.tokenRanking.subtitle') }}</p>
      <div class="ranking-actions">
        <PSelect :model-value="sortBy" :options="sortOptions" :label="t('common.sortBy')" @update:model-value="changeSort" />
        <PIconButton :icon="sortOrder === 'desc' ? 'arrowDown' : 'arrowUp'" :label="t(sortOrder === 'desc' ? 'admin.usage.rechargeRanking.sortAsc' : 'admin.usage.rechargeRanking.sortDesc')" @click="setSort(sortBy)" />
      </div>
    </div>
    <PErrorState retryable v-if="error" :title="t('admin.usage.tokenRanking.loadFailed')" :message="t('common.tryAgain')" :retry-label="t('common.retry')" @retry="load" />
    <PSpinner v-else-if="loading" :label="t('common.loading')" />
    <template v-else>
      <div class="ranking-summary">
        <PStat :label="t('admin.usage.tokenRanking.summaryUsers')" :value="summary.users.toLocaleString()" />
        <PStat :label="t('admin.usage.tokenRanking.summaryRequests')" :value="summary.requests.toLocaleString()" />
        <PStat :label="t('admin.usage.tokenRanking.summaryTokens')" :value="fmtTokens(summary.total_tokens)" />
        <PStat :label="t('admin.usage.tokenRanking.summaryCost')" :value="'$' + fmtCost(summary.balance_deducted)" />
      </div>
      <PEmptyState v-if="!items.length" :title="t('admin.dashboard.noDataAvailable')" illustration="empty" />
      <template v-else>
        <PTable class="ranking-desktop" :caption="t('usage.tabs.ranking')">
          <thead><tr>
            <th scope="col">#</th><th scope="col">{{ t('admin.usage.tokenRanking.columns.user') }}</th>
            <th v-for="column in sortableColumns" :key="column.key" scope="col" :aria-sort="sortBy === column.key ? (sortOrder === 'desc' ? 'descending' : 'ascending') : 'none'">
              <button class="ranking-sort" :data-sort="column.key" @click="setSort(column.key)">{{ t(column.label) }}<PIcon v-if="sortBy === column.key" :name="sortOrder === 'desc' ? 'arrowDown' : 'arrowUp'" size="small" /></button>
            </th>
            <th scope="col">{{ t('admin.usage.tokenRanking.columns.balance') }}</th><th scope="col">{{ t('admin.usage.tokenRanking.columns.lastRequest') }}</th>
          </tr></thead>
          <tbody><tr v-for="(item, index) in items" :key="item.user_id">
            <td>{{ (page - 1) * pageSize + index + 1 }}</td>
            <td><button class="ranking-user" @click="$emit('select-user', item.user_id, item.email)">{{ item.email || '#' + item.user_id }}</button></td>
            <td>{{ item.requests.toLocaleString() }}</td><td>{{ fmtTokens(item.input_tokens) }}</td><td>{{ fmtTokens(item.output_tokens) }}</td><td>{{ fmtTokens(item.total_tokens) }}</td>
            <td class="ranking-amount">{{ '$' + fmtCost(item.balance_deducted) }}</td><td>{{ '$' + fmtCost(item.balance) }}</td><td>{{ formatDateTime(item.last_request_at) }}</td>
          </tr></tbody>
        </PTable>
        <div class="ranking-mobile">
          <PRecordCard v-for="(item, index) in items" :key="item.user_id">
            <template #identity><button class="ranking-user" @click="$emit('select-user', item.user_id, item.email)">{{ item.email || '#' + item.user_id }}</button></template>
            <template #status><PBadge tone="neutral">{{ '#' + ((page - 1) * pageSize + index + 1) }}</PBadge></template>
            <template #summary><dl class="ranking-detail"><div><dt>{{ t('admin.usage.tokenRanking.columns.cost') }}</dt><dd class="ranking-amount">{{ '$' + fmtCost(item.balance_deducted) }}</dd></div><div><dt>{{ t('admin.usage.tokenRanking.columns.totalTokens') }}</dt><dd>{{ fmtTokens(item.total_tokens) }}</dd></div></dl></template>
            <template #details><details><summary>{{ t('common.details') }}</summary><dl class="ranking-detail"><div v-for="column in sortableColumns.filter(c => c.key !== 'balance_deducted' && c.key !== 'total_tokens')" :key="column.key"><dt>{{ t(column.label) }}</dt><dd>{{ column.key === 'requests' ? item.requests.toLocaleString() : fmtTokens(Number(item[column.key as keyof typeof item])) }}</dd></div><div><dt>{{ t('admin.usage.tokenRanking.columns.balance') }}</dt><dd>{{ '$' + fmtCost(item.balance) }}</dd></div><div><dt>{{ t('admin.usage.tokenRanking.columns.lastRequest') }}</dt><dd>{{ formatDateTime(item.last_request_at) }}</dd></div></dl></details></template>
          </PRecordCard>
        </div>
      </template>
      <PPagination v-if="total > 0" :page="page" :total="total" :page-size="pageSize" :page-size-options="[20, 50, 100]" :label="t('usage.tabs.ranking')" :previous-label="t('pagination.previous')" :next-label="t('pagination.next')" :size-label="t('pagination.perPage')" @update:page="setPage" @update:page-size="changePageSize" />
    </template>
  </section>
</template><script setup lang="ts">
import { ref, watch } from "vue";
import { useI18n } from "vue-i18n";
import {
  getUserBreakdown,
  type UserBreakdownParams,
  type UserBreakdownResponse,
} from "@/api/admin/dashboard";
import {
  formatCompactNumber,
  formatCostFixed,
  formatDateTime as formatDate,
} from "@/utils/format";
import type { UserBreakdownItem } from "@/types";
import { PBadge, PEmptyState, PErrorState, PIcon, PIconButton, PPagination, PRecordCard, PSelect, PSpinner, PStat, PTable } from '@/components/passion';
import { computed } from 'vue';
const props = defineProps<{
  startDate: string;
  endDate: string;
  filters: Record<string, unknown>;
  model?: string;
}>();
defineEmits<{ (e: "select-user", userId: number, email: string): void }>();
const { t } = useI18n();
type SortKey = NonNullable<UserBreakdownParams["sort_by"]>;
const sortableColumns: { key: SortKey; label: string }[] = [
  { key: "requests", label: "admin.usage.tokenRanking.columns.requests" },
  {
    key: "input_tokens",
    label: "admin.usage.tokenRanking.columns.inputTokens",
  },
  {
    key: "output_tokens",
    label: "admin.usage.tokenRanking.columns.outputTokens",
  },
  {
    key: "total_tokens",
    label: "admin.usage.tokenRanking.columns.totalTokens",
  },
  { key: "balance_deducted", label: "admin.usage.tokenRanking.columns.cost" },
];
const sortOptions = computed(() => sortableColumns.map(column => ({ value: column.key, label: t(column.label) })));
const changeSort = (key: SortKey | null) => { if (key && key !== sortBy.value) setSort(key); };
const items = ref<UserBreakdownItem[]>([]);
const loading = ref(false);
const error = ref(false);
const sortBy = ref<SortKey>("balance_deducted");
const sortOrder = ref<"asc" | "desc">("desc");
const page = ref(1);
const pageSize = ref(50);
const total = ref(0);
const summary = ref({
  users: 0,
  requests: 0,
  total_tokens: 0,
  balance_deducted: 0,
});
let seq = 0;
const fmtTokens = (v: number) => formatCompactNumber(v || 0);
const fmtCost = (v: number | undefined) => formatCostFixed(v || 0, 2);
const formatDateTime = (v?: string | null) => (v ? formatDate(v) : "-");
const setSort = (key: SortKey) => {
  if (sortBy.value === key)
    sortOrder.value = sortOrder.value === "desc" ? "asc" : "desc";
  else {
    sortBy.value = key;
    sortOrder.value = "desc";
  }
  page.value = 1;
  load();
};
const setPage = (v: number) => {
  page.value = v;
  load();
};
const changePageSize = (v: number) => {
  pageSize.value = Number(v) || 50;
  page.value = 1;
  load();
};
const load = async () => {
  const current = ++seq;
  loading.value = true;
  error.value = false;
  try {
    const params: UserBreakdownParams = {
      ...props.filters,
      start_date: props.startDate,
      end_date: props.endDate,
      sort_by: sortBy.value,
      sort_order: sortOrder.value,
      page: page.value,
      page_size: pageSize.value,
    };
    if (props.model) params.model = props.model;
    const res: UserBreakdownResponse = await getUserBreakdown(params);
    if (current !== seq) return;
    items.value = res.users || [];
    total.value = Number(res.total ?? res.users?.length ?? 0);
    summary.value = {
      ...summary.value,
      ...(res.summary || {}),
      users: Number(res.summary?.users ?? res.total ?? res.users?.length ?? 0),
    };
  } catch {
    if (current === seq) {
      items.value = [];
      error.value = true;
    }
  } finally {
    if (current === seq) loading.value = false;
  }
};
watch(
  () => [
    props.startDate,
    props.endDate,
    props.model,
    JSON.stringify(props.filters),
  ],
  () => {
    page.value = 1;
    load();
  },
  { immediate: true },
);
defineExpose({ reload: load });
</script>

<style scoped>
.usage-ranking { min-width: 0; }
.ranking-toolbar { display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: var(--p-space-12); padding-block: var(--p-space-16); }
.ranking-toolbar p { margin: 0; min-width: 0; flex: 1 1 240px; color: var(--p-color-text-secondary); font: var(--p-type-caption); }
.ranking-actions { display: flex; flex-wrap: wrap; align-items: center; gap: var(--p-space-8); min-width: 0; }
.ranking-actions > .p-select { min-width: 0; width: 150px; }
.ranking-summary { display: grid; grid-template-columns: repeat(4, minmax(0, 1fr)); gap: var(--p-space-16); padding-block: var(--p-space-16) var(--p-space-24); border-bottom: 1px solid var(--p-color-border-subtle); }
.ranking-summary :deep(dd) { font-size: 22px; overflow-wrap: anywhere; }
.ranking-user { padding: 0; border: 0; background: none; color: var(--p-color-brand); font: inherit; text-align: start; overflow-wrap: anywhere; cursor: pointer; }
.ranking-user:focus-visible, .ranking-sort:focus-visible { outline: 2px solid var(--p-color-focus); outline-offset: 3px; }
.ranking-sort { display: inline-flex; align-items: center; gap: 4px; background: none; border: 0; padding: 4px 0; color: inherit; font: inherit; cursor: pointer; }
.ranking-desktop { padding-block: var(--p-space-16); }
.ranking-desktop :deep(table) { min-width: 900px; }
.ranking-desktop :deep(th:not(:nth-child(2))), .ranking-desktop :deep(td:not(:nth-child(2))) { text-align: end; }
.ranking-desktop :deep(th:first-child), .ranking-desktop :deep(td:first-child) { text-align: start; }
.ranking-mobile { display: none; }
.ranking-detail { display: grid; grid-template-columns: minmax(0, 1fr) minmax(0, 1fr); gap: 8px 16px; margin: 0; width: 100%; }
.ranking-detail > div { min-width: 0; }
.ranking-detail dt { color: var(--p-color-text-secondary); font: var(--p-type-caption); }
.ranking-detail dd { margin: 4px 0 0; overflow-wrap: anywhere; font-variant-numeric: tabular-nums; }
.ranking-mobile details { width: 100%; }
.ranking-mobile summary { min-height: var(--p-size-touch-target); display: flex; align-items: center; color: var(--p-color-text-secondary); cursor: pointer; }
.ranking-amount { font-variant-numeric: tabular-nums; font-weight: 600; }
.usage-ranking > .p-pagination { padding-block: var(--p-space-16); }
@media (max-width: 1023px) { .ranking-desktop { display: none; } .ranking-mobile { display: grid; gap: var(--p-space-12); padding-block: var(--p-space-16); } }
@media (max-width: 639px) { .ranking-summary { grid-template-columns: repeat(2, minmax(0, 1fr)); } .ranking-actions { width: 100%; } .ranking-actions > .p-select { flex: 1; } .ranking-toolbar p { flex-basis: 100%; } }
</style>
