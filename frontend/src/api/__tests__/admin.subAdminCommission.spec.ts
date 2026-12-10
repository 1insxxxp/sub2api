import { beforeEach, describe, expect, it, vi } from 'vitest'

const { get, put, post, remove } = vi.hoisted(() => ({
  get: vi.fn(),
  put: vi.fn(),
  post: vi.fn(),
  remove: vi.fn(),
}))

vi.mock('@/api/client', () => ({
  apiClient: {
    get,
    put,
    post,
    delete: remove,
  },
}))

import subAdminCommissionAPI from '@/api/admin/subAdminCommission'

describe('admin sub-admin commission api', () => {
  beforeEach(() => {
    get.mockReset()
    put.mockReset()
    post.mockReset()
    remove.mockReset()
  })

  it('updates global commission settings', async () => {
    put.mockResolvedValueOnce({ data: { commission_rate: 0.08 } })

    const result = await subAdminCommissionAPI.updateSettings({ commission_rate: 0.08 })

    expect(result.commission_rate).toBe(0.08)
    expect(put).toHaveBeenCalledWith('/admin/sub-admin-commissions/settings', {
      commission_rate: 0.08,
    })
  })

  it('replaces shared commission grants', async () => {
    put.mockResolvedValueOnce({ data: [] })

    await subAdminCommissionAPI.replaceGrants({ group_ids: [3, 4] })

    expect(put).toHaveBeenCalledWith('/admin/sub-admin-commissions/grants', {
      group_ids: [3, 4],
    })
  })

  it('loads only the workbench calendar and day group summaries', async () => {
    get.mockResolvedValue({ data: [] })
    await subAdminCommissionAPI.getWorkbenchCalendar({ month: '2026-08' })
    await subAdminCommissionAPI.getWorkbenchDayGroups('2026-08-22')
    expect(get).toHaveBeenNthCalledWith(1, '/admin/workbench/commission/calendar', {
      params: { month: '2026-08' },
    })
    expect(get).toHaveBeenNthCalledWith(2, '/admin/workbench/commission/days/2026-08-22/groups')
    expect(subAdminCommissionAPI).not.toHaveProperty('getWorkbenchDayGroupLogs')
  })

  it('loads the month and every group trend in one read-only request', async () => {
    const day = { date: '2026-10-18', enabled: true, actual_cost: 12, commission_amount: 1.2 }
    const report = { days: [day], groups: [{ group_id: 3, group_name: 'Claude', days: [day] }] }
    get.mockResolvedValueOnce({ data: report })

    expect(await subAdminCommissionAPI.getWorkbenchMonthlyReport({ month: '2026-10' })).toEqual(report)
    expect(get).toHaveBeenCalledTimes(1)
    expect(get).toHaveBeenCalledWith('/admin/workbench/commission/monthly-report', {
      params: { month: '2026-10' },
    })
    expect(post).not.toHaveBeenCalled()
    expect(put).not.toHaveBeenCalled()
  })

  it('uses the inclusion routes with the same membership payloads and response shapes', async () => {
    const path = '/admin/sub-admin-commissions/inclusions'
    const entry = { id: 9, user_id: 42, user_email: 'client@example.com', username: 'Client', notes: 'VIP', started_at: '2026-10-18T10:00:00Z' }
    const query = { page: 2, page_size: 10 }
    const result = { items: [entry], total: 11, ...query, pages: 2 }
    const signal = new AbortController().signal
    get.mockResolvedValueOnce({ data: result }).mockResolvedValueOnce({ data: { user_ids: [42] } })
    post.mockResolvedValueOnce({ data: entry })
    remove.mockResolvedValueOnce({ data: { message: 'success' } })

    expect(await subAdminCommissionAPI.listInclusions(query)).toEqual(result)
    expect(await subAdminCommissionAPI.getIncludedUserIDs([41, 42], { signal })).toEqual([42])
    expect(await subAdminCommissionAPI.addInclusion({ user_id: 42 })).toEqual(entry)
    expect(await subAdminCommissionAPI.removeInclusion(42)).toBeUndefined()
    expect(get).toHaveBeenNthCalledWith(1, path, { params: query })
    expect(get).toHaveBeenNthCalledWith(2, path + '/status', { params: { user_ids: '41,42' }, signal })
    expect(post).toHaveBeenCalledWith(path, { user_id: 42 })
    expect(remove).toHaveBeenCalledWith(path + '/42')
  })

  it('lists exclusions with pagination and preserves the server effective time', async () => {
    const result = { items: [{ id: 1, user_id: 42, user_email: 'client@example.com', username: 'Client', started_at: '2026-10-18T10:00:00Z' }], total: 21, page: 2, page_size: 10, pages: 3 }
    get.mockResolvedValueOnce({ data: result })
    expect(await subAdminCommissionAPI.listExclusions({ page: 2, page_size: 10 })).toEqual(result)
    expect(get).toHaveBeenCalledWith('/admin/sub-admin-commissions/exclusions', { params: { page: 2, page_size: 10 } })
  })

  it('adds and removes an exclusion by user ID without changing user status', async () => {
    post.mockResolvedValueOnce({ data: { id: 1, user_id: 42, started_at: '2026-10-18T10:00:00Z' } })
    remove.mockResolvedValueOnce({ data: { message: 'success' } })
    await subAdminCommissionAPI.addExclusion({ user_id: 42 })
    await subAdminCommissionAPI.removeExclusion(42)
    expect(post).toHaveBeenCalledWith('/admin/sub-admin-commissions/exclusions', { user_id: 42 })
    expect(remove).toHaveBeenCalledWith('/admin/sub-admin-commissions/exclusions/42')
  })
})
