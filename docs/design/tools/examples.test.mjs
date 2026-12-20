import assert from 'node:assert/strict'
import { createRequire } from 'node:module'
import { resolve } from 'node:path'
import test from 'node:test'
import { validateApi, validateExample } from './examples.mjs'

const require = createRequire(resolve('frontend/package.json'))
const ts = require('typescript')
const compiler = require('vue/compiler-sfc')

test('accepts a well-typed target API with shared definitions', () => {
  assert.deepEqual(validateApi({ ts, shared: 'type Value = string | number', source: 'type Props = { modelValue: Value }', name: 'Example' }), [])
})
test('rejects an unresolved target type', () => {
  assert.match(validateApi({ ts, shared: '', source: 'type Props = { value: MissingType }', name: 'Broken' }).join('\n'), /MissingType/)
})
test('rejects invalid TypeScript syntax', () => {
  assert.ok(validateApi({ ts, shared: '', source: 'type Props = { value: }', name: 'Broken' }).length > 0)
})
test('accepts a Vue template with caller-owned data', () => {
  assert.deepEqual(validateExample({ compiler, source: '<PButton :loading="saving">保存</PButton>', name: 'Example' }), [])
})
test('rejects an invalid Vue expression', () => {
  assert.ok(validateExample({ compiler, source: '<PButton :loading="saving +" />', name: 'Broken' }).length > 0)
})
test('rejects an unclosed template element', () => {
  assert.ok(validateExample({ compiler, source: '<PButton>保存', name: 'Broken' }).length > 0)
})
