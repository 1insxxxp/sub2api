import { mount } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'
import DefaultUserAvatar from '../DefaultUserAvatar.vue'
import PublicLogo from '@/components/layout/PublicLogo.vue'

vi.mock('@/stores', () => ({ useAppStore: () => ({ effectiveSiteLogo: '/custom.svg' }) }))

describe('DefaultUserAvatar', () => {
  it('uses the same theme-specific logo as the sidebar brand', () => {
    const wrapper = mount(DefaultUserAvatar, { props: { size: 'md' } })

    expect(wrapper.get('[data-testid="default-user-avatar"]').classes()).toContain('default-user-avatar--md')
    expect(wrapper.getComponent(PublicLogo).exists()).toBe(true)
    expect(wrapper.get('img').attributes('src')).toBe('/custom.svg')
  })

  it('keeps the requested size class for each supported avatar size', () => {
    for (const size of ['xs', 'sm', 'md', 'lg', 'xl', '2xl'] as const) {
      const wrapper = mount(DefaultUserAvatar, { props: { size } })
      expect(wrapper.get('[data-testid="default-user-avatar"]').classes()).toContain(`default-user-avatar--${size}`)
      wrapper.unmount()
    }
  })
})
