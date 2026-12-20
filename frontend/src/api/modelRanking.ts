import { apiClient } from './client'

export type ModelRankingRange = '24h' | '7d' | '30d'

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
  items: ModelRankingItem[]
}

export async function fetchModelRanking(range: ModelRankingRange = '7d'): Promise<ModelRankingResponse> {
  const { data } = await apiClient.get<ModelRankingResponse>('/usage/model-ranking', {
    params: { range },
    timeout: 120000
  })
  return data
}
