<template>
  <component :is="pageShell">
    <div v-bind="appearance" class="passion-ui user-workspace redeem-page">
      <PPageHeader v-if="!embedded" :title="t('redeem.title')" :description="t('redeem.description')" />
      <div class="redeem-shell">
        <section class="redeem-command-panel" :aria-label="t('redeem.title')">
          <div class="redeem-command-layout">
            <div class="redeem-overview" :aria-label="t('redeem.currentBalance')">
              <PStat :label="t('redeem.currentBalance')" :value="'$' + (user?.balance?.toFixed(2) || '0.00')" />
              <PStat :label="t('redeem.concurrency')" :value="user?.concurrency || 0" :unit="t('redeem.requests')" />
            </div>

            <form class="redeem-form" @submit.prevent="handleRedeem">
              <PFormField id="code" v-slot="{ controlId, describedBy }" :label="t('redeem.redeemCodeLabel')"
                :help="t('redeem.redeemCodeHint')" required>
                <div class="redeem-controls">
                  <PInput :id="controlId" v-model="redeemCode" :aria-describedby="describedBy" type="text"
                    autocomplete="off" autocapitalize="none" :spellcheck="false" required
                    :placeholder="t('redeem.redeemCodePlaceholder')" :disabled="submitting" />
                  <PButton type="submit" variant="primary" :disabled="!redeemCode.trim()" :loading="submitting">
                    {{ submitting ? t('redeem.redeeming') : t('redeem.redeemButton') }}
                  </PButton>
                </div>
              </PFormField>
              <a v-if="purchaseUrl" :href="purchaseUrl" target="_blank" rel="noopener noreferrer" class="redeem-purchase">
                {{ t('billing.buyCode') }} <PIcon name="externalLink" size="small" />
              </a>
            </form>
          </div>

          <PInlineAlert v-if="redeemResult" tone="success" :title="t('redeem.redeemSuccess')">
            <p>{{ redeemResult.message }}</p>
            <p v-if="redeemResult.type === 'balance'">{{ t('redeem.added') }}: ${{ redeemResult.value.toFixed(2) }}</p>
            <p v-else-if="redeemResult.type === 'concurrency'">{{ t('redeem.added') }}: {{ redeemResult.value }} {{ t('redeem.concurrentRequests') }}</p>
            <p v-else-if="redeemResult.type === 'subscription'">
              {{ t('redeem.subscriptionAssigned') }}
              <span v-if="redeemResult.group_name"> - {{ redeemResult.group_name }}</span>
              <span v-if="redeemResult.validity_days"> ({{ t('redeem.subscriptionDays', { days: redeemResult.validity_days }) }})</span>
            </p>
            <p v-if="redeemResult.new_balance !== undefined">{{ t('redeem.newBalance') }}: ${{ redeemResult.new_balance.toFixed(2) }}</p>
            <p v-if="redeemResult.new_concurrency !== undefined">{{ t('redeem.newConcurrency') }}: {{ redeemResult.new_concurrency }} {{ t('redeem.requests') }}</p>
          </PInlineAlert>
          <PInlineAlert v-if="errorMessage" tone="danger" urgent :title="t('redeem.redeemFailed')">{{ errorMessage }}</PInlineAlert>

          <details class="redeem-rules">
            <summary>{{ t('redeem.aboutCodes') }}</summary>
            <ul>
              <li>{{ t('redeem.codeRule1') }}</li>
              <li>{{ t('redeem.codeRule2') }}</li>
              <li>{{ t('redeem.codeRule3') }} <span v-if="contactInfo">{{ contactInfo }}</span></li>
              <li>{{ t('redeem.codeRule4') }}</li>
            </ul>
          </details>
        </section>

      <section class="redeem-ledger" :aria-label="t('redeem.recentActivity')" :aria-busy="loadingHistory">
        <header class="redeem-section-heading">
          <h2><PIcon name="clock" size="small" />{{ t('redeem.recentActivity') }}</h2>
        </header>

        <div v-if="!loadingLotteryHistory && lotteryBalanceHistory.length" class="redeem-lottery-history" data-test="lottery-balance-history">
          <h3><PIcon name="sparkles" size="small" />{{ t('redeem.lotteryBalanceHistory') }}</h3>
          <ul class="redeem-activity-list">
            <li v-for="item in lotteryBalanceHistory" :key="item.id" class="activity-row">
              <div><strong>{{ item.prize_name }}</strong><time :datetime="item.created_at">{{ formatDateTime(item.created_at) }}</time></div>
              <div><strong class="credit">+${{ Number(item.balance_amount || 0).toFixed(2) }}</strong><p>{{ t('redeem.lotteryBalanceHistoryDetail') }}</p></div>
            </li>
          </ul>
        </div>

        <PSkeleton v-if="loadingHistory" :lines="3" height="44px" />
        <PErrorState v-else-if="historyError" role="alert" :title="t('common.error')" :message="t('redeem.historyLoadFailed')"
          retryable :retry-label="t('common.retry')" @retry="fetchHistory(historyError.page, historyError.size)" />
        <ul v-if="!loadingHistory && history.length" class="redeem-history-list">
          <li v-for="item in history" :key="item.id" class="activity-row">
            <div>
              <strong>{{ getHistoryItemTitle(item) }}</strong>
              <time :datetime="item.used_at">{{ formatDateTime(item.used_at) }}</time>
            </div>
            <div>
              <strong :class="{ credit: item.value > 0, 'p-danger': item.value < 0 }">{{ formatHistoryValue(item) }}</strong>
              <p :class="{ 'history-code': shouldShowHistoryCode(item) }">{{ getHistoryItemDetail(item) }}</p>
            </div>
            <p v-if="item.notes" class="history-note" :title="item.notes">{{ item.notes }}</p>
          </li>
        </ul>
        <PEmptyState v-else-if="!historyError && !loadingHistory" compact icon="clock" :title="t('redeem.historyWillAppear')" />
        <fieldset v-if="historyPagination.total > 0" :disabled="loadingHistory || submitting">
          <Pagination passion :page="historyPagination.page" :total="historyPagination.total"
            :page-size="historyPagination.page_size" :page-size-options="redeemPageSizeOptions"
            @update:page="handleHistoryPageChange" @update:pageSize="handleHistoryPageSizeChange" />
        </fieldset>
      </section>

      <PDialog v-if="showSubscriptionRedeemGuide" open data-test="subscription-redeem-guide"
        :title="t('redeem.subscriptionGuide.title')" :close-label="t('common.close')" @close="closeSubscriptionRedeemGuide">
        <div class="guide-intro">
          <PublicLogo width="32" height="32" />
          <div>
            <strong>{{ t('redeem.subscriptionGuide.eyebrow') }}</strong>
            <p>{{ t('redeem.subscriptionGuide.subtitle', { group: subscriptionGuideGroupName }) }}</p>
          </div>
        </div>
        <div class="guide-meta">
          <span v-if="subscriptionGuideGroupName">{{ t('redeem.subscriptionGuide.groupLabel') }} {{ subscriptionGuideGroupName }}</span>
          <span v-if="subscriptionGuideValidityDays">{{ t('redeem.subscriptionGuide.daysLabel') }} {{ subscriptionGuideValidityDays }}{{ t('redeem.days') }}</span>
        </div>
        <ol>
          <li><strong>{{ t('redeem.subscriptionGuide.stepApiKeyTitle') }}</strong><p>{{ t('redeem.subscriptionGuide.stepApiKeyDesc') }}</p></li>
          <li><strong>{{ t('redeem.subscriptionGuide.stepQuotaTitle') }}</strong><p>{{ t('redeem.subscriptionGuide.stepQuotaDesc') }}</p></li>
          <li><strong>{{ t('redeem.subscriptionGuide.stepUsageTitle') }}</strong><p>{{ t('redeem.subscriptionGuide.stepUsageDesc') }}</p></li>
        </ol>
        <template #footer>
          <PButton data-test="subscription-guide-dismiss" @click="closeSubscriptionRedeemGuide">{{ t('redeem.subscriptionGuide.acknowledge') }}</PButton>
          <PButton variant="primary" data-test="subscription-guide-go-keys" @click="goToApiKeysFromSubscriptionGuide">
            <template #leading><PIcon name="key" /></template>{{ t('redeem.subscriptionGuide.goToKeys') }}
          </PButton>
        </template>
      </PDialog>
      </div>
    </div>
  </component>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { useAppStore } from '@/stores/app'
import { useSubscriptionStore } from '@/stores/subscriptions'
import { redeemAPI, authAPI, type RedeemHistoryItem } from '@/api'
import { lotteryAPI, type LotteryDraw } from '@/api/lottery'
import AppLayout from '@/components/layout/AppLayout.vue'
import { usePassionAppearance } from '@/composables/usePassionAppearance'
import Pagination from '@/components/common/Pagination.vue'
import { PButton, PDialog, PEmptyState, PErrorState, PFormField, PIcon, PInlineAlert, PInput, PPageHeader, PSkeleton, PStat } from '@/components/passion'
import { formatDateTime } from '@/utils/format'
import { extractApiErrorCode, extractApiErrorMessage } from '@/utils/apiError'
import PublicLogo from '@/components/layout/PublicLogo.vue'

const { t } = useI18n()
const props = defineProps<{ embedded?: boolean }>()
const appearance = usePassionAppearance()
const router = useRouter()
const authStore = useAuthStore()
const appStore = useAppStore()
const purchaseUrl = computed(() => {
  const url = appStore.cachedPublicSettings?.redeem_purchase_url?.trim()
  if (!url) return ''
  try {
    const parsed = new URL(url)
    return ['http:', 'https:'].includes(parsed.protocol) ? parsed.href : ''
  } catch { return '' }
})
const subscriptionStore = useSubscriptionStore()
const embedded = computed(() => props.embedded === true)
const pageShell = computed(() => embedded.value ? 'div' : AppLayout)

const user = computed(() => authStore.user)
const redeemCode = ref('')
const submitting = ref(false)
const redeemResult = ref<{
  message: string
  type: string
  value: number
  new_balance?: number
  new_concurrency?: number
  group_name?: string
  validity_days?: number
} | null>(null)
const errorMessage = ref('')
const subscriptionRedeemGuideStoragePrefix = 'passionapi.subscriptionRedeemGuideSeen'
const showSubscriptionRedeemGuide = ref(false)
const subscriptionGuideContext = ref<{
  groupName?: string
  validityDays?: number
} | null>(null)
const subscriptionRedeemGuideStorageKey = computed(() => {
  return `${subscriptionRedeemGuideStoragePrefix}.${user.value?.id ?? 'guest'}`
})
const subscriptionGuideGroupName = computed(() => {
  return subscriptionGuideContext.value?.groupName || t('redeem.subscriptionGuide.defaultGroup')
})
const subscriptionGuideValidityDays = computed(() => {
  return subscriptionGuideContext.value?.validityDays || 0
})

// History data
const history = ref<RedeemHistoryItem[]>([])
const loadingHistory = ref(false)
const historyError = ref<{ page: number; size: number } | null>(null)
const lotteryBalanceHistory = ref<LotteryDraw[]>([])
const loadingLotteryHistory = ref(false)
let historyRequest = 0
const contactInfo = ref('')
const redeemPageSizeOptions = [10, 20, 50]
const historyPagination = reactive({
  page: 1,
  page_size: 10,
  total: 0
})
const emptyResponseHistoryType = 'empty_response'

// Helper functions for history display
const isBalanceType = (type: string) => {
  return (
    type === 'balance' ||
    type === 'admin_balance' ||
    type === 'checkin_reward' ||
    type === emptyResponseHistoryType
  )
}

const isSubscriptionType = (type: string) => {
  return type === 'subscription'
}

const isAdminAdjustment = (type: string) => {
  return type === 'admin_balance' || type === 'admin_concurrency'
}

const isEmptyResponseRefund = (type: string) => {
  return type === emptyResponseHistoryType
}

const shouldShowHistoryCode = (item: RedeemHistoryItem) => {
  return !isAdminAdjustment(item.type) && !isEmptyResponseRefund(item.type)
}

const getHistoryItemDetail = (item: RedeemHistoryItem) => {
  if (isEmptyResponseRefund(item.type)) {
    return t('redeem.emptyResponseRefundDetail')
  }
  if (isAdminAdjustment(item.type)) {
    return t('redeem.adminAdjustment')
  }
  return item.code.slice(0, 8) + '...'
}

const getHistoryItemTitle = (item: RedeemHistoryItem) => {
  if (item.type === 'balance') {
    return t('redeem.balanceAddedRedeem')
  } else if (item.type === 'admin_balance') {
    return item.value >= 0 ? t('redeem.balanceAddedAdmin') : t('redeem.balanceDeductedAdmin')
  } else if (item.type === 'checkin_reward') {
    return t('redeem.checkinReward')
  } else if (isEmptyResponseRefund(item.type)) {
    return t('redeem.emptyResponseRefund')
  } else if (item.type === 'concurrency') {
    return t('redeem.concurrencyAddedRedeem')
  } else if (item.type === 'admin_concurrency') {
    return item.value >= 0 ? t('redeem.concurrencyAddedAdmin') : t('redeem.concurrencyReducedAdmin')
  } else if (item.type === 'subscription') {
    return t('redeem.subscriptionAssigned')
  }
  return t('common.unknown')
}

const formatHistoryValue = (item: RedeemHistoryItem) => {
  if (isBalanceType(item.type)) {
    const sign = item.value >= 0 ? '+' : ''
    return `${sign}$${item.value.toFixed(2)}`
  } else if (isSubscriptionType(item.type)) {
    // 订阅类型显示有效天数和分组名称
    const days = item.validity_days || Math.round(item.value)
    const groupName = item.group?.name || ''
    return groupName ? `${days}${t('redeem.days')} - ${groupName}` : `${days}${t('redeem.days')}`
  } else {
    const sign = item.value >= 0 ? '+' : ''
    return `${sign}${item.value} ${t('redeem.requests')}`
  }
}

const fetchHistory = async (page = historyPagination.page, pageSize = historyPagination.page_size) => {
  const request = ++historyRequest
  loadingHistory.value = true
  try {
    const response = await redeemAPI.getHistory({
      page,
      page_size: pageSize
    })
    if (request !== historyRequest) return
    historyError.value = null
    if (Array.isArray(response)) {
      history.value = response
      historyPagination.total = response.length
      historyPagination.page = 1
      historyPagination.page_size = Math.max(response.length, pageSize)
    } else {
      history.value = response.items || []
      historyPagination.total = response.total
      historyPagination.page = response.page ?? page
      historyPagination.page_size = response.page_size ?? pageSize
    }
  } catch (error) {
    if (request !== historyRequest) return
    historyError.value = { page, size: pageSize }

    console.error('Failed to fetch history:', error)
  } finally {
    if (request === historyRequest) loadingHistory.value = false
  }
}

const fetchLotteryBalanceHistory = async () => {
  loadingLotteryHistory.value = true
  try {
    const response = await lotteryAPI.history({ page: 1, page_size: 20 })
    const draws = Array.isArray(response) ? response : response.items || []
    lotteryBalanceHistory.value = draws.filter((item) => item.prize_type === 'balance')
  } catch (error) {
    // Lottery history is an optional activity panel; it must not block redeem history.
    console.error('Failed to fetch lottery balance history:', error)
    lotteryBalanceHistory.value = []
  } finally {
    loadingLotteryHistory.value = false
  }
}

const handleHistoryPageChange = (page: number) => {
  fetchHistory(page)
}

const handleHistoryPageSizeChange = (pageSize: number) => {
  fetchHistory(1, pageSize)
}

const hasSeenSubscriptionRedeemGuide = () => {
  try {
    return window.localStorage.getItem(subscriptionRedeemGuideStorageKey.value) === '1'
  } catch (error) {
    console.warn('Failed to read subscription redeem guide state:', error)
    return false
  }
}

const rememberSubscriptionRedeemGuide = () => {
  try {
    window.localStorage.setItem(subscriptionRedeemGuideStorageKey.value, '1')
  } catch (error) {
    console.warn('Failed to save subscription redeem guide state:', error)
  }
}

const maybeShowSubscriptionRedeemGuide = (result: {
  type: string
  value: number
  group_name?: string
  validity_days?: number
}) => {
  if (result.type !== 'subscription' || hasSeenSubscriptionRedeemGuide()) {
    return
  }

  subscriptionGuideContext.value = {
    groupName: result.group_name,
    validityDays: result.validity_days || Math.round(result.value)
  }
  showSubscriptionRedeemGuide.value = true
}

const closeSubscriptionRedeemGuide = () => {
  rememberSubscriptionRedeemGuide()
  showSubscriptionRedeemGuide.value = false
}

const goToApiKeysFromSubscriptionGuide = () => {
  closeSubscriptionRedeemGuide()
  router.push('/keys')
}

const handleRedeem = async () => {
  if (submitting.value) return
  if (!redeemCode.value.trim()) {
    appStore.showError(t('redeem.pleaseEnterCode'))
    return
  }

  submitting.value = true
  errorMessage.value = ''
  redeemResult.value = null

  try {
    const result = await redeemAPI.redeem(redeemCode.value.trim())

    redeemResult.value = result

    // Refresh user data to get updated balance/concurrency
    try {
      await authStore.refreshUser()
    } catch (error) {
      console.error('Failed to refresh user after redeem:', error)
      appStore.showWarning(t('redeem.userRefreshFailed'))
    }

    // If subscription type, immediately refresh subscription status
    if (result.type === 'subscription') {
      try {
        await subscriptionStore.fetchActiveSubscriptions(true) // force refresh
      } catch (error) {
        console.error('Failed to refresh subscriptions after redeem:', error)
        appStore.showWarning(t('redeem.subscriptionRefreshFailed'))
      }
      maybeShowSubscriptionRedeemGuide(result)
    }

    // Clear the input
    redeemCode.value = ''

    // Refresh history
    historyPagination.page = 1
    await fetchHistory()

    // Show success toast
    appStore.showSuccess(t('redeem.codeRedeemSuccess'))
  } catch (error: any) {
    const message =
      extractApiErrorCode(error) === 'REDEEM_BATCH_USER_LIMIT'
        ? t('redeem.batchSingleUse')
        : extractApiErrorMessage(error, t('redeem.failedToRedeem'))
    errorMessage.value = message
    appStore.showError(message)
  } finally {
    submitting.value = false
  }
}

onMounted(async () => {
  fetchHistory()
  fetchLotteryBalanceHistory()
  try {
    const settings = await authAPI.getPublicSettings()
    contactInfo.value = settings.contact_info || ''
  } catch (error) {
    console.error('Failed to load contact info:', error)
  }
})
</script>

<style scoped>
.redeem-page { display: grid; gap: var(--p-space-20); min-width: 0; }
.redeem-shell { width: 100%; min-width: 0; display: grid; grid-template-columns: minmax(0, 1fr); gap: var(--p-space-24); color: var(--p-color-text); font: var(--p-type-body); overflow-wrap: anywhere; }
.redeem-command-panel,
.redeem-ledger { min-width: 0; border: 1px solid var(--p-color-border-subtle); border-radius: var(--p-radius-surface); background: var(--p-color-surface-raised); }
.redeem-command-panel { padding: clamp(var(--p-space-20), 2.5vw, var(--p-space-32)); }
.redeem-command-layout { display: grid; grid-template-columns: minmax(0, 1.82fr) minmax(0, 1fr); align-items: center; gap: clamp(var(--p-space-24), 4vw, var(--p-space-48)); }
.redeem-overview { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); align-items: center; min-width: 0; font-variant-numeric: tabular-nums; }
.redeem-overview :deep(.p-stat) { min-width: 0; padding: var(--p-space-8) var(--p-space-20); }
.redeem-overview :deep(.p-stat:first-child) { padding-left: 0; }
.redeem-overview :deep(.p-stat + .p-stat) { border-left: 1px solid var(--p-color-border-subtle); }
.redeem-form { display: grid; min-width: 0; gap: var(--p-space-12); }
.redeem-form h2 { margin: 0; font: var(--p-type-section); }
.redeem-purchase { display: inline-flex; align-items: center; gap: var(--p-space-4); min-height: var(--p-size-touch-target); color: var(--p-color-text-secondary); font: var(--p-type-label); }
.redeem-purchase:hover { color: var(--p-color-text); text-decoration: underline; }
.redeem-controls { display: grid; grid-template-columns: minmax(0, 1fr) auto; gap: var(--p-space-12); align-items: end; }
.redeem-controls :deep(.p-button) { min-width: 7rem; min-height: var(--p-size-control-default); }
.redeem-command-panel > .p-alert { margin-top: var(--p-space-20); }
.redeem-rules { margin-top: var(--p-space-24); border-top: 1px solid var(--p-color-border-subtle); padding-top: var(--p-space-8); }
summary { display: flex; align-items: center; min-height: var(--p-size-touch-target); cursor: pointer; color: var(--p-color-text); font: var(--p-type-label); }
details ul,
ol { display: grid; gap: var(--p-space-8); padding-inline-start: var(--p-space-20); }
details ul { padding-bottom: var(--p-space-8); color: var(--p-color-text-secondary); list-style: disc; }
ol { list-style: decimal; }
.redeem-ledger { padding: var(--p-space-20) clamp(var(--p-space-16), 2.5vw, var(--p-space-32)); }
.redeem-section-heading { display: flex; align-items: center; justify-content: space-between; gap: var(--p-space-16); padding-bottom: var(--p-space-16); border-bottom: 1px solid var(--p-color-border-subtle); }
.redeem-section-heading h2,
.redeem-lottery-history h3 { display: flex; align-items: center; gap: var(--p-space-8); margin: 0; font: var(--p-type-section); }
.redeem-lottery-history { padding-block: var(--p-space-16); border-bottom: 1px solid var(--p-color-border-subtle); }
.redeem-lottery-history h3 { color: var(--p-color-text-secondary); font: var(--p-type-label); }
.redeem-activity-list,
.redeem-history-list { margin: 0; padding: 0; list-style: none; }
.redeem-activity-list { margin-top: var(--p-space-8); }
.activity-row { display: grid; grid-template-columns: minmax(0, 1fr) minmax(10rem, auto); align-items: center; gap: var(--p-space-20); min-width: 0; border-bottom: 1px solid var(--p-color-border-subtle); padding-block: var(--p-space-12); font-variant-numeric: tabular-nums; }
.redeem-history-list > .activity-row:last-child { border-bottom: 0; }
.activity-row > div:first-child { display: grid; grid-template-columns: minmax(0, 1fr) minmax(10rem, auto); align-items: baseline; gap: var(--p-space-16); min-width: 0; }
.activity-row > div + div { display: grid; justify-items: end; gap: var(--p-space-2); text-align: end; }
.activity-row strong { min-width: 0; font-weight: 550; }
time,
.activity-row p,
details ul,
ol p,
.guide-intro p { display: block; margin: 0; color: var(--p-color-text-secondary); }
time,
.activity-row p,
.guide-meta { font: var(--p-type-caption); }
.activity-row .history-code { font: var(--p-type-code); }
.history-note { grid-column: 1 / -1; white-space: pre-wrap; }
.credit { color: var(--p-color-success); }
fieldset { min-width: 0; }
.redeem-ledger > fieldset { margin-top: var(--p-space-16); }
.guide-intro,
.guide-meta { display: flex; align-items: center; gap: var(--p-space-12); margin-bottom: var(--p-space-16); }
.guide-meta { flex-wrap: wrap; color: var(--p-color-text-secondary); }
@media (max-width: 900px) {
  .redeem-command-layout { grid-template-columns: minmax(0, 1fr); gap: var(--p-space-24); }
  .redeem-overview { max-width: 32rem; }
}
@media (max-width: 639px) {
  .redeem-page { gap: var(--p-space-16); }
  .redeem-shell { gap: var(--p-space-16); }
  .redeem-command-panel,
  .redeem-ledger { border-radius: var(--p-radius-control); }
  .redeem-command-panel { padding: var(--p-space-16); }
  .redeem-overview :deep(.p-stat) { padding-inline: var(--p-space-12); }
  .redeem-overview :deep(.p-stat:first-child) { padding-left: 0; }
  .redeem-controls { grid-template-columns: minmax(0, 1fr); }
  .redeem-controls :deep(.p-button) { width: 100%; }
  .redeem-ledger { padding: var(--p-space-16); }
  .activity-row,
  .activity-row > div:first-child { grid-template-columns: minmax(0, 1fr); gap: var(--p-space-6); }
  .activity-row > div + div { justify-items: start; text-align: start; }
  .history-note { grid-column: auto; }
}
@media (max-width: 379px) {
  .redeem-overview { grid-template-columns: minmax(0, 1fr); gap: var(--p-space-12); }
  .redeem-overview :deep(.p-stat),
  .redeem-overview :deep(.p-stat:first-child) { padding: 0; }
  .redeem-overview :deep(.p-stat + .p-stat) { padding-top: var(--p-space-12); border-top: 1px solid var(--p-color-border-subtle); border-left: 0; }
}
</style>
