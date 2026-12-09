import { afterEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import WalletTokenFillDialog from '../WalletTokenFillDialog.vue'

const { previewWalletTokenFill, fillWalletAccessToken } = vi.hoisted(() => ({
  previewWalletTokenFill: vi.fn(),
  fillWalletAccessToken: vi.fn()
}))

vi.mock('@/api/admin', () => ({
  adminAPI: {
    accounts: { previewWalletTokenFill, fillWalletAccessToken }
  }
}))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))

enableAutoUnmount(afterEach)

describe('WalletTokenFillDialog', () => {
  it('previews matches, submits the secret, clears it and emits completion', async () => {
    previewWalletTokenFill.mockResolvedValue({
      account_id: 5,
      base_url: 'https://api.example.com/v1?access_key=hidden',
      matched_count: 3,
      blank_count: 2,
      existing_count: 1
    })
    fillWalletAccessToken.mockResolvedValue({ updated_count: 2, skipped_count: 1 })

    const wrapper = mount(WalletTokenFillDialog, {
      props: { show: true, accountId: 5 },
      global: {
        stubs: {
          BaseDialog: { template: '<div><slot /><slot name="footer" /></div>' }
        }
      }
    })
    await flushPromises()

    expect(previewWalletTokenFill).toHaveBeenCalledWith(5)
    expect(wrapper.text()).toContain('2')
    expect(wrapper.get('[data-testid="wallet-token-base-url"]').text()).toBe('https://api.example.com/v1')

    const input = wrapper.get('[data-testid="wallet-token-input"]')
    expect(input.attributes('type')).toBe('password')
    await input.setValue('private-wallet-token')
    await wrapper.get('[data-testid="wallet-token-submit"]').trigger('click')
    await flushPromises()

    expect(fillWalletAccessToken).toHaveBeenCalledWith(5, 'private-wallet-token')
    expect((input.element as HTMLInputElement).value).toBe('')
    expect(wrapper.emitted('completed')).toHaveLength(1)
    expect(wrapper.text()).not.toContain('private-wallet-token')
    expect(wrapper.text()).toContain('admin.accounts.walletTokenFill.success')
  })
})
