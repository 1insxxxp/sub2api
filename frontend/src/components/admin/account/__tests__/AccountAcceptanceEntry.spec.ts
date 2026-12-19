import { afterEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, mount } from '@vue/test-utils'
import AccountActionMenu from '../AccountActionMenu.vue'
import AccountBulkActionsBar from '../AccountBulkActionsBar.vue'
import type { Account } from '@/types'
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))
enableAutoUnmount(afterEach)
describe('acceptance entry permissions', () => {
  it('only offers the client-visible group catalog when enabled for an administrator', async () => {
    const account = { id: 7, platform: 'gemini', type: 'apikey', group_ids: [9] } as Account
    const wrapper = mount(AccountActionMenu, {
      props: { show: true, account, anchorRect: new DOMRect(), canViewClientModels: false },
      global: { stubs: { teleport: true, Icon: true } }
    })
    expect(wrapper.find('[data-testid="client-models"]').exists()).toBe(false)
    await wrapper.setProps({ canViewClientModels: true })
    await wrapper.get('[data-testid="client-models"]').trigger('click')
    expect(wrapper.emitted('client-models')).toEqual([[account]])
    expect(wrapper.emitted('close')).toHaveLength(1)
  })
  it('only enables the full-admin single account acceptance entry and keeps connection test', async () => {
    const account = { id: 7, platform: 'gemini', type: 'apikey' } as Account
    const wrapper = mount(AccountActionMenu, { props: { show: true, account, anchorRect: new DOMRect(), canAccept: false }, global: { stubs: { teleport: true, Icon: true } } })
    expect(wrapper.find('[data-testid="account-acceptance"]').exists()).toBe(false)
    await wrapper.setProps({ canAccept: true })
    await wrapper.get('[data-testid="account-acceptance"]').trigger('click')
    expect(wrapper.emitted('acceptance')).toEqual([[account]])
    expect(wrapper.text()).toContain('admin.accounts.testConnection')
  })
  it('shows wallet token fill only for eligible accounts and enabled administrators', async () => {
    const account = { id: 8, platform: 'openai', type: 'upstream' } as Account
    const wrapper = mount(AccountActionMenu, {
      props: { show: true, account, anchorRect: new DOMRect(), canFillWalletToken: false },
      global: { stubs: { teleport: true, Icon: true } }
    })
    expect(wrapper.find('[data-testid="wallet-token-fill"]').exists()).toBe(false)
    await wrapper.setProps({ canFillWalletToken: true })
    await wrapper.get('[data-testid="wallet-token-fill"]').trigger('click')
    expect(wrapper.emitted('wallet-token-fill')).toEqual([[account]])

    await wrapper.setProps({ account: { ...account, type: 'oauth' } as Account })
    expect(wrapper.find('[data-testid="wallet-token-fill"]').exists()).toBe(false)
  })
  it('only offers batch acceptance to full admins with selected accounts', async () => {
    const wrapper = mount(AccountBulkActionsBar, { props: { selectedIds: [], totalResults: 2, selectingAll: false, allResultsSelected: false, canAccept: true } })
    expect(wrapper.find('[data-testid="bulk-acceptance"]').exists()).toBe(false)
    await wrapper.setProps({ selectedIds: [7] })
    await wrapper.get('[data-testid="bulk-acceptance"]').trigger('click')
    expect(wrapper.emitted('acceptance')).toHaveLength(1)
    await wrapper.setProps({ canAccept: false })
    expect(wrapper.find('[data-testid="bulk-acceptance"]').exists()).toBe(false)
  })
})
