<template>
  <PDialog :open="show" :title="t(`admin.subscriptions.bulk.${currentAction}`)" :close-label="t('common.close')"
    :dismissible="canClose" @close="handleClose">
    <form id="bulk-subscription-action-form" class="subscription-bulk-form" novalidate @submit.prevent="submit">
      <div>
        <p class="subscription-bulk-label">{{ t('admin.subscriptions.bulk.confirmTargets', { count: targets.length }) }}</p>
        <ul class="subscription-bulk-targets">
          <li v-for="subscription in targets" :key="subscription.id">
            <span>{{ subscription.email || `#${subscription.id}` }}</span>
            <small>{{ subscription.group || t('admin.subscriptions.bulk.groupFallback', { id: subscription.groupId }) }} <span v-if="subscription.email"> · #{{ subscription.id }}</span></small>
          </li>
        </ul>
      </div>
      <fieldset :disabled="parametersLocked" class="subscription-bulk-parameters">
        <PNumberInput v-if="currentAction === 'extend'" id="bulk-subscription-days" v-model="days" :precision="0"
          :min="-36500" :max="36500" :label="t('admin.subscriptions.form.adjustDays')" :disabled="parametersLocked"
          :placeholder="t('admin.subscriptions.adjustDaysPlaceholder')" :help="t('admin.subscriptions.bulk.extendHint')"
          @validity-change="daysValid = $event.valid" />
        <template v-else-if="currentAction === 'reset_quota'">
          <legend class="subscription-bulk-label">{{ t('admin.subscriptions.bulk.resetWindows') }}</legend>
          <div class="subscription-bulk-windows">
            <PCheckbox v-for="window in quotaWindows" :key="window" v-model="windows[window]" :name="window"
              :label="t(`admin.subscriptions.${window}`)" :disabled="parametersLocked" />
          </div>
          <p class="subscription-bulk-hint">{{ t('admin.subscriptions.bulk.resetHint') }}</p>
        </template>
        <PInlineAlert v-else tone="warning">{{ t(`admin.subscriptions.bulk.${currentAction}Hint`) }}</PInlineAlert>
      </fieldset>
      <PInlineAlert v-if="validationError && !parametersLocked" tone="danger" urgent>{{ validationError }}</PInlineAlert>
      <PInlineAlert v-if="requestError" tone="danger" urgent>
        <p>{{ requestError }}</p><p v-if="pendingOperation">{{ t('admin.subscriptions.bulk.retryHint') }}</p>
      </PInlineAlert>
      <div v-if="result" class="subscription-bulk-result" aria-live="polite">
        <PInlineAlert :tone="result.failed_count ? 'warning' : 'success'">{{ t('admin.subscriptions.bulk.result', { success: result.success_count, failed: result.failed_count }) }}</PInlineAlert>
        <ul v-if="failedResults.length" class="subscription-bulk-failures">
          <li v-for="item in failedResults" :key="item.subscription_id">
            <strong>{{ failedTargetLabel(item.subscription_id) }}</strong>
            <p>{{ item.error || t('admin.subscriptions.bulk.itemFailed') }}</p>
          </li>
        </ul>
      </div>
    </form>
    <template #footer>
      <PButton :disabled="!canClose" @click="handleClose">{{ result ? t('common.close') : t('common.cancel') }}</PButton>
      <PButton v-if="!result" type="submit" form="bulk-subscription-action-form" :variant="currentAction === 'revoke' ? 'danger' : 'primary'"
        :loading="submitting" :disabled="!pendingOperation && (!!validationError || !daysValid)">
        {{ submitting ? t('common.processing') : pendingOperation ? t('admin.subscriptions.bulk.retry') : t('admin.subscriptions.bulk.confirm') }}
      </PButton>
    </template>
  </PDialog>
</template>
<script setup lang="ts">
import { computed, reactive, ref, shallowRef, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { adminAPI } from '@/api/admin'
import type { SubscriptionBulkAction, SubscriptionBulkActionRequest, SubscriptionBulkActionResult } from '@/api/admin/subscriptions'
import { PButton, PCheckbox, PDialog, PInlineAlert, PNumberInput } from '@/components/passion'
import type { UserSubscription } from '@/types'
import { completeBulkSubscriptionOperation, prepareBulkSubscriptionOperation, type BulkSubscriptionOperation } from './bulkSubscriptionOperation'

const props = defineProps<{
  show: boolean
  action: SubscriptionBulkAction
  subscriptions: UserSubscription[]
}>()

const emit = defineEmits<{
  close: []
  completed: [result: SubscriptionBulkActionResult]
}>()

const { t } = useI18n()
const quotaWindows = ['daily', 'weekly', 'monthly'] as const
const days = ref<number | null>(30)
const daysValid = ref(true)
const windows = reactive({ daily: true, weekly: true, monthly: true })
const submitting = ref(false)
const requestError = ref('')
const result = shallowRef<SubscriptionBulkActionResult | null>(null)
const pendingOperation = shallowRef<BulkSubscriptionOperation | null>(null)
const targets = ref<{ id: number; email?: string; group?: string; groupId: number }[]>([])
const submittedAction = ref<SubscriptionBulkAction | null>(null)

const currentAction = computed(() => submittedAction.value ?? props.action)
const parametersLocked = computed(() => submitting.value || !!pendingOperation.value || !!result.value)
const canClose = computed(() => !submitting.value)
const failedResults = computed(() => result.value?.results.filter(item => !item.success) ?? [])
const validationError = computed(() => {
  if (targets.value.length === 0) return t('admin.subscriptions.bulk.selectionRequired')
  if (targets.value.length > 100) return t('admin.subscriptions.bulk.selectionLimit')
  if (currentAction.value === 'extend') {
    const value = Number(days.value)
    if (!daysValid.value || !Number.isInteger(value) || value === 0 || Math.abs(value) > 36500) {
      return t('admin.subscriptions.bulk.invalidDays')
    }
  }
  if (currentAction.value === 'reset_quota' && !quotaWindows.some(window => windows[window])) {
    return t('admin.subscriptions.bulk.selectWindow')
  }
  return ''
})

watch(() => props.subscriptions, subscriptions => {
  if (parametersLocked.value) return
  targets.value = subscriptions.map(subscription => ({
    id: subscription.id,
    email: subscription.user?.email,
    group: subscription.group?.name,
    groupId: subscription.group_id
  }))
}, { immediate: true })

function handleClose() {
  if (canClose.value) emit('close')
}

function failedTargetLabel(id: number) {
  const target = targets.value.find(item => item.id === id)
  return target?.email ? `${target.email} · #${id}` : `#${id}`
}

async function submit() {
  if (submitting.value || result.value) return
  if (!pendingOperation.value) {
    if (validationError.value) return
    const request: SubscriptionBulkActionRequest = {
      subscription_ids: targets.value.map(subscription => subscription.id),
      action: props.action
    }
    if (request.action === 'extend') request.days = Number(days.value)
    if (request.action === 'reset_quota') Object.assign(request, { ...windows })
    pendingOperation.value = prepareBulkSubscriptionOperation(request)
    submittedAction.value = request.action
  }

  const operation = pendingOperation.value
  submitting.value = true
  requestError.value = ''
  try {
    result.value = await adminAPI.subscriptions.bulkAction(operation.request, operation.key)
    completeBulkSubscriptionOperation(operation)
    pendingOperation.value = null
    emit('completed', result.value)
  } catch (error: unknown) {
    const failure = error as { status?: number; message?: string; response?: { status?: number; data?: { message?: string } } }
    requestError.value = failure?.message || failure?.response?.data?.message || t('admin.subscriptions.bulk.requestFailed')
    const status = failure?.status ?? failure?.response?.status
    // A timeout, server error or in-progress conflict may arrive after writes.
    // Retry the frozen payload and key until a definitive result is available.
    if (!operation.outcomeUncertain && status && status >= 400 && status < 500 && status !== 408 && status !== 409) {
      completeBulkSubscriptionOperation(operation)
      pendingOperation.value = null
      submittedAction.value = null
    } else {
      operation.outcomeUncertain = true
    }
  } finally {
    submitting.value = false
  }
}
</script>

<style scoped>
.subscription-bulk-form, .subscription-bulk-parameters, .subscription-bulk-result { display: grid; gap: 16px; min-width: 0; }
.subscription-bulk-parameters { padding: 0; border: 0; }
.subscription-bulk-label { margin-bottom: 8px; font-size: 13px; font-weight: 500; color: var(--p-color-text); }
.subscription-bulk-targets { max-height: 192px; overflow-y: auto; border-block: 1px solid var(--p-color-border-subtle); }
.subscription-bulk-targets li { display: grid; gap: 3px; padding: 10px 0; overflow-wrap: anywhere; font-size: 13px; }
.subscription-bulk-targets li + li { border-top: 1px solid var(--p-color-border-subtle); }
.subscription-bulk-targets small, .subscription-bulk-hint { color: var(--p-color-text-secondary); font-size: 12px; line-height: 1.5; }
.subscription-bulk-windows { display: flex; flex-wrap: wrap; gap: 16px; }
.subscription-bulk-failures { display: grid; gap: 12px; max-height: 192px; overflow-y: auto; font-size: 13px; overflow-wrap: anywhere; }
.subscription-bulk-failures li { padding-left: 12px; border-left: 2px solid var(--p-color-danger); }
.subscription-bulk-failures p { margin-top: 4px; color: var(--p-color-text-secondary); }
</style>
