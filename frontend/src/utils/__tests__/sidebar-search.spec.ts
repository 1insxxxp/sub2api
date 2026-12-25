import { describe, expect, it } from 'vitest'
import { filterSidebarNavigationEntries } from '../sidebar-search'

const navigation = [
  { path: '/admin/dashboard', label: 'Dashboard' },
  {
    path: '/admin/channels',
    label: 'Channels',
    children: [
      { path: '/admin/channels/pricing', label: 'Channel pricing' },
      { path: '/admin/channels/monitor', label: 'Channel monitor' },
    ],
  },
]

describe('filterSidebarNavigationEntries', () => {
  it('matches translated labels without changing the original navigation tree', () => {
    const result = filterSidebarNavigationEntries(navigation, 'pricing')

    expect(result).toEqual([{ ...navigation[1], children: [navigation[1].children[0]] }])
    expect(navigation[1].children).toHaveLength(2)
  })

  it('matches parent entries and keeps their children available', () => {
    expect(filterSidebarNavigationEntries(navigation, 'channels')).toEqual([navigation[1]])
  })

  it('matches route paths and returns all entries for an empty query', () => {
    expect(filterSidebarNavigationEntries(navigation, '/admin/channels/monitor')).toEqual([
      { ...navigation[1], children: [navigation[1].children[1]] },
    ])
    expect(filterSidebarNavigationEntries(navigation, '  ')).toEqual(navigation)
  })
})
