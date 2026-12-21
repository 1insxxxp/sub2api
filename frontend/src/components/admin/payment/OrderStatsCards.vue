<template>
  <div class="payment-totals">
    <PStat :label="t('payment.admin.todayRevenue')" :value="amounts(stats.today_amount)" />
    <PStat :label="t('payment.admin.totalRevenue')" :value="amounts(stats.total_amount)"
      :trend="stats.total_count + ' ' + t('payment.admin.orders')" />
    <PStat :label="t('payment.admin.todayOrders')" :value="stats.today_count" />
    <PStat :label="t('payment.admin.avgAmount')" :value="amounts(stats.avg_amount)" />
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { PStat } from '@/components/passion'
import type { CurrencyAmounts, DashboardStats } from '@/types/payment'

const { t } = useI18n()
defineProps<{ stats: DashboardStats }>()

function amounts(values: CurrencyAmounts) {
  return Object.keys(values).sort().map(currency =>
    new Intl.NumberFormat(undefined, { style: 'currency', currency }).format(values[currency])
  ).join('\n') || null
}
</script>

<style scoped>
.payment-totals { display: grid; grid-template-columns: repeat(4, minmax(0, 1fr)); gap: var(--p-space-16); border-block: 1px solid var(--p-color-border-subtle); padding-block: var(--p-space-20); }
.payment-totals :deep(dd) { white-space: pre-line; overflow-wrap: anywhere; }
@media (max-width: 959px) { .payment-totals { grid-template-columns: repeat(2, minmax(0, 1fr)); } }
@media (max-width: 479px) { .payment-totals :deep(.p-stat dd:first-of-type) { font: var(--p-type-body-large); font-weight: 600; } }
</style>
