import '@/views/user/__tests__/nativeDialog'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import ProfilePasskeyCard from '../ProfilePasskeyCard.vue'

const mocks = vi.hoisted(() => ({
  list: vi.fn(), register: vi.fn(), rename: vi.fn(), remove: vi.fn(),
  supported: vi.fn(), showSuccess: vi.fn(), showError: vi.fn()
}))
vi.mock('@/api', () => ({ passkeyAPI: { ...mocks, isSupported: mocks.supported } }))
vi.mock('@/stores/app', () => ({ useAppStore: () => mocks }))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))
enableAutoUnmount(afterEach)

const credential = { id: 7, name: 'Laptop', backup: true, created_at: '2026-12-01', last_used_at: '2026-12-21' }

beforeEach(() => {
  vi.resetAllMocks()
  mocks.supported.mockReturnValue(true)
  mocks.list.mockResolvedValue([{ ...credential }])
  mocks.register.mockResolvedValue({})
  mocks.rename.mockResolvedValue(undefined)
  mocks.remove.mockResolvedValue(undefined)
})

async function open() {
  const wrapper = mount(ProfilePasskeyCard, { props: { enabled: true }, attachTo: document.body })
  await flushPromises()
  return wrapper
}

describe('ProfilePasskeyCard', () => {
  it('does not request credentials when the feature is disabled', async () => {
    const wrapper = mount(ProfilePasskeyCard, { props: { enabled: false } })
    await flushPromises()
    expect(mocks.list).not.toHaveBeenCalled()
    expect(wrapper.text()).toContain('profile.passkey.featureDisabled')
    expect(wrapper.text()).not.toContain('profile.passkey.empty')
  })

  it('retains credentials and offers retry after refresh failure', async () => {
    const wrapper = await open()
    expect(wrapper.text()).toContain('Laptop')
    mocks.list.mockRejectedValueOnce({ message: 'Unavailable' })
    await wrapper.setProps({ enabled: false })
    await wrapper.setProps({ enabled: true })
    await flushPromises()
    expect(wrapper.find('.p-error-state').exists()).toBe(true)
    await wrapper.get('.p-error-state button').trigger('click')
    await flushPromises()
    expect(wrapper.find('.p-error-state').exists()).toBe(false)
    expect(wrapper.text()).toContain('Laptop')
  })

  it('renames in a shared dialog and keeps the draft on failure', async () => {
    const wrapper = await open()
    await wrapper.get('button[aria-label="common.edit"]').trigger('click')
    const dialog = wrapper.findAll('dialog').find(item => item.attributes('open') !== undefined)!
    expect(dialog.classes()).toContain('p-dialog')
    expect(dialog.get<HTMLInputElement>('input').element.value).toBe('Laptop')
    await dialog.get('input').setValue('  Desktop  ')
    mocks.rename.mockRejectedValueOnce({ message: 'Unavailable' })
    await dialog.get('form').trigger('submit')
    await flushPromises()
    expect(mocks.rename).toHaveBeenCalledWith(7, 'Desktop')
    expect(dialog.get<HTMLInputElement>('input').element.value).toBe('  Desktop  ')
    expect(mocks.showError).toHaveBeenCalledWith('profile.passkey.renameFailed')
    await dialog.get('form').trigger('submit')
    await flushPromises()
    expect(wrapper.text()).toContain('Desktop')
    expect(dialog.attributes('open')).toBeUndefined()
  })

  it('skips unchanged names and clears cancelled drafts', async () => {
    const wrapper = await open()
    await wrapper.get('button[aria-label="common.edit"]').trigger('click')
    const dialog = wrapper.findAll('dialog')[0]!
    await dialog.get('form').trigger('submit')
    expect(mocks.rename).not.toHaveBeenCalled()
    await wrapper.get('button[aria-label="common.edit"]').trigger('click')
    await dialog.get('input').setValue('Draft')
    await dialog.get('button[aria-label="common.close"]').trigger('click')
    await wrapper.get('button[aria-label="common.edit"]').trigger('click')
    expect(dialog.get<HTMLInputElement>('input').element.value).toBe('Laptop')
  })

  it('requires the current password to delete and permits retry', async () => {
    const wrapper = await open()
    await wrapper.get('button[aria-label="common.delete"]').trigger('click')
    const dialog = wrapper.findAll('dialog')[1]!
    expect(dialog.get('button[type="submit"]').attributes('disabled')).toBeDefined()
    await dialog.get('input').setValue('wrong-password')
    mocks.remove.mockRejectedValueOnce({ message: 'Incorrect password' })
    await dialog.get('form').trigger('submit')
    await flushPromises()
    expect(mocks.remove).toHaveBeenCalledWith(7, 'wrong-password')
    expect(mocks.showError).toHaveBeenCalledWith('Incorrect password')
    expect(dialog.attributes('open')).toBeDefined()
    await dialog.get('input').setValue('correct-password')
    await dialog.get('form').trigger('submit')
    await flushPromises()
    expect(wrapper.text()).toContain('profile.passkey.empty')
    expect(dialog.attributes('open')).toBeUndefined()
  })

  it('preserves password verification for registration', async () => {
    const wrapper = await open()
    const add = wrapper.findAll('button').find(item => item.text() === 'profile.passkey.add')!
    await add.trigger('click')
    expect(wrapper.get('.profile-inset [type="submit"]').attributes('disabled')).toBeDefined()
    await wrapper.get('#passkey-name').setValue('  Phone  ')
    await wrapper.get('#passkey-add-password').setValue('current-password')
    await wrapper.get('.profile-inset').trigger('submit')
    await flushPromises()
    expect(mocks.register).toHaveBeenCalledWith('Phone', 'current-password')
    expect(wrapper.find('#passkey-add-password').exists()).toBe(false)
    expect(mocks.list).toHaveBeenCalledTimes(2)
  })

  it('allows viewing credentials in an unsupported browser without offering registration', async () => {
    mocks.supported.mockReturnValue(false)
    const wrapper = await open()
    expect(wrapper.text()).toContain('profile.passkey.unsupported')
    expect(wrapper.text()).toContain('Laptop')
    expect(wrapper.find('.profile-start-action').exists()).toBe(false)
  })
})
