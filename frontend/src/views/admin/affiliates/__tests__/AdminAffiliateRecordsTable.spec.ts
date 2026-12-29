import { flushPromises, mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'

import AdminAffiliateRecordsTable from '../AdminAffiliateRecordsTable.vue'

const { listInviteRecords, listRebateRecords, listTransferRecords, getUserOverview } = vi.hoisted(() => ({
  listInviteRecords: vi.fn(),
  listRebateRecords: vi.fn(),
  listTransferRecords: vi.fn(),
  getUserOverview: vi.fn(),
}))

vi.mock('@/api/admin/affiliates', () => {
  const affiliatesAPI = { listInviteRecords, listRebateRecords, listTransferRecords, getUserOverview }
  return { affiliatesAPI, default: affiliatesAPI }
})

vi.mock('@/stores/app', () => ({
  useAppStore: () => ({ showError: vi.fn(), showSuccess: vi.fn() }),
}))

vi.mock('vue-i18n', async (importOriginal) => {
  const actual = await importOriginal<typeof import('vue-i18n')>()
  return {
    ...actual,
    useI18n: () => ({
      t: (key: string) => key,
    }),
  }
})

const TablePageLayoutStub = {
  template: '<div><slot name="filters" /><slot name="table" /><slot name="pagination" /></div>',
}

const PDataTableStub = {
  props: ['columns', 'rows', 'caption'],
  template: `
    <table>
      <tr v-for="(row, index) in rows" :key="index" :data-test="'row-' + index">
        <td v-for="column in columns" :key="column.key" :data-test="'cell-' + column.key">
          <slot :name="'cell-' + column.key" :row="row" :value="row[column.key]" :mobile="false" />
        </td>
      </tr>
    </table>
  `,
}

const PDialogStub = {
  props: ['open'],
  template: '<div v-if="open" data-test="user-overview-dialog"><slot /></div>',
}

const WithdrawDialogStub = {
  name: 'AffiliateOfflineWithdrawDialog',
  props: ['show'],
  emits: ['close', 'success'],
  template: '<div data-test="withdraw-dialog" :data-show="String(show)" />',
}

function mountTable(type: 'invites' | 'rebates' | 'transfers') {
  return mount(AdminAffiliateRecordsTable, {
    props: { type },
    global: {
      stubs: {
        AppLayout: { template: '<main><slot /></main>' },
        TablePageLayout: TablePageLayoutStub,
        PDataTable: PDataTableStub,
        Pagination: true,
        Icon: true,
        OrderStatusBadge: true,
        PDialog: PDialogStub,
        AffiliateOfflineWithdrawDialog: WithdrawDialogStub,
      },
    },
  })
}

function page<T>(items: T[]) {
  return { items, total: items.length, page: 1, page_size: 20, pages: 1 }
}

describe('AdminAffiliateRecordsTable', () => {
  beforeEach(() => {
    vi.resetAllMocks()
    localStorage.clear()
  })

  it('retries the current query without showing an empty record list as the error', async () => {
    listInviteRecords.mockRejectedValueOnce(new Error('offline')).mockResolvedValueOnce(page([]))
    const wrapper = mountTable('invites')
    await flushPromises()
    expect(wrapper.find('.p-empty').exists()).toBe(false)
    await wrapper.get('.p-error-state button').trigger('click')
    await flushPromises()
    expect(listInviteRecords).toHaveBeenCalledTimes(2)
    expect(wrapper.find('.p-error-state').exists()).toBe(false)
    wrapper.unmount()
  })

  it('does not replace the latest result with an earlier response', async () => {
    let finish!: (value: unknown) => void
    listTransferRecords.mockReturnValueOnce(new Promise(resolve => { finish = resolve }))
      .mockResolvedValueOnce(page([{ user_id: 3, email: 'recent@example.invalid', amount: 25 }]))
    const wrapper = mountTable('transfers')
    const input = wrapper.get('input[type="search"]')
    await input.setValue('recent')
    await input.trigger('keydown', { key: 'Enter' })
    await flushPromises()
    finish(page([]))
    await flushPromises()
    expect(wrapper.get('[data-test="cell-amount"]').text()).toContain('25.00')
    expect(listTransferRecords).toHaveBeenLastCalledWith(expect.objectContaining({ search: 'recent', page: 1 }))
    wrapper.unmount()
  })

  it('keeps remote sorting and the existing per-list preference key', async () => {
    listTransferRecords.mockResolvedValue(page([]))
    const wrapper = mountTable('transfers')
    await flushPromises()

    wrapper.findComponent(PDataTableStub).vm.$emit('update:sort', { key: 'amount', direction: 'asc' })
    await flushPromises()

    expect(listTransferRecords).toHaveBeenLastCalledWith(expect.objectContaining({
      sort_by: 'amount',
      sort_order: 'asc',
      page: 1,
    }))
    expect(localStorage.getItem('admin-affiliate-transfers-table-sort')).toBe('{"key":"amount","order":"asc"}')
    wrapper.unmount()
  })

  it('identifies rebate clawbacks in the order rebate records', async () => {
    listRebateRecords.mockResolvedValue(page([{
      order_id: 123, out_trade_no: 'test-order', inviter_id: 1,
      inviter_email: 'inviter@example.com', inviter_username: 'inviter',
      invitee_id: 2, invitee_email: 'invitee@example.com', invitee_username: 'invitee',
      order_amount: 100, pay_amount: 100, rebate_amount: -7,
      payment_type: '', order_status: 'REFUNDED', created_at: '2026-09-17T08:00:00Z',
    }]))
    const wrapper = mountTable('rebates')
    await flushPromises()
    const row = wrapper.get('[data-test="row-0"]')
    expect(row.get('[data-test="cell-order"]').text()).toContain('#123')
    expect(row.get('[data-test="cell-rebate_amount"]').text()).toContain('admin.affiliates.records.refundClawback')
    expect(row.get('[data-test="cell-rebate_amount"]').text()).toContain('-')
  })

  it('renders non-order rebate accruals with empty order fields', async () => {
    listRebateRecords.mockResolvedValue(page([
      {
        order_id: null,
        out_trade_no: '',
        inviter_id: 1,
        inviter_email: 'inviter@example.com',
        inviter_username: 'inviter',
        invitee_id: 2,
        invitee_email: 'invitee@example.com',
        invitee_username: 'invitee',
        order_amount: null,
        pay_amount: null,
        rebate_amount: 2,
        payment_type: '',
        order_status: '',
        created_at: '2026-09-17T08:00:00Z',
      },
    ]))

    const wrapper = mountTable('rebates')
    await flushPromises()

    const row = wrapper.get('[data-test="row-0"]')
    expect(row.get('[data-test="cell-order"]').text()).toBe('-')
    expect(row.get('[data-test="cell-order_amount"]').text()).toBe('-')
    expect(row.get('[data-test="cell-pay_amount"]').text()).toBe('-')
    expect(row.get('[data-test="cell-payment_type"]').text()).toBe('-')
    expect(row.get('[data-test="cell-order_status"]').text()).toBe('-')
    expect(row.get('[data-test="cell-rebate_amount"]').text()).toBe('$2.00')
    expect(wrapper.find('[data-test="affiliate-withdraw-open"]').exists()).toBe(false)
  })

  it('lists offline withdrawals next to balance transfers with their type', async () => {
    listTransferRecords.mockResolvedValue(page([
      {
        ledger_id: 11,
        action: 'withdraw',
        user_id: 42,
        user_email: 'inviter@example.com',
        username: 'inviter',
        amount: 12.5,
        balance_after: 5.5,
        available_quota_after: 7.5,
        frozen_quota_after: 0,
        history_quota_after: 30,
        snapshot_available: true,
        created_at: '2026-09-17T08:00:00Z',
      },
      {
        ledger_id: 10,
        action: 'transfer',
        user_id: 42,
        user_email: 'inviter@example.com',
        username: 'inviter',
        amount: 3,
        balance_after: 5.5,
        available_quota_after: 20,
        frozen_quota_after: 0,
        history_quota_after: 30,
        snapshot_available: true,
        created_at: '2026-09-16T08:00:00Z',
      },
    ]))

    const wrapper = mountTable('transfers')
    await flushPromises()

    const withdrawRow = wrapper.get('[data-test="row-0"]')
    expect(withdrawRow.get('[data-test="cell-action"]').text()).toBe('admin.affiliates.outflowTypes.withdraw')
    expect(withdrawRow.get('[data-test="cell-amount"]').text()).toBe('$12.50')

    const transferRow = wrapper.get('[data-test="row-1"]')
    expect(transferRow.get('[data-test="cell-action"]').text()).toBe('admin.affiliates.outflowTypes.transfer')
  })

  it('opens the offline withdrawal dialog and reloads the first page after recording', async () => {
    listTransferRecords.mockResolvedValue(page([]))

    const wrapper = mountTable('transfers')
    await flushPromises()
    expect(listTransferRecords).toHaveBeenCalledTimes(1)

    const button = wrapper.get('[data-test="affiliate-withdraw-open"]')
    expect(button.text()).toBe('admin.affiliates.withdraw.button')
    await button.trigger('click')
    expect(wrapper.get('[data-test="withdraw-dialog"]').attributes('data-show')).toBe('true')

    wrapper.findComponent(WithdrawDialogStub).vm.$emit('success', { ledger_id: 12 })
    await flushPromises()

    expect(wrapper.get('[data-test="withdraw-dialog"]').attributes('data-show')).toBe('false')
    expect(listTransferRecords).toHaveBeenCalledTimes(2)
    expect(listTransferRecords.mock.calls[1][0]).toMatchObject({ page: 1 })
  })
})
