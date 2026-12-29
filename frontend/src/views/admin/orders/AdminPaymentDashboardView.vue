<template>
  <AppLayout>
    <section v-bind="appearance" class="passion-ui payment-overview" :aria-busy="loading">
      <PPageHeader :title="t('nav.paymentDashboard')">
        <template #actions>
          <PSegmentedControl v-model="days" :label="t('payment.admin.dashboardPeriod')" :options="periods" />
          <PIconButton icon="refresh" :label="t('common.refresh')" :loading="loading" @click="loadDashboard" />
        </template>
      </PPageHeader>
      <PSkeleton v-if="loading" :lines="5" height="48px" />
      <PErrorState v-else-if="loadError" role="alert" :title="t('payment.admin.dashboardFailed')"
        :message="loadError" retryable :retry-label="t('common.retry')" @retry="loadDashboard" />
      <template v-else-if="stats">
        <OrderStatsCards :stats="stats" />
        <DailyRevenueChart :data="stats.daily_series || []" />
        <div class="payment-breakdown" data-test="payment-dashboard-breakdown">
          <section class="payment-breakdown-section" aria-labelledby="payment-methods-title">
            <h2 id="payment-methods-title">{{ t('payment.admin.paymentDistribution') }}</h2>
            <PEmptyState v-if="!stats.payment_methods?.length" compact :title="t('payment.admin.noData')" />
            <dl v-else class="payment-list">
              <div v-for="method in stats.payment_methods" :key="method.type" class="payment-row">
                <dt>{{ t('payment.methods.' + method.type, method.type) }} <span class="p-help">({{ method.count }})</span></dt>
                <dd><span v-for="[currency, amount] in sortedAmounts(method.amount)" :key="currency">{{ formatMoney(currency, amount) }}</span></dd>
              </div>
            </dl>
          </section>
          <section class="payment-breakdown-section" aria-labelledby="payment-top-users-title">
            <h2 id="payment-top-users-title">{{ t('payment.admin.topUsers') }}</h2>
            <PEmptyState v-if="!rankings.length" compact :title="t('payment.admin.noData')" />
            <template v-else>
              <div v-for="[currency, users] in rankings" :key="currency" class="payment-ranking-group">
                <h3>{{ currency }}</h3>
                <ol class="payment-list">
                  <li v-for="(user, idx) in users" :key="user.user_id" class="payment-row">
                    <div class="payment-user"><span class="rank" aria-hidden="true">{{ idx + 1 }}</span><span>{{ user.email }}</span></div>
                    <strong>{{ formatMoney(currency, user.amount) }}</strong>
                  </li>
                </ol>
              </div>
            </template>
          </section>
        </div>
      </template>
    </section>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, ref, watch, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { adminPaymentAPI } from '@/api/admin/payment'
import { extractI18nErrorMessage } from '@/utils/apiError'
import type { CurrencyAmounts, DashboardStats, TopUserPaymentStats } from '@/types/payment'
import AppLayout from '@/components/layout/AppLayout.vue'
import { PEmptyState, PErrorState, PIconButton, PPageHeader, PSegmentedControl, PSkeleton } from '@/components/passion'
import OrderStatsCards from '@/components/admin/payment/OrderStatsCards.vue'
import DailyRevenueChart from '@/components/admin/payment/DailyRevenueChart.vue'
import { usePassionAppearance } from '@/composables/usePassionAppearance'

const { t } = useI18n()
const appearance = usePassionAppearance()
const periods = computed(() => [7, 30, 90].map(value => ({ value, label: value + t('payment.admin.daySuffix') })))
const days = ref(30)
const loading = ref(false)
const loadError = ref('')
const stats = ref<DashboardStats | null>(null)
let requestId = 0

function sortedAmounts(amounts: CurrencyAmounts): [string, number][] {
  return Object.entries(amounts).sort(([left], [right]) => left.localeCompare(right))
}

const rankings = computed<[string, TopUserPaymentStats[]][]>(() =>
  Object.entries(stats.value?.top_users ?? {})
    .filter(([, users]) => users.length > 0)
    .sort(([left], [right]) => left.localeCompare(right))
)

function formatMoney(currency: string, amount: number): string {
  return new Intl.NumberFormat(undefined, { style: 'currency', currency }).format(amount)
}

async function loadDashboard() {
  const current = ++requestId
  loading.value = true
  loadError.value = ''
  try {
    const res = await adminPaymentAPI.getDashboard(days.value)
    if (current === requestId) stats.value = res.data
  } catch (err: unknown) {
    if (current === requestId) loadError.value = extractI18nErrorMessage(err, t, 'payment.errors', t('common.error'))
  } finally {
    if (current === requestId) loading.value = false
  }
}

watch(days, loadDashboard)
onMounted(loadDashboard)
</script>

<style scoped>
.payment-overview {
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  gap: var(--p-space-24);
  min-width: 0;
  font: var(--p-type-body);
  color: var(--p-color-text);
  background: transparent;
}
.payment-overview :deep(.payment-totals) { border-block-start: 0; padding-block-start: 0; }
.payment-overview :deep(.p-page-header .p-actions) { align-items: center; }
.payment-breakdown {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: var(--p-space-32);
  min-width: 0;
  border-block-start: 1px solid var(--p-color-border-subtle);
  padding-block-start: var(--p-space-20);
}
.payment-breakdown-section { min-width: 0; }
.payment-breakdown-section + .payment-breakdown-section { border-inline-start: 1px solid var(--p-color-border-subtle); padding-inline-start: var(--p-space-32); }
.payment-breakdown h2 { font: var(--p-type-section); margin-block-end: var(--p-space-8); }
.payment-ranking-group { margin-block-start: var(--p-space-16); }
.payment-ranking-group h3 { color: var(--p-color-text-secondary); font: var(--p-type-label); font-weight: 600; }
.payment-list { margin: 0; padding: 0; list-style: none; }
.payment-row { display: grid; grid-template-columns: minmax(0, 1fr) fit-content(52%); gap: var(--p-space-12); padding-block: var(--p-space-12); font-variant-numeric: tabular-nums; overflow-wrap: anywhere; }
.payment-row + .payment-row { border-block-start: 1px solid var(--p-color-border-subtle); }
.payment-row dd, .payment-row strong { display: grid; text-align: end; font-weight: 500; }
.payment-user { display: grid; grid-template-columns: 1.5rem minmax(0, 1fr); gap: var(--p-space-8); }
.rank { color: var(--p-color-text-secondary); font-variant-numeric: tabular-nums; }
.payment-breakdown-section :deep(.p-empty) { min-height: 7rem; border-block: 1px solid var(--p-color-border-subtle); }
@media (max-width: 959px) {
  .payment-breakdown { grid-template-columns: minmax(0, 1fr); gap: var(--p-space-24); }
  .payment-breakdown-section + .payment-breakdown-section { border-inline-start: 0; border-block-start: 1px solid var(--p-color-border-subtle); padding-block-start: var(--p-space-20); padding-inline-start: 0; }
}
@media (max-width: 639px) {
  .payment-overview { gap: var(--p-space-20); }
  .payment-overview :deep(.p-page-header .p-actions) { width: 100%; justify-content: space-between; }
  .payment-overview :deep(.p-page-header .p-segment) { min-width: 0; flex: 1 1 auto; }
  .payment-overview :deep(.p-page-header .p-icon-button) { flex: 0 0 var(--p-size-touch-target); }
}
</style>
