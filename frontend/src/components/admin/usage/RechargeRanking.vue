<template>
  <section class="usage-ranking">
    <div class="ranking-toolbar">
      <p>{{ t('admin.usage.rechargeRanking.subtitle') }} {{ t('admin.usage.rechargeRanking.countDescription') }}</p>
      <div class="ranking-actions">
        <PSelect :model-value="source" :options="sourceChoices" :label="t('admin.usage.rechargeRanking.allSources')" @update:model-value="changeSource" />
        <PSelect :model-value="sortBy" :options="sortChoices" :label="t('common.sortBy')" @update:model-value="changeSort" />
        <PIconButton :icon="sortOrder === 'desc' ? 'arrowDown' : 'arrowUp'" :label="t(sortOrder === 'desc' ? 'admin.usage.rechargeRanking.sortAsc' : 'admin.usage.rechargeRanking.sortDesc')" @click="toggleSortOrder" />
        <PButton data-test="export-recharge" @click="exportCsv"><template #leading><PIcon name="download" /></template>{{ t('admin.usage.rechargeRanking.exportCurrentPage') }}</PButton>
      </div>
    </div>
    <PSpinner v-if="loading" :label="t('common.loading')" />
    <PErrorState retryable v-else-if="error" :title="t('admin.usage.rechargeRanking.loadFailed')" :message="t('common.tryAgain')" :retry-label="t('common.retry')" @retry="load" />
    <template v-else>
      <div class="ranking-summary">
        <PStat :label="t('admin.usage.rechargeRanking.summaryUsers')" :value="String(summary.recharge_users || 0)" />
        <PStat :label="t('admin.usage.rechargeRanking.summaryCount')" :value="String(summary.recharge_count || 0)" />
        <PStat :label="t('admin.usage.rechargeRanking.summaryTotal')" :value="'$' + money(summary.total_amount)" />
        <PStat :label="t('admin.usage.rechargeRanking.summaryOnline')" :value="'$' + money(summary.online_amount)" />
      </div>
      <PEmptyState v-if="!items.length" :title="t('admin.dashboard.noDataAvailable')" illustration="empty" />
      <template v-else>
        <PTable class="ranking-desktop" :caption="t('usage.tabs.rechargeRanking')">
          <thead><tr><th v-for="column in tableColumns" :key="column.key" scope="col">{{ t(column.label) }}</th></tr></thead>
          <tbody><tr v-for="(item, index) in items" :key="item.user_id">
            <td>{{ (page - 1) * pageSize + index + 1 }}</td><td><button class="ranking-user" @click="$emit('select-user', item.user_id, item.email)">{{ item.email || item.username || '#' + item.user_id }}</button></td>
            <td>{{ inviterLabel(item) }}</td><td v-for="column in amountColumns" :key="column.key">{{ '$' + money(item[column.key] as number) }}</td><td>{{ item.recharge_count }}</td><td>{{ item.last_recharged_at ? formatDate(item.last_recharged_at) : '-' }}</td>
          </tr></tbody>
        </PTable>
        <div class="ranking-mobile">
          <PRecordCard v-for="(item, index) in items" :key="item.user_id">
            <template #identity><button class="ranking-user" @click="$emit('select-user', item.user_id, item.email)">{{ item.email || item.username || '#' + item.user_id }}</button></template>
            <template #status><PBadge tone="neutral">{{ '#' + ((page - 1) * pageSize + index + 1) }}</PBadge></template>
            <template #summary><dl class="ranking-detail"><div><dt>{{ t('admin.usage.rechargeRanking.columns.total') }}</dt><dd class="ranking-amount">{{ '$' + money(item.total_amount) }}</dd></div><div><dt>{{ t('admin.usage.rechargeRanking.columns.last') }}</dt><dd>{{ item.last_recharged_at ? formatDate(item.last_recharged_at) : '-' }}</dd></div></dl></template>
            <template #details><details><summary>{{ t('common.details') }}</summary><dl class="ranking-detail"><div v-for="column in mobileColumns" :key="column.key"><dt>{{ t(column.label) }}</dt><dd>{{ mobileValue(item, column) }}</dd></div></dl></details></template>
          </PRecordCard>
        </div>
      </template>
      <PPagination v-if="total > 0" :page="page" :total="total" :page-size="pageSize" :label="t('usage.tabs.rechargeRanking')" :previous-label="t('pagination.previous')" :next-label="t('pagination.next')" @update:page="setPage" />
    </template>
  </section>
</template><script setup lang="ts">
import { ref, watch, computed } from "vue";
import { useI18n } from "vue-i18n";
import { saveAs } from "file-saver";
import {
  getRechargeRanking,
  type RechargeRankingItem,
  type RechargeRankingParams,
  type RechargeRankingSummary,
} from "@/api/admin/dashboard";
import { PBadge, PButton, PEmptyState, PErrorState, PIcon, PIconButton, PPagination, PRecordCard, PSelect, PSpinner, PStat, PTable } from '@/components/passion';
import { formatDateTime as formatDate } from '@/utils/format';

function csvEscape(value: unknown): string {
  const raw = String(value ?? "");
  const safe = /^[\t\r\n ]*[=+\-@]/.test(raw) ? `'${raw}` : raw;
  return `"${safe.replace(/"/g, '""')}"`;
}

const props = defineProps<{
  startDate: string;
  endDate: string;
  filters: Record<string, unknown>;
}>();
defineEmits<{ (e: "select-user", userId: number, email: string): void }>();
const { t } = useI18n();
const items = ref<RechargeRankingItem[]>([]);
const summary = ref<RechargeRankingSummary>({
  total_amount: 0,
  online_amount: 0,
  redeem_amount: 0,
  affiliate_amount: 0,
  admin_amount: 0,
  reward_amount: 0,
  refund_amount: 0,
  other_amount: 0,
  recharge_count: 0,
  recharge_users: 0,
});
const loading = ref(false);
const error = ref(false);
const total = ref(0);
const page = ref(1);
const pageSize = ref(50);
const sortBy = ref("total_amount");
const sortOrder = ref<"asc" | "desc">("desc");
const source = ref("");
let sequence = 0;
const sourceOptions = [
  { value: "online", label: "admin.usage.rechargeRanking.sources.online" },
  { value: "redeem", label: "admin.usage.rechargeRanking.sources.redeem" },
  {
    value: "affiliate",
    label: "admin.usage.rechargeRanking.sources.affiliate",
  },
  { value: "admin", label: "admin.usage.rechargeRanking.sources.admin" },
  { value: "reward", label: "admin.usage.rechargeRanking.sources.reward" },
  { value: "refund", label: "admin.usage.rechargeRanking.sources.refund" },
  { value: "other", label: "admin.usage.rechargeRanking.sources.other" },
];
const amountColumns: Array<{
  key: keyof RechargeRankingItem & string;
  label: string;
}> = [
  { key: "total_amount", label: "admin.usage.rechargeRanking.columns.total" },
  { key: "online_amount", label: "admin.usage.rechargeRanking.columns.online" },
  { key: "redeem_amount", label: "admin.usage.rechargeRanking.columns.redeem" },
  {
    key: "affiliate_amount",
    label: "admin.usage.rechargeRanking.columns.affiliate",
  },
  { key: "admin_amount", label: "admin.usage.rechargeRanking.columns.admin" },
  { key: "reward_amount", label: "admin.usage.rechargeRanking.columns.reward" },
  { key: "refund_amount", label: "admin.usage.rechargeRanking.columns.refund" },
  { key: "other_amount", label: "admin.usage.rechargeRanking.columns.other" },
];
const tableColumns = [
  { key: "rank", label: "admin.usage.rechargeRanking.columns.rank" },
  { key: "user", label: "admin.usage.rechargeRanking.columns.user" },
  { key: "inviter", label: "admin.usage.rechargeRanking.columns.inviter" },
  ...amountColumns,
  { key: "recharge_count", label: "admin.usage.rechargeRanking.columns.count" },
  {
    key: "last_recharged_at",
    label: "admin.usage.rechargeRanking.columns.last",
  },
];
const mobileColumns: Array<{ key: string; label: string; amount: boolean }> = (
  [
    ...amountColumns.slice(1),
    {
      key: "inviter",
      label: "admin.usage.rechargeRanking.columns.inviter",
    },
    {
      key: "recharge_count",
      label: "admin.usage.rechargeRanking.columns.count",
    },
  ] as Array<{ key: string; label: string }>)
  .map((column) => ({ ...column, amount: column.key !== "recharge_count" && column.key !== "inviter" }));
const sourceChoices = computed(() => [{ value: '', label: t('admin.usage.rechargeRanking.allSources') }, ...sourceOptions.map(option => ({ value: option.value, label: t(option.label) }))]);
const sortChoices = computed(() => ['total_amount', 'recharge_count', 'last_recharged_at'].map(value => ({ value, label: t('admin.usage.rechargeRanking.columns.' + ({ total_amount: 'total', recharge_count: 'count', last_recharged_at: 'last' }[value])) })));
const changeSource = (value: string | null) => { source.value = value as typeof source.value || ''; reloadFirstPage(); };
const changeSort = (value: string | null) => { if (value && sortChoices.value.some(option => option.value === value)) { sortBy.value = value as typeof sortBy.value; reloadFirstPage(); } };
const money = (value: number | undefined) => Number(value || 0).toFixed(2);
const mobileValue = (
  item: RechargeRankingItem,
  column: { key: string; amount: boolean },
): string => {
  if (column.key === "inviter") return inviterLabel(item);
  const value = item[column.key as keyof RechargeRankingItem];
  return column.amount ? `$${money(value as number)}` : String(value ?? "-");
};
const inviterLabel = (item: RechargeRankingItem): string => {
  const id = item.inviter_id;
  if (id === null || id === undefined || !id) return t("admin.usage.rechargeRanking.unbound");
  const identity = item.inviter_email || item.inviter_username;
  return identity ? `${identity} (#${id})` : `#${id}`;
};
const reloadFirstPage = () => {
  page.value = 1;
  load();
};
const toggleSortOrder = () => {
  sortOrder.value = sortOrder.value === "desc" ? "asc" : "desc";
  reloadFirstPage();
};
const setPage = (value: number) => {
  page.value = value;
  load();
};
const load = async () => {
  const current = ++sequence;
  loading.value = true;
  error.value = false;
  try {
    const params: RechargeRankingParams = {
      start_date: props.startDate,
      end_date: props.endDate,
      ...props.filters,
      source: source.value || undefined,
      sort_by: sortBy.value,
      sort_order: sortOrder.value,
      page: page.value,
      page_size: pageSize.value,
    };
    const response = await getRechargeRanking(params);
    if (current !== sequence) return;
    items.value = response.items || [];
    total.value = response.total || 0;
    if (response.summary) summary.value = response.summary;
  } catch {
    if (current === sequence) {
      error.value = true;
      items.value = [];
    }
  } finally {
    if (current === sequence) loading.value = false;
  }
};
const exportCsv = () => {
  const rows = [
    [
      "用户",
      t("admin.usage.rechargeRanking.columns.inviterId"),
      t("admin.usage.rechargeRanking.columns.inviterEmail"),
      t("admin.usage.rechargeRanking.columns.inviterUsername"),
      "总充值",
      "在线充值",
      "兑换码",
      "邀请返利",
      "管理员调整",
      "活动奖励",
      "退款",
      "其他",
      "次数",
      "最后充值时间",
    ],
    ...items.value.map((item) => [
      item.email || item.username || `User #${item.user_id}`,
      item.inviter_id ?? "",
      item.inviter_email || "",
      item.inviter_username || "",
      item.total_amount,
      item.online_amount,
      item.redeem_amount,
      item.affiliate_amount,
      item.admin_amount,
      item.reward_amount,
      item.refund_amount,
      item.other_amount,
      item.recharge_count,
      item.last_recharged_at || "",
    ]),
  ];
  saveAs(
    new Blob(
      ["\ufeff" + rows.map((row) => row.map(csvEscape).join(",")).join("\r\n")],
      { type: "text/csv;charset=utf-8" },
    ),
    "recharge-ranking.csv",
  );
};
watch(
  () => [props.startDate, props.endDate, JSON.stringify(props.filters)],
  reloadFirstPage,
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
