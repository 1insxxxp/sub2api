import { readFileSync } from 'node:fs'
import { dirname, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'

import { describe, expect, it } from 'vitest'

const currentDir = dirname(fileURLToPath(import.meta.url))
const stylesDir = resolve(currentDir, '../../../styles')
const tokens = readFileSync(resolve(stylesDir, 'workspace-tokens.css'), 'utf8')
const admin = readFileSync(resolve(stylesDir, 'admin-workspace.css'), 'utf8')
const appStyles = readFileSync(resolve(currentDir, '../../../style.css'), 'utf8')

const materialTokens = ['canvas', 'canvas-wash', 'surface', 'control', 'rule', 'divider', 'ink', 'muted', 'hover', 'shadow']
const lightTokenBlock = tokens.match(/\.user-workspace,\s*\.admin-console-theme\s*\{([\s\S]*?)\}/)?.[1] ?? ''
const darkTokenBlock = tokens.match(/\.dark\s+\.user-workspace,\s*\.dark\.admin-console-theme\s*\{([\s\S]*?)\}/)?.[1] ?? ''

describe('admin workspace material baseline', () => {
  it('defines the shared material tokens for light and dark admin surfaces', () => {
    expect(tokens).toMatch(/\.admin-console-theme\s*\{/)
    expect(tokens).toMatch(/\.dark\s+\.user-workspace,\s*\.dark\.admin-console-theme\s*\{/)

    for (const token of materialTokens) {
      expect(lightTokenBlock).toMatch(new RegExp(`--workspace-${token}:[^;]+;`))
      expect(darkTokenBlock).toMatch(new RegExp(`--workspace-${token}:[^;]+;`))
    }
  })

  it('applies the shared material to admin surfaces and controls', () => {
    expect(admin).toContain("@import './workspace-tokens.css';")
    expect(admin).toContain('.admin-console-theme .admin-shell')
    expect(admin).toMatch(/background: [^;]*var\(--workspace-canvas\)[^;]*!important/)
    expect(admin).toContain('app-shell-ambient-glow')
    expect(admin).not.toMatch(/\[class\*=['"]dark:bg-dark-['"]\]/)
    expect(admin).toContain('.admin-console-theme .app-shell-content')
    expect(admin).toContain('.admin-console-theme :is(.app-shell-content, .modal-overlay)')
    expect(admin).not.toContain("[class*='dark:bg-dark-']")
    expect(admin).toMatch(/\.admin-console-theme[^\n]*\{[\s\S]*?color: var\(--workspace-ink\)/)
    expect(admin).toContain('background: var(--workspace-surface)')
    expect(admin).not.toContain('background: linear-gradient(125deg, var(--workspace-highlight)')
    expect(admin).toContain('border-color: var(--workspace-rule)')
    expect(admin).toContain('background: var(--workspace-control)')
    expect(admin).toContain('background: var(--workspace-hover)')
    expect(admin).toContain('border-color: var(--workspace-divider)')
    expect(admin).toContain('box-shadow: none')
  })

  it('keeps keyboard focus visible and disables admin motion when requested', () => {
    expect(admin).toMatch(/\.btn:focus-visible\s*\{[^}]*outline: 2px solid var\(--workspace-focus\)/)
    expect(admin).toMatch(/:is\(\.input:focus, \.select-trigger-open, \.date-picker-trigger-open\)[^}]*border-color: var\(--p-color-input-focus\)/)
    expect(admin).toMatch(/:is\(\.input:focus, \.select-trigger-open, \.date-picker-trigger-open\)[^}]*box-shadow: var\(--p-control-focus-shadow\)/)
    expect(appStyles).toMatch(/\.admin-tag-input:focus-within\s*\{[^}]*border-color: var\(--p-color-input-focus\);[^}]*box-shadow: none;/)
    const tagInputStyles = appStyles.match(/\.admin-tag-input \{[\s\S]*?(?=\.admin-inline-action)/)?.[0] ?? ''
    expect(tagInputStyles).toContain('border-color: var(--p-color-border-control);')
    expect(tagInputStyles).toContain('border-color: var(--p-color-input-focus);')
    expect(tagInputStyles).not.toMatch(/rgba\((?:191, 219, 254, 0\.78|96, 165, 250, 0\.16)\)/)
    expect(admin).toMatch(/\.admin-record-details summary:focus-visible\s*\{[^}]*outline: 2px solid var\(--workspace-focus\)/)
    expect(admin).toContain('@media (prefers-reduced-motion: reduce)')
    expect(admin).toMatch(/prefers-reduced-motion: reduce\)[\s\S]*?transition: none;/)
    expect(admin).toMatch(/prefers-reduced-motion: reduce\)[\s\S]*?animation: none;/)
    expect(admin).toMatch(/prefers-reduced-motion: reduce\)[\s\S]*?\.select-dropdown-portal[\s\S]*?transition: none;/)
  })
})
