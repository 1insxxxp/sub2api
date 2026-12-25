import { mount } from '@vue/test-utils'
import { defineComponent, h, nextTick, ref } from 'vue'
import { describe, expect, it, vi } from 'vitest'
import { useActionConfirmation } from '../useActionConfirmation'
import { useAccountErrorCodes } from '@/components/account/useAccountErrorCodes'

vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))
const store = vi.hoisted(() => ({ showInfo: vi.fn(), showError: vi.fn() }))
vi.mock('@/stores/app', () => ({ useAppStore: () => store }))

function setup() {
  const target = ref(1)
  let controller!: ReturnType<typeof useActionConfirmation>
  const wrapper = mount(defineComponent({
    setup() {
      controller = useActionConfirmation(target)
      return () => h(controller.ActionConfirmation)
    }
  }), { attachTo: document.body })
  return { wrapper, target, ask: controller.ask }
}

const decision = { action: 'Remove', subject: 'A', message: 'Remove this item?' }

describe('action confirmation', () => {
  it('keeps one decision, focuses cancel, and never forwards Escape to a legacy parent', async () => {
    const { ask, wrapper } = setup()
    const answer = ask(decision)
    expect(await ask({ ...decision, subject: 'B' })).toBe(false)
    expect(wrapper.get('h2').text()).toBe('Remove · A')
    const cancel = wrapper.get('[data-confirm-cancel]')
    expect(document.activeElement).toBe(cancel.element)
    const parent = vi.fn()
    document.addEventListener('keydown', parent)
    try {
      await cancel.trigger('keydown', { key: 'Escape' })
      expect(parent).not.toHaveBeenCalled()
      await wrapper.get('dialog').trigger('cancel')
      expect(await answer).toBe(false)
    } finally {
      document.removeEventListener('keydown', parent)
      wrapper.unmount()
    }
  })

  it('cancels on scope change or unmount and accepts only an explicit decision', async () => {
    const { ask, target, wrapper } = setup()
    const first = ask(decision)
    target.value++
    expect(await first).toBe(false)
    const second = ask({ ...decision, tone: 'neutral' })
    await nextTick()
    await wrapper.get('[data-confirm-action][data-variant="primary"]').trigger('click')
    expect(await second).toBe(true)
    const last = ask(decision)
    wrapper.unmount()
    expect(await last).toBe(false)
  })

  it.each([429, 529])('guards preset and manual entry of %i without losing cancelled input', async code => {
    const show = ref(true)
    let codes!: ReturnType<typeof useAccountErrorCodes>
    const wrapper = mount(defineComponent({
      setup() {
        codes = useAccountErrorCodes(show)
        return () => h(codes.ActionConfirmation)
      }
    }))
    codes.toggleErrorCode(401)
    expect(codes.selectedErrorCodes.value).toEqual([401])
    codes.customErrorCodeInput.value = code
    const cancelled = codes.addCustomErrorCode()
    await nextTick()
    expect(wrapper.get('.p-dialog-description').text()).toContain(`customErrorCodes${code}Warning`)
    await wrapper.get('[data-confirm-cancel]').trigger('click')
    await cancelled
    expect(codes.customErrorCodeInput.value).toBe(code)
    expect(codes.selectedErrorCodes.value).toEqual([401])
    const preset = codes.toggleErrorCode(code)
    await nextTick()
    await wrapper.get('[data-confirm-action]').trigger('click')
    await preset
    expect(codes.selectedErrorCodes.value).toEqual([401, code])
    codes.addCustomErrorCode()
    expect(store.showInfo).toHaveBeenCalledWith('admin.accounts.errorCodeExists')
    codes.toggleErrorCode(code)
    const manual = codes.addCustomErrorCode()
    await nextTick()
    await wrapper.get('[data-confirm-action]').trigger('click')
    await manual
    expect(codes.customErrorCodeInput.value).toBeNull()
    expect(codes.selectedErrorCodes.value).toEqual([401, code])
    wrapper.unmount()
  })
})
