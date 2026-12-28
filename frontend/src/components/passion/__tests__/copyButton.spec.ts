import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { PCopyButton } from '../index'

afterEach(() => {
  vi.useRealTimers()
  vi.unstubAllGlobals()
})

describe('PCopyButton', () => {
  it('copies the current text once and restores the icon after the success window', async () => {
    vi.useFakeTimers()
    const writeText = vi.fn().mockResolvedValue(undefined)
    vi.stubGlobal('navigator', { clipboard: { writeText } })
    const wrapper = mount(PCopyButton, {
      props: { text: 'first', label: 'Copy value', successLabel: 'Copied', errorLabel: 'Copy failed' },
    })

    await wrapper.get('button').trigger('click')
    expect(writeText).toHaveBeenCalledWith('first')
    expect(wrapper.emitted('copied')).toEqual([[]])
    expect(wrapper.get('button').attributes('aria-label')).toBe('Copied')
    await vi.advanceTimersByTimeAsync(1599)
    expect(wrapper.get('button').attributes('aria-label')).toBe('Copied')
    await vi.advanceTimersByTimeAsync(1)
    expect(wrapper.get('button').attributes('aria-label')).toBe('Copy value')
    wrapper.unmount()
  })

  it('uses the latest value and prevents duplicate writes while the clipboard is pending', async () => {
    let finish!: () => void
    const writeText = vi.fn(() => new Promise<void>(resolve => { finish = resolve }))
    vi.stubGlobal('navigator', { clipboard: { writeText } })
    const wrapper = mount(PCopyButton, {
      props: { text: 'first', label: 'Copy', successLabel: 'Copied', errorLabel: 'Select text' },
    })

    await wrapper.setProps({ text: 'latest' })
    await wrapper.get('button').trigger('click')
    await wrapper.get('button').trigger('click')
    expect(writeText).toHaveBeenCalledTimes(1)
    expect(writeText).toHaveBeenCalledWith('latest')
    finish()
    await flushPromises()
    expect(wrapper.emitted('copied')).toHaveLength(1)
    wrapper.unmount()
  })

  it('exposes a selectable fallback without claiming success when clipboard access fails', async () => {
    vi.stubGlobal('navigator', { clipboard: { writeText: vi.fn().mockRejectedValue(new Error('denied')) } })
    const wrapper = mount(PCopyButton, {
      props: { text: 'authorized-value', label: 'Copy', successLabel: 'Copied', errorLabel: 'Select text to copy' },
    })

    await wrapper.get('button').trigger('click')
    await flushPromises()
    expect(wrapper.emitted('copied')).toBeUndefined()
    expect(wrapper.emitted('error')?.[0]?.[0]).toBeInstanceOf(Error)
    expect(wrapper.get('[role="alert"]').text()).toContain('Select text to copy')
    expect(wrapper.get('input').element.value).toBe('authorized-value')
    const select = vi.spyOn(HTMLInputElement.prototype, 'select')
    await wrapper.get('.p-copy-fallback button').trigger('click')
    expect(select).toHaveBeenCalledOnce()
    wrapper.unmount()
  })

  it('does not touch the clipboard when disabled', async () => {
    const writeText = vi.fn()
    vi.stubGlobal('navigator', { clipboard: { writeText } })
    const wrapper = mount(PCopyButton, {
      props: { text: 'secret', label: 'Copy', successLabel: 'Copied', errorLabel: 'Select text', disabled: true },
    })
    await wrapper.get('button').trigger('click')
    expect(writeText).not.toHaveBeenCalled()
    wrapper.unmount()
  })
})
