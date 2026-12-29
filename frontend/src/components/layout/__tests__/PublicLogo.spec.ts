import { mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import PublicLogo from '../PublicLogo.vue'

const app = vi.hoisted(() => ({ effectiveSiteLogo: '' }))
vi.mock('@/stores', () => ({ useAppStore: () => app }))

beforeEach(() => { app.effectiveSiteLogo = '' })

describe('Public logo safety', () => {
  it.each([
    '', '/logo.svg', '/logo.png', '/logo-passion-api.png', '/logo-passion-api.svg',
    '/logo-passion-api-mark.png',
    '/api/v1/settings/public?asset=logo&variant=light&v=d9f2cf852fb1292588b77d4cfffa7bf288f17c82f85e1ff1ce485935cdd6229c',
    '/api/v1/settings/public?asset=logo&variant=dark&v=768764d8b0c7a50f49d64fd4ad872c9806f67a268a3d21163c28fbb08386c08c',
  ])('uses the latest Passion mark in every placement of the bundled logo %s', url => {
    app.effectiveSiteLogo = url
    const mark = mount(PublicLogo)
    expect(mark.get('img').attributes('src')).toMatch(/logo-passion-api-(mark|light|dark)\.svg$/)
  })

  it('keeps a subsequently uploaded site logo on the homepage', () => {
    app.effectiveSiteLogo = `/api/v1/settings/public?asset=logo&variant=dark&v=${'b'.repeat(64)}`
    const page = mount(PublicLogo)
    expect(page.attributes('src')).toBe(app.effectiveSiteLogo)
  })

  it.each(['javascript:alert(1)', 'data:text/html,<script>alert(1)</script>', 'vbscript:msgbox(1)'])('rejects %s', url => {
    app.effectiveSiteLogo = url
    const page = mount(PublicLogo)
    expect(page.get('img').attributes('src')).toBe('/logo-passion-api-mark.svg')
    page.unmount()
  })

  it('retains a configured local logo and falls back after image failure', async () => {
    app.effectiveSiteLogo = '/custom-brand.png'
    const page = mount(PublicLogo)
    expect(page.attributes('src')).toBe('/custom-brand.png')
    await page.trigger('error')
    expect(page.attributes('src')).toBe('/logo-passion-api-mark.svg')
    page.unmount()
  })
})
