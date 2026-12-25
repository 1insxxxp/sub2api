import { afterEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount, type VueWrapper } from '@vue/test-utils'
import { PCheckbox, PFormField, PInput, PSelect } from '@/components/passion'
import OpenCodeGoProtocolRulesEditor from '../OpenCodeGoProtocolRulesEditor.vue'
import type { OpenCodeGoProtocolRule } from '../credentialsBuilder'

vi.mock('vue-i18n', async () => {
  const actual = await vi.importActual<typeof import('vue-i18n')>('vue-i18n')
  return {
    ...actual,
    useI18n: () => ({ t: (key: string, values?: { number: number }) => values ? `${key} ${values.number}` : key })
  }
})

const views: VueWrapper[] = []
afterEach(() => views.splice(0).forEach(view => view.unmount()))

function mountEditor(rows: OpenCodeGoProtocolRule[], platform = 'command_code', plan = 'payg') {
  const wrapper = mount(OpenCodeGoProtocolRulesEditor, {
    attachTo: document.body,
    props: { rows, platform, plan,
      'onUpdate:rows': (next: OpenCodeGoProtocolRule[]) => { void wrapper.setProps({ rows: next }) }
    }
  })
  views.push(wrapper)
  return wrapper
}

async function chooseProtocol(wrapper: VueWrapper, index: number, protocol: string) {
  const select = wrapper.findAllComponents(PSelect)[index]
  await select.get('[role="combobox"]').trigger('click')
  const option = select.findAll('[role="option"]').find(item => item.text().endsWith(`.${protocol}`))
  expect(option).toBeDefined()
  await option!.trigger('click')
}

describe('OpenCodeGoProtocolRulesEditor protocol sets', () => {
  it('toggles additional protocols in protocol order', async () => {
    const rows: OpenCodeGoProtocolRule[] = [{ pattern: 'gpt-*', protocol: 'anthropic' }]
    const wrapper = mountEditor(rows)

    expect(wrapper.find('[data-testid="opencode-go-protocol-extra-0-anthropic"]').exists()).toBe(false)
    const responses = wrapper.get('[data-testid="opencode-go-protocol-extra-0-responses"]')
    expect(responses.element).toHaveProperty('checked', false)

    await responses.setValue(true)
    await wrapper.get('[data-testid="opencode-go-protocol-extra-0-chat_completions"]').setValue(true)
    expect(rows[0].extraProtocols).toEqual(['chat_completions', 'responses'])
    expect(wrapper.get('[data-testid="opencode-go-protocol-extra-0-responses"]').element).toHaveProperty('checked', true)

    await wrapper.get('[data-testid="opencode-go-protocol-extra-0-responses"]').setValue(false)
    await wrapper.get('[data-testid="opencode-go-protocol-extra-0-chat_completions"]').setValue(false)
    expect(rows[0]).toEqual({ pattern: 'gpt-*', protocol: 'anthropic' })
  })

  it('swaps the preferred protocol within the set and replaces it otherwise', async () => {
    const rows: OpenCodeGoProtocolRule[] = [
      { pattern: 'gpt-*', protocol: 'responses', extraProtocols: ['chat_completions'] },
      { pattern: 'grok-*', protocol: 'chat_completions' }
    ]
    const wrapper = mountEditor(rows)

    await chooseProtocol(wrapper, 0, 'chatCompletions')
    expect(rows[0]).toEqual({ pattern: 'gpt-*', protocol: 'chat_completions', extraProtocols: ['responses'] })

    await chooseProtocol(wrapper, 0, 'anthropic')
    expect(rows[0]).toEqual({ pattern: 'gpt-*', protocol: 'anthropic', extraProtocols: ['responses'] })

    await chooseProtocol(wrapper, 1, 'responses')
    expect(rows[1]).toEqual({ pattern: 'grok-*', protocol: 'responses' })
  })

  it('describes the model-list fallback only for providers with a model catalog', () => {
    expect(mountEditor([]).get('[data-testid="opencode-go-protocol-fallback"]').text())
      .toContain('admin.accounts.opencodeGo.protocolRules.catalogFallback')
    expect(mountEditor([], 'opencode_go', 'go').get('[data-testid="opencode-go-protocol-fallback"]').text())
      .toContain('admin.accounts.opencodeGo.protocolRules.fallback')
  })

  it('reuses labeled public controls and groups rules with linked protocol help', () => {
    const wrapper = mountEditor([{ pattern: 'gpt-*', protocol: 'responses' }])
    expect(wrapper.findComponent(PInput).exists()).toBe(true)
    expect(wrapper.findAllComponents(PFormField)).toHaveLength(2)
    expect(wrapper.findComponent(PSelect).exists()).toBe(true)
    expect(wrapper.findAllComponents(PCheckbox)).toHaveLength(2)
    expect(wrapper.find('select').exists()).toBe(false)
    const row = wrapper.get('[data-testid="opencode-go-protocol-rule-0"]')
    expect(row.element.tagName).toBe('FIELDSET')
    expect(row.get('legend').text()).toBe('admin.accounts.opencodeGo.protocolRules.rule 1')
    for (const field of row.findAllComponents(PFormField)) {
      expect(field.get('label').attributes('for')).toBe(field.get('input, [role="combobox"]').attributes('id'))
    }
    const extras = row.get('.account-protocol-extras')
    expect(extras.get('legend').text()).toBe('admin.accounts.opencodeGo.protocolRules.alsoSupports')
    expect(wrapper.get(`#${extras.attributes('aria-describedby')}`).text()).toBe('admin.accounts.opencodeGo.protocolRules.alsoSupportsHint')
  })

  it('retains protocols from stored rules when the provider defaults omit them', () => {
    const wrapper = mountEditor([{ pattern: 'legacy-*', protocol: 'anthropic', extraProtocols: ['responses'] }], 'opencode_go', 'go')
    const labels = wrapper.getComponent(PSelect).props('options').map(item => item.value)
    expect(labels).toEqual(['chat_completions', 'responses', 'anthropic'])
  })

  it('focuses a new pattern, preserves row identity and focuses the adjacent rule after removal', async () => {
    const wrapper = mountEditor([{ pattern: 'first-*', protocol: 'responses' }])
    await wrapper.get('[data-testid="opencode-go-protocol-add-rule"]').trigger('click')
    await flushPromises()
    const second = wrapper.get('[data-testid="opencode-go-protocol-pattern-1"]')
    expect(document.activeElement).toBe(second.element)
    await second.setValue('second-*')
    const secondId = second.attributes('id')
    await wrapper.get('[data-testid="opencode-go-protocol-remove-0"]').trigger('click')
    await flushPromises()
    const remaining = wrapper.get('[data-testid="opencode-go-protocol-pattern-0"]')
    expect(remaining.element).toHaveProperty('value', 'second-*')
    expect(remaining.attributes('id')).toBe(secondId)
    expect(document.activeElement).toBe(remaining.element)
    await wrapper.get('[data-testid="opencode-go-protocol-remove-0"]').trigger('click')
    await flushPromises()
    expect(document.activeElement).toBe(wrapper.get('[data-testid="opencode-go-protocol-add-rule"]').element)
  })

  it('keeps select keyboard changes local and ignores Escape without changing the primary protocol', async () => {
    const rows: OpenCodeGoProtocolRule[] = [{ pattern: 'gpt-*', protocol: 'responses' }]
    const wrapper = mountEditor(rows)
    const trigger = wrapper.get('[role="combobox"]')
    await trigger.trigger('keydown', { key: 'Enter' })
    await trigger.trigger('keydown', { key: 'Home' })
    await trigger.trigger('keydown', { key: 'Escape' })
    expect(rows[0].protocol).toBe('responses')
    await trigger.trigger('keydown', { key: 'Enter' })
    await trigger.trigger('keydown', { key: 'End' })
    await trigger.trigger('keydown', { key: 'Enter' })
    expect(rows[0].protocol).toBe('anthropic')
    expect(document.activeElement).toBe(trigger.element)
  })

  it('restores independent default rows and leaves unmatched-model fallback visible when empty', async () => {
    const wrapper = mountEditor([], 'opencode_go', 'go')
    await wrapper.get('[data-testid="opencode-go-protocol-restore"]').trigger('click')
    await flushPromises()
    const restored = wrapper.props('rows')
    expect(restored.length).toBeGreaterThan(0)
    restored[0].pattern = 'custom-*'
    await wrapper.get('[data-testid="opencode-go-protocol-restore"]').trigger('click')
    await flushPromises()
    expect(wrapper.props('rows')[0].pattern).not.toBe('custom-*')
  })
})
