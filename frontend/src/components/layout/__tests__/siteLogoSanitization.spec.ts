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

  it('KeyUsageView uses the same sanitized public logo as the homepage', () => {
    expect(keyUsageViewSource).toContain('<PublicLogo')
    expect(publicLogoSource).toContain('sanitizeUrl(app.effectiveSiteLogo')
  })

  it('shared logo sanitization allows relative paths and data URLs', () => {
    expect(publicLogoSource).toContain('allowRelative: true')
    expect(publicLogoSource).toContain('allowDataUrl: true')
  })
})
