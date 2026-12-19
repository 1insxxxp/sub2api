import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import GroupClientModelsDialog from '../GroupClientModelsDialog.vue'
import Select from '@/components/common/Select.vue'
import type { AdminGroup } from '@/types'

const { getClientModels, copyToClipboard } = vi.hoisted(() => ({
  getClientModels: vi.fn(),
  copyToClipboard: vi.fn()
}))
vi.mock('@/api/admin', () => ({ adminAPI: { groups: { getClientModels } } }))
vi.mock('@/composables/useClipboard', () => ({ useClipboard: () => ({ copyToClipboard }) }))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))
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

  it('filters by model name and copies the visible list or a single model', async () => {
    const wrapper = mountDialog()
    await flushPromises()
    await wrapper.get('button[aria-label="admin.accounts.clientModels.copyAll"]').trigger('click')
    expect(copyToClipboard).toHaveBeenLastCalledWith('gemini/public-name\ngpt-custom')
    await wrapper.get('input').setValue('GEMINI/')
    expect(wrapper.findAll('li')).toHaveLength(1)
    await wrapper.get('li button').trigger('click')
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
})
