import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { ref } from 'vue'
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import OpsUpstreamErrorSummaryModal from '../OpsUpstreamErrorSummaryModal.vue'
import OpsSlaErrorSummaryModal from '../OpsSlaErrorSummaryModal.vue'
import { PPagination } from '@/components/passion'
import type { OpsUpstreamErrorSummary } from '@/api/admin/ops'

enableAutoUnmount(afterEach)
const { upstream, sla, viewport } = vi.hoisted(() => ({ upstream: vi.fn(), sla: vi.fn(), viewport: { desktop: true } }))
vi.mock('@/api/admin/ops', () => ({ opsAPI: { getUpstreamErrorSummary: upstream, getSLAErrorSummary: sla } }))
vi.mock('@vueuse/core', async (original) => ({ ...await original<typeof import('@vueuse/core')>(), useMediaQuery: () => ref(viewport.desktop) }))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string, values?: Record<string, unknown>) => values ? `${key} ${JSON.stringify(values)}` : key }) }))
const DialogStub = { props: ['show', 'open', 'title'], template: '<div v-if="show || open"><h2>{{ title }}</h2><slot /></div>' }

function fixture(): OpsUpstreamErrorSummary {
  return {
    total_errors: 22, group_count: 1, latest_at: '2026-12-21T10:00:00Z', groups_truncated: false,
    groups: [{ group_id: 12, group_name: 'Group A', error_count: 22, model_count: 1, account_count: 1,
      latest_at: '2026-12-21T10:00:00Z', total_models: 1, models_truncated: false,
      models: [{ model: 'model-long', error_count: 22, latest_at: '2026-12-21T10:00:00Z', status_codes: { '502': 22 },
        total_accounts: 1, accounts_truncated: false, accounts: [{ account_id: 6, account_name: 'Channel A', error_count: 22,
          latest_at: '2026-12-21T10:00:00Z', latest_status_code: 502, total_reasons: 11, reasons_truncated: false,
          reasons: Array.from({ length: 11 }, (_, index) => ({ message: `reason-${index}`, error_type: 'upstream',
            status_code: 502, count: 2, latest_at: new Date(Date.UTC(2026, 11, 21, 9, index)).toISOString(),
            representative_error_id: index + 100, user_id: 42, user_email: 'fixture@example.invalid' })) }] }] }],
  }
}

const variants = [
  { name: 'upstream', component: OpsUpstreamErrorSummaryModal, query: upstream, other: sla, prefix: 'ops-summary', label: 'summary' },
  { name: 'SLA', component: OpsSlaErrorSummaryModal, query: sla, other: upstream, prefix: 'ops-sla-summary', label: 'slaSummary' },
]

describe.each(variants)('$name summary behavior', ({ component, query, other, prefix, label }) => {
  function open(props = {}) {
    return mount(component, { props: { show: true, timeRange: '1h', ...props },
      global: { stubs: { BaseDialog: DialogStub, PDialog: DialogStub } } })
  }
  beforeEach(() => {
    viewport.desktop = true
    upstream.mockReset().mockResolvedValue(fixture())
    sla.mockReset().mockResolvedValue(fixture())
  })

  it('loads only its endpoint and forwards all active filters without list pagination', async () => {
    const wrapper = open({ timeRange: 'custom', customStartTime: '2026-12-21T09:00:00Z', customEndTime: '2026-12-21T10:00:00Z',
      platform: 'gemini', groupId: 12, filters: { page: 3, page_size: 50, q: 'query', status_codes: '502', phase: 'forward' } })
    await flushPromises()
    expect(query).toHaveBeenCalledTimes(1)
    expect(query).toHaveBeenCalledWith({ start_time: '2026-12-21T09:00:00Z', end_time: '2026-12-21T10:00:00Z',
      platform: 'gemini', group_id: 12, q: 'query', status_codes: '502', phase: 'forward' })
    expect(other).not.toHaveBeenCalled()
    expect(wrapper.text()).toContain('Group A')
  })

  it('retains the matching summary and expanded page after refresh failure', async () => {
    const wrapper = open()
    await flushPromises()
    wrapper.getComponent(PPagination).vm.$emit('update:page', 2)
    await flushPromises()
    await wrapper.get('button[aria-expanded="false"]').trigger('click')
    query.mockRejectedValueOnce(new Error('offline'))
    await wrapper.get('button[aria-label="common.refresh"]').trigger('click')
    await flushPromises()
    expect(wrapper.find('.p-alert[data-tone="danger"]').exists()).toBe(true)
    expect(wrapper.find(`[data-testid="${prefix}-row-100"]`).exists()).toBe(true)
    expect(wrapper.text()).toContain('Group A')
    await wrapper.get('[data-action="retry-summary"]').trigger('click')
    await flushPromises()
    expect(wrapper.find('.p-alert[data-tone="danger"]').exists()).toBe(false)
    expect(query).toHaveBeenCalledTimes(3)
  })

  it('ignores responses from an earlier filter query', async () => {
    let resolveOld!: (value: OpsUpstreamErrorSummary) => void
    query.mockImplementationOnce(() => new Promise(resolve => { resolveOld = resolve }))
    const wrapper = open()
    await wrapper.setProps({ groupId: 9 })
    await flushPromises()
    resolveOld({ ...fixture(), groups: [{ ...fixture().groups[0], group_name: 'Stale group' }] })
    await flushPromises()
    expect(wrapper.text()).toContain('Group A')
    expect(wrapper.text()).not.toContain('Stale group')
  })

  it('discards an in-flight response after close and reloads on reopening', async () => {
    let resolveOld!: (value: OpsUpstreamErrorSummary) => void
    query.mockImplementationOnce(() => new Promise(resolve => { resolveOld = resolve }))
    const wrapper = open()
    await wrapper.setProps({ show: false })
    await wrapper.setProps({ show: true })
    await flushPromises()
    resolveOld({ ...fixture(), groups: [{ ...fixture().groups[0], group_name: 'Closed group' }] })
    await flushPromises()
    expect(wrapper.text()).not.toContain('Closed group')
    expect(query).toHaveBeenCalledTimes(2)
  })

  it('clears the previous data if loading a different query fails', async () => {
    const wrapper = open()
    await flushPromises()
    query.mockRejectedValueOnce(new Error('offline'))
    await wrapper.setProps({ platform: 'openai' })
    await flushPromises()
    expect(wrapper.text()).toContain(`admin.ops.errorDetails.${label}Error`)
    expect(wrapper.text()).not.toContain('Group A')
  })

  it('renders mobile records with all fields and preserves the representative error id', async () => {
    viewport.desktop = false
    const wrapper = open()
    await flushPromises()
    expect(wrapper.find('table').exists()).toBe(false)
    await wrapper.get('button[aria-expanded="false"]').trigger('click')
    expect(wrapper.findAll('.p-record')).toHaveLength(10)
    const row = wrapper.get(`[data-testid="${prefix}-row-110"]`)
    expect(row.text()).toContain('model-long')
    expect(row.text()).toContain('fixture@example.invalid')
    expect(row.text()).toContain('reason-10')
    expect(row.text()).toContain('502')
    await row.get('button').trigger('click')
    expect(wrapper.emitted('openErrorDetail')).toEqual([[110]])
  })

  it('shows top-level, model, account and reason truncation notices', async () => {
    const data = fixture()
    data.groups_truncated = true
    data.groups[0].models_truncated = true
    data.groups[0].total_models = 9
    data.groups[0].models[0].accounts_truncated = true
    data.groups[0].models[0].total_accounts = 8
    data.groups[0].models[0].accounts[0].reasons_truncated = true
    data.groups[0].models[0].accounts[0].total_reasons = 30
    query.mockResolvedValueOnce(data)
    const wrapper = open()
    await flushPromises()
    expect(wrapper.text()).toContain(`admin.ops.errorDetails.${label}Truncated`)
    expect(wrapper.text()).toContain(`admin.ops.errorDetails.${label}NestedTruncated`)
    expect(wrapper.text()).toContain('admin.ops.errorDetails.summaryAccountsTruncated')
    expect(wrapper.text()).toContain('admin.ops.errorDetails.summaryReasonsTruncated')
  })

  it('does not fetch while hidden', async () => {
    open({ show: false })
    await flushPromises()
    expect(query).not.toHaveBeenCalled()
  })

  it('paginates each group independently', async () => {
    const data = fixture()
    data.groups.push({ ...structuredClone(data.groups[0]), group_id: 13, group_name: 'Group B' })
    data.group_count = 2
    query.mockResolvedValueOnce(data)
    const wrapper = open()
    await flushPromises()
    const pagers = wrapper.findAllComponents(PPagination)
    pagers[0].vm.$emit('update:page', 2)
    await flushPromises()
    expect(pagers[0].props('page')).toBe(2)
    expect(pagers[1].props('page')).toBe(1)
    expect(query).toHaveBeenCalledTimes(1)
  })

  it('shows missing identities and empty summaries without inventing data', async () => {
    const data = fixture()
    const reason = data.groups[0].models[0].accounts[0].reasons[10]
    reason.user_email = ''
    reason.user_id = null
    data.groups[0].models[0].accounts[0].account_name = ''
    query.mockResolvedValueOnce(data)
    const wrapper = open()
    await flushPromises()
    await wrapper.get('button[aria-expanded="false"]').trigger('click')
    expect(wrapper.text()).toContain('common.unknown')
    expect(wrapper.get(`[data-testid="${prefix}-row-110"]`).text()).toContain('common.noData')
    query.mockResolvedValueOnce({ ...fixture(), total_errors: 0, group_count: 0, groups: [] })
    await wrapper.get('button[aria-label="common.refresh"]').trigger('click')
    await flushPromises()
    expect(wrapper.text()).toContain(`admin.ops.errorDetails.${label}Empty`)
    expect(wrapper.find(`[data-testid="${prefix}-group-0"]`).exists()).toBe(false)
  })
})
