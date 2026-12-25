<template>
  <BaseDialog :show="show" :title="operation === 'add' ? t('admin.users.deposit') : t('admin.users.withdraw')"
    width="narrow" :z-index="70" @close="handleClose">
    <form v-if="user" id="balance-form" class="p-fields" @submit.prevent="handleBalanceSubmit">
      <div class="balance-details">
        <strong>{{ user.email }}</strong>
        <dl class="p-amount-lines">
          <dt>{{ t('admin.users.currentBalance') }}</dt><dd>${{ formatBalance(user.balance) }}</dd>
        </dl>
      </div>
      <div v-if="operation === 'subtract'" class="p-form-divider balance-details">
        <PFormField id="refund-recharge" :label="t('admin.users.refundSourceRecharge')" required>
          <PSelect id="refund-recharge" :model-value="sourceRechargeID || null" :options="sourceOptions"
            :label="t('admin.users.refundSourceRecharge')" :placeholder="t('admin.users.selectRefundSourceRecharge')"
            :disabled="rechargesLoading || rechargesFailed || submitting || !sourceOptions.length" aria-required="true"
            @update:model-value="sourceRechargeID = $event ?? ''" />
        </PFormField>
        <PSpinner v-if="rechargesLoading" :label="t('common.loading')" announce />
        <PInlineAlert v-else-if="rechargesFailed" tone="danger" urgent>
          {{ t('admin.users.failedToLoadRefundableRecharges') }}
          <template #actions>
            <PButton size="compact" data-testid="recharges-retry" @click="loadRecharges(currentPage)">{{ t('common.retry') }}</PButton>
          </template>
        </PInlineAlert>
        <p v-else-if="!recharges.length" class="p-help" role="status">{{ t('admin.users.noRefundableRecharges') }}</p>
        <div v-if="totalPages > 1" class="balance-pages">
          <PIconButton icon="chevronLeft" size="compact" :label="t('pagination.previous')"
            :disabled="rechargesLoading || submitting || currentPage <= 1" @click="loadRecharges(currentPage - 1)" />
          <span aria-live="polite">{{ currentPage }} / {{ totalPages }}</span>
          <PIconButton icon="chevronRight" size="compact" :label="t('pagination.next')" data-testid="recharges-next"
            :disabled="rechargesLoading || submitting || currentPage >= totalPages" @click="loadRecharges(currentPage + 1)" />
        </div>
        <template v-if="selectedRecharge">
          <dl class="p-amount-lines">
            <dt>{{ t('admin.users.refundOriginalAmount') }}</dt><dd>${{ formatBalance(selectedRecharge.amount) }}</dd>
            <dt>{{ t('admin.users.refundAlreadyRefunded') }}</dt><dd>${{ formatBalance(selectedRecharge.refunded_amount) }}</dd>
            <dt>{{ t('admin.users.refundRemainingAmount') }}</dt><dd><strong>${{ formatBalance(selectedRecharge.refundable_amount) }}</strong></dd>
            <template v-if="selectedRecharge.rebate_amount !== null">
              <dt>{{ t('admin.users.refundOriginalRebate') }}</dt><dd>${{ formatBalance(selectedRecharge.rebate_amount) }}</dd>
            </template>
          </dl>
          <p v-if="selectedRecharge.notes" class="p-help">{{ selectedRecharge.notes }}</p>
          <PInlineAlert v-if="selectedRecharge.rebate_status === 'unknown'" tone="warning">{{ t('admin.users.refundUnknownRebate') }}</PInlineAlert>
          <p v-else class="p-help">{{ t(selectedRecharge.rebate_status === 'none' ? 'admin.users.refundNoRebate' : 'admin.users.refundRebateHint') }}</p>
          <PInlineAlert v-if="selectedRecharge.blocked_reason" tone="warning" urgent>{{ blockedReasonLabel(selectedRecharge.blocked_reason) }}</PInlineAlert>
        </template>
      </div>
      <PFormField id="balance-amount" :label="operation === 'add' ? t('admin.users.depositAmount') : t('admin.users.withdrawAmount')" required>
        <div class="p-form-row">
          <div class="p-input">
            <span aria-hidden="true">$</span>
            <input id="balance-amount" v-model.number="form.amount" type="number" inputmode="decimal" step="any" min="0"
              :max="operation === 'subtract' && !retryRefund ? maxRefundAmount : undefined" required :disabled="submitting" />
          </div>
          <PButton v-if="operation === 'subtract'" data-testid="refund-all"
            :disabled="!selectedRecharge || !isRefundable(selectedRecharge) || rechargesLoading || rechargesFailed || submitting"
            @click="fillAllBalance">{{ t('admin.users.withdrawAll') }}</PButton>
        </div>
      </PFormField>
      <PFormField id="balance-notes" :label="t('admin.users.notes')">
        <PTextarea id="balance-notes" v-model="form.notes" :rows="3" :disabled="submitting" />
      </PFormField>
    </form>
    <template #footer>
      <dl v-if="user && form.amount > 0" class="p-amount-lines" aria-live="polite">
        <dt>{{ t('admin.users.newBalance') }}</dt><dd><strong>${{ formatBalance(calculateNewBalance()) }}</strong></dd>
      </dl>
      <PButton @click="handleClose">{{ t('common.cancel') }}</PButton>
      <PButton type="submit" form="balance-form" :loading="submitting" :disabled="!canSubmit" :variant="operation === 'add' ? 'primary' : 'danger'">
        {{ submitting ? t('common.saving') : t('common.confirm') }}
      </PButton>
    </template>
  </BaseDialog>
</template>

<script setup lang="ts">
import { computed, onUnmounted, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores/app'
import { adminAPI, type RefundableRecharge } from '@/api/admin'
import { extractApiErrorMessage } from '@/utils/apiError'
import { formatDateTime } from '@/utils/format'
import type { AdminUser } from '@/types'
import BaseDialog from '@/components/common/BaseDialog.vue'
import { PButton, PFormField, PIconButton, PInlineAlert, PSelect, PSpinner, PTextarea } from '@/components/passion'

const props = defineProps<{ show: boolean, user: AdminUser | null, operation: 'add' | 'subtract' }>()
const emit = defineEmits(['close', 'success'])
const { t } = useI18n()
const appStore = useAppStore()

const submitting = ref(false)
const form = reactive({ amount: 0, notes: '' })
const sourceRechargeID = ref<number | ''>('')
const selectedRecharge = ref<RefundableRecharge | null>(null)
const recharges = ref<RefundableRecharge[]>([])
const rechargesLoading = ref(false)
const rechargesFailed = ref(false)
const currentPage = ref(1)
const totalPages = ref(1)
const pageSize = 15
let loadVersion = 0
let sessionVersion = 0
const refundAttempt = ref<{
  userID: number
  sourceRechargeID: number
  amount: number
  notes: string
  requestID: string
} | null>(null)

const retryRefund = computed(() => {
  // A lost response may follow a committed refund; replay its exact payload even
  // when refreshed wallet or recharge limits no longer permit a new refund.
  const request = refundAttempt.value
  return props.operation === 'subtract' && request && request.userID === props.user?.id &&
    request.sourceRechargeID === sourceRechargeID.value && request.amount === form.amount && request.notes === form.notes
    ? request
    : null
})

const rechargeOptions = computed(() => {
  const selected = selectedRecharge.value
  return selected && !recharges.value.some(item => item.id === selected.id)
    ? [selected, ...recharges.value]
    : recharges.value
})

const isRefundable = (recharge: RefundableRecharge) =>
  recharge.refundable && recharge.rebate_status !== 'pending' && recharge.refundable_amount > 0

const blockedReasonMessages: Record<string, string> = {
  rebate_pending: 'admin.users.refundRebatePending',
  payment_source_ambiguous: 'admin.users.refundSourceAmbiguous',
  payment_refund_conflict: 'admin.users.refundPaymentConflict',
  fully_refunded: 'admin.users.refundFullyRefunded'
}
const blockedReasonLabel = (reason: string) => t(blockedReasonMessages[reason] ?? 'admin.users.refundBlocked')

const maxRefundAmount = computed(() =>
  Math.max(0, Math.min(props.user?.balance ?? 0, selectedRecharge.value?.refundable_amount ?? 0))
)

const canSubmit = computed(() => {
  if (!props.show || !props.user || submitting.value || !Number.isFinite(form.amount) || form.amount <= 0) return false
  if (props.operation === 'add') return true
  if (retryRefund.value) return true
  return !rechargesLoading.value && !rechargesFailed.value && !!selectedRecharge.value &&
    isRefundable(selectedRecharge.value) && form.amount <= maxRefundAmount.value
})

const formatBalance = (value: number) => {
  if (value === 0) return '0.00'
  const formatted = value.toFixed(8).replace(/\.?0+$/, '')
  const parts = formatted.split('.')
  if (parts.length === 1) return formatted + '.00'
  if (parts[1].length === 1) return formatted + '0'
  return formatted
}

const rechargeLabel = (recharge: RefundableRecharge) => {
  const type = recharge.payment_order_id
    ? t('admin.users.refundOnlineRecharge')
    : t(recharge.type === 'admin_balance' ? 'admin.users.typeAdminBalance' : 'admin.users.typeBalance')
  const date = recharge.used_at ? ` · ${formatDateTime(recharge.used_at)}` : ''
  const pending = recharge.rebate_status === 'pending' ? ` · ${t('admin.users.refundRebatePending')}` : ''
  return `#${recharge.id} · ${type} · $${formatBalance(recharge.amount)}${date}${pending}`
}

const sourceOptions = computed(() => rechargeOptions.value.map(item => ({
  value: item.id,
  label: rechargeLabel(item),
  disabled: !isRefundable(item)
})))

const loadRecharges = async (page: number) => {
  if (!props.show || !props.user || props.operation !== 'subtract') return
  const version = ++loadVersion
  const userID = props.user.id
  currentPage.value = page
  rechargesLoading.value = true
  rechargesFailed.value = false
  try {
    const result = await adminAPI.users.getRefundableRecharges(userID, page, pageSize)
    if (version !== loadVersion) return
    recharges.value = result.items
    totalPages.value = Math.max(1, result.pages || Math.ceil(result.total / pageSize))
    const refreshed = result.items.find(item => item.id === sourceRechargeID.value)
    if (refreshed) selectedRecharge.value = refreshed
  } catch {
    if (version === loadVersion) rechargesFailed.value = true
  } finally {
    if (version === loadVersion) rechargesLoading.value = false
  }
}

watch(sourceRechargeID, id => {
  selectedRecharge.value = rechargeOptions.value.find(item => item.id === id) ?? null
}, { flush: 'sync' })

watch(() => [form.amount, form.notes, sourceRechargeID.value], () => {
  refundAttempt.value = null
}, { flush: 'sync' })

watch([() => props.show, () => props.user?.id, () => props.operation], () => {
  loadVersion++
  sessionVersion++
  form.amount = 0
  form.notes = ''
  sourceRechargeID.value = ''
  selectedRecharge.value = null
  recharges.value = []
  currentPage.value = 1
  totalPages.value = 1
  rechargesLoading.value = false
  rechargesFailed.value = false
  submitting.value = false
  refundAttempt.value = null
  if (props.show && props.user && props.operation === 'subtract') void loadRecharges(1)
}, { immediate: true })

onUnmounted(() => {
  loadVersion++
  sessionVersion++
})

const handleClose = () => {
  loadVersion++
  sessionVersion++
  emit('close')
}

const fillAllBalance = () => {
  form.amount = maxRefundAmount.value
}

const calculateNewBalance = () => {
  if (!props.user) return 0
  const result = props.operation === 'add' ? props.user.balance + form.amount : props.user.balance - form.amount
  return Math.abs(result) < 1e-10 ? 0 : result
}

const handleBalanceSubmit = async () => {
  if (!props.show || !props.user || submitting.value) return
  if (!Number.isFinite(form.amount) || form.amount <= 0) {
    appStore.showError(t('admin.users.amountRequired'))
    return
  }
  let request = retryRefund.value
  if (props.operation === 'subtract' && !request) {
    if (rechargesLoading.value || rechargesFailed.value || !selectedRecharge.value || !isRefundable(selectedRecharge.value)) {
      appStore.showError(t('admin.users.selectRefundSourceRecharge'))
      return
    }
    if (form.amount > props.user.balance) {
      appStore.showError(t('admin.users.insufficientBalance'))
      return
    }
    if (form.amount > selectedRecharge.value.refundable_amount) {
      appStore.showError(t('admin.users.refundExceedsRecharge'))
      return
    }
    request = {
      userID: props.user.id,
      sourceRechargeID: selectedRecharge.value.id,
      amount: form.amount,
      notes: form.notes,
      requestID: crypto.randomUUID()
    }
    refundAttempt.value = request
  }
  const version = sessionVersion
  const refund = request
    ? { source_recharge_id: request.sourceRechargeID, refund_request_id: request.requestID }
    : undefined
  submitting.value = true
  try {
    await adminAPI.users.updateBalance(request?.userID ?? props.user.id, request?.amount ?? form.amount, props.operation, request?.notes ?? form.notes, refund)
    if (version !== sessionVersion) return
    appStore.showSuccess(t('common.success'))
    emit('success')
    emit('close')
  } catch (error: unknown) {
    if (version !== sessionVersion) return
    console.error('Failed to update balance:', error)
    appStore.showError(extractApiErrorMessage(error, t('common.error')))
  } finally {
    if (version === sessionVersion) submitting.value = false
  }
}
</script>

<style scoped>
.balance-details { display: grid; grid-template-columns: minmax(0, 1fr); gap: var(--p-space-8); overflow-wrap: anywhere; }
.balance-details > strong { font-weight: 500; }
.balance-pages { display: flex; align-items: center; justify-content: flex-end; gap: var(--p-space-8); color: var(--p-color-text-secondary); font: var(--p-type-label); }
.balance-details :deep(.p-select-trigger > span) { white-space: normal; padding-block: var(--p-space-6); overflow-wrap: anywhere; }
</style>
