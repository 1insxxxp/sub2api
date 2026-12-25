import { enableAutoUnmount, mount } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { PDateRangePicker } from '..'
import { addDays, moveMonth, todayIn, validDay } from '../controls/dateRange'

enableAutoUnmount(afterEach)
afterEach(() => vi.useRealTimers())
const props = {
  label: 'Range', applyLabel: 'Apply', cancelLabel: 'Cancel', clearLabel: 'Clear', timezone: 'Asia/Shanghai',
  modelValue: { start: '2024-02-28', end: '2024-02-29' }, min: '2024-02-27', max: '2024-03-03',
}
describe('PDateRangePicker', () => {
  it('resolves today in the given timezone and preserves calendar days across DST', () => {
    vi.useFakeTimers()
    vi.setSystemTime(new Date('2024-03-10T07:30:00Z'))
    expect(todayIn('America/Los_Angeles')).toBe('2024-03-09')
    expect(todayIn('Asia/Shanghai')).toBe('2024-03-10')
    expect(addDays('2024-03-10', 1)).toBe('2024-03-11')
    expect(addDays('2024-11-03', 1)).toBe('2024-11-04')
    expect(moveMonth('2024-01-31', 1)).toBe('2024-02-29')
    expect(validDay('2023-02-29')).toBe(false)
    expect(validDay('2024-02-30')).toBe(false)
  })

  it.each(['disabled', 'readonly'])('does not open a %s picker', async state => {
    const w = mount(PDateRangePicker, { props: { ...props, [state]: true } })
    await w.get('.date-picker-trigger').trigger('click')
    expect(w.find('[role=dialog]').exists()).toBe(false)
  })

  it('respects min and max on adjacent months, and handles a same-day selection', async () => {
    const w = mount(PDateRangePicker, { props })
    await w.get('.date-picker-trigger').trigger('click')
    expect(w.get('[data-date="2024-02-26"]').attributes('disabled')).toBeDefined()
    expect(w.get('[aria-label="Previous month"]').attributes('disabled')).toBeDefined()
    await w.get('[aria-label="Next month"]').trigger('click')
    expect(w.get('[aria-label="Next month"]').attributes('disabled')).toBeDefined()
    expect(w.get('[data-date="2024-03-04"]').attributes('disabled')).toBeDefined()
    const day = w.get('[data-date="2024-03-02"]')
    await day.trigger('click')
    expect(w.get('.date-picker-apply').attributes('disabled')).toBeDefined()
    await day.trigger('click')
    await w.get('.date-picker-apply').trigger('click')
    const value = { start: '2024-03-02', end: '2024-03-02' }
    expect(w.emitted('update:modelValue')).toEqual([[value]])
    expect(w.emitted('apply')).toEqual([[value, null]])
  })

  it('clears only on explicit action and discards stale drafts on external changes', async () => {
    const w = mount(PDateRangePicker, { props })
    await w.get('.date-picker-trigger').trigger('click')
    await w.get('[data-date="2024-02-28"]').trigger('click')
    await w.setProps({ modelValue: null })
    expect(w.find('[role=dialog]').exists()).toBe(false)
    expect(w.emitted('clear')).toBeUndefined()
    await w.setProps({ modelValue: props.modelValue })
    await w.get('.date-picker-trigger').trigger('click')
    await w.get('.p-range-footer button').trigger('click')
    expect(w.emitted('clear')).toHaveLength(1)
    expect(w.emitted('update:modelValue')).toEqual([[null]])
    expect(w.emitted('apply')).toBeUndefined()
  })
})
