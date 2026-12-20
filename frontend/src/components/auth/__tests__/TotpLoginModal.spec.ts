import { flushPromises, mount } from '@vue/test-utils'
import { useStepUp } from '@/composables/useStepUp'
import TotpStepUpDialog from '@/components/auth/TotpStepUpDialog.vue'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import TotpLoginModal from '@/components/auth/TotpLoginModal.vue'

const { showErrorMock, verify } = vi.hoisted(() => ({
  verify: vi.fn(),
  showErrorMock: vi.fn(),
}))

vi.mock('@/api', () => ({ totpAPI: { stepUp: verify } }))
vi.mock('vue-i18n', async () => ({
  ...await vi.importActual<typeof import('vue-i18n')>('vue-i18n'),
  useI18n: () => ({
    t: (key: string) => key,
  }),
}))

vi.mock('@/stores', () => ({
  useAppStore: () => ({
    showError: (...args: any[]) => showErrorMock(...args),
  }),
}))

describe('TotpLoginModal', () => {
  beforeEach(() => {
    showErrorMock.mockReset()
    verify.mockReset()
  })

  const global = { stubs: { PDialog: { props: { open: Boolean }, template: '<div v-if="open"><slot/><slot name="footer"/></div>' } } }

  it('accepts a pasted code with leading zeros and locks the field during verification', async () => {
    const wrapper = mount(TotpLoginModal, { global, props: { tempToken: 'fixture' } })
    const input = wrapper.get('input[autocomplete=one-time-code]')
    await input.trigger('paste', { clipboardData: { getData: () => '00 1234' } })
    expect(wrapper.emitted('verify')).toEqual([['001234']])
    wrapper.vm.setVerifying(true)
    await flushPromises()
    expect(input.attributes('disabled')).toBeDefined()
    expect(wrapper.get('button').attributes('disabled')).toBeDefined()
    wrapper.vm.setError('invalid')
    wrapper.vm.setVerifying(false)
    await flushPromises()
    expect((input.element as HTMLInputElement).value).toEqual('')
    await input.setValue('321654')
    expect(wrapper.emitted('verify')).toEqual([['001234'], ['321654']])
    wrapper.unmount()
  })

  it('retries a rejected step-up code, then clears it before another prompt', async () => {
    const controller = useStepUp()
    const wrapper = mount(TotpStepUpDialog, { global, props: { controller } })
    verify.mockRejectedValueOnce(new Error('Incorrect code')).mockResolvedValueOnce({})
    const pending = controller.prompt()
    await flushPromises()
    const input = wrapper.get('input')
    await input.setValue('123abc')
    expect(verify).not.toHaveBeenCalled()
    await input.setValue('001234')
    await flushPromises()
    expect(showErrorMock).toHaveBeenCalledWith('Incorrect code')
    expect((input.element as HTMLInputElement).value).toBe('')
    await input.setValue('321654')
    await expect(pending).resolves.toBe(true)
    expect(verify.mock.calls).toEqual([['001234'], ['321654']])
    const reopened = controller.prompt()
    await flushPromises()
    expect((wrapper.get('input').element as HTMLInputElement).value).toBe('')
    await wrapper.get('button').trigger('click')
    await expect(reopened).resolves.toBe(false)
    wrapper.unmount()
  })

  it('sends verification errors to toast and does not render inline red text', async () => {
    const wrapper = mount(TotpLoginModal, {
      global,
      props: {
        tempToken: 'temp-token',
        userEmailMasked: 'u***@example.com',
      },
    })

    ;(wrapper.vm as unknown as { setError: (message: string) => void }).setError('Invalid code')
    await wrapper.vm.$nextTick()

    expect(showErrorMock).toHaveBeenCalledWith('Invalid code')
    expect(wrapper.text()).not.toContain('Invalid code')
    expect(wrapper.find('.bg-red-50').exists()).toBe(false)
  })
})
