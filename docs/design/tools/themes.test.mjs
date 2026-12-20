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

test('defaults to the white and blue palette and registers four complete palette pairs', () => {
  assert.equal(tokens.defaultPalette, 'blue')
  assert.equal(tokens.themes.light.surface, '#ffffff')
  assert.equal(tokens.themes.light.primary, tokens.themes.light.brand)
  assert.deepEqual(Object.keys(tokens.palettes), ['blue', 'teal', 'coral', 'graphite'])
  for (const palette of Object.values(tokens.palettes)) {
    assert.deepEqual(Object.keys(palette.light).sort(), Object.keys(palette.dark).sort())
    for (const mode of ['light', 'dark']) {
      for (const forbidden of ['success', 'danger', 'warning', 'text', 'surface']) {
        assert.equal(palette[mode][forbidden], undefined)
      }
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
