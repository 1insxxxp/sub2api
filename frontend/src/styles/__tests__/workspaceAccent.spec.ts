import { readFileSync } from 'node:fs'
import { dirname, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'
import { describe, expect, it } from 'vitest'

const currentDir = dirname(fileURLToPath(import.meta.url))
const source = readFileSync(resolve(currentDir, '../workspace-shell.css'), 'utf8')
const globalSource = readFileSync(resolve(currentDir, '../../style.css'), 'utf8')
const onboardingSource = readFileSync(resolve(currentDir, '../onboarding.css'), 'utf8')
const tailwindSource = readFileSync(resolve(currentDir, '../../../tailwind.config.js'), 'utf8')

describe('workspace theme accents', () => {
  it('keeps legacy accent variables connected to the active Passion palette', () => {
    expect(source).toContain('--brand-rgb: var(--p-color-brand-rgb);')
    expect(source).toContain('--brand-500: var(--p-color-brand);')
    expect(source).toContain('--brand-600: var(--p-color-brand-hover);')
  })

  it('maps legacy utility shades and onboarding actions to theme-aware accent tokens', () => {
    expect(tailwindSource).toContain('500: themeAccentColor(500),')
    expect(tailwindSource).toContain('950: themeAccentColor(950)')
    expect(tailwindSource).toContain('color-mix(in srgb, ${color} ${opacity * 100}%, transparent)')
    expect(globalSource).toContain('--brand-500: #2459c4;')
    expect(globalSource).toContain('--brand-500: #b6f542;')
    expect(globalSource).toContain('--brand-rgb: var(--p-color-brand-rgb);')
    expect(onboardingSource).toContain('background-color: var(--p-color-primary, var(--brand-600)) !important;')
    expect(globalSource).not.toContain('--brand-500: #3b82f6;')
  })

  it('adapts legacy primary text, fills and borders without recoloring semantic status utilities', () => {
    expect(source).toContain("[class^='text-primary-']")
    expect(source).toContain("[class~='bg-primary-500']")
    expect(source).toContain("[class~='border-primary-500']")
    expect(source).toContain('background-color: var(--p-color-active);')
    expect(source).not.toContain("[class*='text-blue-']")
    expect(source).not.toContain("[class*='text-red-']")
  })

  it('keeps input focus rings off while using theme focus on other controls', () => {
    expect(source).toContain('--tw-ring-color: var(--p-color-focus);')
    expect(source).toContain('--tw-ring-color: transparent;')
  })

  it('uses reference-like neutral colors for browser text selection in both themes', () => {
    expect(globalSource).toContain('--brand-selection-bg: #e5e5e5;')
    expect(globalSource).toContain('--brand-selection-text: #171717;')
    expect(globalSource).toContain('--brand-selection-bg: #ededed;')
    expect(globalSource).toContain('--brand-selection-text: #111111;')
    expect(globalSource).not.toContain('--brand-selection-bg: rgb(var(--p-color-brand-rgb)')
  })
})
