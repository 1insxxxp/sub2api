import { apiClient } from '../client'

export interface AdminModelRankingSettings {
  gemini_group_ids: number[]
  claude_group_ids: number[]
  model_weights: Record<string, number>
}

export async function getModelRankingSettings(): Promise<AdminModelRankingSettings> {
  const { data } = await apiClient.get<AdminModelRankingSettings>('/admin/model-ranking/settings')
  return data
}

export async function updateModelRankingSettings(
  settings: AdminModelRankingSettings,
): Promise<AdminModelRankingSettings> {
  const { data } = await apiClient.put<AdminModelRankingSettings>('/admin/model-ranking/settings', settings)
  return data
}

export const modelRankingAPI = {
  getSettings: getModelRankingSettings,
  updateSettings: updateModelRankingSettings,
}

export default modelRankingAPI
