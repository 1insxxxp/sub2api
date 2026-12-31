import { describe, expect, it } from 'vitest'
import { filterSidebarNavigationEntries, sidebarSearchResults } from '../sidebar-search'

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

describe('sidebarSearchResults', () => {
  const orders = { path: '/admin/orders', label: '订单列表', icon: 'list' }
  const plans = { path: '/admin/orders/plans', label: '套餐', icon: 'box' }
  const external = { path: '/docs', label: '文档', icon: 'link', externalUrl: 'https://example.org' }
  const sections = [
    { label: '管理', items: [{ ...orders, label: '订单管理', expandOnly: true, children: [orders, plans] }] },
    { label: '工作台', items: [external, orders] },
  ]

  it('lists navigable children in menu order, even when a child shares its parent path', () => {
    expect(sidebarSearchResults(sections, '')).toEqual([
      { item: orders, group: '订单管理' }, { item: plans, group: '订单管理' }, { item: external, group: '工作台' },
    ])
    expect(sidebarSearchResults(sections, '订单管理')).toHaveLength(2)
    expect(sidebarSearchResults(sections, '套餐')).toEqual([{ item: plans, group: '订单管理' }])
    expect(sidebarSearchResults(sections, '不存在')).toEqual([])
  })
})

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
