import { flushPromises, shallowMount, type VueWrapper } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import PricingEntryCard from '../PricingEntryCard.vue'
import type { PricingFormEntry } from '../types'
import channelsAPI from '@/api/admin/channels'
import Select from '@/components/common/Select.vue'

vi.mock('@/api/admin/channels', () => ({
  default: { getModelDefaultPricing: vi.fn() },
}))
vi.mock('vue-i18n', async importOriginal => ({
  ...await importOriginal<typeof import('vue-i18n')>(),
  useI18n: () => ({ t: (key: string) => key }),
}))

function entry(overrides: Partial<PricingFormEntry> = {}): PricingFormEntry {
  return {
    models: [], billing_mode: 'token', input_price: 2, output_price: 8,
    cache_write_price: 3, cache_write_1h_price: 4, cache_write_12h_price: 6, cache_read_price: 0.2,
    image_input_price: 10, image_output_price: 20, per_request_price: 0.1,
    intervals: [], time_pricing: { timezone: 'Asia/Shanghai', weekdays_only: false, periods: [] },
    ...overrides,
  }
}

const interval = {
  min_tokens: 200000, max_tokens: null, tier_label: '', sort_order: 0,
  input_price: null, output_price: 10, cache_write_price: null,
  cache_read_price: null, input_multiplier: 2, output_multiplier: 3,
  cache_write_multiplier: 2, cache_read_multiplier: 0.5, per_request_price: null,
}

async function selectPreview(wrapper: VueWrapper, control: string, value: string) {
  wrapper.getComponent(`[data-testid="preview-${control}"]`).vm.$emit('update:modelValue', value)
  await flushPromises()
}

describe('PricingEntryCard model price multiplier', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    vi.mocked(channelsAPI.getModelDefaultPricing).mockResolvedValue({ found: false })
  })

  it.each(['token', 'per_request', 'image', 'video'] as const)('defaults to 1 and edits in %s mode', async billing_mode => {
    const original = entry({ billing_mode })
    const wrapper = shallowMount(PricingEntryCard, { props: { entry: original } })
    const input = wrapper.get<HTMLInputElement>('[data-testid="price-multiplier"]')
    expect(input.element.value).toBe('1')
    await input.setValue('0.75')
    const updated = wrapper.emitted('update')!.at(-1)![0] as PricingFormEntry
    expect(updated).toMatchObject({ ...original, price_multiplier: '0.75' })
    await wrapper.setProps({ entry: updated })
    await input.setValue('')
    expect(wrapper.emitted('update')!.at(-1)![0]).toMatchObject({ price_multiplier: null })
    expect(original).not.toHaveProperty('price_multiplier')
    wrapper.unmount()
  })

  it.each([0, -1, Infinity, NaN, 'Infinity', 'bad'])('marks invalid multiplier %s', value => {
    const wrapper = shallowMount(PricingEntryCard, { props: { entry: entry({ price_multiplier: value }) } })
    expect(wrapper.get('[data-testid="price-multiplier"]').attributes('aria-invalid')).toBe('true')
    expect(wrapper.get('[role="alert"]').text()).toContain('priceMultiplierPositive')
    expect(wrapper.find('[data-testid="effective-prices"]').exists()).toBe(false)
    wrapper.unmount()
  })

  it('previews token, cache and image units live without changing base prices', async () => {
    const original = entry({ price_multiplier: 1.5 })
    const wrapper = shallowMount(PricingEntryCard, { props: { entry: original, platform: 'openai' } })
    const preview = () => wrapper.get('[data-testid="effective-prices"]')
    expect(preview().get('[data-price="input_price"]').text()).toBe('$3')
    expect(preview().get('[data-price="cache_write_12h_price"]').text()).toBe('$9')
    expect(preview().get('[data-price="cache_read_price"]').text()).toBe('$0.3')
    expect(preview().get('[data-price="image_input_price"]').text()).toBe('$15')
    expect(preview().get('[data-price="image_output_price"]').text()).toBe('$30')
    await wrapper.setProps({ entry: { ...original, price_multiplier: '0.5', input_price: '6' } })
    expect(preview().get('[data-price="input_price"]').text()).toBe('$3')
    expect(preview().get('[data-price="output_price"]').text()).toBe('$4')
    expect(original.input_price).toBe(2)
    wrapper.unmount()
  })

  it('resolves interval absolute prices and component multipliers before the model multiplier', () => {
    const wrapper = shallowMount(PricingEntryCard, {
      props: { entry: entry({ price_multiplier: 0.5, intervals: [interval] }), enableTierMultipliers: true },
    })
    const row = wrapper.get('[data-preview-interval="0"]')
    expect(row.get('[data-price="input_price"]').text()).toBe('$2')
    expect(row.get('[data-price="output_price"]').text()).toBe('$5')
    expect(row.get('[data-price="cache_write_price"]').text()).toBe('$3')
    expect(row.get('[data-price="cache_write_1h_price"]').text()).toBe('$4')
    expect(row.get('[data-price="cache_read_price"]').text()).toBe('$0.05')
    expect(row.get('[data-price="image_output_price"]').text()).toBe('$10')
    wrapper.unmount()
  })

  it('falls back to resolved text prices for image tokens, including interval overrides', async () => {
    vi.mocked(channelsAPI.getModelDefaultPricing).mockResolvedValue({
      found: true, image_input_price: 0, image_output_price: 0,
    })
    const original = entry({
      models: ['model-a'], price_multiplier: 1.5,
      image_input_price: null, image_output_price: null, intervals: [interval],
    })
    const wrapper = shallowMount(PricingEntryCard, { props: { entry: original, requiredModels: ['model-a'] } })
    await flushPromises()
    const rows = wrapper.findAll('[data-preview-model]')
    expect(rows[0].get('[data-price="image_input_price"]').text()).toBe('$3')
    expect(rows[0].get('[data-price="image_output_price"]').text()).toBe('$12')
    expect(rows[1].get('[data-price="image_input_price"]').text()).toBe('$6')
    expect(rows[1].get('[data-price="image_output_price"]').text()).toBe('$15')
    await wrapper.setProps({ entry: { ...original, image_input_price: 0, image_output_price: 0 } })
    expect(rows[0].get('[data-price="image_input_price"]').text()).toBe('$3')
    expect(rows[0].get('[data-price="image_output_price"]').text()).toBe('$0')
    wrapper.unmount()
  })

  it.each([
    ['anthropic', 'cache_write_1h_price', '$6'],
    ['openai', 'cache_write_12h_price', '$13.5'],
  ])('inherits flat cache-write overrides for %s before catalog duration prices', async (platform, field, catalogPrice) => {
    vi.mocked(channelsAPI.getModelDefaultPricing).mockResolvedValue({
      found: true, cache_write_price: 3e-6, cache_write_1h_price: 4e-6, cache_write_12h_price: 9e-6,
    })
    const original = entry({
      models: ['model-a'], price_multiplier: 1.5,
      cache_write_price: 6, cache_write_1h_price: null, cache_write_12h_price: null,
      intervals: [{ ...interval, cache_write_price: 5 }],
    })
    const wrapper = shallowMount(PricingEntryCard, { props: { entry: original, platform, requiredModels: ['model-a'] } })
    await flushPromises()
    const rows = wrapper.findAll('[data-preview-model]')
    expect(rows[0].get(`[data-price="${field}"]`).text()).toBe('$9')
    expect(rows[1].get(`[data-price="${field}"]`).text()).toBe('$7.5')
    await wrapper.setProps({ entry: { ...original, cache_write_price: null } })
    expect(rows[0].get(`[data-price="${field}"]`).text()).toBe(catalogPrice)
    wrapper.unmount()
  })

  it('uses configured reasoning multipliers when catalog defaults are available', async () => {
    vi.mocked(channelsAPI.getModelDefaultPricing).mockResolvedValue({
      found: true, reasoning_effort_multipliers: { high: 3 },
    })
    const original = entry({ models: ['model-a'], price_multiplier: 1.5, reasoning_effort_multipliers: { high: 2 } })
    const wrapper = shallowMount(PricingEntryCard, { props: { entry: original, requiredModels: ['model-a'] } })
    await flushPromises()
    await selectPreview(wrapper, 'effort', 'high')
    expect(wrapper.get('[data-price="input_price"]').text()).toBe('$6')
    await wrapper.setProps({ entry: { ...original, reasoning_effort_multipliers: null } })
    expect(wrapper.find('[data-testid="preview-effort"]').exists()).toBe(false)
    expect(wrapper.get('[data-price="input_price"]').text()).toBe('$3')
    wrapper.unmount()
  })

  it.each(['per_request', 'image', 'video'] as const)('previews defaults and tiers for %s', billing_mode => {
    const wrapper = shallowMount(PricingEntryCard, {
      props: { entry: entry({ billing_mode, price_multiplier: 2.5, intervals: [{ ...interval, tier_label: 'HD', per_request_price: 0.2 }] }) },
    })
    const rows = wrapper.findAll('[data-price="per_request_price"]')
    expect(rows.map(row => row.text())).toEqual(['$0.25', '$0.5'])
    wrapper.unmount()
  })

  it('previews per-model official defaults for empty prices without modifying the form', async () => {
    vi.mocked(channelsAPI.getModelDefaultPricing).mockImplementation(async model => ({
      found: true, input_price: model === 'model-a' ? 2e-6 : 4e-6, output_price: 8e-6,
    }))
    const original = entry({ models: ['model-a', 'model-b'], price_multiplier: 1.5, input_price: null, output_price: '' })
    const wrapper = shallowMount(PricingEntryCard, { props: { entry: original, requiredModels: ['model-a'] } })
    await flushPromises()
    const rows = wrapper.findAll('[data-preview-model]')
    expect(rows.map(row => row.get('[data-price="input_price"]').text())).toEqual(['$3', '$6'])
    expect(wrapper.emitted('update')).toBeUndefined()
    expect(original.input_price).toBeNull()
    wrapper.unmount()
  })

  it('stacks selected tier, reasoning and time multipliers with the model price', async () => {
    const wrapper = shallowMount(PricingEntryCard, {
      props: {
        entry: entry({
          price_multiplier: 1.5, fast_multiplier: 2, flex_multiplier: 0.5, ultrafast_multiplier: 4,
          reasoning_effort_multipliers: { high: 3 },
          time_pricing: { timezone: 'UTC', weekdays_only: false, periods: [{ start_time: '09:00:00', end_time: '12:00:00', multiplier: 0.5 }] },
        }), platform: 'openai', enableTierMultipliers: true, enableTimePricing: true,
      },
    })
    for (const control of ['tier', 'effort', 'time']) {
      expect(wrapper.findAllComponents(Select).some(select => select.attributes('data-testid') === `preview-${control}`)).toBe(true)
    }
    expect(wrapper.findAll('select')).toHaveLength(0)
    expect(wrapper.getComponent('[data-testid="preview-tier"]').props('options')).toEqual([
      { value: '', label: 'admin.channels.form.previewDefault' },
      { value: 'fast', label: 'Fast' },
      { value: 'flex', label: 'Flex' },
      { value: 'ultrafast', label: 'Ultra Fast' },
    ])
    await selectPreview(wrapper, 'tier', 'fast')
    await selectPreview(wrapper, 'effort', 'high')
    await selectPreview(wrapper, 'time', '0')
    expect(wrapper.get('[data-testid="effective-prices"] [data-price="input_price"]').text()).toBe('$9')
    await selectPreview(wrapper, 'tier', 'flex')
    expect(wrapper.get('[data-testid="effective-prices"] [data-price="input_price"]').text()).toBe('$2.25')
    await selectPreview(wrapper, 'tier', 'ultrafast')
    expect(wrapper.get('[data-testid="effective-prices"] [data-price="input_price"]').text()).toBe('$18')
    wrapper.unmount()
  })

  it('preserves catalog priority ratios per field and interval while keeping independent image prices', async () => {
    vi.mocked(channelsAPI.getModelDefaultPricing).mockResolvedValue({
      found: true, input_price: 2e-6, input_price_priority: 6e-6,
      output_price: 8e-6, output_price_priority: 16e-6,
      cache_write_price: 3e-6, cache_write_base_price: 4e-6, cache_write_price_priority: 10e-6,
      cache_read_price: 0.2e-6, cache_read_price_priority: 0.3e-6,
    })
    const original = entry({
      models: ['model-a'], price_multiplier: 1.5, input_price: 6, output_price: 20,
      cache_read_price: 1, cache_write_12h_price: 10,
      intervals: [{ ...interval, input_price: 10, output_price: null, output_multiplier: 2 }],
    })
    const wrapper = shallowMount(PricingEntryCard, {
      props: { entry: original, platform: 'openai', requiredModels: ['model-a'], enableTierMultipliers: true },
    })
    await flushPromises()
    await selectPreview(wrapper, 'tier', 'fast')
    const rows = wrapper.findAll('[data-preview-model]')
    expect(rows[0].get('[data-price="input_price"]').text()).toBe('$27')
    expect(rows[0].get('[data-price="output_price"]').text()).toBe('$60')
    expect(rows[0].get('[data-price="cache_write_price"]').text()).toBe('$11.25')
    expect(rows[0].get('[data-price="cache_write_12h_price"]').text()).toBe('$37.5')
    expect(rows[0].get('[data-price="cache_read_price"]').text()).toBe('$2.25')
    expect(rows[0].get('[data-price="image_input_price"]').text()).toBe('$15')
    expect(rows[0].get('[data-price="image_output_price"]').text()).toBe('$30')
    expect(rows[1].get('[data-price="input_price"]').text()).toBe('$45')
    expect(rows[1].get('[data-price="output_price"]').text()).toBe('$120')
    expect(rows[1].get('[data-price="cache_write_12h_price"]').text()).toBe('$75')
    await wrapper.setProps({ entry: { ...original, fast_multiplier: 2 } })
    expect(rows[0].get('[data-price="input_price"]').text()).toBe('$18')
    expect(rows[0].get('[data-price="image_output_price"]').text()).toBe('$60')
    wrapper.unmount()
  })

  it('uses priority text fallbacks for images and leaves explicit image output zero free', async () => {
    vi.mocked(channelsAPI.getModelDefaultPricing).mockResolvedValue({
      found: true, input_price: 2e-6, input_price_priority: 6e-6,
      output_price: 8e-6, image_input_price: 0, image_output_price: 0,
    })
    const original = entry({
      models: ['model-a'], price_multiplier: 1.5,
      image_input_price: 0, image_output_price: null, intervals: [interval],
    })
    const wrapper = shallowMount(PricingEntryCard, {
      props: { entry: original, requiredModels: ['model-a'], enableTierMultipliers: true },
    })
    await flushPromises()
    await selectPreview(wrapper, 'tier', 'fast')
    const rows = wrapper.findAll('[data-preview-model]')
    expect(rows[0].get('[data-price="image_input_price"]').text()).toBe('$9')
    expect(rows[0].get('[data-price="image_output_price"]').text()).toBe('$12')
    expect(rows[1].get('[data-price="image_input_price"]').text()).toBe('$18')
    expect(rows[1].get('[data-price="image_output_price"]').text()).toBe('$15')
    await wrapper.setProps({ entry: { ...original, image_output_price: 0 } })
    expect(rows[0].get('[data-price="image_output_price"]').text()).toBe('$0')
    expect(rows[1].get('[data-price="image_output_price"]').text()).toBe('$0')
    wrapper.unmount()
  })

  it('falls back from an absent 12h price to interval cache writes and preserves explicit zero', async () => {
    const original = entry({
      price_multiplier: 1.5, cache_write_12h_price: null,
      intervals: [{ ...interval, cache_write_12h_price: null }],
    })
    const wrapper = shallowMount(PricingEntryCard, { props: { entry: original, platform: 'openai' } })
    const rows = wrapper.findAll('[data-price="cache_write_12h_price"]')
    expect(rows.map(row => row.text())).toEqual(['$4.5', '$9'])
    await wrapper.setProps({ entry: { ...original, cache_write_12h_price: 0 } })
    expect(rows.map(row => row.text())).toEqual(['$0', '$0'])
    await wrapper.setProps({ entry: { ...original, intervals: [{ ...interval, cache_write_price: 0 }] } })
    expect(rows.map(row => row.text())).toEqual(['$4.5', '$0'])
    wrapper.unmount()
  })

  it('keeps catalog Anthropic cache TTL prices independent of priority generic writes', async () => {
    vi.mocked(channelsAPI.getModelDefaultPricing).mockResolvedValue({
      found: true, input_price: 2e-6, input_price_priority: 6e-6,
      cache_write_base_price: 3e-6, cache_write_price_priority: 6e-6,
      cache_write_price: 4e-6, cache_write_5m_price: 4e-6, cache_write_1h_price: 8e-6,
      supports_cache_breakdown: true,
    })
    const wrapper = shallowMount(PricingEntryCard, {
      props: {
        entry: entry({ models: ['model-a'], price_multiplier: 1.5, cache_write_price: null, cache_write_1h_price: null }),
        platform: 'anthropic', requiredModels: ['model-a'], enableTierMultipliers: true,
      },
    })
    await flushPromises()
    await selectPreview(wrapper, 'tier', 'fast')
    expect(wrapper.get('[data-price="cache_write_price"]').text()).toBe('$6')
    expect(wrapper.get('[data-price="cache_write_1h_price"]').text()).toBe('$12')
    wrapper.unmount()
  })

  it('preserves the current multiplier during asynchronous model auto-fill', async () => {
    let resolve!: (value: { found: boolean; input_price: number }) => void
    vi.mocked(channelsAPI.getModelDefaultPricing).mockReturnValue(new Promise(result => { resolve = result }))
    const original = entry({ input_price: null, output_price: null, cache_write_price: null, cache_write_1h_price: null, cache_write_12h_price: null, cache_read_price: null, price_multiplier: 2 })
    const wrapper = shallowMount(PricingEntryCard, { props: { entry: original } })
    wrapper.findComponent({ name: 'ModelTagInput' }).vm.$emit('update:models', ['model-a'])
    await wrapper.setProps({ entry: { ...original, models: ['model-a'], price_multiplier: '0.7' } })
    resolve({ found: true, input_price: 2e-6 })
    await flushPromises()
    expect(wrapper.emitted('update')!.at(-1)![0]).toMatchObject({ models: ['model-a'], price_multiplier: '0.7', input_price: 2 })
    wrapper.unmount()
  })
})
