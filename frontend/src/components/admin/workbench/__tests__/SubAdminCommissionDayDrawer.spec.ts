import { afterEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import SubAdminCommissionDayDrawer from '../SubAdminCommissionDayDrawer.vue'
import '@/views/user/__tests__/nativeDialog'
const { getWorkbenchDayGroups, getWorkbenchDayGroupLogs } = vi.hoisted(() => ({ getWorkbenchDayGroups: vi.fn(), getWorkbenchDayGroupLogs: vi.fn() }))
vi.mock('@/api/admin', () => ({ adminAPI: { subAdminCommission: { getWorkbenchDayGroups, getWorkbenchDayGroupLogs } } }))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))
const group = (id: number) => ({ group_id: id, group_name: `Group ${id}`, requests: 2, total_tokens: 1500, actual_cost: 12, commission_amount: 1.44 })
const wrappers: Array<ReturnType<typeof mount>> = []
const create = () => {
  const wrapper = mount(SubAdminCommissionDayDrawer, { props: { date: '2026-10-18', day: null }, global: { stubs: { Icon: true, Transition: true } } })
  wrappers.push(wrapper)
  return wrapper
}
function deferred<T>() {
  let resolve!: (value: T) => void
  let reject!: (reason: Error) => void
  const promise = new Promise<T>((done, fail) => { resolve = done; reject = fail })
  return { promise, resolve, reject }
}
afterEach(() => { wrappers.splice(0).forEach((wrapper) => wrapper.unmount()); vi.clearAllMocks() })
describe('commission day summary', () => {
  it('retries only the selected day after an unavailable response', async () => {
    getWorkbenchDayGroups.mockRejectedValueOnce(new Error('unavailable')).mockResolvedValueOnce([group(7)])
    const wrapper = create()
    await flushPromises()
    await wrapper.get('dialog[open] [role=alert] button').trigger('click')
    await flushPromises()
    expect(getWorkbenchDayGroups).toHaveBeenLastCalledWith('2026-10-18')
    expect(wrapper.get('[data-test="commission-day-group-7-amounts"]').text()).toContain('$1.44')
    expect(getWorkbenchDayGroupLogs).not.toHaveBeenCalled()
  })
  it('limits date details to the selected group without loading request logs', async () => {
    getWorkbenchDayGroups.mockResolvedValueOnce([group(3), group(4)])
    const wrapper = create()
    await wrapper.setProps({ groupId: 3 })
    await flushPromises()

    expect(wrapper.find('[data-test="commission-day-group-3"]').exists()).toBe(true)
    expect(wrapper.find('[data-test="commission-day-group-4"]').exists()).toBe(false)
    await wrapper.setProps({ groupId: 4 })
    expect(wrapper.find('[data-test="commission-day-group-3"]').exists()).toBe(false)
    expect(wrapper.find('[data-test="commission-day-group-4"]').exists()).toBe(true)
    expect(getWorkbenchDayGroups).toHaveBeenCalledTimes(1)
    expect(getWorkbenchDayGroupLogs).not.toHaveBeenCalled()
  })
  it('keeps group totals without request-level controls or logs', async () => {
    getWorkbenchDayGroups.mockResolvedValueOnce([group(3)])
    const wrapper = create()
    await flushPromises()
    expect(wrapper.find('[data-test="commission-day-group-3-metrics"]').exists()).toBe(false)
    expect(wrapper.get('[data-test="commission-day-group-3-amounts"]').text()).toContain('$12.00')
    expect(wrapper.find('[data-test="commission-day-group-3-toggle"]').exists()).toBe(false)
    expect(getWorkbenchDayGroupLogs).not.toHaveBeenCalled()
  })
  it('ignores an older date response after opening a new date', async () => {
    const older = deferred<ReturnType<typeof group>[]>()
    getWorkbenchDayGroups.mockReturnValueOnce(older.promise).mockResolvedValueOnce([group(4)])
    const wrapper = create()
    await wrapper.setProps({ date: '2026-10-19' })
    await flushPromises()
    older.resolve([group(3)])
    await flushPromises()
    expect(wrapper.find('[data-test="commission-day-group-3"]').exists()).toBe(false)
    expect(wrapper.find('[data-test="commission-day-group-4"]').exists()).toBe(true)
  })
  it('does not let an old error replace the latest date totals', async () => {
    const older = deferred<ReturnType<typeof group>[]>()
    getWorkbenchDayGroups.mockReturnValueOnce(older.promise).mockResolvedValueOnce([group(4)])
    const wrapper = create()
    await wrapper.setProps({ date: '2026-10-19' })
    await flushPromises()
    older.reject(new Error('old error'))
    await flushPromises()
    expect(wrapper.find('[data-test="commission-day-group-4"]').exists()).toBe(true)
    expect(wrapper.text()).not.toContain('old error')
  })
})
