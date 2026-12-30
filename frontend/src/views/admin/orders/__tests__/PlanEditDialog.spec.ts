import { beforeEach, describe, expect, it, vi } from 'vitest'
import { defineComponent } from 'vue'
import { flushPromises, mount } from '@vue/test-utils'

import PlanEditDialog from '../PlanEditDialog.vue'
import type { AdminGroup } from '@/types'
import type { SubscriptionPlan } from '@/types/payment'
import { adminPaymentAPI } from '@/api/admin/payment'

vi.mock('vue-i18n', () => ({
  useI18n: () => ({
    t: (key: string, params?: Record<string, unknown>) => {
      if (key === 'payment.admin.subscriptionCnyPayPreview') return `preview ${params?.amount}`
      if (key === 'payment.admin.subscriptionCnyPayPreviewWithFee') return `fee ${params?.feeRate} ${params?.total}`
      return key
    },
  }),
}))

vi.mock('@/stores/app', () => ({
  useAppStore: () => ({
    showError: vi.fn(),
    showSuccess: vi.fn(),
  }),
}))

vi.mock('@/api/admin/payment', () => ({
  adminPaymentAPI: {
    createPlan: vi.fn(),
    updatePlan: vi.fn(),
  },
}))

const DialogStub = defineComponent({
  name: 'PDialog',
  props: {
    open: Boolean,
    title: String,
    width: String,
  },
  template: '<div v-if="open"><slot /><slot name="footer" /></div>',
})

const SelectStub = defineComponent({
  name: 'SelectStub',
  props: {
    modelValue: [String, Number],
    options: {
      type: Array,
      default: () => [],
    },
    placeholder: String,
  },
  emits: ['update:modelValue'],
  setup(_props, { emit }) {
    const onChange = (event: Event) => {
      const value = (event.target as HTMLSelectElement).value
      emit('update:modelValue', value === '' ? null : Number.isFinite(Number(value)) ? Number(value) : value)
    }
    return { onChange }
  },
  template: `
    <select
      :value="modelValue ?? ''"
      @change="onChange"
    >
      <option value="">{{ placeholder }}</option>
      <option
        v-for="option in options"
        :key="option.value"
        :value="option.value"
        :data-platform="option.platform"
      >
        {{ option.label }}
      </option>
    </select>
  `,
})

const groupFixture = (overrides: Partial<AdminGroup>): AdminGroup => ({
  id: 1,
  name: 'OpenAI',
  description: null,
  platform: 'openai',
  rate_multiplier: 1,
  rpm_limit: 0,
  is_exclusive: false,
  status: 'active',
  subscription_type: 'subscription',
  daily_limit_usd: null,
  weekly_limit_usd: null,
  monthly_limit_usd: null,
  allow_image_generation: false,
  image_rate_independent: false,
  image_rate_multiplier: 1,
  image_price_1k: null,
  image_price_2k: null,
  image_price_4k: null,
  image_price_8k: null,
  peak_rate_enabled: false,
  peak_start: '',
  peak_end: '',
  peak_rate_multiplier: 1,
  claude_code_only: false,
  fallback_group_id: null,
  fallback_group_id_on_invalid_request: null,
  allow_messages_dispatch: false,
  require_oauth_only: false,
  require_privacy_set: false,
  created_at: '2026-07-01T00:00:00Z',
  updated_at: '2026-07-01T00:00:00Z',
  model_routing: null,
  model_routing_enabled: false,
  mcp_xml_inject: false,
  sort_order: 0,
  ...overrides,
})

function mountDialog({
  groups = [],
  paymentConfig = null,
  plan = null,
}: {
  groups?: AdminGroup[]
  paymentConfig?: Record<string, unknown> | null
  plan?: SubscriptionPlan | null
} = {}) {
  return mount(PlanEditDialog, {
    props: {
      show: true,
      plan,
      groups,
      paymentConfig,
    },
    global: {
      stubs: {
        PDialog: DialogStub,
        PSelect: SelectStub,
        Icon: true,
        GroupBadge: true,
      },
    },
  })
}

describe('PlanEditDialog', () => {
  beforeEach(() => { vi.clearAllMocks() })
  it('shows CNY channel charge using the configured subscription rate and fee', async () => {
    const wrapper = mountDialog({
      paymentConfig: {
        subscription_usd_to_cny_rate: 7.15,
        recharge_fee_rate: 2.5,
      },
    })

    await wrapper.get('#plan-price').setValue('9.99')

    expect(wrapper.text()).toContain('preview')
    expect(wrapper.text()).toContain('¥71.43')
    expect(wrapper.text()).toContain('fee 2.5')
    expect(wrapper.text()).toContain('¥73.22')
  })

  it('hides the preview when the subscription rate is not configured', async () => {
    const wrapper = mountDialog({
      paymentConfig: {
        subscription_usd_to_cny_rate: 0,
        recharge_fee_rate: 2.5,
      },
    })

    await wrapper.get('#plan-price').setValue('9.99')

    expect(wrapper.text()).not.toContain('preview')
    expect(wrapper.text()).not.toContain('¥71.43')
  })

  it('allows composite subscription groups for payment plans', () => {
    const wrapper = mountDialog({
      groups: [
        groupFixture({
          id: 10,
          name: 'OpenAI + Claude + Gemini + Grok',
          platform: 'composite',
          rate_multiplier: 1.2,
          subscription_type: 'subscription',
        }),
        groupFixture({
          id: 11,
          name: 'Standard OpenAI',
          platform: 'openai',
          subscription_type: 'standard',
        }),
      ],
    })

    const options = wrapper.findAll('option').map(option => option.text())

    expect(options).toContain('OpenAI + Claude + Gemini + Grok — composite (1.2x)')
    expect(options).not.toContain('Standard OpenAI — openai (1x)')
  })

  it('keeps labels attached to fields and uses the shared sale switch', async () => {
    const wrapper = mountDialog()
    for (const field of ['name', 'description', 'price', 'original-price', 'validity', 'sort-order', 'currency', 'features']) {
      expect(wrapper.get(`label[for="plan-${field}"]`).exists()).toBe(true)
      expect(wrapper.get(`#plan-${field}`).element.tagName).toMatch(/INPUT|TEXTAREA/)
    }
    const saleSwitch = wrapper.get('[role="switch"]')
    expect(saleSwitch.attributes('aria-checked')).toBe('true')
    await saleSwitch.trigger('click')
    expect(saleSwitch.attributes('aria-checked')).toBe('false')
    expect(wrapper.get('button[form="plan-form"]').attributes('type')).toBe('submit')
  })

  it('preserves the existing create payload, currency normalization and feature lines', async () => {
    const wrapper = mountDialog({ groups: [groupFixture({ id: 10 })] })
    await wrapper.get('#plan-name').setValue('Monthly plan')
    await wrapper.get('#plan-group').setValue('10')
    await wrapper.get('#plan-description').setValue('Subscription')
    await wrapper.get('#plan-price').setValue('9.99')
    await wrapper.get('#plan-original-price').setValue('19.99')
    await wrapper.get('#plan-validity').setValue('2')
    await wrapper.get('#plan-validity-unit').setValue('months')
    await wrapper.get('#plan-sort-order').setValue('3')
    await wrapper.get('#plan-currency').setValue('cny')
    await wrapper.get('#plan-features').setValue('  First feature  \n\nSecond feature')
    await wrapper.get('[role="switch"]').trigger('click')
    await wrapper.get('form').trigger('submit')
    await flushPromises()
    expect(adminPaymentAPI.createPlan).toHaveBeenCalledWith({
      name: 'Monthly plan', group_id: 10, description: 'Subscription', price: 9.99,
      original_price: 19.99, validity_days: 2, validity_unit: 'months', sort_order: 3,
      currency: 'CNY', for_sale: false, features: 'First feature\nSecond feature',
    })
    expect(wrapper.emitted('saved')).toHaveLength(1)
    expect(wrapper.emitted('close')).toHaveLength(1)
  })

  it('loads an existing plan when the editor is initially open and retains its ID on save', async () => {
    const plan = {
      id: 42, name: 'Existing', description: 'Existing subscription', group_id: 10,
      price: 12, currency: 'USD', validity_days: 30, validity_unit: 'days', for_sale: true,
      features: ['Support'],
    } as SubscriptionPlan
    const wrapper = mountDialog({ plan, groups: [groupFixture({ id: 10 })] })
    expect((wrapper.get('#plan-name').element as HTMLInputElement).value).toBe('Existing')
    await wrapper.get('form').trigger('submit')
    await flushPromises()
    expect(adminPaymentAPI.updatePlan).toHaveBeenCalledWith(42, expect.objectContaining({ name: 'Existing', price: 12, features: 'Support' }))
    expect(adminPaymentAPI.createPlan).not.toHaveBeenCalled()
  })
})
