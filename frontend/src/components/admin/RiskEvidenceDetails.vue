<template>
  <div data-test="risk-evidence" class="risk-evidence" :class="{ 'risk-evidence-compact': compact }">
    <p v-if="!evidence && rules.length" class="risk-evidence-muted">{{ tr('legacyMissing') }}</p>
    <ul v-if="rules.length" class="space-y-3">
      <li v-for="(rule, index) in rules" :key="index" data-test="risk-evidence-rule" class="space-y-1">
        <p class="font-medium">{{ ruleLabel(rule.code, context) }}</p>
        <p v-if="rule.related_email || rule.related_user_id !== undefined" class="flex flex-wrap gap-x-2">
          <span class="risk-evidence-muted">{{ tr('relatedAccount') }}</span>
          <span v-if="rule.related_email">{{ rule.related_email }}</span>
          <span v-if="rule.related_user_id !== undefined">ID {{ rule.related_user_id }}</span>
        </p>
        <p v-if="rule.related_status || rule.related_date" class="flex flex-wrap gap-x-2">
          <span v-if="rule.related_status">{{ relatedStatus(rule.related_status) }}</span>
          <time v-if="rule.related_date" :datetime="rule.related_date">{{ rule.related_date }}</time>
        </p>
        <div v-if="rule.indicator_count !== undefined || rule.threshold !== undefined" class="risk-evidence-muted">
          <p class="flex flex-wrap gap-x-3 tabular-nums">
            <span v-if="rule.indicator_count !== undefined">{{ tr('indicatorCount', { count: rule.indicator_count }) }}</span>
            <span v-if="rule.threshold !== undefined">{{ tr('threshold', { count: rule.threshold }) }}</span>
          </p>
          <p v-if="usesAssociationCounting(rule)">{{ tr('countingHint') }}</p>
        </div>
        <dl v-if="rule.review_date || rule.review_status || rule.review_trigger_reason" class="risk-evidence-review">
          <div v-if="rule.review_date">
            <dt>{{ tr('reviewDate') }}</dt>
            <dd><time :datetime="rule.review_date">{{ rule.review_date }}</time></dd>
          </div>
          <div v-if="rule.review_status">
            <dt>{{ tr('reviewStatus') }}</dt>
            <dd>{{ originalReviewStatus(rule.review_status) }}</dd>
          </div>
          <div v-if="rule.review_trigger_reason">
            <dt>{{ tr('reviewTrigger') }}</dt>
            <dd>{{ ruleLabel(rule.review_trigger_reason, 'checkin') }}</dd>
          </div>
        </dl>
        <ul class="list-disc space-y-1 pl-4">
          <li v-for="(item, itemIndex) in rule.items" :key="itemIndex" data-test="risk-evidence-item">
            <span>{{ itemLabel(item.kind) }}</span>
            <span v-if="item.value && !labelOnlyKinds.has(item.kind)"> · {{ item.value }}</span>
            <span v-if="item.email"> · {{ item.email }}</span>
            <span v-if="item.user_id !== undefined"> · ID {{ item.user_id }}</span>
          </li>
        </ul>
      </li>
    </ul>
    <p v-else class="risk-evidence-muted">
      {{ context === 'trial' ? t('onsiteSupport.admin.noRisk') : tr('noRules') }}
    </p>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { RiskEvidenceRule, RiskReviewEvidence } from '@/api/riskEvidence'

const props = withDefaults(defineProps<{
  evidence?: RiskReviewEvidence | null
  context?: 'checkin' | 'trial'
  fallbackRules?: RiskEvidenceRule[]
  compact?: boolean
}>(), {
  context: 'checkin',
  fallbackRules: () => [],
  compact: false,
})

const { t } = useI18n()
const tr = (key: string, params: Record<string, number> = {}) => t('admin.checkinRisk.details.' + key, params)
const rules = computed(() => props.evidence ? props.evidence.rules : props.fallbackRules)
const associationCodes = new Set([
  'association_browser', 'association_ip', 'association_invitation',
  'association_browser_ip', 'association_browser_invitation', 'association_ip_invitation',
  'association_browser_ip_invitation',
])
const checkinCodes = new Set([
  ...associationCodes, 'browser', 'confirmed_identity', 'invitation_registration_ip', 'repeated_ip',
])
const trialCodes = new Set([
  'registration_ip_24h', 'registration_burst', 'usage_ip_association', 'usage_ip_shared',
  ...associationCodes, 'browser', 'ip', 'invitation', 'confirmed_identity',
  'numeric_qq_required', 'checkin_review', 'browser_missing',
])
const itemKinds = new Set([
  'registered_at', 'registration_ip', 'usage_ip', 'window_start', 'claimed_at',
  'ip', 'registration_ip', 'login_ip', 'payment_ip', 'usage_ip', 'checkin_ip',
  'browser', 'invited_by', 'invited_user', 'common_inviter',
  'confirmed_identity', 'cookie_missing', 'browser_hash_missing', 'email',
])
const labelOnlyKinds = new Set(['cookie_missing', 'browser_hash_missing', 'legacy_details_missing'])
const relatedStatuses = new Set([
  'checkin_awarded', 'checkin_browser_claimed', 'pending', 'granted', 'rejected',
])
const reviewStatuses = new Set(['observed', 'pending', 'approved', 'rejected', 'none'])

function usesAssociationCounting(rule: RiskEvidenceRule) {
  return associationCodes.has(rule.code) ||
    (rule.code === 'checkin_review' && associationCodes.has(rule.review_trigger_reason ?? ''))
}

function ruleLabel(code: string, context: 'checkin' | 'trial') {
  if (context === 'trial') {
    return t(`onsiteSupport.risk.${trialCodes.has(code) ? code : 'other'}`)
  }
  return checkinCodes.has(code) ? t('admin.checkinRisk.reviewReasons.' + code) : tr('otherRule')
}

function itemLabel(kind: string) {
  if (kind === 'legacy_details_missing') {
    return tr('legacyMissing')
  }
  return tr('items.' + (itemKinds.has(kind) ? kind : 'other'))
}

function relatedStatus(value: string) {
  return relatedStatuses.has(value) ? tr('relatedStatuses.' + value) : value
}

function originalReviewStatus(value: string) {
  return reviewStatuses.has(value) ? t('admin.checkinRisk.statuses.' + value) : value
}
</script>

<style scoped>
.risk-evidence {
  min-width: 0;
  white-space: normal;
  overflow-wrap: anywhere;
  font-size: 0.75rem;
  line-height: 1.5;
}
.risk-evidence-compact { width: 26rem; max-width: 100%; }
.risk-evidence-muted, .risk-evidence-review dt { color: var(--workspace-muted); }
.risk-evidence-review { display: grid; gap: 0.25rem; }
.risk-evidence-review > div { display: flex; flex-wrap: wrap; column-gap: 0.5rem; }
.risk-evidence-review dd { min-width: 0; }
</style>
