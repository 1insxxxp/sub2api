import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { ref } from 'vue'
import type { OpsDashboardOverview } from '@/api/admin/ops'
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import OpsDashboardHeader from '../OpsDashboardHeader.vue'
import OpsRequestDetailsModal from '../OpsRequestDetailsModal.vue'
import { resetAccountNameCacheForTests } from '../../utils/accountNameMap'
import { PPagination } from '@/components/passion'
enableAutoUnmount(afterEach)

const { listRequestDetails, listAccounts, copyToClipboard, showWarning, viewport } = vi.hoisted(() => ({
  listRequestDetails: vi.fn(),
  listAccounts: vi.fn(),
  copyToClipboard: vi.fn(),
  showWarning: vi.fn(),
  viewport: { desktop: true },
}))

vi.mock('@vueuse/core', async (importOriginal) => ({ ...await importOriginal<typeof import('@vueuse/core')>(), useMediaQuery: () => ref(viewport.desktop) }))
vi.mock('@/api/admin/ops', () => ({ opsAPI: { listRequestDetails } }))
vi.mock('@/api/admin/accounts', () => ({ accountsAPI: { list: listAccounts } }))
vi.mock('@/api', () => ({ adminAPI: { groups: { getAll: vi.fn().mockResolvedValue([]) } } }))
vi.mock('@/stores', () => ({
  useAppStore: () => ({ showError: vi.fn(), showWarning }),
  useAdminSettingsStore: () => ({ opsRealtimeMonitoringEnabled: false }),
}))
vi.mock('@/composables/useClipboard', () => ({ useClipboard: () => ({ copyToClipboard }) }))
vi.mock('vue-i18n', async (importOriginal) => ({
  ...await importOriginal<typeof import('vue-i18n')>(),
  useI18n: () => ({ t: (key: string) => key }),
}))

async function openDetails(sort: 'duration_desc' | 'ttft_desc') {
  const wrapper = mount(OpsRequestDetailsModal, {
    props: { modelValue: false, timeRange: '1h', preset: { title: 'Details', sort } },
    global: { stubs: { PDialog: { props: ['open'], template: '<div v-if="open"><slot /></div>' } } },
  })
  await wrapper.setProps({ modelValue: true })
  await flushPromises()
  return wrapper
}

describe('Ops request latency details', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    resetAccountNameCacheForTests()
    viewport.desktop = true
    listRequestDetails.mockResolvedValue({
      items: [
        { kind: 'success', created_at: '2026-09-10T00:00:00Z', duration_ms: 12000, first_token_ms: 800, account_id: 101 },
        { kind: 'success', created_at: '2026-09-10T00:00:01Z', duration_ms: 9000, first_token_ms: 0, account_id: 102 },
        { kind: 'success', created_at: '2026-09-10T00:00:02Z', duration_ms: 5000, first_token_ms: null, account_id: 999 },
      ],
      total: 3,
    })
    listAccounts.mockResolvedValue({
      items: [
        { id: 101, name: 'acc-alpha' },
        { id: 102, name: 'acc-beta' },
      ],
      total: 2,
    })
  })

  it('opens the TTFT card with first-token sorting and successful requests', async () => {
    const wrapper = mount(OpsDashboardHeader, {
      props: { overview: {} as OpsDashboardOverview, platform: '', groupId: null, timeRange: '1h', queryMode: 'auto', loading: false, lastUpdated: null },
      global: { stubs: { PDialog: true } },
    })
    await flushPromises()
    await wrapper.get('button[aria-label="admin.ops.ttftLabel"]').trigger('click')
    expect(wrapper.emitted('openRequestDetails')).toEqual([[
      { title: 'admin.ops.ttftLabel', kind: 'success', sort: 'ttft_desc' },
    ]])
    wrapper.unmount()
  })

  it.each([true, false])('shows TTFT rather than total duration (desktop: %s)', async (desktop) => {
    viewport.desktop = desktop
    const wrapper = await openDetails('ttft_desc')
    expect(listRequestDetails).toHaveBeenCalledWith(expect.objectContaining({ sort: 'ttft_desc' }))
    expect(wrapper.text()).toContain('admin.ops.ttftLabel')
    expect(wrapper.text()).toContain('800 ms')
    expect(wrapper.text()).toContain('0 ms')
    expect(wrapper.text()).not.toContain('12000 ms')
    expect(wrapper.text()).not.toContain('9000 ms')
    expect(wrapper.text()).not.toContain('5000 ms')
    if (desktop) expect(wrapper.findAll('tbody tr')[2].findAll('td')[5].text()).toBe('-')
    else expect(wrapper.findAll('dl > div').filter(row => row.get('dt').text() === 'admin.ops.ttftLabel')[2].get('dd').text()).toBe('-')
    wrapper.unmount()
  })

  it('shows account names with id fallback in the account column', async () => {
    const wrapper = await openDetails('ttft_desc')
    expect(wrapper.text()).toContain('admin.ops.requestDetails.table.account')
    const accountCells = wrapper.findAll('tbody tr').map(tr => tr.findAll('td')[4].text())
    expect(accountCells).toEqual(['acc-alpha', 'acc-beta', '#999'])
    // 999 不在账号映射里，应触发一次强制刷新重建缓存
    expect(listAccounts).toHaveBeenCalledTimes(2)
    wrapper.unmount()
  })

  it('keeps total duration for duration details', async () => {
    const wrapper = await openDetails('duration_desc')
    expect(listRequestDetails).toHaveBeenCalledWith(expect.objectContaining({ sort: 'duration_desc' }))
    expect(wrapper.text()).toContain('admin.ops.requestDetails.table.duration')
    expect(wrapper.text()).toContain('12000 ms')
    expect(wrapper.text()).not.toContain('800 ms')
    wrapper.unmount()
  })

  it('keeps rows after a same-query refresh failure and retries inline', async () => {
    const wrapper = await openDetails('duration_desc')
    listRequestDetails.mockRejectedValueOnce(new Error('offline'))
    await (wrapper.vm as unknown as { fetchData: () => Promise<void> }).fetchData()
    expect(wrapper.findAll('tbody tr')).toHaveLength(3)
    expect(wrapper.get('.p-alert').text()).toContain('offline')
    await wrapper.get('.p-alert button').trigger('click')
    await flushPromises()
    expect(wrapper.find('.p-alert').exists()).toBe(false)
  })

  it('discards stale responses after filters change or the dialog closes', async () => {
    let resolve!: (value: object) => void
    const pending = new Promise<object>(done => { resolve = done })
    const wrapper = await openDetails('duration_desc')
    listRequestDetails.mockReturnValueOnce(pending)
    const refresh = (wrapper.vm as unknown as { fetchData: () => Promise<void> }).fetchData()
    listRequestDetails.mockResolvedValueOnce({ items: [{ kind: 'success', model: 'current', account_id: null }], total: 1 })
    await wrapper.setProps({ platform: 'gemini', groupId: 12 })
    await flushPromises()
    resolve({ items: [{ kind: 'success', model: 'stale' }], total: 1 })
    await refresh
    expect(wrapper.text()).toContain('current')
    expect(wrapper.text()).not.toContain('stale')
    let closeResolve!: (value: object) => void
    listRequestDetails.mockReturnValueOnce(new Promise(done => { closeResolve = done }))
    const last = (wrapper.vm as unknown as { fetchData: () => Promise<void> }).fetchData()
    await wrapper.setProps({ modelValue: false })
    closeResolve({ items: [{ kind: 'success', model: 'closed' }], total: 1 })
    await last
    expect((wrapper.vm as unknown as { items: Array<{ model: string }> }).items[0].model).toBe('current')
  })

  it('preserves the page on return from error detail and refreshes changed scopes', async () => {
    const wrapper = await openDetails('duration_desc')
    listRequestDetails.mockResolvedValue({ items: [{ kind: 'error', error_id: 7, request_id: 'request-7' }], total: 30 })
    wrapper.findComponent(PPagination).vm.$emit('update:page', 2)
    await flushPromises()
    expect(listRequestDetails).toHaveBeenLastCalledWith(expect.objectContaining({ page: 2 }))
    await wrapper.get('tbody button[data-size="compact"]').trigger('click')
    expect(wrapper.emitted('openErrorDetail')).toEqual([[7]])
    await wrapper.setProps({ modelValue: false, resumeState: true })
    const calls = listRequestDetails.mock.calls.length
    await wrapper.setProps({ modelValue: true })
    await flushPromises()
    expect(listRequestDetails).toHaveBeenCalledTimes(calls)
    expect(wrapper.findComponent(PPagination).props('page')).toBe(2)
    await wrapper.setProps({ modelValue: false })
    await wrapper.setProps({ modelValue: true, groupId: 15 })
    await flushPromises()
    expect(listRequestDetails).toHaveBeenLastCalledWith(expect.objectContaining({ page: 1, group_id: 15 }))
  })

  it('keeps account ID fallbacks after a failed name lookup and retries without refetching rows', async () => {
    listAccounts.mockRejectedValueOnce(new Error('names unavailable'))
    const wrapper = await openDetails('duration_desc')
    expect(wrapper.text()).toContain('#101')
    expect(wrapper.get('.p-alert[data-tone="warning"]').text()).toContain('admin.ops.requestDetails.accountNamesFailed')
    const calls = listRequestDetails.mock.calls.length
    await wrapper.get('.p-alert[data-tone="warning"] button').trigger('click')
    await flushPromises()
    expect(listRequestDetails).toHaveBeenCalledTimes(calls)
    expect(wrapper.text()).toContain('acc-alpha')
    expect(wrapper.find('.p-alert').exists()).toBe(false)
  })

  it('copies the request ID without altering it', async () => {
    copyToClipboard.mockResolvedValueOnce(true)
    listRequestDetails.mockResolvedValueOnce({ items: [{ kind: 'success', request_id: 'fixture-exact-id' }], total: 1 })
    const wrapper = await openDetails('duration_desc')
    await wrapper.get('button[aria-label="admin.ops.requestDetails.copy"]').trigger('click')
    expect(copyToClipboard).toHaveBeenCalledWith('fixture-exact-id', 'admin.ops.requestDetails.requestIdCopied')
  })

  it('reports a failed copy without changing request data', async () => {
    copyToClipboard.mockResolvedValueOnce(false)
    listRequestDetails.mockResolvedValueOnce({ items: [{ kind: 'success', request_id: 'fixture-copy-failed' }], total: 1 })
    const wrapper = await openDetails('duration_desc')
    await wrapper.get('button[aria-label="admin.ops.requestDetails.copy"]').trigger('click')
    await flushPromises()
    expect(showWarning).toHaveBeenCalledWith('admin.ops.requestDetails.copyFailed')
    expect(wrapper.text()).toContain('fixture-copy-failed')
  })

  it('loads an initially open dialog with its complete query and resets the page when resized', async () => {
    const wrapper = mount(OpsRequestDetailsModal, {
      props: { modelValue: true, timeRange: '1h', platform: 'gemini', groupId: 12,
        preset: { title: 'Details', kind: 'error', sort: 'duration_desc', min_duration_ms: 0, max_duration_ms: 10000 } },
      global: { stubs: { PDialog: { props: ['open'], template: '<div v-if="open"><slot /></div>' } } },
    })
    await flushPromises()
    expect(listRequestDetails).toHaveBeenLastCalledWith(expect.objectContaining({
      page: 1, page_size: 10, platform: 'gemini', group_id: 12,
      kind: 'error', sort: 'duration_desc', min_duration_ms: 0, max_duration_ms: 10000,
    }))
    wrapper.findComponent(PPagination).vm.$emit('update:pageSize', 20)
    await flushPromises()
    expect(listRequestDetails).toHaveBeenLastCalledWith(expect.objectContaining({ page: 1, page_size: 20 }))
  })
})
