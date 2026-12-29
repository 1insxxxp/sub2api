const fixedFaviconUrl = '/favicon.svg'

/** Keep browser and installed-app branding on the fixed monochrome Passion mark. */
export function updateFavicon(_ignoredLogoUrl?: string): void {

  let link = document.querySelector<HTMLLinkElement>('link[rel="icon"]')
  if (!link) {
    link = document.createElement('link')
    link.rel = 'icon'
    document.head.appendChild(link)
  }

  link.type = 'image/svg+xml'
  link.href = fixedFaviconUrl
}
