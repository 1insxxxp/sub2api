import { describe, expect, it } from 'vitest'
import { statusBadgeClass } from '../orderUtils'

describe('payment order status tones', () => {
  it('uses success green for paid orders without marking recharging as complete', () => {
    expect(statusBadgeClass('PAID')).toBe('badge-success')
    expect(statusBadgeClass('RECHARGING')).toBe('badge-info')
    expect(statusBadgeClass('COMPLETED')).toBe('badge-success')
  })
})
