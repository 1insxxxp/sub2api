import { mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'

import PublicPreferences from '../PublicPreferences.vue'

const state = vi.hoisted(() => ({
  locale: { value: 'zh' },
  dark: false,
  setTheme: vi.fn(),
  setLocale: vi.fn(async (code: string) => { state.locale.value = code }),
}))

vi.mock('vue-i18n', () => ({
  useI18n: () => ({
    locale: state.locale,
    t: (key: string) => key,
  }),
}))

vi.mock('@/i18n', () => ({
  availableLocales: [
    { code: 'zh', name: '中文' },
    { code: 'en', name: 'English' },
  ],
  setLocale: state.setLocale,
}))

vi.mock('@/stores', () => ({
  useAppStore: () => ({
    get isDarkTheme() { return state.dark },
    setTheme: state.setTheme,
  }),
}))

function mountPreferences(showTheme = true) {
  return mount(PublicPreferences, {
    props: { showTheme },
    global: {
      stubs: {
        PIconButton: {
          props: ['icon', 'label'],
          emits: ['click'],
          template: '<button :data-icon="icon" :aria-label="label" @click="$emit(\'click\')" />',
        },
      },
    },
  })
}

beforeEach(() => {
  state.locale.value = 'zh'
  state.dark = false
  vi.clearAllMocks()
})

describe('PublicPreferences', () => {
  it('uses the same globe language action as the public home page', async () => {
    const wrapper = mountPreferences()
    const buttons = wrapper.findAll('button')

    expect(buttons[0].attributes('data-test')).toBe('locale-switcher-trigger')
    expect(buttons[0].attributes('data-icon')).toBe('globe')
    expect(buttons[0].attributes('aria-label')).toBe('English')
    expect(buttons[1].attributes('data-icon')).toBe('moon')
    await buttons[0].trigger('click')
    await Promise.resolve()
    expect(state.setLocale).toHaveBeenCalledWith('en')
    expect(state.locale.value).toBe('en')
  })

  it('waits for the locale request and prevents a duplicate click while switching', async () => {
    let resolveLocale!: () => void
    state.setLocale.mockImplementationOnce(() => new Promise<void>(resolve => { resolveLocale = resolve }))
    const wrapper = mountPreferences()
    const button = wrapper.get('[data-test="locale-switcher-trigger"]')

    await button.trigger('click')
    expect(button.attributes('disabled')).toBeDefined()
    await button.trigger('click')
    expect(state.setLocale).toHaveBeenCalledOnce()

    resolveLocale()
    await Promise.resolve()
    await Promise.resolve()
    expect(button.attributes('disabled')).toBeUndefined()
  })

  it('can render the home-matched language action without duplicating the header theme control', () => {
    const wrapper = mountPreferences(false)

    expect(wrapper.findAll('button')).toHaveLength(1)
    expect(wrapper.get('button').attributes('data-icon')).toBe('globe')
  })
})
