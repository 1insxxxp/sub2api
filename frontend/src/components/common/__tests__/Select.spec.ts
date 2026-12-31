import { mount } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { nextTick } from 'vue'

import Select from '../Select.vue'

vi.mock('vue-i18n', async () => {
  const actual = await vi.importActual<typeof import('vue-i18n')>('vue-i18n')
  return {
    ...actual,
    useI18n: () => ({ t: (key: string) => key }),
  }
})

const originalInnerWidth = window.innerWidth
let unmountWrapper: (() => void) | undefined

const setViewportWidth = (width: number) => {
  Object.defineProperty(window, 'innerWidth', {
    configurable: true,
    value: width,
  })
}

const mockTriggerRect = (left: number, width: number) => {
  vi.spyOn(HTMLElement.prototype, 'getBoundingClientRect').mockReturnValue({
    x: left,
    y: 20,
    top: 20,
    right: left + width,
    bottom: 60,
    left,
    width,
    height: 40,
    toJSON: () => ({}),
  })
}

const openSelect = async () => {
  const wrapper = mount(Select, {
    props: {
      modelValue: null,
      mobileSheet: false,
      options: [
        {
          value: 'example',
          label: 'very-long-unbroken-option-value-that-must-not-overflow',
        },
      ],
    },
  })
  unmountWrapper = () => wrapper.unmount()

  await wrapper.get('button').trigger('click')
  await nextTick()

  return document.body.querySelector<HTMLElement>('.select-dropdown-portal')
}

afterEach(() => {
  unmountWrapper?.()
  unmountWrapper = undefined
  document.body.innerHTML = ''
  document.body.style.overflow = ''
  document.documentElement.classList.remove('workspace-console-theme')
  setViewportWidth(originalInnerWidth)
  vi.useRealTimers()
  vi.restoreAllMocks()
})

describe('Select dropdown viewport constraints', () => {
  it('preserves the existing 200px minimum width when space is available', async () => {
    setViewportWidth(1024)
    mockTriggerRect(20, 80)

    const dropdown = await openSelect()

    expect(dropdown).not.toBeNull()
    expect(dropdown?.style.left).toBe('20px')
    expect(dropdown?.style.minWidth).toBe('200px')
    expect(dropdown?.style.maxWidth).toBe('996px')
  })

  it('shrinks the minimum width to fit near the right viewport edge', async () => {
    setViewportWidth(320)
    mockTriggerRect(220, 80)

    const dropdown = await openSelect()

    expect(dropdown).not.toBeNull()
    expect(dropdown?.style.left).toBe('220px')
    expect(dropdown?.style.minWidth).toBe('92px')
    expect(dropdown?.style.maxWidth).toBe('92px')
  })

  it('clamps a trigger left of the viewport to the safe padding', async () => {
    setViewportWidth(320)
    mockTriggerRect(-20, 80)

    const dropdown = await openSelect()

    expect(dropdown).not.toBeNull()
    expect(dropdown?.style.left).toBe('8px')
    expect(dropdown?.style.minWidth).toBe('200px')
    expect(dropdown?.style.maxWidth).toBe('304px')
  })

  it('clamps an offscreen-right trigger position to the viewport boundary', async () => {
    setViewportWidth(320)
    mockTriggerRect(400, 80)

    const dropdown = await openSelect()

    expect(dropdown).not.toBeNull()
    expect(dropdown?.style.left).toBe('312px')
    expect(dropdown?.style.minWidth).toBe('0px')
    expect(dropdown?.style.maxWidth).toBe('0px')
  })

  it('keeps its menu in the nearest native dialog top layer', async () => {
    const dialog = document.createElement('dialog')
    dialog.setAttribute('open', '')
    const mountTarget = document.createElement('div')
    dialog.append(mountTarget)
    document.body.append(dialog)

    const wrapper = mount(Select, {
      attachTo: mountTarget,
      props: {
        modelValue: null,
        mobileSheet: false,
        options: [{ value: 'token', label: 'Token' }],
      },
    })
    unmountWrapper = () => wrapper.unmount()

    await wrapper.get('button').trigger('click')
    await nextTick()

    const dropdown = dialog.querySelector('.select-dropdown-portal')
    expect(dropdown).not.toBeNull()
    expect(dropdown?.closest('dialog')).toBe(dialog)
  })
})

describe('Select mobile sheet', () => {
  it('uses a bottom sheet for every select on mobile by default', async () => {
    setViewportWidth(390)
    const wrapper = mount(Select, {
      props: {
        modelValue: null,
        searchable: true,
        options: [
          { value: 'example', label: 'Example', platform: 'anthropic' },
        ],
      },
    })
    unmountWrapper = () => wrapper.unmount()

    await wrapper.get('button').trigger('click')
    await nextTick()

    const layer = document.body.querySelector('.select-dropdown-layer-mobile')
    const dropdown = document.body.querySelector<HTMLElement>('.select-dropdown-portal')
    expect(layer).not.toBeNull()
    expect(dropdown?.style.zIndex).toBe('100000020')
    expect(dropdown?.querySelector('.select-sheet-handle')).not.toBeNull()
    expect(dropdown?.querySelectorAll('.select-option-icon')).toHaveLength(1)
    expect(dropdown?.querySelector('.select-option-icon')?.className).toContain('bg-orange-500/10')
    expect(document.body.style.overflow).toBe('hidden')

    await wrapper.get('button').trigger('click')
    await nextTick()
    expect(document.body.style.overflow).toBe('')
  })

  it('uses a neutral icon for options without a platform', async () => {
    setViewportWidth(390)
    const wrapper = mount(Select, {
      props: {
        modelValue: null,
        options: [{ value: 'all', label: 'All', icon: 'clock' }],
      },
    })
    unmountWrapper = () => wrapper.unmount()

    await wrapper.get('button').trigger('click')
    await nextTick()

    const icon = document.body.querySelector('.select-option-icon')
    expect(icon?.className).toContain('select-option-icon-generic')
    expect(icon?.className).not.toContain('bg-orange-500/10')
    expect(icon?.querySelector('svg')).not.toBeNull()
  })

  it('preserves a parent modal scroll lock when a regular select is opened or unmounted', async () => {
    document.body.style.overflow = 'hidden'
    await openSelect()
    expect(document.body.style.overflow).toBe('hidden')
    unmountWrapper?.()
    unmountWrapper = undefined
    expect(document.body.style.overflow).toBe('hidden')
  })

  it('closes the mobile sheet on backdrop click and Escape', async () => {
    setViewportWidth(390)
    const wrapper = mount(Select, {
      props: {
        modelValue: null,
        mobileSheet: true,
        options: [{ value: 'example', label: 'Example' }],
      },
    })
    unmountWrapper = () => wrapper.unmount()
    await wrapper.get('button').trigger('click')
    document.body.querySelector<HTMLElement>('.select-dropdown-layer-mobile')?.click()
    await nextTick()
    expect(wrapper.get('button').attributes('aria-expanded')).toBe('false')
    expect(document.body.style.overflow).toBe('')

    await wrapper.get('button').trigger('click')
    window.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape' }))
    await nextTick()
    expect(wrapper.get('button').attributes('aria-expanded')).toBe('false')
    expect(document.body.style.overflow).toBe('')
  })
})

describe('Select workspace appearance', () => {
  it('adopts the Passion trigger and teleported menu inside the workspace shell', async () => {
    document.documentElement.classList.add('workspace-console-theme')
    const wrapper = mount(Select, {
      props: {
        modelValue: null,
        mobileSheet: false,
        options: [{ value: 'one', label: 'One' }],
      },
    })
    unmountWrapper = () => wrapper.unmount()

    await nextTick()
    expect(wrapper.get('.passion-select').classes()).toContain('passion-ui')
    await wrapper.get('button').trigger('click')
    await nextTick()

    expect(document.body.querySelector('.select-dropdown-portal')?.classList.contains('passion-ui')).toBe(true)
  })
})

describe('Select remote search', () => {
  const mountRemoteSelect = (props: Record<string, unknown> = {}) => {
    const wrapper = mount(Select, {
      props: {
        modelValue: null,
        remote: true,
        options: [
          { value: 'alpha', label: 'Alpha account' },
          { value: 'beta', label: 'Beta account' },
        ],
        ...props,
      },
    })
    unmountWrapper = () => wrapper.unmount()
    return wrapper
  }

  const openDropdown = async () => {
    const dropdown = document.body.querySelector<HTMLElement>('.select-dropdown-portal')
    expect(dropdown).not.toBeNull()
    return dropdown as HTMLElement
  }

  const typeSearchQuery = async (query: string) => {
    const dropdown = await openDropdown()
    const input = dropdown.querySelector<HTMLInputElement>('.select-search-input')
    expect(input).not.toBeNull()
    input!.value = query
    input!.dispatchEvent(new Event('input'))
    await nextTick()
  }

  it('emits debounced search events and skips local filtering in remote mode', async () => {
    vi.useFakeTimers()
    const wrapper = mountRemoteSelect()
    await wrapper.get('button').trigger('click')
    await nextTick()

    await typeSearchQuery('zzz')

    // 防抖窗口内不触发。
    expect(wrapper.emitted('search')).toBeUndefined()
    await vi.advanceTimersByTimeAsync(300)

    expect(wrapper.emitted('search')).toEqual([['zzz']])
    // 远程模式不做本地过滤：无命中的 query 下选项仍完整展示（由父组件更新 options）。
    const dropdown = await openDropdown()
    const labels = [...dropdown.querySelectorAll('.select-option-label')].map((el) => el.textContent)
    expect(labels).toContain('Alpha account')
    expect(labels).toContain('Beta account')
  })

  it('supports a fuzzy search option in remote creatable mode alongside server suggestions', async () => {
    const wrapper = mountRemoteSelect({ creatable: true })
    await wrapper.get('button').trigger('click')
    await typeSearchQuery('307659')

    const dropdown = await openDropdown()
    const options = [...dropdown.querySelectorAll<HTMLElement>('[role="option"]')]
    expect(options.map(option => option.textContent)).toEqual([
      'common.search "307659"', 'Alpha account', 'Beta account',
    ])
    options[0].click()
    await nextTick()
    expect(wrapper.emitted('update:modelValue')).toEqual([['307659']])
    expect(wrapper.get('button').attributes('aria-expanded')).toBe('false')
  })

  it('keeps an exact remote match without duplicating its value as a keyword option', async () => {
    const wrapper = mountRemoteSelect({ creatable: true })
    await wrapper.get('button').trigger('click')
    await typeSearchQuery('alpha')

    const dropdown = await openDropdown()
    const options = [...dropdown.querySelectorAll<HTMLElement>('[role="option"]')]
    expect(options.map(option => option.textContent)).toEqual(['Alpha account', 'Beta account'])
    options[0].click()
    await nextTick()
    expect(wrapper.emitted('update:modelValue')).toEqual([['alpha']])
  })

  it('does not emit search when the dropdown closes and the query resets', async () => {
    vi.useFakeTimers()
    const wrapper = mountRemoteSelect()
    await wrapper.get('button').trigger('click')
    await nextTick()

    await typeSearchQuery('hidden')

    // 关闭下拉：排队中的防抖定时器应被取消，也不应因 query 重置而尾随 emit。
    await wrapper.get('button').trigger('click')
    await nextTick()
    await vi.advanceTimersByTimeAsync(300)

    expect(wrapper.emitted('search')).toBeUndefined()
  })

  it('shows the loading text instead of empty text while loading with no options', async () => {
    const wrapper = mountRemoteSelect({ options: [], loading: true })
    await wrapper.get('button').trigger('click')
    await nextTick()

    const dropdown = await openDropdown()
    expect(dropdown.querySelector('.select-empty')?.textContent).toContain('common.loading')
  })

  it('keeps local filtering and emits nothing when remote is not set', async () => {
    vi.useFakeTimers()
    const wrapper = mount(Select, {
      props: {
        modelValue: null,
        searchable: true,
        options: [
          { value: 'alpha', label: 'Alpha account' },
          { value: 'beta', label: 'Beta account' },
        ],
      },
    })
    unmountWrapper = () => wrapper.unmount()
    await wrapper.get('button').trigger('click')
    await nextTick()

    await typeSearchQuery('alpha')
    await vi.advanceTimersByTimeAsync(300)

    expect(wrapper.emitted('search')).toBeUndefined()
    const dropdown = await openDropdown()
    const labels = [...dropdown.querySelectorAll('.select-option-label')].map((el) => el.textContent)
    expect(labels).toEqual(['Alpha account'])
  })
})

describe('Select creatable and value search', () => {
  it('renders search input and creates custom option even when options list is empty', async () => {
    const wrapper = mount(Select, {
      props: {
        modelValue: '',
        options: [],
        creatable: true,
        creatablePrefix: 'Use model',
        valueKey: 'id',
        labelKey: 'display_name',
      },
    })
    unmountWrapper = () => wrapper.unmount()

    await wrapper.get('button').trigger('click')
    await nextTick()

    const dropdown = document.body.querySelector<HTMLElement>('.select-dropdown-portal')
    expect(dropdown).not.toBeNull()
    const input = dropdown!.querySelector<HTMLInputElement>('.select-search-input')
    expect(input).not.toBeNull()

    input!.value = 'gpt-image-2.6-sunburst'
    input!.dispatchEvent(new Event('input'))
    await nextTick()

    const option = dropdown!.querySelector<HTMLElement>('.select-option')
    expect(option).not.toBeNull()
    expect(option!.textContent).toContain('Use model "gpt-image-2.6-sunburst"')

    option!.click()
    await nextTick()

    expect(wrapper.emitted('update:modelValue')).toEqual([['gpt-image-2.6-sunburst']])
  })

  it('matches string option values when display labels use spaces', async () => {
    const wrapper = mount(Select, {
      props: {
        modelValue: '',
        searchable: true,
        creatable: true,
        creatablePrefix: 'Use model',
        valueKey: 'id',
        labelKey: 'display_name',
        options: [
          { id: 'gpt-image-2.6-sunburst', display_name: 'GPT Image 2.6 Sunburst' },
          { id: 'gpt-5.6-sol', display_name: 'GPT-5.6 Sol' },
        ],
      },
    })
    unmountWrapper = () => wrapper.unmount()

    await wrapper.get('button').trigger('click')
    await nextTick()

    const dropdown = document.body.querySelector<HTMLElement>('.select-dropdown-portal')!
    const input = dropdown.querySelector<HTMLInputElement>('.select-search-input')!
    input.value = 'gpt-image-2.6-sunburst'
    input.dispatchEvent(new Event('input'))
    await nextTick()

    const labels = [...dropdown.querySelectorAll('.select-option-label')].map((el) => el.textContent)
    expect(labels).toEqual(['GPT Image 2.6 Sunburst'])
    dropdown.querySelector<HTMLElement>('.select-option-label')!.click()
    await nextTick()
    expect(wrapper.emitted('update:modelValue')).toEqual([['gpt-image-2.6-sunburst']])
  })
})
