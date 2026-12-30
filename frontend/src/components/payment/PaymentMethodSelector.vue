<template>
  <fieldset>
    <legend>{{ t('payment.paymentMethod') }}</legend>
    <div data-testid="payment-method-grid" class="methods">
      <button v-for="method in sortedMethods" :key="method.id || method.type" type="button"
        :title="methodLabel(method)" :disabled="!method.available" :aria-pressed="selected === (method.id || method.type)"
        @click="method.available && emit('select', method.id || method.type)">
        <img :src="methodIcon(method.type)" alt="" width="24" height="24" />
        <span>
          <strong data-testid="payment-method-label">{{ methodLabel(method) }}</strong>
          <small>{{ t('payment.fee') }} {{ method.fee_rate }}%</small>
        </span>
        <PIcon name="checkCircle" size="small" />
      </button>
    </div>
  </fieldset>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { PIcon } from '@/components/passion'
import { METHOD_ORDER, isBuiltInAlipayMethod, isBuiltInWxpayMethod } from './providerConfig'
import alipayIcon from '@/assets/icons/alipay.svg'
import wxpayIcon from '@/assets/icons/wxpay.svg'
import stripeIcon from '@/assets/icons/stripe.svg'
import airwallexIcon from '@/assets/icons/airwallex.svg'
import paymentIcon from '@/assets/icons/payment.svg'

export interface PaymentMethodOption {
  id?: string
  provider_name?: string
  type: string
  display_name?: string
  fee_rate: number
  available: boolean
}

const props = defineProps<{
  methods: PaymentMethodOption[]
  selected: string
}>()

const emit = defineEmits<{
  select: [type: string]
}>()

const { t } = useI18n()

const METHOD_ICONS: Record<string, string> = {
  alipay: alipayIcon,
  wxpay: wxpayIcon,
  stripe: stripeIcon,
  airwallex: airwallexIcon,
  credit_card: paymentIcon,
}

const sortedMethods = computed(() => {
  if (props.methods.some(method => method.id)) return props.methods
  const order: readonly string[] = METHOD_ORDER
  return [...props.methods].sort((a, b) => {
    const ai = order.indexOf(a.type)
    const bi = order.indexOf(b.type)
    return (ai === -1 ? 999 : ai) - (bi === -1 ? 999 : bi)
  })
})

function methodIcon(type: string): string {
  if (isBuiltInAlipayMethod(type)) return METHOD_ICONS.alipay
  if (isBuiltInWxpayMethod(type)) return METHOD_ICONS.wxpay
  if (type === 'airwallex') return METHOD_ICONS.airwallex
  return METHOD_ICONS[type] || paymentIcon
}

function methodLabel(method: PaymentMethodOption): string {
  return method.display_name || t(`payment.methods.${method.type}`, method.type)
}
</script>

<style scoped>
fieldset { min-inline-size: 0; margin: 0; }
legend { font: var(--p-type-section); margin-bottom: var(--p-space-12); }
.methods { display: grid; grid-template-columns: repeat(auto-fit, minmax(min(100%, 144px), 1fr)); gap: var(--p-space-8); }
button { display: flex; min-width: 0; min-height: 60px; align-items: center; gap: var(--p-space-8); text-align: start; padding: var(--p-space-12); border: 1px solid var(--p-color-border-subtle); border-radius: var(--p-radius-control); background: var(--p-color-surface); transition: border-color var(--p-motion-feedback), background var(--p-motion-feedback), transform var(--p-motion-feedback); }
button:hover:enabled { border-color: var(--p-color-border-control); background: var(--p-color-hover); }
button:active:enabled { transform: translateY(1px); }
button[aria-pressed="true"]:enabled { border-color: var(--p-color-primary); box-shadow: inset 0 0 0 1px var(--p-color-primary); }
.p-icon { margin-inline-start: auto; flex: none; visibility: hidden; }
button[aria-pressed="true"]:enabled .p-icon { visibility: visible; }
button:disabled { background: var(--p-color-surface-muted); color: var(--p-color-text-disabled); cursor: not-allowed; }
img { width: 24px; height: 24px; flex: none; object-fit: contain; }
span { display: grid; min-width: 0; overflow-wrap: anywhere; }
strong { font: var(--p-type-body); font-weight: 600; }
small { font: var(--p-type-caption); color: var(--p-color-text-secondary); }
button:focus-visible { outline: 2px solid var(--p-color-focus); outline-offset: 2px; }
@media (max-width: 480px) { button { min-height: 56px; padding: var(--p-space-8); } }
</style>
