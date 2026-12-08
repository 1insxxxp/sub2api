import { apiClient } from '../client'
import type { TrialApplication, TrialStatus } from '../support'

export interface TrialQuery {
  receipts?: boolean
  status: TrialStatus | 'all'
  q?: string
  from?: string
  to?: string
  page: number
  page_size: number
}

export type TrialRuleAction = 'manual' | 'approve' | 'reject'
export type TrialRules = Record<string, TrialRuleAction>
export interface TrialPolicy {
  causes: string[]
  rules: TrialRules
}
export interface TrialBatchSummary {
  approve: number
  reject: number
  manual: number
  amount: number
  token: string
}
const policyPath = '/admin/trials/review-policy'
export async function getTrialPolicy(signal?: AbortSignal): Promise<TrialPolicy> {
  return (await apiClient.get<TrialPolicy>(policyPath, { signal })).data
}
export async function saveTrialPolicy(rules: TrialRules, signal?: AbortSignal): Promise<TrialPolicy> {
  return (await apiClient.put<TrialPolicy>(policyPath, { rules }, { signal })).data
}
export async function previewTrialPolicy(signal?: AbortSignal): Promise<TrialBatchSummary> {
  return (await apiClient.get<TrialBatchSummary>(policyPath + '/preview', { signal })).data
}
export async function applyTrialPolicy(token: string, signal?: AbortSignal): Promise<TrialBatchSummary> {
  return (await apiClient.post<TrialBatchSummary>(policyPath + '/apply', { token }, { signal })).data
}
export interface TrialList {
  items: TrialApplication[]
  total: number
  pending_count: number
  page: number
  page_size: number
}
export interface TrialConfig {
  enabled: boolean
  amount: number
  ai_base_url: string
  ai_model: string
  ai_key_configured: boolean
}
export type TrialConfigInput = Omit<TrialConfig, 'ai_key_configured'> & { ai_api_key?: string; clear_ai_key?: boolean }

export async function listTrials(params: TrialQuery, signal?: AbortSignal): Promise<TrialList> {
  const { data } = await apiClient.get<TrialList>('/admin/trials', { params, signal })
  return data
}
export async function getTrial(id: number, signal?: AbortSignal): Promise<TrialApplication> {
  const { data } = await apiClient.get<TrialApplication>(`/admin/trials/${id}`, { signal })
  return data
}
export async function reviewTrial(id: number, body: { decision: 'approve' | 'reject'; reason: string }, signal?: AbortSignal): Promise<TrialApplication> {
  const { data } = await apiClient.post<TrialApplication>(`/admin/trials/${id}/review`, body, { signal })
  return data
}
export async function getTrialConfig(signal?: AbortSignal): Promise<TrialConfig> {
  const { data } = await apiClient.get<TrialConfig>('/admin/trials/config', { signal })
  return data
}
export async function saveTrialConfig(body: TrialConfigInput, signal?: AbortSignal): Promise<TrialConfig> {
  const { data } = await apiClient.put<TrialConfig>('/admin/trials/config', body, { signal })
  return data
}
