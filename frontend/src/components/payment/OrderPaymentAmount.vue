<template>
  <div class="order-amount">
    <strong>{{ currencySymbol(order.currency) }}{{ order.pay_amount.toFixed(2) }}</strong>
    <span v-if="order.fee_rate > 0">{{ t('payment.orders.fee') }} {{ order.fee_rate }}%</span>
    <span v-if="order.amount !== order.pay_amount || (order.bonus_amount ?? 0) > 0">
      {{ t('payment.orders.creditedAmount') }}: {{ credit }}{{ order.amount.toFixed(2) }}
      <span v-if="(order.bonus_amount ?? 0) > 0" class="order-bonus">({{ t('payment.orders.bonusIncluded', { amount: credit + (order.bonus_amount ?? 0).toFixed(2) }) }})</span>
    </span>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import type { PaymentOrder } from '@/types/payment'
import { currencySymbol } from './currency'

defineProps<{ order: PaymentOrder }>()
const { t } = useI18n()
const credit = currencySymbol('USD')
</script>

<style scoped>
.order-amount { display: grid; text-align: end; color: var(--p-color-text-secondary); font: var(--p-type-caption); font-variant-numeric: tabular-nums; overflow-wrap: anywhere; }
.order-amount strong { font: var(--p-type-body-large); font-weight: 600; color: var(--p-color-text); }
.order-bonus { display: inline-block; max-width: 100%; }
</style>
