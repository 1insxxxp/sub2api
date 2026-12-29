import { readFileSync } from 'node:fs'
import { dirname, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'
import postcss from 'postcss'
import { describe, expect, it } from 'vitest'

const directory = dirname(fileURLToPath(import.meta.url))
const stylesheet = postcss.parse(readFileSync(resolve(directory, '../profile-settings.css'), 'utf8'))

function declarations(selector: string) {
  const values: Record<string, string> = {}
  stylesheet.walkRules(selector, rule => {
    rule.walkDecls(declaration => { values[declaration.prop] = declaration.value })
  })
  return values
}

describe('profile settings reading column', () => {
  it('keeps the title and settings content full width inside the centered flex column', () => {
    expect(declarations('.profile-account-shell > .user-settings-layout')).toMatchObject({
      width: '100%', 'max-width': '1080px', 'margin-inline': 'auto',
    })
  })

  it('does not add a duplicate body title block', () => {
    expect(declarations('.profile-account-shell .p-page-header')).toEqual({})
  })
})
