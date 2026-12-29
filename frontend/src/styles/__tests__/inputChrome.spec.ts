import { readFileSync } from 'node:fs'
import { dirname, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'
import postcss from 'postcss'
import { describe, expect, it } from 'vitest'

const directory = dirname(fileURLToPath(import.meta.url))
const userShell = postcss.parse(readFileSync(resolve(directory, '../user-page-shell.css'), 'utf8'))
const chromeProperties = new Set(['border', 'border-color', 'border-radius', 'background', 'box-shadow', 'outline'])

describe('composite input border ownership', () => {
  it('excludes inner inputs from every legacy user-page border and surface rule', () => {
    const selectors: string[] = []
    userShell.walkRules((rule) => {
      if (!rule.selector.includes('.user-page-shell') || !/\binput\b/.test(rule.selector)) return
      let drawsChrome = false
      rule.walkDecls((declaration) => {
        if (chromeProperties.has(declaration.prop)) drawsChrome = true
      })
      if (drawsChrome) selectors.push(rule.selector)
    })

    expect(selectors).toHaveLength(4)
    for (const selector of selectors) {
      expect(selector, `Inner inputs must not receive field chrome from ${selector}`)
        .toContain(':not(:where(.p-input > input))')
    }
  })
})
