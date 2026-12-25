import { afterEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, mount } from '@vue/test-utils'
import DataImportFileField from '../DataImportFileField.vue'

enableAutoUnmount(afterEach)
const first = new File(['{}'], 'first.json', { type: 'application/json' })
const second = new File(['{}'], 'second.json', { type: 'application/json' })
const setup = (extra = {}) => mount(DataImportFileField, { props: {
  files: [], label: 'Data file', chooseLabel: 'Choose file', emptyLabel: 'Select a file',
  accept: 'application/json,.json', help: 'JSON (.json)', ...extra
} })

describe('data import file field', () => {
  it('opens the native picker from a labelled command and preserves accept/multiple', async () => {
    const wrapper = setup({ multiple: true })
    const input = wrapper.get('input[type="file"]')
    const open = vi.spyOn(input.element as HTMLInputElement, 'click')
    await wrapper.get('button').trigger('click')
    expect(open).toHaveBeenCalledOnce()
    expect(input.attributes('accept')).toBe('application/json,.json')
    expect(input.attributes('multiple')).toBeDefined()
    expect(wrapper.get('label').attributes('for')).toBe(input.attributes('id'))
    const helpId = wrapper.get('button').attributes('aria-describedby')
    expect(wrapper.find(`[id="${helpId}"]`).text()).toBe('JSON (.json)')
  })

  it('allows the same file to be selected again and leaves cancellation local', async () => {
    const wrapper = setup({ files: [first] })
    const input = wrapper.get('input')
    Object.defineProperty(input.element, 'files', { value: [first], configurable: true })
    await input.trigger('change')
    await input.trigger('change')
    expect(wrapper.emitted('select')).toEqual([[[first]], [[first]]])
    Object.defineProperty(input.element, 'files', { value: [], configurable: true })
    await input.trigger('change')
    expect(wrapper.emitted('select')).toHaveLength(2)
    expect(wrapper.text()).toContain('first.json')
  })

  it.each([true, false])('uses the same multiple=%s rule for drag and picker', async multiple => {
    const wrapper = setup({ multiple })
    const drop = wrapper.get('.data-import-drop')
    await drop.trigger('dragenter')
    await drop.trigger('dragenter')
    await drop.trigger('dragleave')
    expect(drop.attributes('data-active')).toBe('true')
    await drop.trigger('drop', { dataTransfer: { files: [first, second] } })
    expect(drop.attributes('data-active')).toBe('false')
    expect(wrapper.emitted('select')?.[0]).toEqual([multiple ? [first, second] : [first]])
  })

  it('locks picker and drop during import and restores the neutral drag state', async () => {
    const wrapper = setup()
    await wrapper.get('.data-import-drop').trigger('dragenter')
    await wrapper.setProps({ disabled: true })
    const drop = wrapper.get('.data-import-drop')
    expect(drop.attributes('data-active')).toBe('false')
    expect(wrapper.get('button').attributes('disabled')).toBeDefined()
    expect(wrapper.get('input').attributes('disabled')).toBeDefined()
    const event = new Event('drop', { cancelable: true, bubbles: true })
    Object.defineProperty(event, 'dataTransfer', { value: { files: [first] } })
    drop.element.dispatchEvent(event)
    expect(event.defaultPrevented).toBe(true)
    expect(wrapper.emitted('select')).toBeUndefined()
  })

  it('renders every filename as escaped text', () => {
    const wrapper = setup({ files: [first, new File(['{}'], '<img src=x onerror=alert(1)>.json')] })
    expect(wrapper.findAll('li')).toHaveLength(2)
    expect(wrapper.text()).toContain('<img src=x onerror=alert(1)>.json')
    expect(wrapper.find('img').exists()).toBe(false)
  })
})
