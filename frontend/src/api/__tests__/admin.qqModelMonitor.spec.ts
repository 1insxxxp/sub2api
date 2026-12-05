import { describe, expect, it, vi } from 'vitest'
import { apiClient } from '../client'
import { fetchQQModelMonitorModels, getQQModelMonitorConfig, getQQModelMonitorStatus, saveQQModelMonitorConfig } from '../admin/qqModelMonitor'

vi.mock('../client', () => ({ apiClient: { get: vi.fn(), put: vi.fn(), post: vi.fn() } }))

describe('QQ model monitor admin API', () => {
  it('fetches model ids through the admin proxy without persisting the key', async () => {
    vi.mocked(apiClient.post).mockResolvedValueOnce({ data: { models: ['ais/gemini-4-argon', 'dev/gemini-4-argon'] } })
    await expect(fetchQQModelMonitorModels('transient-key')).resolves.toEqual(['ais/gemini-4-argon', 'dev/gemini-4-argon'])
    expect(apiClient.post).toHaveBeenCalledWith('/admin/qq-model-monitor/models', { api_key: 'transient-key' }, { signal: undefined })
  })

  it('reads the versioned group configuration', async () => {
    const config = { version: 'v3', groups: [{ group_id: 'group-openid', group_name: '测试群', origin: 'qq:GroupMessage:group-openid', enabled: true, models: ['ais/gemini-4-argon'] }] }
    vi.mocked(apiClient.get).mockResolvedValueOnce({ data: config })
    await expect(getQQModelMonitorConfig()).resolves.toEqual(config)
    expect(apiClient.get).toHaveBeenCalledWith('/admin/qq-model-monitor/config', { signal: undefined })
  })

  it('saves only group id, enabled state and normalized model ids', async () => {
    const update = [{ group_id: 'group-openid', origin: 'qq_official:GroupMessage:group-openid', enabled: true, models: ['ais/gemini-4-argon'] }]
    const config = { version: 'v4', groups: [{ ...update[0], group_name: '测试群', origin: 'qq:GroupMessage:group-openid' }] }
    vi.mocked(apiClient.put).mockResolvedValueOnce({ data: config })
    await expect(saveQQModelMonitorConfig(update)).resolves.toEqual(config)
    expect(apiClient.put).toHaveBeenCalledWith('/admin/qq-model-monitor/config', { groups: update }, { signal: undefined })
  })

  it('reads bot sync status separately from desired configuration', async () => {
    const status = { version: 'v4', groups: [{ group_id: 'group-openid', last_run_at: '2026-12-04T01:00:00Z', last_status: 'success', model_results: [{ model: 'ais/gemini-4-argon', status: 'success', duration_ms: 2100 }] }] }
    vi.mocked(apiClient.get).mockResolvedValueOnce({ data: status })
    await expect(getQQModelMonitorStatus()).resolves.toEqual(status)
    expect(apiClient.get).toHaveBeenCalledWith('/admin/qq-model-monitor/status', { signal: undefined })
  })
})
