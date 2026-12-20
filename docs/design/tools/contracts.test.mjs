import assert from 'node:assert/strict'
import { mkdtempSync, readFileSync, rmSync, writeFileSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import test from 'node:test'
import { validateSpecification } from './contracts.mjs'

const headings = ['接口', '视觉与状态', '交互与可访问性', '响应式与组合', '示例', '兼容', '验收']
const states = ['default', 'hover', 'focus-visible', 'pressed', 'selected', 'disabled', 'readonly', 'loading', 'invalid']
const fixture = () => {
  const directory = mkdtempSync(join(tmpdir(), 'passion-spec-'))
  const catalog = { components: [{ name: 'PButton' }], preview: ['PButton'] }
  const document = ['# PButton', '<a id="pbutton"></a>', '## PButton',
    ...headings.flatMap(heading => [`### ${heading}`, heading === '视觉与状态'
      ? states.map(state => `| ${state} | 明确状态规则 |`).join('\n')
      : heading === '接口' ? '```ts\ntype Props = { disabled?: boolean }\ntype Events = Record<string, never>\ntype Slots = Record<string, never>\ntype Methods = Record<string, never>\n```'
        : heading === '示例' ? '```vue\n<PButton>保存</PButton>\n```'
          : heading === '验收' ? '1. 默认可以操作。\n2. 禁用不能触发。\n3. 触控目标达到标准。' : '保留真实控件语义并验证触控和键盘行为。'])].join('\n')
  writeFileSync(join(directory, 'actions.md'), document)
  const specification = { version: '1.0.0', status: 'specified',
    requiredSections: headings, requiredStates: states,
    components: [{ name: 'PButton', document: 'actions.md', anchor: 'pbutton' }] }
  return { directory, catalog, specification, document }
}

const run = (change, assertion) => {
  const input = fixture()
  try {
    change(input)
    assertion(validateSpecification(input))
  } finally {
    rmSync(input.directory, { recursive: true, force: true })
  }
}

test('accepts a complete registered contract', () => run(() => {}, result => assert.deepEqual(result, [])))
test('rejects missing component coverage', () => run(input => { input.specification.components = [] }, result => assert.match(result.join('\n'), /coverage/)))
test('rejects weakening the required state registry', () => run(input => { input.specification.requiredStates = [] }, result => assert.match(result.join('\n'), /Required specification states/)))
test('rejects weakening the required section registry', () => run(input => { input.specification.requiredSections = [] }, result => assert.match(result.join('\n'), /Required specification sections/)))
test('rejects duplicate component entries', () => run(input => { input.specification.components.push(input.specification.components[0]) }, result => assert.match(result.join('\n'), /Duplicate/)))
test('rejects missing sections', () => run(input => { writeFileSync(join(input.directory, 'actions.md'), input.document.replace('### 兼容', '### 其他')) }, result => assert.match(result.join('\n'), /兼容/)))
test('rejects incomplete state matrices', () => run(input => { writeFileSync(join(input.directory, 'actions.md'), input.document.replace('| readonly |', '| other |')) }, result => assert.match(result.join('\n'), /readonly/)))
test('rejects absent examples', () => run(input => { writeFileSync(join(input.directory, 'actions.md'), input.document.replace('```vue', '```text')) }, result => assert.match(result.join('\n'), /example/)))
test('rejects an incomplete public API', () => run(input => { writeFileSync(join(input.directory, 'actions.md'), input.document.replace('type Slots', 'type Other')) }, result => assert.match(result.join('\n'), /explicit Slots/)))
test('rejects an unresolved detail file', () => run(input => { input.specification.components[0].document = 'absent.md' }, result => assert.match(result.join('\n'), /Missing document/)))
test('rejects a missing anchor', () => run(input => { input.specification.components[0].anchor = 'missing' }, result => assert.match(result.join('\n'), /anchor/)))
test('rejects unfinished normative text', () => run(input => { writeFileSync(join(input.directory, 'actions.md'), input.document + '\nTODO 补充规则') }, result => assert.match(result.join('\n'), /Unfinished/)))
test('isolates adjacent component sections', () => run(input => {
  writeFileSync(join(input.directory, 'actions.md'), input.document.replace('### 兼容', '### 其他') + '\n## POther\n### 兼容\n已有内容')
}, result => assert.match(result.join('\n'), /兼容/)))
test('validates the actual repository specification', () => {
  const directory = new URL('../', import.meta.url)
  const catalog = JSON.parse(readFileSync(new URL('catalog.json', directory), 'utf8'))
  const specification = JSON.parse(readFileSync(new URL('specification.json', directory), 'utf8'))
  assert.deepEqual(validateSpecification({ directory, catalog, specification }), [])
})
