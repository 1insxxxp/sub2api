import { apiClient } from '../client'

export interface QQModelMonitorGroup {
  group_id: string
  group_name?: string
  origin?: string
  enabled: boolean
  models: string[]
}

export interface QQModelMonitorGroupUpdate {
  group_id: string
  origin: string
  enabled: boolean
  models: string[]
}

export interface QQModelMonitorConfig {
  version: string
  groups: QQModelMonitorGroup[]
}

export interface QQModelMonitorResult {
  model: string
  status: 'success' | 'error' | 'timeout'
  duration_ms: number
}

export interface QQModelMonitorGroupStatus {
  group_id: string
  last_run_at?: string
  last_status: string
  model_results: QQModelMonitorResult[] | null
}

export interface QQModelMonitorStatus {
  version: string
  groups: QQModelMonitorGroupStatus[]
}

export async function fetchQQModelMonitorModels(apiKey: string, signal?: AbortSignal): Promise<string[]> {
  const { data } = await apiClient.post<{ models: string[] }>('/admin/qq-model-monitor/models', { api_key: apiKey }, { signal })
  return data.models
}

export async function getQQModelMonitorConfig(signal?: AbortSignal): Promise<QQModelMonitorConfig> {
  const { data } = await apiClient.get<QQModelMonitorConfig>('/admin/qq-model-monitor/config', { signal })
  return data
}

export async function saveQQModelMonitorConfig(groups: QQModelMonitorGroupUpdate[], signal?: AbortSignal): Promise<QQModelMonitorConfig> {
  const { data } = await apiClient.put<QQModelMonitorConfig>('/admin/qq-model-monitor/config', { groups }, { signal })
  return data
}

export async function getQQModelMonitorStatus(signal?: AbortSignal): Promise<QQModelMonitorStatus> {
  const { data } = await apiClient.get<QQModelMonitorStatus>('/admin/qq-model-monitor/status', { signal })
  return data
}
