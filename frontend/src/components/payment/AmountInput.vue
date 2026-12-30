<template>
  <div class="amount-picker">
    <fieldset>
      <legend>{{ t('payment.quickAmounts') }}</legend>
      <div class="amount-grid">
        <button v-for="amt in filteredAmounts" :key="amt" type="button" :aria-pressed="modelValue === amt"
          :aria-label="$slots.credit ? undefined : getAmountAriaLabel(amt)" :data-testid="`quick-amount-${amt}`" @click="selectAmount(amt)">
          <span data-testid="recharge-rule-row" class="tier">
            <span class="price">
              <span class="choice" aria-hidden="true"><PIcon v-if="modelValue === amt" name="check" size="small" /></span>
              <s v-if="getAmountDisplay(amt)?.original"><span class="p-visually-hidden">{{ t('payment.rechargePromotionOriginalPrice') }}</span>{{ getAmountDisplay(amt)?.original }}</s>
              <strong>{{ getAmountDisplay(amt)?.current ?? (currency ? formatPaymentAmount(amt, currency) : amt) }}</strong>
              <PBadge v-if="quoteFor(amt).percent > 0" tone="success" :class="{ 'bonus-badge': bonusMode === 'bonus' }" data-testid="quick-amount-bonus-badge">{{ badgeText(amt) }}</PBadge>
            </span>
            <span v-if="getAmountDisplay(amt)?.savings" class="saving" data-testid="recharge-promotion-savings">{{ getAmountDisplay(amt)?.savings }}</span>
            <slot name="credit" :amount="amt">
              <span v-if="showSecondLine" data-testid="quick-amount-credited">{{ secondLine(amt) }}</span>
            </slot>
          </span>
        </button>
      </div>
    </fieldset>
    <label v-if="allowCustom" class="custom">
      {{ t('payment.customAmount') }}
      <PInput v-model="customText" type="text" inputmode="decimal" :placeholder="placeholderText" @input.capture="handleInput">
        <template #prefix>$</template>
      </PInput>
    </label>
  </div>
</template>

<script setup lang="ts">
import { PBadge, PIcon, PInput } from '@/components/passion'
import { ref, computed, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import type { RechargeBonusTier } from '@/types/payment'
import { formatRechargeBonusNumber, quoteRechargeBonus, type RechargeBonusMode } from '@/utils/rechargeBonus'
import { formatPaymentAmount } from './currency'

const props = withDefaults(defineProps<{
  amounts?: number[]
  amountDisplay?: Record<number, {
    original?: string
    current?: string
    savings?: string
  }>
  modelValue: number | null
  min?: number
  max?: number
  allowCustom?: boolean
  /** 充值优惠阶梯（按 min_amount 升序）；为空时不显示价签与第二行 */
  bonusTiers?: RechargeBonusTier[]
  /** 阶梯模式：bonus 赠金 / discount 折扣 */
  bonusMode?: RechargeBonusMode
  /** 充值倍率（1 支付币种 = multiplier USD），用于计算到账金额 */
  multiplier?: number
  /** 支付币种（折扣模式第二行实付金额的币种与精度） */
  currency?: string
}>(), {
  amounts: () => [10, 20, 50, 100, 200, 500, 1000, 2000, 5000],
  min: 0,
  max: 0,
  allowCustom: true,
  bonusTiers: () => [],
  bonusMode: 'bonus',
  multiplier: 1,
  currency: undefined,
})

const emit = defineEmits<{
  'update:modelValue': [value: number | null]
}>()

const { t } = useI18n()

const customText = ref('')

// 0 = no limit
const filteredAmounts = computed(() =>
  props.amounts.filter((a) => (props.min <= 0 || a >= props.min) && (props.max <= 0 || a <= props.max))
)

const showSecondLine = computed(() => props.bonusTiers.length > 0)

function currencyDigits(): number {
  if (!props.currency) return 2
  try {
    return new Intl.NumberFormat(undefined, { style: 'currency', currency: props.currency }).resolvedOptions().maximumFractionDigits ?? 2
  } catch {
    return 2
  }
}

function quoteFor(amt: number) {
  return quoteRechargeBonus(props.bonusTiers, amt, {
    multiplier: props.multiplier,
    mode: props.bonusMode,
    currencyDigits: currencyDigits(),
  })
}

// 价签文案：赠金「+20%」，折扣「20% OFF」
function badgeText(amt: number): string {
  const percent = formatRechargeBonusNumber(quoteFor(amt).percent)
  return props.bonusMode === 'discount' ? `${percent}% OFF` : `+${percent}%`
}

function secondLine(amt: number): string {
  const quote = quoteFor(amt)
  if (props.bonusMode === 'discount') {
    return t('payment.rechargeBonus.payShort', { amount: formatPaymentAmount(quote.payBase, props.currency) })
  }
  return t('payment.rechargeBonus.creditedShort', { amount: '$' + quote.credited.toFixed(2) })
}

const placeholderText = computed(() => {
  if (props.min > 0 && props.max > 0) return `${props.min} - ${props.max}`
  if (props.min > 0) return `≥ ${props.min}`
  if (props.max > 0) return `≤ ${props.max}`
  return t('payment.enterAmount')
})

const AMOUNT_PATTERN = /^\d*(\.\d{0,2})?$/

function selectAmount(amt: number) {
  customText.value = String(amt)
  emit('update:modelValue', amt)
}

function getAmountDisplay(amt: number) {
  return props.amountDisplay?.[amt]
}

function getAmountAriaLabel(amt: number): string {
  const display = getAmountDisplay(amt)
  if (!display?.original) return display?.current ?? String(amt)
  return `${t('payment.rechargePromotionOriginalPrice')}: ${display.original}; ${display.current ?? amt}; ${display.savings ?? ''}`.trim()
}

function handleInput(e: Event) {
  const input = e.target as HTMLInputElement
  const val = input.value
  if (!AMOUNT_PATTERN.test(val)) {
    input.value = customText.value
    return
  }
  customText.value = val
  if (val === '') {
    emit('update:modelValue', null)
    return
  }
  const num = parseFloat(val)
  if (!isNaN(num) && num > 0) {
    emit('update:modelValue', num)
  } else {
    emit('update:modelValue', null)
  }
}

watch(() => props.modelValue, (v) => {
  if (v !== null && String(v) !== customText.value) {
    customText.value = String(v)
  }
}, { immediate: true })
</script>

<style scoped>
.amount-picker, .custom { display: grid; gap: var(--p-space-12); min-width: 0; }
fieldset { min-inline-size: 0; margin: 0; }
legend { font: var(--p-type-section); margin-bottom: var(--p-space-12); }
.amount-picker { container-type: inline-size; }
.amount-grid { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: var(--p-space-12); }
button { display: grid; min-width: 0; align-content: start; text-align: start; min-height: 76px; padding: var(--p-space-16); border: 1px solid var(--p-color-border-subtle); border-radius: var(--p-radius-surface); background: var(--p-color-surface); transition: border-color var(--p-motion-feedback), background var(--p-motion-feedback), transform var(--p-motion-feedback); }
button:hover { border-color: var(--p-color-border-control); background: var(--p-color-hover); }
button:active { transform: translateY(1px); }
button[aria-pressed="true"] { border-color: var(--p-color-primary); box-shadow: inset 0 0 0 1px var(--p-color-primary); }
.tier { container-type: inline-size; display: grid; min-width: 0; gap: var(--p-space-4); font: var(--p-type-caption); color: var(--p-color-text-secondary); overflow-wrap: anywhere; }
.price { position: relative; display: flex; gap: var(--p-space-6); align-items: center; flex-wrap: wrap; padding-inline-end: var(--p-space-20); }
.choice { position: absolute; inset-inline-end: 0; top: var(--p-space-4); width: var(--p-size-icon-small); height: var(--p-size-icon-small); display: grid; place-items: center; border: 1px solid var(--p-color-border-control); border-radius: var(--p-radius-round); }
button[aria-pressed="true"] .choice { background: var(--p-color-primary); color: var(--p-color-on-primary); border: 0; }
strong { font: var(--p-type-section); color: var(--p-color-text); }
.saving { color: var(--p-color-success); }
.price .bonus-badge {
  --ink: var(--p-color-recharge-bonus);
  --tint: color-mix(in srgb, var(--p-color-recharge-bonus) 9%, transparent);
}
button:focus-visible { outline: 2px solid var(--p-color-focus); outline-offset: 2px; }
@container (min-width: 540px) { .amount-grid { grid-template-columns: repeat(3, minmax(0, 1fr)); } }
@container (max-width: 440px) { .amount-grid { gap: var(--p-space-8); } button { padding: var(--p-space-12); } }
@container (max-width: 340px) { button { padding: var(--p-space-8); } }
@container (max-width: 264px) { .amount-grid { grid-template-columns: minmax(0, 1fr); } }
</style>
