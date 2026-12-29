<template>
  <AppLayout>
    <div class="passion-ui admin-workbench-page admin-workbench-console" v-bind="appearance">
      <PPageHeader :title="t('adminWorkbench.title')" :description="t('adminWorkbench.description')" />
      <PInlineAlert v-if="accessFailed" tone="danger" urgent>
        {{ t('userSupport.errors.accessUnavailable') }}
        <template #actions><PButton @click="refreshWorkbenchAccess">{{ t('userSupport.permission.retry') }}</PButton></template>
      </PInlineAlert>
      <PTabs v-if="workbenchTabs.length" :key="actorIdentity" :model-value="activeTab" :items="tabItems"
        :label="t('adminWorkbench.tabs.label')" data-test="workbench-navigation" @update:model-value="selectTab">
        <template #panel="tab">
          <section v-if="tab.active && tab.value === 'commission' && workbenchAccess?.commission" data-test="workbench-commission-panel">
            <SubAdminCommissionPanel />
          </section>
          <section v-if="tab.active && tab.value === 'affiliate-leaderboard' && workbenchAccess?.affiliate_leaderboard" data-test="workbench-affiliate-leaderboard-panel">
            <AdminAffiliateLeaderboardPanel />
          </section>
          <KeepAlive v-if="tab.value === 'balance-transfer'" :key="actorIdentity">
            <BalanceTransferPanel v-if="tab.active && workbenchAccess?.balance_transfer" data-test="workbench-balance-transfer-panel" />
          </KeepAlive>
          <section v-if="tab.active && tab.value === 'user-support' && canUseUserSupport" data-test="workbench-user-support-panel">
            <UserSupportPanel @access-denied="revokeUserSupport" />
          </section>
          <section v-if="tab.active && tab.value === 'trials' && canUseUserSupport" data-test="workbench-trials-panel">
            <TrialManagementPanel :key="actorIdentity" @pending-count="trialPendingCount = $event" @access-denied="revokeUserSupport" />
          </section>
          <section v-if="tab.active && tab.value === 'model-probes' && canUseUserSupport" data-test="workbench-model-probes-panel">
            <ModelProbePanel @access-denied="revokeUserSupport" />
          </section>
          <section v-if="tab.active && tab.value === 'qq-model-monitor' && auth.isAdmin" data-test="workbench-qq-model-monitor-panel">
            <QQModelMonitorPanel />
          </section>
        </template>
      </PTabs>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { getWorkbenchAccess, type WorkbenchAccess } from '@/api/admin/userSupport'
import AppLayout from '@/components/layout/AppLayout.vue'
import BalanceTransferPanel from '@/components/redeem/BalanceTransferPanel.vue'
import { PButton, PInlineAlert, PPageHeader, PTabs, type Tab } from '@/components/passion'
import { usePassionAppearance } from '@/composables/usePassionAppearance'
import SubAdminCommissionPanel from '@/components/admin/workbench/SubAdminCommissionPanel.vue'
import AdminAffiliateLeaderboardPanel from '@/components/admin/workbench/AdminAffiliateLeaderboardPanel.vue'
import UserSupportPanel from '@/components/admin/workbench/UserSupportPanel.vue'
import ModelProbePanel from '@/components/admin/workbench/ModelProbePanel.vue'
import QQModelMonitorPanel from '@/components/admin/workbench/QQModelMonitorPanel.vue'
import TrialManagementPanel from '@/components/admin/workbench/TrialManagementPanel.vue'
import { listTrials } from '@/api/admin/trials'

const { t } = useI18n()
const appearance = usePassionAppearance()
const route = useRoute()
const router = useRouter()
const auth = useAuthStore()
const actorIdentity = computed(() => `${auth.user?.id}:${auth.user?.role}:${auth.token ?? ''}`)
const workbenchAccess = ref<WorkbenchAccess | null>(null)
const accessFailed = ref(false)
const canUseUserSupport = computed(() => ['admin', 'sub_admin'].includes(auth.user?.role ?? '') && workbenchAccess.value?.user_support === true)
let accessVersion = 0
let supportRevocationVersion = 0
const trialPendingCount = ref(0)
let badgeController: AbortController | undefined

type WorkbenchTab = 'balance-transfer' | 'commission' | 'affiliate-leaderboard' | 'user-support' | 'trials' | 'model-probes' | 'qq-model-monitor'

const activeTab = ref<WorkbenchTab>('commission')
const workbenchTabs = computed(() => {
  const tabs: Tab<WorkbenchTab>[] = []
  const access = workbenchAccess.value
  if (access?.commission) tabs.push({ value: 'commission', label: t('adminWorkbench.tabs.commission') })
  if (access?.balance_transfer) tabs.push({ value: 'balance-transfer', label: t('adminWorkbench.tabs.balanceTransfer') })
  if (access?.affiliate_leaderboard) tabs.push({ value: 'affiliate-leaderboard', label: t('adminWorkbench.tabs.affiliateLeaderboard') })
  if (auth.isAdmin) tabs.push({ value: 'qq-model-monitor', label: t('qqModelMonitor.title') })
  if (canUseUserSupport.value) tabs.push(
    { value: 'user-support', label: t('userSupport.title') },
    { value: 'trials', label: t('onsiteSupport.admin.title') },
    { value: 'model-probes', label: t('modelProbes.title') },
  )
  return tabs
})
const workbenchTabIds = computed(() => workbenchTabs.value.map(tab => tab.value))
const tabItems = computed(() => workbenchTabs.value.map(tab => {
  if (tab.value !== 'trials' || trialPendingCount.value <= 0) return tab
  const count = trialPendingCount.value
  return { ...tab, count, countLabel: t('onsiteSupport.admin.pendingCount', { count }) }
}))

async function refreshWorkbenchAccess() {
  const requestVersion = ++accessVersion
  const supportVersion = supportRevocationVersion
  accessFailed.value = false
  if (!['admin', 'sub_admin'].includes(auth.user?.role ?? '')) return
  try {
    const value = await getWorkbenchAccess()
    if (requestVersion !== accessVersion) return
    workbenchAccess.value = {
      commission: value.commission === true,
      affiliate_leaderboard: value.affiliate_leaderboard === true,
      user_support: value.user_support === true && supportVersion === supportRevocationVersion,
      balance_transfer: value.balance_transfer === true
    }
  } catch {
    if (requestVersion !== accessVersion) return
    workbenchAccess.value = { commission: false, affiliate_leaderboard: false, user_support: false, balance_transfer: false }
    accessFailed.value = true
  }
}
watch(actorIdentity, () => {
  workbenchAccess.value = null
  void refreshWorkbenchAccess()
}, { immediate: true, flush: 'sync' })
watch(() => route.fullPath, refreshWorkbenchAccess)
watch([() => route.query.tab, workbenchTabIds], ([requested, available]) => {
  activeTab.value = typeof requested === 'string' && available.includes(requested as WorkbenchTab)
    ? requested as WorkbenchTab
    : available[0] ?? 'balance-transfer'
}, { immediate: true })
watch([canUseUserSupport, actorIdentity], async ([allowed], _previous, onCleanup) => {
  badgeController?.abort()
  trialPendingCount.value = 0
  if (!allowed) return
  const controller = new AbortController()
  badgeController = controller
  onCleanup(() => controller.abort())
  if (route.query.tab === 'trials') return
  try {
    const data = await listTrials({ status: 'pending', page: 1, page_size: 1 }, controller.signal)
    if (!controller.signal.aborted && activeTab.value !== 'trials') trialPendingCount.value = data.pending_count
  } catch (error) {
    if (controller.signal.aborted) return
    const failure = error as { status?: number; response?: { status?: number } }
    const status = failure?.status ?? failure?.response?.status
    if (status === 401 || status === 403) revokeUserSupport()
  }
}, { immediate: true })
onBeforeUnmount(() => { accessVersion++; badgeController?.abort() })

function revokeUserSupport() {
  supportRevocationVersion++
  if (workbenchAccess.value) workbenchAccess.value = { ...workbenchAccess.value, user_support: false }
}

function selectTab(tab: WorkbenchTab) {
  if (!workbenchTabIds.value.includes(tab)) return
  activeTab.value = tab
  void router.replace({ query: { ...route.query, tab } })
}

</script>

<style scoped>
.admin-workbench-console { display: grid; min-width: 0; gap: var(--p-space-20); background: transparent; }
.admin-workbench-console :deep(.p-tab-panel > section) { min-width: 0; }
</style>
