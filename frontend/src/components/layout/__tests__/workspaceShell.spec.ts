import { readFileSync } from 'node:fs'
import { dirname, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'

import { describe, expect, it } from 'vitest'

const currentDir = dirname(fileURLToPath(import.meta.url))
const shellSource = readFileSync(resolve(currentDir, '../../../styles/workspace-shell.css'), 'utf8')
const layoutSource = readFileSync(resolve(currentDir, '../AppLayout.vue'), 'utf8')
const tokensSource = readFileSync(resolve(currentDir, '../../../../../docs/design/tokens.json'), 'utf8')

describe('workspace shell design system', () => {
  it('keeps the desktop shell geometry in shared tokens', () => {
    const tokens = JSON.parse(tokensSource) as {
      size: { header: number; sidebarExpanded: number; sidebarCollapsed: number }
      layout: { pagePaddingDesktop: number; contentMax: number }
    }

    expect(tokens.size.header).toBe(52)
    expect(tokens.size.sidebarExpanded).toBe(248)
    expect(tokens.size.sidebarCollapsed).toBe(64)
    expect(tokens.layout.pagePaddingDesktop).toBe(24)
    expect(tokens.layout.contentMax).toBe(1600)
  })

  it('uses the Passion Geist font and shared shell variables', () => {
    expect(shellSource).toContain("font-family: 'Passion Geist';")
    expect(shellSource).toContain('font-family: var(--p-font-sans);')
    expect(shellSource).toContain('var(--p-size-sidebar-expanded)')
    expect(shellSource).toContain('var(--p-layout-page-padding-desktop)')
  })

  it('keeps the mobile drawer touch geometry and the layout margin tokenized', () => {
    expect(shellSource).toContain('width: min(288px, calc(100vw - 32px));')
    expect(shellSource).toContain('min-height: var(--p-size-touch-target);')
    expect(layoutSource).toContain('margin-left: var(--p-size-sidebar-expanded, 16rem);')
    expect(layoutSource).toContain('margin-left: var(--p-size-sidebar-collapsed, 64px);')
  })
})
