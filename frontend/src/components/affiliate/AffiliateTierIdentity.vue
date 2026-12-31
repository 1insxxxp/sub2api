<template>
  <section data-testid="tier-summary" :data-tier-theme="presentation.theme" class="tier-identity" aria-labelledby="tier-title">
    <div class="tier-overview">
      <div class="tier-current">
        <img data-testid="current-tier-badge" :src="badgeSource(currentLevel)" alt="" width="48" height="48" />
        <div>
          <p class="p-help">{{ t('affiliate.tiers.currentLevel') }}</p>
          <h2 id="tier-title">{{ tierLabel(currentLevel) }}</h2>
        </div>
      </div>
      <div>
        <p class="p-help">{{ t('affiliate.tiers.effectiveRate') }}</p>
        <div class="tier-rate">
          <strong>{{ safeFormattedRate }}%</strong>
          <PBadge v-if="detail.has_custom_rebate_rate" tone="brand">{{ t('affiliate.tiers.customRate') }}</PBadge>
        </div>
      </div>
      <div class="tier-goal">
        <p class="p-help">{{ t('affiliate.tiers.identity.stageObjective') }}</p>
        <p>{{ objectiveText }}</p>
      </div>
    </div>
    <div class="tier-count">
      <span>{{ t('affiliate.tiers.qualifiedCount') }} <strong>{{ formatCount(safeQualifiedCount) }}</strong></span>
      <span>{{ displayNextTier ? progressLabel : t('affiliate.tiers.highestLevel') }}</span>
    </div>
    <PProgress v-if="displayNextTier" :label="progressLabel" :value="safeProgress" :value-text="progressLabel" />
    <component :is="collapsible ? 'details' : 'div'" class="tier-rules-disclosure">
      <summary v-if="collapsible">{{ t('affiliate.tiers.rulesTitle') }}<PIcon name="chevronDown" size="small" /></summary>
      <h3 v-else>{{ t('affiliate.tiers.rulesTitle') }}</h3>
      <p class="p-help">{{ t('affiliate.tiers.rulesDescription', { amount: formatCurrency(normalizeNumber(detail.qualification_amount)) }) }}</p>
      <ol class="tier-rules">
      <li v-for="tier in detail.tiers" :key="tier.level" data-testid="tier-rule" class="tier-identity__rule-card"
        :data-current="isCurrentTier(tier.level)" :data-tier-state="tierRuleState(tier.level)"
        :aria-current="isCurrentTier(tier.level) ? 'step' : undefined">
        <div class="tier-rule-heading">
          <img data-testid="tier-rule-badge" :src="badgeSource(tier.level)" alt="" width="32" height="32" />
          <strong>{{ tierLabel(tier.level) }}</strong><span>{{ formatRate(tier.rate_percent) }}%</span>
        </div>
        <p data-testid="tier-rule-requirement" class="break-words">
          {{ t('affiliate.tiers.requirement', { count: normalizeNumber(tier.min_qualified_invitees, Infinity, true) }) }}
        </p>
        <div class="tier-state">
          <PBadge :tone="isCurrentTier(tier.level) ? 'brand' : 'neutral'">{{ tierRuleStatusLabel(tier.level) }}</PBadge>
          <span v-if="tierRuleState(tier.level) === 'locked'" class="p-help">
            {{ t('affiliate.tiers.ruleStatus.remaining', { count: remainingForTier(tier) }) }}
          </span>
        </div>
      </li>
      </ol>
    </component>
  </section>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { PBadge, PIcon, PProgress } from '@/components/passion'
import standardTierBadge from '@/assets/affiliate-tiers/standard.webp'
import bronzeTierBadge from '@/assets/affiliate-tiers/bronze.webp'
import silverTierBadge from '@/assets/affiliate-tiers/silver.webp'
import goldTierBadge from '@/assets/affiliate-tiers/gold.webp'
import {
  getAffiliateTierPresentation,
  normalizeAffiliateTier
} from '@/config/affiliateTierPresentation'
import type {
  AffiliateTier,
  AffiliateTierDefinition,
  UserAffiliateDetail
} from '@/types'
import { formatCurrency } from '@/utils/format'

const props = defineProps<{
  detail: UserAffiliateDetail
  nextTier: AffiliateTierDefinition | null
  progress: number
  formattedRate: string
  collapsible?: boolean
}>()

const { t } = useI18n()

const tierBadgeSources: Readonly<Record<AffiliateTier, string>> = Object.freeze({
  standard: standardTierBadge,
  bronze: bronzeTierBadge,
  silver: silverTierBadge,
  gold: goldTierBadge
})

type TierRuleState = 'unlocked' | 'current' | 'locked'

const currentLevel = computed<AffiliateTier>(() => normalizeAffiliateTier(props.detail.automatic_level))
const currentTierIndex = computed(() => {
  const index = props.detail.tiers.findIndex((tier) => (
    normalizeAffiliateTier(tier.level) === currentLevel.value
  ))
  return index >= 0 ? index : 0
})
const presentation = computed(() => getAffiliateTierPresentation(currentLevel.value))
const displayNextTier = computed(() => presentation.value.theme === 'core' ? null : props.nextTier)
const safeProgress = computed(() => normalizeNumber(props.progress, 100))
const safeAffCount = computed(() => normalizeNumber(props.detail.aff_count))
const safeQualifiedRatioCount = computed(() => normalizeNumber(props.detail.qualified_invitee_count))
const safeQualifiedCount = computed(() => normalizeNumber(props.detail.qualified_invitee_count, Infinity, true))
const safeRemainingCount = computed(() => normalizeNumber(props.detail.remaining_qualified_invitees, Infinity, true))
const safeHistoryRebate = computed(() => normalizeNumber(props.detail.aff_history_quota))
const safeFormattedRate = computed(() => formatSafeNumber(props.formattedRate, 100))
const safeNextTierTarget = computed(() => normalizeNumber(
  displayNextTier.value?.min_qualified_invitees ?? 0,
  Infinity,
  true
))
const qualifiedRatio = computed(() => {
  if (safeAffCount.value <= 0) return '0%'
  const ratio = normalizeNumber(
    (safeQualifiedRatioCount.value / safeAffCount.value) * 100,
    100
  )
  return `${Math.round(ratio)}%`
})
const progressLabel = computed(() => t('affiliate.tiers.nextProgress', {
  current: safeQualifiedCount.value,
  target: safeNextTierTarget.value
}))
const objectiveText = computed(() => t(presentation.value.objectiveKey, {
  count: safeRemainingCount.value,
  ratio: qualifiedRatio.value,
  rebate: formatCurrency(safeHistoryRebate.value),
  qualified: safeQualifiedCount.value,
  rate: `${safeFormattedRate.value}%`
}))

function tierLabel(level: AffiliateTier | string): string {
  return t(getAffiliateTierPresentation(level).labelKey)
}

function badgeSource(level: AffiliateTier | string): string {
  return tierBadgeSources[normalizeAffiliateTier(level)]
}

function isCurrentTier(level: AffiliateTier): boolean {
  return level === currentLevel.value
}

function tierRuleState(level: AffiliateTier): TierRuleState {
  const index = props.detail.tiers.findIndex((tier) => tier.level === level)
  if (index === currentTierIndex.value) return 'current'
  return index >= 0 && index < currentTierIndex.value ? 'unlocked' : 'locked'
}

function tierRuleStatusLabel(level: AffiliateTier): string {
  return t(`affiliate.tiers.ruleStatus.${tierRuleState(level)}`)
}

function remainingForTier(tier: AffiliateTierDefinition): number {
  const threshold = normalizeNumber(tier.min_qualified_invitees, Infinity, true)
  return Math.max(0, threshold - safeQualifiedCount.value)
}

function normalizeNumber(value: number | string, max = Infinity, integer = false): number {
  const parsed = typeof value === 'string' && value.trim() === '' ? 0 : Number(value)
  if (!Number.isFinite(parsed)) return 0
  const normalized = Math.min(max, Math.max(0, parsed))
  return integer ? Math.floor(normalized) : normalized
}

function formatSafeNumber(value: number | string, max = Infinity): string {
  const rounded = Math.round(normalizeNumber(value, max) * 100) / 100
  return Number.isInteger(rounded) ? String(rounded) : rounded.toString()
}

function formatRate(value: number): string {
  return formatSafeNumber(value, 100)
}

function formatCount(value: number): string {
  return value.toLocaleString()
}
</script>

<style scoped>
.tier-identity { container-type: inline-size; min-width: 0; }
.tier-overview { display: grid; grid-template-columns: auto auto minmax(0, 1fr); gap: var(--p-space-32); align-items: center; }
.tier-current, .tier-rate, .tier-state, .tier-count, .tier-rule-heading { display: flex; align-items: center; gap: var(--p-space-8); }
.tier-rate, .tier-state, .tier-count { flex-wrap: wrap; }
.tier-current img, .tier-rule-heading img { flex: none; object-fit: contain; filter: grayscale(1); }
.tier-rate strong, .tier-rule-heading span { font: var(--p-type-section); }
.tier-count { justify-content: space-between; margin-block-start: var(--p-space-16); color: var(--p-color-text-secondary); font: var(--p-type-label); }
.tier-count strong { color: var(--p-color-text); }
.p-progress { display: block; margin-block-start: var(--p-space-8); }
h3 { margin: var(--p-space-24) 0 var(--p-space-4); font: var(--p-type-section); }
.tier-rules-disclosure { margin-block-start: var(--p-space-16); }
summary { display: flex; align-items: center; gap: var(--p-space-8); min-height: var(--p-size-touch-target); width: fit-content; max-width: 100%; cursor: pointer; list-style: none; font: var(--p-type-label); font-weight: 500; }
summary::-webkit-details-marker { display: none; }
summary .p-icon { color: var(--p-color-text-secondary); transition: transform var(--p-motion-feedback); }
details[open] summary .p-icon { transform: rotate(180deg); }
summary:focus-visible { outline: 2px solid var(--p-color-focus); outline-offset: 2px; border-radius: var(--p-radius-small); }
.tier-rules { display: grid; grid-template-columns: repeat(4, minmax(0, 1fr)); gap: var(--p-space-12); padding: 0; margin: var(--p-space-16) 0 0; list-style: none; }
.tier-identity__rule-card { display: grid; grid-template-columns: minmax(0, 1fr); grid-template-rows: auto 1fr auto; gap: var(--p-space-8); border: 1px solid var(--p-color-border-subtle); padding: var(--p-space-16); border-radius: var(--p-radius-surface); }
.tier-identity__rule-card { background: var(--p-color-surface); }
.tier-identity__rule-card[aria-current] { border-color: var(--p-color-border-control); background: var(--p-color-active); }
.tier-rule-heading span { margin-inline-start: auto; }
.tier-state { align-items: baseline; }
@media (prefers-reduced-motion: reduce) { summary .p-icon { transition: none; } }
@supports not (container-type: inline-size) {
  @media (max-width: 855px) {
    .tier-overview { grid-template-columns: repeat(2, minmax(0, 1fr)); gap: var(--p-space-16); }
    .tier-goal { grid-column: 1 / -1; }
    .tier-current img { width: 32px; height: 32px; }
    .tier-rules { grid-template-columns: minmax(0, 1fr); }
  }
}
@container (max-width: 855px) {
  .tier-overview { grid-template-columns: repeat(2, minmax(0, 1fr)); gap: var(--p-space-16); }
  .tier-goal { grid-column: 1 / -1; }
  .tier-rules { grid-template-columns: repeat(2, minmax(0, 1fr)); }
}
@container (max-width: 460px) {
  .tier-rules { grid-template-columns: minmax(0, 1fr); gap: var(--p-space-8); }
  .tier-identity__rule-card { grid-template-rows: auto auto; grid-template-columns: minmax(0, 1fr) auto; padding: var(--p-space-12); align-items: center; }
  .tier-rule-heading { grid-column: 1 / -1; }
  .tier-state { justify-content: end; max-width: 144px; }
  .tier-current img { width: 32px; height: 32px; }
}
</style>
