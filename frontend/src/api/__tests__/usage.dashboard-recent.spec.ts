import { beforeEach, describe, expect, it, vi } from 'vitest'

const { get } = vi.hoisted(() => ({ get: vi.fn() }))
vi.mock('@/api/client', () => ({ apiClient: { get } }))

import { getDashboardRecent } from '@/api/usage'

describe('dashboard recent usage compatibility', () => {
  const params = { start_date: '2026-12-01', end_date: '2026-12-07' }

  beforeEach(() => get.mockReset())

  it('uses the recent endpoint when available', async () => {
    const result = { items: [{ id: 1 }] }
    get.mockResolvedValueOnce({ data: result })
    await expect(getDashboardRecent(params)).resolves.toEqual(result)
    expect(get).toHaveBeenCalledTimes(1)
    expect(get).toHaveBeenCalledWith('/usage/dashboard/recent', { params })
  })

  it('falls back to the existing query when the endpoint is unavailable', async () => {
    const result = { items: [{ id: 2 }], total: 1 }
    get.mockRejectedValueOnce({ status: 404 }).mockResolvedValueOnce({ data: result })
    await expect(getDashboardRecent(params)).resolves.toEqual({ items: result.items })
    expect(get).toHaveBeenLastCalledWith('/usage', {
      params: { ...params, page: 1, page_size: 5 }
    })
  })

  it('does not hide other failures', async () => {
    const error = { status: 500 }
    get.mockRejectedValueOnce(error)
    await expect(getDashboardRecent(params)).rejects.toBe(error)
    expect(get).toHaveBeenCalledTimes(1)
  })
})
