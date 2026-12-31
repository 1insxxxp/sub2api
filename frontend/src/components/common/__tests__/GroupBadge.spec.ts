import { readFileSync } from 'node:fs'
import { dirname, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'
import { mount } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'
import { platformGroupBadgeClass } from '@/utils/platformColors'
import GroupBadge from '../GroupBadge.vue'

vi.mock('vue-i18n', async () => {
  const actual = await vi.importActual<typeof import('vue-i18n')>('vue-i18n')
  return {
    ...actual,
    useI18n: () => ({
      t: (key: string) => key
    })
  }
})

vi.mock('@/stores/app', () => ({
  useAppStore: () => ({ cachedPublicSettings: null })
}))

const mountBadge = (props: Record<string, unknown>) =>
  mount(GroupBadge, {
    props: {
      name: 'Test Group',
      platform: 'openai',
      ...props
    },
    global: {
      stubs: {
        PlatformIcon: true
      }
    }
  })

describe('GroupBadge', () => {
  it.each(['openai', 'gemini', 'anthropic', 'composite'])('leaves the selector surface to the parent for %s', (platform) => {
    const wrapper = mountBadge({ platform, neutral: true, rateMultiplier: 2, userRateMultiplier: 0.5 })
    expect(wrapper.classes()).toContain('group-badge-neutral')
    expect(wrapper.find('[class*="bg-"]').exists()).toBe(false)
    expect(wrapper.get('[data-test="group-badge-name"]').classes()).toContain('truncate')
    expect(wrapper.get('.group-badge-meta').text()).toContain('0.5x')
    expect(wrapper.get('.line-through').text()).toBe('2x')
  })

  it('never shows a uniform multiplier or peak rate for a category default group', () => {
    const wrapper = mountBadge({ isCategoryDefault: true, rateMultiplier: 1, userRateMultiplier: 0.5, peakRateEnabled: true, peakStart: '08:00', peakEnd: '12:00' })
    expect(wrapper.text()).toContain('categoryDefaults.badge')
    expect(wrapper.text()).not.toContain('1x')
    expect(wrapper.text()).not.toContain('0.5x')
    expect(wrapper.find('.group-badge-peak').exists()).toBe(false)
  })
  it('sources platform colors from the shared visual theme', () => {
    const componentDirectory = resolve(dirname(fileURLToPath(import.meta.url)), '..')

    expect(readFileSync(resolve(componentDirectory, 'GroupBadge.vue'), 'utf8'))
      .toContain("from '@/utils/platformColors'")
  })

  it.each([
    ['anthropic', ['bg-amber-50', 'text-amber-700']],
    ['openai', ['bg-green-50', 'text-green-700']],
    ['gemini', ['bg-sky-50', 'text-sky-700']],
    ['antigravity', ['bg-fuchsia-50', 'text-fuchsia-700']],
    ['grok', ['bg-zinc-100', 'text-zinc-700']],
    ['composite', ['bg-cyan-50', 'text-cyan-800']],
    ['unknown', ['bg-emerald-100', 'text-emerald-700']],
  ])('keeps the normal %s platform theme', (platform, expectedClasses) => {
    const wrapper = mountBadge({ platform, showRate: false })

    expect(wrapper.classes()).toEqual(expect.arrayContaining(expectedClasses))
    expect(wrapper.classes()).toEqual(expect.arrayContaining(platformGroupBadgeClass(platform).split(' ')))
  })

  it('formats visible rate multipliers with at most two decimals', () => {
    const wrapper = mountBadge({
      rateMultiplier: 1,
      userRateMultiplier: 0.0635
    })

    expect(wrapper.text()).toContain('1x')
    expect(wrapper.text()).toContain('0.06x')
    expect(wrapper.text()).not.toContain('0.0635x')
  })

  it('trims trailing zeros from standard rate labels', () => {
    const wrapper = mountBadge({
      rateMultiplier: 1.5
    })

    expect(wrapper.text()).toContain('1.5x')
    expect(wrapper.text()).not.toContain('1.50x')
  })

  it('keeps the name and rate on one line when legacy callers request wrapping', () => {
    const wrapper = mountBadge({
      name: 'A very long group name that should be truncated on mobile',
      rateMultiplier: 1.5,
      wrapName: true
    })
    const name = wrapper.get('[data-test="group-badge-name"]')

    expect(wrapper.classes()).toContain('flex-nowrap')
    expect(wrapper.classes()).toContain('whitespace-nowrap')
    expect(name.classes()).toEqual(expect.arrayContaining(['min-w-0', 'truncate', 'whitespace-nowrap']))
    expect(wrapper.get('.group-badge-wrap').exists()).toBe(true)
  })
})
