import { apiClient } from '../client'
import type { ChannelModelPricing } from './channels'

export interface AccountPricingDraft {
  account_id?: number
  platform?: string
  model_mapping?: Record<string, string>
  group_ids?: number[]
  assignments?: { group_id: number; channel_id: number }[]
}

export interface AccountPricingTarget {
  channel_id: number
  channel_name: string
  revision: string
  group_ids: number[]
  group_names: string[]
  unassigned_group_ids: number[]
  models: {
    model: string
    platform: string
    default_pricing: ChannelModelPricing | null
    has_channel_price?: boolean
    group_override: boolean
  }[]
}

export interface AccountPricingPreview {
  targets: AccountPricingTarget[]
  needs_account_group: boolean
  channels: { id: number; name: string }[] | null
}

export interface AccountPricingChange {
  channel_id: number
  new_channel_name?: string
  revision: string
  group_ids: number[]
  pricing: ChannelModelPricing[]
}

type PricingPrompt = (draft: AccountPricingDraft, preview: AccountPricingPreview) => Promise<AccountPricingChange[]>
let prompt: PricingPrompt | undefined

export function registerAccountPricingPrompt(handler: PricingPrompt): () => void {
  prompt = handler
  return () => { if (prompt === handler) prompt = undefined }
}

export async function previewAccountModelPricing(draft: AccountPricingDraft): Promise<AccountPricingPreview> {
  const { data } = await apiClient.post<AccountPricingPreview>('/admin/accounts/model-pricing/preview', draft)
  return data
}

export function accountPricingDraft(accountID: number | undefined, data: {
  platform?: string
  credentials?: Record<string, unknown>
  group_ids?: number[]
}): AccountPricingDraft {
  return {
    account_id: accountID,
    platform: data.platform,
    model_mapping: data.credentials?.model_mapping as Record<string, string> | undefined,
    group_ids: data.group_ids,
  }
}

let queue: Promise<unknown> = Promise.resolve()

// Serialize prompts when an OAuth/import flow saves several accounts in sequence.
export function writeWithAccountPricing<T>(draft: AccountPricingDraft, write: (changes?: AccountPricingChange[]) => Promise<T>): Promise<T> {
  const run = async () => {
    const handler = prompt
    if (!handler || (!draft.model_mapping && !draft.group_ids)) return write()
    for (let attempt = 0; attempt < 3; attempt++) {
      const preview = await previewAccountModelPricing(draft)
      if (preview.needs_account_group) throw new Error('请先选择账号分组，再为新增模型定价。账号草稿已保留。')
      if (prompt !== handler) throw new Error('页面已关闭，账号草稿未提交。')
      const changes = preview.targets.length ? await handler(draft, preview) : undefined
      try { return await write(changes) } catch (error) {
        const reason = (error as { reason?: string }).reason
        if (attempt === 2 || !['ACCOUNT_PRICING_CHANGED', 'ACCOUNT_MODEL_PRICING_REQUIRED'].includes(reason || '')) throw error
      }
    }
    throw new Error('定价配置发生变化，请重新保存。账号草稿已保留。')
  }
  const result = queue.then(run, run)
  queue = result.catch(() => undefined)
  return result
}
