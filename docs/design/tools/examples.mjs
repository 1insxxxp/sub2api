import { readFileSync } from 'node:fs'
import { createRequire } from 'node:module'
import { dirname, join, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'

export function validateApi({ ts, shared, source, name }) {
  const filename = resolve(`/passion-ui-specification/${name}.ts`)
  const content = `${shared}\n${source}\nexport {}\n`
  const options = { strict: true, noEmit: true, target: ts.ScriptTarget.ES2022, types: [], skipLibCheck: true }
  const host = ts.createCompilerHost(options)
  const original = host.getSourceFile.bind(host)
  host.getSourceFile = (path, languageVersion, onError, shouldCreateNewSourceFile) => resolve(path) === filename
    ? ts.createSourceFile(filename, content, languageVersion, true)
    : original(path, languageVersion, onError, shouldCreateNewSourceFile)
  const program = ts.createProgram([filename], options, host)
  return ts.getPreEmitDiagnostics(program).map(item => {
    const position = item.file?.getLineAndCharacterOfPosition(item.start ?? 0)
    return `${name}${position ? `:${position.line + 1}` : ''}: ${ts.flattenDiagnosticMessageText(item.messageText, '\n')}`
  })
}

export function validateExample({ compiler, source, name }) {
  const result = compiler.compileTemplate({ source, filename: `${name}.vue`, id: `spec-${name}`, compilerOptions: { mode: 'module' } })
  return result.errors.map(item => `${name}: ${typeof item === 'string' ? item : item.message}`)
}

export function validateExamples({ directory, dependencies }) {
  const require = createRequire(join(resolve(dependencies), 'package.json'))
  const ts = require('typescript')
  const compiler = require('vue/compiler-sfc')
  const read = name => readFileSync(join(directory, name), 'utf8')
  const specification = JSON.parse(read('specification.json'))
  const shared = read('interaction.md').match(/```ts\n([\s\S]+?)```/)?.[1]
  if (!shared) return ['Missing shared TypeScript types']
  const failures = []
  for (const item of specification.components) {
    const block = read(item.document).split(`## ${item.name}\n`)[1]?.split(/\n(?:<a id=|## )/)[0] ?? ''
    const source = block.match(/```ts\n([\s\S]+?)```/)?.[1]
    const example = block.match(/```vue\n([\s\S]+?)```/)?.[1]
    if (!source || !example) {
      failures.push(`Missing API or example for ${item.name}`)
      continue
    }
    failures.push(...validateApi({ ts, shared, source, name: item.name }), ...validateExample({ compiler, source: example, name: item.name }))
  }
  return failures
}

if (process.argv[1] && resolve(process.argv[1]) === fileURLToPath(import.meta.url)) {
  const directory = resolve(dirname(fileURLToPath(import.meta.url)), '..')
  const index = process.argv.indexOf('--dependencies')
  const dependencies = index < 0 ? resolve(directory, '../../frontend') : process.argv[index + 1]
  const failures = validateExamples({ directory, dependencies })
  if (failures.length) {
    console.error(failures.join('\n'))
    process.exitCode = 1
  } else {
    const { version, components } = JSON.parse(readFileSync(join(directory, 'specification.json'), 'utf8'))
    console.log(`Verified specification ${version}: ${components.length} target API type definitions and ${components.length} Vue template examples`)
    console.log('Does not resolve caller-owned variables, check implemented component props, or execute examples.')
  }
}
