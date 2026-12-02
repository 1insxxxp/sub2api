<template>
  <BaseDialog :show="show" :title="operation === 'add' ? t('admin.users.deposit') : t('admin.users.withdraw')" width="narrow" :z-index="70" @close="handleClose">
    <form v-if="user" id="balance-form" class="space-y-5" @submit.prevent="handleBalanceSubmit">
      <div class="admin-form-section flex items-center gap-3 space-y-0">
        <div class="flex h-10 w-10 items-center justify-center rounded-full bg-primary-100">
          <span class="text-lg font-medium text-primary-700">{{ user.email.charAt(0).toUpperCase() }}</span>
        </div>
        <div class="min-w-0 flex-1">
          <p class="break-all font-medium text-gray-900 dark:text-gray-100">{{ user.email }}</p>
          <p class="text-sm text-gray-500 dark:text-gray-400">{{ t('admin.users.currentBalance') }}: ${{ formatBalance(user.balance) }}</p>
        </div>
      </div>

      <div v-if="operation === 'subtract'" class="admin-form-section space-y-3">
        <div>
          <label for="refund-recharge" class="input-label">{{ t('admin.users.refundSourceRecharge') }}</label>
          <select id="refund-recharge" v-model.number="sourceRechargeID" class="input" required :disabled="rechargesLoading || rechargesFailed || submitting">
            <option value="" disabled>{{ t('admin.users.selectRefundSourceRecharge') }}</option>
            <option v-for="recharge in rechargeOptions" :key="recharge.id" :value="recharge.id" :disabled="!isRefundable(recharge)">
              {{ rechargeLabel(recharge) }}
            </option>
          </select>
        </div>
        <p v-if="rechargesLoading" role="status" class="text-sm text-gray-500 dark:text-gray-400">{{ t('common.loading') }}</p>
        <div v-else-if="rechargesFailed" role="alert" class="flex items-center justify-between gap-3 text-sm text-red-600 dark:text-red-400">
          <span>{{ t('admin.users.failedToLoadRefundableRecharges') }}</span>
          <button type="button" data-testid="recharges-retry" class="btn btn-secondary shrink-0" @click="loadRecharges(currentPage)">{{ t('common.retry') }}</button>
        </div>
        <p v-else-if="!recharges.length" class="text-sm text-gray-500 dark:text-gray-400">{{ t('admin.users.noRefundableRecharges') }}</p>
        <div v-if="totalPages > 1" class="flex items-center justify-between gap-2 text-sm">
          <button type="button" class="btn btn-secondary" :disabled="rechargesLoading || submitting || currentPage <= 1" @click="loadRecharges(currentPage - 1)">{{ t('pagination.previous') }}</button>
          <span class="text-gray-500 dark:text-gray-400">{{ currentPage }} / {{ totalPages }}</span>
          <button type="button" data-testid="recharges-next" class="btn btn-secondary" :disabled="rechargesLoading || submitting || currentPage >= totalPages" @click="loadRecharges(currentPage + 1)">{{ t('pagination.next') }}</button>
        </div>
        <div v-if="selectedRecharge" class="space-y-3 text-sm">
          <dl class="grid grid-cols-2 gap-x-3 gap-y-2">
            <dt class="text-gray-500 dark:text-gray-400">{{ t('admin.users.refundOriginalAmount') }}</dt>
            <dd class="text-right font-medium text-gray-900 dark:text-gray-100">${{ formatBalance(selectedRecharge.amount) }}</dd>
            <dt class="text-gray-500 dark:text-gray-400">{{ t('admin.users.refundAlreadyRefunded') }}</dt>
            <dd class="text-right text-gray-900 dark:text-gray-100">${{ formatBalance(selectedRecharge.refunded_amount) }}</dd>
            <dt class="text-gray-500 dark:text-gray-400">{{ t('admin.users.refundRemainingAmount') }}</dt>
            <dd class="text-right font-medium text-gray-900 dark:text-gray-100">${{ formatBalance(selectedRecharge.refundable_amount) }}</dd>
            <template v-if="selectedRecharge.rebate_amount !== null">
              <dt class="text-gray-500 dark:text-gray-400">{{ t('admin.users.refundOriginalRebate') }}</dt>
              <dd class="text-right text-gray-900 dark:text-gray-100">${{ formatBalance(selectedRecharge.rebate_amount) }}</dd>
            </template>
          </dl>
          <p v-if="selectedRecharge.notes" class="break-words text-gray-500 dark:text-gray-400">{{ selectedRecharge.notes }}</p>
          <p v-if="selectedRecharge.rebate_status === 'unknown'" role="status" class="text-amber-700 dark:text-amber-400">{{ t('admin.users.refundUnknownRebate') }}</p>
          <p v-else-if="selectedRecharge.rebate_status === 'none'" class="text-gray-500 dark:text-gray-400">{{ t('admin.users.refundNoRebate') }}</p>
          <p v-else class="text-gray-500 dark:text-gray-400">{{ t('admin.users.refundRebateHint') }}</p>
          <p v-if="selectedRecharge.blocked_reason" role="alert" class="text-amber-700 dark:text-amber-400">{{ blockedReasonLabel(selectedRecharge.blocked_reason) }}</p>
        </div>
      </div>

      <div class="admin-form-section">
        <label for="balance-amount" class="input-label">{{ operation === 'add' ? t('admin.users.depositAmount') : t('admin.users.withdrawAmount') }}</label>
        <div class="relative flex gap-2">
          <div class="relative flex-1">
            <div class="absolute left-3 top-1/2 -translate-y-1/2 font-medium text-gray-500">$</div>
            <input id="balance-amount" v-model.number="form.amount" type="number" step="any" min="0" :max="operation === 'subtract' && !retryRefund ? maxRefundAmount : undefined" required class="input pl-8" :disabled="submitting" />
          </div>
          <button v-if="operation === 'subtract'" type="button" data-testid="refund-all" class="btn btn-secondary whitespace-nowrap" :disabled="!selectedRecharge || !isRefundable(selectedRecharge) || rechargesLoading || rechargesFailed || submitting" @click="fillAllBalance">{{ t('admin.users.withdrawAll') }}</button>
        </div>
      </div>
      <div class="admin-form-section">
        <label for="balance-notes" class="input-label">{{ t('admin.users.notes') }}</label>
        <textarea id="balance-notes" v-model="form.notes" rows="3" class="input" :disabled="submitting"></textarea>
      </div>
      <div v-if="form.amount > 0" class="admin-surface p-4">
        <div class="flex items-center justify-between text-sm">
          <span class="text-gray-700 dark:text-gray-300">{{ t('admin.users.newBalance') }}:</span>
          <span class="font-bold text-gray-900 dark:text-gray-100">${{ formatBalance(calculateNewBalance()) }}</span>
        </div>
      </div>
    </form>
    <template #footer>
      <div class="flex justify-end gap-3">
        <button class="btn btn-secondary" @click="handleClose">{{ t('common.cancel') }}</button>
        <button type="submit" form="balance-form" :disabled="!canSubmit" class="btn" :class="operation === 'add' ? 'bg-emerald-600 text-white' : 'btn-danger'">{{ submitting ? t('common.saving') : t('common.confirm') }}</button>
      </div>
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
