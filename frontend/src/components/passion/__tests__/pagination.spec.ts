import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'
import { PPagination } from '..'

const labels = { label: 'Orders', previousLabel: 'Previous', nextLabel: 'Next' }
const props = { ...labels, page: 1, pageSize: 20, total: 123 }

describe('PPagination', () => {
  it.each([0, 1, 20])('disables both directions for a total of %i', total => {
    const view = mount(PPagination, { props: { ...props, total } })
    expect(view.get('nav').attributes('aria-label')).toBe(labels.label)
    expect(view.get('[aria-label="Previous"]').attributes('disabled')).toBeDefined()
    expect(view.get('[aria-label="Next"]').attributes('disabled')).toBeDefined()
    expect(view.find('[role=combobox]').exists()).toBe(false)
    expect(view.text()).not.toContain('1–0')
  })

  it('renders the range and keeps one current page for known totals', async () => {
    const view = mount(PPagination, { props: { ...props, page: 7 } })
    expect(view.text()).toContain('121–123')
    expect(view.findAll('[aria-current=page]')).toHaveLength(1)
    await view.get('[aria-label="Previous"]').trigger('click')
    expect(view.emitted('update:page')).toEqual([[6]])
    await view.setProps({ total: 100 })
    expect(view.text()).not.toContain('121–100')
    expect(view.emitted('update:page')).toHaveLength(1)
  })

  it('keeps the full range and follows the controlled page in compact mobile mode', async () => {
    const view = mount(PPagination, { props: {
      ...props, mobileSummary: '123 items', sizeLabel: 'Per page', pageSizeOptions: [20, 50],
    } })
    expect(view.get('.p-pager-summary').text()).toBe('123 items')
    expect(view.get('.p-pager-readout').text()).toBe('1 / 7')
    expect(view.get('[role=combobox]').attributes('aria-label')).toBe('Per page')
    await view.get('[aria-label="Next"]').trigger('click')
    expect(view.emitted('update:page')).toEqual([[2]])
    await view.setProps({ page: 2 })
    expect(view.get('.p-pager-readout').text()).toBe('2 / 7')
    expect(view.get('.p-pager-full-range').text()).toBe('21–40 / 123')
    await view.setProps({ total: null })
    expect(view.find('.p-pager-compact').exists()).toBe(false)
    expect(view.find('.p-pager-readout').exists()).toBe(false)
  })

  it('does not infer a final page from an unknown total', async () => {
    const view = mount(PPagination, { props: { ...props, total: null, page: 3 } })
    expect(view.get('[aria-label="Next"]').attributes('disabled')).toBeDefined()
    expect(view.text()).not.toContain('/')
    await view.setProps({ hasNext: true })
    await view.get('[aria-label="Next"]').trigger('click')
    expect(view.emitted('update:page')).toEqual([[4]])
  })

  it('allows only a size update and ignores invalid selections', () => {
    const view = mount(PPagination, { props: { ...props, page: 2, pageSizeOptions: [10, 20, 50] } })
    const size = view.getComponent({ name: 'PSelect' })
    for (const n of [null, 0, 20, 99, 50]) size.vm.$emit('update:modelValue', n)
    expect(view.emitted('update:pageSize')).toEqual([[50]])
    expect(view.emitted('update:page')).toBeUndefined()
  })

  it('keeps the current range but blocks controls while loading', async () => {
    const view = mount(PPagination, { props: { ...props, loading: true, page: 3, pageSizeOptions: [20, 50] } })
    expect(view.text()).toContain('41–60')
    expect(view.get('[role=combobox]').attributes('disabled')).toBeDefined()
    await view.get('[aria-label="Previous"]').trigger('click')
    await view.get('[aria-label="Next"]').trigger('click')
    expect(view.emitted('update:page')).toBeUndefined()
  })

  it('limits the number of buttons even for a very large list', async () => {
    const view = mount(PPagination, { props: { ...props, total: 10000000, page: 100 } })
    expect(view.findAll('button').length).toBeLessThanOrEqual(9)
    await view.get('[data-page="101"]').trigger('click')
    expect(view.emitted('update:page')).toEqual([[101]])
  })
})
