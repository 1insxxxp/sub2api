import { beforeEach, describe, expect, it } from 'vitest'
import { readFileSync } from 'node:fs'
import { updateFavicon } from '@/utils/branding'

describe('updateFavicon', () => {
  beforeEach(() => {
    document.head.innerHTML = '<link rel="icon" href="/logo.svg">'
  })

  it('keeps the fixed monochrome favicon when settings provide a custom logo', () => {
    updateFavicon('https://example.com/custom-logo.png')

    const link = document.querySelector<HTMLLinkElement>('link[rel="icon"]')
    expect(link?.getAttribute('href')).toBe('/favicon.svg')
    expect(link?.type).toBe('image/svg+xml')
  })

  it('keeps the fixed favicon for unsafe logo URLs too', () => {
    updateFavicon('javascript:alert(1)')

    const link = document.querySelector<HTMLLinkElement>('link[rel="icon"]')
    expect(link?.getAttribute('href')).toBe('/favicon.svg')
  })

  it('uses the latest Passion mark favicon for built-in site logos', () => {
    updateFavicon('/logo-passion-api-light.svg')

    const link = document.querySelector<HTMLLinkElement>('link[rel="icon"]')
    expect(link?.getAttribute('href')).toBe('/favicon.svg')
    expect(link?.type).toBe('image/svg+xml')
  })

  it('keeps the tab icon and install manifest aligned with the monochrome gateway mark', () => {
    const svg = new DOMParser().parseFromString(readFileSync('public/favicon.svg', 'utf8'), 'image/svg+xml')
    expect(svg.querySelector('path')).not.toBeNull()
    expect(readFileSync('public/favicon.svg', 'utf8')).not.toContain('linearGradient')
    const manifest = JSON.parse(readFileSync('public/manifest.json', 'utf8'))
    expect(manifest.icons).toEqual(expect.arrayContaining([
      expect.objectContaining({ src: '/favicon.svg', type: 'image/svg+xml' }),
      expect.objectContaining({ src: '/logo-passion-api-monochrome.png', sizes: '512x512' })
    ]))
  })

  it('does not let uploaded revisions replace the favicon', () => {
    const link = document.querySelector<HTMLLinkElement>('link[rel="icon"]')!
    const upload = '/api/v1/settings/public?asset=logo&v=upload'
    updateFavicon(upload)
    expect(link.getAttribute('href')).toBe('/favicon.svg')
    expect(link.type).toBe('image/svg+xml')
  })
})
