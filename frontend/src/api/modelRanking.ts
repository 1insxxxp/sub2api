import { apiClient } from './client'

export type ModelRankingRange = '24h' | '7d' | '30d'
export type ModelRankingFamily = 'gemini' | 'claude'

export interface ModelRankingItem {
  rank: number
  model: string
  group_id: number
  group_name: string
  heat_level: number
  heat_ratio: number
}

export interface ModelRankingResponse {
  range: ModelRankingRange
  family: ModelRankingFamily
  group_count?: number
  items: ModelRankingItem[]
}

export async function fetchModelRanking(range: ModelRankingRange = '7d', family: ModelRankingFamily = 'gemini'): Promise<ModelRankingResponse> {
  const { data } = await apiClient.get<ModelRankingResponse>('/usage/model-ranking', {
    params: { range, family },
    timeout: 120000
  })
  return data
}
