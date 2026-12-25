import { test } from 'node:test'
import assert from 'node:assert/strict'
import { collectRoutes, validateLedger, validatePublicImports, validateStyles, workspaceShell } from './migrations.mjs'

const router = `const modelStatusRoute = {path: '/model-status', component: () => import('@/views/Status.vue')};
const routes = [{path: '/keys', component: () => import('@/views/Keys.vue')}];
createRouter({routes: standalone ? [{...modelStatusRoute, path: '/'}] : routes})`
const routes = collectRoutes(router)
const ledger = () => ({ schemaVersion: 1, pages: routes.map(row => ({ ...row, status: 'pending', shell: 'legacy' })), units: [] })

test('parses lazy routes and standalone spreads as separate bindings', () => {
  assert.equal(routes.length, 3)
  assert.equal(routes.find(route => route.mode === 'standalone-status').component, 'frontend/src/views/Status.vue')
  assert.deepEqual(validateLedger(ledger(), routes), [])
})
test('rejects missing, duplicate and changed route registrations', () => {
  const missing = ledger(); missing.pages.pop()
  assert.match(validateLedger(missing, routes).join('\n'), /Unregistered route/)
  const duplicate = ledger(); duplicate.pages.push(duplicate.pages[0])
  assert.match(validateLedger(duplicate, routes).join('\n'), /Duplicate route/)
  const changed = ledger(); changed.pages[0].component = 'other.vue'
  assert.match(validateLedger(changed, routes).join('\n'), /Unknown or changed route/)
})
test('rejects invented status and premature acceptance', () => {
  const invalid = ledger(); invalid.pages[0].status = 'done'
  assert.match(validateLedger(invalid, routes).join('\n'), /Invalid status/)
  invalid.units.push({ id: 'demo', status: 'migrated', sources: ['a'], regions: ['a'], evidence: ['a'], compatibility: [], remaining: ['business test'] })
  assert.match(validateLedger(invalid, routes).join('\n'), /Unaccepted migration/)
})
test('derives the user shell from actual layout imports and keeps standalone status separate', () => {
  const source = '<script setup>import AppLayout from "@/components/layout/AppLayout.vue"</script><template><AppLayout /></template>'
  assert.equal(workspaceShell({ mode: 'main', route: '/keys' }, source), 'passion-user')
  assert.equal(workspaceShell({ mode: 'main', route: '/report' }, source.replaceAll('AppLayout', 'TablePageLayout')), 'legacy')
  assert.equal(workspaceShell({ mode: 'main', route: '/home' }, '<template><main /></template>'), 'legacy')
  assert.equal(workspaceShell({ mode: 'standalone-status', route: '/' }, source), 'legacy')
  const current = ledger()
  const expected = routes.map(row => ({ ...row, shell: row.route === '/keys' ? 'passion-user' : 'legacy' }))
  assert.match(validateLedger(current, expected).join('\n'), /Incorrect shell scope/)
  current.pages.find(row => row.route === '/keys').shell = 'passion-user'
  assert.deepEqual(validateLedger(current, expected), [])
})
test('rejects undefined tokens, raw decoration and leaking admin selectors', () => {
  const known = new Set(['--p-color-surface'])
  assert.deepEqual(validateStyles('.admin-console-theme.passion-ui .surface {background:var(--p-color-surface)}', known, {scope: '.admin-console-theme.passion-ui'}), [])
  assert.deepEqual(validateStyles('.admin-console-theme.passion-ui[data-theme="dark"]:has(.passion-admin-shell) .surface {color:var(--p-color-surface)}', known, {scope: '.admin-console-theme.passion-ui'}), [])
  assert.deepEqual(validateStyles('.admin-console-theme.passion-ui .surface {--admin-surface:#000;background:var(--admin-surface)}', known, {scope: '.admin-console-theme.passion-ui'}), [])
  assert.match(validateStyles('.surface {color:var(--p-invented)}', known).join('\n'), /Undefined token/)
  assert.match(validateStyles('.surface {background:linear-gradient(#fff,#000)}', known).join('\n'), /semantic tokens/)
  assert.match(validateStyles('.surface {color:inherit}', known, {scope: '.admin-console-theme.passion-ui'}).join('\n'), /Unscoped/)
  assert.match(validateStyles(':not(.admin-console-theme.passion-ui) .surface {color:inherit}', known, {scope: '.admin-console-theme.passion-ui'}).join('\n'), /Unscoped/)
  assert.match(validateStyles('.surface {color:inherit!important}', known).join('\n'), /important/)
})
test('checks runtime public imports but ignores explicit type-only imports', () => {
  const source = `import { PButton, PDataTable, type PDataTableColumn } from '@/components/passion'`
  assert.deepEqual(validatePublicImports(source, 'AnnouncementsView.vue', ['PButton', 'PDataTable'], ['PButton', 'PDataTable']), [])
  assert.match(validatePublicImports(`import { PUnlisted } from '@/components/passion'`, 'page.vue', [], ['PButton']).join('\n'), /Unimplemented public component PUnlisted/)
  assert.match(validatePublicImports(`import type { PDataTableColumn } from '@/components/passion'`, 'page.vue', ['PDataTableColumn'], ['PDataTable']).join('\n'), /Missing public component PDataTableColumn/)
})
