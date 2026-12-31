import { readFileSync } from 'node:fs'
import { dirname, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'
import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'

import TablePageLayout from '../TablePageLayout.vue'

const componentPath = resolve(dirname(fileURLToPath(import.meta.url)), '../TablePageLayout.vue')
const componentSource = readFileSync(componentPath, 'utf8')

describe('TablePageLayout', () => {
  it('constrains the intermediate PDataTable so the inner wrapper can scroll on desktop', () => {
    const region = componentSource.match(/\.table-scroll-container > :deep\(\.p-data-table\)\s*\{([^}]+)\}/)?.[1]
    expect(region).toContain('min-height: 0')
    expect(region).toContain('display: flex')
    expect(region).toContain('flex-direction: column')
  })

  it('renders admin workspace shells around actions, filters, table, and pagination slots', () => {
    const wrapper = mount(TablePageLayout, {
      slots: {
        header: '<header class="p-page-header" data-test="header-slot">Accounts</header>',
        actions: '<div data-test="actions-slot">actions</div>',
        filters: '<div data-test="filters-slot">filters</div>',
        table: '<div data-test="table-slot">table</div>',
        pagination: '<div data-test="pagination-slot">pagination</div>',
      },
    })

    const fixedSections = wrapper.findAll('.layout-section-fixed')

    expect(wrapper.get('.table-page-layout').classes()).toContain('admin-workspace')
    expect(fixedSections[0].classes()).toContain('layout-section-page-header')
    expect(fixedSections[1].classes()).toContain('admin-toolbar-surface')
    expect(fixedSections[2].classes()).toContain('admin-toolbar-surface')
    expect(wrapper.get('.table-scroll-container').classes()).toContain('admin-table-stage')
    expect(fixedSections[3].classes()).toContain('admin-pagination-surface')
    expect(wrapper.get('[data-test="header-slot"]').text()).toBe('Accounts')
    expect(wrapper.get('[data-test="table-slot"]').text()).toBe('table')
  })

  it('sizes scrollable module pages from the shared app content rhythm', () => {
    expect(componentSource).toContain('var(--app-content-padding-total-y, 4rem)')
    expect(componentSource).toContain('height: calc(100vh - var(--p-size-header, 4rem)')
    expect(componentSource).toContain('height: calc(100dvh - var(--p-size-header, 4rem)')
    expect(componentSource).toContain('@media (max-width: 1023px)')
    expect(componentSource).toContain('height: auto;')
    expect(componentSource).toContain('.layout-section-page-header :deep(.p-page-header)')
    expect(componentSource).toContain('margin: 0;')
  })

  it('does not disable the table horizontal scroll container in mobile mode', () => {
    const tableWrapperBlocks = Array.from(
      componentSource.matchAll(/([^{}]*:deep\(\.table-wrapper\)[^{}]*)\{([^{}]*)\}/g)
    )

    expect(tableWrapperBlocks.length).toBeGreaterThan(0)

    const baseBlock = tableWrapperBlocks.find(([selector]) => !selector.includes('.mobile-mode'))
    const mobileBlocks = tableWrapperBlocks.filter(([selector]) => selector.includes('.mobile-mode'))

    expect(baseBlock?.[2]).toContain('overflow-x: auto')
    expect(mobileBlocks.every(([, , declarations]) => !declarations.includes('overflow-visible'))).toBe(
      true
    )
  })
})
