import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import GroupClientModelsDialog from '../GroupClientModelsDialog.vue'
import Select from '@/components/common/Select.vue'
import type { AdminGroup } from '@/types'

const { getClientModels, probeClientModel, copyToClipboard } = vi.hoisted(() => ({
  getClientModels: vi.fn(),
  probeClientModel: vi.fn(),
  copyToClipboard: vi.fn()
}))
vi.mock('@/api/admin', () => ({ adminAPI: { groups: { getClientModels, probeClientModel } } }))
vi.mock('@/composables/useClipboard', () => ({ useClipboard: () => ({ copyToClipboard }) }))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string, params?: { count?: number }) => params?.count !== undefined && key.startsWith('admin.accounts.batch') ? `${key} ${params.count}` : key }) }))
enableAutoUnmount(afterEach)

const groups = [
  { id: 9, name: 'Gemini', platform: 'gemini' },
  { id: 12, name: 'Claude', platform: 'anthropic' }
] as AdminGroup[]

function mountDialog(props: Record<string, unknown> = {}) {
  return mount(GroupClientModelsDialog, {
    props: { show: true, groups, ...props },
    global: { stubs: { BaseDialog: { template: '<div v-if="show"><slot /></div>', props: ['show'] }, Icon: true } }
  })
}

beforeEach(() => {
  vi.clearAllMocks()
  getClientModels.mockResolvedValue(['gemini/public-name', 'gpt-custom'])
  probeClientModel.mockImplementation(async (group_id: number, model: string) => ({ group_id, model, status: 'success', duration_ms: 123, started_at: '2026-12-15T00:00:00Z', source: { account_id: 71, account_name: 'actual account', group_id: 12, group_name: 'source group', upstream_model: 'native-model' } }))
})

describe('GroupClientModelsDialog', () => {
  it('starts with the selected group and preserves full public model names', async () => {
    const wrapper = mountDialog({ initialGroupId: 12 })
    await flushPromises()
    expect(getClientModels).toHaveBeenCalledTimes(1)
    expect(getClientModels).toHaveBeenCalledWith(12, expect.any(AbortSignal))
    expect(wrapper.findAll('li code').map(row => row.text())).toEqual(['gemini/public-name', 'gpt-custom'])
    expect(wrapper.text()).toContain('/v1/models')
  })

  it('keeps a long public model name readable between the two row actions', async () => {
    getClientModels.mockResolvedValueOnce(['model-' + 'production_'.repeat(12)])
    const wrapper = mountDialog()
    await flushPromises()
    const row = wrapper.get('.client-model-row')
    expect(row.find('code').text()).toBe('model-' + 'production_'.repeat(12))
    expect(row.find('code').classes()).toContain('min-w-0')
    expect(row.find('code').classes()).toContain('break-words')
    expect(row.findAll('.p-icon-button')).toHaveLength(2)
    wrapper.unmount()
  })

  it('filters by model name and copies the visible list or a single model', async () => {
    const wrapper = mountDialog()
    await flushPromises()
    await wrapper.get('button[aria-label="admin.accounts.clientModels.copyAll"]').trigger('click')
    expect(copyToClipboard).toHaveBeenLastCalledWith('gemini/public-name\ngpt-custom')
    await wrapper.get('input').setValue('GEMINI/')
    expect(wrapper.findAll('li')).toHaveLength(1)
    await wrapper.get('li button[aria-label="common.copy gemini/public-name"]').trigger('click')
    expect(copyToClipboard).toHaveBeenLastCalledWith('gemini/public-name')
    await wrapper.get('button[aria-label="admin.accounts.clientModels.copyAll"]').trigger('click')
    expect(copyToClipboard).toHaveBeenLastCalledWith('gemini/public-name')
  })

  it('limits account entry to its associated groups and makes no request for ungrouped accounts', async () => {
    const wrapper = mountDialog({ groupIds: [12], initialGroupId: 9 })
    await flushPromises()
    expect(wrapper.getComponent(Select).props('options')).toEqual([{ value: 12, label: 'Claude' }])
    expect(getClientModels).toHaveBeenCalledTimes(1)
    expect(getClientModels).toHaveBeenCalledWith(12, expect.any(AbortSignal))
    await wrapper.setProps({ groupIds: [] })
    await flushPromises()
    expect(wrapper.text()).toContain('admin.accounts.clientModels.noGroups')
    expect(getClientModels).toHaveBeenCalledTimes(1)
    expect(wrapper.findAll('li')).toHaveLength(0)
  })

  it('ignores stale responses when switching groups and aborts the older request', async () => {
    let resolveFirst!: (models: string[]) => void
    getClientModels.mockImplementationOnce(() => new Promise<string[]>(resolve => { resolveFirst = resolve }))
    const wrapper = mountDialog()
    const firstSignal = getClientModels.mock.calls[0][1] as AbortSignal
    wrapper.getComponent(Select).vm.$emit('update:modelValue', 12)
    await flushPromises()
    expect(firstSignal.aborted).toBe(true)
    resolveFirst(['stale-model'])
    await flushPromises()
    expect(getClientModels).toHaveBeenLastCalledWith(12, expect.any(AbortSignal))
    expect(wrapper.text()).not.toContain('stale-model')
    expect(wrapper.text()).toContain('gemini/public-name')
  })

  it('shows loading, supports retry after errors, and never labels errors as empty catalogs', async () => {
    let rejectRequest!: (error: Error) => void
    getClientModels.mockImplementationOnce(() => new Promise<string[]>((_, reject) => { rejectRequest = reject }))
    const wrapper = mountDialog()
    expect(wrapper.get('[role="status"]').text()).toBe('common.loading')
    rejectRequest(new Error('Catalog unavailable'))
    await flushPromises()
    expect(wrapper.get('[role="alert"]').text()).toBe('Catalog unavailable')
    expect(wrapper.text()).not.toContain('admin.accounts.clientModels.empty')
    await wrapper.get('button[aria-label="common.refresh"]').trigger('click')
    await flushPromises()
    expect(wrapper.find('[role="alert"]').exists()).toBe(false)
    expect(wrapper.findAll('li')).toHaveLength(2)
  })

  it('distinguishes an empty result from a search with no matches', async () => {
    getClientModels.mockResolvedValueOnce([])
    const wrapper = mountDialog()
    await flushPromises()
    expect(wrapper.text()).toContain('admin.accounts.clientModels.empty')
    await wrapper.get('input').setValue('absent')
    expect(wrapper.text()).toContain('admin.accounts.clientModels.noMatches')
    expect(wrapper.get('button[aria-label="admin.accounts.clientModels.copyAll"]').attributes('disabled')).toBeDefined()
  })

  it('does not fetch while closed and cancels in-flight reads on close and unmount', async () => {
    getClientModels.mockImplementation(() => new Promise<string[]>(() => {}))
    const wrapper = mountDialog({ show: false })
    expect(getClientModels).not.toHaveBeenCalled()
    await wrapper.setProps({ show: true })
    const firstSignal = getClientModels.mock.calls[0][1] as AbortSignal
    await wrapper.setProps({ show: false })
    expect(firstSignal.aborted).toBe(true)
    await wrapper.setProps({ show: true })
    const lastSignal = getClientModels.mock.calls[1][1] as AbortSignal
    wrapper.unmount()
    expect(lastSignal.aborted).toBe(true)
  })

  it('shows a compact result with account and mapped model but no source group', async () => {
    const wrapper = mountDialog()
    await flushPromises()
    await wrapper.get('button[aria-label="admin.accounts.clientModels.probe gemini/public-name"]').trigger('click')
    await flushPromises()
    expect(probeClientModel).toHaveBeenCalledTimes(1)
    expect(probeClientModel).toHaveBeenCalledWith(9, 'gemini/public-name', expect.any(AbortSignal))
    const row = wrapper.findAll('li')[0]
    expect(row.text()).toContain('actual account')
    expect(row.text()).toContain('#71')
    expect(row.text()).not.toContain('source group')
    expect(row.findAll('[data-test="client-probe-details"]')).toHaveLength(1)
    expect(row.text()).toContain('native-model')
    expect(row.text()).toContain('123 ms')
    expect(wrapper.findAll('li')[1].text()).not.toContain('actual account')
  })

  it('starts all probes concurrently and updates progress as each finishes', async () => {
    getClientModels.mockResolvedValue(['one', 'two', 'three', 'four', 'five', 'six'])
    const finishes: Array<(value: unknown) => void> = []
    probeClientModel.mockImplementation(() => new Promise(resolve => { finishes.push(resolve) }))
    const wrapper = mountDialog()
    await flushPromises()
    await wrapper.get('[data-test="client-probe-all"]').trigger('click')
    expect(probeClientModel).toHaveBeenCalledTimes(6)
    expect(wrapper.find('[data-test="client-probe-confirm"]').exists()).toBe(false)
    expect(wrapper.get('[data-test="client-probe-summary"]').text()).toContain('admin.accounts.batchTotalCount')
    expect(wrapper.get('[data-test="client-probe-summary"]').text()).toContain('admin.accounts.batchSuccessCount')
    expect(wrapper.get('[data-test="client-probe-summary"]').text()).toContain('admin.accounts.batchFailedCount')
    expect(wrapper.get('[role="progressbar"]').attributes('aria-valuemax')).toBe('6')
    expect(wrapper.get('button[aria-label="admin.accounts.clientModels.probe six"]').attributes('disabled')).toBeDefined()
    finishes[2]({ status: 'success', duration_ms: 1 })
    await flushPromises()
    expect(probeClientModel).toHaveBeenCalledTimes(6)
    expect(probeClientModel.mock.calls[4].slice(0, 2)).toEqual([9, 'five'])
    expect(wrapper.get('[role="progressbar"]').attributes('aria-valuenow')).toBe('1')
    finishes[0]({ status: 'success', duration_ms: 1 })
    await flushPromises()
    expect(probeClientModel).toHaveBeenCalledTimes(6)
    for (const i of [1, 3, 4, 5]) finishes[i]({ status: 'success', duration_ms: 1 })
    await flushPromises()
    expect(wrapper.get('[role="progressbar"]').attributes('aria-valuenow')).toBe('6')
    expect(wrapper.get('[data-test="client-probe-summary"]').text()).toContain('admin.accounts.batchSuccessCount 6')
  })

  it('counts timeout and unsupported results as failed while keeping cancellation separate', async () => {
    getClientModels.mockResolvedValue(['timeout', 'unsupported', 'cancelled'])
    probeClientModel.mockImplementation(async (_group: number, model: string) => ({ status: model, duration_ms: 1 }))
    const wrapper = mountDialog()
    await flushPromises()
    await wrapper.get('[data-test="client-probe-all"]').trigger('click')
    await flushPromises()
    const summary = wrapper.get('[data-test="client-probe-summary"]').text()
    expect(summary).toContain('admin.accounts.batchTotalCount 3')
    expect(summary).toContain('admin.accounts.batchFailedCount 2')
    expect(summary).toContain('admin.accounts.batchCancelledCount 1')
    expect(wrapper.findAll('[data-test="client-probe-error"]')).toHaveLength(2)
  })

  it('aborts all concurrent probes and ignores responses after stopping', async () => {
    getClientModels.mockResolvedValue(['one', 'two', 'three', 'four', 'five'])
    const finishes: Array<(value: unknown) => void> = []
    probeClientModel.mockImplementation(() => new Promise(resolve => { finishes.push(resolve) }))
    const wrapper = mountDialog()
    await flushPromises()
    await wrapper.get('[data-test="client-probe-all"]').trigger('click')
    await wrapper.get('[data-test="client-probe-stop"]').trigger('click')
    expect(probeClientModel).toHaveBeenCalledTimes(5)
    expect(probeClientModel.mock.calls.every(call => (call[2] as AbortSignal).aborted)).toBe(true)
    finishes.forEach(finish => finish({ status: 'success', duration_ms: 1 }))
    await flushPromises()
    expect(probeClientModel).toHaveBeenCalledTimes(5)
    expect(wrapper.get('[data-test="client-probe-summary"]').text()).toContain('admin.accounts.batchCancelledCount 5')
  })

  it('probes only the filtered list and reports failures with no invented account source', async () => {
    const wrapper = mountDialog()
    await flushPromises()
    await wrapper.get('input').setValue('gpt')
    probeClientModel.mockRejectedValueOnce(new Error('Network failed'))
    await wrapper.get('[data-test="client-probe-all"]').trigger('click')
    await flushPromises()
    expect(probeClientModel).toHaveBeenCalledTimes(1)
    expect(probeClientModel).toHaveBeenCalledWith(9, 'gpt-custom', expect.any(AbortSignal))
    expect(wrapper.text()).toContain('modelProbes.status.failed')
    expect(wrapper.text()).toContain('admin.accounts.clientModels.noSource')
    expect(wrapper.get('[data-test="client-probe-error"]').text()).toContain('modelProbes.reasons.failed')
  })

  it('continues a batch after a failed model and allows that model to be retried', async () => {
    probeClientModel.mockRejectedValueOnce(new Error('Network failed'))
    const wrapper = mountDialog()
    await flushPromises()
    await wrapper.get('[data-test="client-probe-all"]').trigger('click')
    await flushPromises()
    expect(probeClientModel).toHaveBeenCalledTimes(2)
    expect(wrapper.findAll('li')[0].text()).toContain('modelProbes.status.failed')
    expect(wrapper.findAll('li')[1].text()).toContain('modelProbes.status.success')
    await wrapper.get('button[aria-label="admin.accounts.clientModels.probe gemini/public-name"]').trigger('click')
    await flushPromises()
    expect(probeClientModel).toHaveBeenCalledTimes(3)
    expect(wrapper.findAll('li')[0].text()).toContain('modelProbes.status.success')
    expect(wrapper.get('[role="progressbar"]').attributes('aria-valuenow')).toBe('1')
    expect(wrapper.get('[role="progressbar"]').attributes('aria-valuemax')).toBe('1')
  })

  it('stops queued probes and ignores late responses after stop, group switch, and close', async () => {
    const finishes: Array<(value: unknown) => void> = []
    probeClientModel.mockImplementation(() => new Promise(resolve => { finishes.push(resolve) }))
    const wrapper = mountDialog()
    await flushPromises()
    await wrapper.get('[data-test="client-probe-all"]').trigger('click')
    const signal = probeClientModel.mock.calls[0][2] as AbortSignal
    await wrapper.get('[data-test="client-probe-stop"]').trigger('click')
    expect(signal.aborted).toBe(true)
    finishes[0]({ status: 'success', source: { account_name: 'stale account' } })
    finishes[1]({ status: 'success', source: { account_name: 'stale account' } })
    await flushPromises()
    expect(probeClientModel).toHaveBeenCalledTimes(2)
    expect(wrapper.text()).not.toContain('stale account')
    await wrapper.get('button[aria-label="admin.accounts.clientModels.probe gpt-custom"]').trigger('click')
    const switchedSignal = probeClientModel.mock.calls[2][2] as AbortSignal
    wrapper.getComponent(Select).vm.$emit('update:modelValue', 12)
    await flushPromises()
    expect(switchedSignal.aborted).toBe(true)
    finishes[2]({ status: 'success', source: { account_name: 'stale account' } })
    await flushPromises()
    expect(wrapper.text()).not.toContain('stale account')
    await wrapper.get('button[aria-label="admin.accounts.clientModels.probe gpt-custom"]').trigger('click')
    const closedSignal = probeClientModel.mock.calls[3][2] as AbortSignal
    await wrapper.setProps({ show: false })
    expect(closedSignal.aborted).toBe(true)
  })
})
