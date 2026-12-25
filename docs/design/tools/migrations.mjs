import { readFileSync, existsSync } from 'node:fs'
import { createRequire } from 'node:module'
import { dirname, join, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'

const root = resolve(dirname(fileURLToPath(import.meta.url)), '../../..')
const require = createRequire(join(root, 'frontend/package.json'))
const ts = require('typescript')
const { parse } = require('vue/compiler-sfc')
const postcss = require('postcss')
const read = path => readFileSync(path, 'utf8')
const visit = (node, callback) => { callback(node); ts.forEachChild(node, child => visit(child, callback)) }

export function collectRoutes(text) {
  const source = ts.createSourceFile('router.ts', text, ts.ScriptTarget.Latest, true)
  const declarations = new Map()
  visit(source, node => {
    if (ts.isVariableDeclaration(node) && ts.isIdentifier(node.name) && node.initializer) declarations.set(node.name.text, node.initializer)
  })
  const properties = (node, seen = new Set()) => {
    const result = new Map()
    for (const property of node.properties ?? []) {
      if (ts.isPropertyAssignment(property)) result.set(property.name.text, property.initializer)
      if (ts.isSpreadAssignment(property) && ts.isIdentifier(property.expression) && !seen.has(property.expression.text)) {
        for (const [key, value] of properties(declarations.get(property.expression.text) ?? {}, new Set(seen).add(property.expression.text))) result.set(key, value)
      }
    }
    return result
  }
  const routes = []
  visit(source, node => {
    if (!ts.isObjectLiteralExpression(node)) return
    const props = properties(node)
    const route = props.get('path')
    const component = props.get('component')
    if (!route || !ts.isStringLiteral(route) || !component) return
    visit(component, child => {
      if (!ts.isCallExpression(child) || child.expression.kind !== ts.SyntaxKind.ImportKeyword || !ts.isStringLiteral(child.arguments[0])) return
      const mode = node.properties.some(p => ts.isSpreadAssignment(p) && p.expression.getText(source) === 'modelStatusRoute') ? 'standalone-status' : 'main'
      routes.push({ id: `${mode}:${route.text}`, route: route.text, mode, component: child.arguments[0].text.replace(/^@\//, 'frontend/src/') })
    })
  })
  return routes.sort((a, b) => a.id.localeCompare(b.id, 'en'))
}

export function validateLedger(ledger, routes) {
  const failures = []
  const check = (value, message) => { if (!value) failures.push(message) }
  check(ledger.schemaVersion === 1, 'Unsupported migration ledger version')
  const ids = new Set()
  const statuses = new Set(['pending', 'in-progress', 'review', 'migrated'])
  for (const row of ledger.pages ?? []) {
    check(!ids.has(row.id), `Duplicate route ${row.id}`)
    ids.add(row.id)
    const route = routes.find(route => route.id === row.id)
    check(route && route.component === row.component && route.route === row.route && route.mode === row.mode, `Unknown or changed route ${row.id}`)
    check(statuses.has(row.status), `Invalid status ${row.id}`)
    check(row.shell === (route?.shell ?? (row.route.startsWith('/admin/') ? 'passion-admin' : 'legacy')), `Incorrect shell scope ${row.id}`)
    if (row.status !== 'pending') check(ledger.units?.some(unit => unit.id === row.unit), `Missing migration unit ${row.id}`)
  }
  for (const route of routes) check(ids.has(route.id), `Unregistered route ${route.id}`)
  const units = new Set()
  for (const unit of ledger.units ?? []) {
    check(!units.has(unit.id), `Duplicate unit ${unit.id}`)
    units.add(unit.id)
    check(statuses.has(unit.status), `Invalid unit status ${unit.id}`)
    check(unit.sources?.length && unit.regions?.length && unit.evidence?.length, `Incomplete migration unit ${unit.id}`)
    check(Array.isArray(unit.compatibility) && Array.isArray(unit.remaining), `Missing compatibility boundary ${unit.id}`)
    if (unit.status === 'migrated') check(unit.remaining?.length === 0 && unit.accepted === true, `Unaccepted migration ${unit.id}`)
  }
  return failures
}

export function workspaceShell(route, text) {
  if (route.mode === 'standalone-status') return 'legacy'
  if (route.route.startsWith('/admin/')) return 'passion-admin'
  const { descriptor } = parse(text)
  const script = ts.createSourceFile('page.ts', [descriptor.script?.content, descriptor.scriptSetup?.content].filter(Boolean).join('\n'), ts.ScriptTarget.Latest, true)
  const shared = script.statements.some(node => ts.isImportDeclaration(node) && ts.isStringLiteral(node.moduleSpecifier)
    && !node.importClause?.isTypeOnly && node.moduleSpecifier.text === '@/components/layout/AppLayout.vue')
  return shared ? 'passion-user' : 'legacy'
}

export function validateStyles(css, variables, { scope, important = 0 } = {}) {
  const failures = []
  let count = 0
  const ast = postcss.parse(css)
  ast.walkDecls(declaration => {
    if (declaration.important) count++
    if (!declaration.prop.startsWith('--') && /#[\da-f]{3,8}\b|\b(?:rgba?|hsla?|oklch)\(|gradient\(|blur\(/i.test(declaration.value)) failures.push(`Use semantic tokens for ${declaration.prop}`)
    for (const [, variable] of declaration.value.matchAll(/var\((--p-[\w-]+)/g)) {
      if (!variables.has(variable)) failures.push(`Undefined token ${variable}`)
    }
  })
  if (count > important) failures.push('Unregistered important declaration')
  if (scope) ast.walkRules(rule => {
    if (!rule.selectors.every(selector => [scope, `html${scope}`].some(prefix => selector === prefix || selector.startsWith(`${prefix} `) || selector.startsWith(`${prefix}[`) || selector.startsWith(`${prefix}:`)))) failures.push(`Unscoped admin selector ${rule.selector}`)
  })
  return failures
}

export function validatePublicImports(scriptText, path, publicComponents, preview) {
  const failures = []
  const imported = new Set()
  const script = ts.createSourceFile(path, scriptText, ts.ScriptTarget.Latest, true)
  visit(script, node => {
    if (!ts.isImportDeclaration(node) || !ts.isStringLiteral(node.moduleSpecifier)) return
    if (node.moduleSpecifier.text !== '@/components/passion' || node.importClause?.isTypeOnly) return
    const bindings = node.importClause?.namedBindings
    if (!bindings || !ts.isNamedImports(bindings)) return
    for (const item of bindings.elements) {
      if (item.isTypeOnly) continue
      const name = item.propertyName?.text ?? item.name.text
      imported.add(name)
      if (/^P[A-Z]/.test(name) && !preview.includes(name)) failures.push(`Unimplemented public component ${name} in ${path}`)
    }
  })
  for (const component of publicComponents ?? []) {
    if (!imported.has(component) || !preview.includes(component)) failures.push(`Missing public component ${component} in ${path}`)
  }
  return failures
}

export function checkMigrations(directory = root) {
  const ledger = JSON.parse(read(join(directory, 'docs/design/page-migrations.json')))
  const routes = collectRoutes(read(join(directory, 'frontend/src/router/index.ts'))).map(route => ({
    ...route, shell: workspaceShell(route, read(join(directory, route.component))),
  }))
  const failures = validateLedger(ledger, routes)
  const tokens = read(join(directory, 'frontend/src/components/passion/tokens.css')) + read(join(directory, 'frontend/src/components/passion/passion.css'))
  const variables = new Set([...tokens.matchAll(/(--p-[\w-]+):/g)].map(match => match[1]))
  const catalog = JSON.parse(read(join(directory, 'docs/design/catalog.json')))
  for (const unit of ledger.units) {
    for (const source of unit.sources) {
      const path = join(directory, source.path)
      if (!existsSync(path)) { failures.push(`Missing source ${source.path}`); continue }
      const text = read(path)
      const parsed = path.endsWith('.vue') ? parse(text, { filename: path }) : undefined
      for (const error of parsed?.errors ?? []) failures.push(`Invalid Vue source ${source.path}: ${typeof error === 'string' ? error : error.message}`)
      const descriptor = parsed?.descriptor
      if (source.styleGuard) {
        const css = descriptor ? descriptor.styles.map(style => style.content).join('\n') : text
        failures.push(...validateStyles(css, variables, source).map(message => `${source.path}: ${message}`))
      }
      if (descriptor) {
        const script = ts.createSourceFile(path, [descriptor.script?.content, descriptor.scriptSetup?.content].filter(Boolean).join('\n'), ts.ScriptTarget.Latest, true)
        visit(script, node => {
          if (!ts.isImportDeclaration(node) || !ts.isStringLiteral(node.moduleSpecifier)) return
          if (node.moduleSpecifier.text.startsWith('@/components/passion/') && !source.allowInternalPassionImports) {
            failures.push(`Use public entry in ${source.path}`)
          }
        })
        failures.push(...validatePublicImports(
          [descriptor.script?.content, descriptor.scriptSetup?.content].filter(Boolean).join('\n'),
          source.path,
          source.publicComponents,
          catalog.preview
        ))
      }
    }
    for (const evidence of unit.evidence) {
      if (!existsSync(join(directory, evidence))) failures.push(`Missing evidence ${evidence}`)
    }
  }
  return { failures, routes: routes.length, units: ledger.units.length }
}

if (process.argv[1] && resolve(process.argv[1]) === fileURLToPath(import.meta.url)) {
  const result = checkMigrations()
  if (result.failures.length) { console.error(result.failures.join('\n')); process.exitCode = 1 }
  else console.log(`Verified ${result.routes} route entries and ${result.units} migration units. Browser evidence must be run separately.`)
}
