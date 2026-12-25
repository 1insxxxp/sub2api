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

test('keeps neutral commands while registering four complete accent palette pairs', () => {
  assert.equal(tokens.defaultPalette, 'blue')
  assert.equal(tokens.themes.light.surface, '#ffffff')
  assert.equal(tokens.themes.light.primary, '#171717')
  assert.equal(tokens.themes.dark.primary, '#ededed')
  assert.deepEqual(Object.keys(tokens.palettes), ['blue', 'teal', 'coral', 'graphite'])
  for (const palette of Object.values(tokens.palettes)) {
    assert.deepEqual(Object.keys(palette.light).sort(), Object.keys(palette.dark).sort())
    for (const mode of ['light', 'dark']) {
      for (const forbidden of ['primary', 'primaryHover', 'onPrimary', 'success', 'danger', 'warning', 'text', 'surface']) {
        assert.equal(palette[mode][forbidden], undefined)
      }
    }
  }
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
