import { beforeEach, describe, expect, it, vi } from 'vitest'

const mocks = vi.hoisted(() => ({ get: vi.fn(), post: vi.fn() }))
vi.mock('@/api/client', () => ({ apiClient: mocks }))
import users from '@/api/admin/users'

beforeEach(() => vi.resetAllMocks())

describe('admin user manual refund api', () => {
  it('loads refundable recharge records with pagination', async () => {
    const result = { items: [], total: 0, page: 2, page_size: 15, pages: 0 }
    mocks.get.mockResolvedValueOnce({ data: result })
    expect(await users.getRefundableRecharges(3, 2, 15)).toEqual(result)
    expect(mocks.get).toHaveBeenCalledWith('/admin/users/3/refundable-recharges', { params: { page: 2, page_size: 15 } })
  })

  it('sends the original source and stable request id for refunds', async () => {
    mocks.post.mockResolvedValueOnce({ data: { id: 3 } })
    await users.updateBalance(3, 20, 'subtract', 'reason', { source_recharge_id: 41, refund_request_id: 'operation-1' })
    expect(mocks.post).toHaveBeenCalledWith('/admin/users/3/balance', {
      balance: 20, operation: 'subtract', notes: 'reason', source_recharge_id: 41, refund_request_id: 'operation-1'
    }, { headers: { 'Idempotency-Key': 'operation-1' } })
  })

  it('keeps recharge payloads free of refund fields', async () => {
    mocks.post.mockResolvedValueOnce({ data: { id: 3 } })
    await users.updateBalance(3, 20, 'add', '', { source_recharge_id: 41, refund_request_id: 'operation-1' })
    expect(mocks.post).toHaveBeenCalledWith('/admin/users/3/balance', { balance: 20, operation: 'add', notes: '' })
  })
})
