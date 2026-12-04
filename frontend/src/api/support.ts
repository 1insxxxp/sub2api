import { apiClient } from './client'
import type { RiskReviewEvidence } from './riskEvidence'

export type TrialStatus = 'pending' | 'granted' | 'rejected'
export interface TrialPeer {
  user_id: number
  email: string
  reasons: string[]
  trial_status: string
  granted_at: string | null
}
export interface TrialApplication {
  id: number
  user_id: number
  email: string
  status: TrialStatus
  amount: number
  created_at: string
  updated_at: string
  reviewed_at: string | null
  reviewed_by?: number | null
  review_reason: string
  granted_at: string | null
  legacy: boolean
  risk_reasons?: string[]
  related_accounts?: TrialPeer[]
  risk_evidence?: RiskReviewEvidence | null
}
export interface SupportStatus {
  enabled: boolean
  amount: number
  ai_enabled: boolean
  application: Omit<TrialApplication, 'reviewed_by' | 'risk_reasons' | 'related_accounts' | 'risk_evidence'> | null
}
export interface SupportMessage { role: 'user' | 'assistant'; content: string }
export interface SupportReply { reply: string; mode: 'ai' | 'faq'; suggest_claim: boolean }

export async function getStatus(signal?: AbortSignal): Promise<SupportStatus> {
  const { data } = await apiClient.get<SupportStatus>('/support', { signal })
  return data
}
export async function claimTrial(signal?: AbortSignal): Promise<SupportStatus> {
  const { data } = await apiClient.post<SupportStatus>('/support/claim', {}, { signal })
  return data
}
export async function chat(body: { message: string; history: SupportMessage[] }, signal?: AbortSignal): Promise<SupportReply> {
  const { data } = await apiClient.post<SupportReply>('/support/chat', { ...body, history: body.history.slice(-8) }, { signal })
  return data
}
