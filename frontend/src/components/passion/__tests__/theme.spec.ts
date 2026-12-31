import { mount } from '@vue/test-utils'
import { defineComponent, nextTick, ref } from 'vue'
import { afterEach, describe, expect, it, vi } from 'vitest'
import * as ui from '..'

const options = [
  { value: 'blue', label: '蓝色' }, { value: 'teal', label: '青绿' },
  { value: 'coral', label: '珊瑚' }, { value: 'graphite', label: '石墨' }
] as const

afterEach(() => vi.restoreAllMocks())

describe('Passion UI appearance', () => {
  it.each(options)('keeps the logo independent of the $value accent palette', ({ value }) => {
    expect(ui.themeColors(value, 'light').logo).toBe('#000000')
    expect(ui.themeColors(value, 'dark').logo).toBe('currentColor')
  })

  it('keeps neutral surfaces and commands while pairing blue light with neon-green dark accents', () => {
    expect(ui.themeColors('blue', 'light').surface).toBe('#ffffff')
    expect(ui.themeColors('blue', 'light').surfaceRaised).toBe('#ffffff')
    expect(ui.themeColors('blue', 'light').brand).toBe('#2459c4')
    expect(ui.themeColors('blue', 'dark').brand).toBe('#b6f542')
    expect(ui.themeColors('blue', 'light').brandRgb).toBe('36 89 196')
    expect(ui.themeColors('blue', 'dark').brandRgb).toBe('182 245 66')
    expect(ui.themeColors('blue', 'light').primary).toBe('#171717')
    expect(ui.themeColors('blue', 'dark').primary).toBe('#ededed')
    for (const mode of ['light', 'dark'] as const) {
      const blue = ui.themeColors('blue', mode)
      const teal = ui.themeColors('teal', mode)
      expect(blue.brand).not.toBe(teal.brand)
      for (const key of ['success', 'danger', 'warning', 'text', 'surface'] as const) {
        expect(blue[key]).toBe(teal[key])
      }
    }
  })

  it('defaults to dark without a saved preference and persists changes', async () => {
    const storage = { getItem: vi.fn(() => null), setItem: vi.fn((_key: string, _value: string) => undefined) }
    let state!: ReturnType<typeof ui.usePassionTheme>
    const wrapper = mount(defineComponent({ setup() {
      state = ui.usePassionTheme({ storage })
      return () => null
    } }))
    expect(state.palette.value).toBe('blue')
    expect(state.mode.value).toBe('dark')
    state.palette.value = 'coral'
    state.mode.value = 'light'
    await nextTick()
    expect(JSON.parse(storage.setItem.mock.calls.at(-1)![1])).toEqual({ palette: 'coral', mode: 'light' })
    wrapper.unmount()
  })

  it.each(['not-json', 'null', '[]', '{"palette":"unknown","mode":"auto"}', '{"palette":["teal"]}', '{"palette":{"toString":true}}'])('recovers from saved value %s', value => {
    const storage = { getItem: () => value, setItem: vi.fn() }
    let state!: ReturnType<typeof ui.usePassionTheme>
    const wrapper = mount(defineComponent({ setup() {
      state = ui.usePassionTheme({ storage })
      return () => null
    } }))
    expect(state.palette.value).toBe('blue')
    expect(state.mode.value).toBe('dark')
    wrapper.unmount()
  })

  it.each(['light', 'dark'])('restores a saved %s selection without writing it on mount', mode => {
    const storage = { getItem: () => JSON.stringify({ palette: 'teal', mode }), setItem: vi.fn() }
    let state!: ReturnType<typeof ui.usePassionTheme>
    const wrapper = mount(defineComponent({ setup() {
      state = ui.usePassionTheme({ storage })
      return () => null
    } }))
    expect(state.palette.value).toBe('teal')
    expect(state.mode.value).toBe(mode)
    expect(storage.setItem).not.toHaveBeenCalled()
    wrapper.unmount()
  })

  it('keeps switching usable when browser storage is blocked', async () => {
    const storage = { getItem: () => { throw Error('blocked') }, setItem: () => { throw Error('blocked') } }
    let state!: ReturnType<typeof ui.usePassionTheme>
    const wrapper = mount(defineComponent({ setup() {
      state = ui.usePassionTheme({ storage })
      return () => null
    } }))
    state.palette.value = 'graphite'
    await nextTick()
    expect(state.palette.value).toBe('graphite')
    wrapper.unmount()
  })

  it('normalizes each stored field independently and stops persisting after unmount', async () => {
    const storage = { getItem: () => '{"palette":"toString","mode":"dark"}', setItem: vi.fn() }
    let state!: ReturnType<typeof ui.usePassionTheme>
    const wrapper = mount(defineComponent({ setup() {
      state = ui.usePassionTheme({ storage })
      return () => null
    } }))
    expect(state.palette.value).toBe('blue')
    expect(state.mode.value).toBe('dark')
    wrapper.unmount()
    state.palette.value = 'coral'
    await nextTick()
    expect(storage.setItem).not.toHaveBeenCalled()
  })

  it('uses named radio choices, marks selection and emits one change per user selection', async () => {
    const wrapper = mount(ui.PThemePicker, { props: { modelValue: 'blue', label: '主题色', options } })
    expect(wrapper.get('legend').text()).toBe('主题色')
    const radios = wrapper.findAll<HTMLInputElement>('input[type=radio]')
    expect(radios).toHaveLength(4)
    expect(radios[0].element.checked).toBe(true)
    await radios[1].setValue(true)
    expect(wrapper.emitted('update:modelValue')).toEqual([['teal']])
    await wrapper.setProps({ modelValue: 'teal', disabled: true })
    expect(wrapper.get('fieldset').element.disabled).toBe(true)
    await radios[2].trigger('change')
    expect(wrapper.emitted('update:modelValue')).toHaveLength(1)
    wrapper.unmount()
  })

  it('isolates each radio group name and exposes focus without selecting another palette', () => {
    const wrapper = mount(defineComponent({
      components: { PThemePicker: ui.PThemePicker }, setup() {
        const second = ref<InstanceType<typeof ui.PThemePicker>>()
        return { options, second, focusSecond: () => second.value?.focus({ preventScroll: true }) }
      },
      template: '<PThemePicker model-value="blue" label="主题色" :options="options" /><PThemePicker ref="second" model-value="teal" label="主题色" :options="options" />'
    }), { attachTo: document.body })
    const [first, second] = wrapper.findAllComponents(ui.PThemePicker)
    expect(first.get('input').attributes('name')).not.toBe(second.get('input').attributes('name'))
    const focus = vi.spyOn(second.findAll('input')[1].element as HTMLInputElement, 'focus')
    wrapper.vm.focusSecond()
    expect(focus).toHaveBeenCalledWith({ preventScroll: true })
    expect(document.activeElement).toBe(second.findAll('input')[1].element)
    expect(second.emitted('update:modelValue')).toBeUndefined()
    wrapper.unmount()
  })
})
