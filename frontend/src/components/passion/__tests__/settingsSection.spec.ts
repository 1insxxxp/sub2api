import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'
import { PPageHeader, PSettingsSection } from '..'

it('keeps a nested settings heading out of the workspace page title detection', async () => {
  const header = mount(PPageHeader, { props: { title: 'Backup', embedded: true } })
  expect(header.get('h2').text()).toBe('Backup')
  expect(header.attributes('data-page-heading')).toBeUndefined()
  expect(header.attributes('data-toolbar-heading')).toBeUndefined()
  await header.setProps({ embedded: false })
  expect(header.get('h1').text()).toBe('Backup')
  expect(header.attributes('data-toolbar-heading')).toBeDefined()
  expect(header.attributes('data-page-heading')).toBeUndefined()
  await header.setProps({ description: 'Backup preferences' })
  expect(header.attributes('data-toolbar-heading')).toBeUndefined()
  expect(header.attributes('data-page-heading')).toBeDefined()
})

it('only marks static page introductions for removal on mobile', async () => {
  const props = { title: 'Workbench', description: 'Overview' }
  const header = mount(PPageHeader, { props })
  expect(header.attributes('data-mobile-intro')).toBeDefined()
  await header.setProps({ keepMobileIntro: true })
  expect(header.attributes('data-mobile-intro')).toBeUndefined()
  await header.setProps({ keepMobileIntro: false, embedded: true })
  expect(header.attributes('data-mobile-intro')).toBeUndefined()
  const withActions = mount(PPageHeader, { props, slots: { actions: '<button>Refresh</button>' } })
  expect(withActions.attributes('data-mobile-intro')).toBeUndefined()
  expect(withActions.get('[data-page-actions] button').text()).toBe('Refresh')
})

describe('PSettingsSection', () => {
  it('provides a single field with the heading and description as its accessible name and hint', async () => {
    const section = mount(PSettingsSection, {
      props: { title: 'Site name', description: 'Shown in emails', layout: 'panel' },
      slots: { default: '<template #default="field"><input v-bind="field.controlAttrs" /></template>' },
    })
    expect(section.get('input').attributes('aria-labelledby')).toBe(section.get('h2').attributes('id'))
    expect(section.get('input').attributes('aria-describedby')).toBe(section.get('p').attributes('id'))
    await section.setProps({ description: undefined })
    expect(section.get('input').attributes('aria-describedby')).toBeUndefined()
  })

  it('does not reserve a second row for a header-only toggle', () => {
    const section = mount(PSettingsSection, {
      props: { title: 'Backend', layout: 'panel' }, slots: { aside: '<button role="switch" />' },
    })
    expect(section.find('.p-fields').exists()).toBe(false)
  })

  it('keeps the split layout and inline actions by default', () => {
    const section = mount(PSettingsSection, { props: { title: 'Profile' }, slots: { actions: '<button>Save</button>' } })
    expect(section.attributes('data-layout')).toBe('split')
    expect(section.get('.p-fields .p-actions').text()).toBe('Save')
    expect(section.find('footer').exists()).toBe(false)
  })

  it('separates optional header actions from the save footer without introducing a form', () => {
    const section = mount(PSettingsSection, {
      props: { title: 'SMTP', layout: 'panel', description: 'Mail', dirty: true, saving: true },
      slots: { aside: '<button type="button">Test</button>', default: '<input>', actions: '<button>Save</button>' },
    })
    expect(section.get('.p-settings-heading button').text()).toBe('Test')
    expect(section.get('footer button').text()).toBe('Save')
    expect(section.attributes('aria-busy')).toBe('true')
    expect(section.attributes('data-dirty')).toBe('true')
    expect(section.get('input').element.closest('form')).toBeNull()
    expect(section.attributes('aria-labelledby')).toBe(section.get('h2').attributes('id'))
  })
})
