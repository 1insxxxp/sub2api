import { readFileSync } from 'node:fs'
import { dirname, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'
import postcss from 'postcss'
import type { AtRule, Rule } from 'postcss'
import { compileStyle, parse } from 'vue/compiler-sfc'
import { describe, expect, it } from 'vitest'

const filename = resolve(dirname(fileURLToPath(import.meta.url)), '../AccountsView.vue')
const { descriptor } = parse(readFileSync(filename, 'utf8'))
const result = compileStyle({
  filename,
  source: descriptor.styles[0].content,
  id: 'data-v-accounts-test',
  scoped: true
})
const stylesheet = postcss.parse(result.code)

function mobileRule(target: string): Rule {
  const rules: Rule[] = []
  stylesheet.walkRules(rule => {
    if (rule.selector === `.accounts-admin-page[data-v-accounts-test] ${target}` && (rule.parent as AtRule).params === '(max-width: 1023px)') rules.push(rule)
  })
  expect(rules, `Missing account-scoped rule for ${target}`).toHaveLength(1)
  const rule = rules[0]
  expect((rule.parent as AtRule).name).toBe('media')
  expect((rule.parent as AtRule).params).toBe('(max-width: 1023px)')
  return rule
}

function declarations(rule: Rule): Record<string, string> {
  const values: Record<string, string> = {}
  rule.walkDecls(declaration => { values[declaration.prop] = declaration.value })
  return values
}

describe('AccountsView compiled mobile styles', () => {
  it('keeps account names on one line with ellipsis', () => {
    const values: Record<string, string> = {}
    stylesheet.walkRules(rule => {
      if (rule.selector === '.account-name[data-v-accounts-test]') {
        Object.assign(values, declarations(rule))
      }
    })
    expect(values).toMatchObject({
      overflow: 'hidden',
      'text-overflow': 'ellipsis',
      'white-space': 'nowrap'
    })
    expect(values['-webkit-line-clamp']).toBeUndefined()
  })

  it('keeps mobile card styles scoped to accounts instead of styling the theme root', () => {
    expect(result.errors).toEqual([])
    const globalRules: string[] = []
    stylesheet.walkRules(rule => {
      if (rule.selector === '.admin-console-theme') globalRules.push(rule.selector)
    })
    expect(globalRules).toEqual([])
    expect(declarations(mobileRule('.admin-record')).background).toBe('var(--p-color-surface)')
  })

  it('lets the public toolbar wrap its controls without another enclosing card', () => {
    expect(declarations(mobileRule('.accounts-toolbar .p-controls'))).toMatchObject({
      display: 'grid',
      'grid-template-columns': 'minmax(0, 1fr) var(--p-size-touch-target)',
      gap: 'var(--p-space-8)'
    })
    expect(declarations(mobileRule('.accounts-toolbar .p-search'))).toMatchObject({ flex: '1 1 100%', 'max-width': 'none' })
  })

  it('keeps account actions content-sized and lets them wrap on narrow screens', () => {
    expect(declarations(mobileRule('.account-table-actions .p-icon-button'))).toMatchObject({
      width: 'var(--p-size-touch-target)',
      'min-width': 'var(--p-size-touch-target)'
    })
    expect(declarations(mobileRule('.account-table-actions'))).toMatchObject({
      display: 'flex',
      'flex-wrap': 'wrap',
      width: '100%'
    })
    expect(declarations(mobileRule('.account-table-actions'))['grid-template-columns']).toBeUndefined()
  })

  it('aligns detail components at the right edge while retaining the label column', () => {
    expect(declarations(mobileRule('.admin-record-detail'))).toMatchObject({
      'grid-template-columns': '5.25rem minmax(0, 1fr)',
      padding: '0.5rem 0'
    })
    expect(declarations(mobileRule('.admin-record-detail .admin-record-value'))).toMatchObject({
      display: 'flex',
      'flex-direction': 'column',
      'align-items': 'flex-end',
      'min-width': '0'
    })
  })

  it('right-aligns wrapping group badges, usage badges and stacked expiry content', () => {
    const values: Record<string, string> = {}
    stylesheet.walkRules(rule => {
      if (rule.selector.includes('.account-groups-cell > .flex')) {
        Object.assign(values, declarations(rule))
      }
    })
    expect(values['justify-content']).toBe('flex-end')
    expect(declarations(mobileRule('.account-mobile-usage .account-key-today-stats > .flex'))).toMatchObject({
      'flex-wrap': 'wrap',
      'justify-content': 'flex-end'
    })
    expect(declarations(mobileRule('.admin-record-detail .admin-record-value > .flex-col'))['align-items']).toBe('flex-end')
  })
})
