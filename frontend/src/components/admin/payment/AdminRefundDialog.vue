<template>
  <BaseDialog
    :show="show"
    :title="t('payment.admin.refundOrder')"
    width="normal"
    @close="emit('cancel')"
  >
    <form id="refund-form" @submit.prevent="handleSubmit" class="space-y-4">
      <PInlineAlert v-if="order?.refund_requested_at || order?.refund_request_reason" tone="info" :title="t('payment.admin.refundRequestInfo')">
        <p v-if="order.refund_requested_at">{{ t('payment.admin.refundRequestedAt') }} {{ formatDateTime(order.refund_requested_at) }}</p>
        <p v-if="order.refund_request_reason">{{ t('payment.admin.refundRequestReason') }} {{ order.refund_request_reason }}</p>
      </PInlineAlert>

      <!-- Order Info -->
      <div class="admin-form-section !space-y-0 p-3">
        <div class="flex justify-between text-sm">
          <span class="text-gray-500 dark:text-gray-400">{{ t('payment.orders.orderId') }}</span>
          <span class="font-mono text-gray-900 dark:text-white">#{{ order?.id }}</span>
        </div>
        <div class="mt-1 flex justify-between text-sm">
          <span class="text-gray-500 dark:text-gray-400">{{ t('payment.orders.creditedAmount') }}</span>
          <span class="font-medium text-gray-900 dark:text-white">{{ creditedAmountSymbol }}{{ order?.amount?.toFixed(2) }}</span>
        </div>
        <div class="mt-1 flex justify-between text-sm">
          <span class="text-gray-500 dark:text-gray-400">{{ t('payment.orders.payAmount') }}</span>
          <span class="font-medium text-gray-900 dark:text-white">{{ paymentAmountSymbol }}{{ order?.pay_amount?.toFixed(2) }}</span>
        </div>
        <div v-if="actuallyRefunded > 0" class="mt-1 flex justify-between text-sm">
          <span class="text-gray-500 dark:text-gray-400">{{ t('payment.admin.alreadyRefunded') }}</span>
          <span class="font-medium text-red-600 dark:text-red-400">{{ creditedAmountSymbol }}{{ actuallyRefunded.toFixed(2) }}</span>
        </div>
      </div>

      <!-- Deduct Balance -->
      <div>
        <PCheckbox id="deduct-balance" v-model="form.deduct_balance" :label="t('payment.admin.deductBalance')" aria-describedby="deduct-hint" />
        <p id="deduct-hint" class="p-help">{{ t('payment.admin.deductBalanceHint') }}</p>

        <!-- User Balance Info (when deduct_balance is checked) -->
        <div v-if="form.deduct_balance && userBalance != null" class="mt-3 grid grid-cols-2 gap-3">
          <div class="admin-form-section !space-y-0 p-3 text-sm">
            <div class="text-gray-500 dark:text-gray-400">{{ t('payment.admin.userBalance') }}</div>
            <div class="mt-1 font-semibold text-gray-900 dark:text-white">{{ creditedAmountSymbol }}{{ userBalance.toFixed(2) }}</div>
          </div>
          <div class="admin-form-section !space-y-0 p-3 text-sm">
            <div class="text-gray-500 dark:text-gray-400">{{ t('payment.admin.orderAmount') }}</div>
            <div class="mt-1 font-semibold text-gray-900 dark:text-white">{{ creditedAmountSymbol }}{{ order?.amount?.toFixed(2) }}</div>
          </div>
        </div>

        <PInlineAlert v-if="form.deduct_balance && balanceInsufficient" tone="warning">{{ t('payment.admin.insufficientBalance') }}</PInlineAlert>
        <PInlineAlert v-if="!form.deduct_balance" tone="info">{{ t('payment.admin.noDeduction') }}</PInlineAlert>
      </div>

      <!-- Refund Amount -->
      <div>
        <label class="input-label" for="refund-amount">{{ t('payment.admin.refundAmount') }}</label>
        <div class="relative">
          <span class="absolute left-3 top-1/2 -translate-y-1/2 text-gray-500">{{ creditedAmountSymbol }}</span>
          <input
            id="refund-amount"
            v-model.number="form.amount"
            type="number"
            step="0.01"
            min="0.01"
            :max="maxRefundable"
            class="input pl-7"
            required
          />
        </div>
        <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">
          {{ t('payment.admin.maxRefundable') }}: {{ creditedAmountSymbol }}{{ maxRefundable.toFixed(2) }}
        </p>
      </div>

      <!-- Reason -->
      <div>
        <label class="input-label" for="refund-reason">{{ t('payment.admin.refundReason') }}</label>
        <PTextarea id="refund-reason"
          v-model="form.reason"
          :rows="3"
          :placeholder="t('payment.admin.refundReasonPlaceholder')"
          required
        />
      </div>

      <PInlineAlert v-if="warning" urgent tone="warning">{{ warning }}</PInlineAlert>
      <PCheckbox v-if="requireForce" id="force-refund" v-model="form.force" :label="t('payment.admin.forceRefund')" class="p-danger" />
    </form>

    <template #footer>
      <div class="flex justify-end gap-3">
        <PButton type="button" @click="emit('cancel')">
          {{ t('common.cancel') }}
        </PButton>
        <PButton
          type="submit"
          form="refund-form"
          :disabled="submitting || form.amount <= 0 || (requireForce && !form.force)"
          variant="danger" :loading="submitting"
        >
          {{ submitting ? t('common.processing') : t('payment.admin.confirmRefund') }}
        </PButton>
      </div>
    </template>
  </BaseDialog>
</template>

<script setup lang="ts">
import { reactive, computed, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { PButton, PCheckbox, PInlineAlert, PTextarea } from '@/components/passion'
import BaseDialog from '@/components/common/BaseDialog.vue'
import type { PaymentOrder } from '@/types/payment'
import { formatOrderDateTime } from '@/components/payment/orderUtils'
import { currencySymbol } from '@/components/payment/currency'

const { t } = useI18n()

const props = defineProps<{
  show: boolean
  order: PaymentOrder | null
  submitting?: boolean
  userBalance?: number | null
  requireForce?: boolean
  warning?: string
}>()

const emit = defineEmits<{
  (e: 'confirm', data: { amount: number; reason: string; deduct_balance: boolean; force: boolean }): void
  (e: 'cancel'): void
}>()

const creditedAmountSymbol = currencySymbol('USD')

const paymentAmountSymbol = computed(() => currencySymbol(props.order?.currency))

const form = reactive({
  amount: 0,
  reason: '',
  deduct_balance: true,
  force: false,
})

// In REFUND_REQUESTED / REFUND_PENDING status, refund_amount is requested/pending, not actually refunded.
// Only PARTIALLY_REFUNDED / REFUNDED have real refund amounts.
const actuallyRefunded = computed(() => {
  if (!props.order) return 0
  const s = props.order.status
  if (s === 'PARTIALLY_REFUNDED' || s === 'REFUNDED') return props.order.refund_amount || 0
  return 0
})

const maxRefundable = computed(() => {
  if (!props.order) return 0
  return props.order.amount - actuallyRefunded.value
})

const balanceInsufficient = computed(() => {
  if (props.userBalance == null || !props.order) return false
  return props.userBalance < form.amount
})

watch(() => props.show, (val) => {
  if (val && props.order) {
    // For REFUND_REQUESTED, pre-fill with the requested amount
    if (props.order.status === 'REFUND_REQUESTED' && props.order.refund_amount) {
      form.amount = props.order.refund_amount
    } else {
      form.amount = maxRefundable.value
    }
    form.reason = props.order.refund_request_reason || ''
    form.deduct_balance = true
    form.force = false
  }
})

function formatDateTime(dateStr: string): string {
  return formatOrderDateTime(dateStr)
}

function handleSubmit() {
  if (form.amount <= 0 || form.amount > maxRefundable.value) return
  if (props.requireForce && !form.force) return
  emit('confirm', { ...form })
}
</script>

<style scoped>
#refund-form { overflow-wrap: anywhere; color: var(--p-color-text); }
#refund-form .p-check { min-height: var(--p-target); }
#refund-form .p-alert { margin-block: var(--p-space-12); }
</style>
