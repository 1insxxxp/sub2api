import { readFileSync } from 'node:fs'
import { dirname, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'
import { describe, expect, it } from 'vitest'

const currentDir = dirname(fileURLToPath(import.meta.url))
const source = readFileSync(resolve(currentDir, '../usage-records.css'), 'utf8')

describe('usage records responsive layout', () => {
  it('keeps desktop filters full-width under the record navigation', () => {
    expect(source).toContain('grid-template-areas:\n      "tabs toolbar"\n      "filters filters"\n      "content content"\n      "pagination pagination";')
    expect(source).not.toContain('minmax(208px, 232px)')
    expect(source).toContain('grid-template-columns: repeat(auto-fit, minmax(min(100%, 12rem), 1fr));')
  })

  it('keeps mobile controls readable and empty states compact', () => {
    expect(source).toContain('white-space: normal;')
    expect(source).toContain('overflow-wrap: anywhere;')
    expect(source).toContain('.admin-table-empty { padding-block: 20px; }')
    expect(source).not.toContain('!important')
    expect(source).toContain('.p-illustration[data-scene="empty"] { width: 84px; height: 60px; }')
  })
})
