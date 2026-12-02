// @vitest-environment node
import { resolve } from 'node:path'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { loadConfigFromFile } from 'vite'

afterEach(() => {
  vi.unstubAllEnvs()
})

describe('development dependency cache', () => {
  it('keeps the cache inside this checkout when node_modules is shared', async () => {
    vi.stubEnv('VITE_DEV_SKIP_TYPECHECKER', 'true')
    const frontendDirectory = resolve(__dirname, '../..')
    const loaded = await loadConfigFromFile(
      { command: 'serve', mode: 'development' },
      resolve(frontendDirectory, 'vite.config.ts'),
      frontendDirectory,
    )

    expect(loaded?.config.cacheDir).toBe(resolve(frontendDirectory, '.vite'))
  })
})
