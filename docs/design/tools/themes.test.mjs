import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import test from 'node:test'
import { styles } from './styles.mjs'

const tokens = JSON.parse(readFileSync(new URL('../tokens.json', import.meta.url), 'utf8'))

test('ships the same color data entirely inside the frontend build context', () => {
  const library = new URL('../../../frontend/src/components/passion/', import.meta.url)
  const colors = JSON.parse(readFileSync(new URL('theme-colors.json', library), 'utf8'))
  assert.deepEqual(colors, { themes: tokens.themes, palettes: tokens.palettes })
  assert.doesNotMatch(readFileSync(new URL('theme.ts', library), 'utf8'), /docs\/design/)
})

test('keeps neutral commands while registering blue and neon-green default accents', () => {
  assert.equal(tokens.defaultPalette, 'blue')
  assert.equal(tokens.themes.light.canvas, '#fafbfd')
  assert.equal(tokens.themes.light.surface, '#ffffff')
  assert.equal(tokens.themes.light.surfaceRaised, '#ffffff')
  assert.equal(tokens.themes.light.surfaceMuted, '#f5f8fc')
  assert.equal(tokens.themes.light.text, '#182234')
  assert.equal(tokens.themes.light.textSecondary, '#526279')
  assert.equal(tokens.themes.light.borderSubtle, '#e4eaf2')
  assert.equal(tokens.themes.light.hover, '#f1f5fb')
  assert.equal(tokens.themes.light.active, '#eaf0f8')
  assert.equal(tokens.themes.light.borderControl, '#88888e')
  assert.equal(tokens.themes.light.primary, '#171717')
  assert.equal(tokens.themes.dark.primary, '#ededed')
  assert.equal(tokens.themes.light.brand, '#2459c4')
  assert.equal(tokens.themes.dark.brand, '#b6f542')
  assert.equal(tokens.themes.light.brandRgb, '36 89 196')
  assert.equal(tokens.themes.dark.brandRgb, '182 245 66')
  assert.equal(tokens.themes.light.brandSoft, '#edf4ff')
  assert.equal(tokens.themes.dark.brandSoft, '#253113')
  assert.equal(tokens.themes.light.chart1, '#2459c4')
  assert.equal(tokens.themes.dark.chart1, '#b6f542')
  assert.deepEqual(Object.keys(tokens.palettes), ['blue', 'teal', 'coral', 'graphite'])
  for (const [name, palette] of Object.entries(tokens.palettes)) {
    assert.deepEqual(Object.keys(palette.light).sort(), Object.keys(palette.dark).sort())
    for (const mode of ['light', 'dark']) {
      for (const forbidden of ['primary', 'primaryHover', 'onPrimary', 'success', 'danger', 'warning', 'text', 'canvas', 'surface', 'surfaceMuted', 'surfaceRaised', 'borderSubtle', 'hover', 'active']) {
        assert.equal(palette[mode][forbidden], undefined)
      }
      if (name !== 'blue') assert.match(palette[mode].brandRgb, /^\d{1,3} \d{1,3} \d{1,3}$/)
    }
  }
})

test('keeps light model status signals independent of the accent palette', () => {
  const { statusSuccessSignal, statusWarningSignal, statusDangerSignal, statusUnratedSignal } = tokens.themes.light
  assert.deepEqual(
    [statusSuccessSignal, statusWarningSignal, statusDangerSignal, statusUnratedSignal],
    ['#3ab981', '#f9bf23', '#ef4444', '#cbd5e1']
  )
})

test('keeps neutral input focus consistent across accent palettes', () => {
  assert.equal(tokens.themes.light.inputFocus, '#52525b')
  assert.equal(tokens.themes.dark.inputFocus, '#d4d4d8')
  for (const mode of ['light', 'dark']) {
    assert.equal(tokens.themes[mode].inputFocusRing, 'transparent')
    for (const palette of Object.values(tokens.palettes)) assert.equal(palette[mode].inputFocus, undefined)
  }
  const css = styles(tokens)
  assert.match(css, /--p-color-input-focus: #52525b;/)
  assert.match(css, /--p-color-input-focus: #d4d4d8;/)
  assert.match(css, /--p-public-entry-input-shadow-focus: 0 0 0 1px rgb\(0 0 0 \/ 48%\)/)
})

test('generates explicit light and dark palette selectors inside Passion UI only', () => {
  const css = styles(tokens)
  assert.ok(css.includes('.passion-ui {\n  color-scheme: light;'))
  assert.ok(css.includes('.passion-ui[data-theme="dark"] {\n  color-scheme: dark;'))
  for (const palette of ['teal', 'coral', 'graphite']) {
    assert.ok(css.includes(`.passion-ui[data-palette="${palette}"]`), palette)
    assert.ok(css.includes(`.passion-ui[data-palette="${palette}"][data-theme="dark"]`), palette)
  }
  assert.ok(!css.includes(':root'))
  assert.ok(!css.includes('body {'))
})
