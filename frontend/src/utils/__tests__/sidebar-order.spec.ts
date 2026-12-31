import { describe, expect, it } from 'vitest'

import {
  DEFAULT_USER_SIDEBAR_ORDER,
  orderSidebarItems,
  resolveUserSidebarOrder,
} from '@/utils/sidebar-order'

describe('orderSidebarItems', () => {
  const items = [
    { path: '/dashboard', label: 'Dashboard' },
    { path: '/keys', label: 'API keys' },
    { path: '/model-plaza', label: 'Model Plaza' },
    { path: '/usage', label: 'Usage' },
  ]

  it('puts configured entries first and appends omitted entries in default order', () => {
    expect(orderSidebarItems(items, ['/model-plaza', '/keys'])).toEqual([
      items[2],
      items[1],
      items[0],
      items[3],
    ])
  })

  it('ignores unknown and duplicate identifiers without duplicating items', () => {
    expect(orderSidebarItems(items, ['/missing', '/keys', '/keys', '/dashboard'])).toEqual([
      items[1],
      items[0],
      items[2],
      items[3],
    ])
  })

  it('returns the original order when no configuration is present', () => {
    expect(orderSidebarItems(items, [])).toEqual(items)
    expect(orderSidebarItems(items, null)).toEqual(items)
  })

  it('inserts check-in before images in legacy orders without re-enabling hidden entries', () => {
    const checkin = { path: '/checkin' }
    const images = { path: '/images' }
    const legacy = ['/keys', '/images', '/images']
    expect(orderSidebarItems([checkin, images, items[1]], legacy)).toEqual([items[1], checkin, images])
    expect(orderSidebarItems([images], legacy)).toEqual([images])
    expect(orderSidebarItems([checkin], legacy)).toEqual([checkin])
    expect(orderSidebarItems([checkin, images], ['/images', '/checkin'])).toEqual([images, checkin])
  })
})

describe('resolveUserSidebarOrder', () => {
  it('keeps Model Plaza as the second default entry', () => {
    expect(DEFAULT_USER_SIDEBAR_ORDER.slice(0, 2)).toEqual([
      '/dashboard',
      '/model-plaza',
    ])
  })

  it('places daily check-in before AI Images in the default order', () => {
    const order = resolveUserSidebarOrder()
    expect(order[order.indexOf('/images') - 1]).toBe('/checkin')
  })

  it('uses the settings route as the account navigation entry', () => {
    expect(DEFAULT_USER_SIDEBAR_ORDER).toContain('/settings')
    expect(DEFAULT_USER_SIDEBAR_ORDER).not.toContain('/profile')
  })

  it('keeps the configured order and appends current custom entries', () => {
    expect(resolveUserSidebarOrder(['/keys'], ['/custom/help'])).toEqual([
      '/keys',
      ...DEFAULT_USER_SIDEBAR_ORDER.filter((path) => path !== '/keys'),
      '/custom/help',
    ])
  })
})
