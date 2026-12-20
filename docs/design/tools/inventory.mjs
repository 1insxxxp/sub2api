import assert from 'node:assert/strict'
import { createHash } from 'node:crypto'
import { execFileSync } from 'node:child_process'
import { readFileSync, readdirSync, writeFileSync } from 'node:fs'
import { createRequire } from 'node:module'
import { dirname, join, relative, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'

const directory = resolve(dirname(fileURLToPath(import.meta.url)), '..')
const root = resolve(directory, '../..')
const args = process.argv.slice(2)
const option = name => {
  const index = args.indexOf(name)
  return index < 0 ? undefined : args[index + 1]
}
const write = args.includes('--write')
assert.notEqual(write, args.includes('--check'), 'Choose --write or --check')
const require = createRequire(join(resolve(option('--dependencies') ?? join(root, 'frontend')), 'package.json'))
const ts = require('typescript')
const git = (...arguments_) => execFileSync('git', arguments_, { cwd: root, encoding: 'utf8' }).trim()
const read = path => readFileSync(path, 'utf8')
const hash = text => createHash('sha256').update(text).digest('hex')
const walk = path => readdirSync(path, { withFileTypes: true }).sort((a, b) => a.name.localeCompare(b.name, 'en')).flatMap(entry => {
  const child = join(path, entry.name)
  return entry.isDirectory() ? walk(child) : [child]
})
const csv = (columns, rows) => [columns, ...rows.map(row => columns.map(column => row[column] ?? ''))]
  .map(row => row.map(cell => `"${String(cell).replaceAll('"', '""')}"`).join(',')).join('\n') + '\n'

const routerPath = join(root, 'frontend/src/router/index.ts')
const router = ts.createSourceFile(routerPath, read(routerPath), ts.ScriptTarget.Latest, true, ts.ScriptKind.TS)
assert.equal(router.parseDiagnostics.length, 0, 'Router TypeScript parse errors')
const declarations = new Map()
const visit = (node, callback) => {
  callback(node)
  ts.forEachChild(node, child => visit(child, callback))
}
visit(router, node => {
  if (ts.isVariableDeclaration(node) && ts.isIdentifier(node.name) && node.initializer) {
    declarations.set(node.name.text, node.initializer)
  }
})
const keyName = node => ts.isIdentifier(node) || ts.isStringLiteral(node) ? node.text : undefined
function properties(node, seen = new Set()) {
  const result = new Map()
  if (!ts.isObjectLiteralExpression(node)) return result
  for (const property of node.properties) {
    if (ts.isSpreadAssignment(property) && ts.isIdentifier(property.expression)) {
      const name = property.expression.text
      if (!seen.has(name) && declarations.has(name)) {
        const next = new Set(seen).add(name)
        for (const [key, value] of properties(declarations.get(name), next)) result.set(key, value)
      }
    } else if (ts.isPropertyAssignment(property)) {
      result.set(keyName(property.name), property.initializer)
    }
  }
  return result
}
const textValue = node => node && ts.isStringLiteralLike(node) ? node.text : undefined
const importPaths = node => {
  const paths = []
  if (node) visit(node, child => {
    if (ts.isCallExpression(child) && child.expression.kind === ts.SyntaxKind.ImportKeyword) {
      const path = textValue(child.arguments[0])
      if (path?.endsWith('.vue')) paths.push(path.replace(/^@\//, 'frontend/src/'))
    }
  })
  return paths
}
function wave(path) {
  if (/\/(KeysView|AccountsView)\.vue$/.test(path) || path.includes('/components/keys/')) return 2
  if (/(HomeView|ModelStatusView|ChannelStatus|ImageStudio|BatchImage|Lottery)/.test(path) || /\/(support|image|lottery)\//.test(path)) return 5
  if (path.includes('/views/auth/') || path.includes('/views/public/') || path.includes('/views/setup/')) return 5
  if (path.includes('/views/user/')) return 3
  if (path.includes('/views/admin/') || path.includes('/features/prompt-audit/')) return 4
  if (/\/components\/(auth|layout|common|icons)\//.test(path)) return 1
  if (/\/components\/(admin|account|proxy|redeem|user)\//.test(path)) return 4
  if (/\/components\/(channels|affiliate|payment|charts|checkin)\//.test(path)) return 3
  return 5
}
const scope = path => path.includes('/views/admin/') || path.includes('/features/prompt-audit/') ? 'admin'
  : path.includes('/views/auth/') ? 'auth' : path.includes('/views/user/') ? 'user'
  : path.includes('/views/setup/') ? 'setup' : 'public'
const routes = []
visit(router, node => {
  if (!ts.isObjectLiteralExpression(node)) return
  const values = properties(node)
  const route = textValue(values.get('path'))
  const components = importPaths(values.get('component'))
  if (route === undefined || !components.length) return
  assert.equal(components.length, 1, `Review multiple route components for ${route}`)
  const aliasNode = values.get('alias')
  const aliases = aliasNode && ts.isArrayLiteralExpression(aliasNode)
    ? aliasNode.elements.map(textValue).filter(Boolean).join('|') : textValue(aliasNode) ?? ''
  const standalone = node.properties.some(property => ts.isSpreadAssignment(property) && property.expression.getText(router) === 'modelStatusRoute')
  routes.push({ route, aliases, component: components[0], mode: standalone ? 'standalone-status' : 'main', scope: scope(components[0]), wave: wave(components[0]), status: 'not-migrated' })
})
routes.sort((a, b) => `${a.mode}:${a.route}`.localeCompare(`${b.mode}:${b.route}`, 'en'))
assert.equal(new Set(routes.map(route => `${route.mode}:${route.route}`)).size, routes.length, 'Duplicate route bindings')
const allImports = new Set(importPaths(router))
const routeComponents = new Set(routes.map(route => route.component))
assert.deepEqual([...allImports].sort(), [...routeComponents].sort(), 'An imported route component has no recorded route')

const catalog = JSON.parse(read(join(directory, 'catalog.json')))
const targets = new Map()
for (const component of catalog.components) for (const path of component.existing) {
  const source = `frontend/src/${path}`
  targets.set(source, [...targets.get(source) ?? [], component])
}
const rows = walk(join(root, 'frontend/src')).filter(path => path.endsWith('.vue')).map(path => {
  const source = relative(root, path).replaceAll('\\', '/')
  const content = read(path)
  const count = content.split('\n').length - Number(content.endsWith('\n'))
  const local = source.replace('frontend/src/', '')
  const library = local.startsWith('components/passion/')
  const componentTargets = targets.get(source) ?? []
  const kind = routeComponents.has(source) ? 'route'
    : library ? 'passion-ui'
    : local.startsWith('views/') ? 'page-fragment'
    : local.startsWith('components/common/') ? 'common'
    : local.startsWith('components/layout/') ? 'layout'
    : local.startsWith('components/icons/') ? 'icon'
    : local.startsWith('components/') ? 'domain'
    : local.startsWith('features/') ? 'feature' : 'app'
  const family = local.startsWith('components/') ? dirname(local).replace('components/', '')
    : local.startsWith('views/') ? `views/${scope(source)}` : dirname(local)
  const action = library ? 'maintain-library'
    : componentTargets.length ? [...new Set(componentTargets.map(component => component.action))].join('|')
    : ['domain', 'common', 'feature'].includes(kind) ? 'retain-domain'
    : kind === 'route' || kind === 'page-fragment' ? 'migrate-in-place' : 'retain-adapter'
  return { path: source, kind, family, lines: count, targets: componentTargets.map(component => component.name).join('|'), action, risk: count > 1000 ? 'high-review' : /Dialog|Modal|Payment|OAuth|Captcha|Risk|Pricing|Settings/.test(source) ? 'behavior-review' : 'standard-review', wave: library || (componentTargets.length && kind !== 'route') ? 1 : wave(source), status: library ? 'preview' : 'not-migrated', routes: routes.filter(route => route.component === source).map(route => `${route.mode}:${route.route}`).join('|'), sha256: hash(content) }
})
assert.deepEqual([...routeComponents].filter(path => !rows.some(row => row.path === path)), [], 'Missing Vue route source')
const sourceCsv = csv(['path', 'kind', 'family', 'lines', 'targets', 'action', 'risk', 'wave', 'status', 'routes', 'sha256'], rows)
const routeCsv = csv(['route', 'aliases', 'component', 'mode', 'scope', 'wave', 'status'], routes)
const counts = {
  vue: rows.length,
  components: rows.filter(row => row.path.startsWith('frontend/src/components/')).length,
  common: rows.filter(row => row.kind === 'common').length,
  routeBindings: routes.length,
  uniqueRouteComponents: routeComponents.size,
  pageFragments: rows.filter(row => row.kind === 'page-fragment').length,
  publicContracts: catalog.components.length,
  previewComponents: catalog.preview.length,
  plannedPublicComponents: catalog.components.length - catalog.preview.length
}
const baselinePath = join(directory, 'inventory/baseline.json')
const old = write ? undefined : JSON.parse(read(baselinePath))
const date = write ? option('--date') : old.snapshotDate
assert.match(date ?? '', /^\d{4}-\d{2}-\d{2}$/, 'Writing requires --date YYYY-MM-DD')
const baseline = {
  schemaVersion: 2,
  snapshotDate: date,
  sourceCommit: write ? git('rev-parse', 'HEAD') : old.sourceCommit,
  frontendSourceTree: git('rev-parse', 'HEAD:frontend/src'),
  routerSha256: hash(read(routerPath)),
  status: 'library-preview',
  counts,
  sourceInventorySha256: hash(sourceCsv),
  routeInventorySha256: hash(routeCsv)
}
assert.equal(git('status', '--porcelain', '--', 'frontend/src'), '', 'Source snapshot must use committed frontend/src files')
for (const [path, content] of [
  ['inventory/source-inventory.csv', sourceCsv],
  ['inventory/routes.csv', routeCsv],
  ['inventory/baseline.json', JSON.stringify(baseline, null, 2) + '\n']
]) {
  const destination = join(directory, path)
  if (write) writeFileSync(destination, content)
  else assert.equal(read(destination), content, `Snapshot differs for ${path}. Review changes and regenerate deliberately.`)
}
console.log(`${write ? 'Wrote' : 'Verified'} source snapshot ${JSON.stringify(counts)}`)
