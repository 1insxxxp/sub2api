import { flushPromises, mount } from '@vue/test-utils'
import { h, reactive } from 'vue'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import IpGeoCell from '../IpGeoCell.vue'
import IpGeoBatchToolbar from '../IpGeoBatchToolbar.vue'
import { PButton, PIconButton, PSpinner } from '@/components/passion'
import type { IpGeoEntry } from '@/utils/ipGeoLookup'

const lookup = vi.hoisted(() => ({ getEntry: vi.fn(), fetchOne: vi.fn(), fetchBatch: vi.fn() }))
vi.mock('@/utils/ipGeoLookup', () => lookup)
vi.mock('vue-i18n', async original => ({
  ...await original<typeof import('vue-i18n')>(),
  useI18n: () => ({ t: (key: string) => key }),
}))

beforeEach(() => {
  vi.resetAllMocks()
  lookup.getEntry.mockReturnValue({ status: 'idle' })
  lookup.fetchOne.mockResolvedValue(undefined)
  lookup.fetchBatch.mockResolvedValue(true)
})

describe('Passion IP lookup controls', () => {
  it('uses the public button and prevents a lookup click from opening the parent record', async () => {
    const openRecord = vi.fn()
    const wrapper = mount({ render: () => h('div', { onClick: openRecord }, [h(IpGeoCell, { ip: '192.0.2.1', passion: true })]) })
    expect(wrapper.findComponent(PButton).exists()).toBe(true)
    await wrapper.get('button').trigger('click')
    expect(lookup.fetchOne).toHaveBeenCalledTimes(1)
    expect(lookup.fetchOne).toHaveBeenCalledWith('192.0.2.1')
    expect(openRecord).not.toHaveBeenCalled()
    wrapper.unmount()
  })

  it('connects expandable local details to their button and resets expansion on a new address', async () => {
    lookup.getEntry.mockReturnValue({ status: 'success', label: 'US', detail: { timezone: 'Etc/UTC', source: 'dbip' } })
    const wrapper = mount(IpGeoCell, { props: { ip: '192.0.2.1', passion: true } })
    const toggle = wrapper.get('button[aria-expanded]')
    const id = toggle.attributes('aria-controls')
    expect(id).toBeTruthy()
    await toggle.trigger('click')
    expect(wrapper.get(`[id="${id}"]`).text()).toContain('Etc/UTC')
    expect(toggle.attributes('aria-expanded')).toBe('true')
    expect(wrapper.get('a').attributes('href')).toBe('https://db-ip.com')
    expect(wrapper.get('a').attributes('referrerpolicy')).toBe('no-referrer')
    expect(wrapper.get('a').attributes('href')).not.toContain('192.0.2.1')
    await wrapper.setProps({ ip: '192.0.2.2' })
    expect(toggle.attributes('aria-expanded')).toBe('false')
    expect(wrapper.find(`[id="${id}"]`).exists()).toBe(false)
    wrapper.unmount()
  })

  it('uses a named public refresh button and isolates its event', async () => {
    lookup.getEntry.mockReturnValue({ status: 'success', label: 'US', detail: {} })
    const openRecord = vi.fn()
    const wrapper = mount({ render: () => h('div', { onClick: openRecord }, [h(IpGeoCell, { ip: '192.0.2.1', passion: true })]) })
    const refresh = wrapper.findComponent(PIconButton)
    expect(refresh.exists()).toBe(true)
    expect(refresh.attributes('aria-label')).toBe('usage.ipGeo.refreshTitle')
    await refresh.trigger('click')
    expect(lookup.fetchOne).toHaveBeenCalledTimes(1)
    expect(lookup.fetchOne).toHaveBeenCalledWith('192.0.2.1', true)
    expect(openRecord).not.toHaveBeenCalled()
    wrapper.unmount()
  })

  it('announces loading once and keeps failure retry and private-address states distinct', async () => {
    const entry = reactive<IpGeoEntry>({ status: 'loading' })
    lookup.getEntry.mockReturnValue(entry)
    const wrapper = mount(IpGeoCell, { props: { ip: '192.0.2.1', passion: true } })
    expect(wrapper.get('[role="status"]').text()).toContain('usage.ipGeo.fetching')
    expect(wrapper.findComponent(PSpinner).exists()).toBe(true)
    expect(wrapper.find('button').exists()).toBe(false)
    entry.status = 'error'
    await flushPromises()
    await wrapper.get('button').trigger('click')
    expect(lookup.fetchOne).toHaveBeenCalledTimes(1)
    expect(lookup.fetchOne).toHaveBeenCalledWith('192.0.2.1')
    entry.status = 'private'
    await flushPromises()
    expect(wrapper.text()).toContain('usage.ipGeo.private')
    expect(wrapper.find('button').exists()).toBe(false)
    wrapper.unmount()
  })
})

describe('Passion batch IP lookup controls', () => {
  it('deduplicates targets and dispatches once while loading', async () => {
    let finish!: (value: boolean) => void
    lookup.fetchBatch.mockReturnValue(new Promise<boolean>(resolve => { finish = resolve }))
    const wrapper = mount(IpGeoBatchToolbar, { props: { ips: ['192.0.2.1', null, '192.0.2.1', '192.0.2.2'], passion: true } })
    const button = wrapper.getComponent(PButton)
    button.vm.$emit('click', new MouseEvent('click'))
    button.vm.$emit('click', new MouseEvent('click'))
    await flushPromises()
    expect(lookup.fetchBatch).toHaveBeenCalledTimes(1)
    expect(lookup.fetchBatch).toHaveBeenCalledWith(['192.0.2.1', '192.0.2.2'])
    expect(wrapper.attributes('aria-busy')).toBe('true')
    finish(false)
    await flushPromises()
    expect(wrapper.emitted('failed')).toHaveLength(1)
    expect(button.attributes('disabled')).toBeUndefined()
    wrapper.unmount()
  })

  it('hides empty lists and does not dispatch when every address is already resolved', async () => {
    const wrapper = mount(IpGeoBatchToolbar, { props: { ips: [], passion: true } })
    expect(wrapper.find('button').exists()).toBe(false)
    lookup.getEntry.mockReturnValue({ status: 'success' })
    await wrapper.setProps({ ips: ['192.0.2.1'] })
    expect(wrapper.get('button').attributes('disabled')).toBeDefined()
    wrapper.getComponent(PButton).vm.$emit('click', new MouseEvent('click'))
    await flushPromises()
    expect(lookup.fetchBatch).not.toHaveBeenCalled()
    wrapper.unmount()
  })

  it('unlocks the toolbar and reports a thrown failure once', async () => {
    lookup.fetchBatch.mockRejectedValue(new Error('fixture failure'))
    const wrapper = mount(IpGeoBatchToolbar, { props: { ips: ['192.0.2.1'], passion: true } })
    await wrapper.get('button').trigger('click')
    await flushPromises()
    expect(wrapper.emitted('failed')).toHaveLength(1)
    expect(wrapper.get('button').attributes('disabled')).toBeUndefined()
    expect(wrapper.attributes('aria-busy')).toBe('false')
    wrapper.unmount()
  })

  it('does not emit late failures after the toolbar is removed', async () => {
    let finish!: (value: boolean) => void
    lookup.fetchBatch.mockReturnValue(new Promise<boolean>(resolve => { finish = resolve }))
    const wrapper = mount(IpGeoBatchToolbar, { props: { ips: ['192.0.2.1'], passion: true } })
    await wrapper.get('button').trigger('click')
    wrapper.unmount()
    finish(false)
    await flushPromises()
    expect(wrapper.emitted('failed')).toBeUndefined()
  })
})
