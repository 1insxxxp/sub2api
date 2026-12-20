import { mkdir, writeFile } from 'node:fs/promises'
import { fileURLToPath } from 'node:url'
import { build } from 'vite'
import vue from '@vitejs/plugin-vue'

// Keep the lab out of the web entry, public directory and backend dist.
const root = fileURLToPath(new URL('../', import.meta.url))
const destination = new URL('../.vite/passion-ui.html', import.meta.url)
const bundle = await build({
  root, configFile: false, publicDir: false, plugins: [vue()], css: { postcss: { plugins: [] } },
  define: { 'process.env.NODE_ENV': JSON.stringify('production') },
  build: {
    write: false,
    lib: { entry: 'passion-preview/main.ts', formats: ['iife'], name: 'PassionPreview' }
  }
})
const { output } = Array.isArray(bundle) ? bundle[0] : bundle
const code = output.find(part => part.type === 'chunk' && part.isEntry)?.code
const css = output.find(part => part.fileName.endsWith('.css'))?.source
if (!code || !css) throw new Error('Missing preview bundle')
await mkdir(new URL('.', destination), { recursive: true })
await writeFile(destination, `<!doctype html><html lang="zh-CN"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1, viewport-fit=cover">
<title>Passion UI · PassionAPI</title><style>${css}</style></head>
<body><div id="lab"></div><script>${code.replace(/<\/script/gi, '<\\/script')}</script></body></html>`)
console.log(fileURLToPath(destination))
