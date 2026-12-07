import { describe, expect, it, vi } from 'vitest'
import { apiClient } from '../client'
import { fetchQQModelMonitorModels, getQQModelMonitorConfig, getQQModelMonitorStatus, saveQQModelMonitorConfig } from '../admin/qqModelMonitor'

vi.mock('../client', () => ({ apiClient: { get: vi.fn(), put: vi.fn() } }))

describe('QQ model monitor admin API', () => {
  it('reads catalog models through the authenticated admin client', async () => {
    const { signal } = new AbortController()
    vi.mocked(apiClient.get).mockResolvedValueOnce({ data: { models: ['ais/gemini-4-argon', 'dev/gemini-4-argon'] } })
    await expect(fetchQQModelMonitorModels(signal)).resolves.toEqual(['ais/gemini-4-argon', 'dev/gemini-4-argon'])
    expect(apiClient.get).toHaveBeenCalledWith('/admin/qq-model-monitor/models', { signal })
  })

  it('reads the versioned group configuration', async () => {
    const config = { version: 'v3', groups: [{ group_id: 'group-openid', group_name: '测试群', origin: 'qq:GroupMessage:group-openid', enabled: true, models: ['ais/gemini-4-argon'] }] }
    vi.mocked(apiClient.get).mockResolvedValueOnce({ data: config })
    await expect(getQQModelMonitorConfig()).resolves.toEqual(config)
    expect(apiClient.get).toHaveBeenCalledWith('/admin/qq-model-monitor/config', { signal: undefined })
  })

  it('sends the loaded version and enrolled group metadata with the update', async () => {
    const groups = [{ group_id: 'group-openid', group_name: '测试群', origin: 'qq:GroupMessage:group-openid', enabled: true, models: ['ais/gemini-4-argon'] }]
    const update = { version: 'v3', groups }
    const config = { version: 'v4', groups }
    vi.mocked(apiClient.put).mockResolvedValueOnce({ data: config })
    await expect(saveQQModelMonitorConfig(update)).resolves.toEqual(config)
    expect(apiClient.put).toHaveBeenCalledWith('/admin/qq-model-monitor/config', update, { signal: undefined })
  })

  it('reads bot sync status separately from desired configuration', async () => {
    const status = { version: 'v4', groups: [{ group_id: 'group-openid', last_run_at: '2026-12-04T01:00:00Z', last_status: 'success', model_results: [{ model: 'ais/gemini-4-argon', status: 'success', duration_ms: 2100 }] }] }
    vi.mocked(apiClient.get).mockResolvedValueOnce({ data: status })
    await expect(getQQModelMonitorStatus()).resolves.toEqual(status)
    expect(apiClient.get).toHaveBeenCalledWith('/admin/qq-model-monitor/status', { signal: undefined })
  })
})
