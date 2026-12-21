<template>
  <AppLayout>
    <section class="payment-overview" :aria-busy="loading">
      <header>
        <PSegmentedControl v-model="days" :label="t('payment.admin.dashboardPeriod')" :options="periods" />
        <PIconButton icon="refresh" :label="t('common.refresh')" :loading="loading" @click="loadDashboard" />
      </header>
      <PSkeleton v-if="loading" :lines="5" height="48px" />
      <PErrorState v-else-if="loadError" role="alert" :title="t('payment.admin.dashboardFailed')"
        :message="loadError" retryable :retry-label="t('common.retry')" @retry="loadDashboard" />
      <template v-else-if="stats">
        <OrderStatsCards :stats="stats" />
        <DailyRevenueChart :data="stats.daily_series || []" />
        <div class="payment-breakdown">
          <section>
            <h2>{{ t('payment.admin.paymentDistribution') }}</h2>
            <p v-if="!stats.payment_methods?.length" class="p-help">{{ t('payment.admin.noData') }}</p>
            <dl v-else>
              <div v-for="method in stats.payment_methods" :key="method.type" class="payment-row">
                <dt>{{ t('payment.methods.' + method.type, method.type) }} <span class="p-help">({{ method.count }})</span></dt>
                <dd><span v-for="[currency, amount] in sortedAmounts(method.amount)" :key="currency">{{ formatMoney(currency, amount) }}</span></dd>
              </div>
            </dl>
          </section>
          <section>
            <h2>{{ t('payment.admin.topUsers') }}</h2>
            <p v-if="!hasTopUsers(stats.top_users)" class="p-help">{{ t('payment.admin.noData') }}</p>
            <template v-else>
              <div v-for="[currency, users] in sortedTopUsers(stats.top_users)" :key="currency">
                <h3 class="p-help">{{ currency }}</h3>
                <ol>
                  <li v-for="(user, idx) in users" :key="user.user_id" class="payment-row">
                    <div><span class="rank">{{ idx + 1 }}</span>{{ user.email }}</div>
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
import { PErrorState, PIconButton, PSegmentedControl, PSkeleton } from '@/components/passion'
import OrderStatsCards from '@/components/admin/payment/OrderStatsCards.vue'
import DailyRevenueChart from '@/components/admin/payment/DailyRevenueChart.vue'

const { t } = useI18n()
const periods = computed(() => [7, 30, 90].map(value => ({ value, label: value + t('payment.admin.daySuffix') })))
const days = ref(30)
const loading = ref(false)
const loadError = ref('')
const stats = ref<DashboardStats | null>(null)
let requestId = 0

function sortedAmounts(amounts: CurrencyAmounts): [string, number][] {
  return Object.entries(amounts).sort(([left], [right]) => left.localeCompare(right))
}

function sortedTopUsers(usersByCurrency: Record<string, TopUserPaymentStats[]>): [string, TopUserPaymentStats[]][] {
  return Object.entries(usersByCurrency).sort(([left], [right]) => left.localeCompare(right))
}

function hasTopUsers(usersByCurrency: Record<string, TopUserPaymentStats[]>): boolean {
  return Object.values(usersByCurrency).some(users => users.length > 0)
}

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
.payment-overview { display: grid; grid-template-columns: minmax(0, 1fr); gap: var(--p-space-24); font: var(--p-type-body); color: var(--p-color-text); }
.payment-overview header { display: flex; justify-content: space-between; align-items: center; gap: var(--p-space-8); }
.payment-breakdown { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: var(--p-space-32); border-block-start: 1px solid var(--p-color-border-subtle); padding-block-start: var(--p-space-20); }
.payment-breakdown h2 { font-weight: 600; margin-block-end: var(--p-space-12); }
.payment-breakdown h3 { margin-block-start: var(--p-space-12); }
.payment-row { display: grid; grid-template-columns: minmax(0, 1fr) fit-content(52%); gap: var(--p-space-12); padding-block: var(--p-space-12); font-variant-numeric: tabular-nums; overflow-wrap: anywhere; }
.payment-row + .payment-row { border-block-start: 1px solid var(--p-color-border-subtle); }
.payment-row dd, .payment-row strong { display: grid; text-align: end; font-weight: 500; }
.rank { color: var(--p-color-text-secondary); margin-inline-end: var(--p-space-12); }
@media (max-width: 959px) { .payment-breakdown { grid-template-columns: minmax(0, 1fr); } }
</style>
