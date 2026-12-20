import { existsSync, readFileSync } from 'node:fs'
import { dirname, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'

const requiredSections = ['接口', '视觉与状态', '交互与可访问性', '响应式与组合', '示例', '兼容', '验收']
const requiredStates = ['default', 'hover', 'focus-visible', 'pressed', 'selected', 'disabled', 'readonly', 'loading', 'invalid']

export function validateSpecification({ directory, catalog, specification }) {
  const root = directory instanceof URL ? fileURLToPath(directory) : directory
  const failures = []
  const check = (condition, message) => { if (!condition) failures.push(message) }
  check(JSON.stringify(specification.requiredSections) === JSON.stringify(requiredSections), 'Required specification sections differ')
  check(JSON.stringify(specification.requiredStates) === JSON.stringify(requiredStates), 'Required specification states differ')
  const entries = specification.components
  check(new Set(entries.map(item => item.name)).size === entries.length, 'Duplicate specification component')
  check(JSON.stringify(entries.map(item => item.name).sort()) === JSON.stringify(catalog.components.map(item => item.name).sort()), 'Component specification coverage differs from catalog')
  for (const component of entries) {
    const path = resolve(root, component.document)
    check(existsSync(path), `Missing document for ${component.name}`)
    if (!existsSync(path)) continue
    const text = readFileSync(path, 'utf8')
    check(text.includes(`<a id="${component.anchor}"></a>\n## ${component.name}\n`), `Missing unique anchor for ${component.name}`)
    check(text.split(`<a id="${component.anchor}"></a>`).length === 2, `Duplicate anchor for ${component.name}`)
    const block = text.split(`## ${component.name}\n`)[1]?.split(/\n(?:<a id=|## )/)[0] ?? ''
    check(!/\bTODO\b|\bTBD\b|待补充|后续补齐/.test(block), `Unfinished normative text for ${component.name}`)
    for (const heading of requiredSections) {
      check(block.split(`### ${heading}\n`).length === 2, `${component.name} needs one section ${heading}`)
    }
    for (const state of requiredStates) {
      check(block.split('\n').filter(line => line.startsWith(`| ${state} | `) && !line.endsWith('|  |')).length === 1, `${component.name} needs state ${state}`)
    }
    const sections = Object.fromEntries(requiredSections.map(heading => [heading, block.split(`### ${heading}\n`)[1]?.split('\n### ')[0] ?? '']))
    check(/```ts\n[\s\S]+?```/.test(sections['接口']), `${component.name} needs a typed API`)
    for (const name of ['Props', 'Events', 'Slots', 'Methods']) check(new RegExp(`^type ${name}(?:\\s|<|=)`, 'm').test(sections['接口']), `${component.name} needs explicit ${name}`)
    check(/```vue\n[\s\S]+?```/.test(sections['示例']), `${component.name} needs a Vue example`)
    check((sections['验收'].match(/^\d+\. /gm) ?? []).length >= 3, `${component.name} needs at least three concrete acceptance cases`)
    for (const heading of ['交互与可访问性', '响应式与组合', '兼容']) check(sections[heading].trim().length >= 8, `${component.name} needs meaningful ${heading}`)
  }
  return failures
}

const directory = resolve(dirname(fileURLToPath(import.meta.url)), '..')
if (process.argv[1] && resolve(process.argv[1]) === fileURLToPath(import.meta.url)) {
  const read = name => JSON.parse(readFileSync(resolve(directory, name), 'utf8'))
  const specification = read('specification.json')
  const failures = validateSpecification({ directory, catalog: read('catalog.json'), specification })
  if (failures.length) {
    console.error(failures.join('\n'))
    process.exitCode = 1
  } else {
    console.log(`Verified specification ${specification.version}, ${specification.components.length} detailed contracts, ${specification.requiredStates.length} explicit states per component`)
    console.log('Checks structure and coverage. Human review and implementation validation remain separate.')
  }
}
