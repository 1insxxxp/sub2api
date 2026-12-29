// Shared by Vite's HTML transform and the app. Admin uploads have different revisions.
const bundledRevisions = new Set([
  'd9f2cf852fb1292588b77d4cfffa7bf288f17c82f85e1ff1ce485935cdd6229c',
  '768764d8b0c7a50f49d64fd4ad872c9806f67a268a3d21163c28fbb08386c08c',
])

export function isBundledLogo(url) {
  if (url === '/logo.svg' || url === '/logo.png') return true
  if (/^\/logo-passion-api(?:-(mark|light|dark))?\.(png|svg)$/.test(url)) return true
  if (!url.startsWith('/api/v1/settings/public?')) return false
  const params = new URLSearchParams(url.slice(url.indexOf('?')))
  return params.get('asset') === 'logo' && bundledRevisions.has(params.get('v') || '')
}
