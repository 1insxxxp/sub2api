import { mount } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'
import { defineComponent } from 'vue'

import type { SubAdminCommissionCalendarDay, SubAdminCommissionMonthlyGroup } from '@/api/admin/subAdminCommission'
import SubAdminCommissionGroupStats from '../SubAdminCommissionGroupStats.vue'

vi.mock('vue-i18n', () => ({
  useI18n: () => ({ t: (key: string) => key }),
}))

vi.mock('vue-chartjs', () => ({
  Line: defineComponent({ name: 'GroupLineStub', template: '<canvas />' }),
}))

const day = (actual: number, commission: number): SubAdminCommissionCalendarDay => ({
  date: '2026-12-01', enabled: true, actual_cost: actual, commission_amount: commission,
})

const group = (group_id: number, group_name: string, actual: number, commission: number): SubAdminCommissionMonthlyGroup => ({
  group_id, group_name, days: [day(actual, commission)],
})

describe('SubAdminCommissionGroupStats', () => {
  it('sorts by earnings with a group ID tie-break and shows earnings share against the full total', () => {
    const wrapper = mount(SubAdminCommissionGroupStats, {
      props: {
        groups: [group(9, 'Nine', 80, 2), group(4, 'Four', 10, 7), group(1, 'One', 20, 7)],
        totalCommission: 20,
      },
    })

    const rows = wrapper.findAll('[data-test^="commission-group-"]')
      .filter(row => /^commission-group-\d+$/.test(row.attributes('data-test') ?? ''))
    expect(rows.map(row => row.attributes('data-test'))).toEqual([
      'commission-group-1', 'commission-group-4', 'commission-group-9',
    ])
    expect(wrapper.get('[data-test="commission-group-4-primary"]').text()).toBe('$7.00')
    expect(wrapper.get('[data-test="commission-group-4-primary"]').attributes('title')).toBe('$7.00')
    expect(wrapper.get('[data-test="commission-group-4-secondary"]').text()).toBe('$10.00')
    expect(wrapper.get('[data-test="commission-group-4-share"]').text()).toBe('35.0%')
    expect(wrapper.get('[data-test="commission-group-4-share-bar"]').attributes('aria-valuenow')).toBe('35')
    expect(wrapper.findAll('.group-chart')).toHaveLength(0)
  })

  it('shows consumption as primary in actual mode while retaining earnings-based ordering and share', () => {
    const wrapper = mount(SubAdminCommissionGroupStats, {
      props: {
        groups: [group(1, 'Low earnings', 90, 1), group(2, 'High earnings', 5, 9)],
        totalCommission: 10, metric: 'actual',
      },
    })

    expect(wrapper.findAll('[data-test^="commission-group-"]')
      .filter(row => /^commission-group-\d+$/.test(row.attributes('data-test') ?? ''))
      .map(row => row.attributes('data-test'))).toEqual(['commission-group-2', 'commission-group-1'])
    expect(wrapper.get('[data-test="commission-group-2-primary"]').text()).toBe('$5.00')
    expect(wrapper.get('[data-test="commission-group-2-secondary"]').text()).toBe('$9.00')
    expect(wrapper.get('[data-test="commission-group-2-share"]').text()).toBe('90.0%')
  })

  it('keeps the selected state and emits the selected group ID', async () => {
    const wrapper = mount(SubAdminCommissionGroupStats, {
      props: {
        groups: [group(7, 'Selected group', 12, 3)],
        totalCommission: 3, selectedGroupId: 7,
      },
    })
    const button = wrapper.get('[data-test="commission-group-7"]')
    expect(button.attributes('aria-pressed')).toBe('true')
    await button.trigger('click')
    expect(wrapper.emitted('select-group')).toEqual([[7]])
  })

  it('shows loading, error, and empty states without rendering group rows', () => {
    const common = { groups: [group(1, 'One', 1, 1)], totalCommission: 1 }
    const loading = mount(SubAdminCommissionGroupStats, { props: { ...common, loading: true } })
    expect(loading.get('[role="status"]').text()).toBe('common.loading')
    expect(loading.find('[data-test="commission-group-1"]').exists()).toBe(false)

    const failed = mount(SubAdminCommissionGroupStats, { props: { ...common, error: 'unavailable' } })
    expect(failed.get('[role="status"]').text()).toBe('adminWorkbench.commission.groupsUnavailable')
    expect(failed.find('[data-test="commission-group-1"]').exists()).toBe(false)

    const empty = mount(SubAdminCommissionGroupStats, { props: { ...common, groups: [] } })
    expect(empty.get('[data-test="commission-groups-empty"]').text()).toBe('adminWorkbench.commission.groupsEmpty')
    expect(empty.find('[data-test="commission-group-1"]').exists()).toBe(false)
  })
})
