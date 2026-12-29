import { flushPromises, mount } from '@vue/test-utils'
import { createPinia } from 'pinia'
import { beforeEach, describe, expect, it, vi } from 'vitest'

import AdminPaymentPlansView from '../AdminPaymentPlansView.vue'

const { getPlans, getConfig, getGroups, updatePlan } = vi.hoisted(() => ({
  getPlans: vi.fn(),
  getConfig: vi.fn(),
  getGroups: vi.fn(),
  updatePlan: vi.fn(),
}))

vi.mock('@/api/admin/payment', () => ({
  adminPaymentAPI: {
    getPlans,
    getConfig,
    updatePlan,
  },
}))

vi.mock('@/api/admin', () => ({
  default: {
    groups: {
      getAll: getGroups,
    },
  },
}))

vi.mock('vue-i18n', async (importOriginal) => {
  const actual = await importOriginal<typeof import('vue-i18n')>()
  return {
    ...actual,
    useI18n: () => ({
      t: (key: string) => key,
    }),
  }
})

const DataTableStub = {
  name: 'PDataTable',
  props: ['rows', 'columns'],
  template: `
    <div>
      <div v-for="row in rows" :key="row.id" :data-plan-id="row.id">
        <slot name="cell-price" :value="row.price" :row="row" />
        <slot name="cell-for_sale" :value="row.for_sale" :row="row" />
        <slot name="row-actions" :row="row" />
      </div>
    </div>
  `,
}

function mountView() {
  return mount(AdminPaymentPlansView, {
    global: {
      plugins: [createPinia()],
      stubs: {
        AppLayout: { template: '<div><slot /></div>' },
        PDataTable: DataTableStub,
        ConfirmDialog: true,
        GroupBadge: true,
        PlanEditDialog: true,
      },
    },
  })
}

describe('AdminPaymentPlansView', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    updatePlan.mockResolvedValue({})
    getGroups.mockResolvedValue([])
    getConfig.mockResolvedValue({ data: {} })
    getPlans.mockResolvedValue({
      data: [
        {
          id: 1,
          name: 'CNY plan',
          group_id: 1,
          price: 499,
          original_price: 599,
          currency: 'CNY',
          validity_days: 30,
          validity_unit: 'day',
          sort_order: 0,
          for_sale: true,
          features: [],
        },
        {
          id: 2,
          name: 'Legacy plan',
          group_id: 1,
          price: 10,
          original_price: 0,
          currency: '',
          validity_days: 30,
          validity_unit: 'day',
          sort_order: 0,
          for_sale: true,
          features: [],
        },
      ],
    })
  })

  it('uses the configured currency symbol and keeps legacy prices in USD', async () => {
    const wrapper = mountView()

    await flushPromises()

    expect(wrapper.text()).toContain('¥499.00CNY')
    expect(wrapper.text()).toContain('¥599.00')
    expect(wrapper.text()).toContain('$10.00')
  })

  it('defines mobile field roles and right-aligned prices on the shared table', async () => {
    const wrapper = mountView()
    await flushPromises()
    expect(wrapper.getComponent({ name: 'PDataTable' }).props('columns')).toEqual(expect.arrayContaining([
      expect.objectContaining({ key: 'name', mobileRole: 'identity' }),
      expect.objectContaining({ key: 'price', mobileRole: 'summary', align: 'end' }),
      expect.objectContaining({ key: 'sort_order', mobileRole: 'detail' }),
      expect.objectContaining({ key: 'actions', mobileRole: 'actions' }),
    ]))
    expect(wrapper.get('[data-plan-id="1"] [aria-label="common.edit"]').attributes('title')).toBe('common.edit')
    expect(wrapper.get('[data-plan-id="1"] [aria-label="common.delete"]').attributes('title')).toBe('common.delete')
  })

  it('locks only the pending sale switch and updates it after the server succeeds', async () => {
    let finish!: () => void
    updatePlan.mockImplementation(() => new Promise<void>(resolve => { finish = resolve }))
    const wrapper = mountView()
    await flushPromises()
    const saleSwitch = wrapper.get('[data-plan-id="1"] [role="switch"]')
    expect(saleSwitch.attributes('aria-checked')).toBe('true')
    await saleSwitch.trigger('click')
    expect(updatePlan).toHaveBeenCalledWith(1, { for_sale: false })
    expect(saleSwitch.attributes('disabled')).toBeDefined()
    expect(saleSwitch.attributes('aria-checked')).toBe('true')
    expect(wrapper.get('[data-plan-id="2"] [role="switch"]').attributes('disabled')).toBeUndefined()
    finish()
    await flushPromises()
    expect(saleSwitch.attributes('aria-checked')).toBe('false')
    expect(saleSwitch.attributes('disabled')).toBeUndefined()
  })
})
