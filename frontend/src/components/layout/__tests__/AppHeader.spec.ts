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
      user: { id: 4, username: 'alice', email: 'alice@example.com', role: 'user', balance: 9.99 },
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
        Icon: { props: ['name'], template: '<span :data-icon="name" />' },
        PublicPreferences: {
          props: ['showTheme'],
          template: '<div data-test="public-preferences" :data-show-theme="String(showTheme)"><button data-test="locale-switcher-trigger">Language</button></div>',
        },
        HeaderBalance: { props: ['amount'], template: '<div class="header-balance" data-test="header-balance">{{ amount }}</div>' },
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
  it('places the balance before the language, theme and announcement controls', () => {
    mobileMatch.value = false
    const wrapper = mountHeader()

    expect(wrapper.find('[data-test="header-sidebar-toggle"]').exists()).toBe(true)
    expect(wrapper.find('[data-test="locale-switcher-trigger"]').exists()).toBe(true)
    expect(wrapper.get('[data-test="public-preferences"]').attributes('data-show-theme')).toBe('false')
    expect(wrapper.find('[data-test="header-theme-toggle"]').exists()).toBe(true)
    expect(wrapper.find('[data-test="header-balance"]').text()).toBe('9.99')
    expect(wrapper.find('[data-test="announcement-trigger"]').exists()).toBe(true)
    expect(wrapper.find('[aria-label="common.userMenu"]').exists()).toBe(false)
    const actions = wrapper.get('.app-header-actions').findAll(':scope > [data-test]')
    expect(actions.map(item => item.attributes('data-test'))).toEqual([
      'header-balance',
      'header-locale-switcher',
      'header-theme-toggle',
      'announcement-trigger',
    ])
  })

  it('toggles the desktop sidebar from the leftmost header control', async () => {
    mobileMatch.value = false
    state.app.sidebarCollapsed = false
    const wrapper = mountHeader()

    const toggle = wrapper.get('[data-test="header-sidebar-toggle"]')
    expect(toggle.attributes('aria-expanded')).toBe('true')
    expect(toggle.get('[data-icon]').attributes('data-icon')).toBe('panelLeftClose')
    await toggle.trigger('click')

    expect(state.app.toggleSidebar).toHaveBeenCalledOnce()
    expect(state.app.toggleMobileSidebar).not.toHaveBeenCalled()
  })

  it('shows the open-panel icon when the desktop sidebar is collapsed', () => {
    mobileMatch.value = false
    state.app.sidebarCollapsed = true
    const wrapper = mountHeader()

    expect(wrapper.get('[data-test="header-sidebar-toggle"] [data-icon]').attributes('data-icon')).toBe('panelLeftOpen')
  })

  it('opens the mobile navigation drawer from the same control', async () => {
    mobileMatch.value = true
    state.app.mobileOpen = false
    const wrapper = mountHeader()

    const toggle = wrapper.get('[data-test="header-sidebar-toggle"]')
    expect(toggle.attributes('aria-expanded')).toBe('false')
    expect(toggle.get('[data-icon]').attributes('data-icon')).toBe('menu')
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
    expect(wrapper.findAll('.app-header-actions button')).toHaveLength(3)
    expect(wrapper.get('.app-header-divider').attributes('aria-hidden')).toBe('true')
  })
})
