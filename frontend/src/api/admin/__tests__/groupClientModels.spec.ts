import { beforeEach, describe, expect, it, vi } from 'vitest'
import { getClientModels, probeClientModel } from '../groups'

const { get, post } = vi.hoisted(() => ({ get: vi.fn(), post: vi.fn() }))
vi.mock('@/api/client', () => ({ apiClient: { get, post } }))

beforeEach(() => { vi.clearAllMocks() })

describe('group client model API', () => {
  it('probes the public model in the chosen group and preserves actual source metadata', async () => {
    const result = { group_id: 9, model: 'prefix/model', status: 'success', source: { account_id: 71, account_name: 'actual account', group_id: 12, group_name: 'source', upstream_model: 'native-model' } }
    post.mockResolvedValue({ data: result })
    const controller = new AbortController()
    expect(await probeClientModel(9, 'prefix/model', controller.signal)).toEqual(result)
    expect(post).toHaveBeenCalledWith('/admin/groups/9/client-models/probe', { model: 'prefix/model' }, { signal: controller.signal, timeout: 180000 })
  })
  it('preserves full names and order while removing duplicate IDs', async () => {
    get.mockResolvedValue({ data: { object: 'list', data: [{ id: 'prefix/model' }, { id: 'other' }, { id: 'prefix/model' }] } })
    const controller = new AbortController()
    expect(await getClientModels(9, controller.signal)).toEqual(['prefix/model', 'other'])
    expect(get).toHaveBeenCalledWith('/admin/groups/9/client-models', { signal: controller.signal })
  })

  it('preserves an explicitly empty catalog and propagates failed reads', async () => {
    get.mockResolvedValueOnce({ data: { object: 'list', data: [] } })
    expect(await getClientModels(9)).toEqual([])
    const error = new Error('Unavailable')
    get.mockRejectedValueOnce(error)
    await expect(getClientModels(9)).rejects.toBe(error)
  })
})
