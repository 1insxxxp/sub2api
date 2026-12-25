import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { PCodeBlock } from '../index'

afterEach(() => vi.unstubAllGlobals())

describe('PCodeBlock', () => {
  it('renders untrusted content as text and keeps line numbers outside the code', () => {
    const code = '<script>window.injected = true</script>\n  second line\n'
    const wrapper = mount(PCodeBlock, { props: { code, label: 'Response', copyable: false, lineNumbers: true } })
    expect(wrapper.find('script').exists()).toBe(false)
    expect(wrapper.get('code').element.textContent).toBe(code)
    const numbers = wrapper.findAll('[data-line-number]')
    expect(numbers.every(number => number.attributes('aria-hidden') === 'true')).toBe(true)
    expect(numbers.map(number => number.attributes('data-line-number'))).toEqual(['1', '2', '3'])
    expect(wrapper.get('pre').attributes('tabindex')).toBe('0')
    expect(wrapper.find('button').exists()).toBe(false)
    wrapper.unmount()
  })

  it('copies the exact source once while a copy is in flight and emits success', async () => {
    let finish!: () => void
    const writeText = vi.fn(() => new Promise<void>(resolve => { finish = resolve }))
    vi.stubGlobal('navigator', { clipboard: { writeText } })
    const code = '  {"value": 0}\n'
    const wrapper = mount(PCodeBlock, { props: { code, label: 'Payload', copyLabel: 'Copy payload', lineNumbers: true } })
    await wrapper.get('button').trigger('click')
    await wrapper.get('button').trigger('click')
    expect(writeText).toHaveBeenCalledTimes(1)
    expect(writeText).toHaveBeenCalledWith(code)
    expect(wrapper.get('button').attributes('disabled')).toBeDefined()
    finish()
    await flushPromises()
    expect(wrapper.emitted('copied')).toEqual([[]])
    expect(wrapper.get('button').attributes('disabled')).toBeUndefined()
    wrapper.unmount()
  })

  it('reports clipboard failure without replacing the content', async () => {
    vi.stubGlobal('navigator', { clipboard: { writeText: vi.fn().mockRejectedValue(new Error('denied')) } })
    const wrapper = mount(PCodeBlock, { props: { code: 'original', label: 'Response', copyLabel: 'Copy' } })
    await wrapper.get('button').trigger('click')
    await flushPromises()
    expect(wrapper.emitted('error')?.[0]?.[0]).toBeInstanceOf(Error)
    expect(wrapper.get('code').text()).toBe('original')
    expect(wrapper.emitted('copied')).toBeUndefined()
    wrapper.unmount()
  })

  it('offers explicit scrolling without moving keyboard focus', () => {
    const wrapper = mount(PCodeBlock, { props: { code: 'one\ntwo', label: 'Response' } })
    const region = wrapper.get('pre').element
    Object.defineProperty(region, 'scrollHeight', { value: 480 })
    wrapper.vm.scrollToEnd()
    expect(region.scrollTop).toBe(480)
    expect(document.activeElement).not.toBe(region)
    wrapper.unmount()
  })

  it('supports selection, wrapping, bounded height and unique accessible names', async () => {
    const wrapper = mount({ components: { PCodeBlock }, template: '<div><PCodeBlock code="one&#10;two" label="First" :copyable="false" wrap line-numbers :max-height="320" /><PCodeBlock code="second" label="Second" :copyable="false" :max-height="-1" /></div>' }, { attachTo: document.body })
    const [first, second] = wrapper.findAllComponents(PCodeBlock)
    expect(first.get('pre').attributes('aria-labelledby')).not.toBe(second.get('pre').attributes('aria-labelledby'))
    expect(first.attributes('data-wrap')).toBe('true')
    expect(first.get('pre').attributes('style')).toContain('320px')
    expect(second.get('pre').attributes('style')).toBeUndefined()
    first.vm.selectAll()
    expect(document.getSelection()?.toString()).toBe('one\ntwo')
    expect(document.activeElement).toBe(first.get('pre').element)
    wrapper.unmount()
  })
})
