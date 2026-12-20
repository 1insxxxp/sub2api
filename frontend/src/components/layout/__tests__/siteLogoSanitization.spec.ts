import { readFileSync } from 'node:fs'
import { dirname, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'

import { describe, expect, it } from 'vitest'

const dir = dirname(fileURLToPath(import.meta.url))
const sidebarSource = readFileSync(resolve(dir, '../AppSidebar.vue'), 'utf8')
const homeViewSource = readFileSync(resolve(dir, '../../../views/HomeView.vue'), 'utf8')
const publicLogoSource = readFileSync(resolve(dir, '../PublicLogo.vue'), 'utf8')
const keyUsageViewSource = readFileSync(resolve(dir, '../../../views/KeyUsageView.vue'), 'utf8')

describe('site_logo sanitization', () => {
  it('AppSidebar and HomeView use PublicLogo which sanitizes the effective site logo', () => {
    expect(sidebarSource).toContain('<PublicLogo')
    expect(homeViewSource).toContain('<PublicLogo')
    expect(publicLogoSource).toContain('sanitizeUrl(app.effectiveSiteLogo')
  })

  it('KeyUsageView applies sanitizeUrl to siteLogo', () => {
    expect(keyUsageViewSource).toContain('sanitizeUrl(appStore.effectiveSiteLogo')
  })

  it('both logo sources pass allowRelative and allowDataUrl options', () => {
    for (const src of [publicLogoSource, keyUsageViewSource]) {
      expect(src).toContain('allowRelative: true')
      expect(src).toContain('allowDataUrl: true')
    }
  })
})
