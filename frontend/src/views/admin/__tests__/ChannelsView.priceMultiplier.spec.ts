import { defineComponent } from 'vue'
import { flushPromises, mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import ChannelsView from '../ChannelsView.vue'
import PricingEntryCard from '@/components/admin/channel/PricingEntryCard.vue'

const { list, create, update, getGroups, showError, syncPricingModels, syncGroupAvailablePricingModels } = vi.hoisted(() => ({
  list: vi.fn(), create: vi.fn(), update: vi.fn(), getGroups: vi.fn(), showError: vi.fn(),
  syncPricingModels: vi.fn(), syncGroupAvailablePricingModels: vi.fn(),
}))
vi.mock('@/api/admin', () => ({
  adminAPI: {
    channels: { list, create, update, syncPricingModels, syncGroupAvailablePricingModels }, groups: { getAll: getGroups },
    settings: { getWebSearchEmulationConfig: vi.fn().mockResolvedValue({ enabled: false }) },
  },
}))
vi.mock('@/stores/app', () => ({ useAppStore: () => ({ showError, showSuccess: vi.fn() }) }))
vi.mock('vue-i18n', async () => ({
  ...await vi.importActual<typeof import('vue-i18n')>('vue-i18n'),
  useI18n: () => ({ t: (key: string) => key }),
}))

function mountView() {
  return mount(ChannelsView, {
    global: { stubs: {
      AppLayout: defineComponent({ template: '<main><slot /></main>' }),
      TablePageLayout: defineComponent({ template: '<section><slot name="filters" /><slot name="table" /></section>' }),
      DataTable: defineComponent({ props: ['data'], template: '<div><slot v-for="row in data" name="cell-actions" :row="row" /></div>' }),
      BaseDialog: defineComponent({ props: ['show'], template: '<section v-if="show"><slot /><slot name="footer" /></section>' }),
      PricingEntryCard: true, Pagination: true, ConfirmDialog: true, EmptyState: true,
      Select: true, Icon: true, PlatformIcon: true, Toggle: true,
    } },
  })
}

const pricing = { platform: 'openai', models: ['example-model'], billing_mode: 'token', input_price: 2e-6, output_price: 8e-6 }
function channel(multiplier?: number) {
  return {
    id: 11, name: 'Model pricing', status: 'active', group_ids: [22], model_mapping: {}, features_config: {},
    model_pricing: [{ ...pricing, price_multiplier: multiplier }], apply_pricing_to_account_stats: true,
    account_stats_pricing_rules: [{ name: 'Cost', group_ids: [22], account_ids: [], pricing: [{ ...pricing, price_multiplier: multiplier }] }],
  }
}

async function edit() {
  const wrapper = mountView()
  await flushPromises()
  await wrapper.findAll('button').find(button => button.text() === 'common.edit')!.trigger('click')
  await flushPromises()
  return wrapper
}

async function openCreate() {
  list.mockResolvedValue({ items: [], total: 0 })
  const wrapper = mountView()
  await flushPromises()
  await wrapper.findAll('button').find(button => button.text() === 'admin.channels.createChannel')!.trigger('click')
  await flushPromises()
  await wrapper.get('input[placeholder="admin.channels.form.namePlaceholder"]').setValue('New channel')
  const platform = wrapper.findAll('label').find(label => label.text() === 'admin.groups.platforms.openai')!
  await platform.get('input[type="checkbox"]').setValue(true)
  await wrapper.findAll('button.channel-tab').find(button => button.text() === 'admin.groups.platforms.openai')!.trigger('click')
  await wrapper.findAll('label').find(label => label.text().includes('OpenAI group'))!.get('input[type="checkbox"]').setValue(true)
  return wrapper
}

function buttonNamed(wrapper: ReturnType<typeof mountView>, name: string) {
  return wrapper.findAll('button').filter(button => button.isVisible() && button.text() === name).at(-1)!
}

describe('channel and account statistics model price multiplier', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    localStorage.clear()
    list.mockResolvedValue({ items: [channel(1.5)], total: 1 })
    getGroups.mockResolvedValue([{ id: 22, name: 'OpenAI group', platform: 'openai' }])
    update.mockResolvedValue({})
    create.mockResolvedValue({})
  })

  it('creates independent model multipliers for channel and account statistics pricing', async () => {
    const wrapper = await openCreate()
    await buttonNamed(wrapper, '+ common.add').trigger('click')
    await buttonNamed(wrapper, '+ admin.channels.form.addRule').trigger('click')
    await buttonNamed(wrapper, '+ common.add').trigger('click')
    const cards = wrapper.findAllComponents(PricingEntryCard)
    expect(cards).toHaveLength(2)
    for (const [index, card] of cards.entries()) {
      expect(card.props('entry').price_multiplier).toBe(1)
      card.vm.$emit('update', { ...card.props('entry'), models: ['example-model'], price_multiplier: index === 0 ? '0.75' : '2.25' })
    }
    await wrapper.get('#channel-form').trigger('submit')
    await flushPromises()
    expect(showError).not.toHaveBeenCalled()
    expect(create).toHaveBeenCalledWith(expect.objectContaining({
      model_pricing: [expect.objectContaining({ price_multiplier: 0.75 })],
      account_stats_pricing_rules: [expect.objectContaining({ pricing: [expect.objectContaining({ price_multiplier: 2.25 })] })],
    }))
    wrapper.unmount()
  })

  it('preserves existing and imported model multipliers through catalog and group sync', async () => {
    syncPricingModels.mockResolvedValue({ models: ['example-model', 'catalog-model'] })
    syncGroupAvailablePricingModels.mockResolvedValue({ pricing: [{ ...pricing, models: ['group-model'], price_multiplier: 0.6 }] })
    const wrapper = await edit()
    await wrapper.findAll('button.channel-tab').find(button => button.text() === 'admin.groups.platforms.openai')!.trigger('click')
    await buttonNamed(wrapper, 'admin.channels.form.syncLatestModels').trigger('click')
    await flushPromises()
    await buttonNamed(wrapper, 'admin.channels.form.syncGroupAvailableModels').trigger('click')
    await flushPromises()
    const channelCards = wrapper.findAllComponents(PricingEntryCard).filter(card => card.props('enableTierMultipliers'))
    expect(channelCards.map(card => card.props('entry').price_multiplier)).toEqual([1.5, 1, 0.6])
    await wrapper.get('#channel-form').trigger('submit')
    await flushPromises()
    expect(showError).not.toHaveBeenCalled()
    expect(update.mock.lastCall![1].model_pricing.map((entry: { price_multiplier: number }) => entry.price_multiplier)).toEqual([1.5, 1, 0.6])
    wrapper.unmount()
  })

  it.each([1.5, undefined])('loads and saves multiplier %s independently for both pricing paths', async multiplier => {
    list.mockResolvedValue({ items: [channel(multiplier)], total: 1 })
    const wrapper = await edit()
    const cards = wrapper.findAllComponents(PricingEntryCard)
    expect(cards).toHaveLength(2)
    for (const card of cards) expect(card.props('entry').price_multiplier).toBe(multiplier ?? 1)
    cards[0].vm.$emit('update', { ...cards[0].props('entry'), price_multiplier: '0.75' })
    cards[1].vm.$emit('update', { ...cards[1].props('entry'), price_multiplier: '2.25' })
    await wrapper.get('#channel-form').trigger('submit')
    await flushPromises()
    expect(showError).not.toHaveBeenCalled()
    expect(update).toHaveBeenCalledWith(11, expect.objectContaining({
      model_pricing: [expect.objectContaining({ price_multiplier: 0.75, input_price: 2e-6 })],
      account_stats_pricing_rules: [expect.objectContaining({ pricing: [expect.objectContaining({ price_multiplier: 2.25, input_price: 2e-6 })] })],
    }))
    wrapper.unmount()
  })

  it('clears the multiplier back to 1 in both save payloads', async () => {
    const wrapper = await edit()
    for (const card of wrapper.findAllComponents(PricingEntryCard)) {
      card.vm.$emit('update', { ...card.props('entry'), price_multiplier: null })
    }
    await wrapper.get('#channel-form').trigger('submit')
    await flushPromises()
    expect(update.mock.lastCall![1]).toMatchObject({
      model_pricing: [{ price_multiplier: 1 }],
      account_stats_pricing_rules: [{ pricing: [{ price_multiplier: 1 }] }],
    })
    wrapper.unmount()
  })

  it.each([0, -1, Infinity, NaN, 'Infinity', 'bad'])('rejects invalid channel multiplier %s', async price_multiplier => {
    const wrapper = await edit()
    const card = wrapper.findAllComponents(PricingEntryCard)[0]
    card.vm.$emit('update', { ...card.props('entry'), price_multiplier })
    await wrapper.get('#channel-form').trigger('submit')
    await flushPromises()
    expect(showError).toHaveBeenCalledWith(expect.stringContaining('priceMultiplierPositive'))
    expect(update).not.toHaveBeenCalled()
    wrapper.unmount()
  })

  it.each([0, -1, Infinity, NaN, 'bad'])('rejects invalid account statistics multiplier %s', async price_multiplier => {
    const wrapper = await edit()
    const card = wrapper.findAllComponents(PricingEntryCard)[1]
    card.vm.$emit('update', { ...card.props('entry'), price_multiplier })
    await wrapper.get('#channel-form').trigger('submit')
    await flushPromises()
    expect(showError).toHaveBeenCalledWith(expect.stringContaining('priceMultiplierPositive'))
    expect(update).not.toHaveBeenCalled()
    wrapper.unmount()
  })
})
