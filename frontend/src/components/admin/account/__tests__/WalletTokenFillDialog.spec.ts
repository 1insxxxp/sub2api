import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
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

const previewData = {
  account_id: 5,
  base_url: 'https://api.example.com/v1?access_key=hidden',
  matched_count: 3,
  blank_count: 2,
  existing_count: 1
}

function mountDialog() {
  return mount(WalletTokenFillDialog, {
    props: { show: true, accountId: 5 },
    global: { stubs: { BaseDialog: { template: '<div><slot /><slot name="footer" /></div>' } } }
  })
}

describe('WalletTokenFillDialog', () => {
  beforeEach(() => {
    vi.resetAllMocks()
    previewWalletTokenFill.mockResolvedValue(previewData)
  })

  it('previews matches, submits the secret, clears it and emits completion', async () => {
    fillWalletAccessToken.mockResolvedValue({ updated_count: 2, skipped_count: 1 })

    const wrapper = mountDialog()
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

  it('keeps preview failures visible and offers retry', async () => {
    previewWalletTokenFill.mockRejectedValueOnce(new Error('preview unavailable'))
    const wrapper = mountDialog()
    await flushPromises()
    expect(wrapper.get('[role="alert"]').text()).toContain('preview unavailable')
    const retry = wrapper.get('[role="alert"] button')
    expect(retry.text()).toBe('common.retry')
    await retry.trigger('click')
    await flushPromises()
    expect(previewWalletTokenFill).toHaveBeenCalledTimes(2)
    expect(wrapper.find('[role="alert"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="wallet-token-input"]').exists()).toBe(true)
  })

  it('shows all count labels and omits secret entry when nothing is blank', async () => {
    previewWalletTokenFill.mockResolvedValue({ ...previewData, blank_count: 0, existing_count: 3 })
    const wrapper = mountDialog()
    await flushPromises()
    expect(wrapper.findAll('.wallet-token-counts dt').map(item => item.text())).toEqual([
      'admin.accounts.walletTokenFill.matched',
      'admin.accounts.walletTokenFill.blank',
      'admin.accounts.walletTokenFill.existing'
    ])
    expect(wrapper.find('[data-testid="wallet-token-input"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="wallet-token-submit"]').exists()).toBe(false)
    expect(wrapper.get('[role="status"]').text()).toBe('admin.accounts.walletTokenFill.noBlank')
  })

  it('locks the input and submit while saving and retains the token after failure', async () => {
    let fail!: (error: Error) => void
    fillWalletAccessToken.mockImplementation(() => new Promise((_, reject) => { fail = reject }))
    const wrapper = mountDialog()
    await flushPromises()
    const input = wrapper.get('[data-testid="wallet-token-input"]')
    const submit = wrapper.get('[data-testid="wallet-token-submit"]')
    expect(submit.attributes('disabled')).toBeDefined()
    await input.setValue('synthetic-wallet-token')
    await submit.trigger('click')
    expect(input.attributes('disabled')).toBeDefined()
    expect(submit.attributes('disabled')).toBeDefined()
    await submit.trigger('click')
    expect(fillWalletAccessToken).toHaveBeenCalledTimes(1)
    fail(new Error('save unavailable'))
    await flushPromises()
    expect(input.attributes('disabled')).toBeUndefined()
    expect((input.element as HTMLInputElement).value).toBe('synthetic-wallet-token')
    expect(wrapper.get('[role="alert"]').text()).toContain('save unavailable')
    expect(wrapper.emitted('completed')).toBeUndefined()
  })

  it('ignores a preview resolved after the dialog has switched to another account', async () => {
    let finish!: (value: typeof previewData) => void
    previewWalletTokenFill.mockImplementationOnce(() => new Promise(resolve => { finish = resolve }))
    const wrapper = mountDialog()
    await wrapper.setProps({ accountId: 6 })
    await flushPromises()
    finish({ ...previewData, base_url: 'https://obsolete.example/v1' })
    await flushPromises()
    expect(wrapper.get('[data-testid="wallet-token-base-url"]').text()).toBe('https://api.example.com/v1')
    expect(wrapper.text()).not.toContain('obsolete.example')
  })
})
