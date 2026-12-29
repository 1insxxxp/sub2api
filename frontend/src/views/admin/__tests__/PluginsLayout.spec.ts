import { readFileSync } from 'node:fs'
import { dirname, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'

import { describe, expect, it } from 'vitest'

const currentDir = dirname(fileURLToPath(import.meta.url))
const source = readFileSync(resolve(currentDir, '../PluginsView.vue'), 'utf8')

describe('admin plugins layout', () => {
  it('does not reserve a desktop gutter for the floating support toolbar', () => {
    expect(source).not.toContain('padding-inline-end: var(--p-space-40)')
  })

  it('keeps the plugin page on the shared admin surface', () => {
    expect(source).toContain('class="plugins-page passion-ui"')
    expect(source).toContain('<PPageHeader')
  })
})
