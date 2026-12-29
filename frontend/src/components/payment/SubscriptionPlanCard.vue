<template>
  <article class="plan" :class="{ confirm }">
    <header>
      <div class="plan-meta"><PBadge>{{ pLabel }}</PBadge><span>/ {{ validitySuffix }}</span></div>
      <h3 :title="plan.name">{{ plan.name }}</h3>
      <div class="price">
        <strong v-if="priceLabel">{{ priceLabel }}</strong>
        <strong v-else>{{ planCurrencySymbol }}<span>{{ plan.price }}</span><small v-if="plan.currency">{{ plan.currency }}</small></strong>
        <template v-if="plan.original_price">
          <s v-if="originalLabel">{{ originalLabel }}</s>
          <s v-else>{{ planCurrencySymbol }}{{ plan.original_price }}<span v-if="plan.currency">{{ plan.currency }}</span></s>
          <PBadge v-if="discountText" tone="success">{{ discountText }}</PBadge>
        </template>
      </div>
      <p v-if="plan.description">{{ plan.description }}</p>
    </header>
    <dl>
      <div><dt>{{ t('payment.planCard.rate') }}</dt><dd>{{ rateDisplay }}</dd></div>
      <div v-if="hasPeakRate"><dt>{{ t('payment.planCard.peakRate') }}</dt><dd class="peak">{{ peakRateDisplay }}</dd></div>
      <div v-if="plan.daily_limit_usd != null"><dt>{{ t('payment.planCard.dailyLimit') }}</dt><dd>${{ plan.daily_limit_usd }}</dd></div>
      <div v-if="plan.weekly_limit_usd != null"><dt>{{ t('payment.planCard.weeklyLimit') }}</dt><dd>${{ plan.weekly_limit_usd }}</dd></div>
      <div v-if="plan.monthly_limit_usd != null"><dt>{{ t('payment.planCard.monthlyLimit') }}</dt><dd>${{ plan.monthly_limit_usd }}</dd></div>
      <div v-if="plan.daily_limit_usd == null && plan.weekly_limit_usd == null && plan.monthly_limit_usd == null">
        <dt>{{ t('payment.planCard.quota') }}</dt><dd>{{ t('payment.planCard.unlimited') }}</dd>
      </div>
      <div v-if="modelScopeLabels.length"><dt>{{ t('payment.planCard.models') }}</dt><dd>{{ modelScopeLabels.join(' / ') }}</dd></div>
    </dl>
    <ul v-if="plan.features?.length">
      <li v-for="feature in plan.features" :key="feature"><PIcon name="check" size="small" />{{ feature }}</li>
    </ul>
    <PButton v-if="!confirm" @click="emit('select', plan)">{{ isRenewal ? t('payment.renewNow') : t('payment.subscribeNow') }}</PButton>
  </article>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { SubscriptionPlan } from '@/types/payment'
import type { UserSubscription } from '@/types'
import { useAppStore } from '@/stores/app'
import { hasPeakRate as groupHasPeakRate, formatPeakRateWindow, serverTimezoneLabel } from '@/utils/peak-rate'
import { planValiditySuffix } from './validity'
import { currencySymbol } from '@/components/payment/currency'
import { platformLabel } from '@/utils/platformColors'
import { PBadge, PButton, PIcon } from '@/components/passion'

const props = defineProps<{ plan: SubscriptionPlan; activeSubscriptions?: UserSubscription[]; confirm?: boolean; priceLabel?: string; originalLabel?: string }>()
const emit = defineEmits<{ select: [plan: SubscriptionPlan] }>()
const { t } = useI18n()

const platform = computed(() => props.plan.group_platform || '')
const isRenewal = computed(() =>
  props.activeSubscriptions?.some(s => s.group_id === props.plan.group_id && s.status === 'active') ?? false
)

const pLabel = computed(() => platformLabel(platform.value))

const discountText = computed(() => {
  if (!props.plan.original_price || props.plan.original_price <= 0) return ''
  const pct = Math.round((1 - props.plan.price / props.plan.original_price) * 100)
  return pct > 0 ? `-${pct}%` : ''
})

const rateDisplay = computed(() => {
  const rate = props.plan.rate_multiplier ?? 1
  return `×${Number(rate.toPrecision(10))}`
})

const appStore = useAppStore()
const planCurrencySymbol = computed(() => currencySymbol(props.plan.currency || 'USD'))

const hasPeakRate = computed(() => groupHasPeakRate(props.plan))

const peakRateDisplay = computed(() => {
  return formatPeakRateWindow(props.plan, serverTimezoneLabel(appStore.cachedPublicSettings?.server_utc_offset))
})

const MODEL_SCOPE_LABELS: Record<string, string> = {
  claude: 'Claude',
  gemini_text: 'Gemini',
  gemini_image: 'Imagen',
}

const modelScopeLabels = computed(() => {
  if (platform.value !== 'antigravity') return []
  const scopes = props.plan.supported_model_scopes
  if (!scopes || scopes.length === 0) return []
  return scopes.map(s => MODEL_SCOPE_LABELS[s] || s)
})

const validitySuffix = computed(() => planValiditySuffix(props.plan, t))
</script>

<style scoped>
.plan { display: flex; flex-direction: column; gap: var(--p-space-16); min-width: 0; padding: var(--p-space-20); overflow-wrap: anywhere; background: var(--p-color-surface); color: var(--p-color-text); border: 1px solid var(--p-color-border-subtle); border-radius: var(--p-radius-surface); font: var(--p-type-body); font-variant-numeric: tabular-nums; transition: border-color var(--p-motion-feedback), background var(--p-motion-feedback), transform var(--p-motion-feedback); }
.plan:not(.confirm):hover { border-color: var(--p-color-border-control); background: var(--p-color-surface-raised); transform: translateY(-1px); }
.plan.confirm { padding: 0; border: 0; background: transparent; }
header, dl, ul { display: grid; gap: var(--p-space-8); }
.plan-meta, .price, li { display: flex; flex-wrap: wrap; align-items: center; gap: var(--p-space-8); }
h3 { font: var(--p-type-section); }
.plan:not(.confirm) h3 { display: -webkit-box; -webkit-line-clamp: 2; -webkit-box-orient: vertical; overflow: hidden; height: var(--p-space-48); }
.price strong { font: var(--p-type-metric); }
.price strong small, s span { margin-inline-start: var(--p-space-4); }
p, .plan-meta, s, small, dt { font: var(--p-type-label); color: var(--p-color-text-secondary); }
dl { padding-top: var(--p-space-12); border-top: 1px solid var(--p-color-border-subtle); }
dl div { display: grid; grid-template-columns: minmax(0, 1fr) minmax(0, 2fr); align-items: baseline; gap: var(--p-space-8); }
dd { text-align: end; }
.peak { color: var(--p-color-warning); }
li { flex-wrap: nowrap; align-items: baseline; }
li .p-icon { color: var(--p-color-success); flex-shrink: 0; align-self: flex-start; margin-top: var(--p-space-2); }
.plan .p-button { margin-top: auto; min-height: var(--p-size-touch-target); }
@media (max-width: 480px) { .plan:not(.confirm) { padding: var(--p-space-16); } }
</style>
