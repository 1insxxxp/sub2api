import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount, type VueWrapper } from '@vue/test-utils'
import { nextTick, reactive } from 'vue'
import SessionOverlays from '../SessionOverlays.vue'

const { actor, announcements } = vi.hoisted(() => ({
  actor: { isAuthenticated: false, isAdmin: false, supportBubbleDismissed: false },
  announcements: { currentPopup: null as null | { id: number }, manualPanelOpen: false },
}))
vi.mock('@/stores/auth', async () => {
  const { reactive } = await import('vue')
  return { useAuthStore: () => reactive(actor) }
})
vi.mock('@/stores/announcements', async () => {
  const { reactive } = await import('vue')
  return { useAnnouncementStore: () => reactive(announcements) }
})
vi.mock('@/components/support/FloatingSupport.vue', () => ({
  __esModule: true,
  default: {
    props: ['onboardingBlocked'],
    template: '<aside data-testid="support" :data-blocked="onboardingBlocked" />',
  },
}))
vi.mock('@/components/common/AnnouncementPopup.vue', () => ({
  __esModule: true,
  default: { template: '<aside data-testid="announcement" />' },
}))
vi.mock('@/components/admin/AdminComplianceDialog.vue', () => ({
  __esModule: true,
  default: { template: '<aside data-testid="compliance" />' },
}))

const auth = reactive(actor)
const announcement = reactive(announcements)
let view: VueWrapper | undefined

beforeEach(() => {
  auth.isAuthenticated = false
  auth.isAdmin = false
  auth.supportBubbleDismissed = false
  announcement.currentPopup = null
  announcement.manualPanelOpen = false
})
afterEach(() => { view?.unmount() })

describe('session overlays', () => {
  it('keeps consent unobstructed without dismissing support or suppressing compliance', async () => {
    auth.isAdmin = auth.isAuthenticated = true
    view = mount(SessionOverlays, { props: { hideSupport: true } })
    await flushPromises()
    expect(view.find('[data-testid="support"]').exists()).toBe(false)
    expect(view.find('[data-testid="announcement"]').exists()).toBe(true)
    expect(view.find('[data-testid="compliance"]').exists()).toBe(true)
    await view.setProps({ hideSupport: false })
    await flushPromises()
    expect(view.find('[data-testid="support"]').exists()).toBe(true)
    expect(auth.supportBubbleDismissed).toBe(false)
  })

  it('keeps session components absent before login and on the status site', async () => {
    view = mount(SessionOverlays)
    await flushPromises()
    expect(view.findAll('aside')).toHaveLength(0)
    await view.setProps({ standalone: true })
    auth.isAuthenticated = true
    auth.isAdmin = true
    await flushPromises()
    expect(view.findAll('aside')).toHaveLength(0)
  })

  it('loads customer overlays after login and removes them on logout', async () => {
    view = mount(SessionOverlays)
    auth.isAuthenticated = true
    await flushPromises()
    expect(view.find('[data-testid="support"]').exists()).toBe(true)
    expect(view.find('[data-testid="announcement"]').exists()).toBe(true)
    expect(view.find('[data-testid="compliance"]').exists()).toBe(false)
    auth.isAuthenticated = false
    await nextTick()
    expect(view.findAll('aside')).toHaveLength(0)
  })

  it('removes the whole mascot for the current login while preserving other overlays', async () => {
    auth.isAuthenticated = true
    auth.isAdmin = true
    view = mount(SessionOverlays)
    await flushPromises()
    expect(view.find('[data-testid="support"]').exists()).toBe(true)

    auth.supportBubbleDismissed = true
    await nextTick()
    expect(view.find('[data-testid="support"]').exists()).toBe(false)
    expect(view.find('[data-testid="announcement"]').exists()).toBe(true)
    expect(view.find('[data-testid="compliance"]').exists()).toBe(true)

    announcement.currentPopup = { id: 1 }
    await nextTick()
    expect(view.find('[data-testid="support"]').exists()).toBe(false)

    view.unmount()
    view = mount(SessionOverlays)
    await flushPromises()
    expect(view.find('[data-testid="support"]').exists()).toBe(false)

    auth.isAuthenticated = false
    await nextTick()
    auth.supportBubbleDismissed = false
    auth.isAuthenticated = true
    await flushPromises()
    expect(view.find('[data-testid="support"]').exists()).toBe(true)
  })

  it('loads the compliance dialog only for a logged-in administrator', async () => {
    auth.isAuthenticated = true
    view = mount(SessionOverlays)
    await flushPromises()
    expect(view.find('[data-testid="compliance"]').exists()).toBe(false)
    auth.isAdmin = true
    await flushPromises()
    expect(view.find('[data-testid="compliance"]').exists()).toBe(true)
    auth.isAdmin = false
    await nextTick()
    expect(view.find('[data-testid="compliance"]').exists()).toBe(false)
  })

  it('continues blocking trial onboarding while announcements are open', async () => {
    auth.isAuthenticated = true
    view = mount(SessionOverlays)
    await flushPromises()
    expect(view.get('[data-testid="support"]').attributes('data-blocked')).toBe('false')
    announcement.currentPopup = { id: 1 }
    await nextTick()
    expect(view.get('[data-testid="support"]').attributes('data-blocked')).toBe('true')
    announcement.currentPopup = null
    announcement.manualPanelOpen = true
    await nextTick()
    expect(view.get('[data-testid="support"]').attributes('data-blocked')).toBe('true')
    announcement.manualPanelOpen = false
    await nextTick()
    expect(view.get('[data-testid="support"]').attributes('data-blocked')).toBe('false')
  })
})
