import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'
import PDescriptionList from '../data/PDescriptionList.vue'

describe('PDescriptionList', () => {
  it('renders semantic label and value pairs without conflating zero, null, and empty text', () => {
    const wrapper = mount(PDescriptionList, {
      props: {
        items: [
          { key: 'count', label: 'Count', value: 0 },
          { key: 'missing', label: 'Missing', value: null },
          { key: 'blank', label: 'Blank', value: '' }
        ]
      }
    })

    const rows = wrapper.findAll('.p-description-list__item')
    expect(wrapper.element.tagName).toBe('DL')
    expect(rows.map(row => row.find('dt').text())).toEqual(['Count', 'Missing', 'Blank'])
    expect(rows.map(row => row.find('dd').text())).toEqual(['0', '-', ''])
    expect(rows.every(row => row.find('dt').exists() && row.find('dd').exists())).toBe(true)
  })

  it('supports responsive columns and explicit full-width items', () => {
    const wrapper = mount(PDescriptionList, {
      props: {
        columns: 2,
        items: [
          { key: 'scope', label: 'Scope', value: 'User' },
          { key: 'id', label: 'Client ID', value: 'client-123', span: 2 }
        ]
      }
    })

    expect(wrapper.attributes('data-columns')).toBe('2')
    expect(wrapper.findAll('.p-description-list__item')[1].classes()).toContain('p-description-list__item--wide')
  })

  it('renders caller-provided value content inside the associated description', () => {
    const wrapper = mount(PDescriptionList, {
      slots: {
        default: '<div><dt>Authorization</dt><dd><a href="/details">View details</a></dd></div>'
      }
    })

    expect(wrapper.get('dt').text()).toBe('Authorization')
    expect(wrapper.get('dd a').attributes('href')).toBe('/details')
  })
})
