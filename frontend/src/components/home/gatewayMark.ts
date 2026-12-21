// One 192 × 168 glyph for the small brand lockup and the lighting silhouette.
export const gatewayPath = 'M54 0H140C177 0 198 25 189 59C179 97 149 118 108 118H80L94 75H115C127 75 136 69 139 59C142 49 136 43 124 43H40Z M36 56H85L49 168H0Z'

// The settings service also serves the bundled light/dark PNGs as versioned assets.
// Match only those exact revisions. An admin upload gets a new revision automatically.
const bundledRevisions = new Set([
  'd9f2cf852fb1292588b77d4cfffa7bf288f17c82f85e1ff1ce485935cdd6229c',
  '768764d8b0c7a50f49d64fd4ad872c9806f67a268a3d21163c28fbb08386c08c',
])

export function isBundledLogo(url: string) {
  if (/^\/logo-passion-api-(mark|light|dark)\.(png|svg)$/.test(url)) return true
  if (!url.startsWith('/api/v1/settings/public?')) return false
  const params = new URLSearchParams(url.slice(url.indexOf('?')))
  return params.get('asset') === 'logo' && bundledRevisions.has(params.get('v') || '')
}
