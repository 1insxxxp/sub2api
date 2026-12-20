import { mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import PublicLogo from '../PublicLogo.vue'

const app = vi.hoisted(() => ({ effectiveSiteLogo: '' }))
vi.mock('@/stores', () => ({ useAppStore: () => app }))

beforeEach(() => { app.effectiveSiteLogo = '' })

describe('Public logo safety', () => {
  it.each(['javascript:alert(1)', 'data:text/html,<script>alert(1)</script>', 'vbscript:msgbox(1)'])('rejects %s', url => {
    app.effectiveSiteLogo = url
    const page = mount(PublicLogo)
    expect(page.attributes('src')).toBe('/logo-passion-api-mark.png')
    page.unmount()
  })

  it('retains a configured local logo and falls back after image failure', async () => {
    app.effectiveSiteLogo = '/custom-brand.png'
    const page = mount(PublicLogo)
    expect(page.attributes('src')).toBe('/custom-brand.png')
    await page.trigger('error')
    expect(page.attributes('src')).toBe('/logo-passion-api-mark.png')
    page.unmount()
  })
})
