import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import type { AdminUser } from '@/types'

import UserAllowedGroupsModal from '../UserAllowedGroupsModal.vue'

const { listGroups, updateUser, showSuccess, showError } = vi.hoisted(() => ({
  listGroups: vi.fn(),
  updateUser: vi.fn(),
  showSuccess: vi.fn(),
  showError: vi.fn(),
}))

enableAutoUnmount(afterEach)
afterEach(() => vi.restoreAllMocks())

vi.mock('@/api/admin', () => ({
  adminAPI: {
    groups: {
      list: listGroups,
    },
    users: {
      update: updateUser,
    },
  },
}))

vi.mock('@/stores/app', () => ({
  useAppStore: () => ({
    showSuccess,
    showError,
  }),
}))

vi.mock('vue-i18n', async () => {
  const actual = await vi.importActual<typeof import('vue-i18n')>('vue-i18n')
  return {
    ...actual,
    useI18n: () => ({
      t: (key: string, params?: Record<string, unknown>) =>
        params ? `${key}:${JSON.stringify(params)}` : key,
    }),
  }
})

const BaseDialogStub = {
  props: ['show', 'title', 'width'],
  template: '<div v-if="show"><slot /><slot name="footer" /></div>',
}

function mountModal() {
  return mount(UserAllowedGroupsModal, {
    props: {
      show: false,
      user: {
        id: 42,
        email: 'tester@example.com',
        allowed_groups: [1, 2],
        restrict_public_groups: true,
        group_rates: {},
      } as never,
    },
    global: {
      stubs: {
        BaseDialog: BaseDialogStub,
        PlatformIcon: true,
      },
    },
  })
}

describe('UserAllowedGroupsModal group selection', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    updateUser.mockResolvedValue(undefined)
    listGroups.mockResolvedValue({
      items: [
        {
          id: 1,
          name: 'Exclusive Alpha',
          platform: 'claude',
          is_exclusive: true,
          rate_multiplier: 1.2,
          subscription_type: 'standard',
          status: 'active',
        },
        {
          id: 2,
          name: 'Public Beta',
          platform: 'gemini',
          is_exclusive: false,
          rate_multiplier: 1,
          subscription_type: 'standard',
          status: 'active',
        },
      ],
    })
  })

  it('uses the shared checkbox for each selectable group and the public restriction', async () => {
    const wrapper = mountModal()
    await wrapper.setProps({ show: true })
    await flushPromises()

    const inputs = wrapper.findAll<HTMLInputElement>('.p-check input[type="checkbox"]')
    expect(inputs).toHaveLength(3)
    expect(inputs.every(input => input.element.checked)).toBe(true)
    await wrapper.get('input[aria-label="Exclusive Alpha"]').setValue(false)
    await wrapper.get('button[data-variant=primary]').trigger('click')
    expect(updateUser).toHaveBeenCalledWith(42, expect.objectContaining({ allowed_groups: [2] }))
  })

  it('saves public group selection through the custom checkbox', async () => {
    const wrapper = mountModal()
    await wrapper.setProps({ show: true })
    await flushPromises()

    const publicCheckbox = wrapper.get('input[aria-label="Public Beta"]')
    expect((publicCheckbox.element as HTMLInputElement).checked).toBe(true)
    await publicCheckbox.setValue(false)
    await wrapper.get('button[data-variant=primary]').trigger('click')
    await flushPromises()

    expect(updateUser).toHaveBeenCalledWith(42, {
      allowed_groups: [1], restrict_public_groups: true, group_rates: undefined,
    })
  })

  it('restores public availability when restriction is disabled and re-enabled', async () => {
    const wrapper = mountModal()
    await wrapper.setProps({ show: true })
    await flushPromises()
    await wrapper.get('input[aria-label="Public Beta"]').setValue(false)

    const restriction = wrapper.get('[data-test=restrict-public]')
    await restriction.setValue(false)
    expect(wrapper.find('input[aria-label="Public Beta"]').exists()).toBe(false)
    await wrapper.get('button[data-variant=primary]').trigger('click')
    await flushPromises()
    expect(updateUser).toHaveBeenLastCalledWith(42, {
      allowed_groups: [1], restrict_public_groups: false, group_rates: undefined,
    })

    await restriction.setValue(true)
    expect((wrapper.get('input[aria-label="Public Beta"]').element as HTMLInputElement).checked).toBe(true)
    await wrapper.get('button[data-variant=primary]').trigger('click')
    await flushPromises()
    expect(updateUser).toHaveBeenLastCalledWith(42, {
      allowed_groups: [1, 2], restrict_public_groups: true, group_rates: undefined,
    })
  })
})

const response = { items: [{ id: 7, name: 'Exclusive', platform: 'openai', is_exclusive: true, subscription_type: 'standard', status: 'active', rate_multiplier: 1 }] }
async function openDialog() {
  const wrapper = mount(UserAllowedGroupsModal, {
    props: { show: false, user: { id: 1, email: 'user@example.com', allowed_groups: [7], group_rates: { 7: 0.5 } } as AdminUser },
    global: { stubs: { BaseDialog: { props: ['show'], template: '<div v-if="show"><slot /><slot name="footer" /></div>' }, PlatformIcon: true } }
  })
  await wrapper.setProps({ show: true })
  return wrapper
}

describe('UserAllowedGroupsModal load readiness', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    vi.spyOn(console, 'error').mockImplementation(() => {})
    listGroups.mockResolvedValue(response)
    updateUser.mockResolvedValue(undefined)
  })

  it('cannot save an empty configuration while groups are loading', async () => {
    let resolve!: (value: typeof response) => void
    listGroups.mockReturnValueOnce(new Promise(res => { resolve = res }))
    const wrapper = await openDialog()
    const save = wrapper.get('button[data-variant=primary]')
    expect(save.attributes('disabled')).toBeDefined()
    await save.trigger('click')
    expect(updateUser).not.toHaveBeenCalled()
    resolve(response)
    await flushPromises()
    expect(save.attributes('disabled')).toBeUndefined()
  })

  it('cannot save after loading fails', async () => {
    listGroups.mockRejectedValueOnce(new Error('Offline'))
    const wrapper = await openDialog()
    await flushPromises()
    const save = wrapper.get('button[data-variant=primary]')
    expect(save.attributes('disabled')).toBeDefined()
    await save.trigger('click')
    expect(updateUser).not.toHaveBeenCalled()
  })

  it('does not reuse a previous successful load after reopening fails', async () => {
    const wrapper = await openDialog()
    await flushPromises()
    await wrapper.setProps({ show: false })
    listGroups.mockRejectedValueOnce(new Error('Offline'))
    await wrapper.setProps({ show: true })
    await flushPromises()
    expect(wrapper.get('button[data-variant=primary]').attributes('disabled')).toBeDefined()
    expect(updateUser).not.toHaveBeenCalled()
  })

  it('preserves existing grants and rates on a successful save', async () => {
    const wrapper = await openDialog()
    await flushPromises()
    await wrapper.get('button[data-variant=primary]').trigger('click')
    await flushPromises()
    expect(updateUser).toHaveBeenCalledWith(1, { allowed_groups: [7], restrict_public_groups: false, group_rates: { 7: 0.5 } })
    expect(wrapper.emitted('success')).toHaveLength(1)
  })

  it('blocks invalid rates, but explicitly clears an existing override when blank', async () => {
    const wrapper = await openDialog()
    await flushPromises()
    const rate = wrapper.get('#group-custom-rate-7')
    const save = wrapper.get('button[data-variant=primary]')
    await rate.setValue('0.0001')
    expect(rate.attributes('aria-invalid')).toBe('true')
    expect(save.attributes('disabled')).toBeDefined()
    await save.trigger('click')
    expect(updateUser).not.toHaveBeenCalled()
    await rate.setValue('')
    await save.trigger('click')
    expect(updateUser).toHaveBeenCalledWith(1, expect.objectContaining({ group_rates: { 7: null } }))
  })

  it('clears the previous user on a failed switch and retries for the new user', async () => {
    const wrapper = await openDialog()
    await flushPromises()
    listGroups.mockRejectedValueOnce(new Error('Offline'))
    await wrapper.setProps({ user: { id: 2, email: 'new@example.invalid' } as AdminUser })
    await flushPromises()
    expect(wrapper.find('#group-custom-rate-7').exists()).toBe(false)
    expect(wrapper.get('button[data-variant=primary]').attributes('disabled')).toBeDefined()
    await wrapper.get('[role=alert] button').trigger('click')
    await flushPromises()
    await wrapper.get('button[data-variant=primary]').trigger('click')
    expect(updateUser).toHaveBeenCalledWith(2, { allowed_groups: [], restrict_public_groups: false, group_rates: undefined })
  })
})
