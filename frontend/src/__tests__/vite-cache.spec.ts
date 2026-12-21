// @vitest-environment node
import { resolve } from 'node:path'
import { readFileSync } from 'node:fs'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { loadConfigFromFile } from 'vite'

afterEach(() => {
  vi.unstubAllEnvs()
})

describe('development dependency cache', () => {
  it('does not emit a JavaScript config that could shadow the TypeScript source', () => {
    const config = JSON.parse(readFileSync(resolve(__dirname, '../../tsconfig.node.json'), 'utf8'))
    expect(config.compilerOptions.emitDeclarationOnly).toBe(true)
  })

  it('proxies setup APIs without capturing the setup page route', async () => {
    vi.stubEnv('VITE_DEV_SKIP_TYPECHECKER', 'true')
    const directory = resolve(__dirname, '../..')
    const loaded = await loadConfigFromFile({ command: 'serve', mode: 'development' }, resolve(directory, 'vite.config.ts'), directory)
    const proxy = loaded?.config.server?.proxy ?? {}
    const matches = (path: string) => Object.keys(proxy).some(prefix => path.startsWith(prefix))
    expect(matches('/setup')).toBe(false)
    expect(matches('/setup/status')).toBe(true)
    expect(matches('/setup/test-db')).toBe(true)
    expect(matches('/setup/test-redis')).toBe(true)
    expect(matches('/setup/install')).toBe(true)
  })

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

describe('page-specific dependency chunks', () => {
  it('keeps payment, table, chart and onboarding dependencies out of the shared vendor', async () => {
    vi.stubEnv('VITE_DEV_SKIP_TYPECHECKER', 'true')
    const frontendDirectory = resolve(__dirname, '../..')
    const loaded = await loadConfigFromFile(
      { command: 'serve', mode: 'development' },
      resolve(frontendDirectory, 'vite.config.ts'),
      frontendDirectory,
    )
    const output = loaded?.config.build?.rollupOptions?.output
    if (!output || Array.isArray(output) || typeof output.manualChunks !== 'function') {
      throw new Error('Expected dependency chunk function')
    }
    const manualChunks = output.manualChunks
    const chunk = (id: string) => manualChunks(id, {} as Parameters<typeof manualChunks>[1])
    for (const [module, expected] of [
      ['@airwallex/components-sdk/lib/index.mjs', 'vendor-airwallex'],
      ['@airwallex/airtracker/lib/index.mjs', 'vendor-airwallex'],
      ['qrcode/lib/browser.js', 'vendor-qrcode'],
      ['dijkstrajs/dijkstra.js', 'vendor-qrcode'],
      ['vue-draggable-plus/dist/vue-draggable-plus.js', 'vendor-draggable'],
      ['sortablejs/modular/sortable.esm.js', 'vendor-draggable'],
      ['@tanstack/vue-virtual/dist/esm/index.js', 'vendor-virtual'],
      ['@tanstack/virtual-core/dist/esm/index.js', 'vendor-virtual'],
      ['driver.js/dist/driver.js.mjs', 'vendor-tour'],
      ['@kurkle/color/dist/color.esm.js', 'vendor-chart'],
      ['axios/lib/axios.js', 'vendor-misc'],
      ['dompurify/dist/purify.es.mjs', 'vendor-misc'],
      ['three/build/three.module.js', 'vendor-three'],
      ['@stripe/stripe-js/lib/index.mjs', 'vendor-stripe'],
    ]) {
      expect(chunk(`/checkout/node_modules/${module}`), module).toBe(expected)
      expect(chunk(`/shared/node_modules/.pnpm/package@1/node_modules/${module}`), module).toBe(expected)
    }
    expect(chunk('/checkout/src/main.ts')).toBeUndefined()
  })
})
