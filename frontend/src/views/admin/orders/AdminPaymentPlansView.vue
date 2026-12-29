<template>
  <AppLayout>
    <TablePageLayout v-bind="appearance" passion class="passion-ui payment-plans">
      <template #header>
        <PPageHeader :title="t('nav.paymentPlans')">
          <template #actions>
            <PIconButton icon="refresh" :label="t('common.refresh')" :loading="plansLoading" @click="loadPlans" />
            <PButton variant="primary" @click="openPlanEdit(null)">
              <template #leading><PIcon name="plus" /></template>
              {{ t('payment.admin.createPlan') }}
            </PButton>
          </template>
        </PPageHeader>
      </template>

      <template #table>
      <PDataTable :columns="planColumns" :rows="plans" :loading="plansLoading" row-key="id" :caption="t('nav.paymentPlans')" :desktop-from="768" mobile-layout="records">
        <template #empty>
          <PEmptyState :title="t('payment.admin.noData')" illustration="empty" />
        </template>
        <template #cell-name="{ value, row }">
          <span class="payment-plan-name" :class="getPlanNameClass(row.group_id)">{{ value }}</span>
        </template>
        <template #cell-group_id="{ value }">
          <span v-if="isGroupMissing(value)" class="payment-plan-group-missing">
            <span>#{{ value }}</span>
            <PBadge tone="danger">{{ t('payment.admin.groupMissing') }}</PBadge>
          </span>
          <GroupBadge
            v-else-if="getGroup(value)"
            :name="getGroup(value)!.name"
            :platform="getGroup(value)!.platform"
            :rate-multiplier="getGroup(value)!.rate_multiplier"
          />
          <span v-else class="payment-plan-secondary">-</span>
        </template>
        <template #cell-price="{ value, row }">
          <div class="payment-plan-price">
            <strong>{{ planCurrencySymbol(row.currency) }}{{ (value ?? 0).toFixed(2) }}</strong>
            <span v-if="row.currency" class="payment-plan-secondary">{{ row.currency }}</span>
            <span v-if="row.original_price" class="payment-plan-original-price">{{ planCurrencySymbol(row.currency) }}{{ row.original_price.toFixed(2) }}</span>
          </div>
        </template>
        <template #cell-validity_days="{ value, row }">
          <span class="payment-plan-secondary">{{ value }} {{ t('payment.admin.' + (row.validity_unit || 'days')) }}</span>
        </template>
        <template #cell-for_sale="{ value, row }">
          <PSwitch :model-value="value" :label="`${t('payment.admin.forSale')} · ${row.name}`" hide-label
            :loading="pendingSaleIds.has(row.id)" @update:model-value="toggleForSale(row)" />
        </template>
        <template #row-actions="{ row }">
          <div class="payment-plan-actions">
            <PIconButton icon="edit" :label="t('common.edit')" @click="openPlanEdit(row)" />
            <PIconButton icon="trash" :label="t('common.delete')" class="admin-inline-action-danger" @click="confirmDeletePlan(row)" />
          </div>
        </template>
      </PDataTable>
      </template>
    </TablePageLayout>

    <!-- Plan Edit Dialog -->
    <PlanEditDialog :show="showPlanDialog" :plan="editingPlan" :groups="groups" :payment-config="paymentConfig" @close="showPlanDialog = false" @saved="loadPlans" />

    <ConfirmDialog :show="showDeletePlanDialog" :title="t('payment.admin.deletePlan')" :message="t('payment.admin.deletePlanConfirm')" :confirm-text="t('common.delete')" danger @confirm="handleDeletePlan" @cancel="showDeletePlanDialog = false" />
  </AppLayout>
</template>

<script setup lang="ts">
import { PBadge, PButton, PDataTable, PEmptyState, PIcon, PIconButton, PPageHeader, PSwitch, type PDataTableColumn } from '@/components/passion'
import { ref, computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores/app'
import { adminPaymentAPI } from '@/api/admin/payment'
import type { AdminPaymentConfig } from '@/api/admin/payment'
import { extractI18nErrorMessage } from '@/utils/apiError'
import adminAPI from '@/api/admin'
import type { SubscriptionPlan } from '@/types/payment'
import type { AdminGroup } from '@/types'
import AppLayout from '@/components/layout/AppLayout.vue'
import TablePageLayout from '@/components/layout/TablePageLayout.vue'
import ConfirmDialog from '@/components/common/ConfirmDialog.vue'
import GroupBadge from '@/components/common/GroupBadge.vue'
import PlanEditDialog from './PlanEditDialog.vue'
import { currencySymbol } from '@/components/payment/currency'
import { platformTextClass } from '@/utils/platformColors'
import { usePassionAppearance } from '@/composables/usePassionAppearance'

const { t } = useI18n()
const appStore = useAppStore()
const appearance = usePassionAppearance()

function planCurrencySymbol(currency?: string): string {
  return currencySymbol(currency || 'USD')
}

// ==================== Groups ====================

const groups = ref<AdminGroup[]>([])
const paymentConfig = ref<AdminPaymentConfig | null>(null)

async function loadGroups() {
  try {
    groups.value = await adminAPI.groups.getAll()
  } catch { /* ignore */ }
}

async function loadPaymentConfig() {
  try {
    const res = await adminPaymentAPI.getConfig()
    paymentConfig.value = res.data
  } catch { /* preview only */ }
}

function getGroup(id: number): AdminGroup | undefined {
  return groups.value.find(g => g.id === id)
}

function isGroupMissing(id: number): boolean {
  return id > 0 && !groups.value.find(g => g.id === id)
}

function getPlanNameClass(groupId: number): string {
  const group = getGroup(groupId)
  return group ? platformTextClass(group.platform) : 'text-gray-900 dark:text-white'
}


// ==================== Plans ====================

const plansLoading = ref(false)
const plans = ref<SubscriptionPlan[]>([])
const pendingSaleIds = ref(new Set<number>())
const showPlanDialog = ref(false)
const showDeletePlanDialog = ref(false)
const editingPlan = ref<SubscriptionPlan | null>(null)
const deletingPlanId = ref<number | null>(null)

const planColumns = computed((): PDataTableColumn[] => [
  { key: 'id', label: 'ID', mobileRole: 'detail' },
  { key: 'name', label: t('payment.admin.planName'), mobileRole: 'identity' },
  { key: 'group_id', label: t('payment.admin.group'), mobileRole: 'summary' },
  { key: 'price', label: t('payment.admin.price'), mobileRole: 'summary', align: 'end' },
  { key: 'validity_days', label: t('payment.admin.validity'), mobileRole: 'summary' },
  { key: 'for_sale', label: t('payment.admin.forSale'), mobileRole: 'status' },
  { key: 'sort_order', label: t('payment.admin.sortOrder'), mobileRole: 'detail', align: 'end' },
  { key: 'actions', label: t('common.actions'), mobileRole: 'actions', align: 'end' },
])

async function loadPlans() {
  plansLoading.value = true
  try {
    const res = await adminPaymentAPI.getPlans()
    // Backend returns features as newline-separated string; parse to array
    plans.value = (res.data || []).map((p: Omit<SubscriptionPlan, 'features'> & { features: string | string[] }) => ({
      ...p,
      features: typeof p.features === 'string'
        ? p.features.split('\n').map((f: string) => f.trim()).filter(Boolean)
        : (p.features || []),
    }))
  }
  catch (err: unknown) { appStore.showError(extractI18nErrorMessage(err, t, 'payment.errors', t('common.error'))) }
  finally { plansLoading.value = false }
}

function openPlanEdit(plan: SubscriptionPlan | null) {
  editingPlan.value = plan
  showPlanDialog.value = true
}


/** Quick toggle for_sale from the list */
async function toggleForSale(plan: SubscriptionPlan) {
  if (pendingSaleIds.value.has(plan.id)) return
  const next = !plan.for_sale
  pendingSaleIds.value.add(plan.id)
  try {
    await adminPaymentAPI.updatePlan(plan.id, { for_sale: next })
    plan.for_sale = next
  } catch (err: unknown) {
    appStore.showError(extractI18nErrorMessage(err, t, 'payment.errors', t('common.error')))
  } finally {
    pendingSaleIds.value.delete(plan.id)
  }
}

function confirmDeletePlan(plan: SubscriptionPlan) { deletingPlanId.value = plan.id; showDeletePlanDialog.value = true }
async function handleDeletePlan() {
  if (!deletingPlanId.value) return
  try { await adminPaymentAPI.deletePlan(deletingPlanId.value); appStore.showSuccess(t('common.deleted')); showDeletePlanDialog.value = false; loadPlans() }
  catch (err: unknown) { appStore.showError(extractI18nErrorMessage(err, t, 'payment.errors', t('common.error'))) }
}

// ==================== Lifecycle ====================

onMounted(() => {
  loadGroups()
  loadPaymentConfig()
  loadPlans()
})
</script>

<style scoped>
.payment-plans { min-width: 0; }
.payment-plans :deep(.p-data-table) { min-width: 0; }
.payment-plan-name { display: block; min-width: 0; color: var(--p-color-text); font: var(--p-type-label); font-weight: 600; overflow-wrap: anywhere; }
.payment-plan-group-missing { display: flex; min-width: 0; align-items: center; flex-wrap: wrap; gap: var(--p-space-8); color: var(--p-color-text-secondary); font: var(--p-type-label); }
.payment-plan-price { display: grid; min-width: 0; justify-items: end; gap: 2px; font-variant-numeric: tabular-nums; }
.payment-plan-price strong { color: var(--p-color-text); font: var(--p-type-label); font-weight: 600; }
.payment-plan-secondary { color: var(--p-color-text-secondary); font: var(--p-type-caption); }
.payment-plan-original-price { color: var(--p-color-text-tertiary); font: var(--p-type-caption); text-decoration: line-through; }
.payment-plan-actions { display: flex; align-items: center; justify-content: flex-end; gap: var(--p-space-4); }
@media (max-width: 767px) {
  .payment-plans :deep(.p-page-header .p-actions) { width: 100%; justify-content: space-between; }
  .payment-plans :deep(.p-page-header .p-actions .p-button) { flex: 1 1 auto; }
  .payment-plan-price { justify-items: start; }
  .payment-plan-actions { justify-content: flex-start; }
}
</style>
