import { enableAutoUnmount, mount } from '@vue/test-utils'
import { nextTick, ref } from 'vue'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import DateRangePicker from '../DateRangePicker.vue'

vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key, locale: ref('en') }) }))
enableAutoUnmount(afterEach)
beforeEach(() => {
  vi.useFakeTimers()
  vi.setSystemTime(new Date(2026, 11, 31, 12))
})
afterEach(() => vi.useRealTimers())

async function open(date = '2024-02-29') {
  const w = mount(DateRangePicker, { attachTo: document.body, props: { startDate: date, endDate: date } })
  await w.get('.p-range-calendar-trigger').trigger('click')
  await nextTick()
  return w
}

describe('shared date range calendar', () => {
  it('previews and sorts reverse selection across a leap month, applying exactly once', async () => {
    const w = await open()
    expect(w.get('[role=grid]').attributes('aria-label')).toContain('February 2024')
    await w.get('[data-date="2024-02-29"]').trigger('click')
    await w.get('[data-date="2024-02-26"]').trigger('mouseenter')
    expect(w.get('[data-date="2024-02-27"]').attributes('data-preview')).toBe('true')
    await w.get('[data-date="2024-02-26"]').trigger('click')
    expect(w.emitted('change')).toBeUndefined()
    await w.get('.date-picker-apply').trigger('click')
    expect(w.emitted('change')).toEqual([[{ startDate: '2024-02-26', endDate: '2024-02-29', preset: null }]])
    expect(document.activeElement).toBe(w.get('.p-range-calendar-trigger').element)
  })

  it('maintains one day in the tab order through month, year and week navigation', async () => {
    const w = await open()
    for (const [key, expected, shiftKey] of [
      ['PageDown', '2025-02-28', true], ['ArrowRight', '2025-03-01'], ['Home', '2025-02-23'],
      ['End', '2025-03-01'], ['ArrowDown', '2025-03-08'], ['PageUp', '2025-02-08'],
    ] as const) {
      await w.get('[data-date][tabindex="0"]').trigger('keydown', { key, shiftKey })
      await nextTick()
      expect(w.findAll('[data-date][tabindex="0"]')).toHaveLength(1)
      expect(document.activeElement?.getAttribute('data-date')).toBe(expected)
    }
    await w.get('[data-date][tabindex="0"]').trigger('keydown', { key: 'Escape' })
    expect(w.find('[role=dialog]').exists()).toBe(false)
    expect(w.emitted('change')).toBeUndefined()
    expect(document.activeElement).toBe(w.get('.p-range-calendar-trigger').element)
  })

  it('allows the local tomorrow across new year but not the day after', async () => {
    const w = await open('2026-12-31')
    await w.get('[data-date="2026-12-31"]').trigger('click')
    await w.get('[data-date="2027-01-01"]').trigger('click')
    expect(w.get('[data-date="2027-01-02"]').attributes('disabled')).toBeDefined()
    const end = w.findAll('input')[1]
    await end.setValue('2027-01-02')
    expect(w.get('.date-picker-apply').attributes('disabled')).toBeDefined()
    expect(w.get('[role=alert]').text()).toBeTruthy()
    await end.setValue('2027-01-01')
    await w.get('.date-picker-apply').trigger('click')
    expect(w.emitted('change')?.[0][0]).toMatchObject({ startDate: '2026-12-31', endDate: '2027-01-01' })
  })
})
