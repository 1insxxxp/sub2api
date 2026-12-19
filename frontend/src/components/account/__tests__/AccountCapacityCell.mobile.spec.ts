import { describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import type { Account } from '@/types'
import AccountCapacityCell from '../AccountCapacityCell.vue'

vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))

describe('AccountCapacityCell mobile', () => {
  it('shows concurrency as a bounded progress indicator on mobile', () => {
    const account = { type: 'apikey', concurrency: 10, current_concurrency: 3 } as Account
    const wrapper = mount(AccountCapacityCell, { props: { account, mobile: true } })
    expect(wrapper.text()).toContain('3 / 10')
    expect(wrapper.get('[role="progressbar"]').attributes('aria-valuenow')).toBe('3')
    expect(wrapper.get('.mobile-concurrency-fill').attributes('style')).toContain('30%')
  })

  it('keeps the existing desktop capacity badge', () => {
    const account = { type: 'apikey', concurrency: 10, current_concurrency: 0 } as Account
    const wrapper = mount(AccountCapacityCell, { props: { account } })
    expect(wrapper.find('[role="progressbar"]').exists()).toBe(false)
    expect(wrapper.text()).toContain('10')
  })
})
