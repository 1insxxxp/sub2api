import { mount } from '@vue/test-utils'
import { nextTick } from 'vue'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { PCombobox } from '..'

const options = [{ value: 0, label: 'Zero' }, { value: 1, label: 'Blocked', disabled: true }, { value: 2, label: '测试 Two' }]
const cleanup: Array<() => void> = []
function render(extra = {}) {
  const wrapper = mount(PCombobox, { attachTo: document.body, props: {
    label: 'Group', modelValue: 0, query: '', options, emptyLabel: 'No matches', loadingLabel: 'Loading',
    'onUpdate:query': (query: string) => { void wrapper.setProps({ query }) },
    ...extra,
  } })
  cleanup.push(() => wrapper.unmount())
  const input = wrapper.get<HTMLInputElement>('[role=combobox]')
  const key = (key: string) => input.trigger('keydown', { key })
  return { wrapper, input, key }
}
afterEach(() => {
  cleanup.splice(0).forEach(fn => fn())
  vi.unstubAllGlobals()
})

describe('PCombobox', () => {
  it('filters without changing the selected value and restores its label on Escape', async () => {
    const { wrapper, input, key } = render()
    expect(input.element.value).toBe('Zero')
    await input.trigger('click')
    await input.setValue('TWo')
    expect(wrapper.findAll('[role=option]').map(option => option.text())).toEqual(['测试 Two'])
    expect(wrapper.emitted('search')).toBeUndefined()
    await key('Escape')
    expect(input.element.value).toBe('Zero')
    expect(wrapper.emitted('update:modelValue')).toBeUndefined()
    expect(wrapper.emitted('update:open')).toEqual([[true], [false]])
  })

  it('shows the selected display label without changing the searchable option label', async () => {
    const { wrapper, input } = render({
      modelValue: 1,
      options: [
        { value: 1, label: 'Gemini', displayLabel: 'Gemini · 0.5x · 14:00-18:00 ×2 (UTC+08:00)' },
        { value: 2, label: 'Claude', displayLabel: 'Claude · 1x' },
      ],
    })

    expect(input.element.value).toBe('Gemini · 0.5x · 14:00-18:00 ×2 (UTC+08:00)')
    await input.trigger('click')
    await input.setValue('cla')
    expect(wrapper.findAll('[role=option]').map(option => option.text())).toEqual(['Claude'])
    expect(wrapper.emitted('update:modelValue')).toBeUndefined()
  })

  it('expands a plain option list for long single-line labels and keeps it inside the viewport', async () => {
    vi.stubGlobal('innerWidth', 390)
    const { wrapper, input } = render({ options: [
      { value: '', label: '全部分组' },
      { value: '1', label: '对接-gemini-0.3 倍率' },
    ] })
    const trigger = wrapper.get('.p-input').element as HTMLElement
    trigger.getBoundingClientRect = () => new DOMRect(280, 80, 120, 40)
    const panel = wrapper.get<HTMLElement>('.p-options').element
    Object.defineProperty(panel, 'offsetWidth', { configurable: true, get: () => 240 })

    await input.trigger('click')
    await nextTick()

    expect(panel.style.width).toBe('240px')
    expect(panel.style.left).toBe('142px')
    expect(wrapper.get('[role="option"]:last-child .p-option-label').text()).toBe('对接-gemini-0.3 倍率')
  })

  it('skips disabled items and commits a number only after an explicit choice', async () => {
    const { wrapper, input, key } = render()
    await key('ArrowDown')
    const list = wrapper.get('[role=listbox]')
    expect(input.attributes('aria-controls')).toBe(list.attributes('id'))
    await list.findAll('[role=option]')[1].trigger('click')
    expect(wrapper.emitted('update:modelValue')).toBeUndefined()
    await key('ArrowDown')
    expect(input.attributes('aria-activedescendant')).toBe(list.findAll('[role=option]')[2].attributes('id'))
    await key('Enter')
    expect(wrapper.emitted('update:modelValue')).toEqual([[2]])
    expect(input.attributes('aria-expanded')).toBe('false')
  })

  it('does not accept arbitrary text, even on enter or blur', async () => {
    const { wrapper, input, key } = render()
    await input.setValue('Unknown')
    expect(wrapper.get('[role=status]').text()).toBe('No matches')
    await key('Enter')
    document.body.dispatchEvent(new Event('pointerdown'))
    await nextTick()
    expect(input.element.value).toBe('Zero')
    expect(wrapper.emitted('update:modelValue')).toBeUndefined()
  })

  it('commits a custom value only after choosing the explicit custom row', async () => {
    const { wrapper, input, key } = render({ options: [], allowCustom: true, customLabel: 'Use this value' })
    await input.trigger('click')
    await input.setValue('custom-model')

    const option = wrapper.get('[role=option]')
    expect(option.text()).toContain('custom-model')
    expect(option.text()).toContain('Use this value')
    await key('Enter')

    expect(wrapper.emitted('update:modelValue')).toEqual([['custom-model']])
    await wrapper.setProps({ modelValue: 'custom-model' })
    expect(input.element.value).toBe('custom-model')
  })

  it('clears the selected value through the named clear action', async () => {
    const { wrapper, input } = render({ clearable: true, clearLabel: 'Clear model' })
    await wrapper.get('button[aria-label="Clear model"]').trigger('click')

    expect(wrapper.emitted('update:modelValue')).toEqual([[null]])
    expect(input.element.value).toBe('')
  })

  it('waits for IME composition and only emits confirmed remote queries once', async () => {
    const { wrapper, input, key } = render({ filterMode: 'remote' })
    await input.trigger('click')
    await input.trigger('compositionstart')
    // setValue also sends change, which commits native v-model composition.
    input.element.value = '测试'
    await input.trigger('input', { isComposing: true })
    await key('Enter')
    expect(wrapper.emitted('search')).toBeUndefined()
    expect(wrapper.emitted('update:modelValue')).toBeUndefined()
    await input.trigger('compositionend')
    await input.trigger('input')
    expect(wrapper.emitted('search')).toEqual([['测试']])
    expect(wrapper.findAll('[role=option]')).toHaveLength(3)
  })

  it('emits an empty remote query when the selected label is deleted', async () => {
    const { wrapper, input } = render({ filterMode: 'remote' })
    expect(input.element.value).not.toBe('')
    await input.setValue('')
    expect(wrapper.emitted('search')).toEqual([['']])
  })

  it('keeps results while loading, handles failure and retries without submitting a value', async () => {
    const { wrapper, input } = render({ filterMode: 'remote', loading: true, retryLabel: 'Retry' })
    await input.trigger('click')
    expect(wrapper.get('[role=status]').text()).toBe('Loading')
    expect(wrapper.findAll('[role=option]')).toHaveLength(3)
    await wrapper.setProps({ loading: false, options: [], queryError: 'Offline' })
    expect(wrapper.get('[role=alert]').text()).toContain('Offline')
    await wrapper.get('[role=alert] button').trigger('click')
    expect(wrapper.emitted('retry')).toHaveLength(1)
    expect(wrapper.emitted('update:modelValue')).toBeUndefined()
  })

  it.each(['disabled', 'readonly'])('does not open or change a %s field', async property => {
    const { wrapper, input, key } = render({ [property]: true })
    await input.trigger('click')
    await key('ArrowDown')
    expect(input.attributes('aria-expanded')).toBe('false')
    expect(wrapper.emitted('update:query')).toBeUndefined()
  })

  it('exposes the entire catalog and clears pending input when access changes', async () => {
    const { wrapper, input } = render({ options: Array.from({ length: 1000 }, (_, value) => ({ value, label: `Group ${value}` })) })
    await input.trigger('click')
    expect(wrapper.findAll('[role=option]')).toHaveLength(1000)
    await input.setValue('999')
    expect(wrapper.get('[role=option]').text()).toBe('Group 999')
    await wrapper.setProps({ disabled: true, modelValue: null })
    expect(input.attributes('aria-expanded')).toBe('false')
    expect(input.element.value).toBe('')
  })
})
