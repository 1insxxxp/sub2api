import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'
import AccountModelPricingDialog from '../AccountModelPricingDialog.vue'
import { writeWithAccountPricing } from '@/api/admin/accountModelPricing'
import { apiClient } from '@/api/client'

vi.mock('@/api/client', () => ({ apiClient: { post: vi.fn() } }))
const post = vi.mocked(apiClient.post)
const draft = { platform: 'gemini', group_ids: [1], model_mapping: { model: 'model' } }
const preview = () => ({ targets: [{ channel_id: 2, channel_name: 'Gemini', revision: 'v1', group_ids: [1], group_names: ['main'], unassigned_group_ids: [], models: [{ model: 'model', platform: 'gemini', default_pricing: null, group_override: false }] }], needs_account_group: false, channels: [] })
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
  it('requires missing prices, accepts explicit zero, and converts per-million units', async () => {
    post.mockResolvedValue({ data: preview() })
    const wrapper = setup()
    const write = vi.fn().mockResolvedValue('saved')
    const result = writeWithAccountPricing(draft, write)
    await flushPromises()
    const confirm = wrapper.findAll('button').find(button => button.text().includes('保存定价'))!
    await confirm.trigger('click')
    expect(wrapper.get('[role="alert"]').text()).toContain('填写输入和输出单价')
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
    expect((await result).message).toContain('草稿已保留')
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
    expect(wrapper.get('[role="alert"]').text()).toContain('渠道名称')
    wrapper.unmount()
    await result
  })
})
