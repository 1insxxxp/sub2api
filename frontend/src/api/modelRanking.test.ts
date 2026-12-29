import { describe, expect, it, vi } from 'vitest'
import { apiClient } from './client'
import { fetchModelRanking } from './modelRanking'

vi.mock('./client', () => ({
  apiClient: { get: vi.fn() }
}))

describe('model ranking api', () => {
  it('uses the seven day range by default and returns the response data', async () => {
    vi.mocked(apiClient.get).mockResolvedValueOnce({ data: { range: '7d', family: 'gemini', items: [] } })
    await expect(fetchModelRanking()).resolves.toEqual({ range: '7d', family: 'gemini', items: [] })
    expect(apiClient.get).toHaveBeenCalledWith('/usage/model-ranking', { params: { range: '7d', family: 'gemini' }, timeout: 120000 })
  })

  it('requests the selected model family', async () => {
    vi.mocked(apiClient.get).mockResolvedValueOnce({ data: { range: '30d', family: 'claude', items: [] } })
    await expect(fetchModelRanking('30d', 'claude')).resolves.toEqual({ range: '30d', family: 'claude', items: [] })
    expect(apiClient.get).toHaveBeenCalledWith('/usage/model-ranking', { params: { range: '30d', family: 'claude' }, timeout: 120000 })
  })
})
