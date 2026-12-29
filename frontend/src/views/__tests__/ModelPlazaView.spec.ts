import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount, type VueWrapper } from '@vue/test-utils'

import ModelPlazaView from '../ModelPlazaView.vue'

const { appStore, authStore, getModelPlaza, route } = vi.hoisted(() => ({
  appStore: { fetchPublicSettings: vi.fn() },
  authStore: { isAuthenticated: false },
  getModelPlaza: vi.fn(),
  route: { query: {} as Record<string, unknown> },
}))

vi.mock('@/stores/app', () => ({ useAppStore: () => appStore }))
vi.mock('@/stores/auth', () => ({ useAuthStore: () => authStore }))
vi.mock('@/api/modelPlaza', () => ({ getModelPlaza }))
vi.mock('@/composables/usePassionAppearance', () => ({ usePassionAppearance: () => ({}) }))
vi.mock('vue-router', async importOriginal => ({
  ...await importOriginal<typeof import('vue-router')>(),
  useRoute: () => route,
}))
vi.mock('vue-i18n', async importOriginal => ({
  ...await importOriginal<typeof import('vue-i18n')>(),
  useI18n: () => ({ t: (key: string) => key }),
}))

const wrappers: VueWrapper[] = []

function render() {
  const wrapper = mount(ModelPlazaView, {
    global: {
      stubs: {
        AppLayout: { template: '<div data-testid="app-layout"><slot /></div>' },
        ModelPlazaContent: { template: '<div data-testid="model-plaza-content" />' },
        PlazaNavBar: { template: '<nav data-testid="public-nav" />' },
        PSpinner: true,
        RouterLink: true,
      },
    },
  })
  wrappers.push(wrapper)
  return wrapper
}

describe('ModelPlazaView workspace entry', () => {
  beforeEach(() => {
    authStore.isAuthenticated = false
    route.query = {}
    appStore.fetchPublicSettings.mockReset()
    getModelPlaza.mockReset().mockResolvedValue({ groups: [] })
  })

  afterEach(() => {
    wrappers.splice(0).forEach(wrapper => wrapper.unmount())
  })

  it('opens inside the application workspace for signed-in sidebar and header links', async () => {
    authStore.isAuthenticated = true

    const wrapper = render()
    await flushPromises()

    expect(wrapper.get('[data-testid="app-layout"]').exists()).toBe(true)
    expect(wrapper.find('[data-testid="public-nav"]').exists()).toBe(false)
    expect(wrapper.get('[data-testid="model-plaza-content"]').exists()).toBe(true)
  })

  it('keeps the public standalone layout for visitors', async () => {
    const wrapper = render()
    await flushPromises()

    expect(wrapper.find('[data-testid="app-layout"]').exists()).toBe(false)
    expect(wrapper.get('[data-testid="public-nav"]').exists()).toBe(true)
  })
})
