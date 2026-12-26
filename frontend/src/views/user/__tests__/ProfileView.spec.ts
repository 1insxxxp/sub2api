import { flushPromises, mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import ProfileView from '@/views/user/ProfileView.vue'

const {
  fetchPublicSettingsMock,
  refreshUserMock,
  authState
} = vi.hoisted(() => ({
  fetchPublicSettingsMock: vi.fn(),
  refreshUserMock: vi.fn(),
  authState: {
    user: null as Record<string, unknown> | null,
    refreshUser: vi.fn()
  }
}))

vi.mock('@/stores/auth', () => ({
  useAuthStore: () => authState
}))

vi.mock('@/stores/app', () => ({
  useAppStore: () => ({
    fetchPublicSettings: fetchPublicSettingsMock
  })
}))

vi.mock('@/utils/format', () => ({
  formatDate: () => 'April 2026'
}))

vi.mock('vue-router', () => ({
  useRoute: () => ({ hash: '' })
}))

vi.mock('vue-i18n', async (importOriginal) => {
  const actual = await importOriginal<typeof import('vue-i18n')>()
  return {
    ...actual,
    useI18n: () => ({
      t: (key: string) => key
    })
  }
})

describe('ProfileView', () => {
  beforeEach(() => {
    refreshUserMock.mockReset()
    fetchPublicSettingsMock.mockReset()
    refreshUserMock.mockResolvedValue(undefined)
    authState.refreshUser = refreshUserMock
    authState.user = {
      id: 1,
      username: 'alice',
      email: 'alice@example.com',
      role: 'user',
      balance: 10,
      concurrency: 2,
      status: 'active',
      allowed_groups: null,
      balance_notify_enabled: true,
      balance_notify_threshold: null,
      balance_notify_extra_emails: [],
      created_at: '2026-04-20T00:00:00Z',
      updated_at: '2026-04-20T00:00:00Z'
    }
    fetchPublicSettingsMock.mockResolvedValue({
      contact_info: '',
      balance_low_notify_enabled: false,
      balance_low_notify_threshold: 0,
      linuxdo_oauth_enabled: true,
      wechat_oauth_enabled: true,
      wechat_oauth_open_enabled: true,
      wechat_oauth_mp_enabled: false,
      oidc_oauth_enabled: true,
      oidc_oauth_provider_name: 'OIDC'
    })
  })

  function mountProfile() {
    return mount(ProfileView, {
      global: {
        stubs: {
          AppLayout: { template: '<div><slot /></div>' },
          StatCard: { template: '<div class="stat-card" />' },
          ProfileInfoCard: { template: '<div data-testid="profile-info-card" />' },
          ProfileBalanceNotifyCard: { template: '<div data-testid="profile-balance-notify-card" />' },
          ProfilePasswordForm: { template: '<div data-testid="profile-password-form" />' },
          ProfileTotpCard: { template: '<div data-testid="profile-totp-card" />' },
          ProfileDangerZoneCard: { template: '<div data-testid="profile-danger-zone-card" />' },
          Icon: true
        }
      }
    })
  }

  it('renders the themed account-center profile shell without separate stat cards', async () => {
    const wrapper = mountProfile()

    await flushPromises()

    expect(wrapper.findAll('.stat-card')).toHaveLength(0)
    const shell = wrapper.get('[data-testid="profile-shell"]')
    expect(shell.classes()).toContain('profile-account-shell')
    expect(shell.classes()).toContain('max-w-6xl')
    expect(shell.html()).toContain('profile-info-card')
    expect(shell.html()).toContain('profile-password-form')
    expect(shell.html()).toContain('profile-totp-card')
    expect(shell.html()).toContain('profile-danger-zone-card')
  })

  it('organizes profile controls inside the settings workspace navigation', async () => {
    const wrapper = mountProfile()

    await flushPromises()

    expect(wrapper.find('.user-settings-layout').exists()).toBe(true)
    expect(wrapper.get('[aria-label="profile.settingsNavigation.label"]').findAll('a')).toHaveLength(4)
    expect(wrapper.find('#settings-profile').exists()).toBe(true)
    expect(wrapper.find('#settings-security').exists()).toBe(true)
    expect(wrapper.find('#settings-notifications').exists()).toBe(true)
    expect(wrapper.find('#settings-account').exists()).toBe(true)
  })

  it('keeps the settings title in the workspace header instead of duplicating it in the content', async () => {
    const wrapper = mountProfile()

    await flushPromises()

    expect(wrapper.find('.p-page-header').exists()).toBe(false)
    expect(wrapper.find('[data-page-heading]').exists()).toBe(false)
  })

  it('hides the self-service deletion control when the site has disabled it', async () => {
    fetchPublicSettingsMock.mockResolvedValue({ account_deletion_enabled: false })
    const wrapper = mountProfile()

    await flushPromises()

    expect(wrapper.find('[data-testid="profile-danger-zone-card"]').exists()).toBe(false)
    expect(wrapper.get('[aria-label="profile.settingsNavigation.label"]').findAll('a')).toHaveLength(3)
    expect(fetchPublicSettingsMock).toHaveBeenCalledWith(true)
  })
})
