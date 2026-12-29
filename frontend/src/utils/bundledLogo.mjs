// Shared by Vite's HTML transform and the app. Admin uploads have different revisions.
const bundledRevisions = new Set([
  'd9f2cf852fb1292588b77d4cfffa7bf288f17c82f85e1ff1ce485935cdd6229c',
  '768764d8b0c7a50f49d64fd4ad872c9806f67a268a3d21163c28fbb08386c08c',
])

const defaultLogoAsset = '/logo-passion-api-mark.svg'

export function bundledLogoAsset(url) {
  if (url === '/logo-passion-api-light.png' || url === '/logo-passion-api-light.svg') return '/logo-passion-api-light.svg'
  if (url === '/logo-passion-api-dark.png' || url === '/logo-passion-api-dark.svg') return '/logo-passion-api-dark.svg'
  if (url === '/logo-passion-api-mark.png' || url === '/logo-passion-api-mark.svg') return defaultLogoAsset
  if (url === '/logo.svg' || url === '/logo.png' || url === '/logo-passion-api.png' || url === '/logo-passion-api.svg') {
    return defaultLogoAsset
  }
  if (!url.startsWith('/api/v1/settings/public?')) return ''
  const params = new URLSearchParams(url.slice(url.indexOf('?')))
  if (params.get('asset') !== 'logo' || !bundledRevisions.has(params.get('v') || '')) return ''
  const variant = params.get('variant')
  if (variant === 'light') return '/logo-passion-api-light.svg'
  if (variant === 'dark') return '/logo-passion-api-dark.svg'
  return defaultLogoAsset
}

export function isBundledLogo(url) {
  return Boolean(bundledLogoAsset(url))
}
