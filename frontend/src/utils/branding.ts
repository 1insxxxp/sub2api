import { sanitizeUrl } from '@/utils/url'
import { bundledLogoAsset } from './bundledLogo.mjs'

export function updateFavicon(logoUrl: string): void {
  const sanitizedLogoUrl = sanitizeUrl(logoUrl, {
    allowRelative: true,
    allowDataUrl: true,
  })
  if (!sanitizedLogoUrl) {
    return
  }

  let link = document.querySelector<HTMLLinkElement>('link[rel="icon"]')
  if (!link) {
    link = document.createElement('link')
    link.rel = 'icon'
    document.head.appendChild(link)
  }

  const iconUrl = bundledLogoAsset(sanitizedLogoUrl) ? '/favicon.svg' : sanitizedLogoUrl
  // Let the browser infer the type of uploads and versioned image endpoints.
  if (iconUrl === '/favicon.svg') link.type = 'image/svg+xml'
  else link.removeAttribute('type')
  link.href = iconUrl
}
