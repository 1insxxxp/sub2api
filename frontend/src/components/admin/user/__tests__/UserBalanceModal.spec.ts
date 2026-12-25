import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import UserBalanceModal from '../UserBalanceModal.vue'
import type { AdminUser } from '@/types'
const mocks = vi.hoisted(() => ({ updateBalance: vi.fn(), getRefundableRecharges: vi.fn(), showError: vi.fn(), showSuccess: vi.fn() }))
vi.mock('@/api/admin', () => ({ adminAPI: { users: mocks } }))
vi.mock('@/stores/app', () => ({ useAppStore: () => mocks }))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))
vi.mock('@/utils/format', () => ({ formatDateTime: (value: string) => value }))
enableAutoUnmount(afterEach)
beforeEach(() => { vi.resetAllMocks(); vi.spyOn(console, 'error').mockImplementation(() => {}) })
afterEach(() => vi.restoreAllMocks())
describe('balance operation error feedback', () => {
  it.each([
    [{ message: 'User balance changed; retry' }, 'User balance changed; retry'],
    [{ response: { data: { detail: 'Legacy detail' } } }, 'Legacy detail'],
    [{}, 'common.error'],
  ])('shows the available API error and keeps the dialog open', async (error, message) => {
    mocks.updateBalance.mockRejectedValueOnce(error)
    const w = mount(UserBalanceModal, { props: { show: true, operation: 'add', user: { id: 1, email: 'a@example.com', balance: 5 } as AdminUser },
      global: { stubs: { BaseDialog: { template: '<div><slot /><slot name="footer" /></div>' } } } })
    await w.get('input[type="number"]').setValue('1')
    await w.get('form').trigger('submit'); await flushPromises()
    expect(mocks.showError).toHaveBeenCalledWith(message)
    expect(w.emitted('success')).toBeUndefined(); expect(w.emitted('close')).toBeUndefined()
    expect(w.get('button[type="submit"]').attributes('disabled')).toBeUndefined()
  })
})

const user = { id: 1, email: 'a@example.com', balance: 50 } as AdminUser
function recharge(id = 10, overrides: Record<string, unknown> = {}) {
  return {
    id, type: 'admin_balance', amount: 100, refunded_amount: 60, refundable_amount: 40,
    rebate_amount: 10, rebate_status: 'known', refundable: true,
    used_at: '2026-12-02T00:00:00Z', notes: `Recharge ${id}`, ...overrides
  }
}
function page(items = [recharge()], pages = 1) {
  return { items, total: pages * items.length, page: 1, page_size: 15, pages }
}
function pending<T>() {
  let resolve!: (value: T) => void
  let reject!: (reason: unknown) => void
  const promise = new Promise<T>((res, rej) => { resolve = res; reject = rej })
  return { promise, resolve, reject }
}
async function openRefund() {
  const wrapper = mount(UserBalanceModal, { props: { show: true, operation: 'subtract', user },
    global: { stubs: { BaseDialog: { props: ['show'], template: '<div v-if="show"><slot /><slot name="footer" /></div>' } } } })
  await flushPromises()
  return wrapper
}

type RefundView = Awaited<ReturnType<typeof openRefund>>
const source = (view: RefundView, id: number) =>
  view.findAll('[role=option]').find(option => option.text().startsWith(`#${id} ·`))
async function selectSource(view: RefundView, id: number) {
  await view.get('#refund-recharge').trigger('click')
  await source(view, id)!.trigger('click')
}

describe('manual refund recharge selection', () => {
  it('requires an explicit source and submits its id with a refund request id', async () => {
    mocks.getRefundableRecharges.mockResolvedValue(page())
    const wrapper = await openRefund()
    expect(mocks.getRefundableRecharges).toHaveBeenCalledWith(1, 1, 15)
    await wrapper.get('input[type="number"]').setValue('10')
    expect(wrapper.get('button[type="submit"]').attributes('disabled')).toBeDefined()
    await wrapper.get('form').trigger('submit')
    expect(mocks.updateBalance).not.toHaveBeenCalled()
    await selectSource(wrapper, 10)
    await wrapper.get('form').trigger('submit')
    await flushPromises()
    expect(mocks.updateBalance).toHaveBeenCalledWith(1, 10, 'subtract', '', {
      source_recharge_id: 10, refund_request_id: expect.stringMatching(/^[0-9a-f-]{36}$/)
    })
  })

  it('limits all to the selected recharge remainder and rejects amounts above it', async () => {
    mocks.getRefundableRecharges.mockResolvedValue(page())
    const wrapper = await openRefund()
    await selectSource(wrapper, 10)
    await wrapper.get('[data-testid="refund-all"]').trigger('click')
    expect((wrapper.get('input[type="number"]').element as HTMLInputElement).value).toBe('40')
    await wrapper.get('input[type="number"]').setValue('41')
    await wrapper.get('form').trigger('submit')
    expect(mocks.updateBalance).not.toHaveBeenCalled()
    expect(mocks.showError).toHaveBeenCalledWith('admin.users.refundExceedsRecharge')
  })

  it('also limits all by the user balance', async () => {
    mocks.getRefundableRecharges.mockResolvedValue(page([recharge(10, { refundable_amount: 100 })]))
    const wrapper = await openRefund()
    await selectSource(wrapper, 10)
    await wrapper.get('[data-testid="refund-all"]').trigger('click')
    expect((wrapper.get('input[type="number"]').element as HTMLInputElement).value).toBe('50')
  })

  it('shows unknown rebates for review and disables pending or blocked records', async () => {
    mocks.getRefundableRecharges.mockResolvedValue(page([
      recharge(10, { rebate_amount: null, rebate_status: 'unknown' }),
      recharge(11, { rebate_status: 'pending', refundable: false }),
      recharge(12, { refundable: false, blocked_reason: 'Order has a pending refund' })
    ]))
    const wrapper = await openRefund()
    expect(source(wrapper, 11)?.attributes('aria-disabled')).toBe('true')
    expect(source(wrapper, 12)?.attributes('aria-disabled')).toBe('true')
    await selectSource(wrapper, 11)
    expect(wrapper.get('#refund-recharge').text()).toBe('admin.users.selectRefundSourceRecharge')
    await wrapper.get('#refund-recharge').trigger('keydown', { key: 'Escape' })
    await selectSource(wrapper, 10)
    expect(wrapper.text()).toContain('admin.users.refundUnknownRebate')
    expect(wrapper.get('button[type="submit"]').attributes('disabled')).toBeDefined()
    await wrapper.get('input[type="number"]').setValue('10')
    expect(wrapper.get('button[type="submit"]').attributes('disabled')).toBeUndefined()
  })

  it.each([
    ['rebate_pending', 'admin.users.refundRebatePending'],
    ['payment_source_ambiguous', 'admin.users.refundSourceAmbiguous'],
    ['payment_refund_conflict', 'admin.users.refundPaymentConflict'],
    ['fully_refunded', 'admin.users.refundFullyRefunded'],
    ['unsupported_state', 'admin.users.refundBlocked'],
  ])('explains the blocked recharge reason %s without exposing its code', async (reason, message) => {
    mocks.getRefundableRecharges.mockResolvedValueOnce(page([recharge(10)], 2))
      .mockResolvedValueOnce(page([recharge(10, { refundable: false, blocked_reason: reason })], 2))
    const wrapper = await openRefund()
    await selectSource(wrapper, 10)
    await wrapper.get('input[type="number"]').setValue('10')
    await wrapper.get('[data-testid="recharges-next"]').trigger('click'); await flushPromises()

    expect(wrapper.text()).toContain(message)
    expect(wrapper.text()).not.toContain(reason)
    expect(wrapper.get('button[type="submit"]').attributes('disabled')).toBeDefined()
  })

  it('reuses the request id on retry and replaces it when the refund is edited', async () => {
    mocks.getRefundableRecharges.mockResolvedValue(page())
    mocks.updateBalance.mockRejectedValue(new Error('Try again'))
    const wrapper = await openRefund()
    await selectSource(wrapper, 10)
    await wrapper.get('input[type="number"]').setValue('10')
    await wrapper.get('form').trigger('submit'); await flushPromises()
    await wrapper.get('form').trigger('submit'); await flushPromises()
    const first = mocks.updateBalance.mock.calls[0][4].refund_request_id
    expect(mocks.updateBalance.mock.calls[1][4].refund_request_id).toBe(first)
    await wrapper.get('textarea').setValue('Corrected reason')
    await wrapper.get('form').trigger('submit'); await flushPromises()
    expect(mocks.updateBalance.mock.calls[2][4].refund_request_id).not.toBe(first)
  })

  it('replays an unchanged failed request after the source and user balance are refreshed', async () => {
    mocks.getRefundableRecharges.mockResolvedValueOnce(page([recharge(10)], 2))
      .mockResolvedValueOnce(page([recharge(10, { refundable_amount: 0, refundable: false })], 2))
    mocks.updateBalance.mockRejectedValueOnce(new Error('Response lost')).mockResolvedValueOnce({})
    const wrapper = await openRefund()
    await selectSource(wrapper, 10)
    await wrapper.get('input[type="number"]').setValue('40')
    await wrapper.get('textarea').setValue('Original reason')
    await wrapper.get('form').trigger('submit'); await flushPromises()
    const firstRequest = mocks.updateBalance.mock.calls[0]

    await wrapper.setProps({ user: { ...user, balance: 0 } })
    await wrapper.get('[data-testid="recharges-next"]').trigger('click'); await flushPromises()
    expect(wrapper.get('button[type="submit"]').attributes('disabled')).toBeUndefined()
    expect(wrapper.get('input[type="number"]').attributes('max')).toBeUndefined()
    expect((wrapper.get('form').element as HTMLFormElement).checkValidity()).toBe(true)
    await wrapper.get('form').trigger('submit'); await flushPromises()

    expect(mocks.updateBalance).toHaveBeenCalledTimes(2)
    expect(mocks.updateBalance.mock.calls[1]).toEqual(firstRequest)
    expect(wrapper.emitted('success')).toHaveLength(1)
  })

  it('can confirm a failed request while refreshing recharge records fails', async () => {
    mocks.getRefundableRecharges.mockResolvedValueOnce(page([recharge(10)], 2))
      .mockRejectedValueOnce(new Error('Offline'))
    mocks.updateBalance.mockRejectedValueOnce(new Error('Response lost')).mockResolvedValueOnce({})
    const wrapper = await openRefund()
    await selectSource(wrapper, 10)
    await wrapper.get('input[type="number"]').setValue('10')
    await wrapper.get('form').trigger('submit'); await flushPromises()
    const firstRequest = mocks.updateBalance.mock.calls[0]
    await wrapper.get('[data-testid="recharges-next"]').trigger('click'); await flushPromises()

    expect(wrapper.get('button[type="submit"]').attributes('disabled')).toBeUndefined()
    await wrapper.get('form').trigger('submit'); await flushPromises()
    expect(mocks.updateBalance.mock.calls[1]).toEqual(firstRequest)
  })

  it('applies current limits again when a failed refund is edited', async () => {
    mocks.getRefundableRecharges.mockResolvedValueOnce(page([recharge(10)], 2))
      .mockResolvedValueOnce(page([recharge(10, { refundable_amount: 5 })], 2))
    mocks.updateBalance.mockRejectedValueOnce(new Error('Response lost'))
    const wrapper = await openRefund()
    await selectSource(wrapper, 10)
    await wrapper.get('input[type="number"]').setValue('10')
    await wrapper.get('form').trigger('submit'); await flushPromises()
    await wrapper.get('[data-testid="recharges-next"]').trigger('click'); await flushPromises()
    await wrapper.get('textarea').setValue('Changed reason')

    expect(wrapper.get('button[type="submit"]').attributes('disabled')).toBeDefined()
    await wrapper.get('form').trigger('submit'); await flushPromises()
    expect(mocks.updateBalance).toHaveBeenCalledTimes(1)
    expect(mocks.showError).toHaveBeenLastCalledWith('admin.users.refundExceedsRecharge')
  })

  it('preserves the selected recharge across pages', async () => {
    mocks.getRefundableRecharges.mockResolvedValueOnce(page([recharge(10)], 2)).mockResolvedValueOnce(page([recharge(20)], 2))
    const wrapper = await openRefund()
    await selectSource(wrapper, 10)
    await wrapper.get('[data-testid="recharges-next"]').trigger('click')
    await flushPromises()
    expect(mocks.getRefundableRecharges).toHaveBeenLastCalledWith(1, 2, 15)
    expect(wrapper.get('#refund-recharge').text()).toContain('#10 ·')
    await wrapper.get('input[type="number"]').setValue('1')
    await wrapper.get('form').trigger('submit'); await flushPromises()
    expect(mocks.updateBalance.mock.calls[0][4].source_recharge_id).toBe(10)
  })

  it('loads the new user and ignores an old user response', async () => {
    const old = pending<ReturnType<typeof page>>()
    mocks.getRefundableRecharges.mockReturnValueOnce(old.promise).mockResolvedValueOnce(page([recharge(20)]))
    const wrapper = await openRefund()
    await wrapper.setProps({ user: { ...user, id: 2 } })
    await flushPromises()
    old.resolve(page([recharge(10)])); await flushPromises()
    expect(source(wrapper, 20)).toBeDefined()
    expect(source(wrapper, 10)).toBeUndefined()
    expect(wrapper.get('#refund-recharge').text()).toBe('admin.users.selectRefundSourceRecharge')
  })

  it('shows a retry for a loading failure without allowing a refund', async () => {
    mocks.getRefundableRecharges.mockRejectedValueOnce(new Error('Offline')).mockResolvedValueOnce(page())
    const wrapper = await openRefund()
    expect(wrapper.text()).toContain('admin.users.failedToLoadRefundableRecharges')
    expect(wrapper.get('button[type="submit"]').attributes('disabled')).toBeDefined()
    await wrapper.get('[data-testid="recharges-retry"]').trigger('click'); await flushPromises()
    expect(source(wrapper, 10)).toBeDefined()
  })

  it('ignores a previous refund completion after switching users', async () => {
    const request = pending<unknown>()
    mocks.getRefundableRecharges.mockResolvedValue(page())
    mocks.updateBalance.mockReturnValueOnce(request.promise)
    const wrapper = await openRefund()
    await selectSource(wrapper, 10)
    await wrapper.get('input[type="number"]').setValue('10')
    await wrapper.get('form').trigger('submit')
    await wrapper.setProps({ user: { ...user, id: 2 } }); await flushPromises()
    request.resolve({}); await flushPromises()
    expect(wrapper.emitted('close')).toBeUndefined()
    expect(wrapper.emitted('success')).toBeUndefined()
    expect(mocks.showSuccess).not.toHaveBeenCalled()
  })

  it('retries the page that failed to load', async () => {
    mocks.getRefundableRecharges.mockResolvedValueOnce(page([recharge(10)], 2))
      .mockRejectedValueOnce(new Error('Offline'))
      .mockResolvedValueOnce(page([recharge(20)], 2))
    const wrapper = await openRefund()
    await wrapper.get('[data-testid="recharges-next"]').trigger('click'); await flushPromises()
    await wrapper.get('[data-testid="recharges-retry"]').trigger('click'); await flushPromises()
    expect(mocks.getRefundableRecharges).toHaveBeenLastCalledWith(1, 2, 15)
  })

  it.each(['amount', 'source'])('replaces the request id after editing the %s', async (field) => {
    mocks.getRefundableRecharges.mockResolvedValue(page([recharge(10), recharge(20)]))
    mocks.updateBalance.mockRejectedValue(new Error('Try again'))
    const wrapper = await openRefund()
    await selectSource(wrapper, 10)
    await wrapper.get('input[type="number"]').setValue('10')
    await wrapper.get('form').trigger('submit'); await flushPromises()
    const first = mocks.updateBalance.mock.calls[0][4].refund_request_id
    if (field === 'amount') await wrapper.get('input[type="number"]').setValue('11')
    else await selectSource(wrapper, 20)
    await wrapper.get('form').trigger('submit'); await flushPromises()
    expect(mocks.updateBalance.mock.calls[1][4].refund_request_id).not.toBe(first)
  })

  it.each(['close', 'unmount'])('ignores a late refund error after %s', async (action) => {
    const request = pending<unknown>()
    mocks.getRefundableRecharges.mockResolvedValue(page())
    mocks.updateBalance.mockReturnValueOnce(request.promise)
    const wrapper = await openRefund()
    await selectSource(wrapper, 10)
    await wrapper.get('input[type="number"]').setValue('10')
    await wrapper.get('form').trigger('submit')
    if (action === 'close') {
      const cancel = wrapper.findAll('button').find(button => button.text() === 'common.cancel')!
      await cancel.trigger('click')
    } else wrapper.unmount()
    request.reject(new Error('Late failure')); await flushPromises()
    expect(mocks.showError).not.toHaveBeenCalled()
    expect(mocks.showSuccess).not.toHaveBeenCalled()
    expect(wrapper.emitted('success')).toBeUndefined()
  })

  it('explains a recharge that earned no rebate and allows its refund', async () => {
    mocks.getRefundableRecharges.mockResolvedValue(page([recharge(10, { rebate_status: 'none', rebate_amount: 0 })]))
    const wrapper = await openRefund()
    await selectSource(wrapper, 10)
    await wrapper.get('input[type="number"]').setValue('10')
    expect(wrapper.text()).toContain('admin.users.refundNoRebate')
    expect(wrapper.get('button[type="submit"]').attributes('disabled')).toBeUndefined()
  })
})
