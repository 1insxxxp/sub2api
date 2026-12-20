import { beforeEach, describe, expect, it, vi } from 'vitest'
import { apiClient } from '@/api/client'
import { accountPricingDraft, registerAccountPricingPrompt, writeWithAccountPricing } from '../accountModelPricing'

vi.mock('@/api/client', () => ({ apiClient: { post: vi.fn() } }))
const post = vi.mocked(apiClient.post)
const draft = { platform: 'gemini', group_ids: [1], model_mapping: { m: 'real' } }

describe('account model pricing save flow', () => {
  beforeEach(() => vi.clearAllMocks())

  it('leaves unrelated saves on the existing path', async () => {
    const cleanup = registerAccountPricingPrompt(vi.fn())
    const write = vi.fn().mockResolvedValue('saved')
    await expect(writeWithAccountPricing({}, write)).resolves.toBe('saved')
    expect(post).not.toHaveBeenCalled()
    cleanup()
  })

  it('saves every destination together with account changes', async () => {
    const changes = [{ channel_id: 2, revision: 'v1', group_ids: [1], pricing: [] }]
    post.mockResolvedValue({ data: { targets: [{ channel_id: 2 }], needs_account_group: false } })
    const prompt = vi.fn().mockResolvedValue(changes)
    const cleanup = registerAccountPricingPrompt(prompt)
    const write = vi.fn().mockResolvedValue('saved')
    await expect(writeWithAccountPricing(draft, write)).resolves.toBe('saved')
    expect(write).toHaveBeenCalledWith(changes)
    expect(draft).not.toHaveProperty('pricing_changes')
    cleanup()
  })

  it('cancels without sending an account write or mutating the draft', async () => {
    post.mockResolvedValue({ data: { targets: [{}], needs_account_group: false } })
    const cleanup = registerAccountPricingPrompt(vi.fn().mockRejectedValue(new Error('cancelled')))
    const write = vi.fn()
    const before = structuredClone(draft)
    await expect(writeWithAccountPricing(draft, write)).rejects.toThrow('cancelled')
    expect(write).not.toHaveBeenCalled()
    expect(draft).toEqual(before)
    cleanup()
  })

  it('refreshes requirements when channel configuration changes during a save', async () => {
    post.mockResolvedValue({ data: { targets: [{ unassigned_group_ids: [] }], needs_account_group: false } })
    const prompt = vi.fn().mockResolvedValue([{ channel_id: 2, revision: 'v1', group_ids: [1], pricing: [] }])
    const cleanup = registerAccountPricingPrompt(prompt)
    const write = vi.fn().mockRejectedValueOnce({ reason: 'ACCOUNT_PRICING_CHANGED' }).mockResolvedValueOnce('saved')
    await expect(writeWithAccountPricing(draft, write)).resolves.toBe('saved')
    expect(prompt).toHaveBeenCalledTimes(2)
    expect(prompt.mock.calls[1]?.[2]).toBe('ACCOUNT_PRICING_CHANGED')
    cleanup()
  })

  it('rechecks a previously selected channel when an unassigned group must be confirmed again', async () => {
    const initial = { targets: [{ channel_id: 0, unassigned_group_ids: [1] }], needs_account_group: false }
    const selected = { targets: [{ channel_id: 2, unassigned_group_ids: [1] }], needs_account_group: false }
    post.mockResolvedValueOnce({ data: initial }).mockResolvedValueOnce({ data: initial }).mockResolvedValueOnce({ data: selected })
    const prompt = vi.fn().mockResolvedValue([{ channel_id: 2, revision: 'v1', group_ids: [1], pricing: [] }])
    const cleanup = registerAccountPricingPrompt(prompt)
    const write = vi.fn().mockRejectedValueOnce({ reason: 'ACCOUNT_MODEL_PRICING_REQUIRED' }).mockResolvedValueOnce('saved')
    await expect(writeWithAccountPricing(draft, write)).resolves.toBe('saved')
    expect(post.mock.calls[2]?.[1]).toEqual({ ...draft, assignments: [{ group_id: 1, channel_id: 2 }] })
    expect(prompt.mock.calls[1]?.[1]).toEqual(selected)
    cleanup()
  })

  it('does not send credentials or keys to the preview endpoint', () => {
    expect(accountPricingDraft(3, { credentials: { api_key: 'secret', model_mapping: { m: 'r' } }, group_ids: [2] })).toEqual({ account_id: 3, platform: undefined, model_mapping: { m: 'r' }, group_ids: [2] })
  })
})
