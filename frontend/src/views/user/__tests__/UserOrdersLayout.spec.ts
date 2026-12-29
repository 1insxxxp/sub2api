import { readFileSync } from 'node:fs'
import { dirname, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'

import { describe, expect, it } from 'vitest'

const currentDir = dirname(fileURLToPath(import.meta.url))
const source = readFileSync(resolve(currentDir, '../UserOrdersView.vue'), 'utf8')

describe('user orders layout', () => {
  it('does not reserve mobile or tablet width for the floating support toolbar', () => {
    expect(source).not.toContain('margin-inline-end: 34px')
    expect(source).not.toContain('width: calc(100% - 34px)')
    expect(source).not.toContain('width: calc(100% - var(--p-space-16))')
  })

  it('keeps the order page in the shared user workspace', () => {
    expect(source).toContain('class="passion-ui user-workspace user-orders"')
    expect(source).toContain('<PPageHeader')
  })
})
