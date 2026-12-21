<template>
  <DataTable :passion="passion" :columns="columns" :data="orders" :loading="loading" :desktop-breakpoint="passion ? 1280 : undefined">
    <template v-if="passion" #mobile-row="{ row }">
      <PRecordCard class="order-card">
        <template #identity>
          <span>#{{ row.id }}</span>
          <span v-if="showUser" class="order-user">
            {{ row.user_email || row.user_name || '#' + row.user_id }}
            <small v-if="row.user_notes">({{ row.user_notes }})</small>
          </span>
          <time :datetime="row.created_at">{{ formatDate(row.created_at) }}</time>
        </template>
        <template #status><OrderStatusBadge :status="row.status" passion /></template>
        <template #summary>
          <div>
            <span class="order-caption">{{ t('payment.orders.paymentMethod') }}</span>
            <span>{{ t('payment.methods.' + row.payment_type, row.payment_type) }}</span>
          </div>
          <div class="order-total">
            <span class="order-caption">{{ t('payment.orders.payAmount') }}</span>
            <OrderPaymentAmount :order="row" />
          </div>
        </template>
        <template #details>
          <div class="order-number">
            <span class="order-caption">{{ t('payment.orders.orderNo') }}</span>
            <code>{{ row.out_trade_no }}</code>
          </div>
        </template>
        <template #actions><slot name="actions" :row="row" /></template>
      </PRecordCard>
    </template>
    <template #cell-id="{ value }">
      <span class="font-mono text-sm">#{{ value }}</span>
    </template>
    <template #cell-out_trade_no="{ value }">
      <span :class="passion ? (showUser ? 'order-number order-reference' : 'order-number') : 'text-sm text-gray-900 dark:text-white'">{{ value }}</span>
    </template>
    <template v-if="showUser" #cell-user_email="{ value, row }">
      <div :class="passion ? 'order-user' : 'text-sm'">
        <span>{{ value || row.user_name || '#' + row.user_id }}</span>
        <span v-if="row.user_notes" class="ml-1 text-xs text-gray-400">({{ row.user_notes }})</span>
      </div>
    </template>
    <template #cell-pay_amount="{ value, row }">
      <OrderPaymentAmount v-if="passion" :order="row" />
      <div v-else class="text-sm">
        <span class="font-medium text-gray-900 dark:text-white">{{ paymentAmountSymbol(row) }}{{ value.toFixed(2) }}</span>
        <span v-if="row.fee_rate > 0" class="ml-1 text-xs text-gray-400" :title="t('payment.orders.fee') + ': ' + row.fee_rate + '%'">
          ({{ t('payment.orders.fee') }} {{ row.fee_rate }}%)
        </span>
        <div v-if="row.amount !== row.pay_amount || (row.bonus_amount ?? 0) > 0" class="text-xs text-gray-500">
          {{ t('payment.orders.creditedAmount') }}: {{ creditedAmountSymbol }}{{ row.amount.toFixed(2) }}
          <span v-if="(row.bonus_amount ?? 0) > 0" class="ml-1 text-amber-600 dark:text-amber-400">
            ({{ t('payment.orders.bonusIncluded', { amount: creditedAmountSymbol + (row.bonus_amount ?? 0).toFixed(2) }) }})
          </span>
        </div>
      </div>
    </template>
    <template #cell-payment_type="{ value }">
      <span class="text-sm text-gray-700 dark:text-gray-300">{{ t('payment.methods.' + value, value) }}</span>
    </template>
    <template #cell-status="{ value }">
      <OrderStatusBadge :status="value" :passion="passion" />
    </template>
    <template #cell-created_at="{ value }">
      <span class="text-xs text-gray-500 dark:text-gray-400">{{ formatDate(value) }}</span>
    </template>
    <template #cell-actions="{ row }">
      <slot name="actions" :row="row" />
    </template>
  </DataTable>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { PaymentOrder } from '@/types/payment'
import { PRecordCard } from '@/components/passion'
import OrderPaymentAmount from './OrderPaymentAmount.vue'
import type { Column } from '@/components/common/types'
import DataTable from '@/components/common/DataTable.vue'
import OrderStatusBadge from '@/components/payment/OrderStatusBadge.vue'
import { currencySymbol } from '@/components/payment/currency'

const { t } = useI18n()

const props = defineProps<{
  orders: PaymentOrder[]
  loading: boolean
  showUser?: boolean
  passion?: boolean
}>()

function formatDate(dateStr: string) { return new Date(dateStr).toLocaleString() }

const creditedAmountSymbol = currencySymbol('USD')

function paymentAmountSymbol(order: PaymentOrder): string {
  return currencySymbol(order.currency)
}

const columns = computed((): Column[] => {
  const cols: Column[] = [
    { key: 'id', label: t('payment.orders.orderId') },
    { key: 'out_trade_no', label: t('payment.orders.orderNo') },
  ]
  if (props.showUser) {
    cols.push({ key: 'user_email', label: t('payment.admin.colUser') })
  }
  cols.push(
    { key: 'pay_amount', label: t('payment.orders.payAmount'), class: props.passion ? 'text-right' : undefined },
    { key: 'payment_type', label: t('payment.orders.paymentMethod') },
    { key: 'status', label: t('payment.orders.status') },
    { key: 'created_at', label: t('payment.orders.createdAt') },
    { key: 'actions', label: t('common.actions') },
  )
  return cols
})
</script>

<style scoped>
.order-reference { max-width: 11rem; }
.order-user { display: block; max-width: 13rem; white-space: normal; overflow-wrap: anywhere; }
.order-user small { color: var(--p-color-text-secondary); font: var(--p-type-caption); }
.order-card { background: var(--p-color-surface); overflow-wrap: anywhere; }
.order-card time, .order-caption { display: block; font: var(--p-type-caption); color: var(--p-color-text-secondary); }
.order-number { display: block; min-width: 0; overflow-wrap: anywhere; white-space: normal; font: var(--p-type-code); }
.order-card .order-number { flex: 1 1 8rem; }
.order-card :deep(.p-record-footer) { border-block-start: 1px solid var(--p-color-border-subtle); padding-block-start: var(--p-space-8); gap: var(--p-space-12); }
.order-card :deep(.p-record-summary) { grid-template-columns: minmax(0, 1fr) minmax(0, 1.85fr); }
.order-total { text-align: end; }
</style>
