import { beforeEach, describe, expect, it, vi } from 'vitest'
import { getClientModels } from '../groups'

const { get } = vi.hoisted(() => ({ get: vi.fn() }))
vi.mock('@/api/client', () => ({ apiClient: { get } }))

beforeEach(() => { vi.clearAllMocks() })

describe('group client model API', () => {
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
