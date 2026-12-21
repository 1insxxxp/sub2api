import { flushPromises, mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import OpsErrorDetailModal from '../OpsErrorDetailModal.vue'

const api = vi.hoisted(() => ({ request: vi.fn(), upstream: vi.fn(), correlated: vi.fn() }))
vi.mock('@/api/admin/ops', () => ({ opsAPI: { getRequestErrorDetail: api.request, getUpstreamErrorDetail: api.upstream, listRequestErrorUpstreamErrors: api.correlated } }))
vi.mock('@/stores', () => ({ useAppStore: () => ({ showError: vi.fn(), showSuccess: vi.fn() }) }))
vi.mock('@/composables/useClipboard', () => ({ useClipboard: () => ({ copyToClipboard: vi.fn() }) }))
vi.mock('vue-i18n', async (original) => ({ ...await original<typeof import('vue-i18n')>(), useI18n: () => ({ t: (key: string) => key }) }))

function deferred<T>() {
  let resolve!: (value: T) => void
  let reject!: (error: Error) => void
  const promise = new Promise<T>((yes, no) => { resolve = yes; reject = no })
  return { promise, resolve, reject }
}
function detail(id: number) { return { id, created_at: '2026-12-21T00:00:00Z', status_code: 429, message: `error-${id}`, request_id: `request-${id}`, phase: 'request' } }
function setup() {
  return mount(OpsErrorDetailModal, { props: { show: true, errorId: 1, errorType: 'request' },
    global: { stubs: { PDialog: { template: '<div><slot /><slot name="footer" /></div>' } } } })
}

beforeEach(() => {
  vi.resetAllMocks()
  api.request.mockResolvedValue(detail(1))
  api.upstream.mockResolvedValue(detail(9))
  api.correlated.mockResolvedValue({ items: [] })
})

describe('OpsErrorDetailModal loading boundaries', () => {
  it('ignores old detail and correlation responses after selecting another error', async () => {
    const oldDetail = deferred<ReturnType<typeof detail>>()
    const oldCorrelation = deferred<{ items: ReturnType<typeof detail>[] }>()
    api.request.mockReturnValueOnce(oldDetail.promise).mockResolvedValueOnce(detail(2))
    api.correlated.mockReturnValueOnce(oldCorrelation.promise).mockResolvedValueOnce({ items: [detail(22)] })
    const wrapper = setup()
    await wrapper.setProps({ errorId: 2 })
    await flushPromises()
    oldDetail.resolve(detail(1))
    oldCorrelation.resolve({ items: [detail(11)] })
    await flushPromises()
    expect(wrapper.text()).toContain('request-2')
    expect(wrapper.text()).toContain('request-22')
    expect(wrapper.text()).not.toContain('request-1')
    expect(wrapper.text()).not.toContain('request-11')
    wrapper.unmount()
  })

  it('reloads when the source changes for the same error id', async () => {
    const wrapper = setup()
    await flushPromises()
    await wrapper.setProps({ errorType: 'upstream' })
    await flushPromises()
    expect(api.upstream).toHaveBeenCalledWith(1)
    expect(wrapper.text()).toContain('request-9')
    wrapper.unmount()
  })

  it('shows an inline retry for a detail failure, then recovers', async () => {
    api.request.mockRejectedValueOnce(new Error('fixture failure'))
    const wrapper = setup()
    await flushPromises()
    expect(wrapper.get('[data-testid="error-detail-load-error"]').text()).toContain('admin.ops.failedToLoadErrorDetail')
    await wrapper.get('[data-action="retry-detail"]').trigger('click')
    await flushPromises()
    expect(wrapper.text()).toContain('request-1')
    expect(wrapper.find('[data-testid="error-detail-load-error"]').exists()).toBe(false)
    wrapper.unmount()
  })

  it('distinguishes correlated-load failure from an empty result and retries only that region', async () => {
    api.correlated.mockRejectedValueOnce(new Error('fixture failure')).mockResolvedValueOnce({ items: [detail(31)] })
    const wrapper = setup()
    await flushPromises()
    expect(wrapper.get('[data-testid="error-correlated-load-error"]').text()).toContain('admin.ops.errorDetail.correlatedLoadError')
    await wrapper.get('[data-action="retry-correlated"]').trigger('click')
    await flushPromises()
    expect(api.request).toHaveBeenCalledTimes(1)
    expect(api.correlated).toHaveBeenLastCalledWith(1, { page: 1, page_size: 100, view: 'all' }, { include_detail: true })
    expect(wrapper.text()).toContain('request-31')
    wrapper.unmount()
  })

  it('does not restore hidden content from a pending response after close', async () => {
    const pending = deferred<ReturnType<typeof detail>>()
    api.request.mockReturnValueOnce(pending.promise)
    const wrapper = setup()
    await wrapper.setProps({ show: false })
    pending.resolve(detail(99))
    await flushPromises()
    expect(wrapper.text()).not.toContain('request-99')
    wrapper.unmount()
  })
})
