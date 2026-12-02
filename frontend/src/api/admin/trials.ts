import { apiClient } from '../client'
import type { TrialApplication, TrialStatus } from '../support'

export interface TrialQuery {
  status: TrialStatus | 'all'
  q?: string
  from?: string
  to?: string
  page: number
  page_size: number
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
