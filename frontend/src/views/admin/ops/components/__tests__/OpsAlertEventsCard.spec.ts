import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { defineComponent, ref } from 'vue'
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import { PDialog } from '@/components/passion'
import OpsAlertEventsCard from '../OpsAlertEventsCard.vue'
import type { AlertEvent } from '@/api/admin/ops'

const api = vi.hoisted(() => ({
  listAlertEvents: vi.fn(), getAlertEvent: vi.fn(), createAlertSilence: vi.fn(), updateAlertEventStatus: vi.fn()
}))
const showSuccess = vi.hoisted(() => vi.fn())
vi.mock('@/api/admin/ops', () => ({ opsAPI: api }))
vi.mock('@/stores/app', () => ({ useAppStore: () => ({ showSuccess }) }))
vi.mock('@vueuse/core', async original => ({ ...await original<typeof import('@vueuse/core')>(), useMediaQuery: () => ref(true) }))
vi.mock('vue-i18n', async original => ({ ...await original<typeof import('vue-i18n')>(), useI18n: () => ({ t: (key: string) => key }) }))
enableAutoUnmount(afterEach)

function deferred<T>() {
  let resolve!: (value: T) => void
  let reject!: (reason: unknown) => void
  const promise = new Promise<T>((res, rej) => { resolve = res; reject = rej })
  return { promise, resolve, reject }
}
const event = (id = 1): AlertEvent => ({
  id, rule_id: 42, severity: 'P1', status: 'firing', title: `Event ${id}`, description: 'Observed threshold',
  created_at: '2026-12-21T00:00:00Z', fired_at: '2026-12-21T00:00:00Z', resolved_at: null,
  dimensions: { platform: 'gemini', group_id: 12, region: 'local' }, email_sent: true,
  metric_value: 0, threshold_value: 99
})
const rows = () => Array.from({ length: 10 }, (_, i) => event(i + 1))
const DialogStub = defineComponent({
  props: ['open', 'dismissible'], emits: ['update:open'], template: '<section v-if="open" role="dialog"><slot /></section>'
})
type View = {
  events: AlertEvent[]; selected: AlertEvent | null; history: AlertEvent[]; historyRange: string;
  historyLoading: boolean; historyError: string; detailError: string; actionError: string; actionSuccess: string;
  listError: string; moreError: string; hasMore: boolean; loadingMore: boolean; showDetail: boolean;
  detailActionLoading: boolean; silenceDuration: string;
  loadFirstPage: () => Promise<void>; loadMore: () => Promise<void>; loadHistory: () => Promise<void>;
  loadDetail: () => Promise<void>; openDetail: (row: AlertEvent) => void; closeDetail: () => void;
  silenceAlert: () => Promise<void>; manualResolve: () => Promise<void>; onScroll: (event: Event) => void;
}
function mountCard() {
  const wrapper = mount(OpsAlertEventsCard, { global: { stubs: { PDialog: DialogStub } } })
  return { wrapper, vm: wrapper.vm as unknown as View }
}

beforeEach(() => {
  vi.resetAllMocks()
  api.listAlertEvents.mockResolvedValue(rows())
  api.getAlertEvent.mockImplementation(async (id: number) => event(id))
  api.createAlertSilence.mockResolvedValue(undefined)
  api.updateAlertEventStatus.mockResolvedValue(undefined)
})

describe('operations alert events', () => {
  it('renders every existing list field and keeps details on an explicit keyboard button', async () => {
    const { wrapper } = mountCard()
    await flushPromises()
    expect(wrapper.text()).toContain('Event 1')
    expect(wrapper.text()).toContain('Observed threshold')
    expect(wrapper.text()).toContain('P1')
    expect(wrapper.text()).toContain('#42')
    expect(wrapper.text()).toContain('platform=gemini group_id=12 region=local')
    expect(wrapper.text()).toContain('admin.ops.alertEvents.table.emailSent')
    expect(wrapper.find('tbody tr').attributes('tabindex')).toBeUndefined()
    await wrapper.get('tbody button').trigger('click')
    await flushPromises()
    expect(wrapper.get('[role="dialog"]').text()).toContain('0.00 / 99.00')
    expect(wrapper.get('[role="dialog"] a').attributes('href')).toBe('/admin/ops?open_alert_rules=1&alert_rule_id=42')
  })

  it('retains same-query rows on refresh failure and exposes retry', async () => {
    const { wrapper, vm } = mountCard()
    await flushPromises()
    api.listAlertEvents.mockRejectedValueOnce(new Error('offline'))
    await vm.loadFirstPage()
    expect(vm.events).toHaveLength(10)
    expect(vm.listError).toBeTruthy()
    expect(wrapper.text()).toContain('common.retry')
    await vm.loadFirstPage()
    expect(vm.listError).toBe('')
  })

  it('keeps the cursor available after a next-page failure and stops automatic retries', async () => {
    const { vm } = mountCard()
    await flushPromises()
    api.listAlertEvents.mockRejectedValueOnce(new Error('offline'))
    await vm.loadMore()
    expect(vm.hasMore).toBe(true)
    expect(vm.moreError).toBeTruthy()
    const calls = api.listAlertEvents.mock.calls.length
    vm.onScroll({ target: { scrollTop: 600, clientHeight: 600, scrollHeight: 1000 } } as unknown as Event)
    expect(api.listAlertEvents).toHaveBeenCalledTimes(calls)
    api.listAlertEvents.mockResolvedValueOnce([event(11)])
    await vm.loadMore()
    expect(api.listAlertEvents).toHaveBeenLastCalledWith(expect.objectContaining({ before_id: 10, before_fired_at: event(10).fired_at }))
    expect(vm.moreError).toBe('')
    expect(vm.events).toHaveLength(11)
    expect(vm.hasMore).toBe(false)
  })

  it('does not duplicate an overlapping next-page record', async () => {
    const { vm } = mountCard()
    await flushPromises()
    api.listAlertEvents.mockResolvedValueOnce([event(10), event(11)])
    await vm.loadMore()
    expect(vm.events.map(row => row.id)).toEqual(Array.from({ length: 11 }, (_, i) => i + 1))
  })

  it.each(['resolve', 'reject'] as const)('ignores a superseded detail that %ss', async outcome => {
    const old = deferred<AlertEvent>()
    api.getAlertEvent.mockReturnValueOnce(old.promise)
    const { vm } = mountCard()
    await flushPromises()
    vm.openDetail(event(1))
    vm.closeDetail()
    vm.openDetail(event(2))
    await flushPromises()
    if (outcome === 'resolve') old.resolve(event(1))
    else old.reject(new Error('old detail'))
    await flushPromises()
    expect(vm.selected?.id).toBe(2)
    expect(vm.detailError).toBe('')
    expect(vm.historyLoading).toBe(false)
  })

  it('ignores history from an old range and filters the current rule and dimensions', async () => {
    const old = deferred<AlertEvent[]>()
    const { vm } = mountCard()
    await flushPromises()
    api.listAlertEvents.mockReturnValueOnce(old.promise)
    vm.openDetail(event(1))
    await flushPromises()
    api.listAlertEvents.mockResolvedValueOnce([event(21), { ...event(22), rule_id: 43 }, { ...event(23), dimensions: { platform: 'openai' } }])
    vm.historyRange = '30d'
    await flushPromises()
    old.resolve([event(30)])
    await flushPromises()
    expect(vm.history.map(row => row.id)).toEqual([21])
    expect(api.listAlertEvents).toHaveBeenLastCalledWith({ limit: 20, time_range: '30d', platform: 'gemini', group_id: 12, status: '' })
  })

  it('shows a history failure separately from an empty result and supports retry', async () => {
    const { vm, wrapper } = mountCard()
    await flushPromises()
    api.listAlertEvents.mockRejectedValueOnce(new Error('history unavailable'))
    vm.openDetail(event(1))
    await flushPromises()
    expect(vm.historyError).toBeTruthy()
    expect(wrapper.get('[role="dialog"]').text()).not.toContain('admin.ops.alertEvents.detail.historyEmpty')
    api.listAlertEvents.mockResolvedValueOnce([event(1)])
    await vm.loadHistory()
    expect(vm.historyError).toBe('')
    expect(vm.history).toHaveLength(1)
  })

  it('preserves silence scope and blocks duplicate writes or dismissal while saving', async () => {
    const pending = deferred<void>()
    const { vm, wrapper } = mountCard()
    await flushPromises()
    vm.openDetail(event(1))
    await flushPromises()
    vm.silenceDuration = '24h'
    api.createAlertSilence.mockReturnValueOnce(pending.promise)
    const start = Date.now()
    const first = vm.silenceAlert()
    await vm.silenceAlert()
    vm.closeDetail()
    await flushPromises()
    expect(vm.showDetail).toBe(true)
    expect(wrapper.findComponent(PDialog).props('dismissible')).toBe(false)
    expect(api.createAlertSilence).toHaveBeenCalledTimes(1)
    const payload = api.createAlertSilence.mock.calls[0][0]
    expect(payload).toMatchObject({ rule_id: 42, platform: 'gemini', group_id: 12, region: 'local', reason: 'silence from UI (24h)' })
    expect(new Date(payload.until).getTime() - start).toBeGreaterThanOrEqual(86400000)
    pending.resolve(undefined)
    await first
    expect(vm.actionSuccess).toBe('admin.ops.alertEvents.detail.silenceSuccess')
  })

  it('keeps failed actions in the dialog for retry', async () => {
    const { vm } = mountCard()
    await flushPromises()
    vm.openDetail(event(1))
    await flushPromises()
    api.createAlertSilence.mockRejectedValueOnce(new Error('write unavailable'))
    await vm.silenceAlert()
    expect(vm.actionError).toBeTruthy()
    expect(vm.showDetail).toBe(true)
    expect(vm.detailActionLoading).toBe(false)
    await vm.silenceAlert()
    expect(vm.actionError).toBe('')
  })

  it('does not misreport a successful resolution when its detail refresh fails', async () => {
    const { vm } = mountCard()
    await flushPromises()
    vm.openDetail(event(1))
    await flushPromises()
    api.getAlertEvent.mockRejectedValueOnce(new Error('read unavailable'))
    await vm.manualResolve()
    expect(api.updateAlertEventStatus).toHaveBeenCalledTimes(1)
    expect(api.updateAlertEventStatus).toHaveBeenCalledWith(1, 'manual_resolved')
    expect(vm.actionError).toBe('')
    expect(vm.actionSuccess).toBe('admin.ops.alertEvents.detail.manualResolvedSuccess')
    expect(vm.detailError).toBeTruthy()
    await vm.loadDetail()
    expect(api.updateAlertEventStatus).toHaveBeenCalledTimes(1)
  })

  it('does not reload or notify when a write completes after unmount', async () => {
    const pending = deferred<void>()
    const { vm, wrapper } = mountCard()
    await flushPromises()
    vm.openDetail(event(1))
    await flushPromises()
    api.updateAlertEventStatus.mockReturnValueOnce(pending.promise)
    const first = vm.manualResolve()
    wrapper.unmount()
    const calls = api.listAlertEvents.mock.calls.length
    pending.resolve(undefined)
    await first
    expect(api.listAlertEvents).toHaveBeenCalledTimes(calls)
    expect(showSuccess).not.toHaveBeenCalled()
  })
})
