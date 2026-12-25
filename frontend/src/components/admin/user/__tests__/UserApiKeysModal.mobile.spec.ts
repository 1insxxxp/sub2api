import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import { nextTick } from 'vue'
import { afterEach, describe, expect, it, vi } from 'vitest'
import type { AdminUser } from '@/types'
import UserApiKeysModal from '../UserApiKeysModal.vue'

const mocks = vi.hoisted(() => ({
  getUserApiKeys: vi.fn(), getAll: vi.fn(), updateApiKeyGroup: vi.fn(), showSuccess: vi.fn(), showError: vi.fn(),
}))
vi.mock('@/api/admin', () => ({ adminAPI: { users: mocks, groups: mocks, apiKeys: mocks } }))
vi.mock('@/stores/app', () => ({ useAppStore: () => mocks }))
vi.mock('vue-i18n', async () => {
  const actual = await vi.importActual<typeof import('vue-i18n')>('vue-i18n')
  return { ...actual, useI18n: () => ({ t: (key: string) => key }) }
})
enableAutoUnmount(afterEach)
afterEach(() => { vi.unstubAllGlobals(); vi.clearAllMocks() })

const apiKey = { id: 1, name: 'mobile-key', key: 'short-key', status: 'active', group_id: null, created_at: '2026-07-31T00:00:00Z' }
const groups = [{ id: 6, name: 'Alpha', description: 'First group' }, { id: 7, name: 'Beta', description: 'Second group' }]
const mountModal = async (width: number, groupID: number | null = null) => {
  vi.stubGlobal('innerWidth', width)
  mocks.getUserApiKeys.mockResolvedValue({ items: [{ ...apiKey, group_id: groupID }] })
  mocks.getAll.mockResolvedValue(groups)
  const wrapper = mount(UserApiKeysModal, {
    attachTo: document.body,
    props: { show: true, user: { id: 1, email: 'mobile@example.com', username: 'mobile' } as AdminUser },
    global: { stubs: { BaseDialog: { template: '<div><slot /></div>' }, GroupBadge: true, GroupTagBadge: true } },
  })
  await flushPromises()
  return wrapper
}

describe('UserApiKeysModal mobile group selector', () => {
  it('keeps keys visible but blocks changes on a malformed catalog until retry', async () => {
    mocks.getAll.mockResolvedValueOnce(null)
    const wrapper = await mountModal(390)
    expect(wrapper.text()).toContain(apiKey.name)
    expect(wrapper.get('[role=combobox]').attributes('disabled')).toBeDefined()
    await wrapper.get('[role=alert] button').trigger('click')
    await flushPromises()
    expect(wrapper.get('[role=combobox]').attributes('disabled')).toBeUndefined()
    expect(mocks.updateApiKeyGroup).not.toHaveBeenCalled()
  })

  it.each([320, 390])('keeps a right-edge dropdown within a %dpx viewport', async width => {
    const wrapper = await mountModal(width)
    wrapper.get('.p-combobox .p-input').element.getBoundingClientRect = () => new DOMRect(width - 24, 80, 24, 24)
    await wrapper.get('[role=combobox]').trigger('click')
    await nextTick()
    const panel = wrapper.get<HTMLElement>('.p-options').element
    expect(parseFloat(panel.style.left)).toBeGreaterThanOrEqual(8)
    expect(parseFloat(panel.style.left) + parseFloat(panel.style.width)).toBeLessThanOrEqual(width - 8)
  })

  it('keeps search open when the keyboard appears but dismisses it on rotation', async () => {
    const wrapper = await mountModal(390)
    const input = wrapper.get('[role=combobox]')
    await input.trigger('click')
    await input.setValue('bet')
    vi.stubGlobal('innerHeight', 370)
    window.dispatchEvent(new Event('resize'))
    await nextTick()
    expect(input.attributes('aria-expanded')).toBe('true')
    expect(wrapper.findAll('[role=option]')).toHaveLength(1)
    expect(wrapper.get('[role=option]').text()).toContain('Second group')
    vi.stubGlobal('innerWidth', 844)
    window.dispatchEvent(new Event('resize'))
    await nextTick()
    expect(input.attributes('aria-expanded')).toBe('false')
  })

  it('keeps focus and clears search on Escape without closing the dialog or revealing the key', async () => {
    const wrapper = await mountModal(320)
    const input = wrapper.get('[role=combobox]')
    expect(wrapper.text()).not.toContain(apiKey.key)
    await input.trigger('click')
    await input.setValue('Alpha')
    await input.trigger('keydown', { key: 'Escape' })
    expect(document.activeElement).toBe(input.element)
    expect(wrapper.emitted('close')).toBeUndefined()
    await input.trigger('click')
    expect(wrapper.findAll('[role=option]')).toHaveLength(3)
  })

  it('only submits an explicit change and converts the ungrouped option to null', async () => {
    const wrapper = await mountModal(390, 6)
    const input = wrapper.get('[role=combobox]')
    await input.trigger('click')
    await wrapper.findAll('[role=option]')[1].trigger('click')
    expect(mocks.updateApiKeyGroup).not.toHaveBeenCalled()
    mocks.updateApiKeyGroup.mockResolvedValueOnce({ api_key: apiKey })
    await input.trigger('click')
    await wrapper.findAll('[role=option]')[0].trigger('click')
    await flushPromises()
    expect(mocks.updateApiKeyGroup).toHaveBeenCalledWith(1, null)
    await input.trigger('click')
    await wrapper.findAll('[role=option]')[0].trigger('click')
    expect(mocks.updateApiKeyGroup).toHaveBeenCalledTimes(1)
  })

  it('selects by keyboard and reports automatically granted group access', async () => {
    const wrapper = await mountModal(390)
    mocks.updateApiKeyGroup.mockResolvedValueOnce({ api_key: { ...apiKey, group_id: 7 }, auto_granted_group_access: true, granted_group_name: 'Beta' })
    const input = wrapper.get<HTMLInputElement>('[role=combobox]')
    await input.trigger('click')
    await input.setValue('Bet')
    await input.trigger('keydown', { key: 'Enter' })
    await flushPromises()
    expect(mocks.updateApiKeyGroup).toHaveBeenCalledWith(1, 7)
    expect(mocks.showSuccess).toHaveBeenCalledWith('admin.users.groupChangedWithGrant')
    expect(input.element.value).toBe('Beta')
  })
})
