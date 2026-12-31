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
  assert.equal(tokens.themes.light.canvas, '#fafafa')
  assert.equal(tokens.themes.light.surface, '#ffffff')
  assert.equal(tokens.themes.light.surfaceRaised, '#ffffff')
  assert.equal(tokens.themes.light.surfaceMuted, '#f5f5f5')
  assert.equal(tokens.themes.light.text, '#171717')
  assert.equal(tokens.themes.light.textSecondary, '#4c4c4c')
  assert.equal(tokens.themes.light.borderSubtle, '#e9e9e9')
  assert.equal(tokens.themes.light.hover, '#f2f2f2')
  assert.equal(tokens.themes.light.active, '#ebeaeb')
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

test('keeps neutral field and button edges and green success independent of accents', () => {
  const { inputBorder, inputHover, buttonBorder, inputFocus, inputFocusRing } = tokens.themes.light
  assert.deepEqual([inputBorder, inputHover, buttonBorder, inputFocus, inputFocusRing],
    ['#e8e8e8', '#d1d1d1', '#ebebeb', '#959595', 'rgb(0 0 0 / 14%)'])
  assert.equal(tokens.public.entry.light.inputShadowFocus, '0 0 0 3px var(--p-color-input-focus-ring)')
  assert.equal(tokens.public.entry.dark.inputShadowFocus, '0 0 0 3px var(--p-color-input-focus-ring)')
  for (const mode of ['light', 'dark']) {
    const theme = tokens.themes[mode]
    assert.equal(theme.success, mode === 'light' ? '#057449' : '#4ade99')
    assert.match(theme.focus, /^#([\da-f]{2})\1\1$/)
    for (const key of ['focus', 'inputFocus', 'inputFocusRing', 'inputBorder', 'inputHover', 'buttonBorder', 'success', 'successSoft', 'onSuccess']) {
      assert.ok(theme[key])
      for (const palette of Object.values(tokens.palettes)) assert.equal(palette[mode][key], undefined)
    }
  }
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
