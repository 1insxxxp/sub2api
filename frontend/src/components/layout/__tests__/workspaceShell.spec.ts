import { readFileSync } from 'node:fs'
import { dirname, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'

import { describe, expect, it } from 'vitest'

const currentDir = dirname(fileURLToPath(import.meta.url))
const shellSource = readFileSync(resolve(currentDir, '../../../styles/workspace-shell.css'), 'utf8')
const adminSource = readFileSync(resolve(currentDir, '../../../styles/admin-workspace.css'), 'utf8')
const dataTableSource = readFileSync(resolve(currentDir, '../../common/DataTable.vue'), 'utf8')
const layoutSource = readFileSync(resolve(currentDir, '../AppLayout.vue'), 'utf8')
const headerSource = readFileSync(resolve(currentDir, '../AppHeader.vue'), 'utf8')
const defaultAvatarSource = readFileSync(resolve(currentDir, '../../common/DefaultUserAvatar.vue'), 'utf8')
const pageHeaderSource = readFileSync(resolve(currentDir, '../../passion/layout/PPageHeader.vue'), 'utf8')
const tokensSource = readFileSync(resolve(currentDir, '../../../../../docs/design/tokens.json'), 'utf8')

describe('workspace shell design system', () => {
  it('keeps the desktop shell geometry in shared tokens', () => {
    const tokens = JSON.parse(tokensSource) as {
      size: { header: number; sidebarExpanded: number; sidebarCollapsed: number; scrollbar: number; scrollbarCompact: number }
      layout: { pagePaddingDesktop: number; contentMax: number }
    }

    expect(tokens.size.header).toBe(52)
    expect(tokens.size.sidebarExpanded).toBe(248)
    expect(tokens.size.sidebarCollapsed).toBe(64)
    expect(tokens.size.scrollbar).toBe(8)
    expect(tokens.size.scrollbarCompact).toBe(6)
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
    expect(shellSource).toContain('app-header-shell :is(.app-header-mobile-action, .app-header-doc-link)')
    expect(layoutSource).toContain('margin-left: var(--p-size-sidebar-expanded, 16rem);')
    expect(layoutSource).toContain('margin-left: var(--p-size-sidebar-collapsed, 64px);')
  })

  it('keeps page-title visibility rules without a workspace brand label in the top bar', () => {
    expect(pageHeaderSource).toContain('data-page-heading')
    expect(headerSource).not.toContain('app-header-workspace-context')
    expect(shellSource).toMatch(/\.app-shell-main:has\(\.app-shell-content\s+\[data-page-heading\]\)\s+\.app-header-page-title/)
    expect(shellSource).not.toContain('app-header-workspace-context')
  })

  it('keeps touch-sized header actions through phone and tablet widths', () => {
    expect(shellSource).toMatch(/@media \(max-width: 1023px\)[\s\S]*?app-header-shell :is\(\.app-header-mobile-action, \.app-header-doc-link\)[\s\S]*?min-height: var\(--p-size-touch-target\)/)
    expect(shellSource).not.toContain('.app-header-balance-pill')
    expect(shellSource).toMatch(/\.app-shell-main:not\(:has\(\.app-shell-content \[data-page-heading\]\)\) \.app-header-page-title[\s\S]*?display: flex/)
  })

  it('keeps the default avatar logo neutral like the sidebar brand mark', () => {
    expect(defaultAvatarSource).toMatch(/\.default-user-avatar\s*\{[^}]*background:\s*var\(--p-color-surface/)
    expect(defaultAvatarSource).toMatch(/\.default-user-avatar\s*\{[^}]*color:\s*var\(--p-color-text-secondary/)
    expect(shellSource).toMatch(/\.app-header-shell \.default-user-avatar\s*\{[^}]*background:\s*var\(--p-color-surface\);[^}]*color:\s*var\(--p-color-text-secondary\);/)
    expect(shellSource).not.toMatch(/app-header-shell \.default-user-avatar\s*\{[^}]*--p-color-brand-soft/)
  })

  it('keeps admin workbenches on the shared compact workspace contract', () => {
    expect(adminSource).toContain('.app-shell-content .p-page-header')
    expect(adminSource).toContain('.app-shell-content :is(.admin-list-toolbar, .p-toolbar)')
    expect(adminSource).toContain('min-height: var(--p-size-control-default)')
    expect(adminSource).toContain('height: var(--p-size-table-header)')
    expect(adminSource).toContain('@media (max-width: 1023px)')
  })

  it('keeps the search panel out of the scrolling navigation list', () => {
    const sidebar = readFileSync(resolve(currentDir, '../AppSidebar.vue'), 'utf8')
    expect(sidebar.indexOf('<SidebarSearch')).toBeGreaterThan(sidebar.indexOf('class="sidebar-header"'))
    expect(sidebar.indexOf('<SidebarSearch')).toBeLessThan(sidebar.indexOf('<nav '))
  })

  it('uses a single set of shell dimensions for admin and account routes', () => {
    expect(shellSource).not.toContain(':has(.passion-admin-shell)')
    expect(shellSource).toContain('.passion-workspace-shell .app-shell-content')
    expect(shellSource).toContain('padding-block-end: calc(2 * var(--app-content-padding-y))')
    expect(shellSource).toContain('max-width: var(--p-layout-content-max);')
    expect(shellSource).toContain('workspace-console-theme.passion-ui .passion-workspace-shell .app-shell-content')
    expect(shellSource).toContain('width: var(--p-size-sidebar-expanded);')
    expect(shellSource).toContain('height: var(--p-size-header);')
    expect(shellSource).not.toContain('width: 256px;')
    expect(shellSource).not.toContain('height: 56px;')
    expect(shellSource).toMatch(/\.sidebar-link\s*\{[^}]*min-height: var\(--p-size-control-default\);/)
    expect(shellSource).toContain('width: 16px;')
    expect(shellSource).toContain('padding: 6px 10px;')
  })

  it('uses shared thin scrollbar tokens across admin scroll regions and legacy tables', () => {
    expect(tokensSource).toContain('"scrollbarThumb"')
    expect(tokensSource).toContain('"scrollbarThumbHover"')
    expect(shellSource).toContain('scrollbar-width: thin;')
    expect(shellSource).toContain('var(--admin-shell-scrollbar-thumb) var(--admin-shell-scrollbar-track)')
    expect(shellSource).toContain('var(--admin-shell-scrollbar-thumb-hover)')
    expect(shellSource).toContain('var(--p-size-scrollbar-compact)')
    expect(shellSource).toContain('*:not(.scrollbar-hide)::-webkit-scrollbar-thumb')
    expect(shellSource).toContain('*:not(.scrollbar-hide)::-webkit-scrollbar')
    expect(dataTableSource).toContain('var(--admin-shell-scrollbar-size, 12px) !important')
    expect(dataTableSource).toContain('var(--admin-shell-scrollbar-thumb-hover')
  })

  it('keeps admin navigation typography, neutral hover, and dark mobile shell aligned', () => {
    expect(shellSource).toMatch(/\.sidebar\s*\{[^}]*--workspace-nav-font: 400 14px\/24px var\(--p-font-sans\);/)
    expect(shellSource).toMatch(/\.sidebar-link\s*\{[^}]*color: var\(--workspace-nav-text\);[^}]*font: var\(--workspace-nav-font\);/)
    expect(shellSource).toMatch(/\.sidebar-link:hover\s*\{[^}]*background: var\(--workspace-nav-hover\);[^}]*color: var\(--workspace-nav-selected-text\);/)
    expect(shellSource).toMatch(/\.sidebar-link-active:hover\s*\{[^}]*background: var\(--workspace-nav-selected\);[^}]*color: var\(--workspace-nav-selected-text\);/)
    expect(shellSource).toContain('--workspace-chrome-surface: var(--p-color-canvas);')
    expect(shellSource).toContain('--workspace-chrome-rule: var(--p-color-border-subtle);')
    expect(shellSource).toContain('--workspace-nav-section-text: var(--p-color-text-secondary);')
    expect(shellSource).not.toMatch(/--p-color-(?:text|text-secondary|active|border-control):\s*#/)
    expect(shellSource).toContain('--workspace-nav-selected: var(--p-color-active);')
    expect(shellSource).toContain('--workspace-nav-selected-text: var(--p-color-primary);')
    expect(shellSource).toContain('--workspace-nav-text: var(--p-color-text-secondary);')
    expect(shellSource).toContain('--workspace-nav-selected: #1f1f1f;')
    expect(shellSource).toContain('--workspace-nav-selected-text: #ededed;')
    expect(shellSource).not.toContain('--admin-shell-selected')
    expect(shellSource).toContain('background: var(--p-color-surface);')
    expect(shellSource).toContain('background: var(--p-color-canvas);')
    expect(shellSource).not.toMatch(/--p-color-(?:canvas|surface|surface-raised|surface-muted|text|text-secondary|text-disabled|border-subtle|border-control|hover|active|brand-soft)\s*:\s*var\(--admin-shell-/)
    expect(shellSource).toMatch(/\.sidebar-link > \.sidebar-label\s*\{[^}]*font: 500 14px\/20px var\(--p-font-sans\);/)
    expect(shellSource).toMatch(/@media \(min-width: 1024px\)[\s\S]*?\.app-shell-main \{ margin-left: var\(--p-size-sidebar-expanded\); \}/)
  })

  it('keeps workspace canvases neutral and removes ambient blocks from both themes', () => {
    const workspaceTokensSource = readFileSync(resolve(currentDir, '../../../styles/workspace-tokens.css'), 'utf8')

    expect(layoutSource).not.toContain('app-shell-ambient-glow')
    expect(adminSource).not.toContain('app-shell-ambient-glow')
    expect(adminSource).toContain('background: var(--workspace-canvas) !important;')
    expect(workspaceTokensSource).toContain('--workspace-canvas-wash: transparent;')
    expect(workspaceTokensSource).not.toContain('rgb(239 246 255 / 38%)')
    expect(workspaceTokensSource).toContain('--workspace-canvas: var(--p-color-canvas);')
    expect(workspaceTokensSource).toContain('--workspace-surface: var(--p-color-surface-raised);')
    expect(workspaceTokensSource).toContain('--workspace-control: var(--p-color-surface);')
    expect(workspaceTokensSource).toContain('--workspace-solid: var(--p-color-surface);')
    expect(workspaceTokensSource).toContain('--workspace-highlight: transparent;')
    expect(workspaceTokensSource).not.toContain('#0b0e12')
    expect(workspaceTokensSource).not.toContain('rgb(30 41 59 / 18%)')
  })

  it('keeps Vercel-inspired neutral surfaces and input borders in the shared theme tokens', () => {
    const tokens = JSON.parse(tokensSource) as {
      themes: {
        light: { canvas: string; surface: string; surfaceRaised: string; surfaceMuted: string; borderControl: string }
        dark: { canvas: string; surface: string; surfaceRaised: string; surfaceMuted: string; borderControl: string }
      }
    }

    expect(tokens.themes.light.canvas).toBe('#fafafa')
    expect(tokens.themes.light.surface).toBe('#ffffff')
    expect(tokens.themes.light.surfaceRaised).toBe('#ffffff')
    expect(tokens.themes.light.surfaceMuted).toBe('#f5f5f5')
    expect(tokens.themes.light.borderControl).toBe('#88888e')
    expect(tokens.themes.dark.canvas).toBe('#000000')
    expect(tokens.themes.dark.surface).toBe('#0a0a0a')
    expect(tokens.themes.dark.surfaceRaised).toBe('#111111')
    expect(tokens.themes.dark.surfaceMuted).toBe('#151515')
    expect(tokens.themes.dark.borderControl).toBe('#707075')
    expect(shellSource).toMatch(/html\.workspace-console-theme\.passion-ui\[data-theme='dark'\]\s*\{[\s\S]*?--workspace-nav-text: var\(--p-color-text-secondary\);[\s\S]*?--workspace-nav-selected: #1f1f1f;/)
    expect(shellSource).toContain('--workspace-control: var(--p-color-surface);')
    expect(shellSource).toContain('background: var(--workspace-chrome-surface);')
  })
})
