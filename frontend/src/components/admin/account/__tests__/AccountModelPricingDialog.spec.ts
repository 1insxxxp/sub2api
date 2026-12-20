import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'
import AccountModelPricingDialog from '../AccountModelPricingDialog.vue'
import { writeWithAccountPricing } from '@/api/admin/accountModelPricing'
import { apiClient } from '@/api/client'
import type { AccountPricingPreview } from '@/api/admin/accountModelPricing'

vi.mock('@/api/client', () => ({ apiClient: { post: vi.fn() } }))
const post = vi.mocked(apiClient.post)
const draft = { platform: 'gemini', group_ids: [1], model_mapping: { model: 'model' } }
const preview = (): AccountPricingPreview => ({ targets: [{ channel_id: 2, channel_name: 'Gemini', revision: 'v1', group_ids: [1], group_names: ['main'], unassigned_group_ids: [], models: [{ model: 'model', platform: 'gemini', default_pricing: null, group_override: false }] }], needs_account_group: false, channels: [] })

function pricedPreview(hasChannelPrice = true): AccountPricingPreview {
  const data = preview()
  data.targets[0]!.models[0] = {
    model: 'aaa/gpt-5.6-sol', platform: 'openai', group_override: false,
    has_channel_price: hasChannelPrice,
    default_pricing: {
      platform: 'openai', models: ['gpt-5.6-sol'], billing_mode: 'token', input_price: 0.000005, output_price: 0.000030,
      cache_write_price: null, cache_read_price: null, image_input_price: null, image_output_price: null,
      per_request_price: null, intervals: [], time_pricing: null,
    },
  }
  return data
}
const wrappers: ReturnType<typeof mount>[] = []
function setup() {
  const wrapper = mount(AccountModelPricingDialog, { global: { stubs: {
    BaseDialog: { props: ['show'], template: '<div v-if="show"><slot/><slot name="footer"/></div>' },
    PricingEntryCard: { name: 'PricingEntryCard', props: ['entry'], emits: ['update'], template: '<div class="pricing-card">{{ entry.models[0] }}</div>' },
    Select: true,
  } } })
  wrappers.push(wrapper)
  return wrapper
}
afterEach(() => { for (const wrapper of wrappers.splice(0)) wrapper.unmount(); vi.clearAllMocks() })

describe('account pricing dialog', () => {
  it('shows inherited channel prices and saves without rewriting them when accepted', async () => {
    post.mockResolvedValue({ data: pricedPreview() })
    const wrapper = setup()
    const write = vi.fn().mockResolvedValue('saved')
    const result = writeWithAccountPricing(draft, write).catch(error => error)
    await flushPromises()
    expect(wrapper.text()).toContain('已匹配渠道价格')
    expect(wrapper.text()).toContain('gpt-5.6-sol')
    expect(wrapper.text()).toContain('$5')
    expect(wrapper.text()).toContain('$30')
    expect(wrapper.findComponent({ name: 'PricingEntryCard' }).exists()).toBe(false)
    await wrapper.findAll('button').find(button => button.text().includes('保存定价'))!.trigger('click')
    await expect(result).resolves.toBe('saved')
    expect(write.mock.calls[0]![0]).toEqual([{ channel_id: 2, new_channel_name: undefined, revision: 'v1', group_ids: [1], pricing: [] }])
  })

  it('lets the administrator enter an independent price for an inherited model', async () => {
    post.mockResolvedValue({ data: pricedPreview() })
    const wrapper = setup()
    const write = vi.fn().mockResolvedValue('saved')
    const result = writeWithAccountPricing(draft, write).catch(error => error)
    await flushPromises()
    await wrapper.get('input[value="custom"]').setValue(true)
    const card = wrapper.findComponent({ name: 'PricingEntryCard' })
    card.vm.$emit('update', { ...card.props('entry'), input_price: 7, output_price: 40 })
    await flushPromises()
    await wrapper.findAll('button').find(button => button.text().includes('保存定价'))!.trigger('click')
    await expect(result).resolves.toBe('saved')
    const price = write.mock.calls[0]![0][0].pricing[0]
    expect(price.models).toEqual(['aaa/gpt-5.6-sol'])
    expect(price.input_price).toBe(0.000007)
    expect(price.output_price).toBe(0.000040)
  })

  it('writes the displayed system default when no channel price exists', async () => {
    post.mockResolvedValue({ data: pricedPreview(false) })
    const wrapper = setup()
    const write = vi.fn().mockResolvedValue('saved')
    const result = writeWithAccountPricing(draft, write).catch(error => error)
    await flushPromises()
    expect(wrapper.text()).toContain('尚未配置渠道价格')
    expect(wrapper.text()).toContain('$5')
    await wrapper.findAll('button').find(button => button.text().includes('保存定价'))!.trigger('click')
    await expect(result).resolves.toBe('saved')
    expect(write.mock.calls[0]![0][0].pricing[0].input_price).toBe(0.000005)
  })

  it('requires missing prices, accepts explicit zero, and converts per-million units', async () => {
    post.mockResolvedValue({ data: preview() })
    const wrapper = setup()
    const write = vi.fn().mockResolvedValue('saved')
    const result = writeWithAccountPricing(draft, write)
    await flushPromises()
    const confirm = wrapper.findAll('button').find(button => button.text().includes('保存定价'))!
    await confirm.trigger('click')
    expect(wrapper.get('[role="status"]').text()).toContain('填写输入和输出单价')
    expect(write).not.toHaveBeenCalled()
    const card = wrapper.findComponent({ name: 'PricingEntryCard' })
    card.vm.$emit('update', { ...card.props('entry'), input_price: 0, output_price: 2 })
    await flushPromises()
    await confirm.trigger('click')
    await expect(result).resolves.toBe('saved')
    const changes = write.mock.calls[0]![0]
    expect(changes[0].pricing[0].input_price).toBe(0)
    expect(changes[0].pricing[0].output_price).toBe(0.000002)
  })

  it('rejects cancellation without submitting account changes', async () => {
    post.mockResolvedValue({ data: preview() })
    const wrapper = setup()
    const write = vi.fn()
    const result = writeWithAccountPricing(draft, write).catch(error => error)
    await flushPromises()
    await wrapper.findAll('button').find(button => button.text() === '取消')!.trigger('click')
    expect(await result).toMatchObject({ message: expect.stringContaining('草稿已保留') })
    expect(write).not.toHaveBeenCalled()
  })

  it('requires an explicit name when a group has no pricing channel', async () => {
    const data = preview()
    data.targets[0]!.channel_id = 0
    data.targets[0]!.unassigned_group_ids = [1]
    post.mockResolvedValue({ data })
    const wrapper = setup()
    const result = writeWithAccountPricing(draft, vi.fn()).catch(error => error)
    await flushPromises()
    await wrapper.findAll('button').find(button => button.text().includes('保存定价'))!.trigger('click')
    expect(wrapper.get('[role="status"]').text()).toContain('渠道名称')
    wrapper.unmount()
    await result
  })
  it('keeps the channel name and custom price visible after a pricing rejection', async () => {
    const data = pricedPreview(false)
    data.targets[0]!.channel_id = 0
    data.targets[0]!.channel_name = ''
    data.targets[0]!.unassigned_group_ids = [1]
    post.mockResolvedValue({ data })
    const wrapper = setup()
    const write = vi.fn().mockRejectedValueOnce({ reason: 'ACCOUNT_MODEL_PRICING_REQUIRED' }).mockResolvedValueOnce('saved')
    const result = writeWithAccountPricing(draft, write).catch(error => error)
    await flushPromises()
    await wrapper.get('input[placeholder="请输入渠道名称"]').setValue('渠道 A')
    await wrapper.get('input[value="custom"]').setValue(true)
    const card = wrapper.findComponent({ name: 'PricingEntryCard' })
    card.vm.$emit('update', { ...card.props('entry'), input_price: 7, output_price: 40 })
    await flushPromises()
    await wrapper.findAll('button').find(button => button.text().includes('保存定价'))!.trigger('click')
    await flushPromises()
    expect(wrapper.get('[role="status"]').text()).toContain('保存失败')
    expect((wrapper.get('input[placeholder="请输入渠道名称"]').element as HTMLInputElement).value).toBe('渠道 A')
    expect(wrapper.findComponent({ name: 'PricingEntryCard' }).props('entry')).toMatchObject({ input_price: 7, output_price: 40 })
    await wrapper.findAll('button').find(button => button.text().includes('保存定价'))!.trigger('click')
    await expect(result).resolves.toBe('saved')
    expect(write.mock.calls[1]![0][0]).toMatchObject({ new_channel_name: '渠道 A', pricing: [{ input_price: 0.000007, output_price: 0.00004 }] })
  })

  it('does not reuse entered prices when the channel revision changes', async () => {
    const initial = pricedPreview(false)
    const changed = pricedPreview(false)
    changed.targets[0]!.revision = 'v2'
    post.mockResolvedValueOnce({ data: initial }).mockResolvedValueOnce({ data: changed })
    const wrapper = setup()
    const write = vi.fn().mockRejectedValueOnce({ reason: 'ACCOUNT_PRICING_CHANGED' })
    const result = writeWithAccountPricing(draft, write).catch(error => error)
    await flushPromises()
    await wrapper.get('input[value="custom"]').setValue(true)
    const card = wrapper.findComponent({ name: 'PricingEntryCard' })
    card.vm.$emit('update', { ...card.props('entry'), input_price: 7, output_price: 40 })
    await flushPromises()
    await wrapper.findAll('button').find(button => button.text().includes('保存定价'))!.trigger('click')
    await flushPromises()
    expect(wrapper.get('[role="status"]').text()).toContain('定价配置已发生变化')
    expect(wrapper.findComponent({ name: 'PricingEntryCard' }).exists()).toBe(false)
    await wrapper.findAll('button').find(button => button.text() === '取消')!.trigger('click')
    await result
  })

})
