import { beforeEach, expect, it, vi } from 'vitest'
import { getSnapshotV2, getUserUsageTrend, getUserSpendingRanking } from '../dashboard'

const { get } = vi.hoisted(() => ({ get: vi.fn() }))
vi.mock('@/api/client', () => ({ apiClient: { get } }))
beforeEach(() => { get.mockReset(); get.mockResolvedValue({ data: {} }) })

it('passes cancellation to all core dashboard requests', async () => {
  const controller = new AbortController()
  const params = { start_time: '2026-12-01T00:00:00Z', end_time: '2026-12-02T00:00:00Z' }
  for (const [load, path] of [
    [getSnapshotV2, '/admin/dashboard/snapshot-v2'],
    [getUserUsageTrend, '/admin/dashboard/users-trend'],
    [getUserSpendingRanking, '/admin/dashboard/users-ranking']
  ] as const) {
    await load(params, { signal: controller.signal })
    expect(get).toHaveBeenLastCalledWith(path, { params, signal: controller.signal })
  }
})
