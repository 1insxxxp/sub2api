<template>
  <PDialog :open="show" :title="plan ? t('payment.admin.editPlan') : t('payment.admin.createPlan')"
    :close-label="t('common.close')" width="wide" @close="emit('close')">
    <form id="plan-form" class="plan-editor" @submit.prevent="handleSavePlan">
      <div class="plan-editor-grid">
        <PFormField v-slot="field" id="plan-name" :label="t('payment.admin.planName')" required>
          <PInput :id="field.controlId" v-model="planForm.name" name="name" required />
        </PFormField>
        <PFormField v-slot="field" id="plan-group" :label="t('payment.admin.group')" required>
          <PSelect :id="field.controlId" v-model="planForm.group_id" :label="t('payment.admin.group')"
            :options="groupOptions" :placeholder="t('payment.admin.selectGroup')" aria-required="true" />
        </PFormField>
      </div>

      <section v-if="selectedGroupInfo" class="plan-group-summary" :aria-label="t('payment.admin.group')">
        <div>
          <GroupBadge :name="selectedGroupInfo.name" :platform="selectedGroupInfo.platform" :rate-multiplier="selectedGroupInfo.rate_multiplier" />
        </div>
        <dl>
          <div><dt>{{ t('payment.admin.dailyLimit') }}</dt><dd>{{ selectedGroupInfo.daily_limit_usd != null ? '$' + selectedGroupInfo.daily_limit_usd : t('payment.admin.unlimited') }}</dd></div>
          <div><dt>{{ t('payment.admin.weeklyLimit') }}</dt><dd>{{ selectedGroupInfo.weekly_limit_usd != null ? '$' + selectedGroupInfo.weekly_limit_usd : t('payment.admin.unlimited') }}</dd></div>
          <div><dt>{{ t('payment.admin.monthlyLimit') }}</dt><dd>{{ selectedGroupInfo.monthly_limit_usd != null ? '$' + selectedGroupInfo.monthly_limit_usd : t('payment.admin.unlimited') }}</dd></div>
        </dl>
      </section>

      <PFormField v-slot="field" id="plan-description" :label="t('payment.admin.planDescription')" required>
        <PTextarea :id="field.controlId" v-model="planForm.description" name="description" :rows="2" required />
      </PFormField>
      <div class="plan-editor-grid">
        <PFormField v-slot="field" id="plan-price" :label="t('payment.admin.price')" required>
          <PNumberInput :id="field.controlId" v-model="planForm.price" name="price" :step="0.01" :min="0.01" required />
          <p v-if="subscriptionCnyPreview" class="p-help" data-test="plan-price-preview">
            {{ t('payment.admin.subscriptionCnyPayPreview', { amount: subscriptionCnyPreview.amount }) }}
            <span v-if="subscriptionCnyPreview.feeRate > 0">
              {{ t('payment.admin.subscriptionCnyPayPreviewWithFee', { feeRate: subscriptionCnyPreview.feeRate, total: subscriptionCnyPreview.total }) }}
            </span>
          </p>
        </PFormField>
        <PFormField v-slot="field" id="plan-original-price" :label="t('payment.admin.originalPrice')">
          <PNumberInput :id="field.controlId" v-model="planForm.original_price" name="original_price" :step="0.01" :min="0" />
        </PFormField>
      </div>
      <div class="plan-editor-grid">
        <PFormField v-slot="field" id="plan-validity" :label="t('payment.admin.validity')" required>
          <PNumberInput :id="field.controlId" v-model="planForm.validity_days" name="validity_days" :min="1" required />
        </PFormField>
        <PFormField v-slot="field" id="plan-validity-unit" :label="t('payment.admin.validityUnit')" required>
          <PSelect :id="field.controlId" :model-value="planForm.validity_unit" :label="t('payment.admin.validityUnit')"
            :options="validityUnitOptions" @update:model-value="planForm.validity_unit = $event || 'days'" />
        </PFormField>
      </div>
      <div class="plan-editor-grid">
        <PFormField v-slot="field" id="plan-sort-order" :label="t('payment.admin.sortOrder')">
          <PNumberInput :id="field.controlId" v-model="planForm.sort_order" name="sort_order" :min="0" />
        </PFormField>
        <PFormField v-slot="field" id="plan-currency" :label="t('payment.admin.currency')" :help="t('payment.admin.currencyHint')">
          <PInput :id="field.controlId" v-model="planForm.currency" name="currency" maxlength="3" class="uppercase"
            :placeholder="t('payment.admin.currencyPlaceholder')" :aria-describedby="field.describedBy" />
        </PFormField>
      </div>
      <PFormField v-slot="field" id="plan-features" :label="t('payment.admin.features')" :help="t('payment.admin.featuresHint')">
        <PTextarea :id="field.controlId" v-model="planFeaturesText" name="features" :rows="3"
          :placeholder="t('payment.admin.featuresPlaceholder')" :aria-describedby="field.describedBy" />
      </PFormField>
      <PSwitch v-model="planForm.for_sale" :label="t('payment.admin.forSale')" />
    </form>
    <template #footer>
      <div class="flex justify-end gap-3">
        <PButton @click="emit('close')">{{ t('common.cancel') }}</PButton>
        <PButton type="submit" form="plan-form" :loading="saving" variant="primary">{{ saving ? t('common.saving') : t('common.save') }}</PButton>
      </div>
    </template>
  </PDialog>
</template>

<script setup lang="ts">
import { ref, reactive, computed, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores/app'
import { adminPaymentAPI } from '@/api/admin/payment'
import type { AdminPaymentConfig } from '@/api/admin/payment'
import { extractApiErrorMessage } from '@/utils/apiError'
import { formatPaymentAmount } from '@/components/payment/currency'
import type { SubscriptionPlan } from '@/types/payment'
import type { AdminGroup } from '@/types'
import { PButton, PDialog, PFormField, PInput, PNumberInput, PSelect, PSwitch, PTextarea } from '@/components/passion'
import GroupBadge from '@/components/common/GroupBadge.vue'

const props = defineProps<{
  show: boolean
  plan: SubscriptionPlan | null
  groups: AdminGroup[]
  paymentConfig?: AdminPaymentConfig | null
}>()

const emit = defineEmits<{
  close: []
  saved: []
}>()

const { t } = useI18n()
const appStore = useAppStore()

const saving = ref(false)
const planForm = reactive({ name: '', group_id: null as number | null, description: '', price: 0 as number | null, original_price: 0 as number | null, currency: '', validity_days: 30 as number | null, validity_unit: 'days', sort_order: 0 as number | null, for_sale: true })
const planFeaturesText = ref('')

const validityUnitOptions = computed(() => [
  { value: 'days', label: t('payment.admin.days') },
  { value: 'weeks', label: t('payment.admin.weeks') },
  { value: 'months', label: t('payment.admin.months') },
])

const groupOptions = computed(() =>
  props.groups
    .filter(g => g.subscription_type === 'subscription')
    .map(g => ({
      value: g.id,
      label: `${g.name} — ${g.platform} (${g.rate_multiplier}x)`,
      platform: g.platform,
    })),
)

const selectedGroupInfo = computed(() => {
  if (!planForm.group_id) return null
  return props.groups.find(g => g.id === planForm.group_id) || null
})

function roundCnyAmount(value: number): number {
  return Math.round(value * 100) / 100
}

function ceilCnyAmount(value: number): number {
  return Math.ceil(value * 100) / 100
}

const subscriptionCnyPreview = computed(() => {
  const price = Number(planForm.price) || 0
  const rate = Number(props.paymentConfig?.subscription_usd_to_cny_rate) || 0
  if (price <= 0 || rate <= 0) return null

  const amount = roundCnyAmount(price * rate)
  const feeRate = Number(props.paymentConfig?.recharge_fee_rate) || 0
  const fee = feeRate > 0 ? ceilCnyAmount((amount * feeRate) / 100) : 0
  const total = feeRate > 0 ? roundCnyAmount(amount + fee) : amount

  return {
    amount: formatPaymentAmount(amount, 'CNY'),
    feeRate,
    total: formatPaymentAmount(total, 'CNY'),
  }
})

// Reset form when dialog opens
watch(() => props.show, (visible) => {
  if (!visible) return
  if (props.plan) {
    Object.assign(planForm, { name: props.plan.name, group_id: props.plan.group_id, description: props.plan.description, price: props.plan.price, original_price: props.plan.original_price || 0, currency: props.plan.currency || '', validity_days: props.plan.validity_days, validity_unit: props.plan.validity_unit || 'days', sort_order: props.plan.sort_order || 0, for_sale: props.plan.for_sale })
    planFeaturesText.value = (props.plan.features || []).join('\n')
  } else {
    Object.assign(planForm, { name: '', group_id: null, description: '', price: 0, original_price: 0, currency: '', validity_days: 30, validity_unit: 'days', sort_order: 0, for_sale: true })
    planFeaturesText.value = ''
  }
}, { immediate: true })

/** Build request payload with snake_case keys matching backend JSON tags */
function buildPlanPayload() {
  const features = planFeaturesText.value.split('\n').map(f => f.trim()).filter(Boolean).join('\n')
  return {
    name: planForm.name,
    group_id: planForm.group_id,
    description: planForm.description,
    price: planForm.price ?? 0,
    original_price: planForm.original_price || 0,
    currency: planForm.currency.trim().toUpperCase(),
    validity_days: planForm.validity_days ?? 0,
    validity_unit: planForm.validity_unit,
    sort_order: planForm.sort_order ?? 0,
    for_sale: planForm.for_sale,
    features,
  }
}

async function handleSavePlan() {
  if (!planForm.group_id) {
    appStore.showError(t('payment.admin.groupRequired'))
    return
  }
  if (!planForm.price || planForm.price <= 0) {
    appStore.showError(t('payment.admin.priceRequired'))
    return
  }
  if (!planForm.validity_days || planForm.validity_days < 1) {
    appStore.showError(t('payment.admin.validityRequired'))
    return
  }
  saving.value = true
  try {
    const data = buildPlanPayload()
    if (props.plan) { await adminPaymentAPI.updatePlan(props.plan.id, data) }
    else { await adminPaymentAPI.createPlan(data) }
    appStore.showSuccess(t('common.saved'))
    emit('close')
    emit('saved')
  } catch (err: unknown) { appStore.showError(extractApiErrorMessage(err, t('common.error'))) }
  finally { saving.value = false }
}
</script>

<style scoped>
.plan-editor { display: grid; min-width: 0; gap: var(--p-space-16); }
.plan-editor-grid { display: grid; min-width: 0; gap: var(--p-space-16); }
.plan-group-summary { display: grid; gap: var(--p-space-12); padding-block: var(--p-space-16); border-block: 1px solid var(--p-color-border-subtle); }
.plan-group-summary dl { display: grid; gap: var(--p-space-8); font: var(--p-type-caption); }
.plan-group-summary dl > div { display: flex; justify-content: space-between; gap: var(--p-space-8); }
.plan-group-summary dt { color: var(--p-color-text-secondary); }
.plan-group-summary dd { margin: 0; font-variant-numeric: tabular-nums; overflow-wrap: anywhere; }
@media (min-width: 640px) {
  .plan-editor-grid { grid-template-columns: repeat(2, minmax(0, 1fr)); }
  .plan-group-summary dl { grid-template-columns: repeat(3, minmax(0, 1fr)); gap: var(--p-space-16); }
}
</style>
