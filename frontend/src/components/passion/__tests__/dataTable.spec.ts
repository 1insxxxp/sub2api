import { mount } from '@vue/test-utils'
import { h } from 'vue'
import { describe, expect, it, vi } from 'vitest'
import PDataTable from '../data/PDataTable.vue'
import {
  sortRows,
  toDataTableColumns,
  toMobileRecordLayout,
  type PDataTableColumn
} from '../data/table'

vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))

const setViewport = (desktop: boolean) => {
  Object.defineProperty(window, 'matchMedia', {
    configurable: true,
    value: (query: string) => ({
      matches: desktop,
      media: query,
      onchange: null,
      addEventListener: vi.fn(),
      removeEventListener: vi.fn(),
      addListener: vi.fn(),
      removeListener: vi.fn(),
      dispatchEvent: vi.fn()
    })
  })
}

describe('PDataTable', () => {
  it('keeps the shared empty state visible when no custom empty slot is provided', () => {
    setViewport(false)
    const wrapper = mount(PDataTable, {
      props: {
        caption: 'Announcements',
        rowKey: 'id',
        rows: [],
        columns: [{ key: 'title', label: 'Title', mobileRole: 'identity' }]
      }
    })

    expect(wrapper.get('.p-empty').text()).toContain('empty.noData')
    wrapper.unmount()
  })

  it('maps action, mobile visibility, alignment, widths, and row formatters', () => {
    const columns: PDataTableColumn<{ id: number; amount: number }>[] = [
      { key: 'amount', label: 'Amount', align: 'end', width: 120, minWidth: 100, mobileRole: 'summary', formatter: row => `$${row.amount}` },
      { key: 'tools', label: 'Actions', mobileRole: 'actions' },
      { key: 'private', label: 'Private', mobileRole: 'hidden' }
    ]

    const mapped = toDataTableColumns(columns)
    expect(mapped.map(column => column.key)).toEqual(['amount', 'actions', 'private'])
    expect(mapped[0]).toMatchObject({ align: 'end', width: 120, minWidth: 100 })
    expect(mapped[0].formatter?.(0, { id: 1, amount: 4 })).toBe('$4')
    expect(mapped[2].mobileHidden).toBe(true)
    expect(toMobileRecordLayout(columns)).toEqual({ title: 'amount', status: undefined, summary: ['amount'], detailsOpen: false })
  })

  it('keeps empty values last for both sort directions and preserves equal-row order', () => {
    const rows = [
      { id: 1, value: 10 }, { id: 2, value: null }, { id: 3, value: 2 }, { id: 4, value: 2 }, { id: 5, value: '' }
    ]
    expect(sortRows(rows, { key: 'value', direction: 'asc' }).map(row => row.id)).toEqual([3, 4, 1, 2, 5])
    expect(sortRows(rows, { key: 'value', direction: 'desc' }).map(row => row.id)).toEqual([1, 3, 4, 2, 5])
  })

  it('renders the same rows with stable keys and cycles remote sort through clear', async () => {
    setViewport(true)
    const wrapper = mount(PDataTable, {
      props: {
        caption: 'Announcements',
        rowKey: 'id',
        rows: [{ id: 7, title: 'Notice', status: 'active' }],
        columns: [
          { key: 'title', label: 'Title', sortable: true, mobileRole: 'identity' },
          { key: 'status', label: 'Status', mobileRole: 'status' },
          { key: 'actions', label: 'Actions', mobileRole: 'actions' }
        ],
        sort: { key: 'title', direction: 'asc' }
      },
      slots: {
        'cell-title': ({ value }) => h('strong', { 'data-test': 'title' }, String(value)),
        'cell-actions': '<button data-test="edit">Edit</button>'
      }
    })

    const titleHeader = wrapper.find('th[aria-sort]')
    await wrapper.vm.$nextTick()
    expect(titleHeader.attributes('aria-sort')).toBe('ascending')
    expect(wrapper.get('[data-row-id="7"]').text()).toContain('Notice')
    expect(wrapper.get('[data-test="edit"]').text()).toBe('Edit')

    const sortButton = titleHeader.get('button')
    expect(sortButton.text()).toBe('Title')
    expect(sortButton.attributes('type')).toBe('button')
    await sortButton.trigger('click')
    expect(wrapper.emitted('update:sort')?.[0]).toEqual([{ key: 'title', direction: 'desc' }])
    expect(titleHeader.attributes('aria-sort')).toBe('descending')
    await sortButton.trigger('click')
    expect(wrapper.emitted('update:sort')?.[1]).toEqual([null])
    expect(titleHeader.attributes('aria-sort')).toBe('none')
    wrapper.unmount()
  })

  it('uses column formatters for the default desktop cell output', () => {
    setViewport(true)
    const wrapper = mount(PDataTable, {
      props: {
        caption: 'Token stats',
        rowKey: 'id',
        rows: [{ id: 1, rate: 22.5 }],
        columns: [{ key: 'rate', label: 'Rate', mobileRole: 'summary', formatter: row => row.rate.toFixed(2) }]
      }
    })

    expect(wrapper.get('[data-row-id="1"]').text()).toContain('22.50')
    wrapper.unmount()
  })

  it('uses record roles on mobile and hides only explicitly hidden fields', () => {
    setViewport(false)
    const wrapper = mount(PDataTable, {
      props: {
        caption: 'Announcements',
        rowKey: 'id',
        rows: [{ id: 3, title: 'Notice', status: 'active', audience: 'All customers', created: 'Yesterday', internal: 'private' }],
        columns: [
          { key: 'title', label: 'Title', mobileRole: 'identity' },
          { key: 'status', label: 'Status', mobileRole: 'status' },
          { key: 'audience', label: 'Audience', mobileRole: 'summary' },
          { key: 'created', label: 'Created', mobileRole: 'detail' },
          { key: 'internal', label: 'Internal', mobileRole: 'hidden' },
          { key: 'actions', label: 'Actions', mobileRole: 'actions' }
        ]
      },
      slots: { 'cell-actions': '<button>Open</button>' }
    })

    expect(wrapper.attributes('aria-label')).toBe('Announcements')
    expect(wrapper.get('[data-test="mobile-record-title"]').text()).toBe('Notice')
    expect(wrapper.get('[data-test="mobile-record-summary"]').text()).toContain('All customers')
    expect(wrapper.get('details').text()).toContain('Yesterday')
    expect(wrapper.get('[data-mobile-table-row]').text()).not.toContain('private')
    expect(wrapper.get('[data-mobile-table-row]').text()).toContain('Open')
    expect(wrapper.get('[data-mobile-table-row]').classes()).toContain('admin-record')
    wrapper.unmount()
  })

  it('keeps custom mobile records in charge of their own surface', () => {
    setViewport(false)
    const wrapper = mount(PDataTable, {
      props: {
        caption: 'Plans', rowKey: 'id', rows: [{ id: 5, name: 'Monthly' }],
        columns: [{ key: 'name', label: 'Name', mobileRole: 'identity' }]
      },
      slots: { 'mobile-row': ({ row }) => h('article', { class: 'custom-record' }, row.name) }
    })

    expect(wrapper.get('.custom-record').text()).toBe('Monthly')
    expect(wrapper.get('[data-mobile-table-row]').classes()).not.toContain('admin-record')
    wrapper.unmount()
  })

  it('uses the supplied empty label in both table layouts', () => {
    for (const desktop of [false, true]) {
      setViewport(desktop)
      const wrapper = mount(PDataTable, {
        props: {
          caption: 'Plans', rowKey: 'id', rows: [], emptyLabel: 'No matching plans',
          columns: [{ key: 'name', label: 'Name', mobileRole: 'identity' }]
        }
      })
      expect(wrapper.get('.p-empty').text()).toContain('No matching plans')
      wrapper.unmount()
    }
  })
})
