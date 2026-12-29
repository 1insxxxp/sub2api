import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'
import PublicLogo from '../PublicLogo.vue'

describe('Public logo', () => {
  it('always renders the fixed monochrome gateway mark', () => {
    const page = mount(PublicLogo)

    expect(page.get('svg.gateway-mark').attributes('viewBox')).toBe('0 0 192 168')
    expect(page.get('path').attributes('d')).toMatch(/^M54 0H140/)
    expect(page.find('img').exists()).toBe(false)
  })
})
