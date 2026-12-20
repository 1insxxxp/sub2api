import { mount, RouterLinkStub } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'
import LoginAgreementPrompt from '../LoginAgreementPrompt.vue'

vi.mock('vue-i18n', async importOriginal => ({
  ...await importOriginal<typeof import('vue-i18n')>(),
  useI18n: () => ({ t: (key: string) => key })
}))

function render(props = {}) {
  return mount(LoginAgreementPrompt, {
    props: {
      accepted: false,
      visible: false,
      mode: 'modal',
      documents: [{ id: 'terms', title: 'Terms' }, { id: 'privacy', title: 'Privacy policy' }],
      ...props
    },
    global: { stubs: {
      RouterLink: RouterLinkStub,
      PDialog: {
        name: 'PDialog',
        props: ['open', 'dismissible'],
        template: '<section v-if="open" role="dialog"><slot /><slot name="footer" /></section>'
      }
    } }
  })
}

describe('LoginAgreementPrompt', () => {
  it('offers reopening after a rejection and leaves acceptance controlled by the parent', async () => {
    const page = render()
    await page.get('.notice button').trigger('click')
    expect(page.emitted('open')).toHaveLength(1)
    expect(page.props('accepted')).toBe(false)
    expect(page.find('[role="dialog"]').exists()).toBe(false)
  })

  it('requires an explicit decision and keeps legal documents in a separate tab', async () => {
    const page = render({ visible: true })
    expect(page.getComponent({ name: 'PDialog' }).props('dismissible')).toBe(false)
    const links = page.findAllComponents(RouterLinkStub)
    expect(links).toHaveLength(2)
    expect(links[0].props('to')).toEqual({ name: 'LegalDocument', params: { documentId: 'terms' } })
    expect(links[1].attributes('target')).toBe('_blank')
    expect(links[1].attributes('rel')).toBe('noopener noreferrer')
    const buttons = page.findAll('button')
    await buttons[0].trigger('click')
    await buttons[1].trigger('click')
    expect(page.emitted('reject')).toHaveLength(1)
    expect(page.emitted('accept')).toHaveLength(1)
    expect(page.props('accepted')).toBe(false)
  })

  it('supports checking and revoking inline consent', async () => {
    const page = render({ mode: 'checkbox' })
    const checkbox = page.get('input[type="checkbox"]')
    await checkbox.setValue(true)
    expect(page.emitted('accept')).toHaveLength(1)
    await page.setProps({ accepted: true })
    await checkbox.setValue(false)
    expect(page.emitted('reject')).toHaveLength(1)
    expect(page.find('.notice').exists()).toBe(false)
  })

  it('hides the reminder after acceptance', () => {
    const page = render({ accepted: true })
    expect(page.find('.notice').exists()).toBe(false)
    expect(page.find('[role="dialog"]').exists()).toBe(false)
  })

  it('ignores empty document titles and falls back to the title as the route identifier', () => {
    const page = render({ visible: true, documents: [{ title: ' ' }, { title: 'Terms' }] })
    const links = page.findAllComponents(RouterLinkStub)
    expect(links).toHaveLength(1)
    expect(links[0].props('to')).toEqual({ name: 'LegalDocument', params: { documentId: 'Terms' } })
  })

  it('does not open a dialog without configured documents', () => {
    const page = render({ visible: true, documents: [] })
    expect(page.find('[role="dialog"]').exists()).toBe(false)
    expect(page.find('.notice').exists()).toBe(false)
  })
})
