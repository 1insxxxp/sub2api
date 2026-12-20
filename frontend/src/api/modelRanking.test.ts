import { describe, expect, it, vi } from 'vitest'
import { apiClient } from './client'
import { fetchModelRanking } from './modelRanking'

vi.mock('./client', () => ({
  apiClient: { get: vi.fn() }
}))

describe('model ranking api', () => {
  it('uses the seven day range by default and returns the response data', async () => {
    vi.mocked(apiClient.get).mockResolvedValueOnce({ data: { range: '7d', items: [] } })
    await expect(fetchModelRanking()).resolves.toEqual({ range: '7d', items: [] })
    expect(apiClient.get).toHaveBeenCalledWith('/usage/model-ranking', { params: { range: '7d' }, timeout: 120000 })
  })
})
