<template>
  <AppLayout>
    <div class="passion-ui user-workspace affiliate-page" v-bind="appearance">
      <div data-testid="affiliate-promotion-console" class="affiliate-header">
        <PPageHeader :title="t('affiliate.title')">
          <template v-if="detail" #actions>
            <PButton variant="primary" :aria-label="t('affiliate.copyLink')" :disabled="!inviteLink" @click="copyInviteLink">
              <template #leading><PIcon name="link" size="small" /></template>{{ t('affiliate.campaign.mobileCta') }}
            </PButton>
          </template>
        </PPageHeader>
      </div>
      <div v-if="!detail && loading" class="affiliate-loading" aria-busy="true">
        <PSkeleton shape="rect" height="80px" /><PSkeleton :lines="5" />
      </div>
      <PErrorState v-else-if="!detail && loadError" :title="t('affiliate.loadFailed')" :message="loadError"
        retryable :retry-label="t('common.retry')" @retry="loadAffiliateDetail" />
      <template v-if="detail">
        <PInlineAlert v-if="loadError" tone="warning" urgent :title="t('affiliate.refreshFailed')">
          {{ loadError }}
          <template #actions><PButton :loading="loading" @click="loadAffiliateDetail">{{ t('common.retry') }}</PButton></template>
        </PInlineAlert>
        <section data-testid="affiliate-progress-center" class="affiliate-overview" :aria-label="t('affiliate.campaign.progressTitle')">
          <div class="affiliate-stats">
            <PMetricCard icon="coins" data-stat="available" :data-negative="detail.aff_quota < 0">
              <PStat :label="t('affiliate.stats.availableQuota')" :value="formatCurrency(detail.aff_quota)" />
              <div class="affiliate-transfer">
                <PButton data-test="affiliate-transfer" aria-describedby="transfer-note" :loading="transferring"
                  :disabled="!canTransfer" @click="transferQuota">
                  <template #trailing><PIcon name="arrowRight" size="small" /></template>
                  {{ t(transferring ? 'affiliate.transfer.transferring' : 'affiliate.transfer.button') }}
                </PButton>
              </div>
            </PMetricCard>
            <PMetricCard icon="trendingUp" accent="violet" data-stat="history" :data-featured="featuredStat === 'history' || undefined">
              <PStat :label="t('affiliate.stats.totalQuota')" :value="formatCurrency(detail.aff_history_quota)" />
              <span v-if="featuredStat === 'history'" class="sr-only">{{ t('affiliate.tiers.identity.featuredMetric') }}</span>
              <p v-if="detail.aff_frozen_quota > 0" class="p-help">{{ t('affiliate.stats.frozenQuota') }}: {{ formatCurrency(detail.aff_frozen_quota) }}</p>
            </PMetricCard>
            <PMetricCard icon="users" accent="green" data-stat="acquisition" :data-metric="acquisitionMetric" :data-featured="featuredStat === 'acquisition' || undefined">
              <PStat data-acquisition="primary" :label="t(acquisitionMetric === 'qualified' ? 'affiliate.tiers.qualifiedCount' : 'affiliate.stats.invitedUsers')"
                :value="formatCount(acquisitionMetric === 'qualified' ? detail.qualified_invitee_count : detail.aff_count)" />
              <span v-if="featuredStat === 'acquisition'" class="sr-only">{{ t('affiliate.tiers.identity.featuredMetric') }}</span>
              <p data-acquisition="secondary" class="p-help">
                {{ t(acquisitionMetric === 'qualified' ? 'affiliate.stats.invitedUsers' : 'affiliate.tiers.qualifiedCount') }}
                <strong>{{ formatCount(acquisitionMetric === 'qualified' ? detail.aff_count : detail.qualified_invitee_count) }}</strong>
              </p>
              <p class="p-help">{{ t('affiliate.campaign.qualifiedRatio') }} <strong>{{ qualifiedRatio }}</strong></p>
            </PMetricCard>
            <PMetricCard icon="percent" accent="amber" data-stat="rate" :data-featured="featuredStat === 'rate' || undefined">
              <PStat :label="t('affiliate.stats.rebateRate')" :value="formattedRebateRate" unit="%" />
              <span v-if="featuredStat === 'rate'" class="sr-only">{{ t('affiliate.tiers.identity.featuredMetric') }}</span>
              <PBadge v-if="detail.tiers?.length" tone="neutral">{{ currentTierLabel }}</PBadge>
              <p v-else class="p-help">{{ t('affiliate.stats.rebateRateHint') }}</p>
            </PMetricCard>
          </div>
          <p class="p-help affiliate-transfer-note" id="transfer-note" :data-negative="detail.aff_quota < 0 || undefined">{{ t(detail.aff_quota < 0 ? 'affiliate.transfer.negative' : detail.aff_quota === 0 ? 'affiliate.transfer.empty' : 'affiliate.transfer.description') }}</p>
        </section>
        <div class="affiliate-workspace" :data-has-tiers="!!detail.tiers?.length">
          <section class="affiliate-invite-tools" data-testid="affiliate-invite-tools" aria-labelledby="invite-title">
            <h2 id="invite-title"><PIcon name="link" />{{ t('affiliate.campaign.toolsTitle') }}</h2>
            <div class="affiliate-materials">
              <div class="affiliate-copy-row">
                <div><p class="p-help">{{ t('affiliate.yourCode') }}</p><code dir="ltr">{{ detail.aff_code }}</code></div>
                <PCopyButton
                  :text="detail.aff_code"
                  :label="t('affiliate.copyCode')"
                  :success-label="t('affiliate.codeCopied')"
                  :error-label="t('common.copyFailed')"
                  :disabled="!detail.aff_code"
                  @copied="notifyCopySuccess('affiliate.codeCopied')"
                  @error="notifyCopyError"
                />
              </div>
              <div class="affiliate-copy-row">
                <div><p class="p-help">{{ t('affiliate.inviteLink') }}</p><code dir="ltr">{{ inviteLink }}</code></div>
              </div>
            </div>
            <div class="affiliate-copy-row affiliate-pitch">
              <div><p class="p-help">{{ t('affiliate.campaign.pitch') }}</p><p>{{ promotionPitch }}</p></div>
              <PCopyButton
                :text="promotionPitch"
                :label="t('affiliate.campaign.copyPitch')"
                :success-label="t('affiliate.campaign.pitchCopied')"
                :error-label="t('common.copyFailed')"
                :disabled="!inviteLink"
                @copied="notifyCopySuccess('affiliate.campaign.pitchCopied')"
                @error="notifyCopyError"
              />
            </div>
          </section>

          <AffiliateTierIdentity v-if="detail.tiers?.length" collapsible :detail="detail" :next-tier="nextTier"
            :progress="tierProgress" :formatted-rate="formattedRebateRate" />
        </div>
        <PTabs v-model="activeTab" class="affiliate-records" :items="recordTabs" :label="t('affiliate.title')">
          <template #panels="{ panelAttrs }">
            <section v-bind="panelAttrs('invitees')" class="affiliate-panel" data-testid="affiliate-invitees">
              <h2 id="invitees-title" class="sr-only">{{ t('affiliate.invitees.title') }}</h2>
              <PEmptyState v-if="!detail.invitees.length" :title="t('affiliate.invitees.empty')" illustration="empty" />
              <template v-else>
                <PTable data-testid="invitees-desktop" class="hidden md:block" :caption="t('affiliate.invitees.title')">
                  <thead><tr>
                    <th scope="col">{{ t('affiliate.invitees.columns.email') }}</th>
                    <th scope="col">{{ t('affiliate.invitees.columns.status') }}</th>
                    <th scope="col" data-align="end">{{ t('affiliate.invitees.columns.joinedAt') }}</th>
                  </tr></thead>
                  <tbody><tr v-for="item in invitees" :key="item.id">
                    <td>{{ item.email }}</td><td><PBadge :tone="item.tone">{{ item.status }}</PBadge></td>
                    <td data-align="end">{{ item.joined }}</td>
                  </tr></tbody>
                </PTable>
                <div data-testid="invitees-mobile" class="md:hidden affiliate-invitee-list">
                  <PRecordCard v-for="item in invitees" :key="item.id">
                    <template #identity><span class="break-all">{{ item.email }}</span></template>
                    <template #status><PBadge :tone="item.tone">{{ item.status }}</PBadge></template>
                    <template #summary><span class="p-help">{{ t('affiliate.invitees.columns.joinedAt') }}</span><span>{{ item.joined }}</span></template>
                  </PRecordCard>
                </div>
              </template>
            </section>
            <section v-if="hasActiveRewards" v-bind="panelAttrs('rewards')" class="affiliate-panel" data-testid="affiliate-milestone-rewards">
              <div class="affiliate-heading">
                <div><h2 id="rewards-title">{{ t('affiliate.rewards.title') }}</h2><p class="p-help">{{ t('affiliate.rewards.description') }}</p></div>
                <span class="p-help">{{ t('affiliate.tiers.qualifiedCount') }} <strong>{{ formatCount(detail.qualified_invitee_count) }}</strong></span>
              </div>
              <div v-if="rewardsDeadline !== null" class="affiliate-heading p-help">
                <span>{{ t('affiliate.rewards.limitedUntil', { time: formatDateTime(detail.rewards_expires_at) }) }}</span>
                <strong data-testid="affiliate-rewards-countdown" role="timer">{{ t('affiliate.rewards.countdown', { time: rewardsCountdown }) }}</strong>
              </div>
              <div class="affiliate-rewards">
                <article v-for="reward in rewardTasks" :key="reward.id" data-testid="affiliate-reward-task" :data-state="rewardState(reward)">
                  <div class="affiliate-heading">
                    <h3>{{ reward.name }}</h3>
                    <PBadge :tone="reward.claimed ? 'success' : reward.claimable ? 'brand' : 'neutral'">{{ t(`affiliate.rewards.${rewardState(reward)}`) }}</PBadge>
                  </div>
                  <div>
                    <p v-if="reward.description" class="p-help">{{ reward.description }}</p>
                    <p class="p-help">{{ rewardRequirementText(reward) }}</p>
                    <p class="benefit">{{ rewardBenefitText(reward) }}</p>
                  </div>
                  <div v-if="reward.claimed" class="affiliate-copy-row">
                    <code dir="ltr">{{ reward.code || '-' }}</code>
                    <PCopyButton
                      :text="reward.code || ''"
                      :label="t('affiliate.rewards.copyCode')"
                      :success-label="t('affiliate.rewards.codeCopied')"
                      :error-label="t('common.copyFailed')"
                      :disabled="!reward.code"
                      @copied="notifyCopySuccess('affiliate.rewards.codeCopied')"
                      @error="notifyCopyError"
                    />
                  </div>
                  <PButton v-else-if="reward.claimable" :loading="claimingRewardId === reward.id" :disabled="busy" @click="claimReward(reward.id)">
                    <template #leading><PIcon name="gift" size="small" /></template>
                    {{ t(claimingRewardId === reward.id ? 'affiliate.rewards.claiming' : 'affiliate.rewards.claim') }}
                  </PButton>
                  <p v-else class="p-help remaining">{{ t('affiliate.rewards.remaining', { count: formatCount(reward.remaining_invitees) }) }}</p>
                </article>
              </div>
            </section>

            <section data-testid="affiliate-rebate-policy" v-bind="panelAttrs('policy')" class="affiliate-panel">
              <h2 id="policy-title">{{ t('affiliate.policy.title') }}</h2>
              <dl class="affiliate-policy">
                <div v-for="item in rebatePolicyRows" :key="item.key"><dt class="p-help">{{ item.label }}</dt><dd>{{ item.value }}</dd></div>
              </dl>
              <details class="affiliate-steps">
                <summary>{{ t('affiliate.campaign.stepsTitle') }}<PIcon name="chevronDown" size="small" /></summary>
                <ol class="affiliate-reward-path">
                  <li v-for="step in rewardSteps" :key="step.title" data-testid="affiliate-reward-step">
                    <h3><PIcon :name="step.icon" size="small" />{{ step.title }}</h3><p class="p-help">{{ step.description }}</p>
                  </li>
                </ol>
              </details>
            </section>

          </template>
        </PTabs>
      </template>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import AffiliateTierIdentity from '@/components/affiliate/AffiliateTierIdentity.vue'
import AppLayout from '@/components/layout/AppLayout.vue'
import {
  PBadge, PButton, PCopyButton, PEmptyState, PErrorState, PIcon, PInlineAlert,
  PMetricCard, PPageHeader, PRecordCard, PSkeleton, PStat, PTable, PTabs
} from '@/components/passion'
import { usePassionAppearance } from '@/composables/usePassionAppearance'
import userAPI from '@/api/user'
import type { AffiliateRewardProgress, UserAffiliateDetail } from '@/types'
import { getAffiliateTierPresentation } from '@/config/affiliateTierPresentation'
import { useAppStore } from '@/stores/app'
import { useAuthStore } from '@/stores/auth'
import { useClipboard } from '@/composables/useClipboard'
import { formatCurrency, formatDateTime } from '@/utils/format'
import { extractApiErrorMessage } from '@/utils/apiError'

const { t } = useI18n()
const appearance = usePassionAppearance()
const appStore = useAppStore()
const authStore = useAuthStore()
const { copyToClipboard } = useClipboard()

const loading = ref(true)
const loadError = ref('')
const transferring = ref(false)
const claimingRewardId = ref<number | null>(null)
const detail = ref<UserAffiliateDetail | null>(null)
const busy = computed(() => loading.value || !!loadError.value || transferring.value || claimingRewardId.value !== null)
const canTransfer = computed(() => !busy.value && (detail.value?.aff_quota ?? 0) > 0)
const invitees = computed(() => (detail.value?.invitees ?? []).map(item => ({
  id: item.user_id,
  email: item.email || '-',
  tone: item.qualified ? 'success' as const : 'neutral' as const,
  status: t(item.qualified ? 'affiliate.invitees.qualified' : 'affiliate.invitees.notQualified'),
  joined: formatDateTime(item.created_at) || '-'
})))
const now = ref(Date.now())
const serverClockOffset = ref(0)
let countdownTimer: ReturnType<typeof setInterval> | undefined
const rewardsDeadline = computed(() => {
  const raw = detail.value?.rewards_expires_at
  if (!raw) return null
  const deadline = Date.parse(raw)
  return Number.isFinite(deadline) ? deadline : null
})
const rewardsRemainingSeconds = computed(() => rewardsDeadline.value === null
  ? null
  : Math.max(0, Math.ceil((rewardsDeadline.value - now.value - serverClockOffset.value) / 1000)))
const rewardsExpired = computed(() => rewardsRemainingSeconds.value === 0)
const rewardsCountdown = computed(() => {
  const seconds = rewardsRemainingSeconds.value ?? 0
  const days = Math.floor(seconds / 86400)
  const clock = [Math.floor(seconds % 86400 / 3600), Math.floor(seconds % 3600 / 60), seconds % 60]
    .map(value => String(value).padStart(2, '0')).join(':')
  return days > 0 ? t('affiliate.rewards.countdownDays', { days, time: clock }) : clock
})

const inviteLink = computed(() => {
  if (!detail.value?.aff_code) return ''
  if (typeof window === 'undefined') return `/register?aff=${encodeURIComponent(detail.value.aff_code)}`
  return `${window.location.origin}/register?aff=${encodeURIComponent(detail.value.aff_code)}`
})

// Rebate rate is a percentage in the range [0, 100]; backend already clamps it.
// We trim trailing zeros (e.g. 20.00 → "20", 12.50 → "12.5") for a cleaner UI.
const formattedRebateRate = computed(() => {
  const v = detail.value?.effective_rebate_rate_percent ?? 0
  const rounded = Math.round(v * 100) / 100
  return Number.isInteger(rounded) ? String(rounded) : rounded.toString()
})

const nextTier = computed(() => {
  if (!detail.value?.next_level_invitee_threshold) return null
  return detail.value.tiers?.find((tier) => tier.min_qualified_invitees === detail.value?.next_level_invitee_threshold) ?? null
})

const tierProgress = computed(() => {
  if (!detail.value || !nextTier.value) return 100
  const currentTier = detail.value.tiers.find((tier) => tier.level === detail.value?.automatic_level)
  const floor = currentTier?.min_qualified_invitees ?? 0
  const span = nextTier.value.min_qualified_invitees - floor
  if (span <= 0) return 100
  return Math.min(100, Math.max(0, ((detail.value.qualified_invitee_count - floor) / span) * 100))
})

const featuredMetric = computed(() => {
  return getAffiliateTierPresentation(detail.value?.automatic_level).featuredMetric
})

const acquisitionMetric = computed(() => featuredMetric.value === 'qualified' ? 'qualified' : 'invited')
const featuredStat = computed(() => {
  return featuredMetric.value === 'invited' || featuredMetric.value === 'qualified'
    ? 'acquisition'
    : featuredMetric.value
})
const currentTierLabel = computed(() => t(getAffiliateTierPresentation(detail.value?.automatic_level).labelKey))
const qualifiedRatio = computed(() => {
  const invited = normalizeCount(detail.value?.aff_count ?? 0)
  if (invited <= 0) return '0%'
  const qualified = normalizeCount(detail.value?.qualified_invitee_count ?? 0)
  return `${Math.min(100, Math.round((qualified / invited) * 100))}%`
})
const rewardSteps = computed(() => [
  {
    icon: 'userPlus' as const,
    title: t('affiliate.campaign.stepRegisterTitle'),
    description: t('affiliate.campaign.stepRegisterDescription')
  },
  {
    icon: 'creditCard' as const,
    title: t('affiliate.campaign.stepRechargeTitle', {
      amount: formatCurrency(detail.value?.qualification_amount ?? 0)
    }),
    description: t('affiliate.campaign.stepRechargeDescription')
  },
  {
    icon: 'gift' as const,
    title: t('affiliate.campaign.stepRewardTitle'),
    description: t('affiliate.campaign.stepRewardDescription')
  }
])
const promotionPitch = computed(() => t('affiliate.campaign.pitchTemplate', {
  link: inviteLink.value,
  amount: formatCurrency(detail.value?.qualification_amount ?? 0)
}))
const rebatePolicyRows = computed(() => {
  const freezeHours = normalizeCount(detail.value?.rebate_freeze_hours ?? 0)
  const durationDays = normalizeCount(detail.value?.rebate_duration_days ?? 0)
  const cap = detail.value?.rebate_per_invitee_cap ?? 0
  return [
    {
      key: 'freeze',
      label: t('affiliate.policy.freeze'),
      value: freezeHours > 0
        ? t('affiliate.policy.freezeValue', { hours: freezeHours })
        : t('affiliate.policy.freezeNone')
    },
    {
      key: 'duration',
      label: t('affiliate.policy.duration'),
      value: durationDays > 0
        ? t('affiliate.policy.durationValue', { days: durationDays })
        : t('affiliate.policy.durationPermanent')
    },
    {
      key: 'cap',
      label: t('affiliate.policy.cap'),
      value: Number.isFinite(cap) && cap > 0
        ? t('affiliate.policy.capValue', { amount: formatCurrency(cap) })
        : t('affiliate.policy.capNone')
    }
  ]
})
const rewardTasks = computed(() => detail.value?.rewards ?? [])
const hasActiveRewards = computed(() => rewardTasks.value.length > 0 && !rewardsExpired.value)
type RecordTab = 'invitees' | 'rewards' | 'policy'
const activeTab = ref<RecordTab>('invitees')
const recordTabs = computed(() => [
  { value: 'invitees' as const, label: t('affiliate.invitees.title'), count: invitees.value.length },
  ...(hasActiveRewards.value ? [{ value: 'rewards' as const, label: t('affiliate.rewards.title'), count: rewardTasks.value.filter(reward => reward.claimable && !reward.claimed).length }] : []),
  { value: 'policy' as const, label: t('affiliate.policy.title') }
])
watch(hasActiveRewards, available => {
  if (!available && activeTab.value === 'rewards') activeTab.value = 'invitees'
})

function rewardState(reward: AffiliateRewardProgress) {
  return reward.claimed ? 'claimed' : reward.claimable ? 'claimable' : 'locked'
}

function formatCount(value: number): string {
  return normalizeCount(value).toLocaleString()
}

function normalizeCount(value: number): number {
  return Number.isFinite(value) ? Math.floor(Math.max(0, value)) : 0
}

function rewardRequirementText(reward: AffiliateRewardProgress): string {
  return t('affiliate.rewards.requirement', {
    count: formatCount(reward.required_qualified_invitees)
  })
}

function rewardBenefitText(reward: AffiliateRewardProgress): string {
  if (reward.reward_type === 'subscription') {
    return t('affiliate.rewards.subscriptionBenefit', {
      group: rewardGroupLabel(reward),
      days: formatCount(reward.validity_days)
    })
  }
  return t('affiliate.rewards.balanceBenefit', {
    amount: formatCurrency(reward.balance_value)
  })
}

function rewardGroupLabel(reward: AffiliateRewardProgress): string {
  const name = reward.group_name?.trim()
  if (name) return name
  if (reward.group_id) return t('affiliate.rewards.groupFallback', { id: reward.group_id })
  return t('affiliate.rewards.subscriptionGeneric')
}

async function loadAffiliateDetail(): Promise<void> {
  loading.value = true
  try {
    detail.value = await userAPI.getAffiliateDetail()
    loadError.value = ''
    now.value = Date.now()
    const serverTime = Date.parse(detail.value.server_time ?? '')
    serverClockOffset.value = Number.isFinite(serverTime) ? serverTime - now.value : 0
  } catch (error) {
    loadError.value = extractApiErrorMessage(error, t('affiliate.loadFailed'))
  } finally {
    loading.value = false
  }
}

async function copyInviteLink(): Promise<void> {
  if (!inviteLink.value) return
  await copyToClipboard(inviteLink.value, t('affiliate.linkCopied'))
}

function notifyCopySuccess(messageKey: string): void {
  appStore.showSuccess(t(messageKey))
}

function notifyCopyError(): void {
  appStore.showError(t('common.copyFailed'))
}

async function claimReward(ruleId: number): Promise<void> {
  if (busy.value || rewardsExpired.value) return
  claimingRewardId.value = ruleId
  try {
    const result = await userAPI.claimAffiliateReward(ruleId)
    appStore.showSuccess(t('affiliate.rewards.claimSuccess', { code: result.code }))
    await loadAffiliateDetail()
  } catch (error) {
    appStore.showError(extractApiErrorMessage(error, t('affiliate.rewards.claimFailed')))
  } finally {
    claimingRewardId.value = null
  }
}

async function transferQuota(): Promise<void> {
  if (!canTransfer.value) return
  transferring.value = true
  try {
    const resp = await userAPI.transferAffiliateQuota()
    appStore.showSuccess(t('affiliate.transfer.success', { amount: formatCurrency(resp.transferred_quota) }))
    await Promise.all([
      loadAffiliateDetail(),
      authStore.refreshUser().catch(() => undefined),
    ])
  } catch (error) {
    appStore.showError(extractApiErrorMessage(error, t('affiliate.transferFailed')))
  } finally {
    transferring.value = false
  }
}

onMounted(() => {
  countdownTimer = setInterval(() => { now.value = Date.now() }, 1000)
  void loadAffiliateDetail()
})

onUnmounted(() => {
  clearInterval(countdownTimer)
})
</script>

<style scoped>
.affiliate-page { container-type: inline-size; display: grid; gap: var(--p-space-24); min-width: 0; padding-block-end: var(--p-space-24); background: transparent; }
.affiliate-header :deep(.p-page-header) { margin: 0; }
.affiliate-header :deep(.p-actions) { width: auto; }
.affiliate-loading { display: grid; gap: var(--p-space-24); }
.affiliate-overview { min-width: 0; }
.affiliate-stats { display: grid; grid-template-columns: repeat(4, minmax(0, 1fr)); gap: var(--p-space-12); }
.affiliate-stats [data-stat=available] :deep(dd) { color: var(--p-color-brand); }
.affiliate-stats [data-negative=true] :deep(dd), .affiliate-transfer-note[data-negative] { color: var(--p-color-danger); }
.affiliate-stats strong { color: var(--p-color-text); font-weight: 500; }
.affiliate-stats .p-help { margin-top: 0; }
.affiliate-stats .affiliate-transfer, .affiliate-stats .p-badge { margin-top: var(--p-space-4); }
.affiliate-transfer-note { margin-block-start: var(--p-space-8); font: var(--p-type-caption); }
.affiliate-workspace { display: grid; grid-template-columns: minmax(0, 1.2fr) minmax(0, 1fr); gap: var(--p-space-16); }
.affiliate-workspace[data-has-tiers=false] { grid-template-columns: minmax(0, 1fr); }
.affiliate-invite-tools, .affiliate-workspace > .tier-identity {
  min-width: 0;
  padding: var(--p-space-20);
  border: 1px solid var(--p-color-border-subtle);
  border-radius: var(--p-radius-surface);
  background: var(--p-color-surface);
  box-shadow: var(--workspace-panel-shadow, none);
}
.affiliate-invite-tools { display: grid; align-content: start; gap: var(--p-space-12); }
.affiliate-invite-tools h2 { display: flex; gap: var(--p-space-8); align-items: center; }
.affiliate-invite-tools h2 .p-icon { color: var(--p-color-brand); }
.affiliate-workspace :deep(.tier-current img) { filter: none; }
.affiliate-heading, .affiliate-copy-row, h3 { display: flex; align-items: center; gap: var(--p-space-12); min-width: 0; }
.affiliate-heading, .affiliate-copy-row { justify-content: space-between; }
.affiliate-heading { flex-wrap: wrap; }
h2, h3 { color: var(--p-color-text); font-size: 14px; line-height: 22px; font-weight: 600; }
.affiliate-materials { display: grid; min-width: 0; }
.affiliate-materials .affiliate-copy-row { min-height: var(--p-size-touch-target); padding-block: var(--p-space-8); border-bottom: 1px solid var(--p-color-border-subtle); }
.affiliate-copy-row > :first-child { min-width: 0; }
.affiliate-copy-row :is(.p-button, .p-copy-button) { flex: none; }
.affiliate-copy-row .p-help + code { margin-block-start: var(--p-space-4); }
code { display: block; min-width: 0; font: var(--p-type-code); user-select: all; overflow-wrap: anywhere; }
.affiliate-pitch { align-items: flex-start; color: var(--p-color-text-secondary); font-size: 13px; line-height: 22px; }
.affiliate-pitch p { overflow-wrap: anywhere; }
.affiliate-pitch .p-help { margin-block-end: var(--p-space-6); }
.affiliate-records { min-width: 0; }
.affiliate-panel { min-width: 0; padding-block-start: var(--p-space-20); }
.affiliate-panel[hidden] { display: none; }
.affiliate-panel > :first-child, .affiliate-panel > .affiliate-heading { margin-block-end: var(--p-space-16); }
.affiliate-panel > .affiliate-heading p { margin-block-start: var(--p-space-4); }
.affiliate-rewards { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: var(--p-space-16); margin-block-start: var(--p-space-16); }
.affiliate-rewards article { display: grid; min-width: 0; gap: var(--p-space-16); grid-template-rows: auto 1fr auto; padding: var(--p-space-20); border: 1px solid var(--p-color-border-subtle); border-radius: var(--p-radius-surface); background: var(--p-color-surface); }
.affiliate-rewards article[data-state=claimable] { border-color: var(--p-color-text-secondary); }
.affiliate-rewards .affiliate-heading { align-items: start; }
.affiliate-rewards h3 { flex: 1 1 100px; }
.benefit { margin-block-start: var(--p-space-8); color: var(--p-color-text); font-weight: 500; }
.remaining { display: flex; align-items: center; min-height: max(var(--p-target), var(--p-size-control-default)); }
.affiliate-policy { display: grid; gap: 0; }
.affiliate-policy > div { display: grid; grid-template-columns: minmax(140px, 1fr) minmax(0, 3fr); gap: var(--p-space-24); padding-block: var(--p-space-16); border-block-end: 1px solid var(--p-color-border-subtle); }
.affiliate-policy dd { color: var(--p-color-text-secondary); }
.affiliate-steps { margin-block-start: var(--p-space-16); }
summary { display: flex; align-items: center; gap: var(--p-space-8); min-height: var(--p-size-touch-target); width: fit-content; max-width: 100%; cursor: pointer; list-style: none; font: var(--p-type-label); font-weight: 500; }
summary::-webkit-details-marker { display: none; }
summary .p-icon { color: var(--p-color-text-secondary); transition: transform var(--p-motion-feedback); }
details[open] summary .p-icon { transform: rotate(180deg); }
summary:focus-visible { outline: 2px solid var(--p-color-focus); outline-offset: 2px; border-radius: var(--p-radius-small); }
.affiliate-reward-path { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: var(--p-space-24); margin-block-start: var(--p-space-12); padding: 0; list-style: none; }
.affiliate-reward-path li { min-width: 0; }
.affiliate-reward-path p { margin-block-start: var(--p-space-8); }
.p-table-scroll { border: 1px solid var(--p-color-border-subtle); border-radius: var(--p-radius-surface); background: var(--p-color-surface); }
.p-table-scroll :deep(table) { table-layout: fixed; }
.p-table-scroll :deep(td) { padding-block: var(--p-space-12); overflow-wrap: anywhere; }
.p-table-scroll :deep(tbody tr:last-child td) { border-block-end: 0; }
.affiliate-invitee-list { border-block-start: 1px solid var(--p-color-border-subtle); }
.affiliate-invitee-list :deep(.p-record) { padding: var(--p-space-16) 0; border: 0; border-block-end: 1px solid var(--p-color-border-subtle); border-radius: 0; background: transparent; }
.affiliate-invitee-list :deep(.p-record-summary) { grid-template-columns: auto 1fr; }
.affiliate-invitee-list :deep(.p-record-summary > :last-child) { text-align: end; }
@container (max-width: 855px) {
  .affiliate-stats { grid-template-columns: repeat(2, minmax(0, 1fr)); }
  .affiliate-workspace { grid-template-columns: minmax(0, 1fr); gap: var(--p-space-12); }
  .affiliate-invite-tools, .affiliate-workspace > .tier-identity { padding: var(--p-space-16); }
  .affiliate-rewards { grid-template-columns: repeat(2, minmax(0, 1fr)); }
}
@container (max-width: 560px) {
  .affiliate-stats { gap: var(--p-space-8); }
  .affiliate-transfer .p-button { min-height: var(--p-size-touch-target); padding-inline: var(--p-space-8); }
  .affiliate-rewards, .affiliate-reward-path { grid-template-columns: minmax(0, 1fr); }
  .affiliate-policy > div { grid-template-columns: minmax(0, 1fr); gap: var(--p-space-6); }
}
@supports not (container-type: inline-size) {
  @media (max-width: 855px) {
    .affiliate-stats { grid-template-columns: repeat(2, minmax(0, 1fr)); gap: var(--p-space-8); }
    .affiliate-workspace, .affiliate-rewards, .affiliate-reward-path, .affiliate-policy > div {
      grid-template-columns: minmax(0, 1fr);
      gap: var(--p-space-12);
    }
    .affiliate-invite-tools, .affiliate-workspace > .tier-identity { padding: var(--p-space-16); }
  }
}
@media (prefers-reduced-motion: reduce) { summary .p-icon { transition: none; } }
</style>
