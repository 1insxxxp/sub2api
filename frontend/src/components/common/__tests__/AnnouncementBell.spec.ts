import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import AnnouncementBell from '../AnnouncementBell.vue'
import { useAnnouncementStore } from '@/stores/announcements'

const { markRead, showError, showSuccess } = vi.hoisted(() => ({
  markRead: vi.fn(),
  showError: vi.fn(),
  showSuccess: vi.fn(),
}))

vi.mock('@/api', () => ({ announcementsAPI: { markRead } }))
vi.mock('@/stores/app', () => ({ useAppStore: () => ({ showError, showSuccess }) }))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))
vi.mock('@/utils/format', () => ({
  formatRelativeTime: () => 'now',
  formatRelativeWithDateTime: () => 'now',
}))

enableAutoUnmount(afterEach)

function mountAnnouncementBell() {
  return mount(AnnouncementBell, {
    attachTo: document.body,
    global: { stubs: { Teleport: true, Transition: true, Icon: true } },
  })
}

beforeEach(() => {
  setActivePinia(createPinia())
  vi.clearAllMocks()
  vi.spyOn(console, 'error').mockImplementation(() => {})
  document.body.style.overflow = ''
  useAnnouncementStore().announcements = [
    {
      id: 1,
      title: 'Maintenance notice',
      content: '**Service window** starts tonight.',
      notify_mode: 'silent',
      created_at: '2026-09-30T09:00:00Z',
      updated_at: '2026-09-30T09:00:00Z',
    },
    {
      id: 2,
      title: 'Read notice',
      content: 'Already read.',
      notify_mode: 'silent',
      read_at: '2026-09-29T09:00:00Z',
      created_at: '2026-09-29T09:00:00Z',
      updated_at: '2026-09-29T09:00:00Z',
    },
  ]
})

afterEach(() => {
  vi.restoreAllMocks()
  document.body.style.overflow = ''
})

describe('AnnouncementBell drawer', () => {
  it('keeps a single drawer and its scroll lock when the other trigger unmounts', async () => {
    const header = mountAnnouncementBell()
    const sidebar = mountAnnouncementBell()
    const trigger = '[data-test="announcement-drawer-trigger"]'
    await header.get(trigger).trigger('click')
    await sidebar.get(trigger).trigger('click')
    expect(sidebar.find('#announcement-drawer').exists()).toBe(false)
    sidebar.unmount()
    await flushPromises()
    expect(header.find('#announcement-drawer').exists()).toBe(true)
    expect(useAnnouncementStore().manualPanelOpen).toBe(true)
    expect(document.body.style.overflow).toBe('hidden')
    document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape' }))
    await flushPromises()
    expect(document.body.style.overflow).toBe('')
    expect(document.activeElement).toBe(header.get(trigger).element)
  })

  it('leaves form and tab keys alone while closed, and only responds to Escape while open', async () => {
    const wrapper = mountAnnouncementBell()
    const input = document.body.appendChild(document.createElement('input'))
    try {
      input.focus()
      for (const key of ['a', 'Home', 'Tab', 'Escape']) {
        input.dispatchEvent(new KeyboardEvent('keydown', { key, bubbles: true }))
        await flushPromises()
        expect(document.activeElement).toBe(input)
      }
      await wrapper.get('[data-test="announcement-drawer-trigger"]').trigger('click')
      await flushPromises()
      document.dispatchEvent(new KeyboardEvent('keydown', { key: 'ArrowDown' }))
      await flushPromises()
      expect(wrapper.find('#announcement-drawer').exists()).toBe(true)
    } finally {
      input.remove()
    }
  })

  it('keeps keyboard focus inside the open drawer', async () => {
    markRead.mockResolvedValue(undefined)
    const wrapper = mountAnnouncementBell()

    await wrapper.get('[data-test="announcement-drawer-trigger"]').trigger('click')
    await flushPromises()
    expect(wrapper.get('[role="dialog"]').exists()).toBe(true)

    const drawerButtons = wrapper.findAll('#announcement-drawer button')
    drawerButtons.at(-1)!.element.focus()
    wrapper.get('#announcement-drawer').element.dispatchEvent(new KeyboardEvent('keydown', {
      key: 'Tab',
      bubbles: true,
      cancelable: true,
    }))
    expect(document.activeElement).toBe(drawerButtons[0].element)
  })

  it('opens the detail view and returns to the list before closing', async () => {
    markRead.mockResolvedValue(undefined)
    const wrapper = mountAnnouncementBell()
    const store = useAnnouncementStore()

    const trigger = wrapper.get('[data-test="announcement-drawer-trigger"]')
    trigger.element.focus()
    await trigger.trigger('click')
    await flushPromises()
    function expectListTitle() {
      const header = wrapper.get('.announcement-drawer-header')
      expect(header.get('h2').text()).toBe('announcements.title')
      expect(header.text().match(/announcements\.title/g)).toHaveLength(1)
    }
    expectListTitle()
    expect(wrapper.get('[role="listitem"]').text()).toContain('Maintenance notice')
    expect(store.manualPanelOpen).toBe(true)
    expect(document.body.style.overflow).toBe('hidden')
    expect(document.activeElement?.closest('#announcement-drawer')).not.toBeNull()

    await wrapper.get('.announcement-row').trigger('click')
    await flushPromises()
    expect(markRead).toHaveBeenCalledWith(1)
    const detailTitle = wrapper.get('.announcement-drawer-title')
    expect(detailTitle.text()).toBe('Maintenance notice')
    expect(wrapper.get('.announcement-drawer-header').text()).not.toContain('announcements.title')
    expect(wrapper.get('[role="dialog"]').attributes('aria-labelledby')).toBe(detailTitle.attributes('id'))
    expect(document.activeElement).toBe(wrapper.get('.announcement-drawer-back').element)
    expect(wrapper.get('.announcement-markdown-body').html()).toContain('<strong>Service window</strong>')

    document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape' }))
    await flushPromises()
    expect(wrapper.find('.announcement-markdown-body').exists()).toBe(false)
    expect(wrapper.get('[role="list"]').exists()).toBe(true)
    expectListTitle()
    expect(document.activeElement).toBe(wrapper.get('.announcement-row').element)

    document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape' }))
    await flushPromises()
    expect(wrapper.find('[role="dialog"]').exists()).toBe(false)
    expect(store.manualPanelOpen).toBe(false)
    expect(document.body.style.overflow).toBe('')
    await flushPromises()
    expect(document.activeElement).toBe(trigger.element)

    await trigger.trigger('click')
    expect(store.manualPanelOpen).toBe(true)
    wrapper.unmount()
    expect(store.manualPanelOpen).toBe(false)
  })

  it('marks all unread announcements as read from the drawer header', async () => {
    markRead.mockResolvedValue(undefined)
    const wrapper = mountAnnouncementBell()
    const store = useAnnouncementStore()

    await wrapper.get('[data-test="announcement-drawer-trigger"]').trigger('click')
    await wrapper.get('.announcement-mark-all').trigger('click')
    await flushPromises()

    expect(markRead).toHaveBeenCalledTimes(1)
    expect(store.unreadCount).toBe(0)
    expect(showSuccess).toHaveBeenCalledWith('announcements.allMarkedAsRead')
  })

  it('keeps the detail open until a failed read is successfully retried', async () => {
    markRead.mockRejectedValue(new Error('offline'))
    const wrapper = mountAnnouncementBell()

    await wrapper.get('[data-test="announcement-drawer-trigger"]').trigger('click')
    await wrapper.get('.announcement-row').trigger('click')
    await flushPromises()

    expect(wrapper.get('.announcement-drawer-title').text()).toBe('Maintenance notice')
    expect(showError).toHaveBeenCalledOnce()
    expect(showSuccess).not.toHaveBeenCalled()

    await wrapper.get('.announcement-mark-read').trigger('click')
    await flushPromises()
    expect(markRead).toHaveBeenCalledTimes(2)
    expect(showSuccess).not.toHaveBeenCalled()
    expect(wrapper.find('.announcement-markdown-body').exists()).toBe(true)

    markRead.mockResolvedValue(undefined)
    await wrapper.get('.announcement-mark-read').trigger('click')
    await flushPromises()
    expect(showSuccess).toHaveBeenCalledWith('announcements.markedAsRead')
    expect(wrapper.find('.announcement-markdown-body').exists()).toBe(false)
    expect(useAnnouncementStore().unreadCount).toBe(0)
    expect(wrapper.get('.announcement-drawer-header').text()).toBe('announcements.title')
  })
})
