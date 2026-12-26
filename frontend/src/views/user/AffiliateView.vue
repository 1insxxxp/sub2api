<template>
  <AppLayout>
    <div class="passion-ui user-workspace affiliate-page" v-bind="appearance">
      <div v-if="detail" data-testid="affiliate-mobile-cta" class="affiliate-mobile-cta sticky md:hidden">
        <PButton variant="primary" :disabled="!inviteLink" @click="copyInviteLink">
          <template #leading><PIcon name="link" size="small" /></template>{{ t('affiliate.campaign.mobileCta') }}
        </PButton>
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
        <section data-testid="affiliate-progress-center" class="affiliate-section affiliate-overview" :aria-label="t('affiliate.campaign.progressTitle')">
          <div data-testid="affiliate-promotion-console">
            <PPageHeader :title="t('affiliate.campaign.progressTitle')" :description="`${t('affiliate.campaign.qualifiedRatio')} ${qualifiedRatio}`">
              <template v-if="detail.tiers?.length" #actions>
                <PBadge tone="brand">{{ currentTierLabel }}</PBadge>
                <span class="p-help">{{ nextTierCallout }}</span>
              </template>
            </PPageHeader>
          </div>
          <div class="affiliate-stats">
            <div data-stat="rate" :data-featured="featuredStat === 'rate' || undefined">
              <span v-if="featuredStat === 'rate'" class="sr-only">{{ t('affiliate.tiers.identity.featuredMetric') }}</span>
              <PStat :label="t('affiliate.stats.rebateRate')" :value="`${formattedRebateRate}%`" />
              <p class="p-help">{{ t('affiliate.stats.rebateRateHint') }}</p>
            </div>
            <div data-stat="acquisition" :data-metric="acquisitionMetric" :data-featured="featuredStat === 'acquisition' || undefined">
              <span v-if="featuredStat === 'acquisition'" class="sr-only">{{ t('affiliate.tiers.identity.featuredMetric') }}</span>
              <PStat data-acquisition="primary" :label="t(acquisitionMetric === 'qualified' ? 'affiliate.tiers.qualifiedCount' : 'affiliate.stats.invitedUsers')"
                :value="formatCount(acquisitionMetric === 'qualified' ? detail.qualified_invitee_count : detail.aff_count)" />
              <p data-acquisition="secondary" class="p-help">
                {{ t(acquisitionMetric === 'qualified' ? 'affiliate.stats.invitedUsers' : 'affiliate.tiers.qualifiedCount') }}
                <strong>{{ formatCount(acquisitionMetric === 'qualified' ? detail.aff_count : detail.qualified_invitee_count) }}</strong>
              </p>
            </div>
            <div data-stat="available" :data-negative="detail.aff_quota < 0">
              <PStat :label="t('affiliate.stats.availableQuota')" :value="formatCurrency(detail.aff_quota)" />
              <p v-if="detail.aff_quota === 0" class="p-help">{{ t('affiliate.transfer.empty') }}</p>
            </div>
            <div data-stat="history" :data-featured="featuredStat === 'history' || undefined">
              <span v-if="featuredStat === 'history'" class="sr-only">{{ t('affiliate.tiers.identity.featuredMetric') }}</span>
              <PStat :label="t('affiliate.stats.totalQuota')" :value="formatCurrency(detail.aff_history_quota)" />
              <p v-if="detail.aff_frozen_quota > 0" class="p-help">{{ t('affiliate.stats.frozenQuota') }}: {{ formatCurrency(detail.aff_frozen_quota) }}</p>
            </div>
          </div>
          <div class="affiliate-transfer">
            <p class="p-help" id="transfer-note">{{ t(detail.aff_quota < 0 ? 'affiliate.transfer.negative' : 'affiliate.transfer.description') }}</p>
            <PButton data-test="affiliate-transfer" aria-describedby="transfer-note" :loading="transferring"
              :disabled="!canTransfer" @click="transferQuota">
              <template #leading><PIcon name="dollar" size="small" /></template>
              {{ t(transferring ? 'affiliate.transfer.transferring' : 'affiliate.transfer.button') }}
            </PButton>
          </div>
        </section>

        <section class="affiliate-section" data-testid="affiliate-invite-tools" aria-labelledby="invite-title">
          <h2 id="invite-title">{{ t('affiliate.campaign.toolsTitle') }}</h2>
          <div class="affiliate-materials">
            <div class="affiliate-copy-row">
              <div><p class="p-help">{{ t('affiliate.yourCode') }}</p><code dir="ltr">{{ detail.aff_code }}</code></div>
              <PIconButton icon="copy" :label="t('affiliate.copyCode')" :disabled="!detail.aff_code" @click="copyCode" />
            </div>
            <div class="affiliate-copy-row">
              <div><p class="p-help">{{ t('affiliate.inviteLink') }}</p><code dir="ltr">{{ inviteLink }}</code></div>
              <PButton variant="primary" class="affiliate-desktop-link" :aria-label="t('affiliate.copyLink')" :disabled="!inviteLink" @click="copyInviteLink">
                <template #leading><PIcon name="link" size="small" /></template>{{ t('affiliate.copyLink') }}
              </PButton>
            </div>
          </div>
          <div class="affiliate-copy-row affiliate-pitch">
            <div><p class="p-help">{{ t('affiliate.campaign.pitch') }}</p><p>{{ promotionPitch }}</p></div>
            <PIconButton icon="copy" :label="t('affiliate.campaign.copyPitch')" :disabled="!inviteLink" @click="copyPromotionPitch" />
          </div>
        </section>

        <section v-if="rewardTasks.length && !rewardsExpired" class="affiliate-section" data-testid="affiliate-milestone-rewards" aria-labelledby="rewards-title">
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
                <PIconButton icon="copy" :label="t('affiliate.rewards.copyCode')" :disabled="!reward.code" @click="copyRewardCode(reward.code)" />
              </div>
              <PButton v-else-if="reward.claimable" :loading="claimingRewardId === reward.id" :disabled="busy" @click="claimReward(reward.id)">
                <template #leading><PIcon name="gift" size="small" /></template>
                {{ t(claimingRewardId === reward.id ? 'affiliate.rewards.claiming' : 'affiliate.rewards.claim') }}
              </PButton>
              <p v-else class="p-help remaining">{{ t('affiliate.rewards.remaining', { count: formatCount(reward.remaining_invitees) }) }}</p>
            </article>
          </div>
        </section>

        <AffiliateTierIdentity v-if="detail.tiers?.length" class="affiliate-section" :detail="detail" :next-tier="nextTier"
          :progress="tierProgress" :formatted-rate="formattedRebateRate" />
        <section data-testid="affiliate-rebate-policy" class="affiliate-section" aria-labelledby="policy-title">
          <h2 id="policy-title">{{ t('affiliate.policy.title') }}</h2>
          <dl class="affiliate-policy">
            <div v-for="item in rebatePolicyRows" :key="item.key"><dt class="p-help">{{ item.label }}</dt><dd>{{ item.value }}</dd></div>
          </dl>
          <details>
            <summary>{{ t('affiliate.campaign.stepsTitle') }}</summary>
            <ol class="affiliate-policy">
              <li v-for="step in rewardSteps" :key="step.title" data-testid="affiliate-reward-step">
                <h3><PIcon :name="step.icon" size="small" />{{ step.title }}</h3><p class="p-help">{{ step.description }}</p>
              </li>
            </ol>
          </details>
        </section>

        <section class="affiliate-section" aria-labelledby="invitees-title">
          <h2 id="invitees-title">{{ t('affiliate.invitees.title') }}</h2>
          <PEmptyState v-if="!detail.invitees.length" :title="t('affiliate.invitees.empty')" icon="userPlus" compact />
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
            <div data-testid="invitees-mobile" class="md:hidden">
              <PRecordCard v-for="item in invitees" :key="item.id">
                <template #identity><span class="break-all">{{ item.email }}</span></template>
                <template #status><PBadge :tone="item.tone">{{ item.status }}</PBadge></template>
                <template #summary><span class="p-help">{{ t('affiliate.invitees.columns.joinedAt') }}</span><span>{{ item.joined }}</span></template>
              </PRecordCard>
            </div>
          </template>
        </section>
      </template>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import AffiliateTierIdentity from '@/components/affiliate/AffiliateTierIdentity.vue'
import AppLayout from '@/components/layout/AppLayout.vue'
import {
  PBadge, PButton, PEmptyState, PErrorState, PIcon, PIconButton, PInlineAlert,
  PPageHeader, PRecordCard, PSkeleton, PStat, PTable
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
const nextTierCallout = computed(() => {
  if (!nextTier.value) return t('affiliate.campaign.maxTier')
  return t('affiliate.campaign.nextTier', {
    count: formatCount(detail.value?.remaining_qualified_invitees ?? 0),
    level: t(getAffiliateTierPresentation(nextTier.value.level).labelKey)
  })
})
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

async function copyCode(): Promise<void> {
  if (!detail.value?.aff_code) return
  await copyToClipboard(detail.value.aff_code, t('affiliate.codeCopied'))
}

async function copyInviteLink(): Promise<void> {
  if (!inviteLink.value) return
  await copyToClipboard(inviteLink.value, t('affiliate.linkCopied'))
}

async function copyPromotionPitch(): Promise<void> {
  if (!promotionPitch.value) return
  await copyToClipboard(promotionPitch.value, t('affiliate.campaign.pitchCopied'))
}

async function copyRewardCode(code?: string): Promise<void> {
  if (!code) return
  await copyToClipboard(code, t('affiliate.rewards.codeCopied'))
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
.affiliate-page { container-type: inline-size; min-width: 0; padding-block-end: var(--p-space-24); background: transparent; }
.affiliate-loading, .affiliate-section:not(.tier-identity), .affiliate-rewards article {
  display: grid; grid-template-columns: minmax(0, 1fr); gap: var(--p-space-16);
}
.affiliate-section { padding-block: var(--p-space-24); border-block-start: 1px solid var(--p-color-border-subtle); }
.affiliate-section.affiliate-overview { padding-block-start: 0; border: 0; }
.affiliate-overview .p-page-header { margin: 0; }
.affiliate-overview :deep(.p-actions) { flex-wrap: wrap; }
.affiliate-heading, .affiliate-transfer, .affiliate-copy-row, h3 { display: flex; align-items: center; gap: var(--p-space-12); }
.affiliate-heading, .affiliate-transfer { justify-content: space-between; flex-wrap: wrap; }
h3 { font-weight: 600; gap: var(--p-space-6); }
.affiliate-heading h2 + p, .benefit, .affiliate-stats p { margin-block-start: var(--p-space-4); }
.affiliate-stats, .affiliate-policy, .affiliate-materials, .affiliate-rewards { display: grid; gap: var(--p-space-16); }
.affiliate-stats { grid-template-columns: repeat(4, minmax(0, 1fr)); }
.affiliate-stats > div { display: grid; grid-template-rows: subgrid; grid-row: span 2; gap: 0; }
.affiliate-stats [data-featured] :deep(dd) { color: var(--p-color-brand); }
.affiliate-stats [data-negative=true] :deep(dd) { color: var(--p-color-danger); }
.affiliate-transfer { padding-block-start: var(--p-space-12); border-block-start: 1px solid var(--p-color-border-subtle); }
.affiliate-transfer p { flex: 1 1 200px; }
.affiliate-materials { grid-template-columns: minmax(0, 1fr) minmax(0, 2fr); }
.affiliate-copy-row { justify-content: space-between; gap: var(--p-space-8); }
.affiliate-copy-row > :first-child { min-width: 0; }
.affiliate-copy-row .p-button { flex: none; }
.affiliate-materials .affiliate-copy-row, .affiliate-rewards article, .p-table-scroll, .p-record { background: var(--p-color-surface); }
.affiliate-materials .affiliate-copy-row { padding: var(--p-space-8) var(--p-space-8) var(--p-space-8) var(--p-space-12); border: 1px solid var(--p-color-border-subtle); border-radius: var(--p-radius-control); }
code { font: var(--p-type-code); user-select: all; overflow-wrap: anywhere; }
.affiliate-pitch { padding-inline-end: var(--p-space-8); }
.affiliate-rewards, .affiliate-policy { grid-template-columns: repeat(3, minmax(0, 1fr)); }
.affiliate-rewards article { gap: var(--p-space-12); grid-template-rows: auto 1fr auto; padding: var(--p-space-16); border: 1px solid var(--p-color-border-subtle); border-radius: var(--p-radius-surface); }
.affiliate-rewards .affiliate-heading { align-items: start; gap: var(--p-space-8); }
.affiliate-rewards h3 { flex: 1 1 120px; }
.benefit { font-weight: 500; }
.remaining { display: flex; align-items: center; min-height: max(var(--p-target), var(--p-size-control-default)); }
.affiliate-policy { padding: 0; list-style: none; }
.affiliate-policy :is(dd, p) { margin-block-start: var(--p-space-4); }
summary { cursor: pointer; min-height: var(--p-target); padding-block: var(--p-space-8); font: var(--p-type-label); }
details[open] ol { margin-block-start: var(--p-space-8); }
.p-alert { margin-block-end: var(--p-space-16); }
.p-alert .p-button { display: flex; margin-block-start: var(--p-space-8); }
.p-table-scroll :deep(table) { table-layout: fixed; }
.p-record + .p-record { margin-block-start: var(--p-space-8); }
.p-record :deep(.p-record-summary) { grid-template-columns: auto 1fr; }
.p-record :deep(.p-record-summary > :last-child) { text-align: end; }
.affiliate-mobile-cta { top: var(--p-size-header); z-index: 1; background: var(--p-color-canvas); padding-block: var(--p-space-8); margin-block-end: var(--p-space-12); }
.affiliate-mobile-cta .p-button { width: 100%; }
@container (max-width: 855px) {
  .affiliate-stats, .affiliate-rewards { grid-template-columns: repeat(2, minmax(0, 1fr)); }
  .affiliate-materials, .affiliate-policy { grid-template-columns: minmax(0, 1fr); }
  .affiliate-stats :deep(dd) { font: var(--p-type-page); }
}
@container (max-width: 560px) {
  .affiliate-rewards { grid-template-columns: minmax(0, 1fr); }
  .affiliate-section { padding-block: var(--p-space-20); }
  .affiliate-materials, .affiliate-rewards { gap: var(--p-space-8); }
  .affiliate-transfer .p-button { flex-grow: 1; }
}
@media (max-width: 767px) {
  .affiliate-desktop-link { display: none; }
  .affiliate-page :is(button,summary) { scroll-margin-block-start: calc(var(--p-size-header) + var(--p-space-64)); }
}
</style>
