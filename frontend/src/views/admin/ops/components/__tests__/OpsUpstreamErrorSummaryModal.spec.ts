import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount } from '@vue/test-utils'
import { nextTick, ref } from 'vue'
import OpsUpstreamErrorSummaryModal from '../OpsUpstreamErrorSummaryModal.vue'

const { getUpstreamErrorSummary } = vi.hoisted(() => ({ getUpstreamErrorSummary: vi.fn() }))
vi.mock('@vueuse/core', async (original) => ({ ...await original<typeof import('@vueuse/core')>(), useMediaQuery: () => ref(true) }))
vi.mock('@/api/admin/ops', async () => {
  const actual = await vi.importActual<typeof import('@/api/admin/ops')>('@/api/admin/ops')
  return { ...actual, opsAPI: { ...actual.opsAPI, getUpstreamErrorSummary } }
})
vi.mock('vue-i18n', async (importOriginal) => { const actual = await importOriginal<typeof import('vue-i18n')>(); return { ...actual, useI18n: () => ({ t: (key: string, args?: any) => args ? `${key}:${JSON.stringify(args)}` : key }) } })

const DialogStub = { props: ['open', 'title'], template: '<div v-if="open"><h1>{{ title }}</h1><slot /></div>' }
const summary = {
  total_errors: 3, group_count: 1, latest_at: '2026-09-25T01:00:00Z', groups_truncated: false,
  groups: [{ group_id: 1, group_name: 'Group A', error_count: 3, model_count: 1, account_count: 1, latest_at: '2026-09-25T01:00:00Z', total_models: 1, models_truncated: false,
    models: [{ model: 'model-long', error_count: 3, latest_at: '2026-09-25T01:00:00Z', status_codes: { '502': 2, '529': 1 }, total_accounts: 1, accounts_truncated: false,
      accounts: [{ account_id: 2, account_name: 'Account A', error_count: 3, latest_at: '2026-09-25T01:00:00Z', latest_status_code: 529, total_reasons: 2, reasons_truncated: true,
        reasons: [{ message: 'upstream down', error_type: 'upstream', status_code: 502, count: 2, latest_at: '2026-09-25T01:00:00Z', representative_error_id: 77 }] }] }] }]
}
function mountModal(show = true) { return mount(OpsUpstreamErrorSummaryModal, { props: { show, timeRange: '1h' }, global: { stubs: { PDialog: DialogStub } } }) }
function summaryWithRows(rowCount: number) {
  const group = summary.groups[0]
  const model = group.models[0]
  const account = model.accounts[0]
  const reasons = Array.from({ length: rowCount }, (_, index) => ({
    ...account.reasons[0],
    message: `upstream down ${index}`,
    representative_error_id: 100 + index,
    latest_at: new Date(Date.UTC(2026, 8, 25, 1, index, 0)).toISOString()
  }))
  return {
    ...summary,
    total_errors: rowCount,
    groups: [{ ...group, error_count: rowCount, models: [{ ...model, error_count: rowCount, accounts: [{ ...account, error_count: rowCount, total_reasons: rowCount, reasons }] }] }]
  }
}
beforeEach(() => { getUpstreamErrorSummary.mockReset(); getUpstreamErrorSummary.mockResolvedValue(summary) })

describe('OpsUpstreamErrorSummaryModal', () => {
  it('renders a dense table with model, account, reason and status rows', async () => {
    const wrapper = mountModal(); await nextTick(); await nextTick()
    expect(getUpstreamErrorSummary).toHaveBeenCalled()
    expect(wrapper.text()).toContain('Group A')
    expect(wrapper.text()).toContain('Account A')
    expect(wrapper.find('[data-testid=ops-summary-table-0]').exists()).toBe(true)
    const accountToggle = wrapper.find('button[aria-expanded="false"]')
    expect(accountToggle.text()).toContain('Account A')
    expect(wrapper.find('[data-testid=ops-summary-row-77]').exists()).toBe(false)
    await accountToggle.trigger('click')
    expect(wrapper.text()).toContain('model-long'); expect(wrapper.text()).toContain('upstream down'); expect(wrapper.text()).toContain('502'); expect(wrapper.text()).toContain('×2')
    expect(wrapper.find('[data-testid=ops-summary-row-77]').exists()).toBe(true)
    await wrapper.find('button[aria-expanded="true"]').trigger('click')
    expect(wrapper.find('[data-testid=ops-summary-row-77]').exists()).toBe(false)
    await wrapper.find('button[aria-expanded="false"]').trigger('click')
    await wrapper.find('[data-testid=ops-summary-row-77] button').trigger('click')
    expect(wrapper.emitted('openErrorDetail')).toEqual([[77]])
  })
  it('shows error and retries, and supports empty state', async () => {
    getUpstreamErrorSummary.mockRejectedValueOnce(new Error('nope'))
    const wrapper = mountModal(); await nextTick(); await nextTick(); expect(wrapper.text()).toContain('summaryError')
    getUpstreamErrorSummary.mockResolvedValueOnce({ ...summary, total_errors: 0, groups: [] })
    await wrapper.get('[data-action="retry-summary"]').trigger('click'); await nextTick(); await nextTick(); expect(wrapper.text()).toContain('summaryEmpty')
  })
  it('paginates each group with ten latest rows by default', async () => {
    getUpstreamErrorSummary.mockResolvedValueOnce(summaryWithRows(11))
    const wrapper = mountModal(); await nextTick(); await nextTick()
    await wrapper.find('button[aria-expanded="false"]').trigger('click'); await nextTick()
    expect(wrapper.findAll('[data-testid^="ops-summary-row-"]').length).toBe(10)
    expect(wrapper.find('[data-testid="ops-summary-row-110"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="ops-summary-row-100"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="ops-summary-pagination-0"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="ops-summary-pagination-0"]').classes()).toContain('ops-summary-pagination')
    await wrapper.findAll('button[aria-label="pagination.next"]')[0].trigger('click'); await nextTick()
    expect(wrapper.find('[data-testid="ops-summary-row-100"]').exists()).toBe(true)
  })
})
