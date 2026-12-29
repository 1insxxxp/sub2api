import { readFileSync } from 'node:fs'
import { dirname, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'

import { describe, expect, it } from 'vitest'

const dir = dirname(fileURLToPath(import.meta.url))
const sidebarSource = readFileSync(resolve(dir, '../AppSidebar.vue'), 'utf8')
const homeViewSource = readFileSync(resolve(dir, '../../../views/HomeView.vue'), 'utf8')
const publicLogoSource = readFileSync(resolve(dir, '../PublicLogo.vue'), 'utf8')
const keyUsageViewSource = readFileSync(resolve(dir, '../../../views/KeyUsageView.vue'), 'utf8')

describe('fixed public logo', () => {
  it('AppSidebar and HomeView use the fixed PublicLogo component', () => {
    expect(sidebarSource).toContain('<PublicLogo')
    expect(homeViewSource).toContain('<PublicLogo')
    expect(publicLogoSource).toContain('gatewayPath')
    expect(publicLogoSource).not.toContain('effectiveSiteLogo')
  })

  it('KeyUsageView uses the same fixed public logo as the homepage', () => {
    expect(keyUsageViewSource).toContain('<PublicLogo')
    expect(publicLogoSource).not.toContain('sanitizeUrl')
  })

  it('does not expose configured logo fields as public logo sources', () => {
    expect(publicLogoSource).not.toContain('siteLogo')
  })
})
