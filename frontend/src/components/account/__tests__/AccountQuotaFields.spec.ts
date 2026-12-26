import { mount } from '@vue/test-utils'
import { h } from 'vue'
import { describe, expect, it, vi } from 'vitest'
import QuotaLimitCard from '../QuotaLimitCard.vue'
import QuotaDimensionRow from '../QuotaDimensionRow.vue'
import QuotaNotifyToggle from '../QuotaNotifyToggle.vue'

vi.mock('vue-i18n', async importOriginal => ({
  ...await importOriginal<typeof import('vue-i18n')>(),
  useI18n: () => ({ t: (key: string) => key }),
}))

const limitProps = {
  totalLimit: 300, dailyLimit: 10, weeklyLimit: 60, dailyResetMode: 'fixed' as const,
  dailyResetHour: 0, weeklyResetMode: 'fixed' as const, weeklyResetDay: 1, weeklyResetHour: 0,
  resetTimezone: 'UTC', quotaNotifyGlobalEnabled: true,
  quotaNotifyDailyEnabled: true, quotaNotifyDailyThreshold: 20, quotaNotifyDailyThresholdType: 'percentage' as const,
}
const dimensionProps = {
  dim: 'weekly' as const, label: 'Weekly limit', limit: 60, quotaNotifyGlobalEnabled: true,
  notifyEnabled: true, notifyThreshold: 5, notifyThresholdType: 'fixed' as const,
  resetMode: 'rolling' as const, resetHour: null, resetDay: null, resetTimezone: null,
  hintRolling: 'Rolling reset', hintFixed: 'Fixed reset', hourOptions: [0, 12, 23],
  dayOptions: [{ value: 1, key: 'monday' }, { value: 0, key: 'sunday' }], timezoneOptions: ['UTC', 'Asia/Shanghai'],
}

describe('QuotaNotifyToggle', () => {
  const props = { enabled: true, threshold: 5, thresholdType: 'fixed' as const, label: 'Daily alert' }

  it('uses a contextual switch and uniquely labelled threshold and unit controls', () => {
    const wrapper = mount({ render: () => h('div', [h(QuotaNotifyToggle, props), h(QuotaNotifyToggle, props)]) })
    expect(wrapper.findAll('[role="switch"]').map(item => item.text())).toEqual(['Daily alert', 'Daily alert'])
    expect(wrapper.find('select').exists()).toBe(false)
    const ids = wrapper.findAll('input, [role="combobox"]').map(input => {
      const id = input.attributes('id')
      expect(wrapper.find(`label[for="${id}"]`).exists()).toBe(true)
      return id
    })
    expect(new Set(ids).size).toBe(4)
    wrapper.unmount()
  })

  it('toggles without deleting the stored threshold or unit', async () => {
    const wrapper = mount(QuotaNotifyToggle, { props })
    await wrapper.get('[role="switch"]').trigger('click')
    expect(wrapper.emitted('update:enabled')).toEqual([[false]])
    await wrapper.setProps({ enabled: false })
    expect(wrapper.find('input').exists()).toBe(false)
    expect(wrapper.emitted('update:threshold')).toBeUndefined()
    expect(wrapper.emitted('update:thresholdType')).toBeUndefined()
    wrapper.unmount()
  })

  it('keeps decimals and maps zero and empty thresholds to null', async () => {
    const wrapper = mount(QuotaNotifyToggle, { props })
    await wrapper.get('input').setValue('12.75')
    expect(wrapper.emitted('update:threshold')).toEqual([[12.75]])
    await wrapper.setProps({ threshold: 12.75 })
    await wrapper.get('input').setValue('0')
    expect(wrapper.emitted('update:threshold')?.at(-1)).toEqual([null])
    await wrapper.setProps({ threshold: 12.75 })
    await wrapper.get('input').setValue('')
    expect(wrapper.emitted('update:threshold')?.at(-1)).toEqual([null])
    wrapper.unmount()
  })

  it('retains fixed-unit fallback and percentage constraints', async () => {
    const wrapper = mount(QuotaNotifyToggle, { props: { ...props, thresholdType: null } })
    const selector = wrapper.getComponent({ name: 'PSelect' })
    expect(selector.props('modelValue')).toBe('fixed')
    selector.vm.$emit('update:modelValue', 'percentage')
    expect(wrapper.emitted('update:thresholdType')).toEqual([['percentage']])
    await wrapper.setProps({ thresholdType: 'percentage' })
    expect(wrapper.getComponent({ name: 'PNumberInput' }).props('max')).toBe(100)
    expect(wrapper.getComponent({ name: 'PNumberInput' }).props('step')).toBe(1)
    await wrapper.get('input').setValue('101')
    expect(wrapper.emitted('update:threshold')).toBeUndefined()
    expect((wrapper.get('input').element as HTMLInputElement).checkValidity()).toBe(false)
    wrapper.unmount()
  })
})

describe('QuotaDimensionRow', () => {
  it('preserves quota decimals, zero and empty values', async () => {
    const wrapper = mount(QuotaDimensionRow, { props: dimensionProps })
    const input = wrapper.get('[data-testid="quota-limit-weekly"]')
    await input.setValue('12.75')
    await wrapper.setProps({ limit: 12.75 })
    await input.setValue('0')
    await wrapper.setProps({ limit: 0 })
    await input.setValue('')
    expect(wrapper.emitted('update:limit')).toEqual([[12.75], [0], [null]])
    wrapper.unmount()
  })

  it('initializes missing fixed reset values without changing existing drafts', async () => {
    const wrapper = mount(QuotaDimensionRow, { props: dimensionProps })
    wrapper.findAllComponents({ name: 'PSelect' }).find(selector => selector.props('label') === 'admin.accounts.quotaResetMode')!.vm.$emit('update:modelValue', 'fixed')
    expect(wrapper.emitted('update:resetMode')).toEqual([['fixed']])
    expect(wrapper.emitted('update:resetHour')).toEqual([[0]])
    expect(wrapper.emitted('update:resetDay')).toEqual([[1]])
    expect(wrapper.emitted('update:resetTimezone')).toEqual([['UTC']])
    await wrapper.setProps({ resetMode: 'fixed', resetHour: 23, resetDay: 0, resetTimezone: 'Asia/Shanghai' })
    const selectors = wrapper.findAllComponents({ name: 'PSelect' })
    const resetMode = selectors.find(selector => selector.props('label') === 'admin.accounts.quotaResetMode')!
    resetMode.vm.$emit('update:modelValue', 'rolling')
    expect(wrapper.emitted('update:resetHour')).toHaveLength(1)
    expect(wrapper.emitted('update:resetDay')).toHaveLength(1)
    expect(wrapper.emitted('update:resetTimezone')).toHaveLength(1)
    wrapper.unmount()
  })

  it('preserves numeric day and hour option values and labels every selector', () => {
    const wrapper = mount(QuotaDimensionRow, { props: { ...dimensionProps, resetMode: 'fixed' } })
    const selectors = wrapper.findAllComponents({ name: 'PSelect' })
    expect(selectors.find(selector => selector.props('label') === 'admin.accounts.quotaWeeklyResetDay')?.props('options').map((option: { value: unknown }) => option.value)).toEqual([1, 0])
    expect(selectors.find(selector => selector.props('label') === 'admin.accounts.quotaResetHour')?.props('options').map((option: { value: unknown }) => option.value)).toEqual([0, 12, 23])
    for (const input of wrapper.findAll('input, [role="combobox"]')) {
      expect(wrapper.find(`label[for="${input.attributes('id')}"]`).exists()).toBe(true)
    }
    expect(wrapper.text()).toContain('Fixed reset')
    wrapper.unmount()
  })

  it('does not show notifications when globally disabled or unlimited', async () => {
    const wrapper = mount(QuotaDimensionRow, { props: { ...dimensionProps, quotaNotifyGlobalEnabled: false } })
    expect(wrapper.findComponent(QuotaNotifyToggle).exists()).toBe(false)
    await wrapper.setProps({ quotaNotifyGlobalEnabled: true, limit: 0 })
    expect(wrapper.findComponent(QuotaNotifyToggle).exists()).toBe(false)
    expect(wrapper.emitted('update:notifyThreshold')).toBeUndefined()
    wrapper.unmount()
  })

  it('does not offer a reset mode for lifetime quota', () => {
    const wrapper = mount(QuotaDimensionRow, { props: { ...dimensionProps, dim: 'total', quotaNotifyGlobalEnabled: false } })
    expect(wrapper.findComponent({ name: 'PSelect' }).exists()).toBe(false)
    expect(wrapper.text()).toContain('Rolling reset')
    wrapper.unmount()
  })

  it('links reset guidance to the quota field without truncating stored precision', async () => {
    const wrapper = mount(QuotaDimensionRow, { props: dimensionProps })
    const input = wrapper.get('[data-testid="quota-limit-weekly"]')
    expect(wrapper.get(`#${input.attributes('aria-describedby')}`).text()).toBe('Rolling reset')
    await input.setValue('12.3456')
    expect(wrapper.emitted('update:limit')).toEqual([[12.3456]])
    wrapper.unmount()
  })
})

describe('QuotaLimitCard', () => {
  it('keeps values when collapsed and restores the same dimensions', async () => {
    const wrapper = mount(QuotaLimitCard, { props: limitProps })
    await wrapper.get('[data-testid="quota-collapse"]').trigger('click')
    expect(wrapper.findComponent(QuotaDimensionRow).exists()).toBe(false)
    expect(wrapper.get('[data-testid="quota-collapse"]').attributes('aria-expanded')).toBe('false')
    expect(Object.keys(wrapper.emitted()).filter(event => event.startsWith('update:'))).toEqual([])
    await wrapper.get('[data-testid="quota-collapse"]').trigger('click')
    expect(wrapper.findAllComponents(QuotaDimensionRow)).toHaveLength(3)
    wrapper.unmount()
  })

  it('clears quota and reset fields when disabled but retains notification drafts', async () => {
    const wrapper = mount(QuotaLimitCard, { props: limitProps })
    await wrapper.get('[data-testid="quota-enable"]').trigger('click')
    for (const field of ['totalLimit', 'dailyLimit', 'weeklyLimit', 'dailyResetMode', 'dailyResetHour', 'weeklyResetMode', 'weeklyResetDay', 'weeklyResetHour', 'resetTimezone']) {
      expect(wrapper.emitted(`update:${field}`)).toEqual([[null]])
    }
    expect(wrapper.emitted('update:quotaNotifyDailyThreshold')).toBeUndefined()
    expect(wrapper.findComponent(QuotaDimensionRow).exists()).toBe(false)
    wrapper.unmount()
  })

  it('syncs external limits and gives repeated sections different content ids', async () => {
    const wrapper = mount({ render: () => h('div', [h(QuotaLimitCard, limitProps), h(QuotaLimitCard, limitProps)]) })
    const ids = wrapper.findAll('[data-testid="quota-collapse"]').map(button => button.attributes('aria-controls'))
    expect(new Set(ids).size).toBe(2)
    wrapper.unmount()
    const single = mount(QuotaLimitCard, { props: { ...limitProps, totalLimit: null, weeklyLimit: null, dailyLimit: null } })
    expect(single.findComponent(QuotaDimensionRow).exists()).toBe(false)
    await single.setProps({ dailyLimit: 12 })
    expect(single.findAllComponents(QuotaDimensionRow)).toHaveLength(3)
    single.unmount()
  })
})
