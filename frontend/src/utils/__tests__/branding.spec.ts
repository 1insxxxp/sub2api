import { beforeEach, describe, expect, it } from 'vitest'
import { readFileSync } from 'node:fs'
import { updateFavicon } from '@/utils/branding'

describe('updateFavicon', () => {
  beforeEach(() => {
    document.head.innerHTML = '<link rel="icon" href="/logo.svg">'
  })

  it('replaces the default favicon with the configured logo', () => {
    updateFavicon('https://example.com/custom-logo.png')

    const link = document.querySelector<HTMLLinkElement>('link[rel="icon"]')
    expect(link?.href).toBe('https://example.com/custom-logo.png')
  })

  it('ignores unsafe logo URLs', () => {
    updateFavicon('javascript:alert(1)')

    const link = document.querySelector<HTMLLinkElement>('link[rel="icon"]')
    expect(link?.getAttribute('href')).toBe('/logo.svg')
  })

  it('uses the latest Passion mark favicon for built-in site logos', () => {
    updateFavicon('/logo-passion-api-light.svg')

    const link = document.querySelector<HTMLLinkElement>('link[rel="icon"]')
    expect(link?.getAttribute('href')).toBe('/favicon.svg')
    expect(link?.type).toBe('image/svg+xml')
  })

  it('keeps the tab icon and install manifest aligned with the latest Passion mark', () => {
    const svg = new DOMParser().parseFromString(readFileSync('public/favicon.svg', 'utf8'), 'image/svg+xml')
    expect(svg.querySelector('linearGradient#passion-api-mark')).not.toBeNull()
    expect(svg.querySelector('circle[fill="#06B6D4"]')).not.toBeNull()
    const manifest = JSON.parse(readFileSync('public/manifest.json', 'utf8'))
    expect(manifest.icons).toEqual(expect.arrayContaining([
      expect.objectContaining({ src: '/favicon.svg', type: 'image/svg+xml' }),
      expect.objectContaining({ src: '/logo-passion-api-mark.png', sizes: '512x512' })
    ]))
  })

  it('preserves uploaded revisions and returns to the Passion mark when the built-in logo is restored', () => {
    const link = document.querySelector<HTMLLinkElement>('link[rel="icon"]')!
    const upload = '/api/v1/settings/public?asset=logo&v=upload'
    updateFavicon('/logo.svg')
    updateFavicon(upload)
    expect(link.getAttribute('href')).toBe(upload)
    expect(link.hasAttribute('type')).toBe(false)
    updateFavicon('/api/v1/settings/public?asset=logo&variant=default&v=d9f2cf852fb1292588b77d4cfffa7bf288f17c82f85e1ff1ce485935cdd6229c')
    expect(link.getAttribute('href')).toBe('/favicon.svg')
  })
})
