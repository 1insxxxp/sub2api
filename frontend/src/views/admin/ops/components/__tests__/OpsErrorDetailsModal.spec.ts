import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import { PSelect } from '@/components/passion'
import OpsErrorDetailsModal from '../OpsErrorDetailsModal.vue'
import OpsErrorLogTable from '../OpsErrorLogTable.vue'

enableAutoUnmount(afterEach)
const { listRequestErrors, listUpstreamErrors } = vi.hoisted(() => ({ listRequestErrors: vi.fn(), listUpstreamErrors: vi.fn() }))
vi.mock('vue-i18n', async (importOriginal) => ({
  ...await importOriginal<typeof import('vue-i18n')>(), useI18n: () => ({ t: (key: string) => key }),
}))
vi.mock('@/api/admin/ops', () => ({ opsAPI: { listRequestErrors, listUpstreamErrors } }))

function render(props = {}) {
  return mount(OpsErrorDetailsModal, {
    props: { show: true, timeRange: '1h', errorType: 'request', ...props },
    global: { stubs: {
      PDialog: { props: ['open'], template: '<div v-if="open"><slot /></div>' },
      OpsErrorLogTable: { props: ['rows', 'total', 'page', 'pageSize', 'loading'],
        template: '<div><span v-for="row in rows" :key="row.id">{{ row.message }}</span></div>' },
    } },
  })
}
function pending() {
  let resolve!: (result: object) => void
  const promise = new Promise<object>(done => { resolve = done })
  return { promise, resolve }
}
beforeEach(() => {
  vi.clearAllMocks()
  listRequestErrors.mockResolvedValue({ items: [{ id: 1, message: 'request fixture' }], total: 40 })
  listUpstreamErrors.mockResolvedValue({ items: [{ id: 2, message: 'upstream fixture' }], total: 30 })
})
afterEach(() => vi.useRealTimers())

describe('Ops error list filters and loading', () => {
  it('loads an initially open dialog without adding a second group-summary command', async () => {
    const wrapper = render({ errorType: 'upstream' })
    await flushPromises()
    expect(listUpstreamErrors).toHaveBeenCalledTimes(1)
    expect(listUpstreamErrors).toHaveBeenCalledWith(expect.objectContaining({ phase: 'upstream', page: 1, page_size: 10 }))
    expect(wrapper.text()).toContain('upstream fixture')
    expect(wrapper.findAll('button').some(button => button.text().includes('summaryButton'))).toBe(false)
  })

  it('preserves scope, status, owner, phase, view and trimmed search parameters', async () => {
    vi.useFakeTimers()
    const wrapper = render({ timeRange: 'custom', customStartTime: '2026-12-21T01:00:00Z',
      customEndTime: '2026-12-21T02:00:00Z', platform: 'gemini', groupId: 12 })
    await flushPromises()
    const selects = wrapper.findAllComponents(PSelect)
    for (const [index, value] of ['other', 'auth', 'client', 'excluded'].entries()) selects[index].vm.$emit('update:modelValue', value)
    await wrapper.get('input').setValue('  fixture-id  ')
    await vi.advanceTimersByTimeAsync(350)
    await flushPromises()
    const params = listRequestErrors.mock.calls.at(-1)?.[0]
    expect(params).toMatchObject({ page: 1, start_time: '2026-12-21T01:00:00Z', end_time: '2026-12-21T02:00:00Z',
      platform: 'gemini', group_id: 12, status_codes_other: '1', phase: 'auth', error_owner: 'client',
      view: 'excluded', q: 'fixture-id', sort_by: 'created_at', sort_order: 'desc' })
    expect(params).not.toHaveProperty('time_range')
  })

  it('debounces search and cancels a queued search when closing', async () => {
    vi.useFakeTimers()
    const wrapper = render()
    await flushPromises()
    await wrapper.get('input').setValue('one')
    await wrapper.get('input').setValue('two')
    await vi.advanceTimersByTimeAsync(349)
    expect(listRequestErrors).toHaveBeenCalledTimes(1)
    await vi.advanceTimersByTimeAsync(1)
    expect(listRequestErrors).toHaveBeenCalledTimes(2)
    expect(listRequestErrors).toHaveBeenLastCalledWith(expect.objectContaining({ q: 'two' }))
    await wrapper.get('input').setValue('closed')
    await wrapper.setProps({ show: false })
    await vi.advanceTimersByTimeAsync(350)
    expect(listRequestErrors).toHaveBeenCalledTimes(2)
  })

  it('keeps matching rows on refresh failure with an inline retry', async () => {
    const wrapper = render()
    await flushPromises()
    listRequestErrors.mockRejectedValueOnce(new Error('fixture offline'))
    await wrapper.get('button[aria-label="common.refresh"]').trigger('click')
    await flushPromises()
    expect(wrapper.text()).toContain('request fixture')
    expect(wrapper.get('.p-alert').text()).toContain('fixture offline')
    await wrapper.get('.p-alert button').trigger('click')
    await flushPromises()
    expect(wrapper.find('.p-alert').exists()).toBe(false)
  })

  it('ignores an older response when scope changes and clears mismatched rows on failure', async () => {
    const wrapper = render()
    await flushPromises()
    const stale = pending()
    listRequestErrors.mockReturnValueOnce(stale.promise)
    await wrapper.get('button[aria-label="common.refresh"]').trigger('click')
    listRequestErrors.mockRejectedValueOnce(new Error('new scope offline'))
    await wrapper.setProps({ groupId: 12 })
    await flushPromises()
    stale.resolve({ items: [{ id: 8, message: 'stale fixture' }], total: 1 })
    await flushPromises()
    expect(wrapper.text()).not.toContain('stale fixture')
    expect(wrapper.text()).not.toContain('request fixture')
    expect(wrapper.text()).toContain('new scope offline')
  })

  it('ignores a response arriving after close', async () => {
    const wrapper = render()
    await flushPromises()
    const stale = pending()
    listRequestErrors.mockReturnValueOnce(stale.promise)
    await wrapper.get('button[aria-label="common.refresh"]').trigger('click')
    await wrapper.setProps({ show: false })
    stale.resolve({ items: [{ id: 8, message: 'closed fixture' }], total: 1 })
    await flushPromises()
    expect((wrapper.vm as unknown as { rows: Array<{ message: string }> }).rows[0].message).toBe('request fixture')
  })

  it('keeps pagination when returning from a detail and reloads a changed scope', async () => {
    const wrapper = render()
    await flushPromises()
    wrapper.findComponent(OpsErrorLogTable).vm.$emit('update:page', 2)
    await flushPromises()
    expect(listRequestErrors).toHaveBeenLastCalledWith(expect.objectContaining({ page: 2 }))
    await wrapper.setProps({ show: false, resumeState: true })
    const calls = listRequestErrors.mock.calls.length
    await wrapper.setProps({ show: true })
    await flushPromises()
    expect(listRequestErrors).toHaveBeenCalledTimes(calls)
    expect(wrapper.findComponent(OpsErrorLogTable).props('page')).toBe(2)
    await wrapper.setProps({ show: false })
    await wrapper.setProps({ show: true, groupId: 19 })
    await flushPromises()
    expect(listRequestErrors).toHaveBeenLastCalledWith(expect.objectContaining({ page: 1, group_id: 19 }))
  })

  it('sends a single request for page-size changes, sorting and reset', async () => {
    const wrapper = render()
    await flushPromises()
    const table = wrapper.findComponent(OpsErrorLogTable)
    table.vm.$emit('update:page', 2)
    await flushPromises()
    listRequestErrors.mockClear()
    table.vm.$emit('update:pageSize', 20)
    await flushPromises()
    expect(listRequestErrors).toHaveBeenCalledTimes(1)
    expect(listRequestErrors).toHaveBeenLastCalledWith(expect.objectContaining({ page: 1, page_size: 20 }))
    table.vm.$emit('sort', 'status_code', 'asc')
    await flushPromises()
    expect(listRequestErrors).toHaveBeenLastCalledWith(expect.objectContaining({ sort_by: 'status_code', sort_order: 'asc' }))
    listRequestErrors.mockClear()
    await wrapper.get('button[data-action="reset-filters"]').trigger('click')
    await flushPromises()
    expect(listRequestErrors).toHaveBeenCalledTimes(1)
  })

  it('switches the error endpoint and default phase when the error type changes', async () => {
    const wrapper = render()
    await flushPromises()
    await wrapper.setProps({ errorType: 'upstream' })
    await flushPromises()
    expect(listUpstreamErrors).toHaveBeenCalledWith(expect.objectContaining({ phase: 'upstream' }))
    expect(wrapper.text()).toContain('upstream fixture')
  })
})
