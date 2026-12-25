import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import type { AdminGroup, AdminUser } from '@/types'
import GroupReplaceModal from '../GroupReplaceModal.vue'

const mocks = vi.hoisted(() => ({ replaceGroup: vi.fn(), showError: vi.fn(), showSuccess: vi.fn() }))
vi.mock('@/api/admin', () => ({ adminAPI: { users: { replaceGroup: mocks.replaceGroup } } }))
vi.mock('@/stores/app', () => ({ useAppStore: () => mocks }))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))
enableAutoUnmount(afterEach)
afterEach(() => vi.restoreAllMocks())
beforeEach(() => {
  vi.clearAllMocks()
  vi.spyOn(console, 'error').mockImplementation(() => {})
})

async function selectGroup() {
  const wrapper = mount(GroupReplaceModal, {
    props: {
      show: true, user: { id: 10 } as AdminUser, oldGroup: { id: 1, name: 'Old' },
      allGroups: [{ id: 2, name: 'New', status: 'active', is_exclusive: true, subscription_type: 'standard' } as AdminGroup]
    },
    global: { stubs: {
      BaseDialog: { props: ['show'], template: '<div v-if="show"><slot /><slot name="footer" /></div>' }, Icon: true
    } }
  })
  await wrapper.get('[role=combobox]').trigger('click')
  await wrapper.get('[role=option]').trigger('click')
  return wrapper
}

describe('GroupReplaceModal feedback', () => {
  it('does not offer public, inactive, subscription or current groups, or submit a removed target', async () => {
    const wrapper = await selectGroup()
    const group = wrapper.props('allGroups')[0]
    await wrapper.setProps({ allGroups: [
      { ...group, id: 1 }, { ...group, id: 3, is_exclusive: false }, { ...group, id: 4, status: 'inactive' },
      { ...group, id: 5, subscription_type: 'subscription' },
    ] })
    expect(wrapper.find('[role=combobox]').exists()).toBe(false)
    const submit = wrapper.get('button[data-variant=primary]')
    expect(submit.attributes('disabled')).toBeDefined()
    await submit.trigger('click')
    expect(mocks.replaceGroup).not.toHaveBeenCalled()
  })
  it.each([
    [{ message: 'Group is unavailable' }, 'Group is unavailable'],
    [{ response: { data: { detail: 'Permission denied' } } }, 'Permission denied'],
    [{}, 'common.error']
  ])('shows API errors and keeps the dialog available for retry', async (error, message) => {
    mocks.replaceGroup.mockRejectedValueOnce(error)
    const wrapper = await selectGroup()
    await wrapper.get('button[data-variant=primary]').trigger('click')
    await flushPromises()
    expect(mocks.showError).toHaveBeenCalledWith(message)
    expect(wrapper.emitted('success')).toBeUndefined()
    expect(wrapper.emitted('close')).toBeUndefined()
    expect(wrapper.get('button[data-variant=primary]').attributes('disabled')).toBeUndefined()
  })

  it('ignores the previous migration when another user is selected', async () => {
    let finish!: () => void
    mocks.replaceGroup.mockReturnValueOnce(new Promise(resolve => {
      finish = () => resolve({ migrated_keys: 1 })
    }))
    const wrapper = await selectGroup()
    await wrapper.get('button[data-variant=primary]').trigger('click')
    expect(mocks.replaceGroup).toHaveBeenCalledWith(10, 1, 2)
    await wrapper.setProps({ user: { id: 11 } as AdminUser })
    finish()
    await flushPromises()
    expect(mocks.showSuccess).not.toHaveBeenCalled()
    expect(wrapper.emitted('success')).toBeUndefined()
    expect(wrapper.emitted('close')).toBeUndefined()
    expect(wrapper.find('.replacement-preview').exists()).toBe(false)
  })

  it('still reports successful migrations and closes', async () => {
    mocks.replaceGroup.mockResolvedValueOnce({ migrated_keys: 3 })
    const wrapper = await selectGroup()
    await wrapper.get('button[data-variant=primary]').trigger('click')
    await flushPromises()
    expect(mocks.replaceGroup).toHaveBeenCalledWith(10, 1, 2)
    expect(mocks.showSuccess).toHaveBeenCalledWith('admin.users.replaceGroupSuccess')
    expect(mocks.showError).not.toHaveBeenCalled()
    expect(wrapper.emitted('success')).toHaveLength(1)
    expect(wrapper.emitted('close')).toHaveLength(1)
  })
})
