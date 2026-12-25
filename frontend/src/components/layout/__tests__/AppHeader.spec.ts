import { mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { ref } from 'vue'
import AppHeader from '../AppHeader.vue'

const { state } = vi.hoisted(() => ({
  state: {
    app: {
      isDarkTheme: false,
      sidebarCollapsed: false,
      mobileOpen: false,
      cachedPublicSettings: null,
      toggleSidebar: vi.fn(),
      toggleMobileSidebar: vi.fn(),
      setTheme: vi.fn(),
    },
    auth: {
      user: { id: 4, username: 'alice', email: 'alice@example.com', role: 'user' },
      isAdmin: false,
    },
  },
}))
const mobileMatch = ref(false)

const route = {
  name: 'Dashboard',
  path: '/dashboard',
  meta: { titleKey: 'dashboard.title', descriptionKey: 'dashboard.welcomeMessage' },
  params: {},
}

vi.mock('@vueuse/core', () => ({ useMediaQuery: () => mobileMatch }))
vi.mock('vue-router', () => ({ useRoute: () => route }))
vi.mock('vue-i18n', async (importOriginal) => ({
  ...await importOriginal<typeof import('vue-i18n')>(),
  useI18n: () => ({ t: (key: string) => key }),
}))
vi.mock('@/stores', () => ({
  useAppStore: () => state.app,
  useAuthStore: () => state.auth,
}))
vi.mock('@/stores/adminSettings', () => ({ useAdminSettingsStore: () => ({ customMenuItems: [] }) }))

function mountHeader() {
  return mount(AppHeader, {
    global: {
      stubs: {
        Icon: { template: '<span />' },
        LocaleSwitcher: { template: '<button data-test="locale-switcher">Language</button>' },
        AnnouncementBell: { template: '<button data-test="announcement-trigger">Announcements</button>' },
      },
    },
  })
}

beforeEach(() => {
  vi.clearAllMocks()
  state.app.isDarkTheme = false
  state.app.sidebarCollapsed = false
  state.app.mobileOpen = false
  mobileMatch.value = false
})

describe('AppHeader navigation controls', () => {
  it('keeps navigation on the left and only locale, theme, and announcements on the right', () => {
    mobileMatch.value = false
    const wrapper = mountHeader()

    expect(wrapper.find('[data-test="header-sidebar-toggle"]').exists()).toBe(true)
    expect(wrapper.find('[data-test="locale-switcher"]').exists()).toBe(true)
    expect(wrapper.find('[data-test="header-theme-toggle"]').exists()).toBe(true)
    expect(wrapper.find('[data-test="announcement-trigger"]').exists()).toBe(true)
    expect(wrapper.find('[aria-label="common.userMenu"]').exists()).toBe(false)
    expect(wrapper.find('.app-header-balance-pill').exists()).toBe(false)
  })

  it('toggles the desktop sidebar from the leftmost header control', async () => {
    mobileMatch.value = false
    state.app.sidebarCollapsed = false
    const wrapper = mountHeader()

    const toggle = wrapper.get('[data-test="header-sidebar-toggle"]')
    expect(toggle.attributes('aria-expanded')).toBe('true')
    await toggle.trigger('click')

    expect(state.app.toggleSidebar).toHaveBeenCalledOnce()
    expect(state.app.toggleMobileSidebar).not.toHaveBeenCalled()
  })

  it('opens the mobile navigation drawer from the same control', async () => {
    mobileMatch.value = true
    state.app.mobileOpen = false
    const wrapper = mountHeader()

    const toggle = wrapper.get('[data-test="header-sidebar-toggle"]')
    expect(toggle.attributes('aria-expanded')).toBe('false')
    await toggle.trigger('click')

    expect(state.app.toggleMobileSidebar).toHaveBeenCalledOnce()
    expect(state.app.toggleSidebar).not.toHaveBeenCalled()
  })

  it('switches the current theme without adding another header action', async () => {
    mobileMatch.value = false
    state.app.isDarkTheme = false
    const wrapper = mountHeader()

    await wrapper.get('[data-test="header-theme-toggle"]').trigger('click')

    expect(state.app.setTheme).toHaveBeenCalledWith(true)
    expect(wrapper.findAll('.app-header-actions > *')).toHaveLength(3)
  })
})
