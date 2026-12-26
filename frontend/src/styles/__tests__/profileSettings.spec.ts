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
    expect(declarations('.profile-account-shell > :is(.p-page-header, .user-settings-layout)')).toMatchObject({
      width: '100%', 'max-width': '928px', 'margin-inline': 'auto',
    })
  })

  it('uses the parent section gap without adding a second title bottom margin', () => {
    expect(declarations('.profile-account-shell .p-page-header')['margin-block-end']).toBe('0')
  })
})
