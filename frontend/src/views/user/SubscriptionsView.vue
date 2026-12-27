<template>
  <AppLayout>
    <div v-bind="appearance" class="passion-ui user-workspace subscriptions-page">
      <PPageHeader :title="t('userSubscriptions.title')" :description="t('userSubscriptions.description')" />
      <div v-if="loading" class="subscriptions" role="status" :aria-label="t('common.loading')">
        <PSkeleton v-for="n in 2" :key="n" :lines="5" />
      </div>
      <PErrorState v-else-if="failed" role="alert" :title="t('common.error')" :message="t('userSubscriptions.failedToLoad')"
        retryable :retry-label="t('common.retry')" @retry="loadSubscriptions" />
      <PEmptyState v-else-if="!subscriptions.length" illustration="empty"
        :title="t('userSubscriptions.noActiveSubscriptions')" :description="t('userSubscriptions.noActiveSubscriptionsDesc')" />
      <div v-else class="subscriptions">
        <PRecordCard v-for="{ subscription, quotas } in records" :key="subscription.id" class="subscription">
        <template #identity>
          <div class="subscription-title">
            <h2>{{ subscription.group?.name || `Group #${subscription.group_id}` }}</h2>
            <PBadge>{{ platformLabel(subscription.group?.platform || '') }}</PBadge>
          </div>
        </template>
        <template #status>
          <PStatusBadge :tone="statusTones[subscription.status]" :label="t(`userSubscriptions.status.${subscription.status}`)" />
        </template>
        <template #summary>
          <div class="subscription-summary">
            <div class="subscription-meta">
              <p v-if="subscription.group?.description" class="subscription-description">{{ subscription.group.description }}</p>
              <div class="subscription-rates">
                <span>{{ t('payment.planCard.rate') }} ×{{ subscription.group?.rate_multiplier ?? 1 }}</span>
                <span v-if="hasPeakRate(subscription.group)" class="subscription-peak">
                  {{ t('payment.planCard.peakRate') }} {{ formatPeakRateWindow(subscription.group, timezone) }}
                </span>
              </div>
            </div>
            <div v-if="quotas.length" class="subscription-quotas">
              <div v-for="quota in quotas" :key="quota.period" class="subscription-quota">
                <div class="subscription-line">
                  <span>{{ t(`userSubscriptions.${quota.period}`) }}</span>
                  <strong>{{ quota.amount }}</strong>
                </div>
                <PProgress :label="`${subscription.group?.name || subscription.group_id} ${t(`userSubscriptions.${quota.period}`)}`"
                  :value="quota.value" :tone="quota.tone" :value-text="quota.amount" />
                <p v-if="quota.window">{{ quota.window }}</p>
              </div>
            </div>
            <div v-else class="subscription-unlimited">
              <PBadge tone="success">{{ t('userSubscriptions.unlimited') }}</PBadge>
              <span>{{ t('userSubscriptions.unlimitedDesc') }}</span>
            </div>
          </div>
        </template>
        <template #details>
          <div class="subscription-expiry">
            <span>{{ t('userSubscriptions.expires') }}</span>
            <time v-if="subscription.expires_at" :datetime="subscription.expires_at" :data-tone="expirationTone(subscription.expires_at)">
              {{ formatExpirationDate(subscription.expires_at) }}
            </time>
            <span v-else>{{ t('userSubscriptions.noExpiration') }}</span>
          </div>
        </template>
        <template #actions>
          <PButton v-if="subscription.status === 'active'" variant="primary"
            @click="router.push({ path: '/purchase', query: { tab: 'subscription', group: String(subscription.group_id) } })">
            {{ t('payment.renewNow') }}
          </PButton>
        </template>
        </PRecordCard>
      </div>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import { useAppStore } from '@/stores/app'
import subscriptionsAPI from '@/api/subscriptions'
import type { UserSubscription } from '@/types'
import AppLayout from '@/components/layout/AppLayout.vue'
import { PBadge, PButton, PEmptyState, PErrorState, PPageHeader, PProgress, PRecordCard, PSkeleton, PStatusBadge, type Tone } from '@/components/passion'
import { usePassionAppearance } from '@/composables/usePassionAppearance'
import { formatDateTimeToMinute } from '@/utils/format'
import { hasPeakRate, formatPeakRateWindow, serverTimezoneLabel } from '@/utils/peak-rate'
import { platformLabel } from '@/utils/platformColors'
import { getExpirationDateRelation, getRemainingDurationParts, isOneTimeDailyQuota } from '@/utils/subscriptionQuota'

const { t } = useI18n()
const appearance = usePassionAppearance()
const router = useRouter()
const appStore = useAppStore()
const subscriptions = ref<UserSubscription[]>([])
const loading = ref(true)
const failed = ref(false)
const timezone = computed(() => serverTimezoneLabel(appStore.cachedPublicSettings?.server_utc_offset))
const statusTones: Record<UserSubscription['status'], Tone> = {
  active: 'success', expired: 'neutral', revoked: 'danger', suspended: 'warning',
}
const windowHours = { daily: 24, weekly: 168, monthly: 720 }
const periods = ['daily', 'weekly', 'monthly'] as const
type Period = typeof periods[number]

const records = computed(() => subscriptions.value.map(subscription => ({
  subscription,
  quotas: periods.flatMap(period => {
    const limit = subscription.group?.[`${period}_limit_usd`]
    if (!limit) return []
    const used = subscription[`${period}_usage_usd`] || 0
    const value = Math.max(0, Math.min(used / limit * 100, 100))
    const tone: Tone = value >= 90 ? 'danger' : value >= 70 ? 'warning' : 'success'
    return [{ period, tone, value, amount: `$${used.toFixed(2)} / $${limit.toFixed(2)}`, window: quotaWindow(subscription, period) }]
  }),
})))

async function loadSubscriptions() {
  loading.value = true
  failed.value = false
  try {
    subscriptions.value = await subscriptionsAPI.getMySubscriptions()
  } catch {
    failed.value = true
  } finally {
    loading.value = false
  }
}

function quotaWindow(subscription: UserSubscription, period: Period) {
  const start = subscription[`${period}_window_start`]
  if (!start) return ''
  const oneTime = period === 'daily' && isOneTimeDailyQuota(subscription)
  const end = oneTime && subscription.expires_at
    ? subscription.expires_at
    : new Date(new Date(start).getTime() + windowHours[period] * 3600000)
  const parts = getRemainingDurationParts(end)
  if (!parts) return t('userSubscriptions.windowNotActive')
  const { days, hours, minutes } = parts
  const time = days > 0 ? `${days}d ${hours}h` : hours > 0 ? `${hours}h ${minutes}m` : `${minutes}m`
  return t(oneTime ? 'userSubscriptions.quotaEndsIn' : 'userSubscriptions.resetIn', { time })
}

function formatExpirationDate(expiresAt: string): string {
  const now = new Date()
  const expires = new Date(expiresAt)
  const relation = getExpirationDateRelation(expires, now)
  if (!relation) return ''
  if (relation === 'expired') return t('userSubscriptions.status.expired')
  const dateStr = formatDateTimeToMinute(expires)
  if (relation === 'today' || relation === 'tomorrow') return `${dateStr} (${t(`common.${relation}`)})`
  const days = Math.ceil((expires.getTime() - now.getTime()) / 86400000)
  return `${t('userSubscriptions.daysRemaining', { days })} (${dateStr})`
}

function expirationTone(expiresAt: string): Tone | undefined {
  const days = (new Date(expiresAt).getTime() - Date.now()) / 86400000
  return days <= 3 ? 'danger' : days <= 7 ? 'warning' : undefined
}

onMounted(loadSubscriptions)
</script>

<style scoped>
.subscriptions { display: grid; min-width: 0; grid-template-columns: minmax(0, 1fr); gap: var(--p-space-12); }
.subscription { min-width: 0; background: var(--p-color-surface); grid-template-rows: auto 1fr auto; gap: var(--p-space-16); padding: var(--p-space-20); }
.subscription :deep(header) { align-items: start; gap: var(--p-space-12); }
.subscription :deep(header > div) { min-width: 0; }
.subscription :deep(.p-status) { flex: none; line-height: 24px; }
.subscription :deep(.p-record-summary) { min-width: 0; grid-template-columns: minmax(0, 1fr); align-content: start; }
.subscription-title, .subscription-line, .subscription-rates, .subscription-unlimited {
  display: flex; flex-wrap: wrap; align-items: center; gap: var(--p-space-8);
}
.subscription-title h2 { overflow-wrap: anywhere; min-width: 0; }
.subscription-title .p-badge { max-width: 100%; }
.subscription-summary { display: grid; min-width: 0; gap: var(--p-space-16); }
.subscription-meta { display: grid; min-width: 0; gap: var(--p-space-8); }
.subscription-description { color: var(--p-color-text-secondary); font: var(--p-type-body); overflow-wrap: anywhere; }
.subscription-rates, .subscription-unlimited { color: var(--p-color-text-secondary); font: var(--p-type-label); }
.subscription-peak { color: var(--p-color-warning); }
.subscription-quotas { display: grid; min-width: 0; grid-template-columns: repeat(3, minmax(0, 1fr)); border-block-start: 1px solid var(--p-color-border-subtle); padding-block-start: var(--p-space-16); }
.subscription-quota { display: grid; min-width: 0; align-content: start; gap: var(--p-space-8); padding-inline: var(--p-space-16); }
.subscription-quota:first-child { padding-inline-start: 0; }
.subscription-quota + .subscription-quota { border-inline-start: 1px solid var(--p-color-border-subtle); }
.subscription-line { min-width: 0; justify-content: space-between; gap: var(--p-space-8); color: var(--p-color-text-secondary); font: var(--p-type-label); }
.subscription-line strong { font-weight: 600; margin-inline-start: auto; text-align: end; }
.subscription-quota p, .subscription-expiry > span:first-child { color: var(--p-color-text-secondary); font: var(--p-type-caption); }
.subscription :deep(.p-record-footer) { padding-block-start: var(--p-space-12); border-block-start: 1px solid var(--p-color-border-subtle); }
.subscription-expiry { display: grid; min-width: 0; flex: 1 1 150px; gap: var(--p-space-4); font: var(--p-type-label); }
.subscription-expiry time[data-tone='danger'] { color: var(--p-color-danger); }
.subscription-expiry time[data-tone='warning'] { color: var(--p-color-warning); }
.subscription .p-button { min-height: var(--p-size-touch-target); }
@media (min-width: 1024px) {
  .subscription :deep(.p-record-footer) { align-items: center; }
}
@media (max-width: 639px) {
  .subscriptions { gap: var(--p-space-8); }
  .subscription { gap: var(--p-space-12); padding: var(--p-space-16); }
  .subscription :deep(header) { flex-direction: column; align-items: start; gap: var(--p-space-8); }
  .subscription :deep(header > div) { width: 100%; }
  .subscription-quotas { grid-template-columns: minmax(0, 1fr); gap: var(--p-space-12); padding-block-start: var(--p-space-12); }
  .subscription-quota { padding-inline: 0; }
  .subscription-quota + .subscription-quota { border-inline-start: 0; border-block-start: 1px solid var(--p-color-border-subtle); padding-block-start: var(--p-space-12); }
  .subscription :deep(.p-record-footer) { display: grid; grid-template-columns: minmax(0, 1fr); gap: var(--p-space-12); }
  .subscription .p-button { width: 100%; }
}
</style>
